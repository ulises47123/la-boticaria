package medios

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// GifAMP4 pasa un GIF de 700x300 a MP4 mudo de como mucho 480 px de lado, con dimensiones pares.
func TestGifAMP4(t *testing.T) {
	h := herramientas(t)
	gif := generar(t, h, "-f", "lavfi", "-i", "testsrc=duration=2:size=700x300:rate=10", "gif-entrada.gif")
	entrada := filepath.Join(t.TempDir(), "entrada.gif")
	if err := os.WriteFile(entrada, gif, 0o600); err != nil {
		t.Fatal(err)
	}
	salida := filepath.Join(t.TempDir(), "salida.mp4")
	if err := h.GifAMP4(context.Background(), entrada, salida); err != nil {
		t.Fatalf("GifAMP4: %v", err)
	}
	mp4, err := os.ReadFile(salida)
	if err != nil {
		t.Fatal(err)
	}
	ancho, alto, seg, err := h.Dimensiones(context.Background(), mp4)
	if err != nil {
		t.Fatalf("Dimensiones: %v", err)
	}
	if ancho != 480 || alto != 206 {
		t.Errorf("dimensiones %dx%d, quería 480x206", ancho, alto)
	}
	if ancho%2 != 0 || alto%2 != 0 {
		t.Errorf("dimensiones impares %dx%d", ancho, alto)
	}
	if seg <= 0 || seg > 15 {
		t.Errorf("duración %.2f s fuera de 0..15", seg)
	}
	if info, err := h.sondear(context.Background(), salida); err != nil {
		t.Fatalf("sondear: %v", err)
	} else if info.audio {
		t.Error("el GIF convertido no debería tener audio")
	}
}
