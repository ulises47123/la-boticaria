package bot

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// convGifFake agrega GifAMP4 al conversor falso: copia el GIF tal cual (no convierte).
type convGifFake struct {
	*convFake
}

func (c *convGifFake) GifAMP4(_ context.Context, origen, destino string) error {
	datos, err := os.ReadFile(origen)
	if err != nil {
		return err
	}
	return os.WriteFile(destino, datos, 0o600)
}

// Prueba de red (nekos.best): solo con NEKOS_PRUEBA=1. Baja un GIF de la categoría de "abrazar" y comprueba
// que llega dentro del plazo de 10 s.
func TestGifInteraccionDeNekos(t *testing.T) {
	if os.Getenv("NEKOS_PRUEBA") != "1" {
		t.Skip("prueba de red: definir NEKOS_PRUEBA=1")
	}
	g := &grabador{}
	b := nuevoBot(g, &convGifFake{convFake: &convFake{g: g}})
	inicio := time.Now()
	datos, ok := b.gifInteraccion(context.Background(), "abrazar", "abrazar")
	if !ok {
		t.Fatal("no se consiguió el GIF de nekos.best")
	}
	if !strings.HasPrefix(string(datos), "GIF8") {
		t.Errorf("el archivo no parece un GIF: %q", datos[:min(len(datos), 6)])
	}
	if d := time.Since(inicio); d > plazoGifInteraccion {
		t.Errorf("tardó %s, el plazo es %s", d, plazoGifInteraccion)
	}
}
