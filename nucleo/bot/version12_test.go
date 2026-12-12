package bot

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/wa"
)

var admin = types.NewJID("5491155550001", types.DefaultUserServer)

func boolPtr(v bool) *bool { return &v }

// grabadorReacciones suma Reaccionar al grabador y anota cada emoji en orden.
type grabadorReacciones struct {
	*grabador
	mu          sync.Mutex
	reacciones  []string
	errReaccion error
}

func (g *grabadorReacciones) Reaccionar(_ context.Context, _ wa.Clave, emoji string) error {
	g.mu.Lock()
	g.reacciones = append(g.reacciones, emoji)
	g.mu.Unlock()
	return g.errReaccion
}

func (g *grabadorReacciones) lista() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.reacciones...)
}

// esperarReaccion espera (hasta 5 s) a que llegue la reacción dada.
func esperarReaccion(t *testing.T, g *grabadorReacciones, emoji string) {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) {
		for _, r := range g.lista() {
			if r == emoji {
				return
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("no llegó la reacción %q; llegaron %q", emoji, g.lista())
}

// botConReacciones arma un bot que responde a todos, con reacciones activas y el umbral dado.
func botConReacciones(g *grabadorReacciones, c Conversor, bj Descargas, cfg Config, umbral time.Duration) *Bot {
	cfg.Responder = ResponderTodos
	cfg.Reacciones = ReaccionesPorDefecto()
	return Nuevo(Opciones{
		Enviador:         g,
		Conversor:        c,
		Descargas:        bj,
		Config:           cfg,
		Reloj:            func() time.Time { return ahora },
		IntervaloEdicion: -1,
		UmbralReaccion:   umbral,
	})
}

// convBloqueado espera a que se cierre gate antes de hacer el sticker de texto.
type convBloqueado struct {
	convFake
	gate chan struct{}
}

func (c *convBloqueado) StickerDeTexto(ctx context.Context, texto string) ([]byte, error) {
	<-c.gate
	return c.convFake.StickerDeTexto(ctx, texto)
}

// bajadorBloqueado espera a que se cierre gate antes de devolver el video.
type bajadorBloqueado struct {
	gate  chan struct{}
	video *descargas.Video
}

func (f *bajadorBloqueado) Buscar(context.Context, string, descargas.Avance) (*descargas.Cancion, error) {
	return nil, errors.New("no usado")
}

func (f *bajadorBloqueado) VideoYoutube(context.Context, string, descargas.Avance) (*descargas.Video, error) {
	return nil, errors.New("no usado")
}

func (f *bajadorBloqueado) Enlace(context.Context, string, descargas.Avance) (*descargas.Video, error) {
	<-f.gate
	return f.video, nil
}

func (f *bajadorBloqueado) Contenido(context.Context, string, descargas.Avance) (*descargas.Resultado, error) {
	<-f.gate
	return &descargas.Resultado{Video: f.video}, nil
}

func TestReaccionRapidaSoloCheck(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	gr := &grabadorReacciones{grabador: g}
	b := botConReacciones(gr, &convFake{g: g}, nil, Config{}, time.Hour)
	correr(b, evento(otro, "R1", texto("/s hola"), false))
	if got := gr.lista(); len(got) != 1 || got[0] != "✅" {
		t.Fatalf("reacciones = %q; quiero solo ✅", got)
	}
}

func TestReaccionDeErrorEsCruz(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	gr := &grabadorReacciones{grabador: g}
	b := botConReacciones(gr, &convFake{g: g, err: errors.New("falla")}, nil, Config{}, time.Hour)
	correr(b, evento(otro, "R2", texto("/s hola"), false))
	if got := gr.lista(); len(got) != 1 || got[0] != "❌" {
		t.Fatalf("reacciones = %q; quiero solo ❌", got)
	}
}

func TestReaccionesApagadasNoReaccionan(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	gr := &grabadorReacciones{grabador: g}
	b := Nuevo(Opciones{Enviador: gr, Conversor: &convFake{g: g}, Config: Config{Responder: ResponderTodos},
		Reloj: func() time.Time { return ahora }, IntervaloEdicion: -1})
	correr(b, evento(otro, "R3", texto("/s hola"), false))
	if got := gr.lista(); len(got) != 0 {
		t.Fatalf("con reacciones apagadas llegaron %q", got)
	}
	if len(g.lista()) == 0 {
		t.Fatal("el sticker debía hacerse igual")
	}
}

func TestReaccionFallidaSeIgnora(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	gr := &grabadorReacciones{grabador: g, errReaccion: errors.New("sin red")}
	b := botConReacciones(gr, &convFake{g: g}, nil, Config{}, time.Hour)
	correr(b, evento(otro, "R4", texto("/s hola"), false))
	if !containsStr(g.lista(), "sticker:webp:false") {
		t.Fatalf("el sticker no salió: %q", g.lista())
	}
}

func TestReaccionLentaPasaDeEsperaAListo(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	gr := &grabadorReacciones{grabador: g}
	gate := make(chan struct{})
	conv := &convBloqueado{convFake: convFake{g: g}, gate: gate}
	b := botConReacciones(gr, conv, nil, Config{}, 5*time.Millisecond)
	hecho := make(chan struct{})
	go func() {
		b.Manejar(evento(otro, "R5", texto("/s hola"), false))
		b.Esperar()
		close(hecho)
	}()
	esperarReaccion(t, gr, "⏳")
	close(gate)
	<-hecho
	if got := gr.lista(); len(got) != 2 || got[0] != "⏳" || got[1] != "✅" {
		t.Fatalf("reacciones = %q; quiero ⏳ y luego ✅", got)
	}
}

func TestReaccionDescargaPasaAEnviando(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	gr := &grabadorReacciones{grabador: g}
	gate := make(chan struct{})
	bj := &bajadorBloqueado{gate: gate, video: videoPrueba}
	b := botConReacciones(gr, &convFake{g: g}, bj, Config{}, 5*time.Millisecond)
	hecho := make(chan struct{})
	go func() {
		b.Manejar(evento(otro, "R6", texto("/ins https://ejemplo.com/video"), false))
		b.Esperar()
		close(hecho)
	}()
	esperarReaccion(t, gr, "⏳")
	close(gate)
	<-hecho
	want := []string{"⏳", "📤", "✅"}
	if got := gr.lista(); len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("reacciones = %q; quiero %q", got, want)
	}
}

func TestReaccionesEmojisPersonalizados(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	gr := &grabadorReacciones{grabador: g}
	b := Nuevo(Opciones{Enviador: gr, Conversor: &convFake{g: g}, Config: Config{Responder: ResponderTodos, Reacciones: Reacciones{Activas: true, Espera: "⌛", Enviando: "📨", Listo: "👍", Error: "👎"}}, Reloj: func() time.Time { return ahora }, IntervaloEdicion: -1})
	b.CambiarAjustes(CambioAjustes{Reacciones: &CambioReacciones{Activas: boolPtr(true), Listo: ptrStr("👍")}})
	correr(b, evento(otro, "R7", texto("/s hola"), false))
	if got := gr.lista(); len(got) != 1 || got[0] != "👍" {
		t.Fatalf("reacciones = %q; quiero 👍", got)
	}
}

func TestPrefijosSeAgreganYQuitanSinReiniciar(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := Nuevo(Opciones{Enviador: g, Conversor: &convFake{g: g}, Config: Config{Responder: ResponderTodos}, Reloj: func() time.Time { return ahora }})
	correr(b, evento(otro, "P1", texto("#s hola"), false))
	if len(g.lista()) != 0 {
		t.Fatalf("con los prefijos por defecto no debía reconocer #s: %v", g.lista())
	}
	if err := b.CambiarAjustes(CambioAjustes{Prefijos: &[]string{"/", "#", "¿"}}); err != nil {
		t.Fatal(err)
	}
	correr(b, evento(otro, "P2", texto("#s hola"), false))
	correr(b, evento(otro, "P3", texto("¿s hola"), false))
	if n := len(g.lista()); n == 0 {
		t.Fatal("con #, ¿ agregados debía hacer los stickers")
	}
	if err := b.CambiarAjustes(CambioAjustes{Prefijos: &[]string{"¿"}}); err != nil {
		t.Fatal(err)
	}
	antes := len(g.lista())
	correr(b, evento(otro, "P4", texto("/s hola"), false))
	if len(g.lista()) != antes {
		t.Fatal("con solo ¿ no debía reconocer /s")
	}
	correr(b, evento(otro, "P5", texto("¿s hola"), false))
	if len(g.lista()) == antes {
		t.Fatal("con ¿ debía reconocer ¿s")
	}
}

func TestMicaConPrefijoYNombreNuevos(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	a := &asistenteFalso{activo: true, nombre: "Ulises", respuesta: "las 10"}
	b := Nuevo(Opciones{Enviador: g, Config: Config{Responder: ResponderTodos, Prefijos: []string{"#"}},
		Reloj: func() time.Time { return ahora }, IA: a})
	correr(b, evento(otro, "M1", texto("#ulises ¿qué hora es?"), false))
	correr(b, evento(otro, "M2", texto("/ulises hola"), false))
	if got := a.lista(); len(got) != 1 || !strings.HasSuffix(got[0], "|¿qué hora es?") {
		t.Fatalf("consultas = %q", got)
	}
}

func TestNombreDelAsistenteEnAjustes(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	a := &asistenteFalso{activo: true, nombre: "Ulises"}
	b := Nuevo(Opciones{Enviador: g, Config: Config{Responder: ResponderTodos}, Reloj: func() time.Time { return ahora }, IA: a})
	var mica Comando
	for _, c := range b.Ajustes().ListaComandos {
		if c.ID == "mica" {
			mica = c
		}
	}
	if mica.Nombre != "Ulises (IA)" || mica.Ejemplo != "/ulises ¿qué hora es?" {
		t.Fatalf("entrada de la IA = %+v", mica)
	}
	a.nombre = "Mica"
	for _, c := range b.Ajustes().ListaComandos {
		if c.ID == "mica" && (c.Nombre != "Mica (IA)" || c.Ejemplo != "/mica ¿qué hora es?") {
			t.Fatalf("tras cambiar el nombre: %+v", c)
		}
	}
}

func TestValidarPrefijos(t *testing.T) {
	buenos := [][]string{{"/"}, {"¿", "!!!"}, {"/", ".", "!", "#", "*", "~", "¡", "¿"}}
	for _, p := range buenos {
		if _, err := validarPrefijos(p); err != nil {
			t.Errorf("%q debía ser válido: %v", p, err)
		}
	}
	malos := [][]string{
		{}, {""}, {"abcd"}, {"a"}, {"1"}, {"@"}, {"a b"}, {" "}, {"/", "/", "/", "/", "/", "/", "/", "/", "/"},
		{"#x"}, {"!1"},
	}
	for _, p := range malos {
		if _, err := validarPrefijos(p); err == nil {
			t.Errorf("%q debía rechazarse", p)
		}
	}
}

func TestBotOnOffSoloDuenoYAdministradores(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "config.json")
	g := &grabador{ident: []types.JID{yo, yoLID}}
	b := Nuevo(Opciones{Enviador: g, Conversor: &convFake{g: g}, RutaConfig: ruta,
		Config: Config{Responder: ResponderTodos}, Reloj: func() time.Time { return ahora }})
	if err := b.CambiarAjustes(CambioAjustes{Administradores: &[]string{"+54 9 11 5555-0001"}}); err != nil {
		t.Fatal(err)
	}
	if !b.EsAdmin(yo) || !b.EsAdmin(yoLID) || !b.EsAdmin(admin) || b.EsAdmin(otro) || b.EsAdmin(types.EmptyJID) {
		t.Fatal("EsAdmin no coincide con dueño, administrador y extraño")
	}

	// Un extraño no puede apagar el bot: se ignora en silencio.
	correr(b, evento(otro, "B1", texto("/bot off"), false))
	if b.Pausado() || len(g.lista()) != 0 {
		t.Fatalf("un extraño apagó el bot: pausado=%v envíos=%q", b.Pausado(), g.lista())
	}
	// Un administrador sí.
	correr(b, mensajeDe(admin, "B2", "/bot off", "Admin"))
	if !b.Pausado() || !containsStr(g.lista(), "texto:Bot apagado. Para encenderlo: /bot on") {
		t.Fatalf("el administrador no apagó: pausado=%v envíos=%q", b.Pausado(), g.lista())
	}
	antes := len(g.lista())
	// En pausa, nadie obtiene respuesta de los demás comandos, ni el dueño.
	correr(b, mensajeDe(otro, "B3", "/s hola", "Gente"))
	correr(b, evento(otro, "B4", texto("/s hola"), true))
	correr(b, mensajeDe(admin, "B5", "/s hola", "Admin"))
	if len(g.lista()) != antes {
		t.Fatalf("en pausa se respondió: %q", g.lista()[antes:])
	}
	// El extraño no puede encenderlo; el dueño con /boton sí.
	correr(b, evento(otro, "B6", texto("/bot on"), false))
	if !b.Pausado() {
		t.Fatal("un extraño encendió el bot")
	}
	correr(b, evento(otro, "B7", texto("/boton"), true))
	if b.Pausado() || !containsStr(g.lista(), "texto:Bot encendido.") {
		t.Fatalf("el dueño no encendió con /boton: pausado=%v envíos=%q", b.Pausado(), g.lista())
	}
	// /botoff del dueño, y el estado sobrevive a un reinicio (lo lee de config.json).
	correr(b, evento(otro, "B8", texto("/botoff"), true))
	c, err := CargarConfig(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Pausado {
		t.Fatal("el estado de pausa no se guardó en config.json")
	}
	reiniciado := Nuevo(Opciones{Enviador: g, Conversor: &convFake{g: g}, RutaConfig: ruta, Config: c, Reloj: func() time.Time { return ahora }})
	if !reiniciado.Pausado() {
		t.Fatal("tras reiniciar el bot debía seguir en pausa")
	}
	antes = len(g.lista())
	correr(reiniciado, evento(otro, "B9", texto("/s hola"), false))
	if len(g.lista()) != antes {
		t.Fatal("tras reiniciar, en pausa, respondió un comando")
	}
	correr(reiniciado, mensajeDe(admin, "B10", "/bot encender", "Admin"))
	if reiniciado.Pausado() {
		t.Fatal("el administrador no encendió tras reiniciar")
	}
}

func TestPausadoPorAjustes(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := Nuevo(Opciones{Enviador: g, Conversor: &convFake{g: g}, Config: Config{Responder: ResponderTodos}, Reloj: func() time.Time { return ahora }})
	if err := b.CambiarAjustes(CambioAjustes{Pausado: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	if !b.Ajustes().Pausado {
		t.Fatal("PUT pausado=true no se vio en /ajustes")
	}
	correr(b, evento(otro, "X1", texto("/s hola"), false))
	if len(g.lista()) != 0 {
		t.Fatal("pausado por ajustes respondió")
	}
	if err := b.CambiarAjustes(CambioAjustes{Pausado: boolPtr(false)}); err != nil {
		t.Fatal(err)
	}
	correr(b, evento(otro, "X2", texto("/s hola"), false))
	if len(g.lista()) == 0 {
		t.Fatal("tras reanudar no respondió")
	}
}

func TestAjustesNuevosCamposYValidacion(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "config.json")
	g := &grabador{ident: []types.JID{yo}}
	b := Nuevo(Opciones{Enviador: g, Conversor: &convFake{g: g}, RutaConfig: ruta,
		Config: Config{Responder: ResponderTodos, Reacciones: ReaccionesPorDefecto()}, Reloj: func() time.Time { return ahora }})
	a := b.Ajustes()
	if !a.Reacciones.Activas || a.Reacciones.Espera != "⏳" || a.Reacciones.Enviando != "📤" || a.Reacciones.Listo != "✅" || a.Reacciones.Error != "❌" {
		t.Fatalf("reacciones por defecto = %+v", a.Reacciones)
	}
	if err := b.CambiarAjustes(CambioAjustes{Reacciones: &CambioReacciones{Espera: ptrStr("a b")}}); err == nil {
		t.Error("un emoji con espacio no debía aceptarse")
	}
	if err := b.CambiarAjustes(CambioAjustes{Reacciones: &CambioReacciones{Error: ptrStr("")}}); err == nil {
		t.Error("un emoji vacío no debía aceptarse")
	}
	if err := b.CambiarAjustes(CambioAjustes{Reacciones: &CambioReacciones{Activas: boolPtr(false)}}); err != nil {
		t.Fatal(err)
	}
	if b.Ajustes().Reacciones.Activas {
		t.Fatal("reacciones.activas no cambió")
	}
	if err := b.CambiarAjustes(CambioAjustes{Administradores: &[]string{"+54 9 11 5555-0001", "5491155550001"}}); err != nil {
		t.Fatal(err)
	}
	if got := b.Ajustes().Administradores; len(got) != 1 || got[0] != "5491155550001@s.whatsapp.net" {
		t.Fatalf("administradores = %q", got)
	}
	if err := b.CambiarAjustes(CambioAjustes{Administradores: &[]string{"no es un numero"}}); err == nil {
		t.Error("un administrador inválido no debía aceptarse")
	}
	if err := b.CambiarAjustes(CambioAjustes{Prefijos: &[]string{}}); err == nil {
		t.Error("una lista vacía de prefijos no debía aceptarse")
	}
	c, err := CargarConfig(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if c.Reacciones.Activas || len(c.Administradores) != 1 {
		t.Fatalf("guardado: %+v", c)
	}
}
