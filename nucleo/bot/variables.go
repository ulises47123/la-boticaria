// Variables de la IA: el modelo no ve los enlaces ni los archivos, solo nombres como {link1} o {imagen}.
// El bot elige la herramienta que pidió el modelo y cambia cada nombre por lo que hay en el mensaje.
package bot

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
)

// reEnlaceOculto reconoce lo que se le oculta a la IA: URLs con http(s), las que empiezan con "www." y las
// escritas sin nada adelante pero con ruta (vm.tiktok.com/abc). No toma correos: "@" no entra en el dominio.
var reEnlaceOculto = regexp.MustCompile(`(?i)(?:\bhttps?://|\bwww\.)\S+|\b(?:[a-z0-9-]+\.)+[a-z]{2,}/\S*`)

// reVariable reconoce una variable escrita por el modelo, con llaves.
var reVariable = regexp.MustCompile(`(?i)\{\s*(link\d*|imagen|video|sticker)\s*\}`)

// variables es lo que hay detrás de los nombres que ve la IA en un mensaje.
type variables struct {
	enlaces []string // enlaces[0] es link1
	medio   string   // "imagen", "video", "sticker" o "" si no hay archivo
}

// agregar guarda el enlace (una sola vez) y devuelve su variable.
func (v *variables) agregar(enlace string) string {
	for i, x := range v.enlaces {
		if x == enlace {
			return "link" + strconv.Itoa(i+1)
		}
	}
	v.enlaces = append(v.enlaces, enlace)
	return "link" + strconv.Itoa(len(v.enlaces))
}

// ocultar cambia cada enlace del texto por su variable. La puntuación final queda en el texto.
func (v *variables) ocultar(texto string) string {
	return reEnlaceOculto.ReplaceAllStringFunc(texto, func(m string) string {
		enlace := strings.TrimRight(m, ".,;:!?)]}»\"'")
		cola := m[len(enlace):]
		if !strings.Contains(strings.ToLower(enlace), "://") {
			enlace = "https://" + enlace
		}
		return "{" + v.agregar(enlace) + "}" + cola
	})
}

// enlace devuelve la URL de la variable ("link1", "{link1}" o "link" si hay uno solo).
func (v variables) enlace(nombre string) (string, bool) {
	n := strings.ToLower(strings.Trim(strings.TrimSpace(nombre), "{} "))
	if n == "link" && len(v.enlaces) == 1 {
		return v.enlaces[0], true
	}
	i, err := strconv.Atoi(strings.TrimPrefix(n, "link"))
	if !strings.HasPrefix(n, "link") || err != nil || i < 1 || i > len(v.enlaces) {
		return "", false
	}
	return v.enlaces[i-1], true
}

// restaurar vuelve a poner los enlaces en un texto que dictó la IA (una nota, un recordatorio).
func (v variables) restaurar(texto string) string {
	return reVariable.ReplaceAllStringFunc(texto, func(m string) string {
		if u, ok := v.enlace(m); ok {
			return u
		}
		return m
	})
}

// nombrar cambia las variables que el modelo repitió en su respuesta por palabras.
func nombrar(texto string) string {
	return reVariable.ReplaceAllStringFunc(texto, func(m string) string {
		switch n := strings.ToLower(strings.Trim(m, "{} ")); n {
		case "imagen":
			return "la imagen"
		case "video":
			return "el video"
		case "sticker":
			return "el sticker"
		default:
			return "el enlace"
		}
	})
}

// prepararVariables arma lo que se le manda a la IA: la pregunta con los enlaces ocultos y, si hay algo en el
// mensaje o en el citado que no quedó nombrado en ella, una línea que dice qué variables hay.
func prepararVariables(contenido *waE2E.Message, id, pregunta string) (string, variables) {
	var v variables
	texto := v.ocultar(pregunta)
	enPregunta := len(v.enlaces)
	v.ocultar(textoDe(citadoDe(contenido)))

	var hay []string
	for i := enPregunta; i < len(v.enlaces); i++ {
		hay = append(hay, fmt.Sprintf("{link%d} (enlace del mensaje citado)", i+1))
	}
	if medio, ok := buscarMedio(contenido, id); ok {
		v.medio = medio.Tipo
		if medio.Contenido.GetStickerMessage() != nil {
			v.medio = "sticker"
		}
		hay = append(hay, "{"+v.medio+"}")
	}
	if len(hay) > 0 {
		texto += "\n[Variables del mensaje: " + strings.Join(hay, ", ") + "]"
	}
	return texto, v
}
