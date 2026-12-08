package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/propios"
)

// estiloAyudaJSON es un estilo de texto de estilos.json para el panel.
type estiloAyudaJSON struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	UsoSugerido string `json:"uso_sugerido"`
	Riesgo      string `json:"riesgo"`
	Muestra     string `json:"muestra"`
}

// categoriaAyudaJSON es una categoría de la ayuda y cuántos comandos tiene ahora.
type categoriaAyudaJSON struct {
	ID       string `json:"id"`
	Nombre   string `json:"nombre"`
	Comandos int    `json:"comandos"`
}

// estadoAyuda arma GET /ayuda. Los comandos por categoría se cuentan como si la ayuda la pidiera el dueño
// en un grupo (la lista más larga que puede salir).
func (s *servidor) estadoAyuda() map[string]any {
	estilos := []estiloAyudaJSON{}
	for _, e := range ayuda.Estilos() {
		estilos = append(estilos, estiloAyudaJSON{ID: e.ID, Nombre: e.Nombre, UsoSugerido: e.UsoSugerido, Riesgo: e.Riesgo, Muestra: e.Muestra})
	}
	cmds := s.bot.ComandosAyuda(true, true)
	categorias := []categoriaAyudaJSON{}
	for _, id := range ayuda.Categorias() {
		n := 0
		for _, c := range cmds {
			if c.Categoria == id {
				n++
			}
		}
		categorias = append(categorias, categoriaAyudaJSON{ID: id, Nombre: ayuda.NombreCategoria(id), Comandos: n})
	}
	salida := map[string]any{"config": s.ayuda.Config(), "estilos": estilos, "categorias": categorias}
	if err := s.ayuda.ErrorCarga(); err != nil {
		salida["error_carga"] = err.Error()
	}
	return salida
}

// sinAyuda responde 503 si la configuración de la ayuda no se pudo abrir.
func (s *servidor) sinAyuda(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.ayuda == nil {
			escribirError(w, http.StatusServiceUnavailable, "la ayuda no está disponible (revisá la carpeta ayuda)")
			return
		}
		h(w, r)
	}
}

// bannerAyudaInvalido dice por qué el banner no sirve (vacío = sirve): el archivo debe existir en la
// biblioteca de propios y ser del tipo que corresponde (imagen para "imagen", GIF para "gif").
func (s *servidor) bannerAyudaInvalido(b ayuda.Banner) string {
	if b.Tipo == "ninguno" {
		return ""
	}
	if s.propios == nil {
		return "la biblioteca de comandos propios no está disponible: no se puede comprobar banner.archivo"
	}
	tipo := propios.TipoImagen
	if b.Tipo == "gif" {
		tipo = propios.TipoGif
	}
	for _, f := range s.propios.Archivos("") {
		if f.ID == b.Archivo {
			if f.Tipo != tipo {
				return fmt.Sprintf("banner.archivo %s es un %s y el banner es de tipo %s", b.Archivo, f.Tipo, b.Tipo)
			}
			return ""
		}
	}
	return fmt.Sprintf("banner.archivo %s no existe en la biblioteca de comandos propios", b.Archivo)
}

// rutasAyuda registra GET /ayuda, PUT /ayuda, POST /ayuda/vista y GET /ayuda/vista.html.
func (s *servidor) rutasAyuda() {
	mux := s.mux

	// GET /ayuda -> config, estilos, categorias y error_carga (si ayuda.json está roto)
	mux.HandleFunc("GET /ayuda", s.sinAyuda(func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, s.estadoAyuda())
	}))

	// PUT /ayuda: reemplaza la configuración. Los campos que faltan toman el valor por defecto.
	mux.HandleFunc("PUT /ayuda", s.sinAyuda(func(w http.ResponseWriter, r *http.Request) {
		cfg := ayuda.Predeterminada()
		if !leerJSON(w, r, 64<<10, &cfg) {
			return
		}
		if err := ayuda.Validar(cfg); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		if msg := s.bannerAyudaInvalido(cfg.Banner); msg != "" {
			escribirError(w, http.StatusBadRequest, msg)
			return
		}
		if err := s.ayuda.Guardar(cfg); err != nil {
			if errors.Is(err, ayuda.ErrConfiguracion) {
				escribirError(w, http.StatusBadRequest, err.Error())
				return
			}
			escribirError(w, http.StatusInternalServerError, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.estadoAyuda())
	}))

	// POST /ayuda/vista: genera el mensaje sin guardar nada. El cuerpo es opcional:
	// {"config": {...} (sin guardar; si falta, la guardada), "categoria": "", "como_admin": true}.
	mux.HandleFunc("POST /ayuda/vista", s.sinAyuda(func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Config    json.RawMessage `json:"config"`
			Categoria string          `json:"categoria"`
			ComoAdmin *bool           `json:"como_admin"`
		}
		cuerpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			escribirError(w, http.StatusBadRequest, "no se pudo leer el cuerpo")
			return
		}
		if len(strings.TrimSpace(string(cuerpo))) > 0 {
			if err := json.Unmarshal(cuerpo, &pedido); err != nil {
				escribirError(w, http.StatusBadRequest, "JSON inválido")
				return
			}
		}
		cfg := s.ayuda.Config()
		if len(pedido.Config) > 0 && string(pedido.Config) != "null" {
			cfg = ayuda.Predeterminada()
			if err := json.Unmarshal(pedido.Config, &cfg); err != nil {
				escribirError(w, http.StatusBadRequest, "config no es un objeto de ayuda válido")
				return
			}
			if err := ayuda.Validar(cfg); err != nil {
				escribirError(w, http.StatusBadRequest, err.Error())
				return
			}
		}
		comoAdmin := true
		if pedido.ComoAdmin != nil {
			comoAdmin = *pedido.ComoAdmin
		}
		d := s.bot.DatosAyuda(comoAdmin, true)
		d.Categoria = pedido.Categoria
		m := ayuda.Generar(cfg, d)
		categorias := m.Categorias
		if categorias == nil {
			categorias = []string{}
		}
		escribirJSON(w, http.StatusOK, map[string]any{
			"texto":           m.Texto,
			"banner":          map[string]string{"tipo": m.Banner.Tipo, "archivo": m.Banner.Archivo},
			"recortado":       m.Recortado,
			"categorias":      categorias,
			"caracteres":      utf8.RuneCountInString(m.Texto),
			"lineas":          strings.Count(m.Texto, "\n") + 1,
			"linea_mas_larga": m.LineaMasLarga,
		})
	}))

	// GET /ayuda/vista.html?categoria=...&tema=claro: la página de la vista previa con la configuración guardada.
	mux.HandleFunc("GET /ayuda/vista.html", s.sinAyuda(func(w http.ResponseWriter, r *http.Request) {
		d := s.bot.DatosAyuda(true, true)
		d.Categoria = r.URL.Query().Get("categoria")
		m := ayuda.Generar(s.ayuda.Config(), d)
		banner := ""
		if m.Banner.Tipo != "ninguno" && m.Banner.Archivo != "" {
			banner = "/propios/archivos/" + m.Banner.Archivo
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(ayuda.VistaPrevia(m, banner))
	}))
}
