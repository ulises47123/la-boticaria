package medios

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"
	"testing"

	"golang.org/x/image/webp"
)

// cuerpo es un objeto de 160x200: rojo, con dos "ojos" blancos, uno negro y un detalle gris adentro.
const cuerpo = "color=c=black@0:size=160x200:rate=25:duration=3,format=rgba," +
	"drawbox=x=0:y=0:w=160:h=200:color=0xc81e1e:t=fill:replace=1," +
	"drawbox=x=30:y=40:w=30:h=30:color=white:t=fill,drawbox=x=100:y=40:w=30:h=30:color=white:t=fill," +
	"drawbox=x=50:y=110:w=60:h=30:color=black:t=fill,drawbox=x=50:y=160:w=60:h=20:color=0x808080:t=fill"

// videoSobre: 3 s de 640x480 con el objeto sobre un fondo, en la posición (x, y) que depende de t,
// comprimido con ganas y con ruido.
func videoSobre(t *testing.T, h *Herramientas, fondo, x, y, despues string) []byte {
	filtro := "[0:v][1:v]overlay=x='" + x + "':y='" + y + "'"
	if despues != "" {
		filtro += "," + despues
	}
	return generar(t, h, "-f", "lavfi", "-i", "color=c="+fondo+":size=640x480:rate=25:duration=3",
		"-f", "lavfi", "-i", cuerpo, "-f", "lavfi", "-i", "sine=frequency=440:duration=3",
		"-filter_complex", filtro+",noise=alls=8:allf=t[v]", "-map", "[v]", "-map", "2:a",
		"-c:v", "libx264", "-crf", "28", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", "sobre.mp4")
}

// compuestos arma lo que se ve en cada cuadro del webp animado, respetando cómo se mezcla cada uno.
func compuestos(t *testing.T, datos []byte) []*image.NRGBA {
	t.Helper()
	fr, err := leerFragmentos(datos)
	if err != nil {
		t.Fatal(err)
	}
	lienzo := image.NewNRGBA(image.Rect(0, 0, 0, 0))
	var vistos []*image.NRGBA
	for _, f := range fr {
		switch f.id {
		case "VP8X":
			d := f.datos
			lienzo = image.NewNRGBA(image.Rect(0, 0, int(d[4])|int(d[5])<<8+1, int(d[7])|int(d[8])<<8+1))
		case "ANMF":
			uno, err := primerCuadro(armarWebp([]fragmento{f}))
			if err != nil {
				t.Fatal(err)
			}
			img, err := webp.Decode(bytes.NewReader(uno))
			if err != nil {
				t.Fatal(err)
			}
			d := f.datos
			donde := img.Bounds().Add(image.Pt(2*(int(d[0])|int(d[1])<<8), 2*(int(d[3])|int(d[4])<<8)))
			op := draw.Over
			if d[15]&0x02 != 0 {
				op = draw.Src
			}
			draw.Draw(lienzo, donde, img, image.Point{}, op)
			copia := image.NewNRGBA(lienzo.Rect)
			copy(copia.Pix, lienzo.Pix)
			vistos = append(vistos, copia)
			if d[15]&0x01 != 0 {
				draw.Draw(lienzo, donde, image.Transparent, image.Point{}, draw.Src)
			}
		}
	}
	return vistos
}

// guardarCuadro deja el cuadro sobre un damero magenta/gris, para mirarlo (si hay MUESTRAS).
func guardarCuadro(t *testing.T, nombre string, img *image.NRGBA) {
	dir := os.Getenv("MUESTRAS")
	if dir == "" {
		return
	}
	sobre := image.NewRGBA(img.Rect)
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			c := color.RGBA{255, 0, 255, 255}
			if (x/32+y/32)%2 == 0 {
				c = color.RGBA{90, 90, 90, 255}
			}
			sobre.SetRGBA(x, y, c)
		}
	}
	draw.Draw(sobre, sobre.Rect, img, image.Point{}, draw.Over)
	var buf bytes.Buffer
	png.Encode(&buf, sobre)
	os.WriteFile(dir+"/"+nombre+".png", buf.Bytes(), 0o600)
}

// cuenta los píxeles opacos, los verdosos del borde y los blancos opacos, y la caja de lo opaco.
func medirObjeto(img *image.NRGBA) (opacos, verdes, blancos int, caja image.Rectangle) {
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			c := img.NRGBAAt(x, y)
			if c.A < 128 {
				continue
			}
			opacos++
			caja = caja.Union(image.Rect(x, y, x+1, y+1))
			if int(c.G) > int(max(c.R, c.B))+40 {
				verdes++
			}
			if c.R > 200 && c.G > 200 && c.B > 200 {
				blancos++
			}
		}
	}
	return
}

func sinFondoDe(t *testing.T, h *Herramientas, nombre string, video []byte, r Recorte) []*image.NRGBA {
	t.Helper()
	sticker, ogg, err := h.StickerConSonidoRecortado(context.Background(), video, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(ogg) == 0 || len(sticker) > maxConSonido {
		t.Fatalf("audio %d bytes, sticker %d bytes", len(ogg), len(sticker))
	}
	if dir := os.Getenv("MUESTRAS"); dir != "" {
		os.WriteFile(dir+"/"+nombre+".webp", sticker, 0o600)
	}
	cuadros := compuestos(t, sticker)
	if len(cuadros) < 30 {
		t.Fatalf("%d cuadros", len(cuadros))
	}
	guardarCuadro(t, nombre, cuadros[len(cuadros)/2])
	if a := cuadros[0].NRGBAAt(1, 1).A; a != 0 && !r.Circulo {
		// la esquina puede ser parte del objeto solo si la caja es maciza: se mira el resto aparte
		t.Logf("esquina con alfa %d", a)
	}
	return cuadros
}

// sinRastroNiCortes: en todos los cuadros el objeto ocupa lo mismo (un rastro lo agrandaría y un
// corte lo achicaría) y la proporción del objeto se conserva.
func sinRastroNiCortes(t *testing.T, cuadros []*image.NRGBA) {
	t.Helper()
	base, _, _, _ := medirObjeto(cuadros[0])
	if base == 0 {
		t.Fatal("el primer cuadro está vacío")
	}
	for i, c := range cuadros {
		n, _, _, caja := medirObjeto(c)
		if n*100 < base*96 || n*100 > base*104 {
			t.Fatalf("cuadro %d: %d píxeles opacos contra %d del primero", i, n, base)
		}
		if p := float64(caja.Dy()) / float64(caja.Dx()); p < 1.2 || p > 1.3 {
			t.Fatalf("cuadro %d: objeto de %v, se esperaba 4:5", i, caja)
		}
	}
}

func TestSinFondoVerdeSeMueve(t *testing.T) {
	h := herramientas(t)
	cuadros := sinFondoDe(t, h, "verde", videoSobre(t, h, "0x20c040", "60+t*130", "140", ""), Recorte{SinFondo: true})
	sinRastroNiCortes(t, cuadros)
	// la caja abarca todo el recorrido (60..610 de 640): el objeto llena el ancho que le toca
	n, verdes, _, _ := medirObjeto(cuadros[0])
	if verdes > n/500 {
		t.Errorf("halo verde: %d de %d", verdes, n)
	}
	_, _, _, primera := medirObjeto(cuadros[0])
	_, _, _, ultima := medirObjeto(cuadros[len(cuadros)-1])
	if primera.Min.X > 30 || ultima.Max.X < 482 || ultima.Min.X-primera.Min.X < 200 {
		t.Errorf("no está centrado o no llena el lienzo: %v ... %v", primera, ultima)
	}
}

func TestSinFondoBlancoConDetallesBlancos(t *testing.T) {
	h := herramientas(t)
	cuadros := sinFondoDe(t, h, "blanco", videoSobre(t, h, "white", "220+t*20", "140", ""), Recorte{SinFondo: true})
	sinRastroNiCortes(t, cuadros)
	n, _, blancos, caja := medirObjeto(cuadros[len(cuadros)/2])
	// los dos ojos son 1800 de 32000 píxeles del objeto, y el objeto es macizo
	if blancos*100 < n*4 || n*100 < caja.Dx()*caja.Dy()*98 {
		t.Errorf("objeto agujereado: %d opacos, %d blancos, caja %v", n, blancos, caja)
	}
}

func TestSinFondoObjetoQueSube(t *testing.T) {
	h := herramientas(t)
	video := videoSobre(t, h, "0x20c040", "240", "if(lt(t\\,1.3)\\,270\\,if(lt(t\\,1.7)\\,270-(t-1.3)*650\\,10))", "")
	cuadros := sinFondoDe(t, h, "sube", video, Recorte{SinFondo: true})
	sinRastroNiCortes(t, cuadros)
	guardarCuadro(t, "sube-final", cuadros[len(cuadros)-1])
	_, _, _, abajo := medirObjeto(cuadros[0])
	_, _, _, arriba := medirObjeto(cuadros[len(cuadros)-1])
	if abajo.Min.Y-arriba.Min.Y < 150 {
		t.Errorf("no subió: %v -> %v", abajo, arriba)
	}
}

// Una persona cortada por el borde de abajo, sobre gris, azul y negro.
func TestSinFondoTocaElBorde(t *testing.T) {
	h := herramientas(t)
	for nombre, fondo := range map[string]string{"gris": "0x909090", "azul": "0x2030d0", "negro": "black"} {
		t.Run(nombre, func(t *testing.T) {
			cuadros := sinFondoDe(t, h, "borde-"+nombre, videoSobre(t, h, fondo, "240", "330", ""), Recorte{SinFondo: true})
			n, _, _, caja := medirObjeto(cuadros[0])
			if caja.Dx()*caja.Dy() == 0 || n*100 < caja.Dx()*caja.Dy()*97 || caja.Dy() > caja.Dx() || caja.Dx() < 470 {
				t.Errorf("quedó %d opacos en %v", n, caja)
			}
		})
	}
}

// Barras negras con verde adentro: las barras no son el fondo.
func TestSinFondoConBarrasNegras(t *testing.T) {
	h := herramientas(t)
	video := videoSobre(t, h, "0x20c040", "240", "140", "pad=640:720:0:120:black")
	sinRastroNiCortes(t, sinFondoDe(t, h, "barras", video, Recorte{SinFondo: true}))
}

func TestSinFondoNoHay(t *testing.T) {
	h := herramientas(t)
	dosMitades := videoSobre(t, h, "white", "240", "140", "drawbox=x=0:y=240:w=640:h=240:color=0x205020:t=fill")
	for nombre, c := range map[string]struct {
		video []byte
		texto string
	}{
		"carta":       {videoConSonido(t, h), textoSinFondo},
		"dos mitades": {dosMitades, textoSinFondo},
		"todo verde":  {videoSobre(t, h, "0x20c040", "900", "0", ""), textoSinNada},
	} {
		_, _, err := h.StickerConSonidoRecortado(context.Background(), c.video, Recorte{SinFondo: true})
		var eu *ErrorUsuario
		if !errors.As(err, &eu) || eu.Texto != c.texto {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

func TestSinFondoCombinado(t *testing.T) {
	h := herramientas(t)
	// -l: afuera del rectángulo hay una carta de colores; adentro, verde y el objeto
	conDibujo := generar(t, h, "-f", "lavfi", "-i", "testsrc2=size=640x480:rate=25:duration=3",
		"-f", "lavfi", "-i", "color=c=0x20c040:size=420x340:rate=25:duration=3",
		"-f", "lavfi", "-i", cuerpo, "-f", "lavfi", "-i", "sine=frequency=440:duration=3",
		"-filter_complex", "[0:v]scroll=horizontal=0.01:vertical=0.008[m];[m][1:v]overlay=110:70,drawbox=x=100:y=60:w=440:h=360:color=red:t=10[a];"+
			"[a][2:v]overlay=x='150+t*50':y=130[v]", "-map", "[v]", "-map", "3:a",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", "dibujo.mp4")
	mueve := videoSobre(t, h, "0x20c040", "240+t*20", "140", "")
	casos := map[string]struct {
		video []byte
		r     Recorte
	}{
		"lf":  {conDibujo, Recorte{Rectangulo: true, SinFondo: true}},
		"cf":  {mueve, Recorte{Circulo: true, SinFondo: true}},
		"clf": {conDibujo, Recorte{Circulo: true, Rectangulo: true, SinFondo: true}},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			cuadros := sinFondoDe(t, h, nombre, c.video, c.r)
			n, verdes, _, caja := medirObjeto(cuadros[0])
			if n == 0 || verdes > n/500 {
				t.Errorf("%d opacos, %d verdes, %v", n, verdes, caja)
			}
			if !c.r.Circulo {
				sinRastroNiCortes(t, cuadros)
				return
			}
			for _, p := range []image.Point{{30, 30}, {480, 30}, {30, 480}, {480, 480}} {
				if a := cuadros[0].NRGBAAt(p.X, p.Y).A; a != 0 {
					t.Errorf("fuera del círculo hay alfa %d en %v", a, p)
				}
			}
		})
	}
}

func TestSinRastro(t *testing.T) {
	w := armarWebp([]fragmento{{id: "ANMF", datos: []byte(strings.Repeat("\x00", 16))}})
	s, err := sinRastro(w)
	if err != nil {
		t.Fatal(err)
	}
	fr, _ := leerFragmentos(s)
	if fr[0].datos[15] != 0x02 {
		t.Fatalf("banderas %x", fr[0].datos[15])
	}
}
