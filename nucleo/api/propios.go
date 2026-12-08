package api

import (
	"bytes"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"laboticaria/nucleo/propios"
)

// maxArchivosPorPeticion es lo máximo que se sube en una sola petición de POST /propios/archivos.
const maxArchivosPorPeticion = 10

// limitesJSON son los cupos y tamaños de la biblioteca de propios.
type limitesJSON struct {
	MaxImagenes    int   `json:"max_imagenes"`
	MaxGifs        int   `json:"max_gifs"`
	MaxComandos    int   `json:"max_comandos"`
	MaxBytesImagen int64 `json:"max_bytes_imagen"`
	MaxBytesGif    int64 `json:"max_bytes_gif"`
}

// comandoJSON es un comando propio en el formato del panel (campos en minúsculas con guion bajo).
type comandoJSON struct {
	ID               string   `json:"id"`
	Nombre           string   `json:"nombre"`
	Tipo             string   `json:"tipo"`
	Disparos         []string `json:"disparos"`
	ConPrefijo       bool     `json:"con_prefijo"`
	AlEntrar         bool     `json:"al_entrar"`
	AlSalir          bool     `json:"al_salir"`
	Textos           []string `json:"textos"`
	Imagenes         []string `json:"imagenes"`
	Gifs             []string `json:"gifs"`
	PideObjetivo     bool     `json:"pide_objetivo"`
	TextoSinObjetivo string   `json:"texto_sin_objetivo"`
	SoloGrupos       bool     `json:"solo_grupos"`
	EsperaSegundos   int      `json:"espera_segundos"`
	Activo           bool     `json:"activo"`
}

func aComandoJSON(c propios.Comando) comandoJSON {
	return comandoJSON{ID: c.ID, Nombre: c.Nombre, Tipo: c.Tipo, Disparos: c.Disparos, ConPrefijo: c.ConPrefijo,
		AlEntrar: c.AlEntrar, AlSalir: c.AlSalir, Textos: c.Textos, Imagenes: c.Imagenes, Gifs: c.Gifs,
		PideObjetivo: c.PideObjetivo, TextoSinObjetivo: c.TextoSinObjetivo, SoloGrupos: c.SoloGrupos,
		EsperaSegundos: c.EsperaSegundos, Activo: c.Activo}
}

func (c comandoJSON) aComando() propios.Comando {
	return propios.Comando{ID: c.ID, Nombre: c.Nombre, Tipo: c.Tipo, Disparos: c.Disparos, ConPrefijo: c.ConPrefijo,
		AlEntrar: c.AlEntrar, AlSalir: c.AlSalir, Textos: c.Textos, Imagenes: c.Imagenes, Gifs: c.Gifs,
		PideObjetivo: c.PideObjetivo, TextoSinObjetivo: c.TextoSinObjetivo, SoloGrupos: c.SoloGrupos,
		EsperaSegundos: c.EsperaSegundos, Activo: c.Activo}
}

// estadoPropios arma GET /propios (y la respuesta de importar).
func (s *servidor) estadoPropios() map[string]any {
	a := s.propios
	lim := a.Limites()
	cmds := []comandoJSON{}
	for _, c := range a.Comandos() {
		cmds = append(cmds, aComandoJSON(c))
	}
	salida := map[string]any{
		"limites": limitesJSON{MaxImagenes: lim.MaxImagenes, MaxGifs: lim.MaxGifs, MaxComandos: lim.MaxComandos,
			MaxBytesImagen: lim.MaxBytesImagen, MaxBytesGif: lim.MaxBytesGif},
		"imagenes": a.Archivos(propios.TipoImagen),
		"gifs":     a.Archivos(propios.TipoGif),
		"comandos": cmds,
	}
	if err := a.ErrorCarga(); err != nil {
		salida["error_carga"] = err.Error()
	}
	return salida
}

// sinPropios responde 503 si la biblioteca de propios no se pudo abrir.
func (s *servidor) sinPropios(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.propios == nil {
			escribirError(w, http.StatusServiceUnavailable, "los comandos propios no están disponibles (revisá la carpeta propios)")
			return
		}
		h(w, r)
	}
}

// existeArchivo dice si la biblioteca tiene un archivo con ese id.
func (s *servidor) existeArchivo(id string) (propios.Archivo, bool) {
	for _, f := range s.propios.Archivos("") {
		if f.ID == id {
			return f, true
		}
	}
	return propios.Archivo{}, false
}

func (s *servidor) existeComando(id string) bool {
	for _, c := range s.propios.Comandos() {
		if c.ID == id {
			return true
		}
	}
	return false
}

// tipoDeRuta devuelve el Content-Type según la extensión del archivo guardado.
func tipoDeRuta(ruta string) string {
	switch strings.ToLower(filepath.Ext(ruta)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".mp4":
		return "video/mp4"
	}
	return "application/octet-stream"
}

// rutasPropios registra los endpoints de los comandos propios.
func (s *servidor) rutasPropios() {
	mux := s.mux

	// GET /propios -> limites, imagenes, gifs, comandos y error_carga (si un JSON está roto)
	mux.HandleFunc("GET /propios", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, s.estadoPropios())
	}))

	// POST /propios/archivos?tipo=imagen|gif (multipart, campo "archivo", varios archivos)
	mux.HandleFunc("POST /propios/archivos", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		tipo := r.URL.Query().Get("tipo")
		if tipo != propios.TipoImagen && tipo != propios.TipoGif {
			escribirError(w, http.StatusBadRequest, `tipo debe ser "imagen" o "gif"`)
			return
		}
		lim := s.propios.Limites()
		maxBytes := lim.MaxBytesImagen
		if tipo == propios.TipoGif {
			maxBytes = lim.MaxBytesGif
		}
		tope := int64(maxArchivosPorPeticion)*maxBytes + 1<<20
		r.Body = http.MaxBytesReader(w, r.Body, tope)
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			escribirError(w, http.StatusBadRequest, "no se pudo leer la subida: "+errTextoSubida(err))
			return
		}
		archivos := r.MultipartForm.File["archivo"]
		if len(archivos) == 0 {
			escribirError(w, http.StatusBadRequest, `falta el campo "archivo"`)
			return
		}
		if len(archivos) > maxArchivosPorPeticion {
			escribirError(w, http.StatusBadRequest, "como máximo se suben 10 archivos por vez")
			return
		}
		agregados := []propios.Archivo{}
		errores := []map[string]string{}
		for _, fh := range archivos {
			f, err := fh.Open()
			if err != nil {
				errores = append(errores, map[string]string{"nombre": fh.Filename, "error": "no se pudo abrir el archivo"})
				continue
			}
			a, err := s.propios.Agregar(r.Context(), tipo, fh.Filename, f)
			f.Close()
			if err != nil {
				errores = append(errores, map[string]string{"nombre": fh.Filename, "error": err.Error()})
				continue
			}
			agregados = append(agregados, a)
		}
		escribirJSON(w, http.StatusOK, map[string]any{"agregados": agregados, "errores": errores})
	}))

	// GET /propios/archivos/{id}: el archivo para la miniatura. Para un GIF, el MP4 que se manda;
	// con ?original=1, el GIF original (o el MP4 si se subió así).
	mux.HandleFunc("GET /propios/archivos/{id}", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		f, ok := s.existeArchivo(id)
		if !ok {
			escribirError(w, http.StatusNotFound, "no existe ese archivo")
			return
		}
		var ruta string
		if f.Tipo == propios.TipoGif && r.URL.Query().Get("original") != "1" {
			ruta, ok = s.propios.RutaEnvio(id)
		} else {
			ruta, ok = s.propios.Ruta(id)
		}
		if !ok {
			escribirError(w, http.StatusNotFound, "el archivo todavía no está listo")
			return
		}
		w.Header().Set("Content-Type", tipoDeRuta(ruta))
		w.Header().Set("Cache-Control", "private, max-age=3600")
		http.ServeFile(w, r, ruta)
	}))

	// DELETE /propios/archivos/{id}
	mux.HandleFunc("DELETE /propios/archivos/{id}", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if _, ok := s.existeArchivo(id); !ok {
			escribirError(w, http.StatusNotFound, "no existe ese archivo")
			return
		}
		if err := s.propios.Borrar(id); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"borrado": id})
	}))

	// POST /propios/comandos (JSON comandoJSON, sin id) -> 201 con el comando guardado
	mux.HandleFunc("POST /propios/comandos", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		var pedido comandoJSON
		if !leerJSON(w, r, 256<<10, &pedido) {
			return
		}
		pedido.ID = ""
		guardado, err := s.propios.Guardar(pedido.aComando())
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusCreated, aComandoJSON(guardado))
	}))

	// PUT /propios/comandos/{id}
	mux.HandleFunc("PUT /propios/comandos/{id}", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !s.existeComando(id) {
			escribirError(w, http.StatusNotFound, "no existe ese comando")
			return
		}
		var pedido comandoJSON
		if !leerJSON(w, r, 256<<10, &pedido) {
			return
		}
		pedido.ID = id
		guardado, err := s.propios.Guardar(pedido.aComando())
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, aComandoJSON(guardado))
	}))

	// DELETE /propios/comandos/{id}
	mux.HandleFunc("DELETE /propios/comandos/{id}", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !s.existeComando(id) {
			escribirError(w, http.StatusNotFound, "no existe ese comando")
			return
		}
		if err := s.propios.BorrarComando(id); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"borrado": id})
	}))

	// GET /propios/exportar -> zip boticaria-comandos-<fecha>.zip
	mux.HandleFunc("GET /propios/exportar", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := s.propios.Exportar(&buf); err != nil {
			escribirError(w, http.StatusInternalServerError, "no se pudo exportar: "+err.Error())
			return
		}
		nombre := "boticaria-comandos-" + time.Now().Format("2006-01-02") + ".zip"
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`"`)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(buf.Bytes())
	}))

	// POST /propios/importar (multipart, campo "archivo" con el zip): reemplaza toda la configuración.
	mux.HandleFunc("POST /propios/importar", s.sinPropios(func(w http.ResponseWriter, r *http.Request) {
		lim := s.propios.Limites()
		tope := lim.MaxImagenes*int(lim.MaxBytesImagen) + lim.MaxGifs*int(lim.MaxBytesGif)
		r.Body = http.MaxBytesReader(w, r.Body, int64(tope)+1<<20)
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			escribirError(w, http.StatusBadRequest, "no se pudo leer el archivo: "+errTextoSubida(err))
			return
		}
		archivos := r.MultipartForm.File["archivo"]
		if len(archivos) == 0 {
			escribirError(w, http.StatusBadRequest, `falta el campo "archivo"`)
			return
		}
		f, err := archivos[0].Open()
		if err != nil {
			escribirError(w, http.StatusBadRequest, "no se pudo abrir el archivo")
			return
		}
		defer f.Close()
		if err := s.propios.Importar(f); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.estadoPropios())
	}))
}

// errTextoSubida traduce el error de leer una subida al texto que ve el usuario.
func errTextoSubida(err error) string {
	var tope *http.MaxBytesError
	if errors.As(err, &tope) {
		return "es más grande que el cupo permitido"
	}
	return err.Error()
}
