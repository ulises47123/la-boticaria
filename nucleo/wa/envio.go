package wa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/medios"
)

const (
	mimeWebP = "image/webp"
	mimeOgg  = "audio/ogg; codecs=opus"
	mimeMP4  = "video/mp4"
)

// Cita es el mensaje al que se responde. Se traduce a ContextInfo{StanzaID, Participant, QuotedMessage}.
type Cita struct {
	ID           string         // id del mensaje original (StanzaID)
	Participante string         // JID de quien lo escribió (Participant); vacío si no se sabe
	Mensaje      *waE2E.Message // contenido original (QuotedMessage)
	Reenvio      *Reenvio       // si viene de un canal, se muestra como reenviado
}

func ptr[T any](v T) *T { return &v }

func contextoDe(cita *Cita) *waE2E.ContextInfo {
	if cita == nil {
		return nil
	}
	ci := &waE2E.ContextInfo{StanzaID: ptr(cita.ID), QuotedMessage: cita.Mensaje}
	if cita.Participante != "" {
		ci.Participant = ptr(cita.Participante)
	}
	if r := cita.Reenvio; r != nil {
		ci.IsForwarded, ci.ForwardingScore = ptr(true), ptr(uint32(1))
		ci.ForwardedNewsletterMessageInfo = &waE2E.ContextInfo_ForwardedNewsletterMessageInfo{
			NewsletterJID: ptr(r.Canal.String()), NewsletterName: ptr(r.Nombre), ServerMessageID: ptr(int32(r.ServidorID)),
		}
	}
	return ci
}

// enviar manda el mensaje que arma la función y devuelve el id del mensaje enviado.
// Si iba citando y WhatsApp contesta "not-acceptable" (hay mensajes que no admiten cita),
// reintenta sin cita.
func (c *Cliente) enviar(ctx context.Context, chat types.JID, cita *Cita, armar func(*waE2E.ContextInfo) *waE2E.Message) (string, error) {
	resp, err := c.wm().SendMessage(ctx, chat, armar(contextoDe(cita)))
	if err != nil && cita != nil && strings.Contains(err.Error(), "not-acceptable") {
		resp, err = c.wm().SendMessage(ctx, chat, armar(nil))
	}
	if err == nil {
		c.enviados.agregar(string(resp.ID))
	}
	return string(resp.ID), err
}

// enviarSin es enviar para los envíos que no devuelven id (stickers, audio, video...).
func (c *Cliente) enviarSin(ctx context.Context, chat types.JID, cita *Cita, armar func(*waE2E.ContextInfo) *waE2E.Message) error {
	_, err := c.enviar(ctx, chat, cita, armar)
	return err
}

func (c *Cliente) subir(ctx context.Context, datos []byte, tipo whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
	r, err := c.wm().Upload(ctx, datos, tipo)
	if err != nil {
		return r, fmt.Errorf("subir %s: %w", tipo, err)
	}
	return r, nil
}

// EnviarTexto manda texto plano (puede llevar formato de WhatsApp: *negrita*, _cursiva_).
// Devuelve el id del mensaje enviado, para poder editarlo después (EditarTexto).
func (c *Cliente) EnviarTexto(ctx context.Context, chat types.JID, texto string, cita *Cita) (string, error) {
	return c.enviar(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		if ci == nil {
			return &waE2E.Message{Conversation: ptr(texto)}
		}
		return &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: ptr(texto), ContextInfo: ci}}
	})
}

// EnviarSticker manda un sticker WebP. El tamaño (ancho y alto) se lee del propio WebP:
// los animados pueden salir de menos de 512 px.
func (c *Cliente) EnviarSticker(ctx context.Context, chat types.JID, webp []byte, animado bool, cita *Cita) error {
	ancho, alto, err := medios.DimensionesWebP(webp)
	if err != nil {
		return fmt.Errorf("sticker inválido: %w", err)
	}
	up, err := c.subir(ctx, webp, whatsmeow.MediaImage)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		return &waE2E.Message{StickerMessage: stickerMsg(up, animado, ancho, alto, ci, nil)}
	})
}

// EnviarStickerConSonido manda un sticker animado con su audio ogg/opus, igual que el bot de escritorio
// (enviar-medios.js, enviarStickerConSonido): el mensaje es audioStickerMessage (campo 134) que lleva
// un stickerMessage con el audio en audioMessage. El audio no va como nota de voz (PTT), y su duración
// va en segundos. El sound-sha256 del EXIF del webp es el sha256 en base64 de este mismo ogg.
// Si WhatsApp o el envío lo rechazan, devuelve error y el llamador hace el respaldo.
func (c *Cliente) EnviarStickerConSonido(ctx context.Context, chat types.JID, webp []byte, animado bool, ogg []byte, segundos int, cita *Cita) error {
	ancho, alto, err := medios.DimensionesWebP(webp)
	if err != nil {
		return fmt.Errorf("sticker inválido: %w", err)
	}
	upS, err := c.subir(ctx, webp, whatsmeow.MediaImage)
	if err != nil {
		return err
	}
	upA, err := c.subir(ctx, ogg, whatsmeow.MediaAudio)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		audio := audioMsg(upA, segundos, false, mimeOgg, nil)
		st := stickerMsg(upS, animado, ancho, alto, ci, audio)
		return &waE2E.Message{AudioStickerMessage: &waE2E.FutureProofMessage{
			Message: &waE2E.Message{StickerMessage: st},
		}}
	})
}

// EnviarAudioPTT manda una nota de voz (ptt) en ogg/opus.
func (c *Cliente) EnviarAudioPTT(ctx context.Context, chat types.JID, ogg []byte, segundos int, cita *Cita) error {
	up, err := c.subir(ctx, ogg, whatsmeow.MediaAudio)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		return &waE2E.Message{AudioMessage: audioMsg(up, segundos, true, mimeOgg, ci)}
	})
}

// EnviarAudio manda un audio normal (no nota de voz) con el mimetype dado (p. ej. "audio/mpeg").
// AudioMessage no tiene campo de nombre de archivo: el nombre solo va en EnviarDocumento.
func (c *Cliente) EnviarAudio(ctx context.Context, chat types.JID, datos []byte, mimetype string, segundos int, cita *Cita) error {
	up, err := c.subir(ctx, datos, whatsmeow.MediaAudio)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		return &waE2E.Message{AudioMessage: audioMsg(up, segundos, false, mimetype, ci)}
	})
}

// EnviarDocumento manda un archivo como documento, con su nombre y pie opcional.
func (c *Cliente) EnviarDocumento(ctx context.Context, chat types.JID, datos []byte, mimetype, nombreArchivo, pie string, cita *Cita) error {
	return c.EnviarDocumentoMencion(ctx, chat, datos, mimetype, nombreArchivo, pie, nil, cita)
}

// EnviarDocumentoMencion es EnviarDocumento con menciones en el pie.
func (c *Cliente) EnviarDocumentoMencion(ctx context.Context, chat types.JID, datos []byte, mimetype, nombreArchivo, pie string, menciones []string, cita *Cita) error {
	up, err := c.subir(ctx, datos, whatsmeow.MediaDocument)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		dm := &waE2E.DocumentMessage{
			URL:           ptr(up.URL),
			DirectPath:    ptr(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    ptr(up.FileLength),
			Mimetype:      ptr(mimetype),
			FileName:      ptr(nombreArchivo),
			ContextInfo:   conMenciones(ci, menciones),
		}
		if pie != "" {
			dm.Caption = ptr(pie)
		}
		return &waE2E.Message{DocumentMessage: dm}
	})
}

// EnviarVideo manda un video mp4 normal con pie opcional. miniatura es un JPEG para la vista previa
// (puede ser nil); ancho, alto y segundos son los del mp4.
func (c *Cliente) EnviarVideo(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, pie string, cita *Cita) error {
	return c.EnviarVideoMencion(ctx, chat, mp4, segundos, ancho, alto, miniatura, pie, nil, cita)
}

// EnviarVideoMencion es EnviarVideo con menciones en el pie.
func (c *Cliente) EnviarVideoMencion(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, pie string, menciones []string, cita *Cita) error {
	up, err := c.subir(ctx, mp4, whatsmeow.MediaVideo)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		vm := &waE2E.VideoMessage{
			URL:           ptr(up.URL),
			DirectPath:    ptr(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    ptr(up.FileLength),
			Mimetype:      ptr(mimeMP4),
			Seconds:       ptr(u32NoNeg(segundos)),
			Width:         ptr(u32NoNeg(ancho)),
			Height:        ptr(u32NoNeg(alto)),
			JPEGThumbnail: miniatura,
			ContextInfo:   conMenciones(ci, menciones),
		}
		if pie != "" {
			vm.Caption = ptr(pie)
		}
		return &waE2E.Message{VideoMessage: vm}
	})
}

// EditarTexto cambia el texto de un mensaje de texto enviado por este número (idMensaje es el id
// que devolvió EnviarTexto). Usa el mecanismo de edición de whatsmeow: BuildEdit (send.go:616)
// envuelve el contenido nuevo en un ProtocolMessage MESSAGE_EDIT que se envía con SendMessage.
func (c *Cliente) EditarTexto(ctx context.Context, chat types.JID, idMensaje, texto string) error {
	msg := c.wm().BuildEdit(chat, types.MessageID(idMensaje), &waE2E.Message{Conversation: ptr(texto)})
	_, err := c.wm().SendMessage(ctx, chat, msg)
	return err
}

// EnviarImagen manda una imagen (png o jpeg según mimetype) con pie opcional.
func (c *Cliente) EnviarImagen(ctx context.Context, chat types.JID, datos []byte, mimetype, pie string, cita *Cita) error {
	return c.EnviarImagenMencion(ctx, chat, datos, mimetype, pie, nil, cita)
}

// EnviarCircular manda un video mp4 como mensaje circular (PtvMessage, campo 66 de Message).
// Se sube como video; ancho, alto y segundos son los reales del mp4 (medios.Dimensiones y
// medios.Circular); miniatura es un JPEG para la vista previa.
func (c *Cliente) EnviarCircular(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, cita *Cita) error {
	up, err := c.subir(ctx, mp4, whatsmeow.MediaVideo)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		vm := &waE2E.VideoMessage{
			URL:           ptr(up.URL),
			DirectPath:    ptr(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    ptr(up.FileLength),
			Mimetype:      ptr(mimeMP4),
			Seconds:       ptr(u32NoNeg(segundos)),
			Width:         ptr(u32NoNeg(ancho)),
			Height:        ptr(u32NoNeg(alto)),
			JPEGThumbnail: miniatura,
			ContextInfo:   ci,
		}
		return &waE2E.Message{PtvMessage: vm}
	})
}

// Descargar baja el archivo de un mensaje de imagen, video, sticker o documento
// (propio o citado). El contexto pone el límite de tiempo.
func (c *Cliente) Descargar(ctx context.Context, m *waE2E.Message) ([]byte, error) {
	switch {
	case m.GetStickerMessage() != nil:
		return c.wm().Download(ctx, m.GetStickerMessage())
	case m.GetImageMessage() != nil:
		return c.wm().Download(ctx, m.GetImageMessage())
	case m.GetVideoMessage() != nil:
		return c.wm().Download(ctx, m.GetVideoMessage())
	case m.GetAudioMessage() != nil:
		return c.wm().Download(ctx, m.GetAudioMessage())
	case m.GetDocumentMessage() != nil:
		return c.wm().Download(ctx, m.GetDocumentMessage())
	}
	return nil, errors.New("el mensaje no trae un archivo descargable")
}

func stickerMsg(up whatsmeow.UploadResponse, animado bool, ancho, alto int, ci *waE2E.ContextInfo, audio *waE2E.AudioMessage) *waE2E.StickerMessage {
	s := &waE2E.StickerMessage{
		URL:           ptr(up.URL),
		DirectPath:    ptr(up.DirectPath),
		MediaKey:      up.MediaKey,
		FileEncSHA256: up.FileEncSHA256,
		FileSHA256:    up.FileSHA256,
		FileLength:    ptr(up.FileLength),
		Mimetype:      ptr(mimeWebP),
		Height:        ptr(u32NoNeg(alto)),
		Width:         ptr(u32NoNeg(ancho)),
		IsAnimated:    ptr(animado),
		ContextInfo:   ci,
	}
	if audio != nil {
		s.Audio = &waE2E.StickerMessage_AudioMessage{AudioMessage: audio}
	}
	return s
}

func audioMsg(up whatsmeow.UploadResponse, segundos int, ptt bool, mimetype string, ci *waE2E.ContextInfo) *waE2E.AudioMessage {
	return &waE2E.AudioMessage{
		URL:           ptr(up.URL),
		DirectPath:    ptr(up.DirectPath),
		MediaKey:      up.MediaKey,
		FileEncSHA256: up.FileEncSHA256,
		FileSHA256:    up.FileSHA256,
		FileLength:    ptr(up.FileLength),
		Mimetype:      ptr(mimetype),
		Seconds:       ptr(u32NoNeg(segundos)),
		PTT:           ptr(ptt),
		ContextInfo:   ci,
	}
}

func u32NoNeg(s int) uint32 {
	if s < 0 {
		return 0
	}
	return uint32(s)
}
