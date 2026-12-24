package bot

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"laboticaria/nucleo/medios"
)

const textoBanderasSa = "Las que hay son:\n/sa -c  recorta en círculo\n" +
	"/sa -l  recorta por dentro del rectángulo que dibujaste en el video\n" +
	"/sa -f  saca el fondo de un solo color y recorta al ras"

// banderasSa lee las banderas de /sa. El teclado del celular a veces cambia "-" por una raya
// larga, así que también valen. desconocida es la primera bandera que no existe ("" si no hay).
func banderasSa(resto string) (r medios.Recorte, desconocida string) {
	for _, palabra := range strings.Fields(resto) {
		letra := strings.TrimLeft(palabra, "-–—")
		if letra == palabra {
			continue // no es una bandera (texto o enlace)
		}
		if primera, _ := utf8.DecodeRuneInString(letra); !unicode.IsLetter(primera) {
			continue // un guion solo, "-1", ":-)"...: es texto
		}
		switch strings.ToLower(letra) {
		case "c":
			r.Circulo = true
		case "l":
			r.Rectangulo = true
		case "f":
			r.SinFondo = true
		default:
			return r, palabra
		}
	}
	return r, ""
}

// claveRecorte distingue pedidos del mismo video con banderas distintas.
func claveRecorte(r medios.Recorte) string {
	clave := ""
	if r.Circulo {
		clave += "c"
	}
	if r.Rectangulo {
		clave += "l"
	}
	if r.SinFondo {
		clave += "f"
	}
	return clave
}
