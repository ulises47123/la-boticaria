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

	"laboticaria/nucleo/ia"
)

// Asistente es lo que el bot necesita del motor de IA (paquete ia). *ia.Motor lo implementa.
type Asistente interface {
	Responder(ctx context.Context, chatID, usuarioID, nombreUsuario, texto string) (string, error)
	// ResponderConHerramientas contesta con las notas que aplican al chat y, si hay herramientas, la IA puede
	// pedir una acción (sin herramientas y sin notas, responde como Responder).
	ResponderConHerramientas(ctx context.Context, chatID, usuarioID, nombreUsuario, texto string, notas []ia.Nota, herramientas []string) (ia.Respuesta, error)
	Activo() bool
	Nombre() string
	Prompts() []ia.Prompt
	PromptActivo() string
	PromptDeChat(chatID string) (string, bool)
	AsignarPromptChat(chatID, promptID, nombre string) error
}

// Textos y límites de /mica (los de mica.js).
const (
	comandoMica    = "mica"
	maxPreguntaIA  = 400
	tiempoIA       = 4 * time.Minute // varias claves, cada una hasta 45 s
	textoMicaVacia = "Escribí algo después de /mica, por ejemplo: /mica Hola, ¿cómo estás?"
	textoMicaLarga = "Tu pregunta es muy larga: como máximo son 400 caracteres."
	textoMicaFalla = "*No pude responder ahora.*"
	// Textos de /mica modo.
	textoModoSinPermiso = "Solo los administradores pueden cambiar el modo."
	textoModoNoEncontro = "No encontré ese prompt. Escribí solo /%s modo para ver la lista."
	textoModoAsignado   = "Listo: en este chat %s usa el prompt *%s*."
	textoModoGeneral    = "Listo: en este chat %s vuelve al prompt general."
)

// reModo reconoce "modo" como primera palabra después de /mica (o del nombre del asistente).
var reModo = regexp.MustCompile(`(?i)^modo(?:\s+([\s\S]*))?$`)

// interpretarModo devuelve lo que sigue a "modo" si la pregunta es un comando de modo.
func interpretarModo(pregunta string) (string, bool) {
	r := reModo.FindStringSubmatch(strings.TrimSpace(pregunta))
	if r == nil {
		return "", false
	}
	return strings.TrimSpace(r[1]), true
}

// claveChat es el JID del chat sin dispositivo: la clave de la asignación de prompt por chat.
func claveChat(e *events.Message) string {
	return e.Info.Chat.ToNonAD().String()
}

// nombreDeChat es el nombre que se guarda con la asignación: el del grupo, o el PushName en un chat
// privado de otra persona (en un chat privado escrito desde la cuenta, el PushName es el propio).
func (b *Bot) nombreDeChat(e *events.Message) string {
	if e.Info.IsGroup {
		return b.nombreGrupo(e.Info.Chat)
	}
	if e.Info.IsFromMe {
		return ""
	}
	return e.Info.PushName
}

// normalizarBusqueda pasa a minúsculas, saca las tildes y compacta los espacios, para buscar prompts.
func normalizarBusqueda(s string) string {
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	return strings.Join(strings.Fields(r.Replace(strings.ToLower(s))), " ")
}

// buscarPromptPorTexto busca un prompt por id (exacto) o por nombre, sin importar mayúsculas ni tildes.
func buscarPromptPorTexto(prompts []ia.Prompt, texto string) (ia.Prompt, bool) {
	for _, p := range prompts {
		if p.ID == texto {
			return p, true
		}
	}
	buscado := normalizarBusqueda(texto)
	for _, p := range prompts {
		if normalizarBusqueda(p.Nombre) == buscado {
			return p, true
		}
	}
	return ia.Prompt{}, false
}

// nombreDePrompt devuelve el nombre del prompt con ese id (o el id si no se encuentra).
func nombreDePrompt(prompts []ia.Prompt, id string) string {
	for _, p := range prompts {
		if p.ID == id {
			return p.Nombre
		}
	}
	return id
}

// textoModoActual dice qué prompt usa el chat y lista los disponibles.
func (b *Bot) textoModoActual(chat string) string {
	prompts := b.ia.Prompts()
	var sb strings.Builder
	if id, ok := b.ia.PromptDeChat(chat); ok {
		fmt.Fprintf(&sb, "Modo de este chat: *%s*.", nombreDePrompt(prompts, id))
	} else {
		fmt.Fprintf(&sb, "Modo de este chat: general (*%s*).", nombreDePrompt(prompts, b.ia.PromptActivo()))
	}
	sb.WriteString("\nPrompts disponibles:")
	for _, p := range prompts {
		fmt.Fprintf(&sb, "\n- %s (%s)", p.Nombre, p.ID)
	}
	fmt.Fprintf(&sb, "\nPara cambiarlo: /%s modo <nombre o id>. Para volver al general: /%s modo general.", b.nombreComando(), b.nombreComando())
	return sb.String()
}

// nombreComando es el nombre del asistente en minúsculas (el que sirve de comando), o "mica".
func (b *Bot) nombreComando() string {
	if n := strings.ToLower(strings.TrimSpace(b.ia.Nombre())); n != "" {
		return n
	}
	return comandoMica
}

// comandoMicaModo implementa "/mica modo" (sin argumento: muestra el modo del chat) y
// "/mica modo <prompt>" (lo asigna a este chat; "normal" o "general" lo quita). Solo el dueño de la
// cuenta y los administradores pueden cambiarlo. Devuelve el resultado para el registro.
func (b *Bot) comandoMicaModo(e *events.Message, arg string) string {
	chat := claveChat(e)
	if arg == "" {
		b.responder(e, b.textoModoActual(chat))
		return "ok"
	}
	if !b.puedeAdministrar(e) {
		b.responder(e, textoModoSinPermiso)
		return "uso"
	}
	if q := normalizarBusqueda(arg); q == "normal" || q == "general" {
		if err := b.ia.AsignarPromptChat(chat, "", ""); err != nil {
			log.Printf("[bot] mica modo: %v", err)
			return "error"
		}
		b.responder(e, fmt.Sprintf(textoModoGeneral, b.ia.Nombre()))
		return "ok"
	}
	p, ok := buscarPromptPorTexto(b.ia.Prompts(), arg)
	if !ok {
		b.responder(e, fmt.Sprintf(textoModoNoEncontro, b.nombreComando()))
		return "uso"
	}
	if err := b.ia.AsignarPromptChat(chat, p.ID, b.nombreDeChat(e)); err != nil {
		log.Printf("[bot] mica modo: %v", err)
		b.responder(e, textoMicaFalla)
		return "error"
	}
	b.responder(e, fmt.Sprintf(textoModoAsignado, b.ia.Nombre(), p.Nombre))
	return "ok"
}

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
// PushName de WhatsApp; el ID es el número. No envía presencia ni marca nada como leído. Si la IA pide una
// herramienta, el texto (si hay) se manda primero y después se ejecuta la acción (una sola por mensaje).
func (b *Bot) comandoMica(e *events.Message, pregunta string, rx *reaccion) string {
	if arg, esModo := interpretarModo(pregunta); esModo {
		return b.comandoMicaModo(e, arg)
	}
	if pregunta == "" {
		b.responder(e, textoMicaVacia)
		return "uso"
	}
	if utf8.RuneCountInString(pregunta) > maxPreguntaIA {
		b.responder(e, textoMicaLarga)
		return "uso"
	}
	// Atajo sin IA: un pedido claro («bajá este link https://...», «haceme un sticker» respondiendo a una
	// imagen) se ejecuta directo. Es más rápido, no gasta consultas y no depende de que el modelo coopere.
	contenido := events.UnwrapMessage(e.RawMessage)
	// Desde acá, a la IA (y a la búsqueda en las notas) le llegan variables en lugar de los enlaces.
	oculta, vars := prepararVariables(contenido, e.Info.ID, pregunta)
	if acc := b.intencionDirecta(e, pregunta); acc != nil {
		return b.ejecutarAccion(e, contenido, vars, *acc, rx)
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoIA)
	defer cancelar()
	notas, err := b.notasDePregunta(ctx, e, vars.ocultar(pregunta))
	if err != nil {
		log.Printf("[bot] mica notas: %v", err)
		b.responder(e, textoNotasFalla)
		return "error"
	}
	herramientas := b.herramientasPara(e)
	r, err := b.ia.ResponderConHerramientas(ctx, claveChat(e), numeroDe(e), e.Info.PushName, oculta, notas, herramientas)
	if err != nil {
		if texto, ok := textoUsuario(err); ok {
			b.responder(e, texto)
			return "error_usuario"
		}
		log.Printf("[bot] mica: %v", err)
		b.responder(e, textoMicaFalla)
		return "error"
	}
	texto := nombrar(r.Texto)
	// Si la IA buscó una canción sin explicar nada, se muestran las otras que consideró.
	if texto == "" && r.Accion != nil && r.Accion.Herramienta == ia.HerramientaMusica && r.Accion.Args["otras"] != "" &&
		b.razonHerramienta(e, ia.HerramientaMusica) == "" {
		texto = fmt.Sprintf(textoMusicaOpciones, r.Accion.Args["busqueda"], r.Accion.Args["otras"])
	}
	if texto != "" {
		b.responder(e, fmt.Sprintf("💬 *%s:* %s", b.ia.Nombre(), texto))
	}
	if r.Accion == nil {
		return "ok"
	}
	return b.ejecutarAccion(e, contenido, vars, *r.Accion, rx)
}

// iaActiva dice si hay un asistente y está encendido. Con IA apagada el comando se ignora en silencio.
func (b *Bot) iaActiva() bool {
	return b.ia != nil && b.ia.Activo()
}
