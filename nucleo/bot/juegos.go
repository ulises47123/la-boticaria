package bot

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/juegos"
)

const textoJuegoFalla = "*No pude hacer eso ahora.* Probá de nuevo en un momento."

// buscarJuego devuelve la info del comando de juegos con ese id.
func buscarJuego(id string) (juegos.Info, bool) {
	for _, i := range juegos.Lista() {
		if i.ID == id {
			return i, true
		}
	}
	return juegos.Info{}, false
}

// ejecutarJuego atiende un comando de juegos (con prefijo). Devuelve false si la palabra no es un
// comando de juegos. Si lo es y está apagado, lo ignora en silencio (devuelve true).
func (b *Bot) ejecutarJuego(e *events.Message, contenido *waE2E.Message, sin string) bool {
	palabra, resto := partirPalabra(sin)
	if palabra == "" {
		return false
	}
	id, ok := b.juegos.Resolver(palabra)
	if !ok {
		return false
	}
	info, ok := buscarJuego(id)
	if !ok || !b.juegoEncendido(info) {
		return ok
	}
	inicio := time.Now()
	rx := b.iniciarReaccion(e)
	res, detalle := b.correrJuego(e, contenido, info, palabra, resto, rx)
	rx.terminar(res == "ok")
	dur := time.Since(inicio)
	b.registro.Agregar(Entrada{Hora: inicio, Comando: info.ID, Resultado: res, DuracionMs: dur.Milliseconds(), Detalle: detalle})
	log.Printf("[bot] juego /%s -> %s en %.1f s", info.ID, res, dur.Seconds())
	return true
}

// correrJuego arma el contexto del mensaje, ejecuta el comando y manda lo que devuelve.
func (b *Bot) correrJuego(e *events.Message, contenido *waE2E.Message, info juegos.Info, palabra, resto string, rx *reaccion) (string, string) {
	args := strings.Fields(resto)
	chat := e.Info.Chat
	remitente := remitenteDe(e).ToNonAD()
	menciones, objetivo := objetivoDe(contenido)
	c := juegos.Contexto{
		ChatID:    chat.String(),
		UsuarioID: remitente.String(),
		Nombre:    e.Info.PushName,
		EsGrupo:   e.Info.IsGroup,
		EsDueno:   b.EsAdmin(remitenteDe(e)),
		Objetivo:  objetivo,
		Menciones: menciones,
		Ahora:     b.reloj(),
	}
	if e.Info.IsGroup {
		if err := b.completarGrupo(&c, chat, remitente); err != nil {
			log.Printf("[bot] no pude leer el grupo para /%s: %v", info.ID, err)
		}
		// Si mencionaron al bot por su LID, el motor tiene que reconocerlo igual (no se saca ni se quita el admin).
		if info.SoloAdmins && c.Bot != "" {
			if j, err := types.ParseJID(objetivo); err == nil && objetivo != "" && b.esIdentidad(j) {
				c.Objetivo = c.Bot
			}
		}
	}
	ctx, cancelar := context.WithTimeout(context.Background(), plazoComandoExt)
	defer cancelar()

	r, err := b.juegos.Ejecutar(c, info.ID, args)
	if err != nil {
		log.Printf("[bot] juego /%s: %v", info.ID, err)
		b.responder(e, textoJuegoFalla)
		return "error", err.Error()
	}
	switch r.Accion {
	case "expulsar":
		return b.expulsarJuego(ctx, e, r)
	case "admitir":
		// Si se escribió algo sin número (un nombre), el motor deja Objetivo vacío, igual que "aprobar todas".
		// El bot no tiene registro de nombres: en ese caso no aprueba nada.
		if r.Objetivo == "" && hayTexto(args) {
			b.responder(e, juegos.TextoSinPendientes(true))
			return "ok", ""
		}
		return b.admitirJuego(ctx, e, r)
	case "cerrar", "abrir", "promover", "degradar", "todos", "eliminar":
		return b.administrarGrupo(ctx, e, contenido, r, resto, c.BotEsAdmin)
	}
	if _, _, esInteraccion := juegos.GifDeInteraccion(info.ID); esInteraccion && r.Texto != "" {
		if mp4, ok := b.gifInteraccion(ctx, palabra, info.ID); ok {
			if err := b.enviarGifDatos(ctx, chat, citaDe(e), mp4, r.Texto, r.Menciones); err == nil {
				return "ok", ""
			} else {
				log.Printf("[bot] no pude mandar el GIF de /%s, mando solo el texto: %v", info.ID, err)
			}
		}
	}
	if r.Texto == "" {
		return "ok", ""
	}
	if err := b.enviarMensaje(ctx, chat, citaDe(e), r.Texto, r.Menciones, r.Foto); err != nil {
		log.Printf("[bot] no pude mandar /%s: %v", info.ID, err)
		return "error", err.Error()
	}
	return "ok", ""
}

// completarGrupo llena los campos de grupo del contexto: participantes, administradores, el bot y quien
// escribe. Usa la caché de 60 s.
func (b *Bot) completarGrupo(c *juegos.Contexto, chat types.JID, remitente types.JID) error {
	info, err := b.infoGrupo(chat)
	if err != nil {
		return err
	}
	admins := map[string]bool{}
	vistos := map[string]bool{}
	for _, p := range info.Participants {
		formas := formasParticipante(p)
		for _, f := range formas {
			if !vistos[f] {
				vistos[f] = true
				c.Participantes = append(c.Participantes, f)
			}
		}
		if p.IsAdmin || p.IsSuperAdmin {
			for _, f := range formas {
				admins[f] = true
				c.Admins = append(c.Admins, f)
			}
		}
	}
	for _, y := range b.envio.Identidades() {
		if c.Bot == "" {
			c.Bot = y.ToNonAD().String()
		}
		if admins[y.ToNonAD().String()] {
			c.BotEsAdmin = true
		}
	}
	c.EsAdmin = admins[remitente.String()]
	return nil
}

// formasParticipante devuelve las formas de un participante (JID, número y LID) sin dispositivo.
func formasParticipante(p types.GroupParticipant) []string {
	var out []string
	for _, j := range []types.JID{p.JID, p.PhoneNumber, p.LID} {
		if !j.IsEmpty() {
			out = append(out, j.ToNonAD().String())
		}
	}
	return out
}

// expulsarJuego saca a la persona del grupo. Solo manda el aviso de éxito si WhatsApp confirmó (código 200).
func (b *Bot) expulsarJuego(ctx context.Context, e *events.Message, r juegos.Respuesta) (string, string) {
	nombre := numeroDeJID(r.Objetivo)
	g, ok := b.envio.(enviadorGrupos)
	codigo := ""
	if ok {
		if obj, err := types.ParseJID(r.Objetivo); err == nil {
			c, err := g.Expulsar(ctx, e.Info.Chat, obj)
			if err != nil {
				log.Printf("[bot] no pude sacar a un participante: %v", err)
			}
			codigo = c
		}
	}
	if codigo == "200" {
		if err := b.enviarMensaje(ctx, e.Info.Chat, citaDe(e), r.Texto, r.Menciones, ""); err != nil {
			return "error", err.Error()
		}
		return "ok", ""
	}
	b.responder(e, juegos.TextoExpulsionFallida(nombre, codigo))
	return "error", "expulsar: código " + codigo
}

// admitirJuego aprueba las solicitudes de ingreso pendientes (sin número) o aprueba la de ese número
// o lo agrega si no pidió entrar. Los textos son los de juegos.
func (b *Bot) admitirJuego(ctx context.Context, e *events.Message, r juegos.Respuesta) (string, string) {
	g, ok := b.envio.(enviadorGrupos)
	if !ok {
		b.responder(e, textoJuegoFalla)
		return "error", "sin funciones de grupo"
	}
	grupo := e.Info.Chat
	pendientes, err := g.SolicitudesIngreso(ctx, grupo)
	if err != nil {
		log.Printf("[bot] no pude leer las solicitudes de ingreso: %v", err)
		b.responder(e, textoJuegoFalla)
		return "error", err.Error()
	}
	if r.Objetivo == "" {
		if len(pendientes) == 0 {
			b.responder(e, juegos.TextoSinPendientes(false))
			return "ok", ""
		}
		var jids []types.JID
		for _, p := range pendientes {
			jids = append(jids, p.JID)
		}
		codigos, err := g.AprobarIngreso(ctx, grupo, jids)
		if err != nil {
			log.Printf("[bot] no pude aprobar solicitudes: %v", err)
			b.responder(e, textoJuegoFalla)
			return "error", err.Error()
		}
		aprobadas, fallos := contarAprobadas(jids, codigos)
		b.responder(e, juegos.TextoAdmision(aprobadas, fallos))
		return "ok", ""
	}
	for _, p := range pendientes {
		if p.JID.User == r.Objetivo {
			codigos, err := g.AprobarIngreso(ctx, grupo, []types.JID{p.JID})
			if err != nil {
				log.Printf("[bot] no pude aprobar una solicitud: %v", err)
				b.responder(e, textoJuegoFalla)
				return "error", err.Error()
			}
			aprobadas, fallos := contarAprobadas([]types.JID{p.JID}, codigos)
			b.responder(e, juegos.TextoAdmision(aprobadas, fallos))
			return "ok", ""
		}
	}
	jid := types.NewJID(r.Objetivo, types.DefaultUserServer)
	codigo, err := g.AgregarParticipante(ctx, grupo, jid)
	if err != nil {
		log.Printf("[bot] no pude agregar un número: %v", err)
	}
	b.responder(e, juegos.TextoAgregado(r.Objetivo, codigo))
	return "ok", ""
}

// hayTexto dice si los argumentos traen algo que no sea una mención.
func hayTexto(args []string) bool {
	for _, a := range args {
		if a != "" && !strings.HasPrefix(a, "@") {
			return true
		}
	}
	return false
}

// contarAprobadas cuenta los códigos 200 y arma la lista de fallos ("número (código X)").
func contarAprobadas(jids []types.JID, codigos map[string]string) (int, []string) {
	aprobadas := 0
	var fallos []string
	for _, j := range jids {
		c, ok := codigos[j.User]
		if ok && c == "200" {
			aprobadas++
			continue
		}
		if !ok || c == "" {
			c = "sin respuesta"
		}
		fallos = append(fallos, fmt.Sprintf("%s (código %s)", j.User, c))
	}
	return aprobadas, fallos
}
