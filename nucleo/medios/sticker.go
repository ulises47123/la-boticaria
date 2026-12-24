package medios

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"image/png"
	"math"
	"os"
	"strconv"
)

// filtroSticker es el de sharp en sticker.js: encaja la imagen en 512x512 con fondo transparente.
const filtroSticker = "scale=512:512:force_original_aspect_ratio=decrease:flags=lanczos,format=rgba," +
	"pad=512:512:(ow-iw)/2:(oh-ih)/2:color=0x00000000"

// Constantes del escritorio para elegir el tamaño y los fps de un sticker animado.
var ladosFluidos = []int{512, 384, 320, 256, 192} // tamaños que se prueban, del más grande al más chico
const (
	fpsPrueba     = 10 // las muestras se codifican a 10 fps para medir cuánto pesa un cuadro
	muestraSeg    = 3  // trozo del video que se codifica para estimar el peso total
	fpsMaxSticker = 30
)

// StickerDeImagen convierte una imagen (jpg, png, webp...) en un sticker estático de 512x512 con
// fondo transparente. Respeta la orientación del EXIF; si es un webp animado, sale el primer cuadro.
func (h *Herramientas) StickerDeImagen(ctx context.Context, imagen []byte) ([]byte, error) {
	t, err := h.nuevoTrabajo(imagen)
	if err != nil {
		return nil, err
	}
	defer t.borrar()
	salida := t.ruta("sticker.webp")
	_, stderr, err := h.correr(ctx, "-y", "-i", t.entrada, "-vf", filtroSticker,
		"-frames:v", "1", "-c:v", "libwebp", "-q:v", "85", salida)
	if err != nil {
		return nil, fallo("ffmpeg no pudo convertir la imagen en sticker", err, stderr)
	}
	webp, err := os.ReadFile(salida)
	if err != nil {
		return nil, err
	}
	return h.conMetadatos(webp, "")
}

func itoa(n int) string { return strconv.Itoa(n) }

// filtroAnimado arma el filtro de un cuadro: recorte de barras (si hay), fps, escala y transparencia.
func filtroAnimado(recorte string, fps, lado int) string {
	previo := ""
	if recorte != "" {
		previo = recorte + ","
	}
	return fmt.Sprintf("%sfps=%d,scale=%d:%d:force_original_aspect_ratio=decrease:flags=lanczos,format=rgba,"+
		"pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=0x00000000", previo, fps, lado, lado, lado, lado)
}

// codificacion son los parámetros de una pasada de ffmpeg que hace un WebP animado.
type codificacion struct {
	inicio, segundos float64
	recorte          string
	fps, q, lado     int
	nivel            int // compression_level de libwebp
	circulo          bool
}

// codificar hace una pasada de ffmpeg y devuelve el WebP animado sin metadatos.
func (h *Herramientas) codificar(ctx context.Context, t *trabajo, c codificacion) ([]byte, error) {
	t.n++
	salida := t.ruta(fmt.Sprintf("salida-%d.webp", t.n))
	args := []string{"-y", "-ss", fmtSeg(c.inicio), "-i", t.entrada}
	var filtro []string
	if c.circulo {
		// el círculo es una máscara fija que pasa a ser la transparencia de cada cuadro
		mascara, err := t.mascaraCircular(c.lado)
		if err != nil {
			return nil, err
		}
		previo := ""
		if c.recorte != "" {
			previo = c.recorte + ","
		}
		args = append(args, "-i", mascara)
		filtro = []string{"-filter_complex", fmt.Sprintf(`[0:v]%scrop=min(iw\,ih):min(iw\,ih),fps=%d,`+
			"scale=%d:%d:flags=lanczos,format=rgba[v];[1:v]format=gray[m];[v][m]alphamerge", previo, c.fps, c.lado, c.lado)}
	} else {
		filtro = []string{"-vf", filtroAnimado(c.recorte, c.fps, c.lado)}
	}
	args = append(append(args, "-t", fmtSeg(c.segundos), "-an"), filtro...)
	args = append(args, "-fps_mode", "passthrough", "-c:v", "libwebp", "-loop", "0", "-q:v", fmt.Sprint(c.q),
		"-compression_level", fmt.Sprint(c.nivel), "-preset", "default", "-threads", "4", salida)
	_, stderr, err := h.correr(ctx, args...)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fallo("ffmpeg no pudo armar el sticker animado", err, stderr)
	}
	return os.ReadFile(salida)
}

// fpsMinimo es lo mínimo de fps que se le pide a cada duración antes de achicar la imagen:
// corto = muy fluido. Medio segundo de margen: un corte de "5 s" suele durar 5,05 s.
func fpsMinimo(segundos float64) int {
	switch {
	case segundos <= 5.5:
		return 24
	case segundos <= 10.5:
		return 20
	case segundos <= 20.5:
		return 15
	case segundos <= 30.5:
		return 12
	}
	return 8
}

// elegirFluido elige el sticker más fluido que entra en maxBytes: para cada tamaño mide cuánto pesa
// un cuadro (muestras al 15 %, 50 % y 85 % del video) y calcula cuántos fps entran. Se queda con el
// tamaño más grande que llega a fpsMin y usa ahí todos los fps que entren (hasta fpsMax). En el
// tamaño más chico se acepta lo que entre (mínimo 3 fps). Igual que elegirFluido en sticker.js, pero
// el peso se mide con el EXIF ya agregado (sound-sha256 si `sonido` no es vacío), que es lo que WhatsApp recibe.
// Devuelve el webp final, con metadatos.
func (h *Herramientas) elegirFluido(ctx context.Context, t *trabajo, segundos float64, recorte, sonido string,
	maxBytes, fpsMin, fpsMax int, circulo bool) ([]byte, error) {
	muestra := math.Min(muestraSeg, segundos)
	var inicios []float64
	for _, f := range []float64{0.15, 0.5, 0.85} {
		inicios = append(inicios, math.Max(0, math.Min(segundos*f-muestra/2, segundos-muestra)))
	}
	presupuesto := float64(maxBytes) * 0.93 // margen: la versión final no pesa exactamente lo estimado
	fpsQueEntran := func(porCuadro float64) int {
		d := porCuadro * segundos
		if d <= 0 {
			return math.MaxInt32
		}
		return int(math.Floor(presupuesto / d))
	}
	type medida struct {
		lado      int
		porCuadro float64
	}
	var ref *medida // último tamaño medido
	for idx, lado := range ladosFluidos {
		ultimo := idx == len(ladosFluidos)-1
		q := 40
		if lado >= 384 {
			q = 45
		}
		// atajo: achicar baja el peso por cuadro MENOS que la superficie, así que si ni con esta cuenta
		// optimista llega a fpsMin, el tamaño seguro no sirve y no hace falta medirlo
		if ref != nil && !ultimo {
			r := float64(lado) / float64(ref.lado)
			if fpsQueEntran(ref.porCuadro*r*r) < fpsMin {
				continue
			}
		}
		bytes := 0
		for _, inicio := range inicios {
			b, err := h.codificar(ctx, t, codificacion{inicio: inicio, segundos: muestra, recorte: recorte,
				fps: fpsPrueba, q: q, lado: lado, nivel: 2, circulo: circulo})
			if err != nil {
				return nil, err
			}
			bytes += len(b)
		}
		porCuadro := float64(bytes) / (fpsPrueba * muestra * float64(len(inicios)))
		ref = &medida{lado: lado, porCuadro: porCuadro}
		fps := min(fpsMax, fpsQueEntran(porCuadro))
		if fps < fpsMin && !ultimo {
			continue
		}
		fps = max(3, fps)
		// la final; si se pasa, se bajan los fps en proporción a lo que sobró (hasta dos veces)
		for intento := 0; intento < 3; intento++ {
			webp, err := h.codificar(ctx, t, codificacion{segundos: segundos, recorte: recorte,
				fps: fps, q: q, lado: lado, nivel: 4, circulo: circulo})
			if err != nil {
				return nil, err
			}
			if t.sinMezcla {
				if webp, err = sinRastro(webp); err != nil {
					return nil, err
				}
			}
			final, err := h.conMetadatos(webp, sonido)
			if err != nil {
				return nil, err
			}
			if len(final) <= maxBytes {
				return final, nil
			}
			otro := max(3, int(math.Floor(float64(fps)*float64(maxBytes)*0.95/float64(len(final)))))
			if otro >= fps {
				break
			}
			fps = otro
		}
	}
	return nil, usuario("El video es demasiado pesado para un sticker, probá con uno más corto.")
}

// StickerAnimado convierte un video o GIF en un sticker animado. `segundos` es el tope de duración;
// si es <= 0 se usa el automático del escritorio (15 s). Se mira lo que dura el video de verdad y
// sus fps originales. Recorta las barras negras si las hay y elige tamaño y fps para entrar en 1 MB.
func (h *Herramientas) StickerAnimado(ctx context.Context, video []byte, segundos int) ([]byte, error) {
	tope := float64(segundos)
	if segundos <= 0 {
		tope = segundosAnimado
	}
	t, err := h.nuevoTrabajo(video)
	if err != nil {
		return nil, err
	}
	defer t.borrar()
	return reintentarConPlanes(ctx, h, t, "sticker animado", cartelSticker,
		func(t *trabajo) ([]byte, error) { return h.animadoIntento(ctx, t, tope) })
}

// animadoIntento arma el sticker animado desde t.entrada: quita las barras negras, mira la duración real
// del video y elige tamaño y fps para entrar en 1 MB.
func (h *Herramientas) animadoIntento(ctx context.Context, t *trabajo, tope float64) ([]byte, error) {
	recorte, err := h.barrasNegras(ctx, t, tope)
	if err != nil {
		return nil, err
	}
	orig, err := h.sondear(ctx, t.entrada)
	if err != nil {
		return nil, err
	}
	dura := tope
	if orig.segundos > 0 {
		dura = math.Min(tope, orig.segundos)
	}
	return h.elegirFluido(ctx, t, dura, recorte, "", maxAnimado, fpsMinimo(dura), min(fpsMaxSticker, orig.fps), false)
}

// audio saca el audio del video como ogg/opus mono a 48 kHz, hasta `segundosMax` s. Sube o baja el
// bitrate (40, 32 o 24 kb/s) según el peso. Devuelve el ogg y su duración real en segundos.
func (h *Herramientas) audio(ctx context.Context, t *trabajo, segundosMax float64) ([]byte, float64, error) {
	salida := t.ruta("audio.ogg")
	codificarKbps := func(kbps int) ([]byte, error) {
		_, _, err := h.correr(ctx, "-y", "-i", t.entrada, "-vn", "-t", fmtSeg(segundosMax),
			"-c:a", "libopus", "-b:a", fmt.Sprintf("%dk", kbps), "-ac", "1", "-ar", "48000",
			"-avoid_negative_ts", "make_zero", salida)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, usuario("El video no tiene audio, o no se pudo convertir.")
		}
		return os.ReadFile(salida)
	}
	datos, err := codificarKbps(40)
	if err != nil {
		return nil, 0, err
	}
	for _, kbps := range []int{32, 24} {
		if len(datos) <= audioPesado {
			break
		}
		if datos, err = codificarKbps(kbps); err != nil {
			return nil, 0, err
		}
	}
	if len(datos) == 0 {
		return nil, 0, usuario("El video no tiene audio para el sticker.")
	}
	info, err := h.sondear(ctx, salida)
	if err != nil {
		return nil, 0, err
	}
	return datos, info.segundos, nil
}

// StickerConSonido arma el sticker animado con sonido: el audio (hasta 40 s) manda la duración y la
// animación dura lo mismo, sin bucle. Devuelve el webp (con sound-sha256 en el EXIF) y el ogg.
// Si el audio falla (por ejemplo, el video es mudo), falla todo.
func (h *Herramientas) StickerConSonido(ctx context.Context, video []byte) (webp []byte, ogg []byte, err error) {
	return h.StickerConSonidoRecortado(ctx, video, Recorte{})
}

// StickerConSonidoRecortado es StickerConSonido con los recortes de /sa -c, -l y -f (se pueden combinar).
func (h *Herramientas) StickerConSonidoRecortado(ctx context.Context, video []byte, r Recorte) (webp []byte, ogg []byte, err error) {
	t, err := h.nuevoTrabajo(video)
	if err != nil {
		return nil, nil, err
	}
	defer t.borrar()
	res, err := reintentarConPlanes(ctx, h, t, "sticker con sonido", cartelSticker,
		func(t *trabajo) (resultadoSonido, error) { return h.sonidoIntento(ctx, t, r) })
	if err != nil {
		return nil, nil, err
	}
	return res.webp, res.ogg, nil
}

// resultadoSonido es lo que devuelve un intento de sticker con sonido.
type resultadoSonido struct{ webp, ogg []byte }

// sonidoIntento arma el sticker con sonido desde t.entrada: saca el audio, quita las barras y elige
// tamaño y fps para entrar en el límite. El audio se saca de nuevo en cada intento.
func (h *Herramientas) sonidoIntento(ctx context.Context, t *trabajo, r Recorte) (resultadoSonido, error) {
	ogg, segundos, err := h.audio(ctx, t, segundosConSonido)
	if err != nil {
		return resultadoSonido{}, err
	}
	orig, err := h.sondear(ctx, t.entrada)
	if err != nil {
		return resultadoSonido{}, err
	}
	// con -l manda el dibujo: las barras negras no se miran
	var recorte string
	if r.Rectangulo {
		recorte, err = h.buscarRectangulo(ctx, t, orig, segundos)
	} else {
		recorte, err = h.barrasNegras(ctx, t, segundos)
	}
	if err != nil {
		return resultadoSonido{}, err
	}
	circulo := r.Circulo
	if r.SinFondo {
		// el intermedio ya sale recortado, sin fondo y, con -c, dentro del círculo
		if t, err = h.sinFondo(ctx, t, orig, segundos, recorte, r.Rectangulo, r.Circulo); err != nil {
			return resultadoSonido{}, err
		}
		recorte, circulo = "", false
	}
	sum := sha256.Sum256(ogg)
	// a un video de pocos fps (el de .zz) no se lo achica buscando una fluidez que no tiene
	webp, err := h.elegirFluido(ctx, t, segundos, recorte, base64.StdEncoding.EncodeToString(sum[:]),
		maxConSonido, min(fpsMinimo(segundos), orig.fps), min(fpsMaxSticker, orig.fps), circulo)
	if err != nil {
		return resultadoSonido{}, err
	}
	return resultadoSonido{webp: webp, ogg: ogg}, nil
}

// StickerAImagen convierte un sticker (webp) en PNG con transparencia, primer cuadro si es animado.
// Devuelve también si el webp era animado.
func (h *Herramientas) StickerAImagen(ctx context.Context, webp []byte) (pngBytes []byte, animado bool, err error) {
	animado, err = tieneAnimacion(webp)
	if err != nil {
		return nil, false, usuario("La imagen del sticker salió dañada.")
	}
	entrada := webp
	if animado {
		if entrada, err = primerCuadro(webp); err != nil {
			return nil, false, usuario("La imagen del sticker salió dañada.")
		}
	}
	t, err := h.nuevoTrabajo(entrada)
	if err != nil {
		return nil, false, err
	}
	defer t.borrar()
	salida := t.ruta("imagen.png")
	_, _, err = h.correr(ctx, "-v", "error", "-y", "-i", t.entrada, "-frames:v", "1", salida)
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		return nil, false, usuario("No se pudo convertir el sticker en imagen.")
	}
	pngBytes, err = os.ReadFile(salida)
	if err != nil || len(pngBytes) == 0 {
		return nil, false, usuario("No se pudo convertir el sticker en imagen.")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(pngBytes))
	if err != nil || cfg.Width == 0 || cfg.Height == 0 {
		return nil, false, usuario("La imagen del sticker salió dañada.")
	}
	return pngBytes, animado, nil
}
