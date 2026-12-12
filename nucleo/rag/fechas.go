package rag

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ventana es el momento por el que preguntan: un día, o una parte del día u hora dentro de un día.
type ventana struct {
	ini   time.Time
	fin   time.Time
	parte bool
}

var (
	meses = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre",
		"octubre", "noviembre", "diciembre"}
	diasSemana   = []string{"domingo", "lunes", "martes", "miercoles", "jueves", "viernes", "sabado"}
	antesDeParte = []string{"a la ", "por la ", "de la ", "en la ", "esta ", "a "}

	rManana      = regexp.MustCompile(`\bmanana\b`)
	rTemprano    = regexp.MustCompile(`\btemprano\b`)
	rTarde       = regexp.MustCompile(`\b(tarde|tardecita|siesta)\b`)
	rNoche       = regexp.MustCompile(`\bnoche\b`)
	rMediodia    = regexp.MustCompile(`\bmediodia\b`)
	rHoy         = regexp.MustCompile(`\bhoy\b`)
	rEstaParte   = regexp.MustCompile(`\besta (noche|tarde|manana|siesta)\b`)
	rDiaSemana   = regexp.MustCompile(`\b(domingo|lunes|martes|miercoles|jueves|viernes|sabado)s?\b`)
	rFinde       = regexp.MustCompile(`\b(finde|fin de semana)\b`)
	rViene       = regexp.MustCompile(`\b(que viene|proximo|otro)\b`)
	rFechaBarra  = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})\b`)
	rFechaMes    = regexp.MustCompile(`\b(\d{1,2}) de (` + strings.Join(meses, "|") + `|setiembre)\b`)
	rFechaEl     = regexp.MustCompile(`\bel (?:dia )?(\d{1,2})\b`)
	rHoraALas    = regexp.MustCompile(`\b(?:a las?|tipo(?: las?)?|eso de las?|como a las?) (\d{1,2})(?:[:.](\d{2}))?`)
	rHoraReloj   = regexp.MustCompile(`\b(\d{1,2})[:.](\d{2})\b`)
	rHoraHs      = regexp.MustCompile(`\b(\d{1,2}) ?(?:hs|horas)\b`)
	rDeManana    = regexp.MustCompile(`^ ?(de la manana|am\b|a\.m)`)
	rDeTarde     = regexp.MustCompile(`^ ?(de la (tarde|noche)|pm\b|p\.m)`)
	rFechaBarraK = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})(?:/(\d{4}|\d{2}))?\b`)
	rFechaMesK   = regexp.MustCompile(`\b(\d{1,2}) de (` + strings.Join(meses, "|") + `|setiembre)(?: de (\d{4}))?\b`)
	rFechaIso    = regexp.MustCompile(`\b(\d{4})-(\d{1,2})-(\d{1,2})\b`)
)

const maxDiasConsulta = 62

// inicioDia devuelve las 00:00 del día de t, en la zona de t.
func inicioDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// fechaValida construye una fecha y comprueba que exista (31/02 no existe).
func fechaValida(anio int, mes time.Month, dia int, loc *time.Location) (time.Time, bool) {
	t := time.Date(anio, mes, dia, 0, 0, 0, 0, loc)
	return t, t.Day() == dia && t.Month() == mes
}

// precedida dice si el texto antes de la posición idx termina en alguno de los prefijos.
func precedida(t string, idx int, prefijos []string) bool {
	antes := t[:idx]
	for _, p := range prefijos {
		if strings.HasSuffix(antes, p) {
			return true
		}
	}
	return false
}

// hayFuera dice si alguna coincidencia de re no viene precedida de ninguno de los prefijos.
func hayFuera(t string, re *regexp.Regexp, prefijos []string) bool {
	for _, m := range re.FindAllStringIndex(t, -1) {
		if !precedida(t, m[0], prefijos) {
			return true
		}
	}
	return false
}

// leerVentana entiende de qué día y horario habla un texto, sin IA. Devuelve false si no nombra ningún
// momento. Las fechas relativas se calculan desde ahora (en su zona horaria).
func leerVentana(texto string, ahora time.Time) (ventana, bool) {
	t := plano(texto, false)
	hoy := inicioDia(ahora)
	loc := ahora.Location()

	mananaParte, mananaDia := false, false
	for _, m := range rManana.FindAllStringIndex(t, -1) {
		if precedida(t, m[0], antesDeParte) {
			mananaParte = true
		} else {
			mananaDia = true
		}
	}
	if rTemprano.MatchString(t) {
		mananaParte = true
	}
	tarde := hayFuera(t, rTarde, []string{"mas ", "buenas ", "muy ", "es ", "llego ", "tan "})
	noche := hayFuera(t, rNoche, []string{"buenas ", "buena "})
	mediodia := rMediodia.MatchString(t)
	hora, hayHora := leerHora(t)

	dias := 1
	var base time.Time
	hayBase := true
	switch {
	case strings.Contains(t, "pasado manana"):
		base = hoy.AddDate(0, 0, 2)
	case rHoy.MatchString(t) || rEstaParte.MatchString(t):
		base = hoy
	case mananaDia:
		base = hoy.AddDate(0, 0, 1)
	case rFinde.MatchString(t):
		wd := int(hoy.Weekday())
		if wd == 0 {
			base = hoy
		} else {
			dias = 2
			base = hoy.AddDate(0, 0, 6-wd)
		}
	case rDiaSemana.MatchString(t):
		nombre := rDiaSemana.FindStringSubmatch(t)[1]
		pedido := 0
		for i, d := range diasSemana {
			if d == nombre {
				pedido = i
			}
		}
		dif := (pedido - int(hoy.Weekday()) + 7) % 7
		if dif == 0 && rViene.MatchString(t) {
			dif = 7
		}
		base = hoy.AddDate(0, 0, dif)
	default:
		var ok bool
		base, ok = leerFecha(t, hoy, loc)
		hayBase = ok
	}

	hayParte := mananaParte || tarde || noche || mediodia || hayHora
	if !hayBase {
		if !hayParte {
			return ventana{}, false
		}
		base = hoy
	}

	var desde, hasta int
	switch {
	case hayHora:
		desde, hasta = hora, minimo(hora+120, 24*60)
	case mediodia:
		desde, hasta = 12*60, 14*60
	case mananaParte:
		desde, hasta = 6*60, 12*60
	case tarde:
		desde, hasta = 13*60, 20*60
	case noche:
		desde, hasta = 20*60, 24*60
	default:
		desde, hasta = 0, 24*60
	}
	v := ventana{ini: base.Add(time.Duration(desde) * time.Minute), parte: hayParte}
	if hayParte {
		v.fin = base.Add(time.Duration(hasta) * time.Minute)
	} else {
		v.fin = base.AddDate(0, 0, dias)
	}
	return v, true
}

func minimo(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// leerHora devuelve los minutos desde la medianoche de una hora mencionada, o false. «a las 6» sin más se
// toma como 18:00.
func leerHora(t string) (int, bool) {
	var m []int
	for _, re := range []*regexp.Regexp{rHoraALas, rHoraReloj, rHoraHs} {
		if m = re.FindStringSubmatchIndex(t); m != nil {
			break
		}
	}
	if m == nil {
		return 0, false
	}
	h, _ := strconv.Atoi(t[m[2]:m[3]])
	min := 0
	if len(m) > 4 && m[4] >= 0 {
		min, _ = strconv.Atoi(t[m[4]:m[5]])
	}
	if h > 24 || min > 59 {
		return 0, false
	}
	resto := t[m[1]:]
	if len(resto) > 22 {
		resto = resto[:22]
	}
	deManana := rDeManana.MatchString(resto)
	deTarde := rDeTarde.MatchString(resto)
	if h < 12 && (deTarde || (!deManana && h >= 1 && h <= 7)) {
		h += 12
	}
	if h == 24 {
		h = 0
	}
	return h*60 + min, true
}

// leerFecha entiende «14/2», «14 de febrero» o «el 25»: la próxima vez que cae esa fecha.
func leerFecha(t string, hoy time.Time, loc *time.Location) (time.Time, bool) {
	dia, mes, conMes := 0, 0, false
	if m := rFechaBarra.FindStringSubmatch(t); m != nil {
		dia, _ = strconv.Atoi(m[1])
		mes, _ = strconv.Atoi(m[2])
		mes--
		conMes = true
	} else if m := rFechaMes.FindStringSubmatch(t); m != nil {
		dia, _ = strconv.Atoi(m[1])
		nombre := m[2]
		if nombre == "setiembre" {
			nombre = "septiembre"
		}
		for i, n := range meses {
			if n == nombre {
				mes = i
			}
		}
		conMes = true
	} else if m := rFechaEl.FindStringSubmatchIndex(t); m != nil {
		if sig := t[m[1]:]; strings.HasPrefix(sig, ":") || strings.HasPrefix(sig, "/") ||
			(strings.HasPrefix(sig, ".") && len(sig) > 1 && sig[1] >= '0' && sig[1] <= '9') {
			return time.Time{}, false
		}
		dia, _ = strconv.Atoi(t[m[2]:m[3]])
	} else {
		return time.Time{}, false
	}
	if dia < 1 || dia > 31 || (conMes && (mes < 0 || mes > 11)) {
		return time.Time{}, false
	}
	anio, mesActual := hoy.Year(), hoy.Month()
	if conMes {
		r, ok := fechaValida(anio, time.Month(mes+1), dia, loc)
		if !ok {
			return time.Time{}, false
		}
		if r.Before(hoy) {
			r, ok = fechaValida(anio+1, time.Month(mes+1), dia, loc)
		}
		return r, ok
	}
	if dia < hoy.Day() {
		return fechaValida(anio, mesActual+1, dia, loc)
	}
	return fechaValida(anio, mesActual, dia, loc)
}

// diasCubiertos devuelve el 00:00 de cada día que toca la ventana (como mucho 62).
func diasCubiertos(v ventana) []time.Time {
	primero := inicioDia(v.ini)
	ultimo := v.fin.Add(-time.Nanosecond)
	if ultimo.Before(v.ini) {
		ultimo = v.ini
	}
	var out []time.Time
	for d := primero; !d.After(ultimo) && len(out) < maxDiasConsulta; d = d.AddDate(0, 0, 1) {
		out = append(out, d)
	}
	return out
}

// clavesDeDias devuelve las claves MM-DD y AAAA-MM-DD de esos días, para cruzarlas con las fechas de los
// fragmentos.
func clavesDeDias(dias []time.Time) map[string]bool {
	out := map[string]bool{}
	for _, d := range dias {
		out[d.Format("01-02")] = true
		out[d.Format("2006-01-02")] = true
	}
	return out
}

// fechasDe devuelve las fechas de un texto normalizadas: MM-DD, y AAAA-MM-DD si traía año. Los renglones
// «lunes 3», sin mes, no tienen fecha normalizada.
func fechasDe(texto string) []string {
	t := plano(texto, false)
	var out []string
	vistas := map[string]bool{}
	agregar := func(anio, mes, dia int) {
		if _, ok := fechaValida(2000, time.Month(mes), dia, time.UTC); !ok {
			return
		}
		claves := []string{fmt.Sprintf("%02d-%02d", mes, dia)}
		if anio > 0 {
			claves = append(claves, fmt.Sprintf("%04d-%02d-%02d", anio, mes, dia))
		}
		for _, c := range claves {
			if !vistas[c] {
				vistas[c] = true
				out = append(out, c)
			}
		}
	}
	for _, m := range rFechaBarraK.FindAllStringSubmatch(t, -1) {
		dia, _ := strconv.Atoi(m[1])
		mes, _ := strconv.Atoi(m[2])
		anio := 0
		if m[3] != "" {
			anio, _ = strconv.Atoi(m[3])
			if len(m[3]) == 2 {
				anio += 2000
			}
		}
		agregar(anio, mes, dia)
	}
	for _, m := range rFechaMesK.FindAllStringSubmatch(t, -1) {
		dia, _ := strconv.Atoi(m[1])
		nombre := m[2]
		if nombre == "setiembre" {
			nombre = "septiembre"
		}
		mes := 0
		for i, n := range meses {
			if n == nombre {
				mes = i + 1
			}
		}
		anio := 0
		if m[3] != "" {
			anio, _ = strconv.Atoi(m[3])
		}
		agregar(anio, mes, dia)
	}
	for _, m := range rFechaIso.FindAllStringSubmatch(t, -1) {
		anio, _ := strconv.Atoi(m[1])
		mes, _ := strconv.Atoi(m[2])
		dia, _ := strconv.Atoi(m[3])
		agregar(anio, mes, dia)
	}
	return out
}
