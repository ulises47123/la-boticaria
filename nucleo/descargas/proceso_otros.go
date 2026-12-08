//go:build !windows

package descargas

import (
	"os/exec"
	"syscall"
)

// configurarArbol pone el proceso en su propio grupo y, al cancelar, mata el grupo entero (con los hijos).
func configurarArbol(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
}
