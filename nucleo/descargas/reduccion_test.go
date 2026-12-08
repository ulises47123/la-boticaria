package descargas

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDimensionesEscaladas(t *testing.T) {
	casos := []struct {
		ancho, alto, wantA, wantB int
	}{
		{1920, 1080, 720, 406}, // 1080 * 0.375 = 405 -> 406 (par)
		{1080, 1920, 406, 720}, // vertical
		{720, 1280, 406, 720},  // 720 * 0.5625 = 405 -> 406 (par)
		{640, 480, 640, 480},   // sin cambios
		{720, 720, 720, 720},   // exacto, no se agranda ni se reduce
		{1000, 1001, 720, 720}, // lado mayor 1001 -> 720; 1000 * 0.7193 = 719.3 -> 720
	}
	for _, c := range casos {
		a, b := dimensionesEscaladas(c.ancho, c.alto)
		if a != c.wantA || b != c.wantB {
			t.Errorf("dimensionesEscaladas(%d,%d) = %d,%d; quiero %d,%d", c.ancho, c.alto, a, b, c.wantA, c.wantB)
		}
		if a%2 != 0 || b%2 != 0 {
			t.Errorf("dimensiones impares en %d,%d: %d,%d", c.ancho, c.alto, a, b)
		}
	}
}

func TestParseInfoVideoFPS(t *testing.T) {
	texto := "  Stream #0:0[0x1](und): Video: h264 (High) (avc1 / 0x31637661), yuv420p(tv, bt709), 1920x1080, 1000 kb/s, 29.97 fps, 30 tbr, 15360 tbn (default)"
	info := parseInfoVideo(texto)
	if info.FPS != 29.97 || info.Ancho != 1920 || info.Alto != 1080 || info.PixFmt != "yuv420p" {
		t.Errorf("parseInfoVideo = %+v", info)
	}
	solo := parseInfoVideo("  Stream #0:0: Video: h264, yuv420p, 640x360, 25 tbr, 12800 tbn")
	if solo.FPS != 25 {
		t.Errorf("sin fps debe usar tbr: FPS = %v", solo.FPS)
	}
}

// TestReducirVideoLavfi genera un video 1920x1080 a 60 fps con lavfi (moov al final) y comprueba que la
// reducción de /ins y TikTok lo deja con lado mayor <= 720, yuv420p, h264 y el índice MP4 al frente.
// Se salta sin FFMPEG_PRUEBA.
func TestReducirVideoLavfi(t *testing.T) {
	ffmpeg := os.Getenv("FFMPEG_PRUEBA")
	if ffmpeg == "" {
		t.Skip("falta FFMPEG_PRUEBA: se salta la prueba de reducción")
	}
	dir := t.TempDir()
	entrada := filepath.Join(dir, "grande.mp4")
	if out, err := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=1920x1080:rate=60", "-t", "2",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", entrada).CombinedOutput(); err != nil {
		t.Fatalf("generar el video de prueba: %v: %s", err, out)
	}
	if ok, _ := moovAlFrenteArchivo(entrada); ok {
		t.Fatal("el video de prueba debía tener moov al final")
	}

	d := &Descargador{FFmpeg: ffmpeg, Temp: dir}
	salida, info, err := d.aMp4Compatible(context.Background(), entrada, dir, nil, true)
	if err != nil {
		t.Fatalf("aMp4Compatible: %v", err)
	}
	if max(info.Ancho, info.Alto) > ladoMaximoVideo {
		t.Errorf("lado mayor %d > %d (%dx%d)", max(info.Ancho, info.Alto), ladoMaximoVideo, info.Ancho, info.Alto)
	}
	if info.Codec != "h264" || info.PixFmt != "yuv420p" {
		t.Errorf("codec %q pixfmt %q; quiero h264 yuv420p", info.Codec, info.PixFmt)
	}
	if info.FPS > fpsMaximoVideo {
		t.Errorf("fps %v > %d", info.FPS, fpsMaximoVideo)
	}
	if ok, err := moovAlFrenteArchivo(salida); err != nil || !ok {
		t.Errorf("el índice MP4 debe ir al frente (ok=%v, err=%v)", ok, err)
	}
	t.Logf("reducido: %dx%d, %.0f fps, %s", info.Ancho, info.Alto, info.FPS, info.PixFmt)
}

// TestSinReducirConservaTamano: sin reducir (VideoYoutube), un video 1920x1080 sigue igual.
func TestSinReducirConservaTamano(t *testing.T) {
	ffmpeg := os.Getenv("FFMPEG_PRUEBA")
	if ffmpeg == "" {
		t.Skip("falta FFMPEG_PRUEBA")
	}
	dir := t.TempDir()
	entrada := filepath.Join(dir, "grande.mp4")
	if out, err := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=1920x1080:rate=25", "-t", "1",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", entrada).CombinedOutput(); err != nil {
		t.Fatalf("generar: %v: %s", err, out)
	}
	d := &Descargador{FFmpeg: ffmpeg, Temp: dir}
	_, info, err := d.aMp4Compatible(context.Background(), entrada, dir, nil, false)
	if err != nil {
		t.Fatalf("aMp4Compatible: %v", err)
	}
	if info.Ancho != 1920 || info.Alto != 1080 {
		t.Errorf("sin reducir cambió el tamaño: %dx%d", info.Ancho, info.Alto)
	}
}
