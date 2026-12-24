package bot

import (
	"context"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

const (
	textoFaltaSonido = "*Falta el video*\n" +
		"Mandá .a junto con un video, o respondiendo a un video o un audio.\nPara un enlace usá .ytm https://..."
	textoMp3Falla = "*No pude sacar el sonido.*"
)

// extractorMp3 es la parte del conversor que usa .a (medios.Herramientas la cumple).
type extractorMp3 interface {
	Mp3(ctx context.Context, medio []byte) (mp3 []byte, segundos int, err error)
}

// sonidoDe dice si el mensaje trae algo con sonido: un video o un audio (nota de voz incluida).
func sonidoDe(c *waE2E.Message) bool {
	if t, ok := medioDe(c); ok && t == "video" {
		return true
	}
	return c.GetAudioMessage() != nil || strings.HasPrefix(c.GetDocumentMessage().GetMimetype(), "audio/")
}

// buscarSonido busca en el propio mensaje y, si no, en el citado.
func buscarSonido(contenido *waE2E.Message, id string) (Medio, bool) {
	if sonidoDe(contenido) {
		return Medio{Tipo: "video", Contenido: contenido, ID: id}, true
	}
	if citado := citadoDe(contenido); citado != nil && sonidoDe(citado) {
		return Medio{Tipo: "video", Contenido: citado, ID: contenido.GetExtendedTextMessage().GetContextInfo().GetStanzaID()}, true
	}
	return Medio{}, false
}

// comandoAudio implementa .a: manda solo el sonido, en MP3.
func (b *Bot) comandoAudio(e *events.Message, contenido *waE2E.Message) string {
	medio, hay := buscarSonido(contenido, e.Info.ID)
	if !hay {
		b.responder(e, textoFaltaSonido)
		return "uso"
	}
	clave := "a|" + e.Info.Chat.String() + "|" + medio.ID
	if !b.dup.Tomar(clave, b.reloj()) {
		return "duplicado"
	}
	defer b.dup.Terminar(clave, b.reloj())

	conv, err := b.conversor()
	if err != nil {
		return b.fallo(e, textoMp3Falla, err)
	}
	ext, ok := conv.(extractorMp3)
	if !ok {
		return b.fallo(e, textoMp3Falla, ErrorUsuario{Texto: textoSinConversor})
	}
	datos, err := b.bajar(medio, tiempoDescargaVideo)
	if err != nil {
		return b.fallo(e, textoMp3Falla, err)
	}
	type sonido struct {
		mp3 []byte
		seg int
	}
	r, err := convertir(b, "video", func(ctx context.Context) (sonido, error) {
		mp3, seg, err := ext.Mp3(ctx, datos)
		return sonido{mp3, seg}, err
	})
	if err != nil {
		return b.fallo(e, textoMp3Falla, err)
	}
	if err := b.enviar(context.Background(), func(ctx context.Context) error {
		return b.salida.EnviarAudio(ctx, e.Info.Chat, r.mp3, "audio/mpeg", r.seg, citaDe(e))
	}); err != nil {
		return b.fallo(e, textoMp3Falla, err)
	}
	return "ok"
}
