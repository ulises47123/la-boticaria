package bot

import "sync"

// Límites de pedidos de descarga en espera (mismos valores que config-por-defecto.json de la
// versión de PC: cola.maximoPorUsuario y cola.maximoPendientes).
const (
	maxPedidosPorUsuario = 3
	maxPedidosTotales    = 40
)

// Resultados de tomar un pedido que no se puede admitir.
const (
	pedidoOK        = ""
	pedidoDuplicado = "duplicado"
	pedidoUsuario   = "limite_usuario"
	pedidoLlena     = "limite_total"
)

// pedidos lleva la cuenta de los pedidos de descarga en espera o en curso, por usuario y en total,
// y evita que el mismo pedido (chat + tipo + texto) se haga dos veces mientras está en curso.
type pedidos struct {
	mu         sync.Mutex
	total      int
	porUsuario map[string]int
	enCurso    map[string]bool
}

func nuevosPedidos() *pedidos {
	return &pedidos{porUsuario: map[string]int{}, enCurso: map[string]bool{}}
}

// tomar admite el pedido si no es duplicado y si no supera los límites. Devuelve pedidoOK o el motivo.
func (p *pedidos) tomar(usuario, clave string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch {
	case p.enCurso[clave]:
		return pedidoDuplicado
	case p.porUsuario[usuario] >= maxPedidosPorUsuario:
		return pedidoUsuario
	case p.total >= maxPedidosTotales:
		return pedidoLlena
	}
	p.enCurso[clave] = true
	p.porUsuario[usuario]++
	p.total++
	return pedidoOK
}

// soltar libera un pedido admitido por tomar. Debe llamarse siempre al terminar.
func (p *pedidos) soltar(usuario, clave string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.enCurso, clave)
	if p.porUsuario[usuario] > 1 {
		p.porUsuario[usuario]--
	} else {
		delete(p.porUsuario, usuario)
	}
	if p.total > 0 {
		p.total--
	}
}
