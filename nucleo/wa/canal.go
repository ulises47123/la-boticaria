package wa

import (
	"context"
	"errors"
	"fmt"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/medios"
)

// Canal es un canal de WhatsApp.
type Canal struct {
	JID    types.JID
	Nombre string
}

// Reenvio marca un envío como reenviado desde una publicación de un canal (ver Cita.Reenvio).
type Reenvio struct {
	Canal      types.JID
	Nombre     string
	ServidorID types.MessageServerID
}

// Publicacion es un archivo para publicar en un canal. Tipo: "sticker", "imagen", "video", "audio",
// "ptt" o "documento".
type Publicacion struct {
	Tipo                  string
	Datos                 []byte
	Mimetype, Nombre, Pie string
	Segundos, Ancho, Alto int
	Miniatura             []byte
	Animado               bool
}

// BuscarCanal busca un canal por su enlace de invitación y dice si esta cuenta puede publicar en él
// (tiene que ser dueña o administradora).
func (c *Cliente) BuscarCanal(ctx context.Context, enlace string) (Canal, bool, error) {
	info, err := c.wm().GetNewsletterInfoWithInvite(ctx, enlace)
	if err != nil {
		return Canal{}, false, err
	}
	if info == nil {
		return Canal{}, false, errors.New("el canal no existe")
	}
	canal := Canal{JID: info.ID, Nombre: info.ThreadMeta.Name.Text}
	// Solo la consulta por JID trae el rol de la cuenta.
	propia, err := c.wm().GetNewsletterInfo(ctx, info.ID)
	if err != nil || propia == nil || propia.ViewerMeta == nil {
		return canal, false, err
	}
	rol := propia.ViewerMeta.Role
	return canal, rol == types.NewsletterRoleOwner || rol == types.NewsletterRoleAdmin, nil
}

// PublicarCanal publica el archivo en el canal y devuelve el id que le dio el servidor. Los archivos
// de canal se suben sin cifrar (UploadNewsletter), por eso no sirven las funciones de envío a chats.
func (c *Cliente) PublicarCanal(ctx context.Context, canal types.JID, p Publicacion) (types.MessageServerID, error) {
	tipo := whatsmeow.MediaImage
	switch p.Tipo {
	case "video":
		tipo = whatsmeow.MediaVideo
	case "audio", "ptt":
		tipo = whatsmeow.MediaAudio
	case "documento":
		tipo = whatsmeow.MediaDocument
	}
	up, err := c.wm().UploadNewsletter(ctx, p.Datos, tipo)
	if err != nil {
		return 0, fmt.Errorf("subir al canal: %w", err)
	}
	var pie *string
	if p.Pie != "" {
		pie = ptr(p.Pie)
	}
	m := &waE2E.Message{}
	switch p.Tipo {
	case "sticker":
		ancho, alto, err := medios.DimensionesWebP(p.Datos)
		if err != nil {
			return 0, fmt.Errorf("sticker inválido: %w", err)
		}
		s := stickerMsg(up, p.Animado, ancho, alto, nil, nil)
		s.MediaKey, s.FileEncSHA256 = nil, nil
		m.StickerMessage = s
	case "imagen":
		m.ImageMessage = &waE2E.ImageMessage{URL: ptr(up.URL), DirectPath: ptr(up.DirectPath),
			FileSHA256: up.FileSHA256, FileLength: ptr(up.FileLength), Mimetype: ptr(p.Mimetype), Caption: pie}
	case "video":
		m.VideoMessage = &waE2E.VideoMessage{URL: ptr(up.URL), DirectPath: ptr(up.DirectPath),
			FileSHA256: up.FileSHA256, FileLength: ptr(up.FileLength), Mimetype: ptr(mimeMP4),
			Seconds: ptr(u32NoNeg(p.Segundos)), Width: ptr(u32NoNeg(p.Ancho)), Height: ptr(u32NoNeg(p.Alto)),
			JPEGThumbnail: p.Miniatura, Caption: pie}
	case "audio", "ptt":
		a := audioMsg(up, p.Segundos, p.Tipo == "ptt", p.Mimetype, nil)
		a.MediaKey, a.FileEncSHA256 = nil, nil
		m.AudioMessage = a
	case "documento":
		m.DocumentMessage = &waE2E.DocumentMessage{URL: ptr(up.URL), DirectPath: ptr(up.DirectPath),
			FileSHA256: up.FileSHA256, FileLength: ptr(up.FileLength), Mimetype: ptr(p.Mimetype),
			FileName: ptr(p.Nombre), Caption: pie}
	default:
		return 0, fmt.Errorf("no sé publicar %q en un canal", p.Tipo)
	}
	resp, err := c.wm().SendMessage(ctx, canal, m, whatsmeow.SendRequestExtra{MediaHandle: up.Handle})
	if err != nil {
		return 0, fmt.Errorf("publicar en el canal: %w", err)
	}
	return resp.ServerID, nil
}
