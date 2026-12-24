// Package medios convierte imágenes y videos en stickers de WhatsApp, en stickers de texto y en
// videos circulares. Reproduce el comportamiento de sticker.js, circular.js, convertir.js y
// capa\sharp\index.js del bot de Node, pero usando ffmpeg (y golang.org/x/image para el texto).
package medios

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// Valores de config.json del bot de escritorio (secciones stickers y multimedia).
const (
	lado              = 512         // lado del sticker estático y del texto
	maxAnimado        = 1000 * 1024 // kbAnimadoMax: WhatsApp rechaza animados de más de ~1 MB
	maxConSonido      = 900 * 1024  // kbAudioStickerMax: límite del webp cuando trae audio
	audioPesado       = 250 * 1024  // si el ogg pasa de acá, se baja el bitrate
	segundosAnimado   = 15          // segundosAnimado: duración por defecto de un sticker animado
	segundosConSonido = 40          // segundosConSonido: tope del audio y del sticker con sonido
	letrasMax         = 300         // caracteres máximos de un sticker de texto
	margen            = 14          // lugar para el borde negro de las letras
	segundosCircular  = 120         // segundosCircularMax
	ladoCircular      = 480
	fpsCircular       = 30
)

// Herramientas agrupa la configuración de ffmpeg y de los stickers. Sus métodos no guardan estado
// entre llamadas: cada trabajo usa su propia subcarpeta temporal.
type Herramientas struct {
	FFmpeg     string   // ruta del ejecutable ffmpeg
	Entorno    []string // variables extra "CLAVE=valor" para el proceso (puede ser nil)
	Temp       string   // carpeta temporal (crear subcarpeta única por trabajo y borrarla al terminar)
	PackNombre string   // nombre del paquete de stickers (por defecto, el de sticker.js)
	PackAutor  string
	Fuente     string // ruta .ttf opcional; si está vacía, buscar en la lista de capa\sharp\index.js

	mu sync.RWMutex // protege PackNombre y PackAutor (FijarPaquete puede cambiarlos entre conversiones)
}

// FijarPaquete cambia el nombre y el autor de los stickers que se hagan desde ahora.
func (h *Herramientas) FijarPaquete(nombre, autor string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.PackNombre, h.PackAutor = nombre, autor
}

// ErrorUsuario es un error cuyo texto se le muestra tal cual al usuario de WhatsApp.
type ErrorUsuario struct{ Texto string }

func (e *ErrorUsuario) Error() string { return e.Texto }

func usuario(texto string) error { return &ErrorUsuario{Texto: texto} }

// ejecutable devuelve la ruta de ffmpeg, o "ffmpeg" si no se configuró ninguna.
func (h *Herramientas) ejecutable() string {
	if h.FFmpeg == "" {
		return "ffmpeg"
	}
	return h.FFmpeg
}

// paquete devuelve el nombre y el autor del paquete, con los de config.json del escritorio si faltan.
func (h *Herramientas) paquete() (nombre, autor string) {
	h.mu.RLock()
	nombre, autor = h.PackNombre, h.PackAutor
	h.mu.RUnlock()
	if nombre == "" {
		nombre = "Stickers de Mika"
	}
	if autor == "" {
		autor = "Mika"
	}
	return nombre, autor
}

// correr ejecuta ffmpeg sin shell y devuelve lo que escribió por stdout y por stderr.
func (h *Herramientas) correr(ctx context.Context, args ...string) ([]byte, string, error) {
	cmd := exec.CommandContext(ctx, h.ejecutable(), args...)
	cmd.Env = append(os.Environ(), h.Entorno...)
	ocultarVentana(cmd)
	var salida, errores bytes.Buffer
	cmd.Stdout = &salida
	cmd.Stderr = &errores
	err := cmd.Run()
	return salida.Bytes(), errores.String(), err
}

// fallo arma el error de un ffmpeg que no terminó bien, con la cola de su stderr para saber por qué.
func fallo(contexto string, err error, stderr string) error {
	return fmt.Errorf("%s: %w: %s", contexto, err, cola(stderr, 300))
}

// cola devuelve los últimos n caracteres del texto, sin espacios sobrantes.
func cola(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// trabajo es la subcarpeta temporal de una operación, con el medio de entrada ya guardado.
type trabajo struct {
	dir     string
	entrada string
	n       int // contador para nombres de salida únicos dentro de la carpeta
	// sinMezcla: la entrada tiene transparencia que cambia; cada cuadro del webp reemplaza al anterior
	sinMezcla bool
}

// nuevoTrabajo crea una subcarpeta única dentro de h.Temp y guarda el medio de entrada. Quien lo
// llama tiene que hacer `defer t.borrar()`: la carpeta se borra siempre.
func (h *Herramientas) nuevoTrabajo(medio []byte) (*trabajo, error) {
	dir, err := os.MkdirTemp(h.Temp, "medios-")
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear la carpeta temporal: %w", err)
	}
	t := &trabajo{dir: dir, entrada: filepath.Join(dir, "entrada")}
	if err := os.WriteFile(t.entrada, medio, 0o600); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("no se pudo guardar el archivo temporal: %w", err)
	}
	return t, nil
}

// ruta devuelve la ruta de un archivo dentro de la carpeta del trabajo.
func (t *trabajo) ruta(nombre string) string { return filepath.Join(t.dir, nombre) }

// borrar quita la carpeta del trabajo con todo lo que tenga adentro.
func (t *trabajo) borrar() { os.RemoveAll(t.dir) }

// errorSinEjecucion indica si ffmpeg no pudo arrancar (no es solo un código de salida distinto de cero).
func errorSinEjecucion(err error) bool {
	var salida *exec.ExitError
	return err != nil && !errors.As(err, &salida)
}
