package bot

import (
	"context"
	"log"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/juegos"
)

// administrarGrupo ejecuta las acciones del módulo de administración. Los permisos de quien escribe ya los
// validó el motor (juegos/administracion.go).
func (b *Bot) administrarGrupo(ctx context.Context, e *events.Message, contenido *waE2E.Message, r juegos.Respuesta, resto string, botEsAdmin bool) (string, string) {
	if r.Accion == "todos" {
		return b.mencionarTodos(ctx, e, resto)
	}
	g, ok := b.envio.(enviadorAdministracion)
	if !ok {
		b.responder(e, textoJuegoFalla)
		return "error", "sin funciones de administración"
	}
	switch r.Accion {
	case "eliminar":
		return b.eliminarCitado(ctx, e, contenido, g, botEsAdmin)
	case "cerrar", "abrir":
		if err := g.CerrarGrupo(ctx, e.Info.Chat, r.Accion == "cerrar"); err != nil {
			log.Printf("[bot] no pude %s el grupo: %v", r.Accion, err)
			b.responder(e, juegos.TextoAccionGrupoFallida)
			return "error", err.Error()
		}
	case "promover", "degradar":
		objetivo, err := types.ParseJID(r.Objetivo)
		codigo := ""
		if err == nil {
			codigo, err = g.CambiarAdmin(ctx, e.Info.Chat, objetivo, r.Accion == "promover")
		}
		if err != nil {
			log.Printf("[bot] no pude %s a un participante: %v", r.Accion, err)
		}
		if codigo != "200" {
			_ = b.enviarMensaje(ctx, e.Info.Chat, citaDe(e), juegos.TextoAdminFallido(r.Objetivo, codigo), r.Menciones, "")
			return "error", r.Accion + ": código " + codigo
		}
		b.olvidarGrupo(e.Info.Chat)
	}
	if err := b.enviarMensaje(ctx, e.Info.Chat, citaDe(e), r.Texto, r.Menciones, ""); err != nil {
		return "error", err.Error()
	}
	return "ok", ""
}

// mencionarTodos manda el aviso con todos los participantes como mención, sin escribir la lista de números.
// El título va siempre delante, así el aviso nunca empieza como un comando.
func (b *Bot) mencionarTodos(ctx context.Context, e *events.Message, aviso string) (string, string) {
	info, err := b.infoGrupo(e.Info.Chat)
	if err != nil {
		log.Printf("[bot] no pude leer el grupo para /todos: %v", err)
		b.responder(e, textoJuegoFalla)
		return "error", err.Error()
	}
	var menciones []string
	for _, p := range info.Participants {
		if !p.JID.IsEmpty() {
			menciones = append(menciones, p.JID.ToNonAD().String())
		}
	}
	texto := juegos.TextoAvisoTodos
	if a := strings.TrimSpace(aviso); a != "" {
		texto += "\n\n" + a
	}
	if err := b.enviarMensaje(ctx, e.Info.Chat, citaDe(e), texto, menciones, ""); err != nil {
		log.Printf("[bot] no pude mandar /todos: %v", err)
		return "error", err.Error()
	}
	return "ok", ""
}

// eliminarCitado borra para todos el mensaje al que se respondió. Los del bot se pueden borrar siempre;
// los de otra persona, solo si el bot es admin. Si sale bien no manda texto: alcanza con la reacción.
func (b *Bot) eliminarCitado(ctx context.Context, e *events.Message, contenido *waE2E.Message, g enviadorAdministracion, botEsAdmin bool) (string, string) {
	ci := contextoMensaje(contenido)
	autor, err := types.ParseJID(ci.GetParticipant())
	if ci.GetStanzaID() == "" || err != nil || autor.User == "" {
		b.responder(e, juegos.TextoEliminarSinCita)
		return "uso", ""
	}
	autor = autor.ToNonAD()
	if !botEsAdmin && !b.esIdentidad(autor) {
		b.responder(e, juegos.TextoBotSinAdmin)
		return "error_usuario", ""
	}
	if err := g.EliminarMensaje(ctx, e.Info.Chat, autor, ci.GetStanzaID()); err != nil {
		log.Printf("[bot] no pude borrar un mensaje: %v", err)
		b.responder(e, juegos.TextoAccionGrupoFallida)
		return "error", err.Error()
	}
	return "ok", ""
}

// esIdentidad dice si el JID es la cuenta vinculada (por número o por LID).
func (b *Bot) esIdentidad(j types.JID) bool {
	for _, y := range b.envio.Identidades() {
		if y.User != "" && y.ToNonAD() == j.ToNonAD() {
			return true
		}
	}
	return false
}
