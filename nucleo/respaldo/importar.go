package respaldo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Importar aplica las partes pedidas del respaldo que está en ruta, en el orden fijo de ordenPartes. Va en
// dos fases: primero revisa y prepara todo sin tocar nada; después aplica una parte por una, guardando
// cómo estaba antes. Si una falla, deshace las ya aplicadas y devuelve un *Error 500. Devuelve los ids
// aplicados. Solo corre una importación a la vez (si hay otra, 409).
func (s *Servicio) Importar(ruta string, pedidas []string) ([]string, error) {
	if !s.importando.TryLock() {
		return nil, conflicto("Ya hay una importación en curso. Esperá a que termine.")
	}
	defer s.importando.Unlock()

	if len(pedidas) == 0 {
		return nil, pedido("Elegí al menos una parte para importar.")
	}
	pedir := map[string]bool{}
	for _, id := range pedidas {
		if !esParte(id) {
			return nil, pedido("«%s» no es una parte del respaldo.", id)
		}
		pedir[id] = true
	}

	tmp, err := os.MkdirTemp(s.carpeta, "respaldo-importar-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	l, err := leerRespaldo(ruta, filepath.Join(tmp, "zip"))
	if err != nil {
		return nil, err
	}
	var elegidas []string
	for _, id := range ordenPartes {
		if !pedir[id] {
			continue
		}
		if !l.tiene(id) {
			return nil, pedido("El respaldo no trae «%s», así que no se puede importar.", nombresPartes[id])
		}
		elegidas = append(elegidas, id)
	}

	// Fase 1: revisar y preparar todo. Si algo no sirve, todavía no se cambió nada.
	var preparadas []parte
	defer func() {
		for _, p := range preparadas {
			if p.limpiar != nil {
				p.limpiar()
			}
		}
	}()
	for _, id := range elegidas {
		p, err := s.revisarParte(id, l, true)
		if err != nil {
			return nil, err
		}
		preparadas = append(preparadas, p)
	}

	// Fase 2: aplicar en orden. Si una falla, se deshace lo ya aplicado, de atrás para adelante.
	var deshacer []func() error
	var aplicadas []string
	for _, p := range preparadas {
		des, err := p.aplicar()
		if err != nil {
			return nil, s.falloAplicando(p.nombre, err, deshacer)
		}
		deshacer = append(deshacer, des)
		aplicadas = append(aplicadas, p.id)
	}
	return aplicadas, nil
}

// falloAplicando deshace las partes ya aplicadas y arma el 500 para la persona.
func (s *Servicio) falloAplicando(nombre string, causa error, deshacer []func() error) error {
	var fallos []string
	for i := len(deshacer) - 1; i >= 0; i-- {
		if err := deshacer[i](); err != nil {
			fallos = append(fallos, err.Error())
		}
	}
	texto := fmt.Sprintf("No se pudo importar «%s» (%v).", nombre, causa)
	if len(fallos) == 0 {
		texto += " Se dejó todo como estaba."
	} else {
		texto += " Además, no se pudo volver atrás del todo: " + strings.Join(fallos, "; ") + "."
	}
	return &Error{Estado: 500, Texto: texto}
}
