package medios

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"

	"golang.org/x/image/webp"
)

// videoDibujado: 4 s de una carta de colores que se desplaza con sonido y el dibujo dado encima.
func videoDibujado(t *testing.T, h *Herramientas, dibujo string) []byte {
	filtro := "scroll=horizontal=0.01:vertical=0.008,format=rgb24"
	if dibujo != "" {
		filtro += "," + dibujo
	}
	return generar(t, h, "-f", "lavfi", "-i", "testsrc2=duration=4:size=640x480:rate=25",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=4", "-vf", filtro,
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", "dibujo.mp4")
}

// trazoTorcido dibuja un rectángulo rojo "a mano": lados con ondas, de unos (120,100) a (520,380).
const trazoTorcido = "geq=" +
	"r='if(lt(abs(Y-100-6*sin(X/37))\\,4)*between(X\\,118\\,522)+lt(abs(Y-380-6*sin(X/29))\\,4)*between(X\\,118\\,522)+" +
	"lt(abs(X-120-6*sin(Y/31))\\,4)*between(Y\\,98\\,382)+lt(abs(X-520-6*sin(Y/41))\\,4)*between(Y\\,98\\,382)\\,235\\,r(X\\,Y))':" +
	"g='if(lt(abs(Y-100-6*sin(X/37))\\,4)*between(X\\,118\\,522)+lt(abs(Y-380-6*sin(X/29))\\,4)*between(X\\,118\\,522)+" +
	"lt(abs(X-120-6*sin(Y/31))\\,4)*between(Y\\,98\\,382)+lt(abs(X-520-6*sin(Y/41))\\,4)*between(Y\\,98\\,382)\\,20\\,g(X\\,Y))':" +
	"b='if(lt(abs(Y-100-6*sin(X/37))\\,4)*between(X\\,118\\,522)+lt(abs(Y-380-6*sin(X/29))\\,4)*between(X\\,118\\,522)+" +
	"lt(abs(X-120-6*sin(Y/31))\\,4)*between(Y\\,98\\,382)+lt(abs(X-520-6*sin(Y/41))\\,4)*between(Y\\,98\\,382)\\,20\\,b(X\\,Y))'"

// recorteBuscado corre la búsqueda sobre el video y devuelve el filtro o el error.
func recorteBuscado(t *testing.T, h *Herramientas, video []byte) (string, error) {
	t.Helper()
	tr, err := h.nuevoTrabajo(video)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.borrar()
	info, err := h.sondear(context.Background(), tr.entrada)
	if err != nil {
		t.Fatal(err)
	}
	return h.buscarRectangulo(context.Background(), tr, info, info.segundos)
}

func TestRectanguloDibujado(t *testing.T) {
	h := herramientas(t)
	casos := []struct {
		nombre, dibujo string
		hay            bool
	}{
		{"recto", "drawbox=x=100:y=80:w=400:h=300:color=red:t=8", true},
		{"cuadrado verde", "drawbox=x=150:y=90:w=300:h=300:color=lime:t=6", true},
		{"blanco", "drawbox=x=100:y=80:w=400:h=300:color=white:t=6", true},
		{"hecho a mano", trazoTorcido, true},
		{"con un corte", "drawbox=x=100:y=80:w=180:h=8:color=red:t=fill,drawbox=x=310:y=80:w=190:h=8:color=red:t=fill," +
			"drawbox=x=100:y=372:w=400:h=8:color=red:t=fill,drawbox=x=100:y=80:w=8:h=300:color=red:t=fill," +
			"drawbox=x=492:y=80:w=8:h=300:color=red:t=fill", true},
		{"sin dibujo", "", false},
		{"que se mueve", "drawbox=x='100+t*30':y=80:w=300:h=300:color=red:t=8:enable=1", false},
		{"un solo lado", "drawbox=x=100:y=80:w=400:h=8:color=red:t=fill", false},
		{"bloque lleno", "drawbox=x=100:y=80:w=400:h=300:color=red:t=fill", false},
		{"circulo", "geq=r='if(lt(abs(hypot(X-320\\,Y-240)-180)\\,4)\\,235\\,r(X\\,Y))':" +
			"g='if(lt(abs(hypot(X-320\\,Y-240)-180)\\,4)\\,20\\,g(X\\,Y))':b='if(lt(abs(hypot(X-320\\,Y-240)-180)\\,4)\\,20\\,b(X\\,Y))'", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			video := videoDibujado(t, h, c.dibujo)
			// drawbox no anima x con t: el caso "que se mueve" se arma con overlay
			if c.nombre == "que se mueve" {
				video = generar(t, h, "-f", "lavfi", "-i", "testsrc2=duration=4:size=640x480:rate=25",
					"-f", "lavfi", "-i", "color=c=black@0:size=300x300:rate=25:duration=4,format=rgba,drawbox=c=red:t=8:replace=1",
					"-filter_complex", "[0:v][1:v]overlay=x='60+t*60':y=80", "-c:v", "libx264", "-pix_fmt", "yuv420p", "mueve.mp4")
			}
			filtro, err := recorteBuscado(t, h, video)
			var eu *ErrorUsuario
			switch {
			case c.hay && err != nil:
				t.Fatalf("no lo encontró: %v", err)
			case !c.hay && !errors.As(err, &eu):
				t.Fatalf("no tenía que encontrar nada: filtro %q, error %v", filtro, err)
			}
			if c.hay {
				t.Log(filtro)
			}
		})
	}
}

// Fondo quieto y con muchos detalles: el dibujo se tiene que encontrar igual.
func TestRectanguloSobreFondoQuieto(t *testing.T) {
	h := herramientas(t)
	for _, color := range []string{"red", "lime", "white", "yellow"} {
		video := generar(t, h, "-f", "lavfi", "-i", "mandelbrot=size=640x480:rate=25",
			"-vf", "trim=end_frame=1,loop=loop=60:size=1,drawbox=x=100:y=80:w=400:h=300:t=8:color="+color,
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "quieto.mp4")
		filtro, err := recorteBuscado(t, h, video)
		if err != nil {
			t.Errorf("%s: %v", color, err)
		}
		t.Log(color, filtro)
	}
}

func TestStickerConSonidoRecortado(t *testing.T) {
	h := herramientas(t)
	video := videoDibujado(t, h, "drawbox=x=100:y=80:w=400:h=300:color=red:t=8")
	for nombre, r := range map[string]Recorte{"c": {Circulo: true}, "l": {Rectangulo: true}, "cl": {Circulo: true, Rectangulo: true}} {
		t.Run(nombre, func(t *testing.T) {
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
		})
	}
}

// El círculo de -c tiene que salir animado, con la duración del video y con las esquinas transparentes.
func TestStickerCirculoAnimado(t *testing.T) {
	h := herramientas(t)
	webpAnimado, _, err := h.StickerConSonidoRecortado(context.Background(), videoConSonido(t, h), Recorte{Circulo: true})
	if err != nil {
		t.Fatal(err)
	}
	fr, err := leerFragmentos(webpAnimado)
	if err != nil {
		t.Fatal(err)
	}
	cuadros, ms, distintos := 0, 0, map[string]bool{}
	for _, f := range fr {
		if f.id != "ANMF" {
			continue
		}
		cuadros++
		ms += int(f.datos[12]) | int(f.datos[13])<<8 | int(f.datos[14])<<16
		distintos[string(f.datos[16:])] = true
	}
	// videoConSonido dura 3 s
	if cuadros < 30 || ms < 2900 || ms > 3100 || len(distintos) < cuadros/2 {
		t.Fatalf("%d cuadros (%d distintos), %d ms", cuadros, len(distintos), ms)
	}
	primero, err := primerCuadro(webpAnimado)
	if err != nil {
		t.Fatal(err)
	}
	img, err := webp.Decode(bytes.NewReader(primero))
	if err != nil {
		t.Fatal(err)
	}
	lim := img.Bounds()
	if _, _, _, a := img.At(lim.Min.X+2, lim.Min.Y+2).RGBA(); a != 0 {
		t.Errorf("la esquina no es transparente (alfa %d)", a)
	}
	if _, _, _, a := img.At(lim.Dx()/2, lim.Dy()/2).RGBA(); a != 0xffff {
		t.Errorf("el centro no es opaco (alfa %d)", a)
	}
}
