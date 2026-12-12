package juegos

// Parámetros de balance (premios, costos, probabilidades y esperas), en <datos>/juegos/ajustes.json.
// Se crea con los valores por defecto la primera vez y se puede editar a mano. Un valor inválido o
// fuera de rango se ignora (se usa el valor por defecto) y queda anotado en Motor.Avisos().

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// Ajustes son todos los parámetros de balance. Las esperas están en minutos en el archivo.
type Ajustes struct {
	DiarioPremio, DiarioEsperaMin float64

	TrabajarMin, TrabajarMax, TrabajarEsperaMin float64

	CrimenAcierto, CrimenMin, CrimenMax, CrimenMultaMin, CrimenMultaMax, CrimenEsperaMin float64

	RobarAcierto, RobarParteMin, RobarParteMax, RobarMultaMin, RobarMultaMax, RobarEsperaMin float64

	CaraProbabilidad float64

	RuletaGanaColor, RuletaGanaNumero float64

	PorPagina float64
}

// parametro une una clave del JSON con su campo, sus límites razonables y si debe ser entero.
type parametro struct {
	seccion, clave string
	ptr            *float64
	min, max       float64
	entero         bool
}

// parametros devuelve la tabla en un orden fijo (el mismo para cualquier *Ajustes).
func (a *Ajustes) parametros() []parametro {
	return []parametro{
		{"diario", "premio", &a.DiarioPremio, 1, 1000000, true},
		{"diario", "esperaMinutos", &a.DiarioEsperaMin, 0, 525600, true},
		{"trabajar", "min", &a.TrabajarMin, 1, 1000000, true},
		{"trabajar", "max", &a.TrabajarMax, 1, 1000000, true},
		{"trabajar", "esperaMinutos", &a.TrabajarEsperaMin, 0, 525600, true},
		{"crimen", "acierto", &a.CrimenAcierto, 0, 1, false},
		{"crimen", "min", &a.CrimenMin, 1, 1000000, true},
		{"crimen", "max", &a.CrimenMax, 1, 1000000, true},
		{"crimen", "multaMin", &a.CrimenMultaMin, 0, 1000000, true},
		{"crimen", "multaMax", &a.CrimenMultaMax, 0, 1000000, true},
		{"crimen", "esperaMinutos", &a.CrimenEsperaMin, 0, 525600, true},
		{"robar", "acierto", &a.RobarAcierto, 0, 1, false},
		{"robar", "parteMin", &a.RobarParteMin, 0, 1, false},
		{"robar", "parteMax", &a.RobarParteMax, 0, 1, false},
		{"robar", "multaMin", &a.RobarMultaMin, 0, 1000000, true},
		{"robar", "multaMax", &a.RobarMultaMax, 0, 1000000, true},
		{"robar", "esperaMinutos", &a.RobarEsperaMin, 0, 525600, true},
		{"caraocruz", "probabilidadCara", &a.CaraProbabilidad, 0, 1, false},
		{"ruleta", "ganaColorVeces", &a.RuletaGanaColor, 1, 100, true},
		{"ruleta", "ganaNumeroVeces", &a.RuletaGanaNumero, 1, 100, true},
		{"ranking", "porPagina", &a.PorPagina, 1, 50, true},
	}
}

// pares son los rangos que tienen que cumplir min <= max (índices en parametros()).
var pares = [][2]int{{2, 3}, {6, 7}, {8, 9}, {14, 15}, {12, 13}}

// ajustesPorDefecto son los valores de las reglas originales de la boticaria (economia.js).
func ajustesPorDefecto() Ajustes {
	return Ajustes{
		DiarioPremio: 500, DiarioEsperaMin: 24 * 60,
		TrabajarMin: 60, TrabajarMax: 220, TrabajarEsperaMin: 30,
		CrimenAcierto: 0.55, CrimenMin: 200, CrimenMax: 600, CrimenMultaMin: 100, CrimenMultaMax: 300, CrimenEsperaMin: 60,
		RobarAcierto: 0.4, RobarParteMin: 0.1, RobarParteMax: 0.3, RobarMultaMin: 80, RobarMultaMax: 250, RobarEsperaMin: 2 * 60,
		CaraProbabilidad: 0.5,
		RuletaGanaColor:  1, RuletaGanaNumero: 35,
		PorPagina: 10,
	}
}

// esperaMs devuelve la espera de un juego en milisegundos.
func (a *Ajustes) esperaMs(cosa string) int64 {
	var min float64
	switch cosa {
	case "diario":
		min = a.DiarioEsperaMin
	case "trabajar":
		min = a.TrabajarEsperaMin
	case "crimen":
		min = a.CrimenEsperaMin
	case "robar":
		min = a.RobarEsperaMin
	}
	return int64(min) * 60 * 1000
}

// escribirAjustesPorDefecto guarda el archivo con los valores por defecto y una nota de uso.
func escribirAjustesPorDefecto(ruta string) error {
	datos, err := formatoAjustes(ajustesPorDefecto())
	if err != nil {
		return err
	}
	return escribirAtomico(ruta, datos)
}

// formatoAjustes escribe los ajustes en el formato de ajustes.json (secciones y números, con sangría).
func formatoAjustes(a Ajustes) ([]byte, error) {
	secciones := map[string]map[string]float64{}
	for _, p := range a.parametros() {
		if secciones[p.seccion] == nil {
			secciones[p.seccion] = map[string]float64{}
		}
		secciones[p.seccion][p.clave] = *p.ptr
	}
	// map[string]any: json ordena las claves, así el archivo queda siempre igual
	salida := map[string]any{
		"_nota": "Editá los números a mano. Las esperas van en minutos. Un valor fuera de rango se ignora " +
			"(el bot avisa en el registro) y se usa el valor por defecto. min debe ser <= max.",
	}
	for k, v := range secciones {
		salida[k] = v
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // que "<=" se lea tal cual en el archivo
	enc.SetIndent("", "  ")
	if err := enc.Encode(salida); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// AjustesJSON devuelve los parámetros de balance vigentes, en el formato de ajustes.json.
func (m *Motor) AjustesJSON() ([]byte, error) {
	m.mu.Lock()
	a := m.ajustes
	m.mu.Unlock()
	return formatoAjustes(a)
}

// PonerAjustesJSON reemplaza los parámetros de balance por los del JSON dado (formato ajustes.json).
// Si el JSON no es válido o algún valor se tendría que ignorar, devuelve error con los avisos y no
// cambia nada. Si está bien, lo guarda en ajustes.json y lo aplica enseguida.
func (m *Motor) PonerAjustesJSON(datos []byte) error {
	aj, err := analizarAjustesJSON(datos, m.carpeta)
	if err != nil {
		return err
	}
	salida, err := formatoAjustes(aj)
	if err != nil {
		return err
	}
	if err := escribirAtomico(filepath.Join(m.carpeta, archivoAjustes), salida); err != nil {
		return fmt.Errorf("no se pudo guardar ajustes.json: %w", err)
	}
	m.mu.Lock()
	m.ajustes = aj
	m.mu.Unlock()
	return nil
}

// ValidarAjustesJSON dice si el JSON sirve como ajustes.json: tiene que ser JSON válido y ningún valor
// puede tener que ignorarse. No cambia nada.
func ValidarAjustesJSON(datos []byte) error {
	_, err := analizarAjustesJSON(datos, "")
	return err
}

// analizarAjustesJSON revisa un JSON de ajustes sin tocar los ajustes vigentes. Escribe el candidato en
// un temporal dentro de dir ("" = la carpeta temporal del sistema). Si algún valor se tendría que
// ignorar, devuelve error con los avisos.
func analizarAjustesJSON(datos []byte, dir string) (Ajustes, error) {
	if !json.Valid(datos) {
		return Ajustes{}, fmt.Errorf("el JSON de ajustes no es válido")
	}
	tmp, err := os.CreateTemp(dir, "ajustes-candidato-*.json")
	if err != nil {
		return Ajustes{}, err
	}
	nombre := tmp.Name()
	defer os.Remove(nombre)
	if _, err := tmp.Write(datos); err != nil {
		tmp.Close()
		return Ajustes{}, err
	}
	tmp.Close()
	aj, avisos, err := cargarAjustes(nombre)
	if err != nil {
		return Ajustes{}, err
	}
	if len(avisos) > 0 {
		return Ajustes{}, fmt.Errorf("valores no válidos: %s", strings.Join(avisos, "; "))
	}
	return aj, nil
}

// cargarAjustes lee ajustes.json. Devuelve los ajustes y los avisos de lo que se ignoró.
func cargarAjustes(ruta string) (Ajustes, []string, error) {
	def := ajustesPorDefecto()
	datos, err := os.ReadFile(ruta)
	if os.IsNotExist(err) {
		if err := escribirAjustesPorDefecto(ruta); err != nil {
			return def, nil, fmt.Errorf("no se pudo crear ajustes.json: %w", err)
		}
		return def, nil, nil
	}
	if err != nil {
		return def, nil, err
	}
	var crudo map[string]json.RawMessage
	if err := json.Unmarshal(datos, &crudo); err != nil {
		return def, []string{fmt.Sprintf("ajustes.json no se pudo leer (%v); se usan los valores por defecto", err)}, nil
	}

	var avisos []string
	a := def
	ps := a.parametros()
	dps := def.parametros()
	secciones := map[string]map[string]json.RawMessage{}
	for nombre, raw := range crudo {
		var sec map[string]json.RawMessage
		if err := json.Unmarshal(raw, &sec); err != nil {
			if strings.HasPrefix(nombre, "_") {
				continue // notas del archivo: se ignoran
			}
			avisos = append(avisos, fmt.Sprintf("ajustes.json: %s no es un objeto; se usan sus valores por defecto", nombre))
			continue
		}
		secciones[nombre] = sec
	}
	for i, p := range ps {
		raw, ok := secciones[p.seccion][p.clave]
		if !ok {
			continue
		}
		var v float64
		if err := json.Unmarshal(raw, &v); err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			avisos = append(avisos, fmt.Sprintf("ajustes.json: %s.%s no es un número; se usa %s", p.seccion, p.clave, numTxt(*dps[i].ptr)))
			continue
		}
		if v < p.min || v > p.max {
			avisos = append(avisos, fmt.Sprintf("ajustes.json: %s.%s = %s está fuera de rango (%s a %s); se usa %s",
				p.seccion, p.clave, numTxt(v), numTxt(p.min), numTxt(p.max), numTxt(*dps[i].ptr)))
			continue
		}
		if p.entero && v != math.Floor(v) {
			avisos = append(avisos, fmt.Sprintf("ajustes.json: %s.%s tiene que ser entero; se usa %s", p.seccion, p.clave, numTxt(*dps[i].ptr)))
			continue
		}
		*p.ptr = v
	}
	// los rangos min/max: si quedan invertidos, se vuelven a los valores por defecto
	for _, par := range pares {
		lo, hi := ps[par[0]], ps[par[1]]
		if *lo.ptr > *hi.ptr {
			avisos = append(avisos, fmt.Sprintf("ajustes.json: %s.%s es mayor que %s.%s; se usan los valores por defecto",
				lo.seccion, lo.clave, hi.seccion, hi.clave))
			*lo.ptr, *hi.ptr = *dps[par[0]].ptr, *dps[par[1]].ptr
		}
	}
	return a, avisos, nil
}

// numTxt muestra un número sin decimales innecesarios.
func numTxt(v float64) string {
	if v == math.Floor(v) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%g", v)
}

// escribirAtomico escribe en un archivo temporal de la misma carpeta y lo renombra encima.
func escribirAtomico(ruta string, datos []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(ruta), filepath.Base(ruta)+"-*.tmp")
	if err != nil {
		return err
	}
	nombre := tmp.Name()
	_, err = tmp.Write(datos)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(nombre, ruta)
	}
	if err != nil {
		os.Remove(nombre)
	}
	return err
}
