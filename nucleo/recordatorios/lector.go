// Lector de recordatorios: de un texto como «mañana a las 9 comprar pan» saca el instante (en la zona del
// celular) y el texto que hay que recordar. Sin IA. Las reglas están en CONTRATO-RECORDATORIOS.md.
package recordatorios

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"laboticaria/nucleo/fechas"
)

// Error es un pedido que no se puede crear. Texto es lo que se le responde a la persona.
type Error struct {
	Texto string
}

func (e *Error) Error() string { return e.Texto }

// Errores del lector y de la creación. Se comparan por puntero (errors.Is).
var (
	ErrSinCuando  = &Error{"¿Para cuándo? Ejemplo: .recordar mañana 9:00 comprar pan"}
	ErrSinTexto   = &Error{"¿Qué te recuerdo? Ejemplo: .recordar mañana 9:00 comprar pan"}
	ErrRepeticion = &Error{"Por ahora los recordatorios son de una sola vez."}
	ErrHoraPasada = &Error{"Ese horario ya pasó."}
	ErrMuyLejos   = &Error{"Solo puedo recordar hasta 1 año a futuro."}
	ErrTextoLargo = &Error{"El texto puede tener hasta 300 caracteres."}
)

// MaxTexto es el largo máximo del texto de un recordatorio, en caracteres.
const MaxTexto = 300

// Lectura es lo que se entendió de un pedido.
type Lectura struct {
	Vence time.Time
	Texto string
}

// marcasMes y marcasSuf arman las expresiones con los nombres de los meses y de las franjas.
var (
	alternativasMes = strings.Join(fechas.Meses, "|") + "|setiembre"
	palabrasDia     = `domingo|lunes|martes|miercoles|jueves|viernes|sabado`
	numerosPalabra  = map[string]int{"un": 1, "una": 1, "dos": 2, "tres": 3, "cuatro": 4, "cinco": 5, "seis": 6,
		"siete": 7, "ocho": 8, "nueve": 9, "diez": 10, "quince": 15, "veinte": 20, "treinta": 30}
	// Palabras que pueden iniciar el texto y no son parte de lo que hay que recordar.
	rellenoInicial = map[string]bool{"que": true, "de": true, "acordarme": true, "acordate": true, "acordar": true,
		"recordar": true, "recordarme": true}

	rVerbo        = regexp.MustCompile(`^(?:recordame|recordar|recordarme|recuerdame|recorda|acordame|acordate|acordarme)\b`)
	rRepeticion   = regexp.MustCompile(`\btodos los\b|\btodas las\b|\bcada\b|\bdiari[oa]s?\b|\bdiariamente\b|\bsemanal(?:mente)?\b|\bmensual(?:mente)?\b|\bquincenal(?:mente)?\b`)
	rDuracion     = regexp.MustCompile(`\b(?:dentro de |en )(?:(?P<rato>un rato|media hora)|(?P<n>\d{1,4}|un|una|dos|tres|cuatro|cinco|seis|siete|ocho|nueve|diez|quince|veinte|treinta) (?P<unidad>minutos?|mins?|horas?|hs))\b`)
	rPasadoManana = regexp.MustCompile(`\bpasado manana\b`)
	rEstaParte    = regexp.MustCompile(`\besta (?P<parte>manana|tarde|noche)\b`)
	rFranja       = regexp.MustCompile(`\b(?:a la|por la|de la|en la|a) (?P<parte>manana|tarde|noche)\b`)
	rMediodia     = regexp.MustCompile(`\b(?:al |a la )?mediodia\b`)
	rHoy          = regexp.MustCompile(`\bhoy\b`)
	rManana       = regexp.MustCompile(`\bmanana\b`)
	rDiaSemana    = regexp.MustCompile(`\b(?:el |este |del )?(?P<dia>` + palabrasDia + `)(?: (?P<viene>que viene|proximo))?\b`)
	rFechaMesK    = regexp.MustCompile(`\bel (?:dia )?(?P<d>\d{1,2}) de (?P<mes>` + alternativasMes + `)(?: de (?P<anio>\d{4}))?\b`)
	rFechaBarraK  = regexp.MustCompile(`\b(?P<d>\d{1,2})/(?P<mes>\d{1,2})(?:/(?P<anio>\d{4}|\d{2}))?\b`)
	rFechaEl      = regexp.MustCompile(`\bel (?:dia )?(?P<d>\d{1,2})(?: |$)`)

	// Horas: con marca («a las 9», «9hs», «9 de la noche», «9:30», «9 y media»). Los nombres de grupo son los
	// que lee leerHora.
	rHoraMarca = regexp.MustCompile(`\b(?:a las?|a la|tipo|para las?|eso de las?|como a las?|las) (?P<h>2[0-4]|[01]?\d)(?:[:.](?P<m>[0-5]\d)|(?: y (?P<media>media|cuarto)))?(?: ?(?:hs|horas))?(?: (?:de la |de )(?P<suf>manana|tarde|noche|madrugada))?\b`)
	rHoraHs    = regexp.MustCompile(`\b(?P<h>2[0-4]|[01]?\d)(?:[:.](?P<m>[0-5]\d)|(?: y (?P<media>media|cuarto)))? ?(?:hs|horas)(?: (?:de la |de )(?P<suf>manana|tarde|noche|madrugada))?\b`)
	rHoraSuf   = regexp.MustCompile(`\b(?P<h>2[0-4]|[01]?\d)(?:[:.](?P<m>[0-5]\d)|(?: y (?P<media>media|cuarto)))? (?:de la |de )(?P<suf>manana|tarde|noche|madrugada)\b`)
	rHoraReloj = regexp.MustCompile(`\b(?P<h>2[0-4]|[01]?\d)[:.](?P<m>[0-5]\d)\b`)
	rHoraMedia = regexp.MustCompile(`\b(?P<h>2[0-4]|[01]?\d) y (?P<media>media|cuarto)\b`)
)

// palabras son las palabras del pedido. Cada una se busca normalizada (sin tildes) y se marca como usada
// cuando una expresión la consume; lo que queda sin usar es el texto a recordar.
type palabras struct {
	orig   []string
	norm   []string
	usadas []bool
	// reloj24 toma la hora tal cual: «7:00» son las 7 de la mañana y no las 19 (lo usan las alarmas).
	reloj24 bool
}

func nuevasPalabras(s string) *palabras {
	ws := strings.Fields(s)
	p := &palabras{orig: ws, usadas: make([]bool, len(ws))}
	for _, w := range ws {
		p.norm = append(p.norm, fechas.Plano(w, false))
	}
	return p
}

// textoNorm devuelve las palabras sin usar, normalizadas y unidas por espacio.
func (p *palabras) textoNorm() string {
	var sin []string
	for i, w := range p.norm {
		if !p.usadas[i] {
			sin = append(sin, w)
		}
	}
	return strings.Join(sin, " ")
}

// buscar busca la primera coincidencia de re en las palabras sin usar, marca como usadas las palabras que
// toca y devuelve los grupos con nombre (vacío si no hubo coincidencia).
func (p *palabras) buscar(re *regexp.Regexp) map[string]string {
	var b strings.Builder
	var idx, inicios []int
	for i, w := range p.norm {
		if p.usadas[i] {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		inicios = append(inicios, b.Len())
		idx = append(idx, i)
		b.WriteString(w)
	}
	t := b.String()
	m := re.FindStringSubmatchIndex(t)
	if m == nil {
		return nil
	}
	for k, ini := range inicios {
		fin := ini + len(p.norm[idx[k]])
		if fin > m[0] && ini < m[1] {
			p.usadas[idx[k]] = true
		}
	}
	grupos := map[string]string{}
	for i, nombre := range re.SubexpNames() {
		if nombre != "" && m[2*i] >= 0 {
			grupos[nombre] = t[m[2*i]:m[2*i+1]]
		}
	}
	if grupos == nil {
		return map[string]string{}
	}
	return grupos
}

// resto devuelve el texto que quedó sin usar, con sus palabras originales (tildes incluidas).
func (p *palabras) resto() string {
	var sin []string
	for i, w := range p.orig {
		if !p.usadas[i] {
			sin = append(sin, w)
		}
	}
	return strings.Join(sin, " ")
}

// quitarRelleno saca del principio las palabras «que», «de», «acordarme»... que no son parte del recordatorio.
func (p *palabras) quitarRelleno() {
	for i := range p.norm {
		if p.usadas[i] {
			continue
		}
		if !rellenoInicial[p.norm[i]] {
			return
		}
		p.usadas[i] = true
	}
}

// Leer entiende un pedido como «mañana a las 9 comprar pan». ahora es el momento de referencia (su zona
// horaria es la que se usa para las fechas). Devuelve el instante y el texto, o uno de los Err*.
func Leer(entrada string, ahora time.Time) (Lectura, error) {
	return leer(nuevasPalabras(entrada), ahora)
}

// LeerAlarma es Leer con la hora en reloj de 24: sin «de la tarde» ni «de la noche», «a las 7» son las 7:00.
func LeerAlarma(entrada string, ahora time.Time) (Lectura, error) {
	p := nuevasPalabras(entrada)
	p.reloj24 = true
	return leer(p, ahora)
}

func leer(p *palabras, ahora time.Time) (Lectura, error) {
	if rRepeticion.MatchString(p.textoNorm()) {
		return Lectura{}, ErrRepeticion
	}
	p.buscar(rVerbo)

	vence, ok, err := leerCuando(p, ahora)
	if err != nil {
		return Lectura{}, err
	}
	if !ok {
		return Lectura{}, ErrSinCuando
	}
	if vence.Before(ahora.Add(time.Minute)) {
		return Lectura{}, ErrHoraPasada
	}
	if vence.After(ahora.AddDate(1, 0, 0)) {
		return Lectura{}, ErrMuyLejos
	}

	p.quitarRelleno()
	texto := strings.TrimSpace(p.resto())
	if texto == "" {
		return Lectura{}, ErrSinTexto
	}
	if utf8.RuneCountInString(texto) > MaxTexto {
		return Lectura{}, ErrTextoLargo
	}
	return Lectura{Vence: vence, Texto: texto}, nil
}

// leerCuando saca de las palabras el momento: una duración, o un día con su hora (o franja). Las horas se
// buscan antes que las franjas, para que «de la mañana» de «9 de la mañana» sea parte de la hora.
// ok = false si no nombra ningún momento o le falta la hora.
func leerCuando(p *palabras, ahora time.Time) (time.Time, bool, error) {
	if g := p.buscar(rDuracion); g != nil {
		minutos := 30
		if g["rato"] == "" {
			n, ok := numerosPalabra[g["n"]]
			if !ok {
				n, _ = strconv.Atoi(g["n"])
			}
			minutos = n
			if strings.HasPrefix(g["unidad"], "h") {
				minutos = n * 60
			}
		}
		return ahora.Add(time.Duration(minutos) * time.Minute), true, nil
	}

	hora, hayHora, err := leerHora(p)
	if err != nil {
		return time.Time{}, false, err
	}
	hoy := fechas.InicioDia(ahora)
	var dia time.Time
	tieneDia, esDiaSemana := false, false
	parte := ""

	if p.buscar(rPasadoManana) != nil {
		dia, tieneDia = hoy.AddDate(0, 0, 2), true
	}
	if g := p.buscar(rEstaParte); g != nil {
		dia, tieneDia, parte = hoy, true, g["parte"]
	}
	if g := p.buscar(rFranja); g != nil && parte == "" {
		parte = g["parte"]
	}
	if p.buscar(rMediodia) != nil && parte == "" {
		parte = "mediodia"
	}
	if !tieneDia && p.buscar(rHoy) != nil {
		dia, tieneDia = hoy, true
	}
	if !tieneDia && p.buscar(rManana) != nil {
		dia, tieneDia = hoy.AddDate(0, 0, 1), true
	}
	if !tieneDia {
		if g := p.buscar(rDiaSemana); g != nil {
			dif := (indiceDia(g["dia"]) - int(hoy.Weekday()) + 7) % 7
			if dif == 0 && g["viene"] != "" {
				dif = 7
			}
			dia, tieneDia, esDiaSemana = hoy.AddDate(0, 0, dif), true, true
		}
	}
	if !tieneDia {
		if t, ok, err := leerFecha(p, hoy, ahora.Location()); err != nil {
			return time.Time{}, false, err
		} else if ok {
			dia, tieneDia = t, true
		}
	}

	if !hayHora {
		if parte == "" {
			return time.Time{}, false, nil
		}
		hora, hayHora = horaDeParte(parte), true
	}
	if !tieneDia {
		// Hora sin día: hoy si todavía no pasó; si ya pasó, mañana.
		dia = hoy
		if !hoy.Add(time.Duration(hora) * time.Minute).After(ahora) {
			dia = hoy.AddDate(0, 0, 1)
		}
	}
	vence := dia.Add(time.Duration(hora) * time.Minute)
	if esDiaSemana && !vence.After(ahora) {
		// «el viernes a las 9» dicho el viernes a las 10: el del viernes que viene.
		vence = vence.AddDate(0, 0, 7)
	}
	return vence, true, nil
}

// indiceDia devuelve el número del día de la semana (domingo = 0) del nombre normalizado.
func indiceDia(nombre string) int {
	for i, d := range fechas.DiasSemana {
		if d == nombre {
			return i
		}
	}
	return 0
}

// horaDeParte es la hora que se toma cuando solo dicen la franja: mañana 9, mediodía 12, tarde 18, noche 21.
func horaDeParte(parte string) int {
	switch parte {
	case "manana", "madrugada":
		return 9 * 60
	case "mediodia":
		return 12 * 60
	case "tarde":
		return 18 * 60
	}
	return 21 * 60
}

// leerHora saca la hora del pedido, en minutos desde la medianoche. Sin marca (un número suelto) no cuenta.
func leerHora(p *palabras) (int, bool, error) {
	var g map[string]string
	for _, re := range []*regexp.Regexp{rHoraMarca, rHoraHs, rHoraSuf, rHoraReloj, rHoraMedia} {
		if g = p.buscar(re); g != nil {
			break
		}
	}
	if g == nil {
		return 0, false, nil
	}
	h, _ := strconv.Atoi(g["h"])
	min := 0
	if g["m"] != "" {
		min, _ = strconv.Atoi(g["m"])
	}
	switch g["media"] {
	case "media":
		min = 30
	case "cuarto":
		min = 15
	}
	switch g["suf"] {
	case "tarde":
		if h < 12 {
			h += 12
		}
	case "noche":
		if h < 12 {
			h += 12
		} else if h == 12 {
			h = 0
		}
	case "":
		if !p.reloj24 && h >= 1 && h <= 7 {
			h += 12
		}
	}
	return (h%24)*60 + min, true, nil
}

// leerFecha entiende «18/12», «14/2», «el 14 de febrero» o «el 18»: la próxima vez que cae esa fecha.
func leerFecha(p *palabras, hoy time.Time, loc *time.Location) (time.Time, bool, error) {
	var g map[string]string
	for _, re := range []*regexp.Regexp{rFechaMesK, rFechaBarraK, rFechaEl} {
		if g = p.buscar(re); g != nil {
			break
		}
	}
	if g == nil {
		return time.Time{}, false, nil
	}
	dia, _ := strconv.Atoi(g["d"])
	anio, mes := hoy.Year(), int(hoy.Month())
	conMes, conAnio := false, false
	if nombre := g["mes"]; nombre != "" {
		conMes = true
		if n, err := strconv.Atoi(nombre); err == nil {
			mes = n
		} else {
			if nombre == "setiembre" {
				nombre = "septiembre"
			}
			for i, m := range fechas.Meses {
				if m == nombre {
					mes = i + 1
				}
			}
		}
	}
	if g["anio"] != "" {
		conAnio = true
		anio, _ = strconv.Atoi(g["anio"])
		if anio < 100 {
			anio += 2000
		}
	}
	if !conMes && dia < hoy.Day() {
		// «el 3» dicho el 12: el mes que viene.
		mes++
	}
	if mes > 12 {
		mes -= 12
		anio++
	}
	t, ok := fechas.FechaValida(anio, time.Month(mes), dia, loc)
	if !ok {
		return time.Time{}, false, &Error{"Esa fecha no existe."}
	}
	if !conAnio && t.Before(hoy) {
		t, _ = fechas.FechaValida(anio+1, time.Month(mes), dia, loc)
	}
	return t, true, nil
}

// CuandoTexto describe un momento para las respuestas: «el viernes 18/12 a las 10:00». Agrega el año si no es
// el de ahora.
func CuandoTexto(t, ahora time.Time) string {
	s := fmt.Sprintf("el %s %02d/%02d", fechas.NombreDia(t), t.Day(), int(t.Month()))
	if t.Year() != ahora.Year() {
		s += fmt.Sprintf("/%d", t.Year())
	}
	return s + " a las " + Horario(t)
}

// Horario es la hora de t sin cero a la izquierda y con dos dígitos de minutos: «9:00», «18:30».
func Horario(t time.Time) string {
	return fmt.Sprintf("%d:%02d", t.Hour(), t.Minute())
}
