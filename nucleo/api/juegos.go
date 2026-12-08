package api

import (
	"encoding/json"
	"io"
	"net/http"

	"laboticaria/nucleo/juegos"
)

// juegoJSON es un comando de juegos para el panel, con su estado encendido.
type juegoJSON struct {
	ID          string   `json:"id"`
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion"`
	Ejemplo     string   `json:"ejemplo"`
	Alias       []string `json:"alias"`
	Categoria   string   `json:"categoria"`
	PorDefecto  bool     `json:"por_defecto"`
	SoloGrupos  bool     `json:"solo_grupos"`
	SoloAdmins  bool     `json:"solo_admins"`
	Encendido   bool     `json:"encendido"`
}

// estadoJuegos arma GET /juegos: lista, ajustes (formato ajustes.json) y avisos.
func (s *servidor) estadoJuegos() (map[string]any, error) {
	lista := []juegoJSON{}
	for _, i := range juegos.Lista() {
		alias := i.Alias
		if alias == nil {
			alias = []string{}
		}
		lista = append(lista, juegoJSON{ID: i.ID, Nombre: i.Nombre, Descripcion: i.Descripcion, Ejemplo: i.Ejemplo,
			Alias: alias, Categoria: i.Categoria, PorDefecto: i.PorDefecto, SoloGrupos: i.SoloGrupos,
			SoloAdmins: i.SoloAdmins, Encendido: s.bot.JuegoEncendido(i.ID)})
	}
	datos, err := s.juegos.AjustesJSON()
	if err != nil {
		return nil, err
	}
	avisos := s.juegos.Avisos()
	if avisos == nil {
		avisos = []string{}
	}
	return map[string]any{"lista": lista, "ajustes": json.RawMessage(datos), "avisos": avisos}, nil
}

// sinJuegos responde 503 si el motor de juegos no se pudo abrir.
func (s *servidor) sinJuegos(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.juegos == nil {
			escribirError(w, http.StatusServiceUnavailable, "los juegos no están disponibles (revisá la carpeta juegos)")
			return
		}
		h(w, r)
	}
}

// rutasJuegos registra GET /juegos y PUT /juegos/ajustes.
func (s *servidor) rutasJuegos() {
	s.mux.HandleFunc("GET /juegos", s.sinJuegos(func(w http.ResponseWriter, r *http.Request) {
		salida, err := s.estadoJuegos()
		if err != nil {
			escribirError(w, http.StatusInternalServerError, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, salida)
	}))

	// PUT /juegos/ajustes: cuerpo con el formato de ajustes.json. Un valor no válido -> 400, no cambia nada.
	s.mux.HandleFunc("PUT /juegos/ajustes", s.sinJuegos(func(w http.ResponseWriter, r *http.Request) {
		datos, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			escribirError(w, http.StatusBadRequest, "el cuerpo es demasiado grande o no se pudo leer")
			return
		}
		if len(datos) == 0 {
			escribirError(w, http.StatusBadRequest, "falta el cuerpo JSON")
			return
		}
		if err := s.juegos.PonerAjustesJSON(datos); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		salida, err := s.estadoJuegos()
		if err != nil {
			escribirError(w, http.StatusInternalServerError, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, salida)
	}))
}
