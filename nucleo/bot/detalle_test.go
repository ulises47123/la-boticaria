package bot

import (
	"bytes"
	"errors"
	"log"
	"os"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
)

const detalleYtdlp = "ERROR: [TikTok] 7123456789: Unable to download webpage: HTTP Error 403: Forbidden"

// TestErrorDeDescargaSoloTextoAlChat: un descargas.ErrorUsuario manda al chat solo su Texto. El Detalle
// (la salida técnica de yt-dlp) queda en el log y en el registro, nunca en el chat.
func TestErrorDeDescargaSoloTextoAlChat(t *testing.T) {
	var bitacora bytes.Buffer
	log.SetOutput(&bitacora)
	defer log.SetOutput(os.Stderr)

	const textoChat = "TikTok no dejó bajar ese video. Probá de nuevo en un rato o con otro enlace."
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{errVideo: descargas.ErrorUsuario{Texto: textoChat, Detalle: detalleYtdlp}}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "D1", texto("/ins https://vt.tiktok.com/ZSswDpBPP/"), true))
	b.Esperar()

	enviados := g.lista()
	for _, e := range enviados {
		if strings.Contains(e, "403") || strings.Contains(e, "Unable") || strings.Contains(e, "ERROR") {
			t.Errorf("el detalle técnico llegó al chat: %q (envíos: %q)", e, enviados)
		}
	}
	if enviados[len(enviados)-1] != "texto:"+textoChat {
		t.Errorf("último envío = %q; quiero solo el texto propio", enviados[len(enviados)-1])
	}
	if !strings.Contains(bitacora.String(), "403") {
		t.Errorf("el detalle no quedó en el log: %q", bitacora.String())
	}
	reg := b.Registro().Ultimas(1)
	if len(reg) != 1 || reg[0].Resultado != "error_usuario" || reg[0].Detalle != detalleYtdlp {
		t.Errorf("registro = %+v; quiero resultado error_usuario con el detalle", reg)
	}
}

// TestErrorDeDescargaCrudoNoSeMandaAlChat: un error que no es ErrorUsuario (texto crudo de una librería)
// nunca llega al chat: va el mensaje fijo y el detalle se queda en el log.
func TestErrorDeDescargaCrudoNoSeMandaAlChat(t *testing.T) {
	var bitacora bytes.Buffer
	log.SetOutput(&bitacora)
	defer log.SetOutput(os.Stderr)

	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{errVideo: errors.New(detalleYtdlp)}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "D2", texto("/ins https://vt.tiktok.com/ZSswDpBPP/"), true))
	b.Esperar()

	for _, e := range g.lista() {
		if strings.Contains(e, "403") || strings.Contains(e, "Unable") {
			t.Errorf("texto crudo en el chat: %q", e)
		}
	}
	if !strings.Contains(g.lista()[len(g.lista())-1], textoNoBajoDetalle) {
		t.Errorf("último envío = %q; quiero el mensaje fijo", g.lista()[len(g.lista())-1])
	}
}
