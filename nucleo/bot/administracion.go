package bot

import (
	"log"
	"strings"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// Textos de /bot (apagar y encender el bot desde WhatsApp).
const (
	textoBotEncendido = "Bot encendido."
	textoBotApagado   = "Bot apagado. Para encenderlo: /bot on"
	textoBotEncHecho  = "Bot encendido. Para apagarlo: /bot off"
	textoBotUso       = "Escribí /bot on para encenderlo o /bot off para apagarlo."
	textoBotNoGuardo  = "*No pude guardar el cambio.*"
)

// Acciones de /bot (las mismas palabras que el bot de escritorio, más /boton y /botoff).
var (
	accionesEncender = map[string]bool{"on": true, "activar": true, "encender": true, "prender": true, "seguir": true}
	accionesApagar   = map[string]bool{"off": true, "apagar": true, "pausar": true, "pausa": true, "desactivar": true}
)

// Pausado dice si el bot está apagado: en ese caso ignora todos los comandos, salvo /bot on.
func (b *Bot) Pausado() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cfg.Pausado
}

// EsAdmin dice si el remitente es el dueño (la cuenta vinculada) o uno de los administradores.
// Los números de administradores se comparan como JID sin dispositivo.
func (b *Bot) EsAdmin(remitente types.JID) bool {
	if remitente.IsEmpty() {
		return false
	}
	n := remitente.ToNonAD().String()
	for _, yo := range b.envio.Identidades() {
		if yo.User != "" && yo.ToNonAD().String() == n {
			return true
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, a := range b.cfg.Administradores {
		if a == n {
			return true
		}
	}
	return false
}

// puedeAdministrar: el mensaje lo mandó la cuenta vinculada o un administrador.
func (b *Bot) puedeAdministrar(e *events.Message) bool {
	return e.Info.IsFromMe || b.EsAdmin(remitenteDe(e))
}

// remitenteDe es quien mandó el mensaje; si WhatsApp lo nombra con LID, el número alternativo.
func remitenteDe(e *events.Message) types.JID {
	s := e.Info.Sender
	if s.Server == types.HiddenUserServer {
		if alt := e.Info.SenderAlt; alt.User != "" && alt.Server == types.DefaultUserServer {
			return alt
		}
	}
	return s
}

// comandoBot implementa /bot on|off (y estado sin accion). Devuelve el resultado para el registro.
func (b *Bot) comandoBot(e *events.Message, accion string) string {
	a := strings.ToLower(strings.TrimSpace(accion))
	switch {
	case a == "" || a == "estado" || a == "ayuda":
		if b.Pausado() {
			b.responder(e, textoBotApagado)
		} else {
			b.responder(e, textoBotEncHecho)
		}
		return "ok"
	case accionesEncender[a]:
		return b.cambiarPausa(e, false, textoBotEncendido)
	case accionesApagar[a]:
		return b.cambiarPausa(e, true, textoBotApagado)
	}
	b.responder(e, textoBotUso)
	return "uso"
}

// cambiarPausa guarda el nuevo estado en config.json y responde.
func (b *Bot) cambiarPausa(e *events.Message, pausado bool, texto string) string {
	b.mu.Lock()
	nueva := b.cfg
	nueva.Pausado = pausado
	err := b.guardarLocked(nueva)
	b.mu.Unlock()
	if err != nil {
		log.Printf("[bot] no se pudo guardar el estado del bot: %v", err)
		b.responder(e, textoBotNoGuardo)
		return "error"
	}
	b.responder(e, texto)
	return "ok"
}
