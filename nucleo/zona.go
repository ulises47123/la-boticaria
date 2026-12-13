package main

import (
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	_ "time/tzdata" // base de zonas propia: no depende de que el celular la tenga donde Go la busca
)

// configurarZona pone la zona horaria del celular. En Android Go arranca siempre en UTC (no hay
// /etc/localtime), y los recordatorios, la fecha que ve la IA y los registros saldrían corridos.
// Orden: variable TZ, propiedad persist.sys.timezone. Si nada sirve, queda como estaba.
func configurarZona() {
	if runtime.GOOS != "android" {
		return
	}
	nombre := strings.TrimSpace(os.Getenv("TZ"))
	if nombre == "" {
		if out, err := exec.Command("getprop", "persist.sys.timezone").Output(); err == nil {
			nombre = strings.TrimSpace(string(out))
		}
	}
	if nombre == "" {
		return
	}
	zona, err := time.LoadLocation(nombre)
	if err != nil {
		log.Printf("zona horaria %q: %v", nombre, err)
		return
	}
	time.Local = zona
}
