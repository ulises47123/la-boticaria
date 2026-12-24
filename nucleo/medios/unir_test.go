package medios

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestUnirConFFmpeg(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("sin ffmpeg")
	}
	dir := t.TempDir()
	gen := func(nombre string, args ...string) []byte {
		ruta := filepath.Join(dir, nombre)
		if out, err := exec.Command(ff, append(append([]string{"-y", "-v", "error"}, args...), ruta)...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", nombre, err, out)
		}
		d, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	imagen := gen("i.png", "-f", "lavfi", "-i", "color=red:s=1001x667", "-frames:v", "1")
	nota := gen("n.ogg", "-f", "lavfi", "-i", "sine=duration=7", "-c:a", "libopus")
	video := gen("v.mp4", "-f", "lavfi", "-i", "color=blue:s=360x640:d=4", "-f", "lavfi", "-i", "sine=duration=4", "-pix_fmt", "yuv420p", "-shortest")
	h := &Herramientas{FFmpeg: ff, Temp: dir}
	ctx := context.Background()

	mp4, seg, err := h.VideoDeImagenYAudio(ctx, imagen, nota, Tramo{})
	if err != nil || seg != 7 {
		t.Fatalf("imagen+audio: %d s, %v", seg, err)
	}
	if w, hh, _, err := h.Dimensiones(ctx, mp4); err != nil || w != 720 || hh > 480 || hh%2 != 0 {
		t.Fatalf("tamaño %dx%d %v", w, hh, err)
	}
	webp, ogg, err := h.StickerConSonido(ctx, mp4)
	if err != nil || len(ogg) == 0 {
		t.Fatalf("sticker: %v", err)
	}
	if anim, err := tieneAnimacion(webp); err != nil {
		t.Fatalf("webp: %v", err)
	} else {
		t.Logf("sticker de %d bytes, animado=%v", len(webp), anim)
	}

	con, seg, err := h.VideoConPortada(ctx, video, imagen)
	if err != nil || seg != 4 {
		t.Fatalf("portada: %d s, %v", seg, err)
	}
	// primer cuadro rojo (la imagen), el segundo 1 azul (el video)
	ruta := filepath.Join(dir, "conportada.mp4")
	os.WriteFile(ruta, con, 0o600)
	for _, c := range []struct {
		en   string
		rojo bool
	}{{"0", true}, {"1", false}} {
		px, err := exec.Command(ff, "-v", "error", "-ss", c.en, "-i", ruta, "-frames:v", "1",
			"-vf", "scale=1:1", "-f", "rawvideo", "-pix_fmt", "rgb24", "-").Output()
		if err != nil || len(px) != 3 || (px[0] > px[2]) != c.rojo {
			t.Fatalf("cuadro en %s: %v %v", c.en, px, err)
		}
	}
}
