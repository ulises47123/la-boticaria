package bot

// Prueba de integración sin red: el conversor es el de verdad (medios, con ffmpeg) y el enviador
// solo guarda lo que se mandaría a WhatsApp. Se salta si no hay ffmpeg (FFMPEG_PRUEBA o el PATH).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/medios"
	"laboticaria/nucleo/wa"
)

// envio es algo que el bot habría mandado a WhatsApp.
type envio struct {
	tipo        string // sticker, sticker-sonido, audio, imagen, circular, texto
	datos       []byte
	animado     bool
	ancho, alto int
	ogg         []byte
	segundos    int
	mimetype    string
	pie         string
	texto       string
}

// enviadorRegistro guarda los envíos y entrega como descarga el archivo de prueba.
type enviadorRegistro struct {
	mu      sync.Mutex
	entrada []byte
	envios  []envio
}

func (r *enviadorRegistro) add(e envio) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.envios = append(r.envios, e)
}

func (r *enviadorRegistro) lista() []envio {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]envio(nil), r.envios...)
}

func (r *enviadorRegistro) Identidades() []types.JID { return []types.JID{yo} }

func (r *enviadorRegistro) Descargar(context.Context, *waE2E.Message) ([]byte, error) {
	return r.entrada, nil
}

func (r *enviadorRegistro) EnviarTexto(_ context.Context, _ types.JID, texto string, _ *wa.Cita) (string, error) {
	r.add(envio{tipo: "texto", texto: texto})
	return "msg", nil
}

func (r *enviadorRegistro) EditarTexto(context.Context, types.JID, string, string) error { return nil }

func (r *enviadorRegistro) EnviarAudio(context.Context, types.JID, []byte, string, int, *wa.Cita) error {
	return nil
}

func (r *enviadorRegistro) EnviarDocumento(context.Context, types.JID, []byte, string, string, string, *wa.Cita) error {
	return nil
}

func (r *enviadorRegistro) EnviarVideo(context.Context, types.JID, []byte, int, int, int, []byte, string, *wa.Cita) error {
	return nil
}

func (r *enviadorRegistro) EnviarSticker(_ context.Context, _ types.JID, webp []byte, animado bool, _ *wa.Cita) error {
	ancho, alto, err := medios.DimensionesWebP(webp)
	if err != nil {
		return err
	}
	r.add(envio{tipo: "sticker", datos: webp, animado: animado, ancho: ancho, alto: alto})
	return nil
}

func (r *enviadorRegistro) EnviarStickerConSonido(_ context.Context, _ types.JID, webp []byte, animado bool, ogg []byte, segundos int, _ *wa.Cita) error {
	ancho, alto, err := medios.DimensionesWebP(webp)
	if err != nil {
		return err
	}
	r.add(envio{tipo: "sticker-sonido", datos: webp, animado: animado, ancho: ancho, alto: alto, ogg: ogg, segundos: segundos})
	return nil
}

func (r *enviadorRegistro) EnviarAudioPTT(_ context.Context, _ types.JID, ogg []byte, segundos int, _ *wa.Cita) error {
	r.add(envio{tipo: "audio", ogg: ogg, segundos: segundos})
	return nil
}

func (r *enviadorRegistro) EnviarImagen(_ context.Context, _ types.JID, datos []byte, mimetype, pie string, _ *wa.Cita) error {
	r.add(envio{tipo: "imagen", datos: datos, mimetype: mimetype, pie: pie})
	return nil
}

func (r *enviadorRegistro) EnviarCircular(_ context.Context, _ types.JID, mp4 []byte, segundos, ancho, alto int, _ []byte, _ *wa.Cita) error {
	r.add(envio{tipo: "circular", datos: mp4, segundos: segundos, ancho: ancho, alto: alto})
	return nil
}

// ffmpegIntegracion devuelve el ffmpeg de prueba o salta la prueba si no hay.
func ffmpegIntegracion(t *testing.T) string {
	t.Helper()
	if ruta := os.Getenv("FFMPEG_PRUEBA"); ruta != "" {
		return ruta
	}
	if ruta, err := exec.LookPath("ffmpeg"); err == nil {
		return ruta
	}
	t.Skip("no hay ffmpeg: definir FFMPEG_PRUEBA para correr la integración")
	return ""
}

// muestra genera un archivo con ffmpeg (los argumentos terminan con el nombre de salida).
func muestra(t *testing.T, ffmpeg string, args ...string) []byte {
	t.Helper()
	salida := filepath.Join(t.TempDir(), args[len(args)-1])
	base := append([]string{"-v", "error", "-y"}, args[:len(args)-1]...)
	base = append(base, salida)
	if out, err := exec.Command(ffmpeg, base...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg no generó la muestra: %v: %s", err, out)
	}
	datos, err := os.ReadFile(salida)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

// exifSonido lee el sound-sha256 del EXIF de un webp (el JSON empieza después de 22 bytes de TIFF).
func exifSonido(t *testing.T, webp []byte) (string, bool) {
	t.Helper()
	for i := 12; i+8 <= len(webp); {
		id := string(webp[i : i+4])
		n := int(binary.LittleEndian.Uint32(webp[i+4 : i+8]))
		if id == "EXIF" {
			datos := webp[i+8 : i+8+n]
			largo := int(binary.LittleEndian.Uint32(datos[14:18]))
			var meta map[string]any
			if err := json.Unmarshal(datos[22:22+largo], &meta); err != nil {
				t.Fatalf("EXIF con JSON inválido: %v", err)
			}
			s, ok := meta["sound-sha256"].(string)
			return s, ok
		}
		i += 8 + n + n%2
	}
	t.Fatal("el webp no tiene chunk EXIF")
	return "", false
}

// animadoWebp dice si el webp trae cuadros animados (chunk ANIM).
func animadoWebp(webp []byte) bool {
	return bytes.Contains(webp, []byte("ANIM"))
}

func TestIntegracionComandosConConversorReal(t *testing.T) {
	ffmpeg := ffmpegIntegracion(t)
	h := &medios.Herramientas{FFmpeg: ffmpeg, Temp: t.TempDir(), PackNombre: "Prueba", PackAutor: "Autor"}

	imagenPNG := muestra(t, ffmpeg, "-f", "lavfi", "-i", "color=c=red:s=640x360", "-frames:v", "1", "imagen.png")
	vid := muestra(t, ffmpeg, "-f", "lavfi", "-i", "testsrc=duration=3:size=640x360:rate=25",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=3", "-c:v", "libx264", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-shortest", "video.mp4")
	videoMudo := muestra(t, ffmpeg, "-f", "lavfi", "-i", "testsrc=duration=3:size=640x360:rate=25",
		"-an", "-c:v", "libx264", "-pix_fmt", "yuv420p", "mudo.mp4")
	ctx := context.Background()
	stickerFijo, err := h.StickerDeImagen(ctx, imagenPNG)
	if err != nil {
		t.Fatalf("no se pudo preparar el sticker fijo: %v", err)
	}

	t.Run("/s con imagen", func(t *testing.T) {
		r := &enviadorRegistro{entrada: imagenPNG}
		correr(nuevoBotReal(r, h), evento(yo, "I1", imagen("/s"), true))
		envios := r.lista()
		if len(envios) != 1 || envios[0].tipo != "sticker" {
			t.Fatalf("envíos: %+v", tipos(envios))
		}
		e := envios[0]
		if e.animado || e.ancho != 512 || e.alto != 512 {
			t.Fatalf("sticker fijo: animado=%v tamaño %dx%d; se esperaba fijo 512x512", e.animado, e.ancho, e.alto)
		}
		if animadoWebp(e.datos) {
			t.Fatal("el sticker fijo trae cuadros animados")
		}
	})

	t.Run("/s con video", func(t *testing.T) {
		r := &enviadorRegistro{entrada: vid}
		correr(nuevoBotReal(r, h), evento(yo, "I2", video("/s"), true))
		envios := r.lista()
		if len(envios) != 1 || envios[0].tipo != "sticker" {
			t.Fatalf("envíos: %+v", tipos(envios))
		}
		e := envios[0]
		if !e.animado || !animadoWebp(e.datos) {
			t.Fatal("el sticker de video debía salir animado")
		}
		if e.ancho != e.alto || e.ancho < 192 || e.ancho > 512 {
			t.Fatalf("tamaño animado %dx%d: se esperaba cuadrado entre 192 y 512", e.ancho, e.alto)
		}
	})

	t.Run("/sa con video con audio", func(t *testing.T) {
		r := &enviadorRegistro{entrada: vid}
		correr(nuevoBotReal(r, h), evento(yo, "I3", video("/sa"), true))
		envios := r.lista()
		if len(envios) != 1 || envios[0].tipo != "sticker-sonido" {
			t.Fatalf("envíos: %+v", tipos(envios))
		}
		e := envios[0]
		if !e.animado || len(e.ogg) == 0 {
			t.Fatalf("sticker con sonido sin audio (animado=%v, ogg=%d bytes)", e.animado, len(e.ogg))
		}
		if e.segundos < 2 || e.segundos > 4 {
			t.Errorf("segundos del audio = %d, se esperaban ~3", e.segundos)
		}
		// el sound-sha256 del EXIF tiene que ser el sha256 en base64 del ogg que se manda
		suma := sha256.Sum256(e.ogg)
		quiero := base64.StdEncoding.EncodeToString(suma[:])
		if s, ok := exifSonido(t, e.datos); !ok || s != quiero {
			t.Fatalf("sound-sha256 = %q (ok=%v); se esperaba %q", s, ok, quiero)
		}
	})

	t.Run("/sa con video mudo", func(t *testing.T) {
		r := &enviadorRegistro{entrada: videoMudo}
		correr(nuevoBotReal(r, h), evento(yo, "I4", video("/sa"), true))
		for _, e := range r.lista() {
			if e.tipo == "sticker-sonido" {
				t.Fatal("un video mudo no debía salir como sticker con sonido")
			}
		}
	})

	t.Run("/circular con video", func(t *testing.T) {
		r := &enviadorRegistro{entrada: vid}
		correr(nuevoBotReal(r, h), evento(yo, "I5", video("/circular"), true))
		envios := r.lista()
		if len(envios) != 1 || envios[0].tipo != "circular" {
			t.Fatalf("envíos: %+v", tipos(envios))
		}
		e := envios[0]
		if e.ancho != 480 || e.alto != 480 {
			t.Fatalf("circular %dx%d; se esperaba 480x480 (recorte cuadrado)", e.ancho, e.alto)
		}
		if e.segundos < 2 || e.segundos > 4 {
			t.Errorf("duración del circular = %d s, se esperaban ~3", e.segundos)
		}
	})

	t.Run("/imagen citando un sticker", func(t *testing.T) {
		r := &enviadorRegistro{entrada: stickerFijo}
		correr(nuevoBotReal(r, h), evento(yo, "I6", conCita("/imagen", "ST1", sticker()), true))
		envios := r.lista()
		if len(envios) != 1 || envios[0].tipo != "imagen" || envios[0].mimetype != "image/png" {
			t.Fatalf("envíos: %+v", tipos(envios))
		}
		if envios[0].pie != "" {
			t.Fatalf("un sticker fijo no lleva aviso de primer cuadro, llegó %q", envios[0].pie)
		}
		if !bytes.HasPrefix(envios[0].datos, []byte("\x89PNG")) {
			t.Fatal("la imagen enviada no es PNG")
		}
	})
}

// nuevoBotReal arma el bot con el enviador de registro, el conversor real y el reloj de las pruebas.
func nuevoBotReal(r *enviadorRegistro, h *medios.Herramientas) *Bot {
	return Nuevo(Opciones{
		Enviador:  r,
		Conversor: h,
		Config:    Config{Permitidos: nil},
		Reloj:     func() time.Time { return ahora },
	})
}

// tipos resume los envíos para los mensajes de error.
func tipos(es []envio) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.tipo)
	}
	return out
}
