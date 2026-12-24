package medios

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Medidas de la hoja de carpeta (cada sticker es de lado x lado).
const (
	hojaMargenRojo = 66  // x de la línea roja del margen
	hojaTextoX     = 80  // donde empieza cada renglón
	hojaAnchoTexto = 412 // ancho disponible para escribir
	hojaArriba     = 36
	hojaAltoTexto  = 444

	// Tamaños de letra: por debajo del mínimo no se lee en el celular.
	hojaLetraMax     = 76
	hojaLetraUna     = 44 // hasta acá se intenta en un solo sticker
	hojaLetraMaxDos  = 60
	hojaLetraMin     = 34
	hojaRunasMaximas = 1500 // más que esto no entra ni en dos: se rechaza sin probar
)

const textoDemasiadoLargo = "*Es demasiado texto:* no se leería ni en dos stickers. Mandalo más corto."

// paginasHoja elige el tamaño de letra y reparte los renglones en una o dos páginas.
func paginasHoja(f *opentype.Font, texto string) (tamano int, paginas [][]string, err error) {
	if len([]rune(texto)) > hojaRunasMaximas {
		return 0, nil, usuario(textoDemasiadoLargo)
	}
	probar := func(desde, hasta, hojas int) (int, []string, error) {
		for t := desde; t >= hasta; t-- {
			c, err := cara(f, float64(t))
			if err != nil {
				return 0, nil, err
			}
			ls, ok := renglones(c, texto, hojaAnchoTexto)
			if ok && len(ls) <= hojas*renglonesPorHoja(t) {
				return t, ls, nil
			}
		}
		return 0, nil, nil
	}
	t, ls, err := probar(hojaLetraMax, hojaLetraUna, 1)
	if err != nil {
		return 0, nil, err
	}
	if t == 0 {
		if t, ls, err = probar(hojaLetraMaxDos, hojaLetraMin, 2); err != nil {
			return 0, nil, err
		}
	}
	if t == 0 {
		return 0, nil, usuario(textoDemasiadoLargo)
	}
	if len(ls) <= renglonesPorHoja(t) {
		return t, [][]string{ls}, nil
	}
	mitad := (len(ls) + 1) / 2
	return t, [][]string{ls[:mitad], ls[mitad:]}, nil
}

func renglonesPorHoja(tamano int) int {
	return int(hojaAltoTexto / (float64(tamano) * interlinea))
}

// StickerHoja escribe el texto en una hoja de carpeta arrugada. Devuelve un sticker, o dos si el
// texto es largo (una hoja alta cortada por la mitad, entre renglones). Si no se leería, error.
func (h *Herramientas) StickerHoja(ctx context.Context, texto string) ([][]byte, error) {
	texto = strings.ReplaceAll(texto, "\r", "")
	texto = strings.TrimSpace(reEspacios.ReplaceAllString(texto, " "))
	if texto == "" {
		return nil, usuario("No hay texto para poner en la hoja.")
	}
	fuente, err := h.cargarFuente()
	if err != nil {
		return nil, err
	}
	tamano, paginas, err := paginasHoja(fuente, texto)
	if err != nil {
		return nil, err
	}
	hojas, err := dibujarHojas(fuente, tamano, paginas)
	if err != nil {
		return nil, err
	}
	var salida [][]byte
	for _, img := range hojas {
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			return nil, err
		}
		webp, err := h.StickerDeImagen(ctx, b.Bytes())
		if err != nil {
			return nil, err
		}
		salida = append(salida, webp)
	}
	return salida, nil
}

// dibujarHojas pinta una hoja alta (una o dos páginas) y la corta en cuadros de lado x lado.
func dibujarHojas(f *opentype.Font, tamano int, paginas [][]string) ([]*image.RGBA, error) {
	alto := lado * len(paginas)
	hoja := papelArrugado(lado, alto)
	c, err := cara(f, float64(tamano))
	if err != nil {
		return nil, err
	}
	paso := float64(tamano) * interlinea
	tinta := image.NewUniform(color.RGBA{24, 32, 84, 255})
	for p, lineas := range paginas {
		base := float64(p*lado + hojaArriba)
		// los renglones de la hoja quedan justo debajo de cada línea de texto
		for i := 1; i <= renglonesPorHoja(tamano); i++ {
			y := int(base + float64(i)*paso - paso*0.12)
			mezclarFranja(hoja, 0, y, lado, y+2, color.RGBA{96, 140, 200, 255}, 0.55)
		}
		for i, l := range lineas {
			d := &font.Drawer{Dst: hoja, Src: tinta, Face: c, Dot: fixed.P(
				hojaTextoX, int(math.Round(base+float64(i)*paso+float64(tamano)*0.92)))}
			d.DrawString(l)
		}
	}
	mezclarFranja(hoja, hojaMargenRojo, 0, hojaMargenRojo+2, alto, color.RGBA{214, 70, 70, 255}, 0.8)

	var cortes []*image.RGBA
	for p := range paginas {
		corte := image.NewRGBA(image.Rect(0, 0, lado, lado))
		copy(corte.Pix, hoja.Pix[p*lado*hoja.Stride:(p+1)*lado*hoja.Stride])
		cortes = append(cortes, corte)
	}
	return cortes, nil
}

// mezclarFranja pinta un rectángulo con transparencia sobre la hoja (respeta los agujeros).
func mezclarFranja(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA, a float64) {
	r := image.Rect(x0, y0, x1, y1).Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			i := img.PixOffset(x, y)
			if img.Pix[i+3] == 0 {
				continue
			}
			for k, v := range []uint8{c.R, c.G, c.B} {
				img.Pix[i+k] = uint8(float64(img.Pix[i+k])*(1-a) + float64(v)*a)
			}
		}
	}
}

// papelArrugado genera la hoja: facetas con distinta luz separadas por pliegues, y los agujeros de
// carpeta a la izquierda. Usa una semilla fija, así la hoja sale siempre igual.
func papelArrugado(ancho, alto int) *image.RGBA {
	azar := rand.New(rand.NewPCG(7, 11))
	type faceta struct{ x, y, dx, dy, luz float64 }
	facetas := make([]faceta, 22*alto/lado)
	for i := range facetas {
		facetas[i] = faceta{
			x: azar.Float64() * float64(ancho), y: azar.Float64() * float64(alto),
			dx: azar.Float64()*0.14 - 0.07, dy: azar.Float64()*0.14 - 0.07,
			luz: azar.Float64()*14 - 7,
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			d1, d2 := math.MaxFloat64, math.MaxFloat64
			var f faceta
			for _, o := range facetas {
				d := math.Hypot(float64(x)-o.x, float64(y)-o.y)
				if d < d1 {
					d1, d2, f = d, d1, o
				} else if d < d2 {
					d2 = d
				}
			}
			luz := f.luz + (float64(x)-f.x)*f.dx + (float64(y)-f.y)*f.dy
			if pliegue := d2 - d1; pliegue < 4 {
				luz -= (4 - pliegue) * 3
			}
			luz += azar.Float64()*5 - 2.5 // grano del papel
			gris := func(base float64) uint8 { return uint8(math.Max(0, math.Min(255, base+luz))) }
			img.SetRGBA(x, y, color.RGBA{gris(238), gris(236), gris(228), 255})
		}
	}
	for y := lado / 6; y < alto; y += lado / 3 {
		for dy := -12; dy <= 12; dy++ {
			for dx := -12; dx <= 12; dx++ {
				if dx*dx+dy*dy <= 144 {
					img.SetRGBA(30+dx, y+dy, color.RGBA{})
				}
			}
		}
	}
	return img
}
