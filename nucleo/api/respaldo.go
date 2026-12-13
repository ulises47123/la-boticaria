package api

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"laboticaria/nucleo/respaldo"
)

// topeCuerpoRespaldo es lo máximo que puede pesar el cuerpo de una subida: el zip más un margen para el
// formulario (el campo "partes" y los encabezados).
const topeCuerpoRespaldo = respaldo.TamanoMaximoZip + 64<<10

// construirRespaldo arma el servicio de respaldo con los módulos que existen en este celular. Un módulo
// que no existe (nil) no se exporta y pedirlo al importar da 409.
func (s *servidor) construirRespaldo() *respaldo.Servicio {
	o := respaldo.Opciones{Carpeta: s.opc.Carpeta, Version: s.opc.VersionApp}
	if s.bot != nil {
		o.Bot = s.bot
	}
	if s.ia != nil {
		o.IA = s.ia
	}
	if s.ayuda != nil {
		o.Ayuda = s.ayuda
	}
	if r, ok := s.notas.(respaldo.RAG); ok {
		o.RAG = r
	}
	if s.juegos != nil {
		o.Juegos = s.juegos
	}
	if s.propios != nil {
		o.Propios = s.propios
	}
	if s.recordatorios != nil {
		o.Recordatorios = s.recordatorios
	}
	return respaldo.Nuevo(o)
}

// leerFlag lee un parámetro 0/1 de la consulta. Si no es 0 ni 1 (ni vacío), responde 400.
func leerFlag(w http.ResponseWriter, r *http.Request, nombre string) (valor, ok bool) {
	switch r.URL.Query().Get(nombre) {
	case "", "0":
		return false, true
	case "1":
		return true, true
	}
	escribirError(w, http.StatusBadRequest, nombre+" debe ser 0 o 1")
	return false, false
}

// separarPartes convierte el campo "partes" (ids separados por coma) en una lista sin vacíos ni repetidos.
func separarPartes(texto string) []string {
	var out []string
	vistos := map[string]bool{}
	for _, p := range strings.Split(texto, ",") {
		p = strings.TrimSpace(p)
		if p == "" || vistos[p] {
			continue
		}
		vistos[p] = true
		out = append(out, p)
	}
	return out
}

// leerSubidaRespaldo guarda el campo "archivo" de la subida en un temporal y lee el campo "partes".
// Si algo falla, responde el error y devuelve ok = false. Si devuelve ok, quien llama tiene que descartar
// la ruta con s.respaldo.Descartar.
func (s *servidor) leerSubidaRespaldo(w http.ResponseWriter, r *http.Request) (ruta, partes string, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, topeCuerpoRespaldo)
	lector, err := r.MultipartReader()
	if err != nil {
		escribirError(w, http.StatusBadRequest, "falta el archivo del respaldo")
		return "", "", false
	}
	for {
		parte, err := lector.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.respaldo.Descartar(ruta)
			escribirError(w, http.StatusBadRequest, textoSubidaRespaldo(err))
			return "", "", false
		}
		switch parte.FormName() {
		case "archivo":
			if ruta != "" {
				_ = parte.Close()
				s.respaldo.Descartar(ruta)
				escribirError(w, http.StatusBadRequest, "mandá un solo archivo de respaldo")
				return "", "", false
			}
			ruta, err = s.respaldo.GuardarSubida(parte)
			if err != nil {
				_ = parte.Close()
				escribirErrorRespaldo(w, err)
				return "", "", false
			}
		case "partes":
			datos, err := io.ReadAll(io.LimitReader(parte, 4<<10))
			if err != nil {
				s.respaldo.Descartar(ruta)
				escribirError(w, http.StatusBadRequest, "no se pudo leer el campo partes")
				return "", "", false
			}
			partes = string(datos)
		}
		_ = parte.Close()
	}
	if ruta == "" {
		escribirError(w, http.StatusBadRequest, `falta el campo "archivo"`)
		return "", "", false
	}
	return ruta, partes, true
}

// textoSubidaRespaldo traduce un error de leer la subida al texto que ve la persona.
func textoSubidaRespaldo(err error) string {
	var tope *http.MaxBytesError
	if errors.As(err, &tope) {
		return "El respaldo pesa más de 200 MB."
	}
	return "no se pudo leer el archivo: " + err.Error()
}

// escribirErrorRespaldo responde un error del servicio de respaldo con su código. Un 500 de importar
// lleva "aplicadas" vacío: todo se deshizo.
func escribirErrorRespaldo(w http.ResponseWriter, err error) {
	var e *respaldo.Error
	if errors.As(err, &e) {
		if e.Estado == http.StatusInternalServerError {
			escribirJSON(w, e.Estado, map[string]any{"error": e.Texto, "aplicadas": []string{}})
			return
		}
		escribirError(w, e.Estado, e.Texto)
		return
	}
	var tope *http.MaxBytesError
	if errors.As(err, &tope) {
		escribirError(w, http.StatusBadRequest, "El respaldo pesa más de 200 MB.")
		return
	}
	escribirError(w, http.StatusInternalServerError, "no se pudo procesar el respaldo: "+err.Error())
}

// rutasRespaldo registra la exportación, el análisis y la importación de la configuración completa.
func (s *servidor) rutasRespaldo() {
	// GET /respaldo/exportar?claves=0|1&economia=0|1&rag=0|1&recordatorios=0|1 -> zip boticaria-respaldo-<fecha>.zip
	s.mux.HandleFunc("GET /respaldo/exportar", func(w http.ResponseWriter, r *http.Request) {
		claves, ok := leerFlag(w, r, "claves")
		if !ok {
			return
		}
		economia, ok := leerFlag(w, r, "economia")
		if !ok {
			return
		}
		// "Mis notas" va por defecto: rag=0 la deja afuera.
		conRAG := true
		if r.URL.Query().Has("rag") {
			if conRAG, ok = leerFlag(w, r, "rag"); !ok {
				return
			}
		}
		// Los recordatorios pendientes van solo si se piden (recordatorios=1): por defecto no.
		conRecordatorios, ok := leerFlag(w, r, "recordatorios")
		if !ok {
			return
		}
		ruta, err := s.respaldo.ExportarTemporal(claves, economia, conRAG, conRecordatorios)
		if err != nil {
			escribirError(w, http.StatusInternalServerError, "no se pudo exportar: "+err.Error())
			return
		}
		defer s.respaldo.Descartar(ruta)
		f, err := os.Open(ruta)
		if err != nil {
			escribirError(w, http.StatusInternalServerError, "no se pudo exportar: "+err.Error())
			return
		}
		defer f.Close()
		if info, err := f.Stat(); err == nil {
			w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		}
		nombre := "boticaria-respaldo-" + time.Now().Format("2006-01-02") + ".zip"
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`"`)
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, f)
	})

	// POST /respaldo/analizar (multipart, campo "archivo"): dice qué trae el zip. No cambia nada.
	s.mux.HandleFunc("POST /respaldo/analizar", func(w http.ResponseWriter, r *http.Request) {
		ruta, _, ok := s.leerSubidaRespaldo(w, r)
		if !ok {
			return
		}
		defer s.respaldo.Descartar(ruta)
		analisis, err := s.respaldo.Analizar(ruta)
		if err != nil {
			escribirErrorRespaldo(w, err)
			return
		}
		escribirJSON(w, http.StatusOK, analisis)
	})

	// POST /respaldo/importar (multipart: "archivo" y el texto "partes" con ids separados por coma).
	s.mux.HandleFunc("POST /respaldo/importar", func(w http.ResponseWriter, r *http.Request) {
		ruta, texto, ok := s.leerSubidaRespaldo(w, r)
		if !ok {
			return
		}
		defer s.respaldo.Descartar(ruta)
		aplicadas, err := s.respaldo.Importar(ruta, separarPartes(texto))
		if err != nil {
			escribirErrorRespaldo(w, err)
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"aplicadas": aplicadas})
	})
}
