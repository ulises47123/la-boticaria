package medios

import (
	"context"
	"errors"
	"log"
	"os/exec"
	"regexp"
	"strings"
)

// Carteles que se le muestran al usuario cuando ninguna de las tres formas sirve.
const (
	cartelSticker  = "No pude convertir ese video en sticker, probé tres formas distintas. Probá con otro video o mandalo de nuevo."
	cartelCircular = "No pude convertir ese video en video circular, probé tres formas distintas. Probá con otro video o mandalo de nuevo."
)

// bsfCabecera es el filtro que reescribe la cabecera de color del video sin recodificarlo (plan B),
// por códec. Los videos de WhatsApp traen el espacio de color "reserved", que el ffmpeg del celular no acepta.
var bsfCabecera = map[string]string{
	"h264": "h264_metadata=matrix_coefficients=1:colour_primaries=1:transfer_characteristics=1",
	"hevc": "hevc_metadata=matrix_coefficients=1:colour_primaries=1:transfer_characteristics=1",
}

// filtroLimpio es el filtro del plan C: 720 px de ancho como mucho, 30 fps y yuv420p. Las comas de min()
// van escapadas para ffmpeg; por eso es un raw string.
const filtroLimpio = `scale=trunc(min(iw\,720)/2)*2:-2,fps=30,format=yuv420p`

// reRuta encuentra rutas de archivo en un mensaje de ffmpeg, para no escribirlas en el log.
var reRuta = regexp.MustCompile(`[A-Za-z]:[\\/]\S*|/\S+`)

// reintentarConPlanes corre `intento` sobre la entrada del trabajo. Si ffmpeg falla, prueba en orden:
// plan A (el original), plan B (reescribir la cabecera de color sin recodificar) y plan C (recodificar a
// un mp4 limpio). El plan C parte del archivo del plan B si este se pudo hacer. Los errores que no son de
// ffmpeg (ErrorUsuario, contexto cancelado, ffmpeg que no arranca) no se reintentan: salen tal cual.
// Si el plan C también falla por ffmpeg, devuelve usuario(cartel). `que` nombra la conversión en el log.
func reintentarConPlanes[T any](ctx context.Context, h *Herramientas, t *trabajo, que, cartel string,
	intento func(*trabajo) (T, error)) (T, error) {
	var cero T
	res, err := intento(t)
	if err == nil {
		return res, nil
	}
	if !esFalloFFmpeg(ctx, err) {
		return cero, err
	}
	log.Printf("[medios] %s: plan A falló (%s), probando plan B", que, motivoCorto(err))

	codec, aplicoB, err := h.repararCabecera(ctx, t)
	switch {
	case err != nil && !esFalloFFmpeg(ctx, err):
		return cero, err
	case err != nil:
		log.Printf("[medios] %s: plan B falló (%s), probando plan C", que, motivoCorto(err))
	case !aplicoB:
		log.Printf("[medios] %s: plan B no aplica al códec %q, probando plan C", que, codec)
	default:
		res, err = intento(t)
		if err == nil {
			log.Printf("[medios] %s: funcionó el plan B", que)
			return res, nil
		}
		if !esFalloFFmpeg(ctx, err) {
			return cero, err
		}
		log.Printf("[medios] %s: plan B falló (%s), probando plan C", que, motivoCorto(err))
	}

	if err := h.recodificarLimpio(ctx, t); err != nil {
		if !esFalloFFmpeg(ctx, err) {
			return cero, err
		}
		log.Printf("[medios] %s: plan C falló (%s)", que, motivoCorto(err))
		return cero, usuario(cartel)
	}
	res, err = intento(t)
	if err == nil {
		log.Printf("[medios] %s: funcionó el plan C", que)
		return res, nil
	}
	if !esFalloFFmpeg(ctx, err) {
		return cero, err
	}
	log.Printf("[medios] %s: plan C falló (%s)", que, motivoCorto(err))
	return cero, usuario(cartel)
}

// esFalloFFmpeg indica si el error es de un ffmpeg que corrió y terminó mal: lo único que una
// reparación puede arreglar. No cuentan los errores del usuario ni la cancelación del contexto.
func esFalloFFmpeg(ctx context.Context, err error) bool {
	if err == nil || ctx.Err() != nil {
		return false
	}
	var eu *ErrorUsuario
	if errors.As(err, &eu) {
		return false
	}
	var salida *exec.ExitError
	return errors.As(err, &salida)
}

// motivoCorto resume un error de ffmpeg en una línea corta para el log: prefiere la línea que dice
// qué pasó y quita las rutas.
func motivoCorto(err error) string {
	lineas := strings.Split(err.Error(), "\n")
	motivo := strings.TrimSpace(lineas[len(lineas)-1])
	for _, l := range lineas {
		if strings.Contains(l, "Invalid") || strings.Contains(l, "rror") {
			motivo = strings.TrimSpace(l)
			break
		}
	}
	motivo = reRuta.ReplaceAllString(motivo, "<ruta>")
	if r := []rune(motivo); len(r) > 120 {
		motivo = string(r[:120])
	}
	return motivo
}

// repararCabecera es el plan B: reescribe la cabecera de color del video sin recodificarlo y apunta
// t.entrada al archivo nuevo (el original queda en la carpeta del trabajo). Devuelve el códec del video
// y si el plan se aplicó: solo aplica a h264 y hevc.
func (h *Herramientas) repararCabecera(ctx context.Context, t *trabajo) (codec string, aplicado bool, err error) {
	info, err := h.sondear(ctx, t.entrada)
	if err != nil {
		return "", false, err
	}
	bsf, ok := bsfCabecera[info.codec]
	if !ok {
		return info.codec, false, nil
	}
	salida := t.ruta("limpio.mp4")
	_, stderr, err := h.correr(ctx, "-y", "-v", "error", "-i", t.entrada,
		"-map", "0:v:0", "-map", "0:a?", "-c", "copy", "-bsf:v", bsf, salida)
	if err != nil {
		if ctx.Err() != nil {
			return info.codec, false, ctx.Err()
		}
		return info.codec, false, fallo("ffmpeg no pudo reescribir la cabecera del video", err, stderr)
	}
	t.entrada = salida
	return info.codec, true, nil
}

// recodificarLimpio es el plan C: recodifica la entrada a un mp4 limpio (mpeg4 y aac, 720 px como mucho,
// 30 fps) y apunta t.entrada a él.
func (h *Herramientas) recodificarLimpio(ctx context.Context, t *trabajo) error {
	salida := t.ruta("limpio2.mp4")
	_, stderr, err := h.correr(ctx, "-y", "-v", "error", "-fflags", "+genpts+discardcorrupt",
		"-err_detect", "ignore_err", "-i", t.entrada, "-map", "0:v:0", "-map", "0:a?",
		"-vf", filtroLimpio, "-c:v", "mpeg4", "-q:v", "3", "-c:a", "aac", "-b:a", "96k", "-ac", "2", salida)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fallo("ffmpeg no pudo recodificar el video", err, stderr)
	}
	t.entrada = salida
	return nil
}
