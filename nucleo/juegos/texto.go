package juegos

// Utilidades de texto: formato de WhatsApp, números en español y tiempos. Copian formato.js
// y las funciones auxiliares de economia.js (escritorio), para que los textos salgan iguales.

import (
	"fmt"
	"strconv"
	"strings"
)

// plano quita las marcas de formato (* _ ~ `) y colapsa los espacios, como formato.js.
func plano(t string) string {
	t = strings.NewReplacer("*", "", "_", "", "~", "", "`", "").Replace(t)
	return strings.Join(strings.Fields(t), " ")
}

func envolver(marca, t string) string {
	p := plano(t)
	if p == "" {
		return ""
	}
	return marca + p + marca
}

// negrita, cursiva y codigo envuelven el texto en la marca de WhatsApp (vacío si no hay texto).
func negrita(t string) string { return envolver("*", t) }
func cursiva(t string) string { return envolver("_", t) }
func codigo(t string) string  { return envolver("`", t) }

// cita pone "> " delante de cada renglón.
func cita(t string) string {
	lineas := strings.Split(t, "\n")
	for i, l := range lineas {
		lineas[i] = "> " + l
	}
	return strings.Join(lineas, "\n")
}

// titulo arma el encabezado de cada respuesta: » ⊹ `Titulo` ⊹
func titulo(t string) string { return "» ⊹ " + codigo(t) + " ⊹" }

// respuestaCon junta el encabezado y los renglones citados. Los renglones vacíos se descartan.
func respuestaCon(cabecera string, renglones ...string) string {
	partes := []string{titulo(cabecera)}
	for _, r := range renglones {
		if r != "" {
			partes = append(partes, cita(r))
		}
	}
	return strings.Join(partes, "\n")
}

// plata da el número con puntos de miles, como toLocaleString('es-AR') para enteros.
func plata(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// tiempo describe una espera en ms: "2 h 5 min", "3 min 4 s" o "9 s".
func tiempo(ms int64) string {
	seg := (ms + 999) / 1000 // redondeo hacia arriba, como Math.ceil
	h := seg / 3600
	m := (seg % 3600) / 60
	s := seg % 60
	switch {
	case h > 0:
		return fmt.Sprintf("%d h %d min", h, m)
	case m > 0:
		return fmt.Sprintf("%d min %d s", m, s)
	default:
		return fmt.Sprintf("%d s", s)
	}
}

// normalizarID quita el sufijo de dispositivo: "5491112345678:12@s.whatsapp.net" -> "5491112345678@s.whatsapp.net".
func normalizarID(jid string) string {
	at := strings.Index(jid, "@")
	if at < 0 {
		return jid
	}
	usuario := jid[:at]
	if c := strings.LastIndex(usuario, ":"); c >= 0 && c < len(usuario)-1 && soloDigitos(usuario[c+1:]) {
		usuario = usuario[:c]
	}
	return usuario + jid[at:]
}

// arroba es la mención visible: "@" + la parte de usuario del ID (sin el dominio).
func arroba(id string) string {
	n := normalizarID(id)
	if i := strings.Index(n, "@"); i >= 0 {
		n = n[:i]
	}
	return "@" + n
}

func soloDigitos(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// cantidadDe entiende "500", "1.500", "2k", "1,5m" o "todo" (el total). ok=false si no se entiende.
func cantidadDe(escrito string, total int64) (int64, bool) {
	t := strings.ToLower(strings.TrimSpace(escrito))
	if t == "todo" || t == "all" || t == "toda" {
		return total, true
	}
	if t == "" {
		return 0, false
	}
	sufijo := int64(1)
	switch t[len(t)-1] {
	case 'k':
		sufijo, t = 1000, t[:len(t)-1]
	case 'm':
		sufijo, t = 1000000, t[:len(t)-1]
	}
	if t == "" || t[0] < '0' || t[0] > '9' {
		return 0, false
	}
	// con sufijo se admite una coma decimal ("1,5k"); sin sufijo, puntos y comas son separadores
	if sufijo != 1 {
		t = strings.Replace(t, ",", ".", 1)
		f, err := strconv.ParseFloat(t, 64)
		if err != nil {
			return 0, false
		}
		return int64(f * float64(sufijo)), true
	}
	t = strings.NewReplacer(".", "", ",", "").Replace(t)
	if !soloDigitos(t) {
		return 0, false
	}
	n, err := strconv.ParseInt(t, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}
