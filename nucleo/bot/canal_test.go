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

	"laboticaria/nucleo/wa"
)

var canalJID = types.NewJID("120363111111111", types.NewsletterServer)

// conCanales es el grabador con la parte de canales.
type conCanales struct {
	*grabador
	puede       bool
	errPublicar error
}

func (c *conCanales) BuscarCanal(context.Context, string) (wa.Canal, bool, error) {
	return wa.Canal{JID: canalJID, Nombre: "Mi canal"}, c.puede, nil
}

func (c *conCanales) PublicarCanal(_ context.Context, _ types.JID, p wa.Publicacion) (types.MessageServerID, error) {
	if c.errPublicar != nil {
		return 0, c.errPublicar
	}
	c.reg("canal:" + p.Tipo)
	return 7, nil
}

// EnviarImagen anota además si salió marcado como reenviado.
func (c *conCanales) EnviarImagen(ctx context.Context, chat types.JID, d []byte, mime, pie string, cita *wa.Cita) error {
	if cita.Reenvio != nil && cita.Reenvio.ServidorID == 7 {
		c.reg("reenviada")
	}
	return c.grabador.EnviarImagen(ctx, chat, d, mime, pie, cita)
}

func botConCanal(t *testing.T, c *conCanales, cara int) (*Bot, func() []time.Duration) {
	b := Nuevo(Opciones{Enviador: c, Conversor: &convFake{g: c.grabador},
		Config: Config{Responder: ResponderTodos}, Reloj: func() time.Time { return ahora },
		RutaConfig: filepath.Join(t.TempDir(), "config.json"), UmbralReaccion: -1})
	var mu sync.Mutex
	var esperas []time.Duration
	b.dormir = func(d time.Duration) { mu.Lock(); esperas = append(esperas, d); mu.Unlock() }
	b.dado = func(lados int) int {
		if lados != 6 {
			t.Errorf("lados = %d", lados)
		}
		return cara
	}
	return b, func() []time.Duration { mu.Lock(); defer mu.Unlock(); return append([]time.Duration(nil), esperas...) }
}

func mandar(b *Bot, id, t string, propio bool) {
	b.Manejar(evento(grupo, id, texto(t), propio))
	b.Esperar()
}

func TestCanalActivarYApagar(t *testing.T) {
	c := &conCanales{grabador: &grabador{}, puede: true}
	b, _ := botConCanal(t, c, 1)

	mandar(b, "1", ".canal https://whatsapp.com/channel/AbC123", false) // no es admin: silencio
	if _, hay := b.canalDe(grupo); hay || len(c.lista()) != 0 {
		t.Fatalf("un cualquiera no puede activar el canal: %v", c.lista())
	}
	mandar(b, "2", ".canal https://whatsapp.com/channel/AbC123", true)
	if cg, hay := b.canalDe(grupo); !hay || cg.JID != canalJID.String() {
		t.Fatalf("canal = %+v %v", cg, hay)
	}
	guardada, err := CargarConfig(b.rutaConfig)
	if err != nil || len(guardada.Canales) != 1 {
		t.Fatalf("no se guardó: %+v %v", guardada.Canales, err)
	}
	mandar(b, "3", ".canal off", true)
	if _, hay := b.canalDe(grupo); hay {
		t.Fatal("sigue activado")
	}
}

func TestCanalSinSerAdministradorDelCanal(t *testing.T) {
	c := &conCanales{grabador: &grabador{}}
	b, _ := botConCanal(t, c, 1)
	mandar(b, "1", ".canal https://whatsapp.com/channel/AbC123", true)
	if _, hay := b.canalDe(grupo); hay {
		t.Fatal("no debía activarse")
	}
	if l := c.lista(); len(l) != 1 || l[0] != "texto:"+textoCanalSinAdmin {
		t.Fatalf("eventos: %v", l)
	}
}

func TestCanalPublicaEsperaYReenvia(t *testing.T) {
	c := &conCanales{grabador: &grabador{}, puede: true}
	b, esperas := botConCanal(t, c, 6)
	if err := b.fijarCanal(grupo, &CanalGrupo{JID: canalJID.String(), Nombre: "Mi canal"}); err != nil {
		t.Fatal(err)
	}
	cita := &wa.Cita{ID: "p1"}
	for i := 0; i < 2; i++ {
		if err := b.salida.EnviarImagen(context.Background(), grupo, []byte("x"), "image/png", "", cita); err != nil {
			t.Fatal(err)
		}
	}
	b.Esperar()
	todo := strings.Join(c.lista(), "\n")
	if strings.Count(todo, "canal:imagen") != 2 || strings.Count(todo, "imagen:image/png:") != 2 ||
		strings.Count(todo, "reenviada") != 2 {
		t.Fatalf("eventos:\n%s", todo)
	}
	// El envío falso no tarda, así que el lote puede cerrarse antes de la segunda imagen: en ese
	// caso hay dos tiradas. Cada tirada espera 15 ms y después el tiempo de la cara.
	e := esperas()
	if len(e) < 2 || e[0] != 15*time.Millisecond || !hayEspera(e, 5*time.Minute) {
		t.Fatalf("esperas: %v", e)
	}
	if !strings.Contains(todo, "Llega acá en 5 min._") {
		t.Fatalf("sin aviso:\n%s", todo)
	}
}

func hayEspera(l []time.Duration, d time.Duration) bool {
	for _, x := range l {
		if x == d {
			return true
		}
	}
	return false
}

func TestCanalUnaSolaTiradaPorPedido(t *testing.T) {
	c := &conCanales{grabador: &grabador{}, puede: true}
	b, _ := botConCanal(t, c, 2)
	_ = b.fijarCanal(grupo, &CanalGrupo{JID: canalJID.String()})
	seguir := make(chan struct{})
	var mu sync.Mutex
	var esperas []time.Duration
	b.dormir = func(d time.Duration) {
		mu.Lock()
		esperas = append(esperas, d)
		mu.Unlock()
		if d == 92*time.Second {
			<-seguir
		}
	}
	cita := &wa.Cita{ID: "p1"}
	for i := 0; i < 3; i++ {
		_ = b.salida.EnviarImagen(context.Background(), grupo, []byte("x"), "image/png", "", cita)
	}
	if strings.Contains(strings.Join(c.lista(), "\n"), "reenviada") {
		t.Fatal("reenvió sin esperar")
	}
	close(seguir)
	b.Esperar()
	want := []time.Duration{pausaCanal, 92 * time.Second, pausaCanal, pausaCanal}
	if len(esperas) != len(want) {
		t.Fatalf("esperas: %v", esperas)
	}
	for i := range want {
		if esperas[i] != want[i] {
			t.Fatalf("esperas: %v", esperas)
		}
	}
}

func TestCanalSiFallaPublicarMandaDirecto(t *testing.T) {
	c := &conCanales{grabador: &grabador{}, errPublicar: errors.New("sin permiso")}
	b, esperas := botConCanal(t, c, 3)
	_ = b.fijarCanal(grupo, &CanalGrupo{JID: canalJID.String()})
	_ = b.salida.EnviarImagen(context.Background(), grupo, []byte("x"), "image/png", "", &wa.Cita{ID: "p"})
	b.Esperar()
	if l := c.lista(); len(l) != 1 || l[0] != "imagen:image/png:" || len(esperas()) != 0 {
		t.Fatalf("eventos: %v %v", l, esperas())
	}
}

func TestEscaleraDado(t *testing.T) {
	if escaleraDado[0] != 40*time.Second || escaleraDado[5] != 5*time.Minute {
		t.Fatal("extremos")
	}
	for i := 1; i < len(escaleraDado); i++ {
		if escaleraDado[i]-escaleraDado[i-1] != 52*time.Second {
			t.Fatalf("salto en la cara %d", i+1)
		}
	}
	for i := 0; i < 1000; i++ {
		if n := tirarDado(6); n < 1 || n > 6 {
			t.Fatalf("cara %d", n)
		}
	}
}

// convMp3 suma .a al conversor falso.
type convMp3 struct{ *convFake }

func (c convMp3) Mp3(context.Context, []byte) ([]byte, int, error) {
	c.g.reg("conv:Mp3")
	return []byte("mp3"), 12, nil
}

func TestComandoAudio(t *testing.T) {
	g := &grabador{}
	b := Nuevo(Opciones{Enviador: g, Conversor: convMp3{&convFake{g: g}},
		Config: Config{Responder: ResponderTodos}, Reloj: func() time.Time { return ahora }, UmbralReaccion: -1})
	b.Manejar(evento(grupo, "1", video(".a"), false))
	b.Esperar()
	if got, want := strings.Join(g.lista(), ","), "Descargar,conv:Mp3,audio:audio/mpeg:12"; got != want {
		t.Fatalf("got %s", got)
	}
	g.eventos = nil
	mandar(b, "2", ".a", false)
	if l := g.lista(); len(l) != 1 || l[0] != "texto:"+textoFaltaSonido {
		t.Fatalf("eventos: %v", l)
	}
	for _, s := range []string{".a ver qué", "/a", "!mp3"} {
		if cmd, _, _ := Interpretar(s); cmd != "a" {
			t.Errorf("%q -> %q", s, cmd)
		}
	}
	for _, s := range []string{". a ver", ".ayuda", ".abrazar", "a", ".ah"} {
		if cmd, _, _ := Interpretar(s); cmd == "a" {
			t.Errorf("%q no debía ser .a", s)
		}
	}
}

func TestCanalTextoDespuesDeLosArchivos(t *testing.T) {
	c := &conCanales{grabador: &grabador{}, puede: true}
	b, _ := botConCanal(t, c, 1)
	_ = b.fijarCanal(grupo, &CanalGrupo{JID: canalJID.String()})
	seguir := make(chan struct{})
	b.dormir = func(d time.Duration) {
		if d == 40*time.Second {
			<-seguir
		}
	}
	e := evento(grupo, "p9", texto(".s -s"), false)
	if err := b.enviarPartes(e, [][]byte{[]byte("uno"), []byte("dos")}); err != nil {
		t.Fatal(err)
	}
	b.responderTras(e, "ID: 1")
	close(seguir)
	b.Esperar()
	todo := strings.Join(c.lista(), "\n")
	uno, dos, id := strings.Index(todo, "sticker:uno"), strings.Index(todo, "sticker:dos"), strings.Index(todo, "texto:ID: 1")
	if uno < 0 || dos < uno || id < dos {
		t.Fatalf("orden:\n%s", todo)
	}
}

// Al pasar el tope de memoria, ese pedido sale sin esperar y cada archivo llega una sola vez.
func TestCanalTopeDeMemoria(t *testing.T) {
	c := &conCanales{grabador: &grabador{}, puede: true}
	b, _ := botConCanal(t, c, 6)
	_ = b.fijarCanal(grupo, &CanalGrupo{JID: canalJID.String()})
	s := b.salida.(*salidaCanal)
	s.tope = 5
	seguir := make(chan struct{})
	b.dormir = func(d time.Duration) {
		if d == 5*time.Minute {
			<-seguir
		}
	}
	cuantas := func() int {
		return strings.Count(strings.Join(c.lista(), "\n"), "imagen:image/png:") - strings.Count(strings.Join(c.lista(), "\n"), "canal:imagen:image/png:")
	}
	enviar := func(id string) {
		if err := b.salida.EnviarImagen(context.Background(), grupo, []byte("xx"), "image/png", "", &wa.Cita{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	enviar("p1")
	enviar("p1")
	if n := cuantas(); n != 0 {
		t.Fatalf("no debían salir todavía: %d", n)
	}
	enviar("p1") // pasa el tope: salen los tres
	enviar("p1")
	if n := cuantas(); n != 4 {
		t.Fatalf("salieron %d de 4: %v", n, c.lista())
	}
	if s.retenido != 0 {
		t.Fatalf("retenido = %d", s.retenido)
	}
	close(seguir)
	b.Esperar()
	if n := cuantas(); n != 4 {
		t.Fatalf("repetidas o perdidas: %d: %v", n, c.lista())
	}
}

func TestCanalEnPrivado(t *testing.T) {
	c := &conCanales{grabador: &grabador{}, puede: true}
	b, esperas := botConCanal(t, c, 2)

	// Sin canal: va directo a la persona y termina.
	_ = b.salida.EnviarImagen(context.Background(), otro, []byte("x"), "image/png", "", &wa.Cita{ID: "p1"})
	b.Esperar()
	if l := c.lista(); len(l) != 1 || l[0] != "imagen:image/png:" || len(esperas()) != 0 {
		t.Fatalf("eventos: %v %v", l, esperas())
	}

	b.Manejar(evento(otro, "2", texto(".canal https://whatsapp.com/channel/AbC123"), true))
	b.Esperar()
	if _, hay := b.canalDe(otro); !hay {
		t.Fatalf("no se activó en el privado: %v", c.lista())
	}
	c.eventos = nil
	_ = b.salida.EnviarImagen(context.Background(), otro, []byte("x"), "image/png", "", &wa.Cita{ID: "p3"})
	b.Esperar()
	todo := strings.Join(c.lista(), "\n")
	if !strings.HasPrefix(todo, "canal:imagen") || !strings.Contains(todo, "reenviada") {
		t.Fatalf("eventos:\n%s", todo)
	}
	want := []time.Duration{15 * time.Millisecond, 92 * time.Second}
	if e := esperas(); len(e) != 2 || e[0] != want[0] || e[1] != want[1] {
		t.Fatalf("esperas: %v", e)
	}
}
