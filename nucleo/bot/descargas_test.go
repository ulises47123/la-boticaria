package bot

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
)

// bajadorFalso es un Descargas de mentira: devuelve lo que se le pone y puede bloquearse
// (para probar pedidos en curso). No hace ninguna descarga ni toca la red.
type bajadorFalso struct {
	cancion   *descargas.Cancion
	video     *descargas.Video
	contenido *descargas.Resultado // lo que devuelve Contenido; si es nil, un Resultado con video
	errBuscar error
	errVideo  error
	// avisos que emite antes de devolver (en orden)
	avisos []struct {
		etapa descargas.Etapa
		pct   int
	}
	// si no es nil, Buscar avisa en entrado y espera a que se cierre gate
	entrado chan string
	gate    chan struct{}

	mu       sync.Mutex
	llamadas []string
}

func (f *bajadorFalso) anotar(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.llamadas = append(f.llamadas, s)
}

// lista devuelve las llamadas recibidas (copia).
func (f *bajadorFalso) lista() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.llamadas...)
}

func (f *bajadorFalso) avisar(avance descargas.Avance) {
	for _, a := range f.avisos {
		avance(a.etapa, a.pct)
	}
}

func (f *bajadorFalso) Buscar(_ context.Context, consulta string, avance descargas.Avance) (*descargas.Cancion, error) {
	f.anotar("buscar:" + consulta)
	if f.entrado != nil {
		f.entrado <- consulta
		<-f.gate
	}
	f.avisar(avance)
	if f.errBuscar != nil {
		return nil, f.errBuscar
	}
	return f.cancion, nil
}

func (f *bajadorFalso) VideoYoutube(_ context.Context, consulta string, avance descargas.Avance) (*descargas.Video, error) {
	f.anotar("youtube:" + consulta)
	f.avisar(avance)
	if f.errVideo != nil {
		return nil, f.errVideo
	}
	return f.video, nil
}

func (f *bajadorFalso) Enlace(_ context.Context, url string, avance descargas.Avance) (*descargas.Video, error) {
	f.anotar("enlace:" + url)
	f.avisar(avance)
	if f.errVideo != nil {
		return nil, f.errVideo
	}
	return f.video, nil
}

func (f *bajadorFalso) Contenido(_ context.Context, url string, avance descargas.Avance) (*descargas.Resultado, error) {
	f.anotar("contenido:" + url)
	f.avisar(avance)
	if f.errVideo != nil {
		return nil, f.errVideo
	}
	if f.contenido != nil {
		return f.contenido, nil
	}
	return &descargas.Resultado{Video: f.video}, nil
}

var cancionPrueba = &descargas.Cancion{
	Titulo:        "Canción",
	Artista:       "Artista",
	Segundos:      200,
	MP3:           []byte("mp3"),
	Caratula:      []byte("jpg"),
	NombreArchivo: "Cancion.mp3",
}

var videoPrueba = &descargas.Video{
	Titulo:        "Video",
	Segundos:      75,
	MP4:           []byte("mp4"),
	Ancho:         480,
	Alto:          270,
	NombreArchivo: "Video.mp4",
}

// nuevoBotDescargas arma un bot con dobles, reloj fijo y progreso sin espera entre ediciones.
func nuevoBotDescargas(g *grabador, c Conversor, bj Descargas, permitidos ...string) *Bot {
	return Nuevo(Opciones{
		Enviador:         g,
		Conversor:        c,
		Descargas:        bj,
		Config:           Config{Permitidos: permitidos},
		Reloj:            func() time.Time { return ahora },
		IntervaloEdicion: -1,
	})
}

func verificarEventos(t *testing.T, g *grabador, esperados []string) {
	t.Helper()
	if got := g.lista(); !reflect.DeepEqual(got, esperados) {
		t.Errorf("envíos:\n got  %q\n want %q", got, esperados)
	}
}

func TestInterpretarDescargas(t *testing.T) {
	casos := []struct {
		texto, cmd, resto string
	}{
		{"/buscar Bohemian Rhapsody", "buscar", "Bohemian Rhapsody"},
		{"/play queen", "buscar", "queen"},
		{".musica queen", "buscar", "queen"},
		{"!música queen", "buscar", "queen"},
		{"/buscar", "buscar", ""},
		{"/yt-m https://youtu.be/x", "youtube-m", "https://youtu.be/x"},
		{"/ytm algo", "youtube-m", "algo"},
		{"/youtube-m algo", "youtube-m", "algo"},
		{"/yt algo", "youtube", "algo"},
		{"/youtube", "youtube", ""},
		{"/ins https://www.instagram.com/p/x/", "enlace", "https://www.instagram.com/p/x/"},
		{"/tiktok https://vt.tiktok.com/x/", "enlace", "https://vt.tiktok.com/x/"},
		{"/tt", "enlace", ""},
		{"/descargar https://ejemplo.com/v", "enlace", "https://ejemplo.com/v"},
	}
	for _, c := range casos {
		cmd, resto, ok := Interpretar(c.texto)
		if !ok || cmd != c.cmd || resto != c.resto {
			t.Errorf("Interpretar(%q) = (%q, %q, %v); want (%q, %q, true)", c.texto, cmd, resto, ok, c.cmd, c.resto)
		}
	}
	for _, texto := range []string{"/yt-mx algo", "/youtubers", "/insta2 x", "hola /buscar"} {
		if cmd, _, ok := Interpretar(texto); ok {
			t.Errorf("Interpretar(%q) reconoció %q; no debía", texto, cmd)
		}
	}
}

func TestBuscarConCaratulaOrdenExacto(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{
		cancion: cancionPrueba,
		avisos: []struct {
			etapa descargas.Etapa
			pct   int
		}{{descargas.EtapaBuscando, 0}, {descargas.EtapaDescargando, 50}, {descargas.EtapaConvirtiendo, 0}},
	}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "B1", texto("/buscar Bohemian"), true))
	verificarEventos(t, g, []string{
		"texto:🔎 *Buscando…*",
		"editar:msg-1:⬇️ *Descargando*: 50%",
		"editar:msg-1:⚙️ *Convirtiendo…*",
		"editar:msg-1:📤 *Enviando…*",
		"imagen:image/jpeg:",
		"texto:*Canción*\n_Artista · 3:20_",
		"audio:audio/mpeg:200",
		"editar:msg-1:✅ *Listo*",
	})
	if !reflect.DeepEqual(bj.lista(), []string{"buscar:Bohemian"}) {
		t.Errorf("llamadas al bajador: %q", bj.lista())
	}
}

func TestBuscarSinCaratula(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	c := *cancionPrueba
	c.Caratula = nil
	c.Artista = ""
	b := nuevoBotDescargas(g, nil, &bajadorFalso{cancion: &c}, yo.String())
	correr(b, evento(yo, "B2", texto("/play algo"), true))
	verificarEventos(t, g, []string{
		"texto:🔎 *Buscando…*",
		"editar:msg-1:📤 *Enviando…*",
		"texto:*Canción*\n_3:20_",
		"audio:audio/mpeg:200",
		"editar:msg-1:✅ *Listo*",
	})
}

func TestBuscarComoDocumento(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	c := *cancionPrueba
	c.ComoDocumento = true
	b := nuevoBotDescargas(g, nil, &bajadorFalso{cancion: &c}, yo.String())
	correr(b, evento(yo, "B3", texto("/buscar algo"), true))
	verificarEventos(t, g, []string{
		"texto:🔎 *Buscando…*",
		"editar:msg-1:📤 *Enviando…*",
		"imagen:image/jpeg:",
		"texto:*Canción*\n_Artista · 3:20_",
		"documento:audio/mpeg:Cancion.mp3:",
		"editar:msg-1:✅ *Listo*",
	})
}

func TestYoutubeVideoConMiniatura(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{video: videoPrueba}
	b := nuevoBotDescargas(g, &convFake{g: g}, bj, yo.String())
	correr(b, evento(yo, "Y1", texto("/yt un video"), true))
	verificarEventos(t, g, []string{
		"texto:🔎 *Buscando…*",
		"editar:msg-1:📤 *Enviando…*",
		"conv:Miniatura",
		"video:75:480x270:mini=true:*Video*\n_Duración 1:15_",
		"editar:msg-1:✅ *Listo*",
	})
}

func TestInsUsaContenido(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{video: videoPrueba}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "I1", texto("/tiktok https://vt.tiktok.com/abc/"), true))
	if !reflect.DeepEqual(bj.lista(), []string{"contenido:https://vt.tiktok.com/abc/"}) {
		t.Errorf("llamadas: %q", bj.lista())
	}
	verificarEventos(t, g, []string{
		"texto:⬇️ *Descargando*…",
		"editar:msg-1:📤 *Enviando…*",
		"video:75:480x270:mini=false:*Video*\n_Duración 1:15_",
		"editar:msg-1:✅ *Listo*",
	})
}

func TestVideoComoDocumento(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	v := *videoPrueba
	v.ComoDocumento = true
	b := nuevoBotDescargas(g, nil, &bajadorFalso{video: &v}, yo.String())
	correr(b, evento(yo, "Y2", texto("/yt algo"), true))
	verificarEventos(t, g, []string{
		"texto:🔎 *Buscando…*",
		"editar:msg-1:📤 *Enviando…*",
		"documento:video/mp4:Video.mp4:*Video*\n_Duración 1:15_",
		"editar:msg-1:✅ *Listo*",
	})
}

func TestPedidoVacioMuestraAyuda(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBotDescargas(g, nil, &bajadorFalso{}, yo.String())
	correr(b,
		evento(yo, "V1", texto("/buscar"), true),
		evento(yo, "V2", texto("/ins"), true),
	)
	verificarEventos(t, g, []string{
		"texto:*Decime qué bajar*\n/buscar nombre de la canción\n/yt-m nombre o enlace\n/yt nombre o enlace",
		"texto:*Falta el enlace*\nPegalo después del comando:\n/ins https://vt.tiktok.com/...",
	})
}

func TestSinDescargasLoDice(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBotDescargas(g, nil, nil, yo.String())
	correr(b, evento(yo, "S1", texto("/buscar algo"), true))
	verificarEventos(t, g, []string{"texto:" + textoSinDescargas})
}

func TestErrorDeUsuarioSeMuestraTal(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{errBuscar: descargas.ErrorUsuario{Texto: "Solo bajo música de hasta 30 minutos."}}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "E1", texto("/buscar larga"), true))
	verificarEventos(t, g, []string{
		"texto:🔎 *Buscando…*",
		"editar:msg-1:❌ *No se pudo bajar*",
		"texto:Solo bajo música de hasta 30 minutos.",
	})
}

func TestErrorInternoSeMuestraGenerico(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{errBuscar: errors.New("yt-dlp se rompió con detalles internos")}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "E2", texto("/buscar algo"), true))
	verificarEventos(t, g, []string{
		"texto:🔎 *Buscando…*",
		"editar:msg-1:❌ *No se pudo bajar*",
		"texto:*No se pudo bajar.*",
	})
}

func TestDuplicadoMientrasSeHace(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{cancion: cancionPrueba, entrado: make(chan string, 1), gate: make(chan struct{})}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	b.Manejar(evento(yo, "D1", texto("/buscar igual"), true))
	<-bj.entrado // el primero ya está en curso
	b.ejecutar(evento(yo, "D2", texto("/buscar igual"), true))
	close(bj.gate)
	b.Esperar()
	if !contiene(g.lista(), "texto:Ese pedido ya se está haciendo.") {
		t.Errorf("no avisó del duplicado: %q", g.lista())
	}
	// una vez terminado, el mismo pedido ya se puede volver a hacer
	correr(b, evento(yo, "D3", texto("/buscar igual"), true))
	if n := len(bj.lista()); n != 2 {
		t.Errorf("el bajador se llamó %d veces; want 2 (el duplicado no debe bajar)", n)
	}
}

func TestLimitePorUsuario(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{cancion: cancionPrueba, entrado: make(chan string, 10), gate: make(chan struct{})}
	b := nuevoBotDescargas(g, nil, bj, otro.String())
	for i, q := range []string{"uno", "dos", "tres"} {
		b.Manejar(evento(otro, "L"+q, texto("/buscar "+q), false))
		<-bj.entrado
		_ = i
	}
	// el cuarto pedido de la misma persona se rechaza en el acto
	b.ejecutar(evento(otro, "Lcuatro", texto("/buscar cuatro"), false))
	if !contiene(g.lista(), "texto:"+textoPedidoUsuario) {
		t.Errorf("no aplicó el límite por usuario: %q", g.lista())
	}
	close(bj.gate)
	b.Esperar()
}

func TestLimiteTotalYSoltar(t *testing.T) {
	p := nuevosPedidos()
	for i := 0; i < maxPedidosTotales; i++ {
		usuario := "u" + string(rune('a'+i%26)) + string(rune('a'+i/26))
		if r := p.tomar(usuario, "clave"+usuario); r != pedidoOK {
			t.Fatalf("pedido %d: %q; want admitido", i, r)
		}
	}
	if r := p.tomar("nueva", "clave-nueva"); r != pedidoLlena {
		t.Errorf("pedido 41: %q; want %q", r, pedidoLlena)
	}
	p.soltar("ua", "clavea"+"a")
	if r := p.tomar("nueva", "clave-nueva"); r != pedidoOK {
		t.Errorf("tras soltar uno: %q; want admitido", r)
	}
}

func TestChatNoPermitidoCeroEnvios(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{cancion: cancionPrueba}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(grupo, "N1", texto("/buscar algo"), false))
	if len(g.lista()) != 0 || len(bj.lista()) != 0 {
		t.Errorf("chat no permitido: envíos %q, descargas %q; want ninguno", g.lista(), bj.lista())
	}
}

func TestProgresoEspaciaEdiciones(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	p := nuevoProgreso(g, yo, nil, time.Now, 100*time.Millisecond)
	p.iniciar("a")
	p.actualizar("b") // la primera edición va sola: aún no pasó el intervalo, queda pendiente
	p.actualizar("c") // reemplaza a b: solo sale la última
	time.Sleep(250 * time.Millisecond)
	p.cerrar("d") // el estado final sale sin esperar
	verificarEventos(t, g, []string{
		"texto:a",
		"editar:msg-1:c",
		"editar:msg-1:d",
	})
}

func contiene(lista []string, buscado string) bool {
	for _, s := range lista {
		if s == buscado {
			return true
		}
	}
	return false
}
