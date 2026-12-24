package bot

import (
	"log"
	"path/filepath"
	"sort"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/reflect/protoreflect"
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
	return desenvolver(q)
}

// desenvolver es events.UnwrapMessage más associatedChildMessage (p. ej. la versión HD de una foto),
// que whatsmeow no abre.
func desenvolver(m *waE2E.Message) *waE2E.Message {
	m = events.UnwrapMessage(m)
	if hijo := m.GetAssociatedChildMessage().GetMessage(); hijo != nil {
		return events.UnwrapMessage(hijo)
	}
	return m
}

// Los documentos que llegan con un tipo genérico se reconocen por la extensión del nombre. HEIC no
// está: el conversor no la lee de forma confiable. Las de video son extensionesVideo.
var (
	extensionesAudio = map[string]bool{
		".mp3": true, ".m4a": true, ".aac": true, ".ogg": true, ".opus": true, ".wav": true, ".flac": true,
		".amr": true, ".wma": true, ".3ga": true,
	}
	extensionesFoto = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
)

// tipoArchivo es medioDe más el audio, con los documentos de tipo genérico: es el criterio de .z y
// .a. Devuelve "imagen", "video" o "audio". Un tipo real manda sobre la extensión.
func tipoArchivo(c *waE2E.Message) (string, bool) {
	if c.GetAudioMessage() != nil {
		return "audio", true
	}
	if t, ok := medioDe(c); ok {
		return t, true
	}
	doc := c.GetDocumentMessage()
	if doc == nil {
		return "", false
	}
	mime, _, _ := strings.Cut(strings.ToLower(doc.GetMimetype()), ";")
	switch mime = strings.TrimSpace(mime); {
	case strings.HasPrefix(mime, "audio/"):
		return "audio", true
	case mime != "" && mime != "application/octet-stream" && mime != "application/ogg":
		return "", false
	}
	switch ext := strings.ToLower(filepath.Ext(doc.GetFileName())); {
	case extensionesAudio[ext]:
		return "audio", true
	case extensionesFoto[ext]:
		return "imagen", true
	case extensionesVideo[ext]:
		return "video", true
	}
	return "", false
}

// formaDe nombra los tipos de un mensaje ("ephemeralMessage>imageMessage") para el registro. Solo
// nombres de campos del protocolo, nunca contenido.
func formaDe(m *waE2E.Message) string {
	if m == nil {
		return "ninguno"
	}
	var partes []string
	m.ProtoReflect().Range(func(campo protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		nombre := string(campo.Name())
		if nombre == "messageContextInfo" || nombre == "senderKeyDistributionMessage" {
			return true
		}
		if campo.Kind() == protoreflect.MessageKind && !campo.IsList() && !campo.IsMap() {
			if envoltorio, ok := v.Message().Interface().(*waE2E.FutureProofMessage); ok {
				nombre += ">" + formaDe(envoltorio.GetMessage())
			}
		}
		partes = append(partes, nombre)
		return true
	})
	if len(partes) == 0 {
		return "vacío"
	}
	sort.Strings(partes)
	return strings.Join(partes, "+")
}

// anotarUso deja en el registro por qué un comando terminó en "uso": el motivo, el tipo del mensaje
// propio y del citado y sus mimetypes. Nada de contenido, nombres, números ni JID.
func anotarUso(cmd, motivo string, e *events.Message, contenido *waE2E.Message) {
	mimeDe := func(c *waE2E.Message) string {
		for _, m := range []interface{ GetMimetype() string }{
			c.GetDocumentMessage(), c.GetImageMessage(), c.GetVideoMessage(), c.GetAudioMessage(),
			c.GetStickerMessage(), c.GetPtvMessage(),
		} {
			if t := m.GetMimetype(); t != "" {
				return t
			}
		}
		return ""
	}
	log.Printf("[bot] /%s uso: motivo=%s propio=%s mimetype=%.60q citado=%s mimetype_citado=%.60q", cmd, motivo,
		formaDe(e.RawMessage), mimeDe(contenido),
		formaDe(contenido.GetExtendedTextMessage().GetContextInfo().GetQuotedMessage()), mimeDe(citadoDe(contenido)))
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
