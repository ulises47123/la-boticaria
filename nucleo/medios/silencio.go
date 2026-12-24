package medios

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"math"
	"os"
	"os/exec"
	"time"
)

// Detección del silencio inicial de .zz.
const (
	// umbralSonidoDB es el volumen (RMS, en dBFS) desde el que hay sonido. El ruido de fondo leve de
	// una grabación queda cerca de -55/-60 dB; -45 lo deja afuera sin comerse una entrada suave.
	umbralSonidoDB = -45.0
	// ventanasSeguidas son las ventanas de 10 ms seguidas que tienen que pasar el umbral: así un clic
	// suelto al empezar a grabar no cuenta.
	ventanasSeguidas = 3
	silencioMinimo   = 0.3  // con menos silencio que esto no se recorta
	margenSilencio   = 0.05 // lo que se deja antes del primer sonido
	hzDeteccion      = 16000
)

// silencioInicial devuelve cuántos segundos sacar del principio del audio: 0 si no hay un silencio
// apreciable, si es todo silencio o si no se puede saber. Lee el audio decodificado a medida que sale
// y corta ffmpeg apenas aparece el sonido.
func (h *Herramientas) silencioInicial(ctx context.Context, ruta string) float64 {
	ctx, cancelar := context.WithTimeout(ctx, time.Minute)
	defer cancelar()
	cmd := exec.CommandContext(ctx, h.ejecutable(), "-v", "error", "-nostdin", "-i", ruta, "-map", "0:a:0",
		"-ac", "2", "-ar", "16000", "-af", "highpass=f=60", "-f", "s16le", "pipe:1")
	cmd.Env = append(os.Environ(), h.Entorno...)
	ocultarVentana(cmd)
	salida, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return 0
	}
	inicio := primerSonido(bufio.NewReaderSize(salida, 32<<10))
	cancelar() // ya se sabe: no hace falta decodificar el resto
	_ = cmd.Wait()
	if inicio < silencioMinimo {
		return 0
	}
	return inicio - margenSilencio
}

// primerSonido recorre PCM s16le estéreo de 16 kHz y devuelve el segundo donde empieza el sonido, o
// -1 si no aparece.
func primerSonido(r io.Reader) float64 {
	const muestras = hzDeteccion / 100 * 2 // 10 ms de los dos canales
	minimo := math.Pow(32768*math.Pow(10, umbralSonidoDB/20), 2)
	ventana := make([]byte, muestras*2)
	seguidas := 0
	for n := 0; ; n++ {
		if _, err := io.ReadFull(r, ventana); err != nil {
			return -1
		}
		energia := 0.0
		for i := 0; i < len(ventana); i += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(ventana[i:])))
			energia += v * v
		}
		if energia/muestras < minimo {
			seguidas = 0
			continue
		}
		if seguidas++; seguidas == ventanasSeguidas {
			return float64(n-ventanasSeguidas+1) / 100
		}
	}
}
