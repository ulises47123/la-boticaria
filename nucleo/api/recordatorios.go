// Rutas de los recordatorios pendientes: listar todos (con su chat y su texto) y borrar uno. Crearlos es por
// WhatsApp (.recordar o la IA). Sin el servicio abierto responden 503.
package api

import (
	"net/http"
	"strings"
	"time"

	"laboticaria/nucleo/recordatorios"
)

// Recordatorios es lo que la API necesita de los recordatorios. Lo cumple *recordatorios.Servicio. Las
// dos últimas funciones son las de la parte del respaldo.
type Recordatorios interface {
	Todos() []recordatorios.Recordatorio
	Borrar(id, quien string, dueno bool) (recordatorios.Recordatorio, error)
	ExportarJSON() ([]byte, error)
	PonerJSON(datos []byte) error
}

// vistaRecordatorio es un pendiente en GET /recordatorios. Chat y Creador son JID; ChatCorto es lo que muestra
// el panel («Grupo …1234» o «Chat …1234»).
type vistaRecordatorio struct {
	ID            string `json:"id"`
	Chat          string `json:"chat"`
	ChatCorto     string `json:"chat_corto"`
	Creador       string `json:"creador"`
	NombreCreador string `json:"nombre_creador"`
	Texto         string `json:"texto"`
	Vence         string `json:"vence"`
	Creado        string `json:"creado"`
	Intentos      int    `json:"intentos"`
}

// sinRecordatorios responde 503 si el servicio de recordatorios no se pudo abrir.
func (s *servidor) sinRecordatorios(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.recordatorios == nil {
			escribirError(w, http.StatusServiceUnavailable, "Los recordatorios no están disponibles (revisá la carpeta de datos).")
			return
		}
		h(w, r)
	}
}

// chatCorto abrevia un JID de chat para mostrarlo: grupo o chat privado, con los últimos cuatro dígitos.
func chatCorto(chat string) string {
	usuario, servidor, _ := strings.Cut(chat, "@")
	if len(usuario) > 4 {
		usuario = usuario[len(usuario)-4:]
	}
	if servidor == "g.us" {
		return "Grupo …" + usuario
	}
	return "Chat …" + usuario
}

// rutasRecordatorios registra GET /recordatorios y DELETE /recordatorios/{id}.
func (s *servidor) rutasRecordatorios() {
	// GET /recordatorios -> {"recordatorios": [...]}, por hora de vencimiento.
	s.mux.HandleFunc("GET /recordatorios", s.sinRecordatorios(func(w http.ResponseWriter, r *http.Request) {
		lista := []vistaRecordatorio{}
		for _, rec := range s.recordatorios.Todos() {
			lista = append(lista, vistaRecordatorio{ID: rec.ID, Chat: rec.Chat, ChatCorto: chatCorto(rec.Chat),
				Creador: rec.Creador, NombreCreador: rec.NombreCreador, Texto: rec.Texto,
				Vence: rec.Vence.Local().Format(time.RFC3339), Creado: rec.Creado.Local().Format(time.RFC3339),
				Intentos: rec.Intentos})
		}
		escribirJSON(w, http.StatusOK, map[string]any{"recordatorios": lista})
	}))

	// DELETE /recordatorios/{id}: la API es del dueño, así que puede borrar cualquiera.
	s.mux.HandleFunc("DELETE /recordatorios/{id}", s.sinRecordatorios(func(w http.ResponseWriter, r *http.Request) {
		if _, err := s.recordatorios.Borrar(r.PathValue("id"), "", true); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))
}
