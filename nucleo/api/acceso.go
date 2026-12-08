package api

import (
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"
	"strings"
)

// Nombre de la cabecera y de la cookie con la clave de acceso.
const (
	cabeceraClave = "X-Clave"
	cookieClave   = "clave"
)

// hostPermitido acepta solo 127.0.0.1 y localhost (con o sin puerto). Así un sitio web
// abierto en el navegador no puede llamar al núcleo por DNS rebinding.
func hostPermitido(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(host)
	return host == "127.0.0.1" || host == "localhost"
}

// autorizado compara la clave de la petición (cabecera X-Clave o cookie clave) en tiempo
// constante. Sin clave configurada (modo PC) todo se permite.
func (s *servidor) autorizado(r *http.Request) bool {
	if s.clave == "" {
		return true
	}
	dada := r.Header.Get(cabeceraClave)
	if dada == "" {
		if c, err := r.Cookie(cookieClave); err == nil {
			dada = c.Value
		}
	}
	if dada == "" {
		return false
	}
	return s.claveCoincide(dada)
}

// claveCoincide compara una clave con la configurada, en tiempo constante.
func (s *servidor) claveCoincide(dada string) bool {
	return subtle.ConstantTimeCompare([]byte(dada), []byte(s.clave)) == 1
}

// esPanel dice si la petición es GET /panel/* (o /panel): lo único que no pide la clave.
func esPanel(r *http.Request) bool {
	return r.Method == http.MethodGet && (r.URL.Path == "/panel" || strings.HasPrefix(r.URL.Path, "/panel/"))
}

// escribirError responde {"error": "..."} con el código HTTP dado.
func escribirError(w http.ResponseWriter, codigo int, texto string) {
	escribirJSON(w, codigo, map[string]any{"error": texto})
}

func escribirJSON(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(datos)
}

// metodoAlterno dice si la ruta existe con otro método (para responder 405 en vez de 404).
func (s *servidor) metodoAlterno(r *http.Request) bool {
	for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
		if m == r.Method {
			continue
		}
		prueba := r.Clone(r.Context())
		prueba.Method = m
		if _, patron := s.mux.Handler(prueba); patron != "" {
			return true
		}
	}
	return false
}
