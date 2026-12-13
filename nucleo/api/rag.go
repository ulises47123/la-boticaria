// Rutas de "Mis notas": activar, subir fuentes, escribir notas, cambiar el tipo de una fuente y borrarla. Todas
// pasan por sinRAG: sin la base abierta responden 503.
package api

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// Límites de "Mis notas" (los mismos que muestra el panel).
const (
	maxArchivoRAG   = 10 << 20  // por archivo
	maxPeticionRAG  = 100 << 20 // todo el formulario de una subida
	maxTextoNotaRAG = 4000
	maxArchivosRAG  = 20
	cuerpoConfigRAG = 16 << 10
	// limiteAvisoRAG es el total de caracteres a partir del cual el panel avisa (igual que rag.LimiteAviso).
	limiteAvisoRAG = 40000
	textoAvisoRAG  = "Tenés muchas notas; la IA solo verá las partes que coincidan con la pregunta."
)

// Notas es lo que la API necesita de "Mis notas". Lo implementa el puente de main.go sobre el paquete rag.
type Notas interface {
	Activo() bool
	Ajustar(activo bool) error
	Fuentes() []FuenteNotas
	Caracteres() int
	Importar(tipo, nombre string, datos []byte) (FuenteNotas, error)
	AgregarNota(tipo, texto string) (FuenteNotas, error)
	CambiarTipo(id, tipo string) error
	Borrar(id string) error
}

// FuenteNotas es una fuente: un archivo, o las notas sueltas (formato "nota"). Tipo es personal o publica.
type FuenteNotas struct {
	ID         string
	Nombre     string
	Formato    string
	Tipo       string
	Creado     time.Time
	Fragmentos int
	Bytes      int64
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
	Activo          bool             `json:"activo"`
	Fuentes         []vistaFuenteRAG `json:"fuentes"`
	TotalCaracteres int              `json:"total_caracteres"`
	Aviso           string           `json:"aviso"`
}

type vistaFuenteRAG struct {
	ID         string `json:"id"`
	Nombre     string `json:"nombre"`
	Formato    string `json:"formato"`
	Tipo       string `json:"tipo"`
	Creado     string `json:"creado"`
	Fragmentos int    `json:"fragmentos"`
	Bytes      int64  `json:"bytes"`
}

func aVistaFuente(f FuenteNotas) vistaFuenteRAG {
	return vistaFuenteRAG{ID: f.ID, Nombre: f.Nombre, Formato: f.Formato, Tipo: f.Tipo,
		Creado: f.Creado.Format(time.RFC3339), Fragmentos: f.Fragmentos, Bytes: f.Bytes}
}

// tipoValido dice si el tipo es personal o publica. Vacío cuenta como personal (lo decide el paquete).
func tipoValido(t string) bool {
	return t == "" || t == "personal" || t == "publica"
}

// vistaDeRAG arma GET /rag: si está encendido, las fuentes con su tipo, el total de caracteres y el aviso.
func (s *servidor) vistaDeRAG() vistaRAG {
	v := vistaRAG{Activo: s.notas.Activo(), Fuentes: []vistaFuenteRAG{}}
	for _, f := range s.notas.Fuentes() {
		v.Fuentes = append(v.Fuentes, aVistaFuente(f))
	}
	v.TotalCaracteres = s.notas.Caracteres()
	if v.TotalCaracteres > limiteAvisoRAG {
		v.Aviso = textoAvisoRAG
	}
	return v
}

// rutasRAG registra los endpoints de "Mis notas".
func (s *servidor) rutasRAG() {
	mux := s.mux

	// GET /rag: activo, fuentes con su tipo, total de caracteres y aviso.
	mux.HandleFunc("GET /rag", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, s.vistaDeRAG())
	}))

	// PUT /rag {activo}: enciende o apaga "Mis notas".
	mux.HandleFunc("PUT /rag", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Activo bool `json:"activo"`
		}
		if !leerJSON(w, r, cuerpoConfigRAG, &c) {
			return
		}
		if err := s.notas.Ajustar(c.Activo); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.vistaDeRAG())
	}))

	// POST /rag/fuentes (multipart: campo "tipo" y uno o varios "archivo", de hasta 10 MB c/u).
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
		tipo := strings.TrimSpace(r.FormValue("tipo"))
		if !tipoValido(tipo) {
			escribirError(w, http.StatusBadRequest, "El tipo tiene que ser personal o publica.")
			return
		}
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
			f, err := s.notas.Importar(tipo, fh.Filename, datos)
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

	// POST /rag/nota {texto, tipo} -> la fuente de notas del tipo, con la nota agregada.
	mux.HandleFunc("POST /rag/nota", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Texto string `json:"texto"`
			Tipo  string `json:"tipo"`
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
		tipo := strings.TrimSpace(c.Tipo)
		if !tipoValido(tipo) {
			escribirError(w, http.StatusBadRequest, "El tipo tiene que ser personal o publica.")
			return
		}
		f, err := s.notas.AgregarNota(tipo, texto)
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, aVistaFuente(f))
	}))

	// PUT /rag/fuentes/{id} {tipo}: pasa la fuente a personal o publica.
	mux.HandleFunc("PUT /rag/fuentes/{id}", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Tipo string `json:"tipo"`
		}
		if !leerJSON(w, r, cuerpoConfigRAG, &c) {
			return
		}
		tipo := strings.TrimSpace(c.Tipo)
		if tipo != "personal" && tipo != "publica" {
			escribirError(w, http.StatusBadRequest, "El tipo tiene que ser personal o publica.")
			return
		}
		if err := s.notas.CambiarTipo(r.PathValue("id"), tipo); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.vistaDeRAG())
	}))

	// DELETE /rag/fuentes/{id}
	mux.HandleFunc("DELETE /rag/fuentes/{id}", s.sinRAG(func(w http.ResponseWriter, r *http.Request) {
		if err := s.notas.Borrar(r.PathValue("id")); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"ok": true})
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
