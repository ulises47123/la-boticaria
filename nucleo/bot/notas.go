// Notas personales (RAG "Mis notas") en el bot: /nota para agregar, /<asistente> base para asignar una
// base de notas a cada chat, y las respuestas de /<asistente> que usan las notas del chat.
package bot

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ia"
)

// BaseNotas es una base de notas (colección de fuentes), como la ve el bot.
type BaseNotas struct {
	ID     string
	Nombre string
}

// Hallazgo es un fragmento de las notas que se encontró para una pregunta.
type Hallazgo struct {
	Fuente string
	Texto  string
}

// Notas es lo que el bot necesita del RAG. Lo implementa el puente de main.go sobre *rag.Base. Puede ser
// nil: entonces no hay notas y los comandos de notas no responden.
type Notas interface {
	// Activo dice si "Mis notas" está encendido. Apagado: no se lee ni se escribe nada.
	Activo() bool
	// BaseDeChat devuelve la base asignada al chat (esChatPropio: el chat «Yo», que usa la base personal
	// por defecto si no tiene otra).
	BaseDeChat(chatID string, esChatPropio bool) (string, bool)
	// Buscar devuelve los fragmentos de la base que sirven para la pregunta.
	Buscar(ctx context.Context, baseID, pregunta string, ahora time.Time) ([]Hallazgo, error)
	// AgregarNota guarda una nota suelta en la base.
	AgregarNota(baseID, texto string) error
	// Bases lista las bases; AsignarBase asigna una al chat ("" la quita).
	Bases() []BaseNotas
	AsignarBase(chatID, baseID, nombreChat string) error
}

// Textos de /nota y de /<asistente> base.
const (
	textoNotaVacia     = "Escribí la nota después del comando: /nota comprar pan el viernes"
	textoNotaSinBase   = "Este chat no tiene una base de notas. Asigná una con /%s base <nombre>."
	textoNotaGuardada  = "Anotado."
	textoNotaFalla     = "No pude guardar la nota."
	textoBaseSinPerm   = "Solo los administradores pueden cambiar la base de notas."
	textoBaseNoEncontr = "No encontré esa base. Escribí solo /%s base para ver la lista."
	textoBaseAsignada  = "Listo: este chat usa la base de notas *%s*."
	textoBaseQuitada   = "Listo: este chat no usa ninguna base de notas."
	textoBaseSinRAG    = "Las notas no están disponibles en esta versión."
	textoBaseBusqFalla = "*No pude buscar en tus notas ahora.*"
	// Palabra que quita la base del chat.
	palabraBaseNinguna = "ninguna"
	// Cuántos fragmentos se pasan a la IA como máximo.
	maxHallazgos = 4
)

// reBase reconoce "base" como primera palabra después de /mica (o del nombre del asistente).
var reBase = regexp.MustCompile(`(?i)^base(?:\s+([\s\S]*))?$`)

// interpretarBase devuelve lo que sigue a "base" si la pregunta es un comando de base de notas.
func interpretarBase(pregunta string) (string, bool) {
	r := reBase.FindStringSubmatch(strings.TrimSpace(pregunta))
	if r == nil {
		return "", false
	}
	return strings.TrimSpace(r[1]), true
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

// puedeNota: /nota lo usa solo el dueño, con el RAG encendido.
func (b *Bot) puedeNota(e *events.Message) bool {
	return b.esDueno(e) && b.notasActivas()
}

// comandoNota implementa /nota <texto>: agrega una nota a la base del chat donde se escribe.
func (b *Bot) comandoNota(e *events.Message, texto string) string {
	if texto == "" {
		b.responder(e, textoNotaVacia)
		return "uso"
	}
	base, ok := b.notas.BaseDeChat(claveChat(e), b.esChatPropio(e))
	if !ok {
		b.responder(e, fmt.Sprintf(textoNotaSinBase, b.nombreComando()))
		return "uso"
	}
	if err := b.notas.AgregarNota(base, texto); err != nil {
		log.Printf("[bot] nota: %v", err)
		b.responder(e, textoNotaFalla)
		return "error"
	}
	b.responder(e, textoNotaGuardada)
	return "ok"
}

// baseDelChat devuelve la base de notas del chat, si el RAG está encendido y el chat tiene una.
func (b *Bot) baseDelChat(e *events.Message) (string, bool) {
	if !b.notasActivas() {
		return "", false
	}
	return b.notas.BaseDeChat(claveChat(e), b.esChatPropio(e))
}

// notasParaIA busca en la base la pregunta y lo convierte al formato de la IA.
func (b *Bot) notasParaIA(ctx context.Context, base, pregunta string) ([]ia.Nota, error) {
	hallazgos, err := b.notas.Buscar(ctx, base, pregunta, b.reloj())
	if err != nil {
		return nil, err
	}
	out := make([]ia.Nota, 0, len(hallazgos))
	for i, h := range hallazgos {
		if i == maxHallazgos {
			break
		}
		out = append(out, ia.Nota{Fuente: h.Fuente, Texto: h.Texto})
	}
	return out, nil
}

// comandoMicaBase implementa "/<asistente> base": muestra la base del chat y las bases; con un nombre o
// id la asigna; con "ninguna" la quita. Solo el dueño y los administradores la cambian.
func (b *Bot) comandoMicaBase(e *events.Message, arg string) string {
	if b.notas == nil {
		b.responder(e, textoBaseSinRAG)
		return "uso"
	}
	chat := claveChat(e)
	if arg == "" {
		b.responder(e, b.textoBaseActual(e))
		return "ok"
	}
	if !b.puedeAdministrar(e) {
		b.responder(e, textoBaseSinPerm)
		return "uso"
	}
	if normalizarBusqueda(arg) == palabraBaseNinguna {
		if err := b.notas.AsignarBase(chat, "", ""); err != nil {
			log.Printf("[bot] base: %v", err)
			b.responder(e, textoMicaFalla)
			return "error"
		}
		b.responder(e, textoBaseQuitada)
		return "ok"
	}
	base, ok := buscarBase(b.notas.Bases(), arg)
	if !ok {
		b.responder(e, fmt.Sprintf(textoBaseNoEncontr, b.nombreComando()))
		return "uso"
	}
	if err := b.notas.AsignarBase(chat, base.ID, b.nombreDeChat(e)); err != nil {
		log.Printf("[bot] base: %v", err)
		b.responder(e, textoMicaFalla)
		return "error"
	}
	b.responder(e, fmt.Sprintf(textoBaseAsignada, base.Nombre))
	return "ok"
}

// textoBaseActual dice qué base usa el chat y lista las bases disponibles.
func (b *Bot) textoBaseActual(e *events.Message) string {
	bases := b.notas.Bases()
	var sb strings.Builder
	if id, ok := b.notas.BaseDeChat(claveChat(e), b.esChatPropio(e)); ok {
		fmt.Fprintf(&sb, "Base de notas de este chat: *%s*.", nombreDeBase(bases, id))
	} else {
		sb.WriteString("Este chat no tiene base de notas.")
	}
	sb.WriteString("\nBases disponibles:")
	for _, base := range bases {
		fmt.Fprintf(&sb, "\n- %s (%s)", base.Nombre, base.ID)
	}
	fmt.Fprintf(&sb, "\nPara asignarla: /%s base <nombre>. Para quitarla: /%s base ninguna.", b.nombreComando(), b.nombreComando())
	return sb.String()
}

// buscarBase busca una base por id (exacto) o por nombre, sin mayúsculas ni tildes.
func buscarBase(bases []BaseNotas, texto string) (BaseNotas, bool) {
	for _, base := range bases {
		if base.ID == texto {
			return base, true
		}
	}
	buscado := normalizarBusqueda(texto)
	for _, base := range bases {
		if normalizarBusqueda(base.Nombre) == buscado {
			return base, true
		}
	}
	return BaseNotas{}, false
}

// nombreDeBase devuelve el nombre de la base con ese id (o el id si no está).
func nombreDeBase(bases []BaseNotas, id string) string {
	for _, base := range bases {
		if base.ID == id {
			return base.Nombre
		}
	}
	return id
}
