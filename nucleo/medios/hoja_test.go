package medios

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
)

func herramientasHoja(t *testing.T) *Herramientas {
	t.Helper()
	h := &Herramientas{FFmpeg: "ffmpeg", Temp: t.TempDir()}
	if _, err := h.cargarFuente(); err != nil {
		t.Skip("sin letra en este equipo")
	}
	return h
}

func TestPaginasHoja(t *testing.T) {
	h := herramientasHoja(t)
	f, _ := h.cargarFuente()
	for _, c := range []struct {
		nombre, texto string
		paginas       int
	}{
		{"corto", "hola mundo", 1},
		{"largo", strings.Repeat("una frase cualquiera para llenar la hoja ", 7), 2},
	} {
		tamano, p, err := paginasHoja(f, c.texto)
		if err != nil || len(p) != c.paginas || tamano < hojaLetraMin {
			t.Errorf("%s: %d páginas, letra %d, %v", c.nombre, len(p), tamano, err)
		}
		for _, lineas := range p {
			if len(lineas) == 0 || len(lineas) > renglonesPorHoja(tamano) {
				t.Errorf("%s: %d renglones con letra %d", c.nombre, len(lineas), tamano)
			}
		}
	}
	for _, texto := range []string{strings.Repeat("demasiado texto ", 60), strings.Repeat("a", 80), strings.Repeat("x ", 2000)} {
		if _, _, err := paginasHoja(f, texto); err == nil || !strings.Contains(err.Error(), "demasiado texto") {
			t.Errorf("se esperaba rechazo, vino %v", err)
		}
	}
}

func TestStickerHojaDosStickers(t *testing.T) {
	h := herramientasHoja(t)
	partes, err := h.StickerHoja(context.Background(), strings.Repeat("una frase cualquiera para llenar la hoja ", 7))
	if err != nil || len(partes) != 2 {
		t.Fatalf("%d %v", len(partes), err)
	}
}

// pngDosColores: la primera mitad (a lo largo del lado mayor) roja y la otra azul.
func pngDosColores(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.RGBA{255, 0, 0, 255}
			if (w >= h && x >= w/2) || (h > w && y >= h/2) {
				c = color.RGBA{0, 0, 255, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

func TestStickerPartido(t *testing.T) {
	h := &Herramientas{FFmpeg: "ffmpeg", Temp: t.TempDir()}
	ctx := context.Background()
	for _, m := range [][2]int{{800, 400}, {300, 900}} {
		partes, err := h.StickerPartido(ctx, pngDosColores(m[0], m[1]))
		if err != nil || len(partes) != 2 {
			t.Fatalf("%v: %d %v", m, len(partes), err)
		}
		for i, p := range partes {
			datos, _, err := h.StickerAImagen(ctx, p)
			if err != nil {
				t.Fatal(err)
			}
			img, _ := png.Decode(bytes.NewReader(datos))
			r, _, b, _ := img.At(256, 256).RGBA()
			if roja := r > b; roja != (i == 0) {
				t.Errorf("%v: la parte %d salió en el orden equivocado", m, i+1)
			}
		}
	}
	if _, err := h.StickerPartido(ctx, pngDosColores(500, 480)); err == nil {
		t.Error("una imagen casi cuadrada se tiene que rechazar")
	}
}

// Para mirar las hojas a ojo: MUESTRAS=/carpeta go test -run Muestras ./medios
func TestMuestrasHoja(t *testing.T) {
	dir := os.Getenv("MUESTRAS")
	if dir == "" {
		t.Skip("sin MUESTRAS")
	}
	h := herramientasHoja(t)
	f, _ := h.cargarFuente()
	n := 0
	for _, texto := range []string{"Feliz cumple, Julián!", "Lista para mañana: comprar pan, leche y yerba. " +
		"Pasar por la farmacia antes de las ocho y avisarle a mamá que llegamos tarde porque el colectivo no viene nunca. " +
		"Y no te olvides de sacar la basura, que ayer quedó toda la noche en la cocina."} {
		tamano, p, err := paginasHoja(f, texto)
		if err != nil {
			t.Fatal(err)
		}
		hojas, err := dibujarHojas(f, tamano, p)
		if err != nil {
			t.Fatal(err)
		}
		for _, img := range hojas {
			n++
			var b bytes.Buffer
			png.Encode(&b, img)
			os.WriteFile(dir+"/hoja"+string(rune('0'+n))+".png", b.Bytes(), 0o644)
		}
	}
}
