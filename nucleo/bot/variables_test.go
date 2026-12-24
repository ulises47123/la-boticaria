package bot

import (
	"reflect"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/ia"
)

func TestPrepararVariablesOcultaLosEnlaces(t *testing.T) {
	c := conCita("x", "S1", texto("mirá https://vm.tiktok.com/SECRETO1/ y otra"))
	got, v := prepararVariables(c, "V1", "compará https://x.com/a/status/1, www.youtube.com/watch?v=2 y instagram.com/p/3 con ana@mail.com")
	want := "compará {link1}, {link2} y {link3} con ana@mail.com\n[Variables del mensaje: {link4} (enlace del mensaje citado)]"
	if got != want {
		t.Fatalf("texto = %q", got)
	}
	enlaces := []string{"https://x.com/a/status/1", "https://www.youtube.com/watch?v=2", "https://instagram.com/p/3", "https://vm.tiktok.com/SECRETO1/"}
	if !reflect.DeepEqual(v.enlaces, enlaces) {
		t.Fatalf("enlaces = %q", v.enlaces)
	}
	if s := v.restaurar("ver {link4} y {link9}"); s != "ver https://vm.tiktok.com/SECRETO1/ y {link9}" {
		t.Errorf("restaurar = %q", s)
	}
	if s := nombrar("Bajo {link1} y miro {imagen}."); s != "Bajo el enlace y miro la imagen." {
		t.Errorf("nombrar = %q", s)
	}
}

func TestLaIANoVeElEnlaceYElBotLoBaja(t *testing.T) {
	const enlace = "https://x.example/SECRETO"
	g := &grabador{ident: []types.JID{yo}}
	bj := bajadorConCancion()
	a := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "descargar", Args: map[string]string{"link": "link1"}}}
	// Sin palabras de «bajar»: decide la IA, no el atajo.
	correr(botHerramientas(g, a, nil, bj, nil, nil, otro.User), evento(otro, "V2", conCita("/mica quiero esto", "S1", texto(enlace)), false))
	consultas := a.lista()
	if len(consultas) != 1 || strings.Contains(consultas[0], "SECRETO") || !strings.Contains(consultas[0], "{link1}") {
		t.Fatalf("consultas = %q", consultas)
	}
	if !reflect.DeepEqual(bj.lista(), []string{"contenido:" + enlace}) {
		t.Fatalf("llamadas = %q", bj.lista())
	}
}

func TestLaIASabeQueHayImagenPeroNoLaRecibe(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	conv := &convFake{g: g}
	a := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "sticker", Args: map[string]string{}}}
	correr(botHerramientas(g, a, nil, nil, conv, nil), evento(otro, "V3", conCita("/mica convertime esto", "IMG1", imagen("")), false))
	if consultas := a.lista(); len(consultas) != 1 || !strings.HasSuffix(consultas[0], "convertime esto\n[Variables del mensaje: {imagen}]") {
		t.Fatalf("consultas = %q", consultas)
	}
	if !contieneEvento(g.lista(), "sticker:webp:false") {
		t.Fatalf("eventos = %q", g.lista())
	}
}

func TestMusicaDescritaMuestraLasOtrasOpciones(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := bajadorConCancion()
	a := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "musica",
		Args: map[string]string{"busqueda": "My Heart Will Go On", "otras": "Hymn to the Sea"}}}
	correr(botHerramientas(g, a, nil, bj, nil, nil), mensajeDe(ajeno, "V4", "/mica la música del barco que se hunde", "Ana"))
	if !reflect.DeepEqual(bj.lista(), []string{"buscar:My Heart Will Go On"}) {
		t.Fatalf("llamadas = %q", bj.lista())
	}
	if !contieneEvento(g.lista(), "texto:💬 *Mica:* Busco *My Heart Will Go On*. Si no es esa, puede ser: Hymn to the Sea.") {
		t.Fatalf("eventos = %q", g.lista())
	}
}

func TestStickerConSonidoSinIA(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	a := &asistenteFalso{activo: true, nombre: "Mica"}
	b := botHerramientas(g, a, nil, nil, &convFake{g: g}, nil)
	e := evento(otro, "V5", conCita("/mica haceme un sticker con sonido", "VID1", video("")), false)
	acc := b.intencionDirecta(e, "haceme un sticker con sonido")
	if acc == nil || acc.Herramienta != ia.HerramientaStickerSonido {
		t.Fatalf("acción = %+v", acc)
	}
}
