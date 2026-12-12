package descargas

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pngDe codifica una imagen de prueba como PNG.
func pngDe(t *testing.T, m image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// chunkPNG arma un chunk PNG (el CRC no se revisa, va en cero).
func chunkPNG(tipo string, datos []byte) []byte {
	var b bytes.Buffer
	binary.Write(&b, binary.BigEndian, uint32(len(datos)))
	b.WriteString(tipo)
	b.Write(datos)
	b.Write([]byte{0, 0, 0, 0})
	return b.Bytes()
}

// chunkWebP arma un chunk RIFF de WebP con relleno a par.
func chunkWebP(tipo string, carga []byte) []byte {
	var b bytes.Buffer
	b.WriteString(tipo)
	binary.Write(&b, binary.LittleEndian, uint32(len(carga)))
	b.Write(carga)
	if len(carga)%2 == 1 {
		b.WriteByte(0)
	}
	return b.Bytes()
}

// riffWebP junta los chunks en un archivo WebP.
func riffWebP(chunks ...[]byte) []byte {
	var cuerpo bytes.Buffer
	cuerpo.WriteString("WEBP")
	for _, c := range chunks {
		cuerpo.Write(c)
	}
	var b bytes.Buffer
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(cuerpo.Len()))
	b.Write(cuerpo.Bytes())
	return b.Bytes()
}

func le24b(v int) []byte {
	return []byte{byte(v), byte(v >> 8), byte(v >> 16)}
}

func TestAnalizarPNG(t *testing.T) {
	opaca := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	for i := range opaca.Pix {
		opaca.Pix[i] = 255
	}
	conAlfa := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	conAlfa.SetNRGBA(1, 1, color.NRGBA{R: 1, G: 2, B: 3, A: 0})

	casos := []struct {
		nombre string
		datos  []byte
		alfa   bool
	}{
		{"opaca", pngDe(t, opaca), false},
		{"con canal alfa", pngDe(t, conAlfa), true},
	}
	// gris con chunk tRNS: la transparencia va en tRNS, no en el tipo de color
	gris := append([]byte{}, []byte("\x89PNG\r\n\x1a\n")...)
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 2)
	binary.BigEndian.PutUint32(ihdr[4:8], 2)
	ihdr[8], ihdr[9] = 8, 0 // 8 bits, gris
	gris = append(gris, chunkPNG("IHDR", ihdr)...)
	gris = append(gris, chunkPNG("tRNS", []byte{0, 0})...)
	gris = append(gris, chunkPNG("IDAT", nil)...)
	casos = append(casos, struct {
		nombre string
		datos  []byte
		alfa   bool
	}{"gris con tRNS", gris, true})

	for _, c := range casos {
		info, err := analizarImagen(c.datos)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		if info.Alfa != c.alfa {
			t.Errorf("%s: alfa = %v, se esperaba %v", c.nombre, info.Alfa, c.alfa)
		}
		if info.Mimetype != "image/png" || info.Animada {
			t.Errorf("%s: %+v", c.nombre, info)
		}
		if info.Ancho == 0 || info.Alto == 0 {
			t.Errorf("%s: sin dimensiones: %+v", c.nombre, info)
		}
	}
}

func TestAnalizarWebP(t *testing.T) {
	// VP8L (lossless): ancho-1 en 14 bits, alto-1 en 14 bits, bit 28 = alfa
	vp8l := func(ancho, alto int, alfa bool) []byte {
		v := uint32(ancho-1) | uint32(alto-1)<<14
		if alfa {
			v |= 1 << 28
		}
		carga := []byte{0x2f, 0, 0, 0, 0}
		binary.LittleEndian.PutUint32(carga[1:5], v)
		return carga
	}
	sinAlfa := riffWebP(chunkWebP("VP8L", vp8l(4, 3, false)))
	conAlfa := riffWebP(chunkWebP("VP8L", vp8l(4, 3, true)))
	info, err := analizarImagen(sinAlfa)
	if err != nil || info.Alfa || info.Ancho != 4 || info.Alto != 3 || info.Mimetype != "image/webp" {
		t.Errorf("VP8L sin alfa: %+v, %v", info, err)
	}
	info, err = analizarImagen(conAlfa)
	if err != nil || !info.Alfa {
		t.Errorf("VP8L con alfa: %+v, %v", info, err)
	}

	// VP8X: byte 0 con bandera de alfa (0x10) y de animación (0x02); lienzo ancho-1 y alto-1 en 24 bits
	vp8x := func(bandera byte, ancho, alto int) []byte {
		carga := []byte{bandera, 0, 0, 0}
		carga = append(carga, le24b(ancho-1)...)
		return append(carga, le24b(alto-1)...)
	}
	info, _ = analizarImagen(riffWebP(chunkWebP("VP8X", vp8x(0x10, 300, 200))))
	if !info.Alfa || info.Animada || info.Ancho != 300 || info.Alto != 200 {
		t.Errorf("VP8X con alfa: %+v", info)
	}
	info, _ = analizarImagen(riffWebP(chunkWebP("VP8X", vp8x(0x02, 64, 64)), chunkWebP("ANMF", make([]byte, 16))))
	if !info.Animada || info.Alfa {
		t.Errorf("VP8X animado: %+v", info)
	}

	// VP8 con lossy: sin alfa; dimensiones en los bytes 6 a 9 del chunk
	vp8 := []byte{0, 0, 0, 0x9d, 0x01, 0x2a, 0, 0, 0, 0}
	binary.LittleEndian.PutUint16(vp8[6:8], 640)
	binary.LittleEndian.PutUint16(vp8[8:10], 480)
	info, err = analizarImagen(riffWebP(chunkWebP("VP8 ", vp8)))
	if err != nil || info.Alfa || info.Ancho != 640 || info.Alto != 480 {
		t.Errorf("VP8 lossy: %+v, %v", info, err)
	}
}

func TestAnalizarGIF(t *testing.T) {
	cuadro := image.NewPaletted(image.Rect(0, 0, 3, 3), color.Palette{color.Black, color.White})
	var una bytes.Buffer
	if err := gif.Encode(&una, cuadro, nil); err != nil {
		t.Fatal(err)
	}
	info, err := analizarImagen(una.Bytes())
	if err != nil || info.Animada || info.Alfa || info.Mimetype != "image/gif" {
		t.Errorf("GIF de un cuadro debe ser foto: %+v, %v", info, err)
	}

	// con transparencia y un solo cuadro sigue siendo foto
	transparente := image.NewPaletted(image.Rect(0, 0, 3, 3), color.Palette{color.Transparent, color.Black})
	var conTransp bytes.Buffer
	if err := gif.Encode(&conTransp, transparente, &gif.Options{}); err != nil {
		t.Fatal(err)
	}
	info, _ = analizarImagen(conTransp.Bytes())
	if info.Animada || info.Alfa {
		t.Errorf("GIF transparente de un cuadro no es sticker: %+v", info)
	}

	animado := &gif.GIF{Image: []*image.Paletted{cuadro, cuadro}, Delay: []int{10, 10}}
	var dos bytes.Buffer
	if err := gif.EncodeAll(&dos, animado); err != nil {
		t.Fatal(err)
	}
	info, err = analizarImagen(dos.Bytes())
	if err != nil || !info.Animada {
		t.Errorf("GIF de dos cuadros debe ser animado: %+v, %v", info, err)
	}
	if contarCuadrosGIF(dos.Bytes()) != 2 {
		t.Errorf("contarCuadrosGIF = %d, se esperaban 2", contarCuadrosGIF(dos.Bytes()))
	}
}

func TestAnalizarJPEGYBasura(t *testing.T) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 5, 7)), nil); err != nil {
		t.Fatal(err)
	}
	info, err := analizarImagen(b.Bytes())
	if err != nil || info.Mimetype != "image/jpeg" || info.Ancho != 5 || info.Alto != 7 || info.Alfa || info.Animada {
		t.Errorf("JPEG: %+v, %v", info, err)
	}
	if _, err := analizarImagen([]byte("esto no es una imagen")); err == nil {
		t.Error("texto plano no es imagen")
	}
}

func TestNecesitaReconvertir(t *testing.T) {
	casos := []struct {
		tamano      int64
		ancho, alto int
		quiero      bool
	}{
		{6 * megaByte, 100, 100, true},
		{megaByte, 5000, 100, true},
		{megaByte, 4096, 100, false},
		{5 * megaByte, 1000, 1000, false},
	}
	for _, c := range casos {
		if got := necesitaReconvertir(c.tamano, c.ancho, c.alto); got != c.quiero {
			t.Errorf("necesitaReconvertir(%d, %d, %d) = %v", c.tamano, c.ancho, c.alto, got)
		}
	}
	if args := strings.Join(argsReconvertirFoto("a.png", "b.jpg"), " "); !strings.Contains(args, `scale=min(2560\,iw):min(2560\,ih)`) {
		t.Errorf("argsReconvertirFoto = %s", args)
	}
}

func TestFotosDeTopeYSinImagenes(t *testing.T) {
	dir := t.TempDir()
	var rutas []string
	for i := 0; i < FotosMaximas+2; i++ {
		ruta := filepath.Join(dir, "f"+string(rune('a'+i))+".png")
		m := image.NewNRGBA(image.Rect(0, 0, 2, 2))
		if err := os.WriteFile(ruta, pngDe(t, m), 0o644); err != nil {
			t.Fatal(err)
		}
		rutas = append(rutas, ruta)
	}
	basura := filepath.Join(dir, "x.txt")
	os.WriteFile(basura, []byte("no soy imagen"), 0o644)
	rutas = append([]string{basura}, rutas...)

	d := &Descargador{}
	fotos, omitidas, err := d.fotosDe(context.Background(), dir, rutas, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(fotos) != FotosMaximas {
		t.Errorf("fotos = %d, se esperaban %d", len(fotos), FotosMaximas)
	}
	if omitidas != 2 {
		t.Errorf("omitidas = %d, se esperaban 2 (las que pasan el tope)", omitidas)
	}
	if _, _, err := d.fotosDe(context.Background(), dir, []string{basura}, nil); err == nil {
		t.Error("sin ninguna imagen debe fallar")
	}
}
