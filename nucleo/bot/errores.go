package bot

import (
	"errors"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/medios"
)

// ErrorUsuario es un error cuyo Texto se muestra tal cual al usuario.
type ErrorUsuario struct{ Texto string }

func (e ErrorUsuario) Error() string { return e.Texto }

// textoUsuario devuelve el texto para el usuario si el error lo trae: bot.ErrorUsuario,
// descargas.ErrorUsuario (las descargas) o *medios.ErrorUsuario (las conversiones), envueltos o no.
func textoUsuario(err error) (string, bool) {
	var propio ErrorUsuario
	if errors.As(err, &propio) {
		return propio.Texto, true
	}
	var deDescargas descargas.ErrorUsuario
	if errors.As(err, &deDescargas) {
		return deDescargas.Texto, true
	}
	var deMedios *medios.ErrorUsuario
	if errors.As(err, &deMedios) && deMedios != nil {
		return deMedios.Texto, true
	}
	var deIA ia.ErrorUsuario
	if errors.As(err, &deIA) {
		return deIA.Texto, true
	}
	return "", false
}
