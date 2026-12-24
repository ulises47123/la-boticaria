package medios

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
)

// Tope de duración de .a: 15 minutos a 128 kb/s son unos 14 MB, que entran como audio de WhatsApp.
const segundosMp3 = 15 * 60

// Mp3 saca solo el sonido de un video o un audio y lo devuelve como MP3 estándar (MPEG-1 capa III,
// 44,1 kHz, estéreo, 128 kb/s constantes, ID3v2.3), que abre cualquier reproductor. Devuelve también
// la duración en segundos.
func (h *Herramientas) Mp3(ctx context.Context, medio []byte) ([]byte, int, error) {
	t, err := h.nuevoTrabajo(medio)
	if err != nil {
		return nil, 0, err
	}
	defer t.borrar()
	origen, err := h.sondear(ctx, t.entrada)
	if err != nil {
		return nil, 0, err
	}
	if !origen.audio {
		return nil, 0, usuario("Ese video no tiene sonido.")
	}
	salida := t.ruta("audio.mp3")
	_, stderr, err := h.correr(ctx, "-y", "-hide_banner", "-loglevel", "error", "-i", t.entrada,
		"-map", "0:a:0", "-vn", "-t", strconv.Itoa(segundosMp3),
		"-c:a", "libmp3lame", "-b:a", "128k", "-ar", "44100", "-ac", "2", "-id3v2_version", "3", salida)
	if err != nil {
		if ctx.Err() != nil {
			return nil, 0, ctx.Err()
		}
		return nil, 0, fallo("ffmpeg no pudo sacar el sonido", err, stderr)
	}
	datos, err := os.ReadFile(salida)
	if err != nil {
		return nil, 0, fmt.Errorf("no se pudo leer el mp3: %w", err)
	}
	info, err := h.sondear(ctx, salida)
	if err != nil {
		return nil, 0, err
	}
	return datos, int(math.Round(info.segundos)), nil
}
