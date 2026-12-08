//go:build windows

package medios

import (
	"os/exec"
	"syscall"
)

// ocultarVentana evita que ffmpeg abra una ventana de consola cada vez que corre.
func ocultarVentana(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
