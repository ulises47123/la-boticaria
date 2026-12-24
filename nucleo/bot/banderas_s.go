package bot

import (
	"context"
	"regexp"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

const (
	textoFaltaTextoHoja = "*Falta el texto*\nEscribilo después de la bandera:\n.s -b tu texto\n" +
		"O respondé a un mensaje con .s -b"
	textoFaltaImagenPartir = "*Falta la imagen*\nMandá una foto rectangular con .s -s, o respondé a una con .s -s"
	textoPartirFalla       = "*No pude partir la imagen.*"
)

// reBanderaS reconoce /s -b (hoja de carpeta) y /s -s (imagen partida en dos).
var reBanderaS = regexp.MustCompile(`(?is)^-([bs])(?:\s+(.*))?$`)

// banderaDeS separa la bandera del resto. Sin bandera conocida devuelve "".
func banderaDeS(resto string) (bandera, texto string) {
	m := reBanderaS.FindStringSubmatch(resto)
	if m == nil {
		return "", resto
	}
	return strings.ToLower(m[1]), strings.TrimSpace(m[2])
}

// stickerHoja implementa /s -b: el texto escrito en una hoja arrugada, en uno o dos stickers.
func (b *Bot) stickerHoja(e *events.Message, contenido *waE2E.Message, letras string) string {
	if letras == "" {
		letras = textoDe(citadoDe(contenido))
	}
	if letras == "" {
		b.responder(e, textoFaltaTextoHoja)
		return "uso"
	}
	conv, err := b.conversor()
	if err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	partes, err := convertir(b, "imagen", func(ctx context.Context) ([][]byte, error) {
		return conv.StickerHoja(ctx, letras)
	})
	if err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	if err := b.enviarPartes(e, partes); err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	return "ok"
}

// stickerPartido implementa /s -s: parte una imagen rectangular en dos stickers, los manda en
// orden y después, aparte, el ID de quien lo pidió.
func (b *Bot) stickerPartido(e *events.Message, contenido *waE2E.Message) string {
	medio, hay := buscarMedio(contenido, e.Info.ID)
	if !hay || medio.Tipo != "imagen" {
		b.responder(e, textoFaltaImagenPartir)
		return "uso"
	}
	clave := "s-s|" + e.Info.Chat.String() + "|" + medio.ID
	if !b.dup.Tomar(clave, b.reloj()) {
		return "duplicado"
	}
	defer b.dup.Terminar(clave, b.reloj())

	conv, err := b.conversor()
	if err != nil {
		return b.fallo(e, textoPartirFalla, err)
	}
	datos, err := b.bajar(medio, tiempoDescarga)
	if err != nil {
		return b.fallo(e, textoPartirFalla, err)
	}
	partes, err := convertir(b, "imagen", func(ctx context.Context) ([][]byte, error) {
		return conv.StickerPartido(ctx, datos)
	})
	if err != nil {
		return b.fallo(e, textoPartirFalla, err)
	}
	if err := b.enviarPartes(e, partes); err != nil {
		return b.fallo(e, textoPartirFalla, err)
	}
	// Con canal, el ID tiene que llegar después de las dos partes.
	b.responderTras(e, "ID: "+strings.SplitN(usuarioDe(e), "@", 2)[0])
	return "ok"
}

// enviarPartes manda los stickers de a uno y en orden. Si uno falla no sigue.
func (b *Bot) enviarPartes(e *events.Message, partes [][]byte) error {
	for _, webp := range partes {
		if err := b.enviar(context.Background(), func(ctx context.Context) error {
			return b.salida.EnviarSticker(ctx, e.Info.Chat, webp, false, citaDe(e))
		}); err != nil {
			return err
		}
	}
	return nil
}
