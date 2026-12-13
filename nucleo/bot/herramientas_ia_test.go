package bot

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ia"
)

// ajeno es alguien que no es dueño ni administrador en estas pruebas.
var ajeno = types.NewJID("5491100000002", types.DefaultUserServer)

// botHerramientas arma un bot con la IA, las notas, las descargas y el conversor dados. admins son números de
// administradores; el dueño es yo.
func botHerramientas(g *grabador, a Asistente, n Notas, bj Descargas, c Conversor, comandos map[string]bool, admins ...string) *Bot {
	return Nuevo(Opciones{
		Enviador:         g,
		Conversor:        c,
		Descargas:        bj,
		IA:               a,
		Notas:            n,
		Config:           Config{Responder: ResponderTodos, Administradores: admins, Comandos: comandos},
		Reloj:            func() time.Time { return ahora },
		IntervaloEdicion: -1,
		UmbralReaccion:   -1,
	})
}

// bajadorConCancion es un Descargas que devuelve una canción y un video de prueba.
func bajadorConCancion() *bajadorFalso {
	return &bajadorFalso{cancion: cancionPrueba, video: videoPrueba}
}

func TestHerramientasOfrecidasSegunQuienPide(t *testing.T) {
	casos := []struct {
		nombre   string
		e        func() *events.Message
		notas    bool
		bajador  bool
		comandos map[string]bool
		want     []string
	}{
		{"otro en privado", func() *events.Message { return mensajeDe(ajeno, "H1", "/mica hola", "Ana") }, true, true, nil,
			[]string{"musica", "sticker"}},
		{"admin en privado", func() *events.Message { return mensajeDe(otro, "H2", "/mica hola", "Ana") }, true, true, nil,
			[]string{"musica", "sticker", "descargar"}},
		{"dueño en Yo", func() *events.Message { return mensajeDueno(yo, "H3", "/mica hola") }, true, true, nil,
			[]string{"crear_nota", "musica", "sticker", "descargar"}},
		{"dueño sin Mis notas", func() *events.Message { return mensajeDueno(yo, "H4", "/mica hola") }, false, true, nil,
			[]string{"musica", "sticker", "descargar"}},
		{"sin descargas", func() *events.Message { return mensajeDueno(yo, "H5", "/mica hola") }, true, false, nil,
			[]string{"crear_nota", "sticker"}},
		{"sticker apagado", func() *events.Message { return mensajeDueno(yo, "H6", "/mica hola") }, true, true,
			map[string]bool{"sticker": false}, []string{"crear_nota", "musica", "descargar"}},
	}
	for _, c := range casos {
		g := &grabador{ident: []types.JID{yo}}
		n := nuevasNotas(c.notas)
		var bj Descargas
		if c.bajador {
			bj = bajadorConCancion()
		}
		a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "ok"}
		b := botHerramientas(g, a, n, bj, nil, c.comandos, otro.User)
		correr(b, c.e())
		if len(a.herramientasRecibidas) != 1 || !reflect.DeepEqual(a.herramientasRecibidas[0], c.want) {
			t.Errorf("%s: herramientas ofrecidas = %q; se esperaba %q", c.nombre, a.herramientasRecibidas, c.want)
		}
	}
}

func TestCrearNotaSoloElDueno(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	a := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "crear_nota", Args: map[string]string{"texto": "llamar a Ana"}}}
	b := botHerramientas(g, a, n, nil, nil, nil)
	correr(b, mensajeDueno(yo, "A1", "/mica anotá llamar a Ana"))
	if !reflect.DeepEqual(n.agregadas, []string{"personal|llamar a Ana"}) {
		t.Fatalf("agregadas = %q", n.agregadas)
	}
	if !reflect.DeepEqual(g.lista(), []string{"texto:Anotado (personal)."}) {
		t.Fatalf("eventos = %q", g.lista())
	}

	// Otro: no se guarda nada, aunque la IA lo pida.
	g2 := &grabador{ident: []types.JID{yo}}
	n2 := nuevasNotas(true)
	a2 := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "crear_nota", Args: map[string]string{"texto": "secreto"}}}
	correr(botHerramientas(g2, a2, n2, nil, nil, nil), mensajeDe(ajeno, "A2", "/mica anotá secreto", "Ana"))
	if len(n2.agregadas) != 0 {
		t.Fatalf("otro no puede crear notas: %q", n2.agregadas)
	}
	if !reflect.DeepEqual(g2.lista(), []string{"texto:Eso solo lo puede hacer el dueño."}) {
		t.Fatalf("eventos = %q", g2.lista())
	}
}

func TestCrearNotaNuncaEsPublicaPorElTexto(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	a := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "crear_nota", Args: map[string]string{"texto": "publica abrimos a las 9"}}}
	correr(botHerramientas(g, a, n, nil, nil, nil), mensajeDueno(yo, "A3", "/mica anotá eso"))
	if !reflect.DeepEqual(n.agregadas, []string{"personal|publica abrimos a las 9"}) {
		t.Fatalf("la IA no decide el tipo: agregadas = %q", n.agregadas)
	}
}

func TestMusicaBuscaConElMismoComandoBuscar(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := bajadorConCancion()
	a := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "musica", Args: map[string]string{"busqueda": "Soda Stereo"}}}
	correr(botHerramientas(g, a, nil, bj, nil, nil), mensajeDe(ajeno, "B1", "/mica poneme Soda Stereo", "Ana"))
	if !reflect.DeepEqual(bj.lista(), []string{"buscar:Soda Stereo"}) {
		t.Fatalf("llamadas al bajador = %q", bj.lista())
	}
	if !contieneEvento(g.lista(), "audio:audio/mpeg:200") {
		t.Fatalf("debía mandar el audio de la canción: %q", g.lista())
	}
}

func TestDescargarSoloConEnlaceLiteralYPermiso(t *testing.T) {
	const enlace = "https://x.example/v/1"
	casos := []struct {
		nombre  string
		e       *events.Message
		accion  ia.Accion
		llamada string
		evento  string
	}{
		{"dueño con el enlace en el mensaje", mensajeDueno(yo, "C1", "/mica bajá "+enlace), ia.Accion{Herramienta: "descargar", Args: map[string]string{"url": enlace}},
			"contenido:" + enlace, "video:75:480x270"},
		{"admin con el enlace en el citado", evento(otro, "C2", conCita("/mica bajá esto", "S1", texto(enlace)), false),
			ia.Accion{Herramienta: "descargar", Args: map[string]string{"url": enlace}}, "contenido:" + enlace, "video:75:480x270"},
		{"enlace inventado", mensajeDueno(yo, "C3", "/mica bajá algo"), ia.Accion{Herramienta: "descargar", Args: map[string]string{"url": "https://otro.example/x"}},
			"", "texto:" + textoDescargaSinEnlace},
		{"no es una URL", mensajeDueno(yo, "C4", "/mica bajá x.example"), ia.Accion{Herramienta: "descargar", Args: map[string]string{"url": "x.example"}},
			"", "texto:" + textoDescargaSinEnlace},
		{"otro que no es admin", mensajeDe(ajeno, "C5", "/mica bajá "+enlace, "Ana"), ia.Accion{Herramienta: "descargar", Args: map[string]string{"url": enlace}},
			"", "texto:Eso solo lo puede hacer el dueño o un administrador."},
	}
	for _, c := range casos {
		g := &grabador{ident: []types.JID{yo}}
		bj := bajadorConCancion()
		accion := c.accion
		a := &asistenteFalso{activo: true, nombre: "Mica", accion: &accion}
		correr(botHerramientas(g, a, nuevasNotas(true), bj, nil, nil, otro.User), c.e)
		if c.llamada == "" {
			if len(bj.lista()) != 0 {
				t.Errorf("%s: no debía bajar nada: %q", c.nombre, bj.lista())
			}
		} else if !reflect.DeepEqual(bj.lista(), []string{c.llamada}) {
			t.Errorf("%s: llamadas = %q; se esperaba %q", c.nombre, bj.lista(), c.llamada)
		}
		if !contieneEvento(g.lista(), c.evento) {
			t.Errorf("%s: eventos = %q; falta %q", c.nombre, g.lista(), c.evento)
		}
	}
}

func TestStickerConMediaOAvisa(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	conv := &convFake{g: g}
	a := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "sticker"}}
	b := botHerramientas(g, a, nil, nil, conv, nil)

	// Con la imagen en el propio mensaje.
	correr(b, evento(otro, "S1", imagen("/mica haceme un sticker"), false))
	if !contieneEvento(g.lista(), "conv:StickerDeImagen") || !contieneEvento(g.lista(), "sticker:webp:false") {
		t.Fatalf("con imagen debía hacer el sticker: %q", g.lista())
	}

	// Con la imagen en el mensaje citado.
	g.eventos = nil
	correr(b, evento(otro, "S2", conCita("/mica haceme un sticker", "IMG1", imagen("")), false))
	if !contieneEvento(g.lista(), "sticker:webp:false") {
		t.Fatalf("con imagen citada debía hacer el sticker: %q", g.lista())
	}

	// Sin imagen ni video: aviso, y no se convierte nada.
	g.eventos = nil
	correr(b, mensajeDe(ajeno, "S3", "/mica haceme un sticker", "Ana"))
	if !reflect.DeepEqual(g.lista(), []string{"texto:" + textoStickerSinMedio}) {
		t.Fatalf("sin media: eventos = %q", g.lista())
	}
}

func TestMusicaApagadaNoSeEjecuta(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := bajadorConCancion()
	a := &asistenteFalso{activo: true, nombre: "Mica", accion: &ia.Accion{Herramienta: "musica", Args: map[string]string{"busqueda": "x"}}}
	correr(botHerramientas(g, a, nil, bj, nil, map[string]bool{"buscar": false}), mensajeDe(ajeno, "M1", "/mica poneme algo", "Ana"))
	if len(bj.lista()) != 0 {
		t.Fatalf("con /buscar apagado no debe bajar: %q", bj.lista())
	}
	if !reflect.DeepEqual(g.lista(), []string{"texto:" + textoHerramientaApagada}) {
		t.Fatalf("eventos = %q", g.lista())
	}
}

func TestSinAccionSoloTexto(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "Hola"}
	correr(botHerramientas(g, a, nil, bajadorConCancion(), nil, nil), mensajeDe(ajeno, "N1", "/mica hola", "Ana"))
	if !reflect.DeepEqual(g.lista(), []string{"texto:💬 *Mica:* Hola"}) {
		t.Fatalf("eventos = %q", g.lista())
	}
}

func TestEstaEnMensajeSoloURLLiterales(t *testing.T) {
	casos := []struct {
		enlace string
		textos []string
		want   bool
	}{
		{"https://x.example/v/1", []string{"bajá   https://x.example/v/1  gracias"}, true},
		{"https://x.example/v/1", []string{"", "https://x.example/v/1"}, true},
		{"https://x.example/v/2", []string{"https://x.example/v/1"}, false},
		{"https://x.example/v/1", []string{"sin enlace"}, false},
		{"x.example/v/1", []string{"x.example/v/1"}, false},
		{"", []string{"algo"}, false},
	}
	for _, c := range casos {
		if got := estaEnMensaje(c.enlace, c.textos...); got != c.want {
			t.Errorf("estaEnMensaje(%q, %q) = %v; se esperaba %v", c.enlace, c.textos, got, c.want)
		}
	}
}

// contieneEvento dice si algún evento empieza con el texto dado.
func contieneEvento(eventos []string, prefijo string) bool {
	for _, e := range eventos {
		if strings.HasPrefix(e, prefijo) {
			return true
		}
	}
	return false
}

func TestIntencionDirectaReconocePedidosClaros(t *testing.T) {
	for _, c := range []struct {
		texto  string
		quiero bool
	}{
		{"bajame este video https://www.tiktok.com/@a/video/1", true},
		{"descargá https://x.com/a/status/1 porfa", true},
		{"qué opinás de https://x.com/a/status/1", false},
		{"bajame algo de música", false},
	} {
		tiene := rePedirDescarga.MatchString(c.texto) && reEnlace.FindString(c.texto) != ""
		if tiene != c.quiero {
			t.Errorf("%q: se esperaba %v", c.texto, c.quiero)
		}
	}
	if !rePedirSticker.MatchString("haceme un sticker de esto") || rePedirSticker.MatchString("haceme un resumen") {
		t.Error("el pedido de sticker no se reconoce bien")
	}
}
