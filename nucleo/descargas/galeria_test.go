package descargas

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestAyudaGalleryDl es un gallery-dl falso: solo corre como subproceso (DESCARGAS_AYUDA_GDL).
func TestAyudaGalleryDl(t *testing.T) {
	modo := os.Getenv("DESCARGAS_AYUDA_GDL")
	if modo == "" {
		t.Skip("solo se usa como gallery-dl falso")
	}
	switch modo {
	case "mixta": // un video y una foto; con --filter, solo la foto
		dir := os.Args[slices.Index(os.Args, "-D")+1]
		copiar := func(origen, nombre string) {
			datos, err := os.ReadFile(origen)
			if err == nil {
				err = os.WriteFile(filepath.Join(dir, nombre), datos, 0o600)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
		}
		if !slices.Contains(os.Args, "--filter") {
			copiar(os.Getenv("DESCARGAS_VIDEO"), "01.mp4")
		}
		copiar(os.Getenv("DESCARGAS_FOTO"), "02.png")
	case "fallar":
		fmt.Fprintln(os.Stderr, "[tiktok][error] HTTP Error 403: Forbidden")
		os.Exit(1)
	}
	os.Exit(0)
}

func TestEsTikTok(t *testing.T) {
	casos := map[string]bool{
		"https://vt.tiktok.com/ZSswDpBPP/":       true,
		"https://vm.tiktok.com/ZMabc/":           true,
		"https://www.tiktok.com/@user/video/123": true,
		"https://tiktok.com/@user/photo/123":     true,
		"http://m.tiktok.com/v/1":                true,
		"https://www.instagram.com/reel/abc/":    false,
		"https://faketiktok.com/x":               false,
		"https://tiktok.com.evil.net/x":          false,
		"ftp://tiktok.com/x":                     false,
		"tiktok.com/@user/video/1":               false,
		"":                                       false,
	}
	for url, quiero := range casos {
		if got := esTikTok(url); got != quiero {
			t.Errorf("esTikTok(%q) = %v, se esperaba %v", url, got, quiero)
		}
	}
}

func TestArgsGalleryDl(t *testing.T) {
	got := argsGalleryDl(`C:\tmp\gdl-1`, "https://vt.tiktok.com/ZSswDpBPP/")
	want := []string{
		"-D", `C:\tmp\gdl-1`,
		"--write-metadata",
		"-o", "extractor.tiktok.audio=true",
		"-o", "extractor.tiktok.videos=true",
		"-o", "filename={num:>02}.{extension}",
		"-o", "directory=[]",
		"https://vt.tiktok.com/ZSswDpBPP/",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("argsGalleryDl =\n%q\nse esperaba\n%q", got, want)
	}
}

func TestSegundosPorFoto(t *testing.T) {
	casos := []struct {
		audio      float64
		n          int
		seg, total float64
	}{
		{0, 3, 3, 9},    // sin audio: 3 s por foto
		{12, 3, 4, 12},  // 12 s de música entre 3 fotos
		{60, 1, 60, 60}, // una sola foto: la música entera
		{1, 1, 2, 2},
		{100, 3, 8, 24}, // tope de 8 s por foto (la música se corta)
		{3, 3, 2, 6},    // piso de 2 s por foto (la última queda más tiempo al completar)
	}
	for _, c := range casos {
		seg, total := segundosPorFoto(c.audio, c.n)
		if seg != c.seg || total != c.total {
			t.Errorf("segundosPorFoto(%v, %d) = %v, %v; se esperaba %v, %v", c.audio, c.n, seg, total, c.seg, c.total)
		}
	}
}

func TestArgsFotosVideo(t *testing.T) {
	args := argsFotosVideo([]string{"a.jpg", "b.jpg"}, "m.m4a", 4, 8, "out.mp4")
	una := strings.Join(args, " ")
	for _, parte := range []string{
		"-i a.jpg -i b.jpg -i m.m4a",
		"[0:v]split=2[a0][b0]",
		"scale=720:720:force_original_aspect_ratio=increase,crop=720:720,boxblur=20:5[fondo0]",
		"loop=loop=99:size=1:start=0,fps=25[v0]",
		"[v0][v1]concat=n=2:v=1:a=0[vout]",
		"[2:a]apad[aout]",
		"-r 25", "-t 8.000", "-movflags +faststart", "out.mp4",
	} {
		if !strings.Contains(una, parte) {
			t.Errorf("faltan argumentos %q en:\n%s", parte, una)
		}
	}
	sinAudio := strings.Join(argsFotosVideo([]string{"a.jpg"}, "", 3, 3, "o.mp4"), " ")
	if !strings.Contains(sinAudio, "-an") || strings.Contains(sinAudio, "aout") {
		t.Errorf("sin audio debe llevar -an y no aout: %s", sinAudio)
	}
}

// TestGaleriaFotosConFfmpeg arma un video de fotos con imágenes y música generadas por ffmpeg (lavfi).
func TestGaleriaFotosConFfmpeg(t *testing.T) {
	ffmpeg := os.Getenv("FFMPEG_PRUEBA")
	if ffmpeg == "" {
		t.Skip("falta FFMPEG_PRUEBA: se salta el armado del video de fotos")
	}
	dir := t.TempDir()
	d := &Descargador{FFmpeg: ffmpeg, Temp: dir}
	var imagenes []string
	for i, color := range []string{"red", "green", "blue"} {
		ruta := filepath.Join(dir, fmt.Sprintf("%02d.jpg", i))
		if err := runTest(ffmpeg, "-y", "-f", "lavfi", "-i", "color=c="+color+":s=1280x960", "-frames:v", "1", ruta); err != nil {
			t.Fatalf("generar imagen: %v", err)
		}
		imagenes = append(imagenes, ruta)
	}
	audio := filepath.Join(dir, "musica.m4a")
	if err := runTest(ffmpeg, "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=12", "-c:a", "aac", audio); err != nil {
		t.Fatalf("generar audio: %v", err)
	}
	g := descargaGallery{titulo: "Prueba fotos", imagenes: imagenes, audio: audio}
	v, err := d.galeriaFotos(context.Background(), g, g.titulo, dir, LimitesPorDefecto(), &emisor{ahora: time.Now})
	if err != nil {
		t.Fatalf("galeriaFotos: %v", err)
	}
	if v.Segundos != 12 {
		t.Errorf("duración = %d s, se esperaban 12 (3 fotos de 4 s con música de 12 s)", v.Segundos)
	}
	if v.Ancho > 720 || v.Alto > 720 || v.Ancho == 0 {
		t.Errorf("dimensiones %dx%d: el lado mayor debe ser de 720 px como máximo", v.Ancho, v.Alto)
	}
	if len(v.MP4) == 0 || v.NombreArchivo != "Prueba fotos.mp4" {
		t.Errorf("video vacío o nombre %q", v.NombreArchivo)
	}
}

// TestMensajesDeError revisa la traducción de errores técnicos a textos para la persona.
func TestMensajesDeError(t *testing.T) {
	const bloqueo = "[TikTok] 7714494734051446049: Unable to download webpage: HTTP Error 403: Forbidden (caused by <HTTPError 403: Forbidden>)"
	casos := []struct {
		detalle, texto string
	}{
		{bloqueo, "TikTok no dejó bajar ese video. Probá de nuevo en un rato o con otro enlace."},
		{"ERROR: [youtube] x: HTTP Error 403: Forbidden", "La página no dejó bajar ese video. Probá de nuevo en un rato o con otro enlace."},
		{"ERROR: [TikTok] 1: Unable to download webpage: HTTP Error 404: Not Found", "Ese video no existe o fue borrado."},
		{"ERROR: [TikTok] 1: This video is unavailable", "Ese video no existe o fue borrado."},
		{"ERROR: Private video. Sign in if you've been granted access", "Ese video es privado o pide iniciar sesión."},
		{"ERROR: Login required", "Ese video es privado o pide iniciar sesión."},
		{"ERROR: Sign in to confirm your age", "Ese video tiene restricción de edad y no lo puedo bajar."},
		{"ERROR: This video is not available in your country", "Ese video no está disponible en esta región."},
		{"ERROR: Unsupported URL: https://x", "Ese enlace no es compatible. Probá con el enlace directo del video."},
		{"ERROR: <urlopen error [Errno -2] Name or service not known>", "No pude conectarme con el sitio. Revisá la conexión y probá de nuevo."},
		{"ERROR: Unable to connect: getaddrinfo failed", "No pude conectarme con el sitio. Revisá la conexión y probá de nuevo."},
		{"ERROR: The read operation timed out", "La descarga tardó demasiado y se canceló."},
		{"ERROR: file is larger than max-filesize", textoTamano},
		{"ERROR: This is a live event", "No bajo transmisiones en vivo."},
		{"ERROR: algo rarísimo sin nombre", textoGenerico},
		{"", textoGenerico},
	}
	for _, c := range casos {
		e := tecnico(c.detalle, "")
		if e.Texto != c.texto {
			t.Errorf("tecnico(%q).Texto = %q, se esperaba %q", c.detalle, e.Texto, c.texto)
		}
		if e.Detalle != c.detalle {
			t.Errorf("Detalle = %q, se esperaba %q", e.Detalle, c.detalle)
		}
	}
	// lo que llega como error de Go o de contexto también sale traducido
	var eu ErrorUsuario
	if err := publico(errors.New("exec: \"ffmpeg\": executable file not found")); !errors.As(err, &eu) || eu.Texto != textoGenerico {
		t.Errorf("publico(error de Go) = %v", err)
	}
	if err := publico(context.DeadlineExceeded); !errors.As(err, &eu) || !strings.Contains(eu.Texto, "10 minutos") {
		t.Errorf("publico(deadline) = %v", err)
	}
	if err := publico(ErrorUsuario{Texto: "Ese enlace no es válido."}); err.Error() != "Ese enlace no es válido." {
		t.Errorf("publico no debe tocar un ErrorUsuario ya curado: %v", err)
	}
}

// TestTikTokGalleryYYtdlpFallanConTextoPropio: gallery-dl y yt-dlp fallan con 403; la persona ve el texto
// de TikTok y el 403 queda en Detalle. Se arma la cadena sin la vista previa para no tocar la red.
func TestTikTokGalleryYYtdlpFallanConTextoPropio(t *testing.T) {
	d := descargadorFalso(t, "bloqueo")
	d.Entorno = append(d.Entorno, "DESCARGAS_AYUDA_GDL=fallar")
	d.GalleryDL = []string{os.Args[0], "-test.run=^TestAyudaGalleryDl$", "--"}
	enlace := "https://vt.tiktok.com/ZSswDpBPP/"
	lim := d.limites()
	planes := []plan{d.planGalleryDl(enlace, lim), d.planYtdlp(enlace, lim)}
	_, err := d.cadena(context.Background(), t.TempDir(), nil, planes, []string{enlace})
	var eu ErrorUsuario
	if !errors.As(err, &eu) {
		t.Fatalf("se esperaba ErrorUsuario, llegó %T: %v", err, err)
	}
	if eu.Texto != "TikTok no dejó bajar ese video. Probá de nuevo en un rato o con otro enlace." {
		t.Errorf("Texto = %q", eu.Texto)
	}
	if !strings.Contains(eu.Detalle, "403") {
		t.Errorf("Detalle = %q, debía conservar el 403", eu.Detalle)
	}
}

// TestIntegracionTikTokGallery baja un TikTok real con gallery-dl. Se salta sin GALLERYDL_PRUEBA, FFMPEG_PRUEBA
// o TIKTOK_PRUEBA (el enlace). Si MUESTRA_TIKTOK está, deja el MP4 ahí.
func TestIntegracionTikTokGallery(t *testing.T) {
	gdl, ffmpeg, enlace := os.Getenv("GALLERYDL_PRUEBA"), os.Getenv("FFMPEG_PRUEBA"), os.Getenv("TIKTOK_PRUEBA")
	if gdl == "" || ffmpeg == "" || enlace == "" {
		t.Skip("faltan GALLERYDL_PRUEBA, FFMPEG_PRUEBA o TIKTOK_PRUEBA: se salta la prueba real")
	}
	d := &Descargador{GalleryDL: []string{gdl}, FFmpeg: ffmpeg, Temp: t.TempDir()}
	r, err := d.planGalleryDl(enlace, d.limites()).correr(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatalf("gallery-dl: %v", err)
	}
	v := r.Video
	if v == nil {
		t.Fatalf("no llegó video: %d fotos", len(r.Fotos))
	}
	if len(v.MP4) == 0 || v.Segundos <= 0 {
		t.Fatalf("video vacío: %d bytes, %d s", len(v.MP4), v.Segundos)
	}
	t.Logf("TikTok: %q, %d s, %dx%d, %.1f MB", v.Titulo, v.Segundos, v.Ancho, v.Alto, float64(len(v.MP4))/megaByte)
	if salida := os.Getenv("MUESTRA_TIKTOK"); salida != "" {
		if err := os.WriteFile(salida, v.MP4, 0o644); err != nil {
			t.Fatalf("guardar muestra: %v", err)
		}
	}
}

// runTest corre un comando de prueba y lo espera.
func runTest(comando string, args ...string) error {
	out, err := exec.Command(comando, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, out)
	}
	return nil
}
