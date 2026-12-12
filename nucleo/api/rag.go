// Rutas de "Mis notas" (RAG): bases de notas, asignación por chat, fuentes, notas y la prueba de una
// pregunta. Todas pasan por sinRAG: sin la base abierta responden 503.
package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"laboticaria/nucleo/ia"
)

// Límites del RAG (los mismos que muestra el panel).
const (
	maxArchivoRAG    = 10 << 20  // por archivo
	maxPeticionRAG   = 100 << 20 // todo el formulario de una subida
	maxTextoNotaRAG  = 4000
	maxNombreBaseRAG = 60
	maxPreguntaRAG   = 400
	usuarioPruebaRAG = "panel"
	nombrePruebaRAG  = "vos"
	topKMaximoRAG    = 10
	maxArchivosRAG   = 20
	cuerpoConfigRAG  = 16 << 10
)

// AjustesNotas son los ajustes generales de "Mis notas" (config del RAG sin bases ni asignaciones).
type AjustesNotas struct {
	Activo           bool
	TopK             int
	ClaveEmbeddings  string
	ModeloEmbeddings string
}

// BaseNotas es una base de notas (colección de fuentes).
type BaseNotas struct {
	ID     string
	Nombre string
}

// ChatBase es un chat con su base asignada. Nombre es el nombre del chat recordado (puede ir vacío).
type ChatBase struct {
	Chat   string
	Base   string
	Nombre string
}

// FuenteNotas es una fuente indexada: un archivo, o las notas sueltas (tipo "nota").
type FuenteNotas struct {
	ID         string
	Nombre     string
	Tipo       string
	Base       string
	Creado     time.Time
	Fragmentos int
	Bytes      int64
}

// HallazgoNotas es un fragmento encontrado para una pregunta.
type HallazgoNotas struct {
	FuenteID string
	Fuente   string
	Texto    string
	Puntaje  float64
}

// Notas es lo que la API necesita del RAG. Lo implementa el puente de main.go sobre el paquete rag.
type Notas interface {
	Config() AjustesNotas
	Ajustar(a AjustesNotas) error
	Bases() []BaseNotas
	ChatsConBase() []ChatBase
	CrearBase(nombre string) (BaseNotas, error)
	RenombrarBase(id, nombre string) error
	BorrarBase(id string) error
	AsignarBase(chat, base, nombreChat string) error
	Fuentes(base string) []FuenteNotas
	Importar(base, nombre string, datos []byte) (FuenteNotas, error)
	AgregarNota(base, texto string) (FuenteNotas, error)
	Borrar(fuenteID string) error
	Buscar(ctx context.Context, base, pregunta string, ahora time.Time) ([]HallazgoNotas, error)
}

// sinRAG responde 503 si "Mis notas" no se pudo abrir (revisá la carpeta rag).
func (s *servidor) sinRAG(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.notas == nil {
			escribirError(w, http.StatusServiceUnavailable, "Mis notas no está disponible (revisá la carpeta rag).")
			return
		}
		h(w, r)
	}
}

// vistaRAG es GET /rag. Los nombres de campo son los que usa panel.js.
type vistaRAG struct {
	Activo           bool             `json:"activo"`
	TopK             int              `json:"top_k"`
	ClaveEmbeddings  string           `json:"clave_embeddings"`
	ModeloEmbeddings string           `json:"modelo_embeddings"`
	Bases            []vistaBase      `json:"bases"`
	Chats            []vistaChatBase  `json:"chats"`
	Fuentes          []vistaFuenteRAG `json:"fuentes"`
}

type vistaBase struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Fuentes int    `json:"fuentes"`
}

type vistaChatBase struct {
	Chat   string `json:"chat"`
	Base   string `json:"base"`
	Nombre string `json:"nombre"`
}

type vistaFuenteRAG struct {
	ID         string `json:"id"`
	Nombre     string `json:"nombre"`
	Tipo       string `json:"tipo"`
	Base       string `json:"base"`
	Creado     string `json:"creado"`
	Fragmentos int    `json:"fragmentos"`
	Bytes      int64  `json:"bytes"`
}

func aVistaFuente(f FuenteNotas) vistaFuenteRAG {
	return vistaFuenteRAG{ID: f.ID, Nombre: f.Nombre, Tipo: f.Tipo, Base: f.Base,
		Creado: f.Creado.Format(time.RFC3339), Fragmentos: f.Fragmentos, Bytes: f.Bytes}
}

// vistaDeRAG arma GET /rag: ajustes, bases (con cuántas fuentes tienen), asignaciones y todas las fuentes.
func (s *servidor) vistaDeRAG() vistaRAG {
	a := s.notas.Config()
	v := vistaRAG{Activo: a.Activo, TopK: a.TopK, ClaveEmbeddings: a.ClaveEmbeddings, ModeloEmbeddings: a.ModeloEmbeddings,
		Bases: []vistaBase{}, Chats: []vistaChatBase{}, Fuentes: []vistaFuenteRAG{}}
	for _, base := range s.notas.Bases() {
		v.Bases = append(v.Bases, vistaBase{ID: base.ID, Nombre: base.Nombre, Fuentes: len(s.notas.Fuentes(base.ID))})
	}
	for _, c := range s.notas.ChatsConBase() {
		v.Chats = append(v.Chats, vistaChatBase{Chat: c.Chat, Base: c.Base, Nombre: c.Nombre})
	}
	for _, f := range s.notas.Fuentes("") {
		v.Fuentes = append(v.Fuentes, aVistaFuente(f))
	}
	return v
}

// rutasRAG registra los endpoints de "Mis notas".
func (s *servidor) rutasRAG() {
	mux := s.mux

	// GET /rag: ajustes, bases, chats con base y fuentes.
	mux.HandleFunc("GET /rag", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, s.vistaDeRAG())
	}))

	// PUT /rag {activo, top_k, clave_embeddings, modelo_embeddings}: cambia los ajustes generales.
	mux.HandleFunc("PUT /rag", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Activo           bool   `json:"activo"`
			TopK             int    `json:"top_k"`
			ClaveEmbeddings  string `json:"clave_embeddings"`
			ModeloEmbeddings string `json:"modelo_embeddings"`
		}
		if !leerJSON(w, r, cuerpoConfigRAG, &c) {
			return
		}
		if c.TopK < 1 || c.TopK > topKMaximoRAG {
			escribirError(w, http.StatusBadRequest, fmt.Sprintf("Los fragmentos por respuesta van de 1 a %d.", topKMaximoRAG))
			return
		}
		if err := s.notas.Ajustar(AjustesNotas{Activo: c.Activo, TopK: c.TopK,
			ClaveEmbeddings: strings.TrimSpace(c.ClaveEmbeddings), ModeloEmbeddings: strings.TrimSpace(c.ModeloEmbeddings)}); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.vistaDeRAG())
	}))

	// POST /rag/bases {nombre} -> {id, nombre}
	mux.HandleFunc("POST /rag/bases", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Nombre string `json:"nombre"`
		}
		if !leerJSON(w, r, cuerpoConfigRAG, &c) {
			return
		}
		base, err := s.notas.CrearBase(strings.TrimSpace(c.Nombre))
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"id": base.ID, "nombre": base.Nombre})
	}))

	// PUT /rag/bases/{id} {nombre}: renombra una base.
	mux.HandleFunc("PUT /rag/bases/{id}", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Nombre string `json:"nombre"`
		}
		if !leerJSON(w, r, cuerpoConfigRAG, &c) {
			return
		}
		if err := s.notas.RenombrarBase(r.PathValue("id"), strings.TrimSpace(c.Nombre)); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.vistaDeRAG())
	}))

	// DELETE /rag/bases/{id}: borra la base con sus fuentes (la base personal no se borra).
	mux.HandleFunc("DELETE /rag/bases/{id}", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		if err := s.notas.BorrarBase(r.PathValue("id")); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.vistaDeRAG())
	}))

	// PUT /rag/chat {chat, base, nombre}: asigna la base al chat ("" la quita).
	mux.HandleFunc("PUT /rag/chat", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Chat   string `json:"chat"`
			Base   string `json:"base"`
			Nombre string `json:"nombre"`
		}
		if !leerJSON(w, r, cuerpoConfigRAG, &c) {
			return
		}
		if strings.TrimSpace(c.Chat) == "" {
			escribirError(w, http.StatusBadRequest, "Falta el chat.")
			return
		}
		if err := s.notas.AsignarBase(strings.TrimSpace(c.Chat), c.Base, strings.TrimSpace(c.Nombre)); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.vistaDeRAG())
	}))

	// POST /rag/fuentes (multipart: campo "base" y uno o varios "archivo", de hasta 10 MB c/u).
	// Responde 200 {importadas, errores}; si ninguno entró, 400.
	mux.HandleFunc("POST /rag/fuentes", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxPeticionRAG)
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			escribirError(w, http.StatusBadRequest, "La subida es demasiado grande o no es un formulario válido.")
			return
		}
		archivos := r.MultipartForm.File["archivo"]
		if len(archivos) == 0 {
			escribirError(w, http.StatusBadRequest, "Elegí al menos un archivo.")
			return
		}
		if len(archivos) > maxArchivosRAG {
			escribirError(w, http.StatusBadRequest, fmt.Sprintf("Como máximo %d archivos por vez.", maxArchivosRAG))
			return
		}
		base := strings.TrimSpace(r.FormValue("base"))
		importadas := []vistaFuenteRAG{}
		errores := []map[string]string{}
		for _, fh := range archivos {
			if fh.Size > maxArchivoRAG {
				errores = append(errores, map[string]string{"archivo": fh.Filename, "error": "Ese archivo pasa los 10 MB."})
				continue
			}
			datos, err := leerArchivoRAG(fh)
			if err != nil {
				errores = append(errores, map[string]string{"archivo": fh.Filename, "error": "No pude leer el archivo."})
				continue
			}
			f, err := s.notas.Importar(base, fh.Filename, datos)
			if err != nil {
				errores = append(errores, map[string]string{"archivo": fh.Filename, "error": err.Error()})
				continue
			}
			importadas = append(importadas, aVistaFuente(f))
		}
		if len(importadas) == 0 {
			escribirJSON(w, http.StatusBadRequest, map[string]any{"error": "Ningún archivo se pudo importar.", "errores": errores})
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"importadas": importadas, "errores": errores})
	}))

	// POST /rag/nota {texto, base} -> fuente "Notas de WhatsApp" o la nota agregada.
	mux.HandleFunc("POST /rag/nota", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Texto string `json:"texto"`
			Base  string `json:"base"`
		}
		if !leerJSON(w, r, cuerpoConfigRAG, &c) {
			return
		}
		texto := strings.TrimSpace(c.Texto)
		if texto == "" {
			escribirError(w, http.StatusBadRequest, "Escribí la nota primero.")
			return
		}
		if len([]rune(texto)) > maxTextoNotaRAG {
			escribirError(w, http.StatusBadRequest, "La nota puede tener hasta 4000 caracteres.")
			return
		}
		f, err := s.notas.AgregarNota(strings.TrimSpace(c.Base), texto)
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, aVistaFuente(f))
	}))

	// DELETE /rag/fuentes/{id}
	mux.HandleFunc("DELETE /rag/fuentes/{id}", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		if err := s.notas.Borrar(r.PathValue("id")); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// POST /rag/probar {pregunta, base} -> {hallazgos, respuesta}. Llama a la IA como lo haría el bot,
	// pero sin mandar nada por WhatsApp.
	mux.HandleFunc("POST /rag/probar", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Pregunta string `json:"pregunta"`
			Base     string `json:"base"`
		}
		if !leerJSON(w, r, cuerpoConfigRAG, &c) {
			return
		}
		pregunta := strings.TrimSpace(c.Pregunta)
		if pregunta == "" {
			escribirError(w, http.StatusBadRequest, "Escribí una pregunta primero.")
			return
		}
		if len([]rune(pregunta)) > maxPreguntaRAG {
			escribirError(w, http.StatusBadRequest, "La pregunta puede tener hasta 400 caracteres.")
			return
		}
		base := strings.TrimSpace(c.Base)
		hallazgos, err := s.notas.Buscar(r.Context(), base, pregunta, time.Now())
		if err != nil {
			log.Printf("[api] POST /rag/probar: %v", err)
			escribirError(w, http.StatusInternalServerError, "No pude buscar en tus notas.")
			return
		}
		notas := make([]ia.Nota, 0, len(hallazgos))
		vista := make([]map[string]any, 0, len(hallazgos))
		for _, h := range hallazgos {
			notas = append(notas, ia.Nota{Fuente: h.Fuente, Texto: h.Texto})
			vista = append(vista, map[string]any{"fuente_id": h.FuenteID, "fuente": h.Fuente, "texto": h.Texto, "puntaje": h.Puntaje})
		}
		// Los fragmentos se devuelven aunque la IA falle (por ejemplo sin clave): así se puede revisar la búsqueda
		// sola. El motivo va en "error_ia" y la respuesta queda vacía.
		if s.ia == nil {
			escribirJSON(w, http.StatusOK, map[string]any{"hallazgos": vista, "respuesta": "", "error_ia": "La IA no está disponible en esta versión."})
			return
		}
		respuesta, err := s.ia.ResponderPersonal(r.Context(), "", usuarioPruebaRAG, nombrePruebaRAG, pregunta, notas)
		if err != nil {
			motivo := "No pude responder ahora."
			var propio ia.ErrorUsuario
			if errors.As(err, &propio) {
				motivo = propio.Texto
			} else {
				log.Printf("[api] POST /rag/probar IA: %v", err)
			}
			escribirJSON(w, http.StatusOK, map[string]any{"hallazgos": vista, "respuesta": "", "error_ia": motivo})
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"hallazgos": vista, "respuesta": respuesta})
	}))
}

// leerArchivoRAG lee un archivo subido con el tope de 10 MB.
func leerArchivoRAG(fh *multipart.FileHeader) ([]byte, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxArchivoRAG+1))
}
