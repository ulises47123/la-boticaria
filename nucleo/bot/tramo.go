package bot

// Tramo del audio de .z: ".z 0:40" (desde ahí) o ".z 0:40 1:10" (solo eso). Se guarda en el join,
// junto al audio, así que se borra con él.

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/medios"
)

// archivoTramo guarda "desde hasta" en segundos.
const archivoTramo = "tramo"

const (
	textoTramoFormato  = "No entendí el tiempo. Escribilo como minutos:segundos, por ejemplo *.z 0:40* (desde ahí) o *.z 0:40 1:10* (solo ese tramo)."
	textoTramoOrden    = "El final tiene que ser después del inicio, por ejemplo *.z 0:40 1:10*."
	textoTramoSinAudio = "El tiempo es para un audio: respondé un audio o una nota de voz con *.z 0:40*."
)

// patronTiempo es m:ss, mm:ss o h:mm:ss, con espacios opcionales alrededor de los dos puntos. Cada
// parte necesita sus dos puntos, así que dos tiempos separados por un espacio no se confunden.
const patronTiempo = `(\d{1,2}(?:\s*:\s*\d{2}){1,2})`

var reTramo = regexp.MustCompile(`(?i)^` + patronTiempo +
	`(?:(?:\s*[-–—]\s*|\s*hasta\s*|\s*a\s*|\s+)` + patronTiempo + `)?$`)

// segundosDe lee un tiempo ya separado por reTramo.
func segundosDe(tiempo string) (float64, bool) {
	partes := strings.Split(tiempo, ":")
	total := 0
	for i, p := range partes {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || i > 0 && n > 59 {
			return 0, false
		}
		total = total*60 + n
	}
	return float64(total), true
}

// leerTramo interpreta lo que sigue a .z. Si no sirve, devuelve qué responder.
func leerTramo(texto string) (medios.Tramo, string) {
	m := reTramo.FindStringSubmatch(strings.TrimSpace(texto))
	if m == nil {
		return medios.Tramo{}, textoTramoFormato
	}
	desde, ok := segundosDe(m[1])
	if !ok {
		return medios.Tramo{}, textoTramoFormato
	}
	t := medios.Tramo{Desde: desde, Fijo: true}
	if m[2] != "" {
		if t.Hasta, ok = segundosDe(m[2]); !ok {
			return medios.Tramo{}, textoTramoFormato
		}
		if t.Hasta <= t.Desde {
			return medios.Tramo{}, textoTramoOrden
		}
	}
	return t, ""
}

// marca escribe segundos como m:ss o h:mm:ss.
func marca(segundos float64) string {
	s := int(segundos)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// piezaSonido devuelve la pieza con sonido que haya guardada, o "".
func piezaSonido(piezas map[string]bool) string {
	switch {
	case piezas[piezaNota]:
		return piezaNota
	case piezas[piezaAudio]:
		return piezaAudio
	}
	return ""
}

func nombreSonido(pieza string) string {
	if pieza == piezaNota {
		return "la nota de voz"
	}
	return "el audio"
}

// siguiente dice qué hacer después de guardar un audio.
func siguiente(piezas map[string]bool) string {
	if piezas[piezaImagen] {
		return "Ya está todo: mandá .zz"
	}
	return "Ahora mandá .z con la imagen."
}

// ponerTramo valida el tramo contra la duración del audio y lo guarda. Devuelve la confirmación o,
// si no se puede usar, el aviso (y no guarda nada).
func (b *Bot) ponerTramo(carpeta, pieza string, datos []byte, t medios.Tramo) (confirmacion, aviso string, err error) {
	total := 0.0
	if conv, errConv := b.conversor(); errConv == nil {
		ctx, cancelar := context.WithTimeout(context.Background(), tiempoDescarga)
		defer cancelar()
		if _, _, s, errDim := conv.Dimensiones(ctx, datos); errDim == nil {
			total = s
		} else {
			log.Printf("[bot] join: no pude medir el audio: %v", errDim)
		}
	}
	nota := ""
	if total > 0 {
		if t.Desde >= total {
			return "", "El audio dura " + marca(total) + ": elegí un inicio anterior.", nil
		}
		if t.Hasta > total {
			t.Hasta = 0
			nota = " El audio dura " + marca(total) + ", así que va hasta el final."
		}
	}
	valor := strconv.FormatFloat(t.Desde, 'f', -1, 64) + " " + strconv.FormatFloat(t.Hasta, 'f', -1, 64)
	if err := os.WriteFile(filepath.Join(carpeta, archivoTramo), []byte(valor), 0o600); err != nil {
		return "", "", err
	}
	confirmacion = "Guardé " + nombreSonido(pieza) + " desde " + marca(t.Desde)
	if t.Hasta > 0 {
		confirmacion += " hasta " + marca(t.Hasta)
	}
	return confirmacion + "." + nota + " " + siguiente(piezasDe(carpeta)), "", nil
}

// cambiarTramo atiende ".z 0:40" sin archivo, con un audio ya guardado.
func (b *Bot) cambiarTramo(e *events.Message, carpeta, pieza string, t medios.Tramo, problema string) string {
	if problema != "" {
		b.responder(e, problema)
		return "uso"
	}
	datos, err := os.ReadFile(filepath.Join(carpeta, pieza))
	if err != nil {
		return b.fallo(e, textoJoinGuardaFall, err)
	}
	confirmacion, aviso, err := b.ponerTramo(carpeta, pieza, datos, t)
	if err != nil {
		return b.fallo(e, textoJoinGuardaFall, err)
	}
	if aviso != "" {
		b.responder(e, aviso)
		return "uso"
	}
	if err := b.tocar(carpeta); err != nil {
		return b.fallo(e, textoJoinGuardaFall, err)
	}
	b.responder(e, confirmacion)
	return "ok"
}

// tramoGuardado lee el tramo elegido; sin archivo, el tramo automático.
func tramoGuardado(carpeta string) medios.Tramo {
	datos, err := os.ReadFile(filepath.Join(carpeta, archivoTramo))
	if err != nil {
		return medios.Tramo{}
	}
	t := medios.Tramo{Fijo: true}
	if _, err := fmt.Sscan(string(datos), &t.Desde, &t.Hasta); err != nil {
		return medios.Tramo{}
	}
	return t
}
