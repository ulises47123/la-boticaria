package descargas

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestConversionUniversal genera videos que antes fallaban o salían mal y comprueba que quedan en H.264
// yuv420p + AAC con las medidas correctas. Se salta sin FFMPEG_PRUEBA. El caso "color reservado" solo
// falla sin el arreglo con ffmpeg 7.1.1, que es el del celular.
func TestConversionUniversal(t *testing.T) {
	ffmpeg := os.Getenv("FFMPEG_PRUEBA")
	if ffmpeg == "" {
		t.Skip("falta FFMPEG_PRUEBA")
	}
	correr := func(t *testing.T, args ...string) {
		t.Helper()
		if out, err := exec.Command(ffmpeg, append([]string{"-v", "error", "-y"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("generar: %v: %s", err, out)
		}
	}
	video := func(medidas string) []string {
		return []string{"-f", "lavfi", "-i", "testsrc=s=" + medidas + ":r=30:d=1", "-f", "lavfi", "-i", "sine=d=1"}
	}
	h264 := []string{"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p"}
	const reservado = "h264_metadata=matrix_coefficients=3:colour_primaries=3:transfer_characteristics=3"
	casos := []struct {
		nombre, archivo string
		generar         func(t *testing.T, dir, salida string)
		ancho, alto     int
		audio           string
	}{
		{"medidas impares", "a.avi", func(t *testing.T, _, s string) {
			correr(t, append(video("405x719"), "-c:v", "mpeg4", "-c:a", "libmp3lame", s)...)
		}, 404, 718, "aac"},
		{"gif impar", "a.gif", func(t *testing.T, _, s string) {
			correr(t, "-f", "lavfi", "-i", "testsrc=s=301x201:r=10:d=1", s)
		}, 300, 200, ""},
		{"audio opus", "a.mp4", func(t *testing.T, _, s string) {
			correr(t, append(append(video("640x360"), h264...), "-c:a", "libopus", "-movflags", "+faststart", s)...)
		}, 640, 360, "aac"},
		{"audio flac en mkv", "a.mkv", func(t *testing.T, _, s string) {
			correr(t, append(append(video("640x360"), h264...), "-c:a", "flac", s)...)
		}, 640, 360, "aac"},
		{"girado", "a.mp4", func(t *testing.T, dir, s string) {
			base := filepath.Join(dir, "base.mp4")
			correr(t, append(append(video("1280x720"), h264...), "-c:a", "aac", base)...)
			correr(t, "-display_rotation", "90", "-i", base, "-c", "copy", s)
		}, 406, 720, "aac"},
		{"color reservado", "a.mp4", func(t *testing.T, dir, s string) {
			base := filepath.Join(dir, "base.mp4")
			correr(t, append(append(video("1280x720"), h264...), "-c:a", "aac", base)...)
			correr(t, "-i", base, "-c", "copy", "-bsf:v", reservado, s)
		}, 720, 406, "aac"},
		{"color reservado y girado", "a.mp4", func(t *testing.T, dir, s string) {
			base := filepath.Join(dir, "base.mp4")
			correr(t, append(append(video("1280x720"), h264...), "-c:a", "aac", base)...)
			correr(t, "-display_rotation", "90", "-i", base, "-c", "copy", "-bsf:v", reservado, s)
		}, 406, 720, "aac"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			dir := t.TempDir()
			entrada := filepath.Join(dir, c.archivo)
			c.generar(t, dir, entrada)
			datos, err := os.ReadFile(entrada)
			if err != nil {
				t.Fatal(err)
			}
			d := &Descargador{FFmpeg: ffmpeg, Temp: dir}
			v, err := d.Archivo(context.Background(), datos, "prueba", nil)
			if err != nil {
				t.Fatalf("Archivo: %v", err)
			}
			if v.Ancho != c.ancho || v.Alto != c.alto {
				t.Errorf("medidas %dx%d; quiero %dx%d", v.Ancho, v.Alto, c.ancho, c.alto)
			}
			salida := filepath.Join(dir, "salida.mp4")
			if err := os.WriteFile(salida, v.MP4, 0o600); err != nil {
				t.Fatal(err)
			}
			info, err := d.probar(context.Background(), salida)
			if err != nil {
				t.Fatal(err)
			}
			if info.Codec != "h264" || info.PixFmt != "yuv420p" || info.Audio != c.audio {
				t.Errorf("salió %s/%s con audio %q", info.Codec, info.PixFmt, info.Audio)
			}
			if ok, _ := moovAlFrenteArchivo(salida); !ok {
				t.Error("el índice MP4 debe ir al frente")
			}
		})
	}
}

func TestArchivoSinVideo(t *testing.T) {
	ffmpeg := os.Getenv("FFMPEG_PRUEBA")
	if ffmpeg == "" {
		t.Skip("falta FFMPEG_PRUEBA")
	}
	d := &Descargador{FFmpeg: ffmpeg, Temp: t.TempDir()}
	if _, err := d.Archivo(context.Background(), []byte("no es un video"), "x", nil); err == nil ||
		err.Error() != "Ese archivo no tiene video o está dañado." {
		t.Errorf("error = %v", err)
	}
}
