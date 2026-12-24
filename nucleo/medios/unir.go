package medios

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"time"
)

// Topes de .zz: lo que dura como mucho el video que se arma y cuánto se ve la portada.
const (
	SegundosUnirMax  = 10 * 60
	segundosPortada  = "0.1"
	filtroTamanoUnir = `scale=w='min(720,iw)':h='min(720,ih)':force_original_aspect_ratio=decrease,` +
		`scale=trunc(iw/2)*2:trunc(ih/2)*2,setsar=1,format=yuv420p`
)

const (
	// fpsUnir son los cuadros por segundo del video de imagen quieta: pocos para armarlo rápido, y
	// suficientes para que dure lo mismo que el audio (se pasa 0,2 s como mucho).
	fpsUnir = 5
	// segundosCuadro es lo único que se codifica de la imagen: después ese pedazo se repite copiado,
	// así armar un video largo no cuesta más que uno corto. Cada repetición empieza en un cuadro
	// clave, que es adonde se puede adelantar.
	segundosCuadro = 10
)

// Tramo es la parte del audio que pidió quien usa .z. Con Fijo en false no pidió nada y se saca solo
// el silencio del principio.
type Tramo struct {
	Desde, Hasta float64 // en segundos; Hasta 0 = hasta el final
	Fijo         bool
}

// Duracion dice cuánto queda de un audio de total segundos (total 0 = no se sabe).
func (t Tramo) Duracion(total float64) float64 {
	fin := total
	if t.Hasta > 0 && (total <= 0 || t.Hasta < total) {
		fin = t.Hasta
	}
	return max(0, fin-t.Desde)
}

// VideoDeImagenYAudio arma un mp4 con la imagen quieta mientras suena el tramo del audio. Devuelve
// también la duración en segundos.
func (h *Herramientas) VideoDeImagenYAudio(ctx context.Context, imagen, audio []byte, tramo Tramo) ([]byte, int, error) {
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
	antes := time.Now()
	duracion := info.segundos
	if tramo.Fijo {
		if info.segundos > 0 && tramo.Desde >= info.segundos {
			return nil, 0, usuario("El tiempo elegido está después del final del audio.")
		}
		duracion = tramo.Duracion(info.segundos)
	}
	if duracion > SegundosUnirMax {
		return nil, 0, usuario("El audio es muy largo: el máximo son 10 minutos.")
	}
	if !tramo.Fijo {
		tramo.Desde = h.silencioInicial(ctx, sonido)
		if duracion > 0 {
			duracion = max(0, duracion-tramo.Desde)
		}
	}
	deteccion := time.Since(antes)
	// -t corta el bucle justo donde termina el audio (-shortest se pasa varios segundos).
	if duracion <= 0 {
		duracion = SegundosUnirMax
	}
	antes = time.Now()
	// La imagen se decodifica y se achica una sola vez; loop repite ese cuadro.
	fps := strconv.Itoa(fpsUnir)
	cuadros := strconv.Itoa(min(segundosCuadro*fpsUnir, int(math.Ceil(duracion*fpsUnir))))
	pedazo := t.ruta("pedazo.mp4")
	args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", t.entrada, "-map", "0:v:0",
		"-vf", filtroTamanoUnir + ",loop=loop=-1:size=1,setpts=N/" + fps + "/TB", "-r", fps,
		"-frames:v", cuadros, "-g", strconv.Itoa(segundosCuadro * fpsUnir), "-bf", "0", "-tune", "stillimage"}
	args = append(append(args, codificarVideo...), pedazo)
	if _, stderr, err := h.correr(ctx, args...); err != nil {
		if ctx.Err() != nil {
			return nil, 0, ctx.Err()
		}
		return nil, 0, fallo("ffmpeg no pudo preparar la imagen", err, stderr)
	}
	args = []string{"-stream_loop", "-1", "-i", pedazo}
	if tramo.Desde > 0 {
		args = append(args, "-ss", strconv.FormatFloat(tramo.Desde, 'f', 3, 64))
	}
	args = append(args, "-i", sonido, "-map", "0:v:0", "-map", "1:a:0",
		"-t", strconv.FormatFloat(duracion, 'f', 2, 64), "-shortest", "-c:v", "copy")
	codecAudio := codificarAudio
	if info.aacCopiable {
		codecAudio = []string{"-c:a", "copy"}
	}
	mp4, seg, err := h.armarMP4(ctx, t, append(args, codecAudio...)...)
	log.Printf("[medios] zz: detección %v (desde %.2f s, elegido=%v), armado %v (audio copiado=%v)",
		deteccion.Round(time.Millisecond), tramo.Desde, tramo.Fijo,
		time.Since(antes).Round(time.Millisecond), info.aacCopiable)
	return mp4, seg, err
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
	return h.armarMP4(ctx, t, slices.Concat([]string{"-i", t.entrada, "-i", portada,
		"-filter_complex", filtro, "-map", "[s]", "-map", "0:a:0?"}, codificarVideo, codificarAudio)...)
}

// codificarVideo deja la imagen en H.264.
var codificarVideo = []string{"-c:v", "libx264", "-profile:v", "main", "-preset", "veryfast", "-crf", "26"}

// codificarAudio deja el audio en AAC. El codificador rápido tarda la mitad en el celular.
var codificarAudio = []string{"-c:a", "aac", "-aac_coder", "fast", "-b:a", "128k", "-ar", "44100", "-ac", "2"}

// armarMP4 corre ffmpeg con las entradas dadas y los códecs que WhatsApp reproduce.
func (h *Herramientas) armarMP4(ctx context.Context, t *trabajo, args ...string) ([]byte, int, error) {
	salida := t.ruta("unido.mp4")
	todo := append([]string{"-y", "-hide_banner", "-loglevel", "error"}, args...)
	todo = append(todo, "-movflags", "+faststart", salida)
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
