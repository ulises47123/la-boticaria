package medios

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/webp"
)

// ffmpegPrueba devuelve la ruta de ffmpeg para las pruebas (variable FFMPEG_PRUEBA o el del PATH).
// Si no hay ninguno, la prueba se salta.
func ffmpegPrueba(t *testing.T) string {
	t.Helper()
	if ruta := os.Getenv("FFMPEG_PRUEBA"); ruta != "" {
		return ruta
	}
	if ruta, err := exec.LookPath("ffmpeg"); err == nil {
		return ruta
	}
	t.Skip("no hay ffmpeg: definir FFMPEG_PRUEBA para correr estas pruebas")
	return ""
}

// herramientas arma las Herramientas de prueba con una carpeta temporal propia.
func herramientas(t *testing.T) *Herramientas {
	t.Helper()
	return &Herramientas{FFmpeg: ffmpegPrueba(t), Temp: t.TempDir(), PackNombre: "Prueba", PackAutor: "Autor"}
}

// generar crea un archivo con ffmpeg a partir de los argumentos dados (la salida es el último) y lo lee.
func generar(t *testing.T, h *Herramientas, args ...string) []byte {
	t.Helper()
	salida := filepath.Join(t.TempDir(), "muestra"+filepath.Ext(args[len(args)-1]))
	base := append([]string{"-v", "error", "-y"}, args...)
	base[len(base)-1] = salida
	if _, stderr, err := h.correr(context.Background(), base...); err != nil {
		t.Fatalf("ffmpeg no pudo generar la entrada: %v: %s", err, stderr)
	}
	datos, err := os.ReadFile(salida)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

// videoConSonido: 3 s, 640x360, con un tono.
func videoConSonido(t *testing.T, h *Herramientas) []byte {
	return generar(t, h, "-f", "lavfi", "-i", "testsrc=duration=3:size=640x360:rate=25",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=3", "-c:v", "libx264", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-shortest", "video.mp4")
}

// videoMudo: 3 s, 640x360, sin audio.
func videoMudo(t *testing.T, h *Herramientas) []byte {
	return generar(t, h, "-f", "lavfi", "-i", "testsrc=duration=3:size=640x360:rate=25",
		"-an", "-c:v", "libx264", "-pix_fmt", "yuv420p", "mudo.mp4")
}

// videoConBarras: 8 s con barras negras arriba y abajo (contenido de 640x240 centrado en 640x360).
func videoConBarras(t *testing.T, h *Herramientas) []byte {
	return generar(t, h, "-f", "lavfi", "-i", "testsrc=duration=8:size=640x240:rate=25",
		"-vf", "pad=640:360:0:60:black", "-an", "-c:v", "libx264", "-pix_fmt", "yuv420p", "barras.mp4")
}

// webpDeDisco lee un webp y comprueba que se puede decodificar: devuelve sus dimensiones.
func dimensionesWebp(t *testing.T, datos []byte) (int, int) {
	t.Helper()
	cfg, err := webp.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("el webp no se puede decodificar: %v", err)
	}
	return cfg.Width, cfg.Height
}

// comprobarMetadatos lee el EXIF del sticker y revisa el JSON del paquete.
func comprobarMetadatos(t *testing.T, webpBytes []byte) {
	t.Helper()
	exif, err := leerEXIF(webpBytes)
	if err != nil {
		t.Fatalf("sin EXIF: %v", err)
	}
	if len(exif) < 22 || !bytes.HasPrefix(exif, []byte("II*\x00")) {
		t.Fatalf("cabecera EXIF incorrecta: % x", exif[:min(len(exif), 8)])
	}
	largo := int(exif[14]) | int(exif[15])<<8 | int(exif[16])<<16 | int(exif[17])<<24
	var meta struct {
		ID     string   `json:"sticker-pack-id"`
		Nombre string   `json:"sticker-pack-name"`
		Autor  string   `json:"sticker-pack-publisher"`
		Emojis []string `json:"emojis"`
	}
	if err := json.Unmarshal(exif[22:22+largo], &meta); err != nil {
		t.Fatalf("JSON del EXIF inválido: %v", err)
	}
	if len(meta.ID) != 36 || meta.Nombre != "Prueba" || meta.Autor != "Autor" || meta.Emojis == nil {
		t.Fatalf("metadatos incorrectos: %+v", meta)
	}
}

func TestStickerDeImagen(t *testing.T) {
	h := herramientas(t)
	png := generar(t, h, "-f", "lavfi", "-i", "testsrc=size=300x200:duration=1", "-frames:v", "1", "imagen.png")
	webpBytes, err := h.StickerDeImagen(context.Background(), png)
	if err != nil {
		t.Fatal(err)
	}
	if ancho, alto := dimensionesWebp(t, webpBytes); ancho != 512 || alto != 512 {
		t.Fatalf("tamaño %dx%d, se esperaba 512x512", ancho, alto)
	}
	comprobarMetadatos(t, webpBytes)
	guardarMuestra(t, "sticker.webp", webpBytes)
}

func TestStickerAnimado(t *testing.T) {
	h := herramientas(t)
	video := videoConBarras(t, h)
	webpBytes, err := h.StickerAnimado(context.Background(), video, 6)
	if err != nil {
		t.Fatal(err)
	}
	if len(webpBytes) > maxAnimado {
		t.Fatalf("pesa %d bytes, el límite es %d", len(webpBytes), maxAnimado)
	}
	animado, err := tieneAnimacion(webpBytes)
	if err != nil || !animado {
		t.Fatalf("el sticker no es animado (err=%v)", err)
	}
	comprobarMetadatos(t, webpBytes)
	guardarMuestra(t, "animado.webp", webpBytes)
}

func TestBarrasNegras(t *testing.T) {
	h := herramientas(t)
	tr, err := h.nuevoTrabajo(videoConBarras(t, h))
	if err != nil {
		t.Fatal(err)
	}
	defer tr.borrar()
	recorte, err := h.barrasNegras(context.Background(), tr, 6)
	if err != nil {
		t.Fatal(err)
	}
	// las barras son 60 px de 360: el contenido ocupa 240/360 = 0.6667 del alto
	if !strings.HasPrefix(recorte, "crop=") || !strings.Contains(recorte, "ih*0.66") {
		t.Fatalf("recorte inesperado: %q (se esperaba un crop con alto ~0.66)", recorte)
	}
}

func TestStickerConSonido(t *testing.T) {
	h := herramientas(t)
	webpBytes, ogg, err := h.StickerConSonido(context.Background(), videoConSonido(t, h))
	if err != nil {
		t.Fatal(err)
	}
	if len(webpBytes) == 0 || len(webpBytes) > maxConSonido || len(ogg) == 0 {
		t.Fatalf("sticker %d bytes, audio %d bytes: fuera de lo esperado", len(webpBytes), len(ogg))
	}
	exif, err := leerEXIF(webpBytes)
	if err != nil || !bytes.Contains(exif, []byte(`"sound-sha256"`)) {
		t.Fatalf("el sticker con sonido no lleva sound-sha256 en el EXIF (err=%v)", err)
	}
	if !bytes.HasPrefix(ogg, []byte("OggS")) {
		t.Fatalf("el audio no es ogg")
	}
	if len(ogg) > 250*1024 {
		t.Fatalf("el audio pesa %d bytes: con 3 s tendría que bajar de 250 KB", len(ogg))
	}
	guardarMuestra(t, "audio.ogg", ogg)
}

func TestStickerConSonidoMudo(t *testing.T) {
	h := herramientas(t)
	_, _, err := h.StickerConSonido(context.Background(), videoMudo(t, h))
	var eu *ErrorUsuario
	if !errors.As(err, &eu) || eu.Texto != "El video no tiene audio, o no se pudo convertir." {
		t.Fatalf("se esperaba ErrorUsuario de audio, llegó %v", err)
	}
}

func TestCircular(t *testing.T) {
	h := herramientas(t)
	ctx := context.Background()
	for _, caso := range []struct {
		nombre string
		video  []byte
		audio  bool
	}{
		{"con audio", videoConSonido(t, h), true},
		{"mudo", videoMudo(t, h), false},
	} {
		mp4, segundos, err := h.Circular(ctx, caso.video)
		if err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		if segundos < 2 || segundos > 4 {
			t.Errorf("%s: duración %d s, se esperaban ~3", caso.nombre, segundos)
		}
		ancho, alto, _, err := h.Dimensiones(ctx, mp4)
		if err != nil || ancho != 480 || alto != 480 {
			t.Fatalf("%s: tamaño %dx%d (err=%v), se esperaba 480x480", caso.nombre, ancho, alto, err)
		}
		tr, err := h.nuevoTrabajo(mp4)
		if err != nil {
			t.Fatal(err)
		}
		info, err := h.sondear(ctx, tr.entrada)
		tr.borrar()
		if err != nil || info.audio != caso.audio {
			t.Fatalf("%s: audio=%v, se esperaba %v (err=%v)", caso.nombre, info.audio, caso.audio, err)
		}
		if caso.audio {
			guardarMuestra(t, "circular.mp4", mp4)
		}
	}
}

func TestStickerDeTexto(t *testing.T) {
	h := herramientas(t)
	ctx := context.Background()
	corto, err := h.StickerDeTexto(ctx, "hola")
	if err != nil {
		t.Fatal(err)
	}
	if ancho, alto := dimensionesWebp(t, corto); ancho != 512 || alto != 512 {
		t.Fatalf("texto corto: tamaño %dx%d", ancho, alto)
	}
	comprobarMetadatos(t, corto)
	guardarMuestra(t, "texto.webp", corto)

	largo, err := h.StickerDeTexto(ctx, strings.Repeat("Texto largo de prueba para el sticker ", 12))
	if err != nil {
		t.Fatal(err)
	}
	if ancho, alto := dimensionesWebp(t, largo); ancho != 512 || alto != 512 {
		t.Fatalf("texto de 300 caracteres: tamaño %dx%d", ancho, alto)
	}
}

func TestStickerDeTextoVacio(t *testing.T) {
	h := herramientas(t)
	_, err := h.StickerDeTexto(context.Background(), "   \t ")
	var eu *ErrorUsuario
	if !errors.As(err, &eu) || eu.Texto != "No hay texto para poner en el sticker." {
		t.Fatalf("se esperaba el error de texto vacío, llegó %v", err)
	}
}

func TestStickerAImagen(t *testing.T) {
	h := herramientas(t)
	ctx := context.Background()
	estatico, err := h.StickerDeImagen(ctx, generar(t, h, "-f", "lavfi", "-i", "testsrc=size=64x64:duration=1", "-frames:v", "1", "p.png"))
	if err != nil {
		t.Fatal(err)
	}
	pngBytes, animado, err := h.StickerAImagen(ctx, estatico)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(pngBytes))
	if err != nil || cfg.Width != 512 || animado {
		t.Fatalf("estático: png %dx%d animado=%v err=%v", cfg.Width, cfg.Height, animado, err)
	}

	animadoWebp, err := h.StickerAnimado(ctx, videoConBarras(t, h), 3)
	if err != nil {
		t.Fatal(err)
	}
	_, animado, err = h.StickerAImagen(ctx, animadoWebp)
	if err != nil || !animado {
		t.Fatalf("animado: se esperaba animado=true (err=%v)", err)
	}
}

func TestMiniatura(t *testing.T) {
	h := herramientas(t)
	datos, ancho, alto, err := h.Miniatura(context.Background(), videoConSonido(t, h))
	if err != nil {
		t.Fatal(err)
	}
	if len(datos) > 10*1024 || ancho > 320 || alto > 320 || ancho == 0 {
		t.Fatalf("miniatura %d bytes, %dx%d: fuera de lo esperado", len(datos), ancho, alto)
	}
}

// TestPonerEXIFSimple prueba la conversión de un webp "simple" (VP8 sin VP8X) a formato extendido.
func TestPonerEXIFSimple(t *testing.T) {
	h := herramientas(t)
	simple := generar(t, h, "-f", "lavfi", "-i", "testsrc=size=320x240:duration=1", "-frames:v", "1",
		"-c:v", "libwebp", "-q:v", "80", "simple.webp")
	fr, err := leerFragmentos(simple)
	if err != nil {
		t.Fatal(err)
	}
	if fr[0].id == "VP8X" {
		t.Skip("ffmpeg generó un webp extendido: no hay caso simple que probar")
	}
	conExif, err := ponerEXIF(simple, []byte("II*\x00prueba"))
	if err != nil {
		t.Fatal(err)
	}
	fr2, err := leerFragmentos(conExif)
	if err != nil {
		t.Fatal(err)
	}
	if fr2[0].id != "VP8X" || fr2[0].datos[0]&0x08 == 0 || fr2[0].datos[0]&0x10 != 0 {
		t.Fatalf("VP8X mal armado: %v", fr2[0].datos)
	}
	d := fr2[0].datos
	ancho := (int(d[4]) | int(d[5])<<8 | int(d[6])<<16) + 1
	alto := (int(d[7]) | int(d[8])<<8 | int(d[9])<<16) + 1
	if ancho != 320 || alto != 240 {
		t.Fatalf("canvas %dx%d, se esperaba 320x240", ancho, alto)
	}
	if exif, err := leerEXIF(conExif); err != nil || string(exif) != "II*\x00prueba" {
		t.Fatalf("EXIF no legible: %q %v", exif, err)
	}
	if w, h2 := dimensionesWebp(t, conExif); w != 320 || h2 != 240 {
		t.Fatalf("el webp convertido no se decodifica bien: %dx%d", w, h2)
	}
}

// guardarMuestra copia una salida a nucleo\build\muestras para poder mirarla a mano.
func guardarMuestra(t *testing.T, nombre string, datos []byte) {
	t.Helper()
	carpeta := filepath.Join("..", "build", "muestras")
	if err := os.MkdirAll(carpeta, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(carpeta, nombre), datos, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestStickerAnimadoVideoLargo comprueba que un video de 20 s da un sticker más largo que 6 s,
// dentro del límite de peso, cuando no se pide duración (automático del escritorio: 15 s).
func TestStickerAnimadoVideoLargo(t *testing.T) {
	h := herramientas(t)
	video := generar(t, h, "-f", "lavfi", "-i", "testsrc=duration=20:size=640x240:rate=25",
		"-vf", "pad=640:360:0:60:black", "-an", "-c:v", "libx264", "-pix_fmt", "yuv420p", "largo.mp4")
	webpBytes, err := h.StickerAnimado(context.Background(), video, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(webpBytes) > maxAnimado {
		t.Fatalf("pesa %d bytes, el límite es %d", len(webpBytes), maxAnimado)
	}
	dur, err := duracionWebp(webpBytes)
	if err != nil {
		t.Fatal(err)
	}
	if dur <= 6 || dur > 15.5 {
		t.Fatalf("el sticker dura %.2f s: se esperaba más de 6 s y hasta ~15 s", dur)
	}
	t.Logf("sticker de video de 20 s: %.2f s, %d bytes", dur, len(webpBytes))
	comprobarMetadatos(t, webpBytes)
	guardarMuestra(t, "largo.webp", webpBytes)
}
