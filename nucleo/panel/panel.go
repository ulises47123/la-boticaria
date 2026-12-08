// Package panel sirve el panel web del núcleo (archivos estáticos embebidos en el binario).
// Los archivos están en panel/web y los escribe aparte el diseño del panel.
package panel

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web
var archivos embed.FS

// Manejador sirve los archivos de panel/web en /panel/ (quien lo monta quita el prefijo
// /panel/ antes). Sin caché: el panel cambia junto con el núcleo.
func Manejador() http.Handler {
	sub, err := fs.Sub(archivos, "web")
	if err != nil {
		// No puede pasar: "web" existe en el embed por construcción.
		panic(err)
	}
	servidor := http.FileServer(http.FS(sub))
	return http.StripPrefix("/panel/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		servidor.ServeHTTP(w, r)
	}))
}
