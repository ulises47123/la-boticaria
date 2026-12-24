package api

import (
	"net/http"

	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/descargas"
)

// Cuenta de X (CONTRATO-CUENTA-X.md). Las cookies nunca salen por aquí: solo se dice si hay sesión, el
// @usuario y si venció.

// estadoCuentaXJSON es la respuesta de GET /cuenta-x y de POST /cuenta-x/ajustes.
type estadoCuentaXJSON struct {
	Sesion         bool   `json:"sesion"`
	Usuario        string `json:"usuario"`
	Vencida        bool   `json:"vencida"`
	Quien          string `json:"quien"`
	VxTwitter      bool   `json:"vxtwitter"`
	SensibleGrupos bool   `json:"sensible_grupos"`
	SesionTikTok   bool   `json:"sesion_tiktok"`
}

// rutasCuentaX registra GET /cuenta-x y POST /cuenta-x/ajustes.
func (s *servidor) rutasCuentaX() {
	s.mux.HandleFunc("GET /cuenta-x", func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, s.estadoCuentaX())
	})

	// POST /cuenta-x/ajustes: cuerpo parcial {"quien"?, "vxtwitter"?, "sensible_grupos"?}.
	s.mux.HandleFunc("POST /cuenta-x/ajustes", func(w http.ResponseWriter, r *http.Request) {
		var cambio bot.CambioCuentaX
		if !leerJSON(w, r, 4<<10, &cambio) {
			return
		}
		if _, err := s.bot.CambiarAjustesCuentaX(cambio); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.estadoCuentaX())
	})
}

// estadoCuentaX junta la sesión (carpeta de la cuenta) y los ajustes (config.json).
func (s *servidor) estadoCuentaX() estadoCuentaXJSON {
	sesion := descargas.LeerEstadoCuentaX(s.opc.CarpetaCuentaX, descargas.RutaVencida(s.opc.Carpeta))
	ajustes := s.bot.AjustesCuentaX()
	return estadoCuentaXJSON{
		Sesion:         sesion.Sesion,
		Usuario:        sesion.Usuario,
		Vencida:        sesion.Vencida,
		Quien:          ajustes.Quien,
		VxTwitter:      ajustes.VxTwitter,
		SensibleGrupos: ajustes.SensibleGrupos,
		SesionTikTok:   sesion.TikTok,
	}
}
