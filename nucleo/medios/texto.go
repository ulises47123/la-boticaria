package medios

import (
	"bytes"
	"context"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"regexp"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// fuentesPorDefecto son las letras que prueba capa\sharp\index.js, en su orden.
var fuentesPorDefecto = []string{
	"C:/Windows/Fonts/arialbd.ttf",
	"/system/fonts/Roboto-Bold.ttf",
	"/system/fonts/SourceSansPro-Bold.ttf",
	"/system/fonts/NotoSans-Bold.ttf",
	"/system/fonts/NotoSerif-Bold.ttf",
	"/system/fonts/Roboto-Regular.ttf",
	"/system/fonts/DroidSans-Bold.ttf",
	"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
}

const (
	interlinea = 1.18 // alto de renglón como múltiplo del tamaño de letra
	radioBorde = 4    // cuánto se engorda la silueta de las letras para el borde negro
)

var reEspacios = regexp.MustCompile(`[ \t]+`)

// StickerDeTexto hace un sticker con el texto en letras blancas con borde negro, lo más grande que
// entre en 484x484. Recorta el texto a 300 caracteres.
func (h *Herramientas) StickerDeTexto(ctx context.Context, texto string) ([]byte, error) {
	limpio := limpiarTexto(texto)
	if limpio == "" {
		return nil, usuario("No hay texto para poner en el sticker.")
	}
	fuente, err := h.cargarFuente()
	if err != nil {
		return nil, err
	}
	capa, err := dibujarTexto(fuente, limpio)
	if err != nil {
		return nil, err
	}
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, capa); err != nil {
		return nil, err
	}
	t, err := h.nuevoTrabajo(pngBytes.Bytes())
	if err != nil {
		return nil, err
	}
	defer t.borrar()
	salida := t.ruta("texto.webp")
	_, stderr, err := h.correr(ctx, "-y", "-i", t.entrada, "-frames:v", "1",
		"-c:v", "libwebp", "-q:v", "90", salida)
	if err != nil {
		return nil, fallo("ffmpeg no pudo armar el sticker de texto", err, stderr)
	}
	webp, err := os.ReadFile(salida)
	if err != nil {
		return nil, err
	}
	return h.conMetadatos(webp, "")
}

// limpiarTexto colapsa espacios y tabs, quita los bordes y deja como máximo letrasMax caracteres.
func limpiarTexto(s string) string {
	s = strings.TrimSpace(reEspacios.ReplaceAllString(s, " "))
	if r := []rune(s); len(r) > letrasMax {
		s = string(r[:letrasMax])
	}
	return s
}

// cargarFuente abre la primera letra de la lista que se pueda leer.
func (h *Herramientas) cargarFuente() (*opentype.Font, error) {
	rutas := append([]string{h.Fuente}, fuentesPorDefecto...)
	for _, ruta := range rutas {
		if ruta == "" {
			continue
		}
		datos, err := os.ReadFile(ruta)
		if err != nil {
			continue
		}
		f, err := opentype.Parse(datos)
		if err != nil {
			continue
		}
		return f, nil
	}
	return nil, usuario("En este teléfono no encontré una letra para escribir el sticker de texto.")
}

// cara devuelve la letra en un tamaño dado en píxeles, sin hinting (como opentype.js).
func cara(f *opentype.Font, tamano float64) (font.Face, error) {
	return opentype.NewFace(f, &opentype.FaceOptions{Size: tamano, DPI: 72, Hinting: font.HintingNone})
}

// medir devuelve el ancho en píxeles de un texto dibujado con la cara dada.
func medir(c font.Face, s string) float64 {
	return float64(font.MeasureString(c, s)) / 64
}

// renglones parte el texto en renglones que entren en el ancho, sin cortar palabras.
// ok es false si una palabra sola no entra.
func renglones(c font.Face, texto string, ancho float64) (lineas []string, ok bool) {
	for _, parrafo := range strings.Split(texto, "\n") {
		actual := ""
		for _, palabra := range strings.Split(parrafo, " ") {
			if palabra == "" {
				continue
			}
			if medir(c, palabra) > ancho {
				return nil, false
			}
			prueba := palabra
			if actual != "" {
				prueba = actual + " " + palabra
			}
			if medir(c, prueba) <= ancho {
				actual = prueba
			} else {
				lineas = append(lineas, actual)
				actual = palabra
			}
		}
		lineas = append(lineas, actual)
	}
	return lineas, true
}

// altoBloque es el alto que ocupan n renglones de un tamaño dado (como en capa\sharp\index.js).
func altoBloque(n int, tamano float64) int {
	return int(math.Ceil(float64(n) * tamano * interlinea))
}

// elegirTamano busca, por bisección entre 6 y 484 px, la letra más grande que entre en la caja.
func elegirTamano(f *opentype.Font, texto string, caja float64) (tamano int, lineas []string, err error) {
	menor, mayor := 6, max(8, int(caja))
	encontrado := false
	for menor <= mayor {
		t := (menor + mayor) / 2
		c, err := cara(f, float64(t))
		if err != nil {
			return 0, nil, err
		}
		ls, ok := renglones(c, texto, caja)
		if ok && altoBloque(len(ls), float64(t)) <= int(caja) {
			tamano, lineas, encontrado = t, ls, true
			menor = t + 1
		} else {
			mayor = t - 1
		}
	}
	if encontrado {
		return tamano, lineas, nil
	}
	c, err := cara(f, 6)
	if err != nil {
		return 0, nil, err
	}
	ls, _ := renglones(c, texto, 1e9) // sin ajuste: no hay forma de que una palabra no entre
	return 6, ls, nil
}

// dibujarTexto dibuja el texto en blanco con borde negro sobre un cuadro transparente de 512x512.
// El texto va centrado en su caja, con un margen de 14 px a cada lado, igual que en sticker.js.
func dibujarTexto(f *opentype.Font, texto string) (*image.RGBA, error) {
	texto = strings.TrimSpace(strings.ReplaceAll(texto, "\r", ""))
	caja := float64(lado - 2*margen)
	tamano, lineas, err := elegirTamano(f, texto, caja)
	if err != nil {
		return nil, err
	}
	c, err := cara(f, float64(tamano))
	if err != nil {
		return nil, err
	}
	anchos := make([]float64, len(lineas))
	anchoTotal := 0.0
	for i, l := range lineas {
		anchos[i] = medir(c, l)
		anchoTotal = math.Max(anchoTotal, anchos[i])
	}
	anchoTotal = math.Ceil(anchoTotal)
	altoTotal := altoBloque(len(lineas), float64(tamano))
	renglon := float64(tamano) * interlinea
	metricas := c.Metrics()
	subida := math.Abs(float64(metricas.Ascent) / 64)
	bajada := math.Abs(float64(metricas.Descent) / 64)

	// el bloque con su margen se centra en el cuadro de 512x512, como hace `centrado` en sticker.js
	w := int(anchoTotal) + 2*margen
	hh := altoTotal + 2*margen
	ox := int(math.Floor(float64(lado-w)/2)) + margen
	oy := int(math.Floor(float64(lado-hh)/2)) + margen

	letras := image.NewRGBA(image.Rect(0, 0, lado, lado))
	for i, l := range lineas {
		x := (anchoTotal - anchos[i]) / 2 // centrado dentro del bloque
		y := float64(i)*renglon + (renglon-(subida+bajada))/2 + subida
		d := &font.Drawer{
			Dst:  letras,
			Src:  image.White,
			Face: c,
			Dot: fixed.Point26_6{
				X: fixed.Int26_6(math.Round((float64(ox) + x) * 64)),
				Y: fixed.Int26_6(math.Round((float64(oy) + y) * 64)),
			},
		}
		d.DrawString(l)
	}

	// el borde es la silueta de las letras engordada unos píxeles, pintada de negro debajo de ellas
	mascara := make([]bool, lado*lado)
	for i := range mascara {
		mascara[i] = letras.Pix[i*4+3] > 0
	}
	salida := image.NewRGBA(image.Rect(0, 0, lado, lado))
	for i, on := range dilatar(mascara, lado, radioBorde) {
		if on {
			salida.Pix[i*4+3] = 255 // negro opaco: R, G y B quedan en 0
		}
	}
	draw.Draw(salida, salida.Bounds(), letras, image.Point{}, draw.Over)
	return salida, nil
}

// dilatar agranda una máscara cuadrada de n x n en r píxeles en cada dirección (máximo por ventana,
// en dos pasadas: horizontal y vertical).
func dilatar(m []bool, n, r int) []bool {
	horizontal := make([]bool, len(m))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			for dx := -r; dx <= r; dx++ {
				xx := x + dx
				if xx >= 0 && xx < n && m[y*n+xx] {
					horizontal[y*n+x] = true
					break
				}
			}
		}
	}
	salida := make([]bool, len(m))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			for dy := -r; dy <= r; dy++ {
				yy := y + dy
				if yy >= 0 && yy < n && horizontal[yy*n+x] {
					salida[y*n+x] = true
					break
				}
			}
		}
	}
	return salida
}
