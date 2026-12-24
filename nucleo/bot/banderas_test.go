package bot

import (
	"reflect"
	"testing"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/medios"
)

func TestBanderasSa(t *testing.T) {
	casos := []struct {
		resto, mala string
		quiero      medios.Recorte
	}{
		{"", "", medios.Recorte{}},
		{"-c", "", medios.Recorte{Circulo: true}},
		{"-L", "", medios.Recorte{Rectangulo: true}},
		{"—c -l", "", medios.Recorte{Circulo: true, Rectangulo: true}},
		{"https://a.example/mi-video -c", "", medios.Recorte{Circulo: true}},
		{"- mirá esto", "", medios.Recorte{}},
		{"-1", "", medios.Recorte{}},
		{"— -- -) -c", "", medios.Recorte{Circulo: true}},
		{"-f", "", medios.Recorte{SinFondo: true}},
		{"—F -c -l", "", medios.Recorte{Circulo: true, Rectangulo: true, SinFondo: true}},
		{"-x", "-x", medios.Recorte{}},
		{"-cl", "-cl", medios.Recorte{}},
	}
	for _, c := range casos {
		r, mala := banderasSa(c.resto)
		if r != c.quiero || mala != c.mala {
			t.Errorf("banderasSa(%q) = %+v, %q", c.resto, r, mala)
		}
	}
}

func TestComandoSaConBanderas(t *testing.T) {
	for texto, quiero := range map[string][]string{
		"/sa -c": {"Descargar", "conv:StickerConSonido:c", "conv:Dimensiones", "sticker-sonido"},
		".sa -l": {"Descargar", "conv:StickerConSonido:l", "conv:Dimensiones", "sticker-sonido"},
		"/sa -f": {"Descargar", "conv:StickerConSonido:f", "conv:Dimensiones", "sticker-sonido"},
		"/sa -z": {"texto:*La bandera -z no existe en /sa.*\n" + textoBanderasSa},
	} {
		g := &grabador{ident: []types.JID{yo}}
		b := nuevoBot(g, &convFake{g: g})
		correr(b, evento(yo, "B1", video(texto), true))
		if ev := g.lista(); !reflect.DeepEqual(ev, quiero) {
			t.Errorf("%s: %q", texto, ev)
		}
	}
}
