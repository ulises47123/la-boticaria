package bot

import (
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestBanderaDeS(t *testing.T) {
	for _, c := range []struct{ in, bandera, texto string }{
		{"-b hola mundo", "b", "hola mundo"},
		{"-B\nuno\ndos", "b", "uno\ndos"},
		{"-b", "b", ""},
		{"-s", "s", ""},
		{"-bien", "", "-bien"},
		{"hola -b", "", "hola -b"},
	} {
		if b, tx := banderaDeS(c.in); b != c.bandera || tx != c.texto {
			t.Errorf("banderaDeS(%q) = %q, %q", c.in, b, tx)
		}
	}
}

func TestStickerHojaManda(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, &convFake{g: g})
	b.umbral = -1
	correr(b, evento(yo, "A", texto(".s -b lista del super"), true))
	verificarSecuencia(t, g, []string{"conv:StickerHoja:lista del super", "sticker:hoja1:false", "sticker:hoja2:false"})
}

func TestStickerHojaDelCitado(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, &convFake{g: g})
	b.umbral = -1
	correr(b, evento(yo, "A", conCita(".s -b", "X", texto("lo citado")), true))
	if ev := g.lista(); ev[0] != "conv:StickerHoja:lo citado" {
		t.Fatalf("%v", ev)
	}
}

func TestStickerPartidoEnOrdenYDespuesElID(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, &convFake{g: g})
	b.umbral = -1
	correr(b, evento(yo, "A", imagen(".s -s"), true))
	verificarSecuencia(t, g, []string{"Descargar", "conv:StickerPartido",
		"sticker:parte1:false", "sticker:parte2:false", "texto:ID: " + yo.User})
}

func TestStickerPartidoSinImagen(t *testing.T) {
	for i, m := range []string{"texto", "video"} {
		g := &grabador{ident: []types.JID{yo}}
		b := nuevoBot(g, &convFake{g: g})
		b.umbral = -1
		msg := texto(".s -s")
		if i == 1 {
			msg = video(".s -s")
		}
		correr(b, evento(yo, "A", msg, true))
		if ev := g.lista(); len(ev) != 1 || !strings.Contains(ev[0], "Falta la imagen") {
			t.Fatalf("%s: %v", m, ev)
		}
	}
}
