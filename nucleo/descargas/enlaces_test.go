package descargas

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// permitirLocales deja que los tests usen httptest (127.0.0.1) y restaura el chequeo al terminar.
func permitirLocales(t *testing.T) {
	t.Helper()
	anterior := rechazarLocal
	rechazarLocal = func(string) bool { return false }
	t.Cleanup(func() { rechazarLocal = anterior })
}

// sustituirAcortador cambia qué enlaces se siguen, solo para el test.
func sustituirAcortador(t *testing.T, f func(*url.URL) bool) {
	t.Helper()
	anterior := esAcortador
	esAcortador = f
	t.Cleanup(func() { esAcortador = anterior })
}

func TestResolverImgresDeGoogleUsaLaPagina(t *testing.T) {
	// hosts .invalid: la vista final falla sin red y el resultado no depende de internet
	enlace := "https://www.google.com/imgres?imgrefurl=https%3A%2F%2Fpagina.ejemplo.invalid%2F%40a%2Fvideo%2F1&imgurl=https%3A%2F%2Fimagenes.ejemplo.invalid%2Fx.jpg&tbnid=1"
	res := resolverEnlace(context.Background(), enlace)
	if res.url != "https://pagina.ejemplo.invalid/@a/video/1" {
		t.Errorf("url = %q", res.url)
	}
	if res.imgurl != "https://imagenes.ejemplo.invalid/x.jpg" {
		t.Errorf("imgurl = %q", res.imgurl)
	}
}

func TestResolverGoogleUrlQ(t *testing.T) {
	enlace := "https://www.google.com/url?q=https%3A%2F%2Fpagina.ejemplo.invalid%2Fa%2Fstatus%2F1&sa=U"
	res := resolverEnlace(context.Background(), enlace)
	if res.url != "https://pagina.ejemplo.invalid/a/status/1" {
		t.Errorf("url = %q", res.url)
	}
}

func TestResolverImgresSinPaginaUsaLaImagen(t *testing.T) {
	enlace := "https://www.google.com/imgres?imgurl=https%3A%2F%2Fimagenes.ejemplo.invalid%2Fx.png"
	res := resolverEnlace(context.Background(), enlace)
	if res.url != "https://imagenes.ejemplo.invalid/x.png" || res.imgurl != res.url {
		t.Errorf("url = %q, imgurl = %q", res.url, res.imgurl)
	}
}

func TestGoogleImgresSinDatosNoSeResuelve(t *testing.T) {
	u, _ := url.Parse("https://www.google.com/imgres?q=perro")
	if _, _, ok := googleImgres(u); ok {
		t.Error("imgres sin imgrefurl ni imgurl no debe resolverse")
	}
	u, _ = url.Parse("https://www.google.com/search?q=perro&imgurl=https%3A%2F%2Fx.invalid%2Fa.jpg")
	if _, _, ok := googleImgres(u); ok {
		t.Error("una búsqueda de Google no es Google Imágenes")
	}
}

func TestResolverSigueRedireccionesDeAcortador(t *testing.T) {
	permitirLocales(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("rdid") { // el parámetro de rastreo no debe llegar al servidor
			http.Error(w, "rastreo", http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/b", http.StatusFound)
	})
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/c", http.StatusFound) })
	mux.HandleFunc("/c", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<html></html>")
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	sustituirAcortador(t, func(u *url.URL) bool { return u.Path == "/a" })

	res := resolverEnlace(context.Background(), srv.URL+"/a?rdid=123&v=1")
	if res.url != srv.URL+"/c" {
		t.Errorf("url = %q, se esperaba la final %q", res.url, srv.URL+"/c")
	}
	if !strings.HasPrefix(res.tipo, "text/html") {
		t.Errorf("tipo = %q", res.tipo)
	}
}

func TestSondearLimiteDeSaltos(t *testing.T) {
	permitirLocales(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/loop", http.StatusFound) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	if _, _, err := sondear(context.Background(), srv.URL+"/loop"); err == nil {
		t.Fatal("un bucle de redirecciones debe cortarse")
	}
	sustituirAcortador(t, func(u *url.URL) bool { return true })
	enlace := srv.URL + "/loop"
	res := resolverEnlace(context.Background(), enlace)
	if res.url != enlace {
		t.Errorf("si falla, debe quedar el enlace original: %q", res.url)
	}
}

func TestResolverFallaConEnlaceOriginal(t *testing.T) {
	permitirLocales(t)
	srv := httptest.NewServer(http.NotFoundHandler())
	enlace := srv.URL + "/x"
	srv.Close() // ya no escucha: la conexión falla
	sustituirAcortador(t, func(u *url.URL) bool { return true })
	res := resolverEnlace(context.Background(), enlace)
	if res.url != enlace {
		t.Errorf("url = %q, se esperaba el original %q", res.url, enlace)
	}
}

func TestDestinoLocalRechazadoAlResolver(t *testing.T) {
	// sin permitirLocales: la PC y la red de casa quedan fuera, también al seguir un enlace
	for _, enlace := range []string{"http://127.0.0.1:9/x", "http://localhost/x", "http://192.168.1.1/x"} {
		u, _ := url.Parse(enlace)
		if err := verificarDestino(u); err == nil {
			t.Errorf("verificarDestino(%q) debía rechazar la dirección local", enlace)
		}
	}
	if err := verificarDestino(mustURL(t, "ftp://ejemplo.invalid/x")); err == nil {
		t.Error("ftp no debe permitirse")
	}
	sustituirAcortador(t, func(u *url.URL) bool { return true })
	enlace := "http://192.168.1.1/x"
	if res := resolverEnlace(context.Background(), enlace); res.url != enlace {
		t.Errorf("url = %q, un local no se sigue", res.url)
	}
}

func TestEsAcortador(t *testing.T) {
	casos := map[string]bool{
		"https://share.google/g7gCDhcs9yVSiq6Ob":       true,
		"https://www.facebook.com/share/p/1FkGT6tBKi/": true,
		"https://www.facebook.com/share/v/1KnACqdRht/": true,
		"https://www.facebook.com/reel/1":              false,
		"https://vt.tiktok.com/ZSGr49a5S/":             true,
		"https://www.tiktok.com/@a/video/1":            false,
		"https://t.co/abc":                             true,
		"https://youtu.be/abc":                         false,
	}
	for enlace, quiero := range casos {
		if got := esAcortadorReal(mustURL(t, enlace)); got != quiero {
			t.Errorf("esAcortadorReal(%q) = %v, se esperaba %v", enlace, got, quiero)
		}
	}
}

func TestLimpiarRastreo(t *testing.T) {
	u := mustURL(t, "https://www.facebook.com/x?rdid=abc&share_url=https%3A%2F%2Fy&v=1&mibextid=zz")
	limpiarRastreo(u)
	if u.RawQuery != "v=1" {
		t.Errorf("query = %q, se esperaba solo v=1", u.RawQuery)
	}
}

// mustURL parsea una URL para los tests.
func mustURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", s, err)
	}
	return u
}

func TestPaginaGoogleShareSeReconoce(t *testing.T) {
	for enlace, quiero := range map[string]bool{
		"https://www.google.com/share.google?q=g7gCDhcs9yVSiq6Ob": true,
		"https://google.com.ar/share.google?q=abc":                true,
		"https://www.google.com/share.google":                     false,
		"https://www.google.com/search?q=abc":                     false,
		"https://ejemplo.com/share.google?q=abc":                  false,
	} {
		u, _ := url.Parse(enlace)
		if esPaginaGoogleShare(u) != quiero {
			t.Errorf("%s: se esperaba %v", enlace, quiero)
		}
	}
}

func TestDestinoEnPaginaGoogleSacaElTikTok(t *testing.T) {
	permitirLocales(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/con", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<title>Google Image Result</title><img src="https://www.tiktok.com/api/img/?itemId=1&amp;aid=1988">`+
			`<a href="https://www.tiktok.com/@powerxj/video/7511066780081589510">ver</a>`)
	})
	mux.HandleFunc("/imgres", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<a href="/imgres?imgurl=https%3A%2F%2Fx.com%2Fa.jpg&amp;imgrefurl=https%3A%2F%2Fejemplo.org%2Fnota">x</a>`)
	})
	mux.HandleFunc("/sin", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<html>nada</html>") })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	if d, err := destinoEnPaginaGoogle(context.Background(), srv.URL+"/con"); err != nil || d != "https://www.tiktok.com/@powerxj/video/7511066780081589510" {
		t.Errorf("destino = %q, %v", d, err)
	}
	if d, err := destinoEnPaginaGoogle(context.Background(), srv.URL+"/imgres"); err != nil || d != "https://ejemplo.org/nota" {
		t.Errorf("imgrefurl = %q, %v", d, err)
	}
	if _, err := destinoEnPaginaGoogle(context.Background(), srv.URL+"/sin"); err == nil {
		t.Error("una página sin enlaces conocidos debe dar error")
	}
}

func TestBloqueoGoogleSeReconoce(t *testing.T) {
	if !esBloqueoGoogle("https://www.google.com/sorry/index?continue=https://www.google.com/share.google%3Fq%3Dabc&q=xyz") {
		t.Error("la página /sorry de Google es un bloqueo")
	}
	if esBloqueoGoogle("https://www.google.com/share.google?q=abc") || esBloqueoGoogle("https://ejemplo.com/sorry") {
		t.Error("solo /sorry en Google es bloqueo")
	}
}
