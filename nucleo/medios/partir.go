package medios

import (
	"bytes"
	"context"
	"image"
	"image/draw"
	"image/png"
	"os"
)

// proporcionMinima es cuánto más largo que ancho (o al revés) tiene que ser una imagen para partirla.
const proporcionMinima = 1.2

// StickerPartido parte una imagen rectangular por la mitad de su lado largo y devuelve los dos
// stickers en orden de lectura: izquierda y derecha, o arriba y abajo.
func (h *Herramientas) StickerPartido(ctx context.Context, imagen []byte) ([][]byte, error) {
	t, err := h.nuevoTrabajo(imagen)
	if err != nil {
		return nil, err
	}
	defer t.borrar()
	// pasar por ffmpeg aplica la orientación del EXIF y admite cualquier formato
	salida := t.ruta("entera.png")
	_, stderr, err := h.correr(ctx, "-y", "-i", t.entrada, "-vf",
		"scale='min(2048,iw)':'min(2048,ih)':force_original_aspect_ratio=decrease,format=rgba",
		"-frames:v", "1", salida)
	if err != nil {
		return nil, fallo("ffmpeg no pudo leer la imagen", err, stderr)
	}
	datos, err := os.ReadFile(salida)
	if err != nil {
		return nil, err
	}
	entera, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	r := entera.Bounds()
	w, al := r.Dx(), r.Dy()
	var mitades []image.Rectangle
	switch {
	case float64(w) >= float64(al)*proporcionMinima:
		mitades = []image.Rectangle{image.Rect(0, 0, w/2, al), image.Rect(w/2, 0, w, al)}
	case float64(al) >= float64(w)*proporcionMinima:
		mitades = []image.Rectangle{image.Rect(0, 0, w, al/2), image.Rect(0, al/2, w, al)}
	default:
		return nil, usuario("*La imagen tiene que ser rectangular* para partirla en dos. Esta es casi cuadrada.")
	}
	var stickers [][]byte
	for _, m := range mitades {
		parte := image.NewRGBA(image.Rect(0, 0, m.Dx(), m.Dy()))
		draw.Draw(parte, parte.Bounds(), entera, r.Min.Add(m.Min), draw.Src)
		var b bytes.Buffer
		if err := png.Encode(&b, parte); err != nil {
			return nil, err
		}
		webp, err := h.StickerDeImagen(ctx, b.Bytes())
		if err != nil {
			return nil, err
		}
		stickers = append(stickers, webp)
	}
	return stickers, nil
}
