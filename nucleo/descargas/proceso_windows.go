//go:build windows

package descargas

import (
	"os/exec"
	"strconv"
	"syscall"
)

// crearSinVentana es CREATE_NO_WINDOW: el proceso no abre consola.
const crearSinVentana = 0x08000000

// configurarArbol oculta la ventana de consola y, al cancelar, mata el proceso junto con sus hijos
// (yt-dlp lanza ffmpeg por su cuenta).
func configurarArbol(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: crearSinVentana}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		tk := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
		tk.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: crearSinVentana}
		_ = tk.Run()
		_ = cmd.Process.Kill() // por si taskkill no alcanzó
		return nil
	}
}
