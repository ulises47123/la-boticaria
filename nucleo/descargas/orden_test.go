package descargas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const enlaceTikTok = "https://www.tiktok.com/@alguien/video/1"

// bajarOrden corre la cadena de planes de un enlace, sin resolverlo (no toca la red).
func bajarOrden(t *testing.T, ctx context.Context, d *Descargador, enlace string) (*Resultado, error) {
	t.Helper()
	lim := d.limites()
	lim.maxVideos = VideosMaximos
	return d.cadena(ctx, t.TempDir(), &emisor{ahora: time.Now}, d.planesPara(enlaceResuelto{url: enlace}, lim), nil)
}

func ffmpegReal(t *testing.T) string {
	t.Helper()
	ruta := os.Getenv("FFMPEG_PRUEBA")
	if ruta == "" {
		t.Skip("falta FFMPEG_PRUEBA")
	}
	return ruta
}

func generar(t *testing.T, ffmpeg, salida string, args ...string) string {
	t.Helper()
	if out, err := exec.Command(ffmpeg, append(append([]string{"-v", "error", "-y"}, args...), salida)...).CombinedOutput(); err != nil {
		t.Fatalf("generar: %v: %s", err, out)
	}
	return salida
}

// TestTikTokReintentaConSesion: sin cookies yt-dlp falla; con la sesión guardada baja. La sesión la usa solo
// quien puede (ConCuentaX) y nunca va a otros sitios.
func TestTikTokReintentaConSesion(t *testing.T) {
	ffmpeg := ffmpegReal(t)
	d := descargadorFalso(t, "solo-con-cookies")
	d.FFmpeg = ffmpeg
	video := generar(t, ffmpeg, filepath.Join(t.TempDir(), "v.mp4"), "-f", "lavfi", "-i", "testsrc=s=320x240:d=1", "-pix_fmt", "yuv420p")
	d.Entorno = append(d.Entorno, "DESCARGAS_VIDEO="+video)
	d.CuentaX = t.TempDir()
	con := ConCuentaX(context.Background())
	if _, err := bajarOrden(t, con, d, enlaceTikTok); err == nil {
		t.Error("sin sesión guardada debía fallar")
	}
	if err := os.WriteFile(filepath.Join(d.CuentaX, nombreCookiesTikTok), []byte("cookies"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := bajarOrden(t, context.Background(), d, enlaceTikTok); err == nil {
		t.Error("quien no puede usar la cuenta no debe bajar con la sesión")
	}
	r, err := bajarOrden(t, con, d, enlaceTikTok)
	if err != nil {
		t.Fatalf("con sesión: %v", err)
	}
	if r.Plan != "yt-dlp con sesión" || r.Video == nil {
		t.Errorf("plan = %q", r.Plan)
	}
	if _, err := bajarOrden(t, con, d, "https://x.com/alguien"); err == nil {
		t.Error("las cookies de TikTok no deben ir a X")
	}
}

// TestSoloMusicaNoEsVideo: en una publicación de fotos yt-dlp puede traer solo la música. No se manda como
// video: el plan falla para que siga gallery-dl, que trae las fotos y el sonido.
func TestSoloMusicaNoEsVideo(t *testing.T) {
	ffmpeg := ffmpegReal(t)
	d := descargadorFalso(t, "archivo")
	d.FFmpeg = ffmpeg
	d.Entorno = append(d.Entorno, "DESCARGAS_VIDEO="+generar(t, ffmpeg, filepath.Join(t.TempDir(), "m.m4a"), "-f", "lavfi", "-i", "sine=d=1"))
	_, err := bajarOrden(t, context.Background(), d, enlaceTikTok)
	if err == nil || err.Error() != textoSinVideo {
		t.Errorf("error = %v; quiero %q", err, textoSinVideo)
	}
}

func TestLinkRoto(t *testing.T) {
	casos := []struct {
		texto    string
		noExiste bool
		quiero   string
	}{
		{textoGenerico, false, textoLinkRoto},
		{textoNoExiste, false, textoLinkRoto},
		{textoNoCompatible, false, textoLinkRoto},
		{"La página no dejó bajarlo", true, textoLinkRoto},
		{textoBloqueoTikTok, false, textoBloqueoTikTok},
		{textoTiempo, false, textoTiempo},
	}
	for _, c := range casos {
		var eu ErrorUsuario
		if !errors.As(linkRoto(ErrorUsuario{Texto: c.texto, Detalle: "d"}, c.noExiste), &eu) || eu.Texto != c.quiero || eu.Detalle != "d" {
			t.Errorf("linkRoto(%q, %v) = %+v", c.texto, c.noExiste, eu)
		}
	}
}

// Una falla de red, de tiempo o de ffmpeg no se avisa como link roto, aunque un plan posterior no encuentre nada.
func TestAvisoEnlaceRespetaLaCausa(t *testing.T) {
	sinArchivos := ErrorUsuario{Texto: textoSinArchivos, Detalle: "gallery-dl no dejó archivos"}
	casos := []struct {
		nombre string
		fallas []error
		quiero string
	}{
		{"red", []error{tecnico("dial tcp: lookup x: no such host", textoGenerico), sinArchivos}, textoRed},
		{"tiempo", []error{ErrorUsuario{Texto: textoTiempo}, sinArchivos}, textoTiempo},
		{"ffmpeg", []error{tecnico("ffmpeg: Invalid data found", textoConversion)}, textoConversion},
		{"ffmpeg que dice no existe", []error{tecnico("ffmpeg: x does not exist", textoConversion)}, textoConversion},
		{"no existe", []error{tecnico("dial tcp: connection refused", ""), tecnico("HTTP Error 404", "")}, textoLinkRoto},
		{"sin causa", []error{sinArchivos}, textoLinkRoto},
	}
	for _, c := range casos {
		ctx, est := estadoDe(context.Background())
		var planes []plan
		for _, f := range c.fallas {
			planes = append(planes, plan{nombre: "p", correr: func(context.Context, string, *emisor) (*Resultado, error) { return nil, f }})
		}
		d := &Descargador{}
		_, err := d.cadena(ctx, t.TempDir(), &emisor{ahora: time.Now}, planes, nil)
		if got := avisoEnlace(err, est).Error(); got != c.quiero {
			t.Errorf("%s: %q; quiero %q", c.nombre, got, c.quiero)
		}
	}
}

func TestTikTokBorradoSeAnota(t *testing.T) {
	ctx, est := estadoDe(context.Background())
	if _, err := bajarOrden(t, ctx, descargadorFalso(t, "borrado"), enlaceTikTok); err == nil || !est.noExiste {
		t.Errorf("err = %v, noExiste = %v", err, est.noExiste)
	}
}

func servidorVx(t *testing.T, estado int, cuerpo string) {
	t.Helper()
	permitirLocales(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(estado)
		_, _ = w.Write([]byte(cuerpo))
	}))
	anterior := baseVxTwitter
	baseVxTwitter = srv.URL
	t.Cleanup(func() { baseVxTwitter = anterior; srv.Close() })
}

// TestXSoloTextoMandaImagen: una publicación sin foto ni video sale como imagen dibujada.
func TestXSoloTextoMandaImagen(t *testing.T) {
	servidorVx(t, 200, `{"text":"Hola mundo","user_name":"Ana","user_screen_name":"ana","date":"Wed Dec 23 20:15:00 +0000 2026","media_extended":[]}`)
	d := descargadorFalso(t, "error")
	var recibido []string
	d.Tarjeta = func(nombre, usuario, fecha, texto string) ([]byte, error) {
		recibido = []string{nombre, usuario, texto}
		if fecha == "" {
			t.Error("falta la fecha")
		}
		return pngDePrueba(t), nil
	}
	r, err := bajarOrden(t, ConVxTwitter(context.Background(), true), d, "https://x.com/ana/status/42")
	if err != nil {
		t.Fatal(err)
	}
	if r.Plan != "captura" || len(r.Fotos) != 1 || r.Titulo != "Publicación de @ana" || strings.Join(recibido, "|") != "Ana|ana|Hola mundo" {
		t.Errorf("resultado = %q %q %d fotos, %q", r.Plan, r.Titulo, len(r.Fotos), recibido)
	}
}

func TestXBorradoSeAnota(t *testing.T) {
	servidorVx(t, 404, "")
	ctx, est := estadoDe(ConVxTwitter(context.Background(), true))
	d := descargadorFalso(t, "error")
	d.Tarjeta = func(_, _, _, _ string) ([]byte, error) { t.Error("no debe dibujar"); return nil, nil }
	if _, err := bajarOrden(t, ctx, d, "https://x.com/ana/status/42"); err == nil || !est.noExiste {
		t.Errorf("err = %v, noExiste = %v", err, est.noExiste)
	}
}
