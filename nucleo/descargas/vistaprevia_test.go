package descargas

import (
	"context"
	"fmt"
	"image"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParsearMetasConEntidadesYAtributosEnOrdenDistinto(t *testing.T) {
	html := `<html><head>
<meta property="og:title" content="Tom &amp; Jerry &quot;x&quot; &#225;">
<meta content='https://ejemplo.invalid/a.jpg' name='og:image'>
<meta charset="utf-8">
</head></html>`
	og := parsearMetas(html)
	if og["og:title"] != `Tom & Jerry "x" á` {
		t.Errorf("og:title = %q", og["og:title"])
	}
	if og["og:image"] != "https://ejemplo.invalid/a.jpg" {
		t.Errorf("og:image = %q", og["og:image"])
	}
}

func TestParsearVistaPreviaElegeVideoYResuelveRelativas(t *testing.T) {
	base := mustURL(t, "https://ejemplo.invalid/p/1")
	html := `<meta property="og:video" content="/viejo.mp4">
<meta property="og:video:secure_url" content="https://cdn.ejemplo.invalid/video.mp4">
<meta property="og:image" content="/img.jpg">
<meta property="og:site_name" content="Sitio">
<meta property="og:title" content="2.9K reactions · 172 shares | Hola | Facebook">`
	pv := parsearVistaPrevia(html, base)
	if pv.Video != "https://cdn.ejemplo.invalid/video.mp4" {
		t.Errorf("video = %q", pv.Video)
	}
	if pv.Imagen != "https://ejemplo.invalid/img.jpg" {
		t.Errorf("imagen = %q", pv.Imagen)
	}
	if pv.Titulo != "Hola" || pv.Sitio != "Sitio" {
		t.Errorf("titulo = %q, sitio = %q", pv.Titulo, pv.Sitio)
	}
}

func TestLimpiarTitulo(t *testing.T) {
	casos := map[string]string{
		"2.9K reactions · 172 shares | EVERYBODY WANTS TO RULE THE WORLD 🌎 - Tears For Fears #80s | Choty": "EVERYBODY WANTS TO RULE THE WORLD 🌎 - Tears For Fears #80s | Choty",
		"12 veces compartido · 3 reproducciones | Video":                                                   "Video",
		"12 reacciones · 4 comentarios | Foto del día":                                                     "Foto del día",
		"Publicación de prueba | Facebook":                                                                 "Publicación de prueba",
		"5 bananas en la mesa":                                                                             "5 bananas en la mesa",
		"   ":                                                                                              "",
		"100K views | Instagram":                                                                           "Instagram",
	}
	for entrada, quiero := range casos {
		if got := limpiarTitulo(entrada); got != quiero {
			t.Errorf("limpiarTitulo(%q) = %q, se esperaba %q", entrada, got, quiero)
		}
	}
}

// TestPlanVistaPreviaImagenConHTTP: la página no tiene video, pero su og:image es una foto que se baja.
func TestPlanVistaPreviaImagenConHTTP(t *testing.T) {
	permitirLocales(t)
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/pagina", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<meta property="og:image" content="%s/foto.png"><meta property="og:title" content="3 reactions · 1 shares | Mi foto">`, srv.URL)
	})
	mux.HandleFunc("/foto.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(pngDe(t, image.NewNRGBA(image.Rect(0, 0, 8, 8))))
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	d := &Descargador{}
	r, err := d.planVistaPrevia(srv.URL+"/pagina", LimitesPorDefecto()).correr(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatalf("vista previa: %v", err)
	}
	if len(r.Fotos) != 1 || r.Video != nil {
		t.Fatalf("resultado = %d fotos, video %v", len(r.Fotos), r.Video)
	}
	if r.Titulo != "Mi foto" {
		t.Errorf("titulo = %q", r.Titulo)
	}
	if r.Fotos[0].Mimetype != "image/png" {
		t.Errorf("mimetype = %q", r.Fotos[0].Mimetype)
	}
}

func TestLeerVistaPreviaRechazaLocalSinPermiso(t *testing.T) {
	if _, err := leerVistaPrevia(context.Background(), "http://127.0.0.1:9/x"); err == nil {
		t.Error("una página local no se lee")
	}
}
