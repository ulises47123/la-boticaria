// Package fechas tiene lo común de los lectores de fechas en español: normalizar el texto (minúsculas, sin
// tildes), los nombres de meses y días, y el calendario. Lo usan «Mis notas» (paquete rag) y los
// recordatorios (paquete recordatorios).
package fechas

import (
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Meses son los nombres de los meses en español, sin tildes y en minúsculas.
var Meses = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre",
	"octubre", "noviembre", "diciembre"}

// DiasSemana son los nombres de los días (domingo = 0), sin tildes y en minúsculas.
var DiasSemana = []string{"domingo", "lunes", "martes", "miercoles", "jueves", "viernes", "sabado"}

// nombresDia son los nombres de los días para mostrar, con tildes.
var nombresDia = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

// Plano pasa s a minúsculas, quita los acentos y colapsa los espacios. Si conservarEnie es true, la «ñ»
// se mantiene; si no, se vuelve «n».
func Plano(s string, conservarEnie bool) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r == 'ñ' && conservarEnie {
			b.WriteRune(r)
			continue
		}
		for _, d := range norm.NFD.String(string(r)) {
			if !unicode.Is(unicode.Mn, d) {
				b.WriteRune(d)
			}
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// NombreDia devuelve el nombre en español (con tildes) del día de la semana de t.
func NombreDia(t time.Time) string {
	return nombresDia[t.Weekday()]
}

// InicioDia devuelve las 00:00 del día de t, en la zona de t.
func InicioDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// FechaValida construye una fecha y comprueba que exista (31/02 no existe).
func FechaValida(anio int, mes time.Month, dia int, loc *time.Location) (time.Time, bool) {
	t := time.Date(anio, mes, dia, 0, 0, 0, 0, loc)
	return t, t.Day() == dia && t.Month() == mes
}
