package medios

import (
	"bytes"
	"image/jpeg"
	"os"
	"strings"
	"testing"
)

func TestTarjetaPublicacion(t *testing.T) {
	h := &Herramientas{}
	if _, err := h.cargarFuente(); err != nil {
		t.Skip("no hay ninguna letra instalada")
	}
	corta, err := h.TarjetaPublicacion("Ana 🌎", "ana", "23/12/2026 17:15", "Hola 👋")
	if err != nil {
		t.Fatal(err)
	}
	larga, err := h.TarjetaPublicacion("Ana", "ana", "", "Año nuevo, ¿quién viene?\n\nhttps://ejemplo.com/"+strings.Repeat("x", 200)+"\n"+strings.Repeat("palabra ", 60))
	if err != nil {
		t.Fatal(err)
	}
	a, err := jpeg.DecodeConfig(bytes.NewReader(corta))
	if err != nil {
		t.Fatal(err)
	}
	b, err := jpeg.DecodeConfig(bytes.NewReader(larga))
	if err != nil {
		t.Fatal(err)
	}
	if a.Width != anchoTarjeta || b.Width != anchoTarjeta || b.Height <= a.Height {
		t.Errorf("medidas: %dx%d y %dx%d", a.Width, a.Height, b.Width, b.Height)
	}
	if ruta := os.Getenv("MUESTRA_TARJETA"); ruta != "" {
		_ = os.WriteFile(ruta, larga, 0o600)
	}
}
