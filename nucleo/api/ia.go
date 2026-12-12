package api

import (
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"
	"unicode/utf8"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/ia"
)

// Límites que valida la API (los mismos que muestra el panel).
const (
	maxMemoriaMensajes = 30
	maxNombreIA        = 40
	maxNombrePrompt    = 60
	maxTextoPrompt     = 4000
	maxPreguntaPanel   = 400
	usuarioPanel       = "panel"
	nombrePanel        = "vos"
)

// vistaIA es lo que devuelve GET /ia. Los nombres de campo son los que usa panel.js.
type vistaIA struct {
	Activo          bool              `json:"activo"`
	Nombre          string            `json:"nombre"`
	PromptActivo    string            `json:"prompt_activo"`
	MemoriaMensajes int               `json:"memoria_mensajes"`
	MemoriaMinutos  int               `json:"memoria_minutos"`
	LimiteDiario    int               `json:"limite_diario"`
	MaxTokens       int               `json:"max_tokens"`
	Temperatura     float64           `json:"temperatura"`
	Prompts         []vistaPrompt     `json:"prompts"`
	PromptPorChat   []vistaChatPrompt `json:"prompt_por_chat"`
	Claves          []vistaClave      `json:"claves"`
	Proveedores     []vistaProveedor  `json:"proveedores"`
}

// vistaChatPrompt es un chat con prompt propio. Nombre puede ir vacío (el panel muestra el JID).
type vistaChatPrompt struct {
	Chat   string `json:"chat"`
	Nombre string `json:"nombre"`
	Prompt string `json:"prompt"` // id del prompt
}

type vistaClave struct {
	ID          string `json:"id"`
	Proveedor   string `json:"proveedor"`
	Etiqueta    string `json:"etiqueta"`
	Clave       string `json:"clave"` // enmascarada
	Modelo      string `json:"modelo"`
	URLBase     string `json:"url_base"`
	Activa      bool   `json:"activa"`
	UltimoError string `json:"ultimo_error"`
	UltimoUso   string `json:"ultimo_uso"`
}

type vistaPrompt struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Texto  string `json:"texto"`
}

type vistaProveedor struct {
	ID               string `json:"id"`
	Nombre           string `json:"nombre"`
	URLBase          string `json:"url_base"`
	URLCrearClave    string `json:"url_crear_clave"`
	URLDocs          string `json:"url_docs"`
	ModeloPorDefecto string `json:"modelo_por_defecto"`
	PrefijoClave     string `json:"prefijo_clave"`
	Gratis           string `json:"gratis"`
}

func vistaDeClave(cl ia.Clave) vistaClave {
	return vistaClave{
		ID: cl.ID, Proveedor: cl.Proveedor, Etiqueta: cl.Etiqueta, Clave: cl.Clave,
		Modelo: cl.Modelo, URLBase: cl.URLBase, Activa: cl.Activa,
		UltimoError: cl.UltimoError, UltimoUso: cl.UltimoUso,
	}
}

func vistaDePrompt(p ia.Prompt) vistaPrompt {
	return vistaPrompt{ID: p.ID, Nombre: p.Nombre, Texto: p.Texto}
}

// vistaDeIA arma la respuesta de GET /ia (y de PUT /ia) a partir de la configuración (claves ya enmascaradas).
func vistaDeIA(c ia.Config) vistaIA {
	v := vistaIA{
		Activo: c.Activo, Nombre: c.Nombre, PromptActivo: c.PromptActivo,
		MemoriaMensajes: c.MemoriaMensajes, MemoriaMinutos: c.MemoriaMinutos,
		LimiteDiario: c.LimiteDiario, MaxTokens: c.MaxTokens, Temperatura: c.Temperatura,
		Prompts: []vistaPrompt{}, PromptPorChat: []vistaChatPrompt{}, Claves: []vistaClave{}, Proveedores: []vistaProveedor{},
	}
	for _, p := range c.Prompts {
		v.Prompts = append(v.Prompts, vistaDePrompt(p))
	}
	for chat, pc := range c.PromptPorChat {
		v.PromptPorChat = append(v.PromptPorChat, vistaChatPrompt{Chat: chat, Nombre: pc.Nombre, Prompt: pc.Prompt})
	}
	sort.Slice(v.PromptPorChat, func(i, j int) bool { return v.PromptPorChat[i].Chat < v.PromptPorChat[j].Chat })
	for _, cl := range c.Claves {
		v.Claves = append(v.Claves, vistaDeClave(cl))
	}
	for _, p := range ia.Proveedores() {
		v.Proveedores = append(v.Proveedores, vistaProveedor{
			ID: p.ID, Nombre: p.Nombre, URLBase: p.URLBase, URLCrearClave: p.URLCrearClave,
			URLDocs: p.URLDocs, ModeloPorDefecto: p.ModeloPorDefecto, PrefijoClave: p.PrefijoClave,
			Gratis: p.Gratis,
		})
	}
	return v
}

// sinIA responde 503 si el motor de IA no se armó (no debería pasar en el arranque normal).
func (s *servidor) sinIA(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.ia == nil {
			escribirError(w, http.StatusServiceUnavailable, "La IA no está disponible en esta versión.")
			return
		}
		h(w, r)
	}
}

// existeClave y existePrompt usan la configuración vigente para responder 404 a tiempo.
func (s *servidor) existeClave(id string) bool {
	for _, cl := range s.ia.Config().Claves {
		if cl.ID == id {
			return true
		}
	}
	return false
}

func (s *servidor) existePrompt(id string) bool {
	for _, p := range s.ia.Config().Prompts {
		if p.ID == id {
			return true
		}
	}
	return false
}

// errorIA responde un error de configuración: 400 con el texto del motor (ya está en español).
func errorIA(w http.ResponseWriter, err error) {
	escribirError(w, http.StatusBadRequest, err.Error())
}

// rutasIA registra los endpoints de IA. Todos pasan por sinIA.
func (s *servidor) rutasIA() {
	mux := s.mux

	// GET /ia: configuración con claves enmascaradas y lista de proveedores.
	mux.HandleFunc("GET /ia", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, vistaDeIA(s.ia.Config()))
	}))

	// PUT /ia: ajustes generales (todos opcionales). Responde la vista completa.
	mux.HandleFunc("PUT /ia", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Activo          *bool    `json:"activo"`
			Nombre          *string  `json:"nombre"`
			PromptActivo    *string  `json:"prompt_activo"`
			MemoriaMensajes *int     `json:"memoria_mensajes"`
			MemoriaMinutos  *int     `json:"memoria_minutos"`
			LimiteDiario    *int     `json:"limite_diario"`
			MaxTokens       *int     `json:"max_tokens"`
			Temperatura     *float64 `json:"temperatura"`
		}
		if !leerJSON(w, r, 16<<10, &c) {
			return
		}
		if c.Nombre != nil {
			n := strings.TrimSpace(*c.Nombre)
			if n == "" {
				escribirError(w, http.StatusBadRequest, "El asistente necesita un nombre.")
				return
			}
			if utf8.RuneCountInString(n) > maxNombreIA {
				escribirError(w, http.StatusBadRequest, "El nombre del asistente puede tener hasta 40 caracteres.")
				return
			}
		}
		if c.PromptActivo != nil && !s.existePrompt(*c.PromptActivo) {
			escribirError(w, http.StatusBadRequest, "No encontré ese prompt.")
			return
		}
		if c.MemoriaMensajes != nil && (*c.MemoriaMensajes < 1 || *c.MemoriaMensajes > maxMemoriaMensajes) {
			escribirError(w, http.StatusBadRequest, "Los mensajes recordados tienen que estar entre 1 y 30.")
			return
		}
		if c.MemoriaMinutos != nil && *c.MemoriaMinutos < 1 {
			escribirError(w, http.StatusBadRequest, "Los minutos de memoria tienen que ser 1 o más.")
			return
		}
		if c.LimiteDiario != nil && *c.LimiteDiario < 0 {
			escribirError(w, http.StatusBadRequest, "El límite diario no puede ser negativo (0 = sin límite).")
			return
		}
		if c.MaxTokens != nil && *c.MaxTokens < 1 {
			escribirError(w, http.StatusBadRequest, "El largo máximo tiene que ser 1 o más.")
			return
		}
		if c.Temperatura != nil && (*c.Temperatura < 0 || *c.Temperatura > 2) {
			escribirError(w, http.StatusBadRequest, "La temperatura tiene que estar entre 0 y 2.")
			return
		}
		err := s.ia.Ajustar(func(cfg *ia.Config) {
			if c.Activo != nil {
				cfg.Activo = *c.Activo
			}
			if c.Nombre != nil {
				cfg.Nombre = strings.TrimSpace(*c.Nombre)
			}
			if c.PromptActivo != nil {
				cfg.PromptActivo = *c.PromptActivo
			}
			if c.MemoriaMensajes != nil {
				cfg.MemoriaMensajes = *c.MemoriaMensajes
			}
			if c.MemoriaMinutos != nil {
				cfg.MemoriaMinutos = *c.MemoriaMinutos
			}
			if c.LimiteDiario != nil {
				cfg.LimiteDiario = *c.LimiteDiario
			}
			if c.MaxTokens != nil {
				cfg.MaxTokens = *c.MaxTokens
			}
			if c.Temperatura != nil {
				cfg.Temperatura = *c.Temperatura
			}
		})
		if err != nil {
			log.Printf("[api] PUT /ia: %v", err)
			escribirError(w, http.StatusInternalServerError, "No pude guardar la configuración de IA.")
			return
		}
		escribirJSON(w, http.StatusOK, vistaDeIA(s.ia.Config()))
	}))

	// POST /ia/claves: agrega una clave (queda al final de la prioridad).
	mux.HandleFunc("POST /ia/claves", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Proveedor string `json:"proveedor"`
			Etiqueta  string `json:"etiqueta"`
			Clave     string `json:"clave"`
			Modelo    string `json:"modelo"`
			URLBase   string `json:"url_base"`
		}
		if !leerJSON(w, r, 16<<10, &c) {
			return
		}
		cl, err := s.ia.AgregarClave(c.Proveedor, c.Etiqueta, c.Clave, c.Modelo, c.URLBase)
		if err != nil {
			errorIA(w, err)
			return
		}
		escribirJSON(w, http.StatusCreated, vistaDeClave(cl))
	}))

	// PUT /ia/claves/{id}: cambia los campos que vengan. posicion (base 0) reordena la prioridad.
	mux.HandleFunc("PUT /ia/claves/{id}", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var c struct {
			Etiqueta *string `json:"etiqueta"`
			Clave    *string `json:"clave"`
			Modelo   *string `json:"modelo"`
			URLBase  *string `json:"url_base"`
			Activa   *bool   `json:"activa"`
			Posicion *int    `json:"posicion"`
		}
		if !leerJSON(w, r, 16<<10, &c) {
			return
		}
		if !s.existeClave(id) {
			escribirError(w, http.StatusNotFound, "No encontré esa clave.")
			return
		}
		if c.Posicion != nil {
			if err := s.ia.MoverClave(id, *c.Posicion); err != nil {
				errorIA(w, err)
				return
			}
		}
		if c.Etiqueta != nil || c.Clave != nil || c.Modelo != nil || c.URLBase != nil || c.Activa != nil {
			if _, err := s.ia.EditarClave(id, c.Etiqueta, c.Clave, c.Modelo, c.URLBase, c.Activa); err != nil {
				errorIA(w, err)
				return
			}
		}
		for _, cl := range s.ia.Config().Claves {
			if cl.ID == id {
				escribirJSON(w, http.StatusOK, vistaDeClave(cl))
				return
			}
		}
		escribirError(w, http.StatusNotFound, "No encontré esa clave.")
	}))

	// DELETE /ia/claves/{id}
	mux.HandleFunc("DELETE /ia/claves/{id}", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !s.existeClave(id) {
			escribirError(w, http.StatusNotFound, "No encontré esa clave.")
			return
		}
		if err := s.ia.BorrarClave(id); err != nil {
			errorIA(w, err)
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// POST /ia/claves/{id}/probar: 200 {ok:true, ms} o 200 {ok:false, error} (la clave se marca con el motivo).
	mux.HandleFunc("POST /ia/claves/{id}/probar", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !s.existeClave(id) {
			escribirError(w, http.StatusNotFound, "No encontré esa clave.")
			return
		}
		ms, err := s.ia.ProbarClave(r.Context(), id)
		if err != nil {
			escribirJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"ok": true, "ms": ms})
	}))

	// GET /ia/claves/{id}/modelos -> {"modelos": [...]}
	mux.HandleFunc("GET /ia/claves/{id}/modelos", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !s.existeClave(id) {
			escribirError(w, http.StatusNotFound, "No encontré esa clave.")
			return
		}
		modelos, err := s.ia.Modelos(r.Context(), id)
		if err != nil {
			escribirError(w, http.StatusBadGateway, err.Error())
			return
		}
		if modelos == nil {
			modelos = []string{}
		}
		escribirJSON(w, http.StatusOK, map[string]any{"modelos": modelos})
	}))

	// PUT /ia/prompt-chat  body {chat, prompt}: asigna el prompt a ese chat; prompt vacío lo quita.
	// Responde la vista completa de IA.
	mux.HandleFunc("PUT /ia/prompt-chat", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Chat   string `json:"chat"`
			Prompt string `json:"prompt"`
		}
		if !leerJSON(w, r, 4<<10, &c) {
			return
		}
		jid, err := types.ParseJID(strings.TrimSpace(c.Chat))
		if err != nil || jid.User == "" || jid.Server == "" {
			escribirError(w, http.StatusBadRequest, "El chat no es válido.")
			return
		}
		prompt := strings.TrimSpace(c.Prompt)
		if prompt != "" && !s.existePrompt(prompt) {
			escribirError(w, http.StatusBadRequest, "No encontré ese prompt.")
			return
		}
		if err := s.ia.AsignarPromptChat(jid.ToNonAD().String(), prompt, ""); err != nil {
			errorIA(w, err)
			return
		}
		escribirJSON(w, http.StatusOK, vistaDeIA(s.ia.Config()))
	}))

	// POST /ia/prompts  body {nombre, texto}
	mux.HandleFunc("POST /ia/prompts", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Nombre string `json:"nombre"`
			Texto  string `json:"texto"`
		}
		if !leerJSON(w, r, 32<<10, &c) {
			return
		}
		if utf8.RuneCountInString(c.Nombre) > maxNombrePrompt || utf8.RuneCountInString(c.Texto) > maxTextoPrompt {
			escribirError(w, http.StatusBadRequest, "El nombre o el texto del prompt son demasiado largos.")
			return
		}
		p, err := s.ia.GuardarPrompt(ia.Prompt{Nombre: c.Nombre, Texto: c.Texto})
		if err != nil {
			errorIA(w, err)
			return
		}
		escribirJSON(w, http.StatusCreated, vistaDePrompt(p))
	}))

	// PUT /ia/prompts/{id}  body {nombre?, texto?}: los campos ausentes no cambian.
	mux.HandleFunc("PUT /ia/prompts/{id}", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var c struct {
			Nombre *string `json:"nombre"`
			Texto  *string `json:"texto"`
		}
		if !leerJSON(w, r, 32<<10, &c) {
			return
		}
		var actual *ia.Prompt
		for _, p := range s.ia.Config().Prompts {
			if p.ID == id {
				pc := p
				actual = &pc
				break
			}
		}
		if actual == nil {
			escribirError(w, http.StatusNotFound, "No encontré ese prompt.")
			return
		}
		if c.Nombre != nil {
			actual.Nombre = *c.Nombre
		}
		if c.Texto != nil {
			actual.Texto = *c.Texto
		}
		if utf8.RuneCountInString(actual.Nombre) > maxNombrePrompt || utf8.RuneCountInString(actual.Texto) > maxTextoPrompt {
			escribirError(w, http.StatusBadRequest, "El nombre o el texto del prompt son demasiado largos.")
			return
		}
		p, err := s.ia.GuardarPrompt(*actual)
		if err != nil {
			errorIA(w, err)
			return
		}
		escribirJSON(w, http.StatusOK, vistaDePrompt(p))
	}))

	// DELETE /ia/prompts/{id}
	mux.HandleFunc("DELETE /ia/prompts/{id}", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !s.existePrompt(id) {
			escribirError(w, http.StatusNotFound, "No encontré ese prompt.")
			return
		}
		if err := s.ia.BorrarPrompt(id); err != nil {
			errorIA(w, err)
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// POST /ia/probar  body {texto} -> {respuesta}. Usa el prompt en uso y el usuario "panel".
	mux.HandleFunc("POST /ia/probar", s.sinIA(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Texto string `json:"texto"`
		}
		if !leerJSON(w, r, 16<<10, &c) {
			return
		}
		texto := strings.TrimSpace(c.Texto)
		if texto == "" {
			escribirError(w, http.StatusBadRequest, "Escribí un mensaje primero.")
			return
		}
		if utf8.RuneCountInString(texto) > maxPreguntaPanel {
			escribirError(w, http.StatusBadRequest, "El mensaje puede tener hasta 400 caracteres.")
			return
		}
		respuesta, err := s.ia.Responder(r.Context(), "", usuarioPanel, nombrePanel, texto)
		if err != nil {
			var propio ia.ErrorUsuario
			if errors.As(err, &propio) {
				escribirError(w, http.StatusServiceUnavailable, propio.Texto)
				return
			}
			log.Printf("[api] POST /ia/probar: %v", err)
			escribirError(w, http.StatusInternalServerError, "No pude responder ahora.")
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"respuesta": respuesta})
	}))
}
