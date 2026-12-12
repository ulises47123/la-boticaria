package bot

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/wa"
)

var (
	errSinFuncion   = errorSinFuncion("esta función no está disponible en este enviador")
	errSinConversor = errorSinFuncion("las conversiones no están disponibles")
)

type errorSinFuncion string

func (e errorSinFuncion) Error() string { return string(e) }

// ejecutarPropio busca en los comandos propios lo que responde al mensaje. texto es el mensaje completo;
// sin es el mensaje sin el prefijo (si conPrefijo). Con prefijo, la reacción es solo ✅ o ❌; sin prefijo,
// ninguna. El bot no responde a sus propios mensajes (ver esDeBot).
func (b *Bot) ejecutarPropio(e *events.Message, contenido *waE2E.Message, texto, sin string, conPrefijo bool) {
	if sin == "" && texto == "" {
		return
	}
	p := propios.Pedido{Texto: texto, ConPrefijo: conPrefijo}
	if conPrefijo {
		p.Texto = sin
	}
	if strings.TrimSpace(p.Texto) == "" {
		return
	}
	chat := e.Info.Chat
	p.ChatID = chat.String()
	p.UsuarioID = remitenteDe(e).ToNonAD().String()
	p.Nombre = e.Info.PushName
	p.EsGrupo = e.Info.IsGroup
	p.Bot = b.nombreBot()
	_, p.Objetivo = objetivoDe(contenido)
	// El nombre del grupo cuesta una consulta a WhatsApp: solo se pide si algún comando lo usa.
	if e.Info.IsGroup && b.propiosUsanGrupo() {
		p.Grupo = b.nombreGrupo(chat)
	}

	inicio := time.Now()
	r, ok := b.propios.Resolver(p)
	if !ok {
		// Sin comando propio no hay nada que responder: ni reacción ni mensaje.
		return
	}
	// La reacción (✅ o ❌, sin ⏳) solo existe cuando hay un comando que ejecutar.
	var rx *reaccion
	if conPrefijo {
		rx = b.iniciarReaccionCon(e, false)
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
	defer cancelar()
	err := b.enviarPropio(ctx, chat, citaDe(e), r)
	rx.terminar(err == nil)
	res, detalle := "ok", ""
	if err != nil {
		res, detalle = "error", err.Error()
	}
	b.registro.Agregar(Entrada{Hora: inicio, Comando: "propio", Resultado: res, DuracionMs: time.Since(inicio).Milliseconds(), Detalle: detalle})
	log.Printf("[bot] comando propio -> %s", res)
}

// propiosUsanGrupo dice si algún comando propio activo usa {grupo} en sus textos.
func (b *Bot) propiosUsanGrupo() bool {
	for _, c := range b.propios.Comandos() {
		if !c.Activo {
			continue
		}
		for _, t := range append(append([]string(nil), c.Textos...), c.TextoSinObjetivo) {
			if strings.Contains(t, "{grupo}") {
				return true
			}
		}
	}
	return false
}

// ejecutarPropioEvento manda la bienvenida o la despedida de un grupo. Sin reacciones.
func (b *Bot) ejecutarPropioEvento(grupo, usuario types.JID, evento string) {
	p := propios.Pedido{
		Evento:    evento,
		ChatID:    grupo.String(),
		UsuarioID: usuario.ToNonAD().String(),
		EsGrupo:   true,
		Bot:       b.nombreBot(),
		Grupo:     b.nombreGrupo(grupo),
	}
	r, ok := b.propios.Resolver(p)
	if !ok {
		return
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
	defer cancelar()
	if err := b.enviarPropio(ctx, grupo, nil, r); err != nil {
		log.Printf("[bot] no pude mandar el evento de grupo: %v", err)
	}
}

// enviarMensaje manda texto con menciones y, si hay foto (solo /economia), la foto de perfil con el texto
// como pie. Si no se puede bajar la foto, manda solo el texto.
func (b *Bot) enviarMensaje(ctx context.Context, chat types.JID, cita *wa.Cita, texto string, menciones []string, foto string) error {
	if foto != "" {
		if datos, err := b.fotoDe(ctx, foto); err == nil {
			if m, ok := b.envio.(enviadorMedios); ok {
				err := m.EnviarImagenMencion(ctx, chat, datos, "image/jpeg", texto, menciones, cita)
				if err == nil {
					return nil
				}
				log.Printf("[bot] no pude mandar la foto: %v", err)
			}
		} else {
			log.Printf("[bot] no pude bajar la foto de perfil: %v", err)
		}
	}
	return b.enviarTextoMencion(ctx, chat, cita, texto, menciones)
}

// enviarTextoMencion manda texto; con menciones (si el enviador las soporta) las pone como mención real.
func (b *Bot) enviarTextoMencion(ctx context.Context, chat types.JID, cita *wa.Cita, texto string, menciones []string) error {
	if m, ok := b.envio.(enviadorMedios); ok {
		_, err := m.EnviarTextoMencion(ctx, chat, texto, menciones, cita)
		return err
	}
	_, err := b.envio.EnviarTexto(ctx, chat, texto, cita)
	return err
}

// fotoDe baja la foto de perfil de un usuario (ID sin dispositivo).
func (b *Bot) fotoDe(ctx context.Context, id string) ([]byte, error) {
	g, ok := b.envio.(enviadorGrupos)
	if !ok {
		return nil, errSinFuncion
	}
	jid, err := types.ParseJID(id)
	if err != nil {
		return nil, err
	}
	return g.FotoPerfil(ctx, jid)
}

// enviarPropio manda la respuesta de un comando propio: texto, imagen con pie o GIF con pie.
// Si el medio no se puede mandar, manda el texto.
func (b *Bot) enviarPropio(ctx context.Context, chat types.JID, cita *wa.Cita, r propios.Respuesta) error {
	texto := sustituirMenciones(r.Texto, r.Menciones)
	menciones := append([]string(nil), r.Menciones...)
	switch r.Tipo {
	case propios.RespuestaImagen:
		if m, ok := b.envio.(enviadorMedios); ok {
			datos, mime, err := b.imagenPropia(ctx, r.Ruta)
			if err == nil {
				err = m.EnviarImagenMencion(ctx, chat, datos, mime, texto, menciones, cita)
			}
			if err == nil {
				return nil
			}
			log.Printf("[bot] no pude mandar la imagen propia: %v", err)
		}
	case propios.RespuestaGif:
		datos, err := os.ReadFile(r.Ruta)
		if err == nil {
			err = b.enviarGifDatos(ctx, chat, cita, datos, texto, menciones)
		}
		if err == nil {
			return nil
		}
		log.Printf("[bot] no pude mandar el GIF propio: %v", err)
	}
	if texto == "" {
		return nil
	}
	return b.enviarTextoMencion(ctx, chat, cita, texto, menciones)
}

// imagenPropia lee la imagen de la biblioteca. Los WEBP se pasan a PNG (WhatsApp no los acepta como imagen).
func (b *Bot) imagenPropia(ctx context.Context, ruta string) ([]byte, string, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, "", err
	}
	switch strings.ToLower(filepath.Ext(ruta)) {
	case ".png":
		return datos, "image/png", nil
	case ".webp":
		conv := b.conversorActual()
		if conv == nil {
			return nil, "", errSinConversor
		}
		png, _, err := conv.StickerAImagen(ctx, datos)
		if err != nil {
			return nil, "", err
		}
		return png, "image/png", nil
	}
	return datos, "image/jpeg", nil
}
