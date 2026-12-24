package medios

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
)

// Topes de .zz: lo que dura como mucho el video que se arma y cuánto se ve la portada.
const (
	SegundosUnirMax  = 10 * 60
	segundosPortada  = "0.1"
	filtroTamanoUnir = `scale=w='min(720,iw)':h='min(720,ih)':force_original_aspect_ratio=decrease,` +
		`scale=trunc(iw/2)*2:trunc(ih/2)*2,setsar=1,format=yuv420p`
)

// VideoDeImagenYAudio arma un mp4 con la imagen quieta mientras suena el audio. Devuelve también
// la duración en segundos.
func (h *Herramientas) VideoDeImagenYAudio(ctx context.Context, imagen, audio []byte) ([]byte, int, error) {
	t, err := h.nuevoTrabajo(imagen)
	if err != nil {
		return nil, 0, err
	}
	defer t.borrar()
	sonido := t.ruta("sonido")
	if err := os.WriteFile(sonido, audio, 0o600); err != nil {
		return nil, 0, err
	}
	info, err := h.sondear(ctx, sonido)
	if err != nil {
		return nil, 0, err
	}
	if !info.audio {
		return nil, 0, usuario("Ese archivo no tiene sonido.")
	}
	if info.segundos > SegundosUnirMax {
		return nil, 0, usuario("El audio es muy largo: el máximo son 10 minutos.")
	}
	// -t corta el bucle de la imagen justo donde termina el audio (-shortest se pasa varios segundos).
	duracion := info.segundos
	if duracion <= 0 {
		duracion = SegundosUnirMax
	}
	return h.armarMP4(ctx, t, "-loop", "1", "-framerate", "10", "-i", t.entrada, "-i", sonido,
		"-map", "0:v:0", "-map", "1:a:0", "-vf", filtroTamanoUnir, "-tune", "stillimage",
		"-t", strconv.FormatFloat(duracion, 'f', 2, 64), "-shortest")
}

// VideoConPortada pone la imagen como primer cuadro del video (es la que se ve antes de darle play).
// El sonido y la duración no cambian.
func (h *Herramientas) VideoConPortada(ctx context.Context, video, imagen []byte) ([]byte, int, error) {
	t, err := h.nuevoTrabajo(video)
	if err != nil {
		return nil, 0, err
	}
	defer t.borrar()
	portada := t.ruta("portada")
	if err := os.WriteFile(portada, imagen, 0o600); err != nil {
		return nil, 0, err
	}
	info, err := h.sondear(ctx, t.entrada)
	if err != nil {
		return nil, 0, err
	}
	if info.ancho == 0 || info.alto == 0 {
		return nil, 0, usuario("Ese archivo no es un video que pueda abrir.")
	}
	if info.segundos > SegundosUnirMax {
		return nil, 0, usuario("El video es muy largo: el máximo son 10 minutos.")
	}
	// La imagen se agranda hasta cubrir el cuadro del video y se recorta al centro.
	tam := fmt.Sprintf("%d:%d", info.ancho, info.alto)
	filtro := "[0:v]setpts=PTS-STARTPTS[v];[1:v]scale=" + tam + ":force_original_aspect_ratio=increase,crop=" + tam +
		"[p];[v][p]overlay=enable='lt(t," + segundosPortada + ")'," + filtroTamanoUnir + "[s]"
	return h.armarMP4(ctx, t, "-i", t.entrada, "-i", portada,
		"-filter_complex", filtro, "-map", "[s]", "-map", "0:a:0?")
}

// armarMP4 corre ffmpeg con las entradas dadas y los códecs que WhatsApp reproduce.
func (h *Herramientas) armarMP4(ctx context.Context, t *trabajo, args ...string) ([]byte, int, error) {
	salida := t.ruta("unido.mp4")
	todo := append([]string{"-y", "-hide_banner", "-loglevel", "error"}, args...)
	todo = append(todo, "-c:v", "libx264", "-profile:v", "main", "-preset", "veryfast", "-crf", "26",
		"-c:a", "aac", "-b:a", "128k", "-ar", "44100", "-ac", "2", "-movflags", "+faststart", salida)
	_, stderr, err := h.correr(ctx, todo...)
	if err != nil {
		if ctx.Err() != nil {
			return nil, 0, ctx.Err()
		}
		return nil, 0, fallo("ffmpeg no pudo unir los archivos", err, stderr)
	}
	mp4, err := os.ReadFile(salida)
	if err != nil {
		return nil, 0, fmt.Errorf("no se pudo leer el video unido: %w", err)
	}
	info, err := h.sondear(ctx, salida)
	if err != nil {
		return nil, 0, err
	}
	return mp4, int(math.Round(info.segundos)), nil
}
