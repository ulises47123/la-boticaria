package medios

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/jpeg"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Expresiones que se leen de la salida de `ffmpeg -i` (sin ffprobe), iguales a las de circular.js.
var (
	reDuracion = regexp.MustCompile(`Duration: (\d+):(\d+):(\d+(?:\.\d+)?)`)
	reAudio    = regexp.MustCompile(`Stream #\d+:\d+.*Audio:`)
	reVideo    = regexp.MustCompile(`Video:.*?(\d{2,5})x(\d{2,5})`)
	reGiro     = regexp.MustCompile(`rotation of (-?\d+(?:\.\d+)?) degrees`)
	reFps      = regexp.MustCompile(`, (\d+(?:\.\d+)?) fps`)
	reCodec    = regexp.MustCompile(`Video: (\w+)`)
	// AAC LC que WhatsApp reproduce, dentro de un mp4/m4a (ahí se puede cortar sin recomprimir)
	reAACCopiable = regexp.MustCompile(`Audio: aac \(LC\)(?: \([^)]*\))?, (?:44100|48000) Hz, (?:mono|stereo),`)
	reContenedor  = regexp.MustCompile(`Input #0, mov,mp4,`)
)

// infoMedio es lo que se sabe de un archivo multimedia por la salida de ffmpeg -i.
type infoMedio struct {
	segundos    float64
	audio       bool
	aacCopiable bool   // AAC en mp4 que se puede copiar tal cual
	ancho, alto int    // 0 si no tiene video o imagen
	fps         int    // fps del video original (30 si no se puede leer), como en sticker.js
	codec       string // códec del primer video en minúsculas ("h264", "hevc"...); "" si no tiene video
}

// sondear lee duración, audio, tamaño y códec con `ffmpeg -i`. ffmpeg sin salida siempre termina con
// error: lo que importa es el texto de stderr. Si el propio ffmpeg no arranca, devuelve error.
func (h *Herramientas) sondear(ctx context.Context, ruta string) (infoMedio, error) {
	ctx, cancelar := context.WithTimeout(ctx, 20*time.Second)
	defer cancelar()
	_, stderr, err := h.correr(ctx, "-hide_banner", "-i", ruta)
	if errorSinEjecucion(err) {
		return infoMedio{}, fmt.Errorf("no se pudo ejecutar ffmpeg: %w", err)
	}
	var info infoMedio
	if m := reDuracion.FindStringSubmatch(stderr); m != nil {
		hs, _ := strconv.ParseFloat(m[1], 64)
		mins, _ := strconv.ParseFloat(m[2], 64)
		segs, _ := strconv.ParseFloat(m[3], 64)
		info.segundos = hs*3600 + mins*60 + segs
	}
	info.audio = reAudio.MatchString(stderr)
	// solo cuenta el primer audio, que es el que se usa
	info.aacCopiable = reContenedor.MatchString(stderr) && reAACCopiable.MatchString(stderr) &&
		len(reAudio.FindAllString(stderr, -1)) == 1
	info.fps = 30
	if m := reFps.FindStringSubmatch(stderr); m != nil {
		if f, _ := strconv.ParseFloat(m[1], 64); f > 0 {
			info.fps = int(math.Round(f))
		}
	}
	if m := reCodec.FindStringSubmatch(stderr); m != nil {
		info.codec = strings.ToLower(m[1])
	}
	if m := reVideo.FindStringSubmatch(stderr); m != nil {
		info.ancho, _ = strconv.Atoi(m[1])
		info.alto, _ = strconv.Atoi(m[2])
		// un video girado (celular) se guarda con un giro en la matriz: el tamaño mostrado es el ya girado
		if g := reGiro.FindStringSubmatch(stderr); g != nil {
			grados, _ := strconv.ParseFloat(g[1], 64)
			if math.Mod(math.Abs(grados), 180) == 90 {
				info.ancho, info.alto = info.alto, info.ancho
			}
		}
	}
	return info, nil
}

// resultadoCircular es lo que devuelve un intento de video circular.
type resultadoCircular struct {
	mp4      []byte
	segundos int
}

// Circular convierte un video (o GIF/webp animado) en un mp4 cuadrado de 480x480 para mandarlo como
// video circular: recorte centrado, H.264 baseline y audio AAC si el original lo tiene. Corta a 120 s.
// Devuelve también la duración del resultado en segundos. Si ffmpeg falla, prueba las reparaciones de
// la entrada (ver reintentarConPlanes).
func (h *Herramientas) Circular(ctx context.Context, video []byte) (mp4 []byte, segundos int, err error) {
	t, err := h.nuevoTrabajo(video)
	if err != nil {
		return nil, 0, err
	}
	defer t.borrar()
	res, err := reintentarConPlanes(ctx, h, t, "video circular", cartelCircular,
		func(t *trabajo) (resultadoCircular, error) { return h.circularIntento(ctx, t) })
	if err != nil {
		return nil, 0, err
	}
	return res.mp4, res.segundos, nil
}

// circularIntento arma el mp4 circular desde t.entrada. Los errores de ffmpeg salen sin cambiar, para
// que el reintento los reconozca como fallas de conversión.
func (h *Herramientas) circularIntento(ctx context.Context, t *trabajo) (resultadoCircular, error) {
	var cero resultadoCircular
	origen, err := h.sondear(ctx, t.entrada)
	if err != nil {
		return cero, err
	}
	t.n++
	salida := t.ruta(fmt.Sprintf("circular-%d.mp4", t.n))
	// el recorte es cuadrado y centrado: min(iw,ih) de los dos lados. Las comas van escapadas para ffmpeg.
	filtro := `crop=min(iw\,ih):min(iw\,ih),scale=480:480,fps=30,format=yuv420p`
	args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", t.entrada,
		"-t", strconv.Itoa(segundosCircular), "-map", "0:v:0", "-vf", filtro,
		"-c:v", "libx264", "-profile:v", "baseline", "-level:v", "3.1", "-pix_fmt", "yuv420p",
		"-preset", "veryfast", "-crf", "26"}
	if origen.audio {
		args = append(args, "-map", "0:a:0", "-c:a", "aac", "-b:a", "64k", "-ar", "44100", "-ac", "1")
	} else {
		args = append(args, "-an")
	}
	args = append(args, "-movflags", "+faststart", salida)
	_, stderr, err := h.correr(ctx, args...)
	if err != nil {
		if ctx.Err() != nil {
			return cero, ctx.Err()
		}
		return cero, fallo("ffmpeg no pudo armar el video circular", err, stderr)
	}
	mp4, err := os.ReadFile(salida)
	if err != nil {
		return cero, usuario("No se pudo armar el video circular: " + err.Error())
	}
	if len(mp4) == 0 {
		return cero, usuario("El video circular salió vacío.")
	}
	res, err := h.sondear(ctx, salida)
	if err != nil {
		return cero, err
	}
	return resultadoCircular{mp4: mp4, segundos: int(math.Round(res.segundos))}, nil
}

// Miniatura saca el primer cuadro del video como JPEG chico (lado máximo 320, unos 10 KB como mucho).
// Devuelve el JPEG y su tamaño.
func (h *Herramientas) Miniatura(ctx context.Context, video []byte) (datos []byte, ancho, alto int, err error) {
	t, err := h.nuevoTrabajo(video)
	if err != nil {
		return nil, 0, 0, err
	}
	defer t.borrar()
	salida := t.ruta("miniatura.jpg")
	// calidades de mjpeg de menor a mayor compresión (-q:v 2 a 31): se usa la primera que quepa
	for _, q := range []string{"4", "8", "12", "16", "22", "28"} {
		_, stderr, err := h.correr(ctx, "-v", "error", "-y", "-i", t.entrada, "-frames:v", "1",
			"-vf", "scale=320:320:force_original_aspect_ratio=decrease", "-q:v", q, salida)
		if err != nil {
			return nil, 0, 0, fallo("ffmpeg no pudo sacar la miniatura", err, stderr)
		}
		datos, err = os.ReadFile(salida)
		if err != nil {
			return nil, 0, 0, err
		}
		if len(datos) <= 10*1024 {
			break
		}
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("la miniatura salió dañada: %w", err)
	}
	return datos, cfg.Width, cfg.Height, nil
}

// Dimensiones devuelve el ancho, el alto (ya girados) y la duración en segundos de una imagen o video.
// Para un archivo solo de audio (un ogg) devuelve ancho y alto en 0 y la duración del audio.
func (h *Herramientas) Dimensiones(ctx context.Context, medio []byte) (ancho, alto int, segundos float64, err error) {
	t, err := h.nuevoTrabajo(medio)
	if err != nil {
		return 0, 0, 0, err
	}
	defer t.borrar()
	info, err := h.sondear(ctx, t.entrada)
	if err != nil {
		return 0, 0, 0, err
	}
	if info.ancho == 0 || info.alto == 0 {
		if info.audio && info.segundos > 0 {
			return 0, 0, info.segundos, nil
		}
		return 0, 0, 0, errors.New("el archivo no tiene imagen, video ni audio")
	}
	return info.ancho, info.alto, info.segundos, nil
}

// GifAMP4 convierte un GIF (o un video corto) en un MP4 mudo para mandarlo por WhatsApp como GIF
// (gifPlayback): sin audio, lado máximo 480 px (se conserva la proporción), como mucho 15 s, 20 fps,
// H.264 con yuv420p, dimensiones pares y +faststart. origen y destino son rutas de archivo.
func (h *Herramientas) GifAMP4(ctx context.Context, origen, destino string) error {
	filtro := "fps=20,scale='min(480,iw)':'min(480,ih)':force_original_aspect_ratio=decrease:flags=lanczos," +
		"crop=trunc(iw/2)*2:trunc(ih/2)*2"
	args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", origen,
		"-t", "15", "-an", "-vf", filtro,
		"-c:v", "libx264", "-profile:v", "baseline", "-level:v", "3.1", "-pix_fmt", "yuv420p",
		"-preset", "veryfast", "-crf", "28", "-movflags", "+faststart", destino}
	_, stderr, err := h.correr(ctx, args...)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fallo("ffmpeg no pudo convertir el GIF", err, stderr)
	}
	return nil
}
