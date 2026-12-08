package bot

import (
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

// Medio es la imagen o video a convertir: el del propio mensaje o el del mensaje citado.
type Medio struct {
	Tipo      string         // "imagen" o "video"
	Contenido *waE2E.Message // mensaje que trae el archivo (para descargarlo)
	ID        string         // id del mensaje que trae el archivo (para el anti-duplicado)
}

// medioDe clasifica igual que medioDe() del JS: imagen, sticker -> imagen;
// video -> video; documento image/gif o video/* -> video; otro image/* -> imagen.
func medioDe(c *waE2E.Message) (string, bool) {
	switch {
	case c.GetImageMessage() != nil:
		return "imagen", true
	case c.GetVideoMessage() != nil:
		return "video", true
	case c.GetStickerMessage() != nil:
		return "imagen", true
	}
	mime := c.GetDocumentMessage().GetMimetype()
	switch {
	case strings.HasPrefix(mime, "image/"):
		if mime == "image/gif" {
			return "video", true
		}
		return "imagen", true
	case strings.HasPrefix(mime, "video/"):
		return "video", true
	}
	return "", false
}

// buscarMedio devuelve el medio del propio mensaje o, si no hay, el del mensaje citado.
// id es el id del mensaje que se está procesando.
func buscarMedio(contenido *waE2E.Message, id string) (Medio, bool) {
	if t, ok := medioDe(contenido); ok {
		return Medio{Tipo: t, Contenido: contenido, ID: id}, true
	}
	ci := contenido.GetExtendedTextMessage().GetContextInfo()
	citado := citadoDe(contenido)
	if citado == nil {
		return Medio{}, false
	}
	if t, ok := medioDe(citado); ok {
		return Medio{Tipo: t, Contenido: citado, ID: ci.GetStanzaID()}, true
	}
	return Medio{}, false
}

// citadoDe devuelve el mensaje al que se respondió, sin envoltorios (efímeros, ver once).
func citadoDe(contenido *waE2E.Message) *waE2E.Message {
	q := contenido.GetExtendedTextMessage().GetContextInfo().GetQuotedMessage()
	if q == nil {
		return nil
	}
	return events.UnwrapMessage(q)
}

// textoDe es el texto del mensaje, o el pie de foto/video/documento (como el JS).
func textoDe(c *waE2E.Message) string {
	t := c.GetConversation()
	if t == "" {
		t = c.GetExtendedTextMessage().GetText()
	}
	if t == "" {
		t = c.GetImageMessage().GetCaption()
	}
	if t == "" {
		t = c.GetVideoMessage().GetCaption()
	}
	if t == "" {
		t = c.GetDocumentMessage().GetCaption()
	}
	return strings.TrimSpace(t)
}
