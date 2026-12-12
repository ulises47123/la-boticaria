package respaldo

import (
	"os"
	"path/filepath"
)

// Analisis es lo que devuelve /respaldo/analizar: qué trae el zip. No cambia nada en el celular.
type Analisis struct {
	Formato     int             `json:"formato"`
	App         string          `json:"app"`
	Creado      string          `json:"creado"`
	IAConClaves bool            `json:"ia_con_claves"`
	Partes      []ParteAnalisis `json:"partes"`
}

// ParteAnalisis describe una parte del respaldo: su id, su nombre para la persona y un detalle corto.
type ParteAnalisis struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Detalle string `json:"detalle"`
}

// Analizar revisa el zip con las mismas reglas que Importar y dice qué partes trae y qué contienen.
// No cambia nada: ni los módulos ni la biblioteca de propios.
func (s *Servicio) Analizar(ruta string) (Analisis, error) {
	tmp, err := os.MkdirTemp(s.carpeta, "respaldo-analisis-")
	if err != nil {
		return Analisis{}, err
	}
	defer os.RemoveAll(tmp)

	l, err := leerRespaldo(ruta, filepath.Join(tmp, "zip"))
	if err != nil {
		return Analisis{}, err
	}
	salida := Analisis{Formato: l.man.Formato, App: l.man.App, Creado: l.man.Creado,
		IAConClaves: l.man.IAConClaves, Partes: []ParteAnalisis{}}
	for _, id := range ordenPartes {
		if !l.tiene(id) {
			continue
		}
		p, err := s.revisarParte(id, l, false)
		if err != nil {
			return Analisis{}, err
		}
		salida.Partes = append(salida.Partes, ParteAnalisis{ID: p.id, Nombre: p.nombre, Detalle: p.detalle})
	}
	return salida, nil
}
