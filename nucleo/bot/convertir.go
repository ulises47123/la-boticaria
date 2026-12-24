package bot

import (
	"context"
	"path/filepath"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/descargas"
)

// Conversión universal: /ins sin enlace, junto con un video o respondiendo a uno, lo devuelve en un MP4 que
// WhatsApp reproduce. Usa la misma conversión que los videos de los enlaces.

// maxBytesConvertir es el tope del archivo que se baja para convertir: se carga entero en la memoria del celular.
const maxBytesConvertir = 100 << 20

const (
	textoConvertirPesado = "Ese archivo pesa más de 100 MB, no lo puedo convertir."
	textoConvertirNo     = "*Eso no es un video*\nCon /ins puedo convertir videos y GIF."
)

// conversorArchivos convierte un archivo de video ya bajado. *descargas.Descargador lo implementa.
type conversorArchivos interface {
	Archivo(ctx context.Context, datos []byte, titulo string, avance descargas.Avance) (*descargas.Video, error)
}

var _ conversorArchivos = (*descargas.Descargador)(nil)

// extensionesVideo son las de los documentos que WhatsApp suele mandar con un tipo genérico.
var extensionesVideo = map[string]bool{
	".mp4": true, ".m4v": true, ".mov": true, ".mkv": true, ".webm": true, ".avi": true, ".wmv": true,
	".flv": true, ".3gp": true, ".3g2": true, ".ts": true, ".mts": true, ".m2ts": true, ".mpg": true,
	".mpeg": true, ".vob": true, ".ogv": true, ".gif": true,
}

// esVideoConvertible dice si el mensaje trae un video: como video, o como documento por su tipo o su extensión.
func esVideoConvertible(c *waE2E.Message) bool {
	if tipo, ok := medioDe(c); ok {
		return tipo == "video"
	}
	return extensionesVideo[strings.ToLower(filepath.Ext(c.GetDocumentMessage().GetFileName()))]
}

// medioParaConvertir busca un archivo en el mensaje y, si no hay, en el citado. hay = false si no hay ninguno;
// si hay uno que no es un video, el Medio vuelve con Tipo vacío.
func medioParaConvertir(contenido *waE2E.Message, id string) (medio Medio, hay bool) {
	idCitado := contenido.GetExtendedTextMessage().GetContextInfo().GetStanzaID()
	for _, m := range []Medio{{Contenido: contenido, ID: id}, {Contenido: citadoDe(contenido), ID: idCitado}} {
		if m.Contenido == nil {
			continue
		}
		if esVideoConvertible(m.Contenido) {
			m.Tipo = "video"
			return m, true
		}
		if _, ok := medioDe(m.Contenido); ok || m.Contenido.GetDocumentMessage() != nil || m.Contenido.GetAudioMessage() != nil {
			return m, true
		}
	}
	return Medio{}, false
}

// comandoConvertir atiende /ins sin enlace. hay = false si no hay ningún archivo: el llamador pide el enlace.
func (b *Bot) comandoConvertir(e *events.Message, rx *reaccion) (res, detalle string, hay bool) {
	medio, hay := medioParaConvertir(events.UnwrapMessage(e.RawMessage), e.Info.ID)
	if !hay {
		return "", "", false
	}
	if medio.Tipo != "video" {
		b.responder(e, textoConvertirNo)
		return "uso", "", true
	}
	conv, ok := b.descargas().(conversorArchivos)
	if !ok {
		b.responder(e, textoSinConversor)
		return "sin_descargas", "", true
	}
	video, doc := medio.Contenido.GetVideoMessage(), medio.Contenido.GetDocumentMessage()
	if max(video.GetFileLength(), doc.GetFileLength()) > maxBytesConvertir {
		b.responder(e, textoConvertirPesado)
		return "uso", "", true
	}
	titulo := strings.TrimSuffix(doc.GetFileName(), filepath.Ext(doc.GetFileName()))
	if titulo == "" {
		titulo = "Video"
	}
	res, detalle = b.pedido(e, "convertir", medio.ID, textoConvirtiendo, rx, func(ctx context.Context, p *progreso) error {
		datos, err := b.bajar(medio, tiempoDescargaVideo)
		if err != nil {
			return err
		}
		v, err := conv.Archivo(ctx, datos, titulo, p.avance)
		if err != nil {
			return err
		}
		return b.enviarVideo(ctx, e, p, v)
	})
	return res, detalle, true
}
