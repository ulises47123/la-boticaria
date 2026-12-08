package bot

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// Asistente es lo que el bot necesita del motor de IA (paquete ia). *ia.Motor lo implementa.
type Asistente interface {
	Responder(ctx context.Context, usuarioID, nombreUsuario, texto string) (string, error)
	Activo() bool
	Nombre() string
}

// Textos y límites de /mica (los de mica.js).
const (
	comandoMica    = "mica"
	maxPreguntaIA  = 400
	tiempoIA       = 4 * time.Minute // varias claves, cada una hasta 45 s
	textoMicaVacia = "Escribí algo después de /mica, por ejemplo: /mica Hola, ¿cómo estás?"
	textoMicaLarga = "Tu pregunta es muy larga: como máximo son 400 caracteres."
	textoMicaFalla = "*No pude responder ahora.*"
)

// micaPatron arma la expresión de /mica: el prefijo, "mica" o el nombre del asistente (en minúsculas),
// y después espacio o fin. Mismo criterio que patronDe de comandos.js (^[prefijos](?:nombres)(?=\s|$)).
func micaPatron(prefijos []string, nombre string) *regexp.Regexp {
	if len(prefijos) == 0 {
		prefijos = PrefijosPorDefecto
	}
	nombres := []string{comandoMica}
	if n := strings.ToLower(strings.TrimSpace(nombre)); n != "" && n != comandoMica {
		nombres = append(nombres, regexp.QuoteMeta(n))
	}
	return regexp.MustCompile(`(?i)^` + alternativas(prefijos) + `(?:` + strings.Join(nombres, "|") + `)(?:\s+([\s\S]*))?$`)
}

// interpretarMica devuelve la pregunta si el texto es un comando /mica (o /<nombre>).
func interpretarMica(texto, nombre string, prefijos []string) (string, bool) {
	r := micaPatron(prefijos, nombre).FindStringSubmatch(strings.TrimSpace(texto))
	if r == nil {
		return "", false
	}
	return strings.TrimSpace(r[1]), true
}

// numeroDe devuelve el número de teléfono del remitente. Si WhatsApp lo manda como LID, usa el
// número alternativo que da whatsmeow (SenderAlt); si no hay, el LID.
func numeroDe(e *events.Message) string {
	s := e.Info.Sender
	if s.User == "" {
		return e.Info.Chat.User
	}
	if s.Server == types.HiddenUserServer {
		if alt := e.Info.SenderAlt; alt.User != "" && alt.Server == types.DefaultUserServer {
			return alt.User
		}
	}
	return s.User
}

// comandoMica responde a /mica <pregunta> citando el mensaje. El nombre que va al motor es el
// PushName de WhatsApp; el ID es el número. No envía presencia ni marca nada como leído.
func (b *Bot) comandoMica(e *events.Message, pregunta string) string {
	if pregunta == "" {
		b.responder(e, textoMicaVacia)
		return "uso"
	}
	if utf8.RuneCountInString(pregunta) > maxPreguntaIA {
		b.responder(e, textoMicaLarga)
		return "uso"
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoIA)
	defer cancelar()
	respuesta, err := b.ia.Responder(ctx, numeroDe(e), e.Info.PushName, pregunta)
	if err != nil {
		if texto, ok := textoUsuario(err); ok {
			b.responder(e, texto)
			return "error_usuario"
		}
		log.Printf("[bot] mica: %v", err)
		b.responder(e, textoMicaFalla)
		return "error"
	}
	b.responder(e, fmt.Sprintf("💬 *%s:* %s", b.ia.Nombre(), respuesta))
	return "ok"
}

// iaActiva dice si hay un asistente y está encendido. Con IA apagada el comando se ignora en silencio.
func (b *Bot) iaActiva() bool {
	return b.ia != nil && b.ia.Activo()
}
