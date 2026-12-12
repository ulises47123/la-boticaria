package medios

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fallaFFmpeg es el error de un ffmpeg que terminó mal por el espacio de color (lo que pasa en el celular).
func fallaFFmpeg() error {
	return fallo("ffmpeg falso", &exec.ExitError{}, "[graph -1 input from stream 0:0] Invalid color space")
}

// intentoQue devuelve un intento falso que anota el nombre de cada entrada que recibe. Sale bien solo
// si la entrada se llama `buena`; con "" falla siempre.
func intentoQue(vistos *[]string, buena string) func(*trabajo) (string, error) {
	return func(tr *trabajo) (string, error) {
		*vistos = append(*vistos, filepath.Base(tr.entrada))
		if filepath.Base(tr.entrada) == buena {
			return "ok", nil
		}
		return "", fallaFFmpeg()
	}
}

// trabajoConVideo arma un trabajo cuya entrada es un video h264 con sonido.
func trabajoConVideo(t *testing.T, h *Herramientas) *trabajo {
	t.Helper()
	tr, err := h.nuevoTrabajo(videoConSonido(t, h))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tr.borrar)
	return tr
}

func TestReintentarConPlanes(t *testing.T) {
	h := herramientas(t)
	ctx := context.Background()
	const cartel = "cartel de prueba"
	casos := []struct {
		nombre string
		buena  string // entrada con la que el intento sale bien ("" = nunca)
		quiere string // entradas que se prueban, en orden
		cartel bool   // si se espera el cartel al usuario
	}{
		{"A falla y B funciona", "limpio.mp4", "entrada,limpio.mp4", false},
		{"A y B fallan, C funciona", "limpio2.mp4", "entrada,limpio.mp4,limpio2.mp4", false},
		{"los tres fallan", "", "entrada,limpio.mp4,limpio2.mp4", true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			tr := trabajoConVideo(t, h)
			var vistos []string
			res, err := reintentarConPlanes(ctx, h, tr, "prueba", cartel, intentoQue(&vistos, c.buena))
			if strings.Join(vistos, ",") != c.quiere {
				t.Fatalf("entradas probadas %q, se esperaba %q", strings.Join(vistos, ","), c.quiere)
			}
			if c.cartel {
				var eu *ErrorUsuario
				if !errors.As(err, &eu) || eu.Texto != cartel {
					t.Fatalf("se esperaba el cartel, llegó %v", err)
				}
				return
			}
			if err != nil || res != "ok" {
				t.Fatalf("resultado %q, err=%v", res, err)
			}
		})
	}
}

func TestReintentarConPlanesSaltaPlanBSinCabecera(t *testing.T) {
	h := herramientas(t)
	ctx := context.Background()
	tr, err := h.nuevoTrabajo(generar(t, h, "-f", "lavfi", "-i", "testsrc=duration=1:size=320x240:rate=25",
		"-an", "-c:v", "mpeg4", "mpeg4.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	defer tr.borrar()
	var vistos []string
	_, err = reintentarConPlanes(ctx, h, tr, "prueba", "cartel", intentoQue(&vistos, "limpio2.mp4"))
	if err != nil || strings.Join(vistos, ",") != "entrada,limpio2.mp4" {
		t.Fatalf("con mpeg4 el plan B no aplica: entradas %q, err=%v", strings.Join(vistos, ","), err)
	}
}

func TestReintentarConPlanesNoReintentaErroresDelUsuario(t *testing.T) {
	h := herramientas(t)
	tr := trabajoConVideo(t, h)
	const texto = "El video es demasiado pesado para un sticker, probá con uno más corto."
	llamadas := 0
	_, err := reintentarConPlanes(context.Background(), h, tr, "prueba", "cartel", func(*trabajo) (string, error) {
		llamadas++
		return "", usuario(texto)
	})
	var eu *ErrorUsuario
	if llamadas != 1 || !errors.As(err, &eu) || eu.Texto != texto {
		t.Fatalf("llamadas=%d, err=%v: se esperaba un solo intento y el error del usuario", llamadas, err)
	}
}

func TestReintentarConPlanesNoReintentaSinFFmpeg(t *testing.T) {
	h := herramientas(t)
	tr := trabajoConVideo(t, h)
	llamadas := 0
	_, err := reintentarConPlanes(context.Background(), h, tr, "prueba", "cartel", func(*trabajo) (string, error) {
		llamadas++
		return "", errors.New("no se pudo ejecutar ffmpeg: no existe")
	})
	if llamadas != 1 || err == nil {
		t.Fatalf("llamadas=%d, err=%v: si ffmpeg no arranca no se reintenta", llamadas, err)
	}
}

func TestReintentarConPlanesContextoCancelado(t *testing.T) {
	h := herramientas(t)
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	tr := trabajoConVideo(t, h)
	llamadas := 0
	_, err := reintentarConPlanes(ctx, h, tr, "prueba", "cartel", func(*trabajo) (string, error) {
		llamadas++
		return "", fallaFFmpeg()
	})
	var eu *ErrorUsuario
	if llamadas != 1 || err == nil || errors.As(err, &eu) {
		t.Fatalf("llamadas=%d, err=%v: con el contexto cancelado no se reintenta ni sale el cartel", llamadas, err)
	}
}

// TestRepararCabeceraDejaBT709 aplica el plan B a un h264 sin cabecera de color y comprueba que el archivo
// nuevo quedó en bt709, que el original sigue en la carpeta del trabajo y que los dos stickers salen como
// webp válidos. (El "reserved" de WhatsApp no se puede reproducir con el ffmpeg de la PC: h264_metadata
// descarta matrix_coefficients=3; eso solo se verifica en el celular.)
func TestRepararCabeceraDejaBT709(t *testing.T) {
	h := herramientas(t)
	ctx := context.Background()
	datos := generar(t, h, "-f", "lavfi", "-i", "testsrc=duration=2:size=320x240:rate=30",
		"-f", "lavfi", "-i", "sine=duration=2", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac",
		"-shortest", "base.mp4")
	tr, err := h.nuevoTrabajo(datos)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.borrar()
	if _, stderr, _ := h.correr(ctx, "-hide_banner", "-i", tr.entrada); strings.Contains(stderr, "bt709") {
		t.Fatalf("el video de prueba ya viene en bt709, la prueba no sirve:\n%s", stderr)
	}
	if info, err := h.sondear(ctx, tr.entrada); err != nil || info.codec != "h264" {
		t.Fatalf("códec %q (err=%v), se esperaba h264", info.codec, err)
	}

	codec, aplicado, err := h.repararCabecera(ctx, tr)
	if err != nil || !aplicado || codec != "h264" {
		t.Fatalf("plan B: codec=%q aplicado=%v err=%v", codec, aplicado, err)
	}
	if filepath.Base(tr.entrada) != "limpio.mp4" {
		t.Fatalf("la entrada apunta a %q, se esperaba limpio.mp4", filepath.Base(tr.entrada))
	}
	if _, stderr, _ := h.correr(ctx, "-hide_banner", "-i", tr.entrada); !strings.Contains(stderr, "bt709") ||
		strings.Contains(stderr, "reserved") {
		t.Fatalf("el archivo del plan B no quedó en bt709:\n%s", stderr)
	}
	if _, err := os.Stat(filepath.Join(tr.dir, "entrada")); err != nil {
		t.Fatalf("el original no quedó en la carpeta del trabajo: %v", err)
	}

	animado, err := h.StickerAnimado(ctx, datos, 0)
	if err != nil {
		t.Fatalf("StickerAnimado con cabecera reserved: %v", err)
	}
	if ancho, alto := dimensionesWebp(t, animado); ancho != 512 || alto != 512 {
		t.Fatalf("sticker animado %dx%d, se esperaba 512x512", ancho, alto)
	}
	webpSonido, ogg, err := h.StickerConSonido(ctx, datos)
	if err != nil {
		t.Fatalf("StickerConSonido con cabecera reserved: %v", err)
	}
	if ancho, alto := dimensionesWebp(t, webpSonido); ancho != 512 || alto != 512 || len(ogg) == 0 {
		t.Fatalf("sticker con sonido %dx%d, audio %d bytes", ancho, alto, len(ogg))
	}
}
