package medios

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

const (
	anchoTarjeta    = 1080
	margenTarjeta   = 64
	letrasTarjeta   = 1500 // caracteres máximos del texto de la publicación
	calidadTarjeta  = 92
	pieTarjeta      = "Imagen armada por el bot con los datos de X"
	espacioTarjeta  = 36
	textoTarjetaMax = 44.0
)

// TarjetaPublicacion dibuja una publicación de X (nombre, @usuario, texto y fecha) en un JPEG de 1080 de ancho.
func (h *Herramientas) TarjetaPublicacion(nombre, usuarioX, fecha, texto string) ([]byte, error) {
	f, err := h.cargarFuente()
	if err != nil {
		return nil, err
	}
	if r := []rune(strings.TrimSpace(texto)); len(r) > letrasTarjeta {
		texto = string(r[:letrasTarjeta]) + "…"
	}
	negro, gris := color.RGBA{15, 20, 25, 255}, color.RGBA{83, 100, 113, 255}
	bloques := []struct {
		texto  string
		tamano float64
		color  color.Color
		aire   int // espacio debajo del bloque
	}{
		{nombre, 46, negro, 4},
		{"@" + usuarioX, 34, gris, espacioTarjeta},
		{texto, textoTarjetaMax, negro, espacioTarjeta},
		{fecha, 30, gris, 4},
		{pieTarjeta, 26, gris, 0},
	}
	type renglon struct {
		texto string
		cara  font.Face
		color color.Color
		base  int
	}
	var lineas []renglon
	y := margenTarjeta
	for _, b := range bloques {
		limpio := strings.TrimSpace(soloDibujables(f, b.texto))
		if limpio == "" {
			continue
		}
		c, err := cara(f, b.tamano)
		if err != nil {
			return nil, err
		}
		const ancho = anchoTarjeta - 2*margenTarjeta
		partes, _ := renglones(c, partirPalabras(c, limpio, ancho), ancho)
		alto := int(b.tamano * 1.32)
		for _, l := range partes {
			lineas = append(lineas, renglon{l, c, b.color, y + int(b.tamano)})
			y += alto
		}
		y += b.aire
	}
	lienzo := image.NewRGBA(image.Rect(0, 0, anchoTarjeta, y+margenTarjeta))
	draw.Draw(lienzo, lienzo.Bounds(), image.White, image.Point{}, draw.Src)
	for _, l := range lineas {
		d := &font.Drawer{Dst: lienzo, Src: image.NewUniform(l.color), Face: l.cara, Dot: fixed.P(margenTarjeta, l.base)}
		d.DrawString(l.texto)
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, lienzo, &jpeg.Options{Quality: calidadTarjeta}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// soloDibujables quita los caracteres que la letra no tiene (sobre todo emojis), que saldrían como cuadraditos.
func soloDibujables(f *opentype.Font, s string) string {
	var buf sfnt.Buffer
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == ' ' {
			return r
		}
		if i, err := f.GlyphIndex(&buf, r); err != nil || i == 0 {
			return -1
		}
		return r
	}, strings.ReplaceAll(s, "\t", " "))
}

// partirPalabras corta las palabras que no entran en el ancho (enlaces largos), para que renglones las acepte.
func partirPalabras(c font.Face, s string, ancho float64) string {
	var out strings.Builder
	palabra := ""
	for _, r := range s {
		if r == ' ' || r == '\n' {
			palabra = ""
		} else if palabra != "" && medir(c, palabra+string(r)) > ancho {
			out.WriteByte(' ')
			palabra = string(r)
		} else {
			palabra += string(r)
		}
		out.WriteRune(r)
	}
	return out.String()
}
