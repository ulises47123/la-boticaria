package bot

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/medios"
	"laboticaria/nucleo/wa"
)

var (
	yo     = types.NewJID("5491100000001", types.DefaultUserServer)
	yoLID  = types.NewJID("123456789", "lid")
	otro   = types.NewJID("5491199999999", types.DefaultUserServer)
	grupo  = types.NewJID("120363000000000", types.GroupServer)
	ahora  = time.Unix(1_800_000_000, 0)
	ptrStr = func(s string) *string { return &s }
)

// grabador registra, en orden, lo que el bot pidió a WhatsApp y a las conversiones.
type grabador struct {
	mu      sync.Mutex
	eventos []string
	ident   []types.JID
	ids     int // contador de ids de mensaje para EnviarTexto

	errDescarga error
	errSticker  error
	errSonido   error
}

func (g *grabador) reg(s string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.eventos = append(g.eventos, s)
}

func (g *grabador) lista() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.eventos...)
}

func (g *grabador) Identidades() []types.JID { return g.ident }

func (g *grabador) Descargar(context.Context, *waE2E.Message) ([]byte, error) {
	g.reg("Descargar")
	if g.errDescarga != nil {
		return nil, g.errDescarga
	}
	return []byte("datos"), nil
}

func (g *grabador) EnviarTexto(_ context.Context, _ types.JID, texto string, _ *wa.Cita) (string, error) {
	g.mu.Lock()
	g.ids++
	id := fmt.Sprintf("msg-%d", g.ids)
	g.mu.Unlock()
	g.reg("texto:" + texto)
	return id, nil
}

func (g *grabador) EditarTexto(_ context.Context, _ types.JID, idMensaje, texto string) error {
	g.reg("editar:" + idMensaje + ":" + texto)
	return nil
}

func (g *grabador) EnviarAudio(_ context.Context, _ types.JID, _ []byte, mimetype string, segundos int, _ *wa.Cita) error {
	g.reg(fmt.Sprintf("audio:%s:%d", mimetype, segundos))
	return nil
}

func (g *grabador) EnviarDocumento(_ context.Context, _ types.JID, _ []byte, mimetype, nombre, pie string, _ *wa.Cita) error {
	g.reg(fmt.Sprintf("documento:%s:%s:%s", mimetype, nombre, pie))
	return nil
}

func (g *grabador) EnviarVideo(_ context.Context, _ types.JID, _ []byte, segundos, ancho, alto int, miniatura []byte, pie string, _ *wa.Cita) error {
	g.reg(fmt.Sprintf("video:%d:%dx%d:mini=%v:%s", segundos, ancho, alto, miniatura != nil, pie))
	return nil
}

func (g *grabador) EnviarSticker(_ context.Context, _ types.JID, webp []byte, animado bool, _ *wa.Cita) error {
	g.reg(fmt.Sprintf("sticker:%s:%v", webp, animado))
	return g.errSticker
}

func (g *grabador) EnviarStickerConSonido(_ context.Context, _ types.JID, _ []byte, _ bool, _ []byte, _ int, _ *wa.Cita) error {
	g.reg("sticker-sonido")
	return g.errSonido
}

func (g *grabador) EnviarAudioPTT(_ context.Context, _ types.JID, _ []byte, _ int, _ *wa.Cita) error {
	g.reg("audio-ptt")
	return nil
}

func (g *grabador) EnviarImagen(_ context.Context, _ types.JID, _ []byte, mimetype, pie string, _ *wa.Cita) error {
	g.reg("imagen:" + mimetype + ":" + pie)
	return nil
}

func (g *grabador) EnviarCircular(_ context.Context, _ types.JID, _ []byte, _, _, _ int, _ []byte, _ *wa.Cita) error {
	g.reg("circular")
	return nil
}

// convFake es un Conversor de mentira que también escribe en el grabador.
type convFake struct {
	g   *grabador
	err error
}

func (c *convFake) StickerDeImagen(context.Context, []byte) ([]byte, error) {
	c.g.reg("conv:StickerDeImagen")
	return []byte("webp"), c.err
}

func (c *convFake) StickerDeTexto(_ context.Context, texto string) ([]byte, error) {
	c.g.reg("conv:StickerDeTexto:" + texto)
	return []byte("webp"), c.err
}

func (c *convFake) StickerAnimado(_ context.Context, _ []byte, segundos int) ([]byte, error) {
	c.g.reg(fmt.Sprintf("conv:StickerAnimado:%d", segundos))
	return []byte("webp"), c.err
}

func (c *convFake) StickerConSonidoRecortado(_ context.Context, _ []byte, r medios.Recorte) ([]byte, []byte, error) {
	marca := "conv:StickerConSonido"
	if clave := claveRecorte(r); clave != "" {
		marca += ":" + clave
	}
	c.g.reg(marca)
	return []byte("webp"), []byte("ogg"), c.err
}

func (c *convFake) Circular(context.Context, []byte) ([]byte, int, error) {
	c.g.reg("conv:Circular")
	return []byte("mp4"), 5, c.err
}

func (c *convFake) StickerAImagen(context.Context, []byte) ([]byte, bool, error) {
	c.g.reg("conv:StickerAImagen")
	return []byte("png"), true, c.err
}

func (c *convFake) Miniatura(context.Context, []byte) ([]byte, int, int, error) {
	c.g.reg("conv:Miniatura")
	return []byte("jpg"), 480, 480, c.err
}

func (c *convFake) Dimensiones(context.Context, []byte) (int, int, float64, error) {
	c.g.reg("conv:Dimensiones")
	return 0, 0, 1.6, nil
}

// nuevoBot arma un bot con dobles y reloj fijo en ahora.
func nuevoBot(g *grabador, c Conversor, permitidos ...string) *Bot {
	return Nuevo(Opciones{
		Enviador:  g,
		Conversor: c,
		Config:    Config{Permitidos: permitidos},
		Reloj:     func() time.Time { return ahora },
	})
}

func texto(s string) *waE2E.Message { return &waE2E.Message{Conversation: ptrStr(s)} }

func conCita(t, stanza string, citado *waE2E.Message) *waE2E.Message {
	return &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text:        ptrStr(t),
		ContextInfo: &waE2E.ContextInfo{StanzaID: ptrStr(stanza), QuotedMessage: citado},
	}}
}

func imagen(caption string) *waE2E.Message {
	return &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Caption: ptrStr(caption), Mimetype: ptrStr("image/jpeg")}}
}

func video(caption string) *waE2E.Message {
	return &waE2E.Message{VideoMessage: &waE2E.VideoMessage{Caption: ptrStr(caption), Mimetype: ptrStr("video/mp4")}}
}

func sticker() *waE2E.Message {
	return &waE2E.Message{StickerMessage: &waE2E.StickerMessage{Mimetype: ptrStr("image/webp")}}
}

// evento arma un mensaje entrante. propio: lo mandó la cuenta propia.
func evento(chat types.JID, id string, m *waE2E.Message, propio bool) *events.Message {
	src := types.MessageSource{Chat: chat, Sender: otro, IsFromMe: propio, IsGroup: chat.Server == types.GroupServer}
	if propio {
		src.Sender = yo
	}
	return &events.Message{
		Info:       types.MessageInfo{MessageSource: src, ID: id, Timestamp: ahora},
		Message:    m,
		RawMessage: m,
	}
}

// correr procesa los mensajes y espera a que terminen los comandos.
func correr(b *Bot, es ...*events.Message) {
	for _, e := range es {
		b.Manejar(e)
		b.Esperar()
	}
}

func TestInterpretar(t *testing.T) {
	casos := []struct {
		in, cmd, resto string
		ok             bool
	}{
		{"/s", "s", "", true},
		{"/S", "s", "", true},
		{"!s", "s", "", true},
		{".s", "s", "", true},
		{"/sticker", "s", "", true},
		{"/stiker hola", "s", "hola", true},
		{"/stickers", "s", "", true},
		{"/sticker-s hola", "s", "hola", true},
		{"/s hola", "s", "hola", true},
		{"/s*hola", "s", "hola", true},
		{"/sa", "sa", "", true},
		{"/stikeraudio", "sa", "", true},
		{"/sticker-audio", "sa", "", true},
		{"/con-sonido", "sa", "", true},
		{"/CON-SONIDO", "sa", "", true},
		{"/imagen", "imagen", "", true},
		{"/toimg", "imagen", "", true},
		{"/circular", "circular", "", true},
		{"/círculo", "circular", "", true},
		{"/circulo", "circular", "", true},
		{"/ptv", "circular", "", true},
		{"/PTV https://x.y/z", "circular", "https://x.y/z", true},
		{".ptv", "circular", "", true},
		{"/sx", "", "", false},
		{"/saludo", "", "", false},
		{"/stickerx", "", "", false},
		{"hola /s", "", "", false},
		{"s", "", "", false},
	}
	for _, c := range casos {
		cmd, resto, ok := Interpretar(c.in)
		if cmd != c.cmd || resto != c.resto || ok != c.ok {
			t.Errorf("Interpretar(%q) = (%q, %q, %v); quiero (%q, %q, %v)", c.in, cmd, resto, ok, c.cmd, c.resto, c.ok)
		}
	}
}

func TestClasificacionDeMedios(t *testing.T) {
	casos := []struct {
		nombre string
		m      *waE2E.Message
		tipo   string
		ok     bool
	}{
		{"imagen", imagen(""), "imagen", true},
		{"video", video(""), "video", true},
		{"sticker", sticker(), "imagen", true},
		{"documento gif", &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{Mimetype: ptrStr("image/gif")}}, "video", true},
		{"documento video", &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{Mimetype: ptrStr("video/mp4")}}, "video", true},
		{"documento png", &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{Mimetype: ptrStr("image/png")}}, "imagen", true},
		{"documento pdf", &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{Mimetype: ptrStr("application/pdf")}}, "", false},
		{"texto", texto("hola"), "", false},
	}
	for _, c := range casos {
		tipo, ok := medioDe(c.m)
		if tipo != c.tipo || ok != c.ok {
			t.Errorf("%s: medioDe = (%q, %v); quiero (%q, %v)", c.nombre, tipo, ok, c.tipo, c.ok)
		}
	}
}

func TestBuscarMedioPropioYCitado(t *testing.T) {
	m, ok := buscarMedio(imagen("/s"), "PROPIO")
	if !ok || m.ID != "PROPIO" || m.Tipo != "imagen" {
		t.Fatalf("medio propio: %+v %v", m, ok)
	}
	m, ok = buscarMedio(conCita("/s", "CITADO", video("")), "NUEVO")
	if !ok || m.ID != "CITADO" || m.Tipo != "video" {
		t.Fatalf("medio citado: %+v %v", m, ok)
	}
	if _, ok := buscarMedio(conCita("/s", "X", texto("solo texto")), "Y"); ok {
		t.Fatal("no debería haber medio en una cita de texto")
	}
}

func TestAntiDuplicado(t *testing.T) {
	d := nuevoAntiDup()
	t0 := ahora
	if !d.Tomar("k", t0) {
		t.Fatal("la primera vez debe poder hacerse")
	}
	if d.Tomar("k", t0.Add(time.Second)) {
		t.Fatal("en curso no debe repetirse")
	}
	d.Terminar("k", t0.Add(2*time.Second))
	if d.Tomar("k", t0.Add(10*time.Second)) {
		t.Fatal("dentro de 20 s tras terminar no debe repetirse")
	}
	if !d.Tomar("k", t0.Add(23*time.Second)) {
		t.Fatal("pasados 20 s debe poder repetirse")
	}
	if !d.Tomar("otra", t0) {
		t.Fatal("otra clave no debe bloquearse")
	}
}

// La regla de seguridad: sin lista, solo el chat consigo mismo y solo mensajes propios.
func TestNoResponderEnChatsNoPermitidos(t *testing.T) {
	casos := []struct {
		nombre string
		e      *events.Message
		lista  []string
	}{
		{"de otra persona, sin lista", evento(otro, "A1", texto("/s hola"), false), nil},
		{"mensaje propio a otro chat, sin lista", evento(otro, "A2", texto("/s hola"), true), nil},
		{"mensaje propio a grupo, sin lista", evento(grupo, "A3", imagen("/s"), true), nil},
		{"chat consigo mismo pero de otra persona", evento(yo, "A4", imagen("/s"), false), nil},
		{"chat permitido distinto al que escribe", evento(otro, "A5", imagen("/s"), false), []string{yo.String()}},
		{"chat no incluido en la lista", evento(otro, "A6", imagen("/s"), true), []string{grupo.String()}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			g := &grabador{ident: []types.JID{yo, yoLID}}
			b := nuevoBot(g, &convFake{g: g}, c.lista...)
			correr(b, c.e)
			if ev := g.lista(); len(ev) != 0 {
				t.Fatalf("no debía responder ni hacer nada, pero registró: %v", ev)
			}
			if n := len(b.Registro().Ultimas(10)); n != 0 {
				t.Fatalf("no debía anotar en el registro: %d entradas", n)
			}
		})
	}
}

func TestResponderSoloEnChatConsigoMismo(t *testing.T) {
	g := &grabador{ident: []types.JID{yo, yoLID}}
	b := nuevoBot(g, &convFake{g: g})
	correr(b, evento(yo, "B1", texto("/s hola"), true))
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"conv:StickerDeTexto:hola", "sticker:webp:false"}) {
		t.Fatalf("chat consigo mismo: %v", ev)
	}
	// también cuando WhatsApp lo nombra por su identificador @lid
	g2 := &grabador{ident: []types.JID{yo, yoLID}}
	b2 := nuevoBot(g2, &convFake{g: g2})
	correr(b2, evento(yoLID, "B2", texto("/s hola"), true))
	if len(g2.lista()) == 0 {
		t.Fatal("el chat consigo mismo por @lid debía responder")
	}
}

func TestListaPermitidaResponde(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, &convFake{g: g}, otro.String())
	correr(b, evento(otro, "C1", texto("/s hola"), false))
	if len(g.lista()) == 0 {
		t.Fatal("un chat de la lista debía responder")
	}
}

func TestIgnoraAnterioresYViejos(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, &convFake{g: g})
	viejo := evento(yo, "D1", texto("/s hola"), true)
	viejo.Info.Timestamp = ahora.Add(-61 * time.Second)
	anterior := evento(yo, "D2", texto("/s hola"), true)
	anterior.Info.Timestamp = ahora.Add(-time.Second)
	correr(b, viejo, anterior)
	if ev := g.lista(); len(ev) != 0 {
		t.Fatalf("debía ignorar mensajes viejos o anteriores al arranque: %v", ev)
	}
}

func TestFlujos(t *testing.T) {
	stickerFijo := "sticker:webp:false"
	stickerAnim := "sticker:webp:true"
	casos := []struct {
		nombre string
		e      *events.Message
		conv   bool
		quiero []string
	}{
		{"/s con imagen propia", evento(yo, "F1", imagen("/s"), true), true,
			[]string{"Descargar", "conv:StickerDeImagen", stickerFijo}},
		{"/s con video propio", evento(yo, "F2", video("/s"), true), true,
			[]string{"Descargar", "conv:StickerAnimado:6", stickerAnim}},
		{"/s citando una imagen", evento(yo, "F3", conCita("/s", "IMG1", imagen("")), true), true,
			[]string{"Descargar", "conv:StickerDeImagen", stickerFijo}},
		{"/s solo texto", evento(yo, "F4", texto("/s hola"), true), true,
			[]string{"conv:StickerDeTexto:hola", stickerFijo}},
		{"/s citando texto", evento(yo, "F5", conCita("/s", "T1", texto("buenas")), true), true,
			[]string{"conv:StickerDeTexto:buenas", stickerFijo}},
		{"/s sin nada", evento(yo, "F6", texto("/s"), true), true,
			[]string{"texto:" + textoSinMedio}},
		{"/sa con video", evento(yo, "F7", video("/sa"), true), true,
			[]string{"Descargar", "conv:StickerConSonido", "conv:Dimensiones", "sticker-sonido"}},
		{"/sa con imagen", evento(yo, "F8", imagen("/sa"), true), true,
			[]string{"texto:" + textoSoloVideoSonido}},
		{"/sa sin medio", evento(yo, "F9", texto("/sa"), true), true,
			[]string{"texto:" + textoSinAudio}},
		{"/imagen citando sticker", evento(yo, "F10", conCita("/imagen", "ST1", sticker()), true), true,
			[]string{"Descargar", "conv:StickerAImagen", "imagen:image/png:" + textoPrimerCuadro}},
		{"/imagen sin sticker", evento(yo, "F11", texto("/imagen"), true), true,
			[]string{"texto:" + textoImagenSinSticker}},
		{"/circular citando video", evento(yo, "F12", conCita("/circular", "V1", video("")), true), true,
			[]string{"Descargar", "conv:Circular", "conv:Miniatura", "conv:Dimensiones", "circular"}},
		{"/circular con enlace sin descargas", evento(yo, "F13", texto("/circular https://ejemplo.com/v.mp4"), true), true,
			[]string{"texto:" + textoSinDescargas}},
		{"/circular sin video", evento(yo, "F14", texto("/circular"), true), true,
			[]string{"texto:" + textoFaltaVideo}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			g := &grabador{ident: []types.JID{yo}}
			var conv Conversor
			if c.conv {
				conv = &convFake{g: g}
			}
			b := nuevoBot(g, conv)
			correr(b, c.e)
			if ev := g.lista(); !reflect.DeepEqual(ev, c.quiero) {
				t.Fatalf("\nobtuve:  %q\nquiero:  %q", ev, c.quiero)
			}
		})
	}
}

func TestSinConversor(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, nil)
	correr(b, evento(yo, "G1", imagen("/s"), true))
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"texto:" + textoSinConversor}) {
		t.Fatalf("sin conversor: %q", ev)
	}
}

func TestErroresDeConversion(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, &convFake{g: g, err: ErrorUsuario{Texto: "Ese video es muy largo."}})
	correr(b, evento(yo, "H1", video("/s"), true))
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"Descargar", "conv:StickerAnimado:6", "texto:Ese video es muy largo."}) {
		t.Fatalf("error de usuario: %q", ev)
	}

	g2 := &grabador{ident: []types.JID{yo}}
	b2 := nuevoBot(g2, &convFake{g: g2, err: errors.New("ffmpeg murió")})
	correr(b2, evento(yo, "H2", video("/s"), true))
	if ev := g2.lista(); !reflect.DeepEqual(ev, []string{"Descargar", "conv:StickerAnimado:6", "texto:" + textoSinStickerFalla}) {
		t.Fatalf("error general: %q", ev)
	}
	if n := b2.Registro().Ultimas(1); len(n) != 1 || n[0].Resultado != "error" {
		t.Fatalf("el registro debía anotar error: %+v", n)
	}
}

func TestErrorDeDescargaPorTiempo(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}, errDescarga: fmt.Errorf("bajar: %w", context.DeadlineExceeded)}
	b := nuevoBot(g, &convFake{g: g})
	correr(b, evento(yo, "I1", imagen("/s"), true))
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"Descargar", "texto:" + textoDescargaLenta}) {
		t.Fatalf("descarga lenta: %q", ev)
	}
}

func TestFallbackDelSonidoSiNoSeAdmite(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}, errSonido: errors.New("not-acceptable")}
	b := nuevoBot(g, &convFake{g: g})
	correr(b, evento(yo, "J1", video("/sa"), true))
	quiero := []string{"Descargar", "conv:StickerConSonido", "conv:Dimensiones", "sticker-sonido",
		"sticker:webp:true", "audio-ptt", "texto:" + textoSinSonido}
	if ev := g.lista(); !reflect.DeepEqual(ev, quiero) {
		t.Fatalf("fallback sonido:\nobtuve: %q\nquiero: %q", ev, quiero)
	}
}

func TestAntiDuplicadoEnBot(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, &convFake{g: g})
	correr(b, evento(yo, "K1", imagen("/s"), true), evento(yo, "K1", imagen("/s"), true))
	quiero := []string{"Descargar", "conv:StickerDeImagen", "sticker:webp:false"}
	if ev := g.lista(); !reflect.DeepEqual(ev, quiero) {
		t.Fatalf("el mismo medio no debe rehacerse: %q", ev)
	}
	if e := b.Registro().Ultimas(2); e[1].Resultado != "duplicado" {
		t.Fatalf("el segundo debía marcarse duplicado: %+v", e)
	}
}

func TestRegistroSinContenido(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBot(g, &convFake{g: g})
	correr(b, evento(yo, "L1", texto("/s secreto personal"), true))
	entradas := b.Registro().Ultimas(10)
	if len(entradas) != 1 || entradas[0].Comando != "s" || entradas[0].Resultado != "ok" {
		t.Fatalf("registro: %+v", entradas)
	}
	// cada entrada solo tiene hora, comando, resultado y duración
	if s := fmt.Sprintf("%+v", entradas[0]); strings.Contains(s, "secreto") {
		t.Fatal("el registro no debe guardar el texto del mensaje")
	}
}

func TestRegistroCircularLimite(t *testing.T) {
	r := NuevoRegistro(3)
	for i := 0; i < 5; i++ {
		r.Agregar(Entrada{Comando: fmt.Sprint(i)})
	}
	v := r.Ultimas(10)
	if len(v) != 3 || v[0].Comando != "2" || v[2].Comando != "4" {
		t.Fatalf("registro circular: %+v", v)
	}
}

func TestPermitidosSeGuardan(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "config.json")
	b := Nuevo(Opciones{Enviador: &grabador{}, RutaConfig: ruta})
	if err := b.FijarPermitidos([]string{" 5491199999999:3@s.whatsapp.net ", "5491199999999@s.whatsapp.net", "120363000000000@g.us"}); err != nil {
		t.Fatal(err)
	}
	c, err := CargarConfig(ruta)
	if err != nil {
		t.Fatal(err)
	}
	quiero := []string{"5491199999999@s.whatsapp.net", "120363000000000@g.us"}
	if !reflect.DeepEqual(c.Permitidos, quiero) || !reflect.DeepEqual(b.Permitidos(), quiero) {
		t.Fatalf("guardado: %v, en memoria: %v", c.Permitidos, b.Permitidos())
	}
	if err := b.FijarPermitidos([]string{"sin-arroba"}); err == nil {
		t.Fatal("un JID sin @ debía rechazarse")
	}
	if !reflect.DeepEqual(b.Permitidos(), quiero) {
		t.Fatal("un JID inválido no debe cambiar la lista")
	}
}

func (c *convFake) StickerHoja(_ context.Context, texto string) ([][]byte, error) {
	c.g.reg("conv:StickerHoja:" + texto)
	return [][]byte{[]byte("hoja1"), []byte("hoja2")}, c.err
}

func (c *convFake) StickerPartido(context.Context, []byte) ([][]byte, error) {
	c.g.reg("conv:StickerPartido")
	return [][]byte{[]byte("parte1"), []byte("parte2")}, c.err
}
