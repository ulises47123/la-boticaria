// Parte "recordatorios" del respaldo: los recordatorios pendientes (recordatorios.json del paquete recordatorios).
// Es desmarcada por defecto al exportar: en otro celular podrían salir avisos inesperados.
package respaldo

import (
	"fmt"

	"laboticaria/nucleo/recordatorios"
)

// archivoRecordatorios es el archivo de la parte dentro del zip.
const archivoRecordatorios = "recordatorios/recordatorios.json"

// parteRecordatorios revisa y prepara la parte recordatorios del respaldo ya leído. Con aplicar, exige que el
// servicio exista en este celular y deja lista la aplicación (que deshace si algo falla).
func (s *Servicio) parteRecordatorios(p *parte, l *respaldoLeido, aplicar bool) error {
	datos, err := l.leer(archivoRecordatorios)
	if err != nil {
		return err
	}
	items, err := recordatorios.ValidarJSON(datos)
	if err != nil {
		return pedido("Los recordatorios del respaldo no son válidos: %v.", err)
	}
	p.detalle = cantidad(len(items), "pendiente", "pendientes")
	if aplicar {
		if s.recordatorios == nil {
			return conflicto("Este celular no tiene «%s».", p.nombre)
		}
		p.aplicar = func() (func() error, error) {
			anterior, err := s.recordatorios.ExportarJSON()
			if err != nil {
				return nil, fmt.Errorf("recordatorios: %w", err)
			}
			if err := s.recordatorios.PonerJSON(datos); err != nil {
				return nil, fmt.Errorf("recordatorios: %w", err)
			}
			return func() error { return s.recordatorios.PonerJSON(anterior) }, nil
		}
	}
	return nil
}
