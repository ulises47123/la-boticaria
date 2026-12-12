package rag

import (
	"regexp"
	"strings"
)

const (
	palabrasMinimas    = 120
	palabrasMaximas    = 200
	palabrasBloque     = 160
	solapamientoBloque = 30
)

var (
	reParrafos     = regexp.MustCompile(`\n\s*\n`)
	reRenglonFecha = []*regexp.Regexp{
		regexp.MustCompile(`^\d{1,2}/\d{1,2}\b`),
		regexp.MustCompile(`^\d{1,2} de (enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|setiembre|octubre|noviembre|diciembre)\b`),
		regexp.MustCompile(`^(lunes|martes|miercoles|jueves|viernes|sabado|domingo)\s+\d{1,2}\b`),
		regexp.MustCompile(`^\d{4}-\d{1,2}-\d{1,2}\b`),
	}
)

// trocear parte un texto en fragmentos de 120 a 200 palabras, respetando los párrafos. Un párrafo de más
// de 200 palabras se parte en bloques de 160 con 30 de solapamiento. Cada renglón que empieza con una fecha
// es un fragmento propio, con el último título de la sección pegado delante.
func trocear(texto string) []string {
	texto = strings.ReplaceAll(texto, "\r", "")
	ac := &acumulador{}
	titulo := ""
	for _, par := range reParrafos.Split(texto, -1) {
		var seg []string
		for _, l := range strings.Split(par, "\n") {
			t := strings.TrimSpace(l)
			if t == "" {
				continue
			}
			if strings.HasPrefix(t, "#") {
				t = strings.TrimSpace(strings.TrimLeft(t, "#"))
				if t == "" {
					continue
				}
				titulo = t
				seg = append(seg, t)
				continue
			}
			if esRenglonFecha(t) {
				if len(seg) > 0 {
					ac.parrafo(strings.Join(seg, "\n"))
					seg = nil
				}
				ac.renglon(prefijoTitulo(titulo) + t)
				continue
			}
			if esTitulo(t) {
				titulo = t
			}
			seg = append(seg, t)
		}
		if len(seg) > 0 {
			ac.parrafo(strings.Join(seg, "\n"))
		}
	}
	ac.cerrar()
	return ac.salida
}

// acumulador junta párrafos hasta 120 o más palabras sin pasar de 200.
type acumulador struct {
	salida   []string
	actual   []string
	palabras int
}

func (a *acumulador) parrafo(p string) {
	ws := strings.Fields(p)
	if len(ws) == 0 {
		return
	}
	if len(ws) > palabrasMaximas {
		a.cerrar()
		a.salida = append(a.salida, bloques(ws)...)
		return
	}
	if a.palabras+len(ws) > palabrasMaximas {
		a.cerrar()
	}
	a.actual = append(a.actual, p)
	a.palabras += len(ws)
	if a.palabras >= palabrasMinimas {
		a.cerrar()
	}
}

// renglon agrega una línea con fecha como fragmento propio.
func (a *acumulador) renglon(t string) {
	a.cerrar()
	ws := strings.Fields(t)
	if len(ws) > palabrasMaximas {
		a.salida = append(a.salida, bloques(ws)...)
		return
	}
	a.salida = append(a.salida, t)
}

func (a *acumulador) cerrar() {
	if len(a.actual) > 0 {
		a.salida = append(a.salida, strings.Join(a.actual, "\n"))
	}
	a.actual = nil
	a.palabras = 0
}

// bloques parte una lista de palabras en bloques de 160 con 30 de solapamiento.
func bloques(ws []string) []string {
	var out []string
	paso := palabrasBloque - solapamientoBloque
	for inicio := 0; inicio < len(ws); inicio += paso {
		fin := inicio + palabrasBloque
		if fin > len(ws) {
			fin = len(ws)
		}
		out = append(out, strings.Join(ws[inicio:fin], " "))
		if fin == len(ws) {
			break
		}
	}
	return out
}

// esRenglonFecha dice si la línea empieza con una fecha (14/02, 14 de febrero, lunes 3, 2027-02-14).
func esRenglonFecha(t string) bool {
	s := plano(strings.TrimLeft(t, "-*•> \t"), false)
	for _, re := range reRenglonFecha {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

// esTitulo dice si una línea corta sin puntuación final puede ser el título de una sección.
func esTitulo(t string) bool {
	if strings.HasPrefix(t, "#") {
		return true
	}
	if len(strings.Fields(t)) > 8 {
		return false
	}
	return !strings.ContainsAny(t[len(t)-1:], ".,;:!?")
}

func prefijoTitulo(titulo string) string {
	if titulo == "" {
		return ""
	}
	return titulo + ": "
}
