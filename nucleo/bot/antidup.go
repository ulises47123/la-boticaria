package bot

import (
	"sync"
	"time"
)

// ventanaDuplicado: un mismo pedido (chat + medio + comando) no se rehace dentro de este plazo.
const ventanaDuplicado = 20 * time.Second

type estadoDup struct {
	enCurso bool
	fin     time.Time
}

// antiDup evita rehacer el mismo pedido: mientras se hace, y durante 20 s después.
type antiDup struct {
	mu sync.Mutex
	m  map[string]*estadoDup
}

func nuevoAntiDup() *antiDup {
	return &antiDup{m: map[string]*estadoDup{}}
}

// Tomar devuelve true si el pedido puede hacerse ahora y lo marca en curso.
func (d *antiDup) Tomar(clave string, ahora time.Time) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for k, v := range d.m {
		if !v.enCurso && ahora.Sub(v.fin) >= ventanaDuplicado {
			delete(d.m, k)
		}
	}
	if v, ok := d.m[clave]; ok && (v.enCurso || ahora.Sub(v.fin) < ventanaDuplicado) {
		return false
	}
	d.m[clave] = &estadoDup{enCurso: true}
	return true
}

// Terminar marca el pedido como terminado; la ventana de 20 s corre desde aquí.
func (d *antiDup) Terminar(clave string, ahora time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.m[clave] = &estadoDup{fin: ahora}
}
