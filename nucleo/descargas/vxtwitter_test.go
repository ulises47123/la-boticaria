package descargas

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// respuestaVxFoto es una respuesta de la API con una foto de pbs.twimg.com (como la del link de prueba).
const respuestaVxFoto = `{
  "text": "Una foto de prueba https://t.co/abc",
  "possibly_sensitive": true,
  "media_extended": [
    {"type": "image", "url": "https://pbs.twimg.com/media/HZcEMi3WYAAW1fz.jpg"},
    {"type": "audio", "url": "https://example.invalid/a.mp3"}
  ]
}`

func TestOrigenFoto(t *testing.T) {
	got := origenFoto("https://pbs.twimg.com/media/HZcEMi3WYAAW1fz.jpg?name=small")
	if !strings.Contains(got, "name=orig") || strings.Contains(got, "small") {
		t.Errorf("origenFoto = %q, se esperaba name=orig", got)
	}
	if got := origenFoto("https://pbs.twimg.com/media/HZcEMi3WYAAW1fz.jpg"); !strings.Contains(got, "name=orig") {
		t.Errorf("origenFoto sin query = %q", got)
	}
	ajena := "https://otro.invalid/foto.jpg?name=small"
	if got := origenFoto(ajena); got != ajena {
		t.Errorf("una foto que no es de pbs.twimg.com no cambia: %q", got)
	}
}

func TestParsearVxTwitter(t *testing.T) {
	pub, err := parsearVxTwitter([]byte(respuestaVxFoto))
	if err != nil {
		t.Fatal(err)
	}
	if !pub.Sensible {
		t.Error("possibly_sensitive true debe quedar como Sensible")
	}
	if len(pub.Medios) != 1 || pub.Medios[0].Tipo != "image" {
		t.Fatalf("medios = %+v, se esperaba una sola imagen (el audio se descarta)", pub.Medios)
	}
	if !strings.Contains(pub.Medios[0].URL, "name=orig") {
		t.Errorf("la foto debe pedirse original: %q", pub.Medios[0].URL)
	}
	if !strings.HasPrefix(pub.Texto, "Una foto de prueba") {
		t.Errorf("texto = %q", pub.Texto)
	}
}

func TestParsearVxTwitterVideoYGif(t *testing.T) {
	datos := []byte(`{"text":"x","media_extended":[
		{"type":"gif","url":"https://video.twimg.com/a.mp4"},
		{"type":"video","url":"https://video.twimg.com/b.mp4"},
		{"type":"video","url":""}]}`)
	pub, err := parsearVxTwitter(datos)
	if err != nil {
		t.Fatal(err)
	}
	if pub.Sensible {
		t.Error("sin possibly_sensitive no es sensible")
	}
	if len(pub.Medios) != 2 || pub.Medios[0].Tipo != "gif" || pub.Medios[1].Tipo != "video" {
		t.Errorf("medios = %+v", pub.Medios)
	}
}

func TestParsearVxTwitterJSONInvalido(t *testing.T) {
	if _, err := parsearVxTwitter([]byte("no es json")); err == nil {
		t.Error("un JSON inválido debe dar error")
	}
}

func TestIdStatusXYVxTwitterSinRed(t *testing.T) {
	// la API de prueba responde con el JSON del link de prueba
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Twitter/status/2132177572494750082" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(respuestaVxFoto))
	}))
	defer srv.Close()
	permitirLocales(t)

	pub, err := leerVxTwitter(context.Background(), srv.URL, "2132177572494750082")
	if err != nil {
		t.Fatalf("leerVxTwitter: %v", err)
	}
	if len(pub.Medios) != 1 {
		t.Errorf("medios = %+v", pub.Medios)
	}
	if _, err := leerVxTwitter(context.Background(), srv.URL, "1"); err == nil {
		t.Error("una respuesta 404 debe dar error")
	}
}

// pngDePrueba devuelve un PNG chico (2x2) válido para que fotosDe lo acepte.
func pngDePrueba(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPlanVxTwitterFotoConServidorDePrueba(t *testing.T) {
	permitirLocales(t)
	imagen := pngDePrueba(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/Twitter/status/42":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"text":"foto","media_extended":[{"type":"image","url":"` + srvURL(r) + `/media/foto.png"}]}`))
		case r.URL.Path == "/media/foto.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(imagen)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	anterior := baseVxTwitter
	baseVxTwitter = srv.URL
	t.Cleanup(func() { baseVxTwitter = anterior })

	dir := t.TempDir()
	p := (&Descargador{}).planVxTwitter("https://x.com/alguien/status/42", LimitesPorDefecto())
	r, err := p.correr(context.Background(), dir, &emisor{ahora: time.Now})
	if err != nil {
		t.Fatalf("planVxTwitter: %v", err)
	}
	if len(r.Fotos) != 1 {
		t.Fatalf("fotos = %d, se esperaba 1", len(r.Fotos))
	}
	if r.Titulo != "foto" {
		t.Errorf("titulo = %q", r.Titulo)
	}
}

// srvURL arma la base del servidor de prueba a partir de la petición (el mismo host).
func srvURL(r *http.Request) string {
	return "http://" + r.Host
}
