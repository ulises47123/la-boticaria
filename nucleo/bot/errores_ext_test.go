package bot_test

import (
	"errors"
	"fmt"
	"testing"

	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/medios"
)

func TestMapeoDeErroresDeUsuario(t *testing.T) {
	casos := []struct {
		nombre string
		err    error
		quiero string
		ok     bool
	}{
		{"bot.ErrorUsuario", bot.ErrorUsuario{Texto: "hola"}, "hola", true},
		{"bot.ErrorUsuario envuelto", fmt.Errorf("x: %w", bot.ErrorUsuario{Texto: "hola"}), "hola", true},
		{"medios.ErrorUsuario (puntero)", &medios.ErrorUsuario{Texto: "de medios"}, "de medios", true},
		{"medios.ErrorUsuario envuelto", fmt.Errorf("y: %w", &medios.ErrorUsuario{Texto: "envuelto"}), "envuelto", true},
		{"error común", errors.New("ffmpeg murió"), "", false},
		{"nil", nil, "", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			texto, ok := bot.TextoUsuario(c.err)
			if ok != c.ok || texto != c.quiero {
				t.Fatalf("TextoUsuario(%v) = (%q, %v); quiero (%q, %v)", c.err, texto, ok, c.quiero, c.ok)
			}
		})
	}
}
