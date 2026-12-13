// Mis notas en el bot: /nota agrega una nota desde WhatsApp (solo el dueño, en cualquier chat) y las respuestas
// de /<asistente> usan las notas que aplican a ese chat. El filtro por tipo lo hace el paquete rag; acá solo se
// decide si quien pregunta es el dueño en su chat «Yo».
package bot

import (
	"context"
	"log"
	"regexp"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ia"
)

// Hallazgo es un fragmento de Mis notas que se encontró para una pregunta. Personal dice si la fuente es personal
// (en ese caso la charla va a la memoria aparte del chat).
type Hallazgo struct {
	Fuente   string
	Texto    string
	Personal bool
}

// Notas es lo que el bot necesita de Mis notas. Lo implementa el puente de main.go sobre *rag.Base. Puede ser
// nil: entonces no hay notas y /nota no responde.
type Notas interface {
	// Activo dice si "Mis notas" está encendido. Apagado: no se lee ni se escribe nada.
	Activo() bool
	// Contexto devuelve las notas que aplican a la pregunta. personal dice si quien pregunta es el dueño en su
	// chat «Yo»: solo entonces entran las notas personales.
	Contexto(ctx context.Context, personal bool, pregunta string, ahora time.Time) ([]Hallazgo, error)
	// AgregarNota guarda una nota del tipo "personal" o "publica".
	AgregarNota(tipo, texto string) error
}

// Textos de /nota.
const (
	textoNotaVacia    = "Escribí la nota después del comando: /nota comprar pan el viernes"
	textoNotaFalla    = "No pude guardar la nota."
	textoNotaPersonal = "Anotado (personal)."
	textoNotaPublica  = "Anotado (pública: la puede consultar cualquiera)."
	textoNotasFalla   = "*No pude leer tus notas ahora.*"
	tipoNotaPersonal  = "personal"
	tipoNotaPublica   = "publica"
)

// reNotaPublica reconoce «publica» o «pública» como primera palabra de /nota.
var reNotaPublica = regexp.MustCompile(`(?i)^(publica|pública)(?:\s+([\s\S]*))?$`)

// interpretarNota separa el tipo de la nota del texto: «publica <texto>» es pública; cualquier otra cosa, personal.
func interpretarNota(texto string) (tipo, cuerpo string) {
	t := strings.TrimSpace(texto)
	if r := reNotaPublica.FindStringSubmatch(t); r != nil {
		return tipoNotaPublica, strings.TrimSpace(r[2])
	}
	return tipoNotaPersonal, t
}

// esDueno dice si el mensaje lo mandó la cuenta vinculada (no los administradores).
func (b *Bot) esDueno(e *events.Message) bool {
	if e.Info.IsFromMe {
		return true
	}
	r := remitenteDe(e).ToNonAD().String()
	for _, yo := range b.envio.Identidades() {
		if yo.User != "" && yo.ToNonAD().String() == r {
			return true
		}
	}
	return false
}

// esChatPropio dice si el chat es el chat «Yo» (la cuenta escribiéndose a sí misma).
func (b *Bot) esChatPropio(e *events.Message) bool {
	if !e.Info.IsFromMe || e.Info.IsGroup {
		return false
	}
	chat := e.Info.Chat.ToNonAD().String()
	for _, yo := range b.envio.Identidades() {
		if yo.User != "" && yo.ToNonAD().String() == chat {
			return true
		}
	}
	return false
}

// notasActivas dice si hay notas y "Mis notas" está encendido.
func (b *Bot) notasActivas() bool {
	return b.notas != nil && b.notas.Activo()
}

// puedeNota: /nota lo usa solo el dueño, con "Mis notas" encendido.
func (b *Bot) puedeNota(e *events.Message) bool {
	return b.esDueno(e) && b.notasActivas()
}

// comandoNota implementa /nota [publica] <texto>: guarda la nota (personal por defecto, pública con «publica»).
func (b *Bot) comandoNota(e *events.Message, texto string) string {
	tipo, cuerpo := interpretarNota(texto)
	if cuerpo == "" {
		b.responder(e, textoNotaVacia)
		return "uso"
	}
	return b.guardarNota(e, tipo, cuerpo)
}

// guardarNota guarda una nota del tipo dado y responde la confirmación. Lo usan /nota y la herramienta crear_nota
// de la IA (que siempre guarda personal, sin interpretar «publica» en el texto).
func (b *Bot) guardarNota(e *events.Message, tipo, cuerpo string) string {
	if err := b.notas.AgregarNota(tipo, cuerpo); err != nil {
		log.Printf("[bot] nota: %v", err)
		b.responder(e, textoNotaFalla)
		return "error"
	}
	if tipo == tipoNotaPublica {
		b.responder(e, textoNotaPublica)
	} else {
		b.responder(e, textoNotaPersonal)
	}
	return "ok"
}

// notasDePregunta devuelve las notas que aplican a la pregunta en este chat, en el formato de la IA. Sin notas
// encendidas, o si ninguna aplica, devuelve vacío y la IA responde como siempre.
func (b *Bot) notasDePregunta(ctx context.Context, e *events.Message, pregunta string) ([]ia.Nota, error) {
	if !b.notasActivas() {
		return nil, nil
	}
	personal := b.esDueno(e) && b.esChatPropio(e)
	hs, err := b.notas.Contexto(ctx, personal, pregunta, b.reloj())
	if err != nil {
		return nil, err
	}
	out := make([]ia.Nota, 0, len(hs))
	for _, h := range hs {
		out = append(out, ia.Nota{Fuente: h.Fuente, Texto: h.Texto, Personal: h.Personal})
	}
	return out, nil
}
