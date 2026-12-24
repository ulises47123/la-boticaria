package descargas

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const enlaceMixto = "https://x.com/ana/status/42"

// descargadorMixto tiene yt-dlp falso en el modo dado y un gallery-dl falso que deja un video y una foto.
func descargadorMixto(t *testing.T, modo string) *Descargador {
	t.Helper()
	ffmpeg := ffmpegReal(t)
	dir := t.TempDir()
	foto := filepath.Join(dir, "f.png")
	if err := os.WriteFile(foto, pngDePrueba(t), 0o600); err != nil {
		t.Fatal(err)
	}
	d := descargadorFalso(t, modo)
	d.FFmpeg = ffmpeg
	d.GalleryDL = []string{os.Args[0], "-test.run=^TestAyudaGalleryDl$", "--"}
	d.Entorno = append(d.Entorno, "DESCARGAS_AYUDA_GDL=mixta", "DESCARGAS_FOTO="+foto,
		"DESCARGAS_VIDEO="+generar(t, ffmpeg, filepath.Join(dir, "v.mp4"), "-f", "lavfi", "-i", "testsrc=s=320x240:d=1", "-pix_fmt", "yuv420p"))
	return d
}

func TestPublicacionConVariosVideosYFoto(t *testing.T) {
	d := descargadorMixto(t, "varios")
	r, err := bajarOrden(t, context.Background(), d, enlaceMixto)
	if err != nil {
		t.Fatal(err)
	}
	if r.Plan != "yt-dlp" || len(r.Videos()) != 2 || r.VideosOmitidos != 1 || len(r.Fotos) != 1 {
		t.Errorf("plan %q, %d videos, %d omitidos, %d fotos", r.Plan, len(r.Videos()), r.VideosOmitidos, len(r.Fotos))
	}
	terminarResultado(r, enlaceMixto)
	if r.Videos()[1].NombreArchivo != "Prueba (2).mp4" {
		t.Errorf("nombre = %q", r.Videos()[1].NombreArchivo)
	}
	// /circular pide uno solo y no busca fotos
	lim := d.limites()
	lim.maxVideos = 1
	r, err = d.planYtdlp(enlaceMixto, lim).correr(context.Background(), t.TempDir(), nil)
	if err != nil || len(r.Videos()) != 1 || len(r.Fotos) != 0 {
		t.Errorf("con tope 1: %v, %+v", err, r)
	}
}

func TestGalleryDlConVideoYFoto(t *testing.T) {
	r, err := bajarOrden(t, context.Background(), descargadorMixto(t, "error"), enlaceMixto)
	if err != nil {
		t.Fatal(err)
	}
	if r.Plan != "gallery-dl" || len(r.Videos()) != 1 || len(r.Fotos) != 1 {
		t.Errorf("plan %q, %d videos, %d fotos", r.Plan, len(r.Videos()), len(r.Fotos))
	}
}

func TestVxTwitterMixto(t *testing.T) {
	d := descargadorMixto(t, "error")
	d.GalleryDL = nil
	video := ""
	for _, v := range d.Entorno {
		if ruta, ok := strings.CutPrefix(v, "DESCARGAS_VIDEO="); ok {
			video = ruta
		}
	}
	medios := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".mp4") {
			http.ServeFile(w, r, video)
			return
		}
		_, _ = w.Write(pngDePrueba(t))
	}))
	defer medios.Close()
	servidorVx(t, 200, strings.ReplaceAll(`{"text":"Hola","media_extended":[{"type":"video","url":"B/1.mp4"},{"type":"image","url":"B/2.png"},{"type":"video","url":"B/3.mp4"}]}`, "B/", medios.URL+"/"))
	r, err := bajarOrden(t, ConVxTwitter(context.Background(), true), d, enlaceMixto)
	if err != nil {
		t.Fatal(err)
	}
	if r.Plan != "vxtwitter" || len(r.Videos()) != 2 || len(r.Fotos) != 1 || r.VideosOmitidos != 0 {
		t.Errorf("plan %q, %d videos, %d fotos", r.Plan, len(r.Videos()), len(r.Fotos))
	}
}

func achicarTiempoQuieto(t *testing.T, d time.Duration) {
	t.Helper()
	antes := tiempoQuieto
	tiempoQuieto = d
	t.Cleanup(func() { tiempoQuieto = antes })
}

// TestPlanTrabadoPasaAlSiguiente: yt-dlp se queda colgado (30 s); se corta y sigue gallery-dl.
func TestPlanTrabadoPasaAlSiguiente(t *testing.T) {
	d := descargadorMixto(t, "dormir")
	achicarTiempoQuieto(t, 2*time.Second)
	inicio := time.Now()
	r, err := bajarOrden(t, context.Background(), d, enlaceMixto)
	if err != nil {
		t.Fatal(err)
	}
	if r.Plan != "gallery-dl" || time.Since(inicio) > 15*time.Second {
		t.Errorf("plan %q en %v", r.Plan, time.Since(inicio))
	}
	d.GalleryDL = nil
	if _, err := bajarOrden(t, context.Background(), d, enlaceTikTok); err == nil || err.Error() != textoTiempo {
		t.Errorf("sin más planes: %v; quiero %q", err, textoTiempo)
	}
}

// TestPlanLentoNoSeCorta: mientras escriba en su carpeta, un plan puede pasar tiempoQuieto.
func TestPlanLentoNoSeCorta(t *testing.T) {
	achicarTiempoQuieto(t, 400*time.Millisecond)
	lento := plan{nombre: "lento", correr: func(ctx context.Context, dir string, _ *emisor) (*Resultado, error) {
		for i := range 12 {
			if err := os.WriteFile(filepath.Join(dir, "x.part"), make([]byte, i+1), 0o600); err != nil {
				return nil, err
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(100 * time.Millisecond):
			}
		}
		return &Resultado{}, nil
	}}
	if _, err := (&Descargador{}).cadena(context.Background(), t.TempDir(), nil, []plan{lento}, nil); err != nil {
		t.Errorf("se cortó un plan que avanzaba: %v", err)
	}
}

func TestEsPublicacionMixta(t *testing.T) {
	casos := map[string]bool{
		enlaceMixto:                                  true,
		"https://x.com/ana/status/42/video/2":        false,
		"https://www.instagram.com/p/abc/":           true,
		"https://www.instagram.com/ana/p/abc/":       true,
		"https://www.instagram.com/reel/abc/":        false,
		"https://www.youtube.com/playlist?list=PL12": false,
		enlaceTikTok: false,
	}
	for enlace, quiero := range casos {
		if got := esPublicacionMixta(enlace); got != quiero {
			t.Errorf("esPublicacionMixta(%q) = %v", enlace, got)
		}
	}
}
