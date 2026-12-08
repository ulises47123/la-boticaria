//go:build !windows

package medios

import "os/exec"

// ocultarVentana no hace nada fuera de Windows: no hay ventana de consola que ocultar.
func ocultarVentana(cmd *exec.Cmd) {}
