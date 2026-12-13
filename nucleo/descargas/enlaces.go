package descargas

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Paso 0 de Contenido (PLANES.md): resolver enlaces de compartir, acortadores y redirecciones de Google
// Imágenes, sin bajar el contenido. Todo sale por net/http (sin dependencias nuevas).

const (
	maximoSaltos   = 10               // redirecciones que se siguen, como mucho
	tiempoResolver = 10 * time.Second // tiempo total para resolver un enlace
	tiempoPagina   = 15 * time.Second // tiempo para leer una página (vista previa)
	tiempoArchivo  = 3 * time.Minute  // tiempo para bajar un archivo (foto o video)
	maximoPagina   = 2 << 20          // bytes que se leen de una página
	uaNavegador    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
)

// rechazarLocal dice si un host es la PC o la red de casa. Los tests lo cambian para usar httptest.
var rechazarLocal = esDireccionLocal

// esAcortador dice si el enlace hay que seguirlo para saber a dónde lleva. Los tests lo cambian.
var esAcortador = esAcortadorReal

// parametrosRastreo son los parámetros de seguimiento que molestan a gallery-dl; se quitan.
var parametrosRastreo = []string{"rdid", "share_url", "mibextid"}

// hostsAcortadores son los dominios que solo redirigen. facebook.com/share/... se reconoce por la ruta.
var hostsAcortadores = map[string]bool{
	"share.google": true, "fb.watch": true, "pin.it": true, "t.co": true, "bit.ly": true,
	"tinyurl.com": true, "goo.gl": true, "on.soundcloud.com": true,
	"vt.tiktok.com": true, "vm.tiktok.com": true,
}

// enlaceResuelto es el resultado del paso 0.
type enlaceResuelto struct {
	url    string // página (o archivo) a bajar
	imgurl string // imagen de Google Imágenes: último recurso (plan directo)
	tipo   string // Content-Type del destino final si se consultó; "" si no
}

// resolverEnlace sigue acortadores y redirecciones de Google Imágenes, con tope de saltos y de tiempo.
// Si algo falla, sigue con el enlace original (y lo anota en el registro sin el enlace).
func resolverEnlace(ctx context.Context, enlace string) enlaceResuelto {
	ctx, cancelar := context.WithTimeout(ctx, tiempoResolver)
	defer cancelar()
	res := enlaceResuelto{url: enlace}
	conTipo := false
	for i := 0; i < maximoSaltos; i++ {
		u, err := url.Parse(res.url)
		if err != nil {
			break
		}
		limpiarRastreo(u)
		res.url = u.String()
		if pagina, imagen, ok := googleImgres(u); ok {
			if pagina != "" {
				res.url = pagina
			} else {
				res.url = imagen
			}
			res.imgurl = imagen
			conTipo = false
			continue
		}
		if esPaginaGoogleShare(u) {
			// Desde dic. 2026 share.google lleva a google.com/share.google?q=..., una página «Google Image
			// Result» (200, sin redirección) que trae adentro el enlace de la publicación.
			destino, err := destinoEnPaginaGoogle(ctx, res.url)
			if err != nil || destino == "" {
				log.Printf("descargas: no encontré el destino en la página de Google: %v", err)
				break
			}
			res.url = destino
			conTipo = false
			continue
		}
		if !esAcortador(u) {
			break
		}
		final, tipo, err := sondear(ctx, res.url)
		if err != nil {
			log.Printf("descargas: no pude seguir un enlace de compartir: %s", motivoRed(err))
			break
		}
		res.url = final.String()
		res.tipo = tipo
		conTipo = true
	}
	if !conTipo {
		if _, tipo, err := sondear(ctx, res.url); err == nil {
			res.tipo = tipo
		}
	}
	return res
}

// textoBloqueoGoogle se muestra cuando Google frena los pedidos con su página de verificación (/sorry).
const textoBloqueoGoogle = "Google está frenando ese enlace por ahora (pide verificar que no sos un robot). " +
	"Probá de nuevo en unos minutos, o mandá el enlace directo de la publicación."

// esBloqueoGoogle dice si el enlace terminó en la página de verificación de Google (demasiados pedidos).
func esBloqueoGoogle(enlace string) bool {
	u, err := url.Parse(enlace)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	esGoogle := strings.HasPrefix(host, "google.") || strings.HasPrefix(host, "www.google.") || strings.HasPrefix(host, "ipv4.google.") || strings.HasPrefix(host, "ipv6.google.")
	return esGoogle && strings.HasPrefix(u.Path, "/sorry")
}

// esPaginaGoogleShare dice si el enlace es la página intermedia de share.google en google.com.
func esPaginaGoogleShare(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	esGoogle := strings.HasPrefix(host, "google.") || strings.HasPrefix(host, "www.google.")
	return esGoogle && u.Path == "/share.google" && u.Query().Get("q") != ""
}

// reDestinoGoogle reconoce enlaces de publicaciones de los sitios que el bot sabe bajar.
var reDestinoGoogle = regexp.MustCompile(`https?://(?:www\.|m\.|vm\.|vt\.)?(?:` +
	`tiktok\.com/@[\w.\-]+/(?:video|photo)/\d+|` +
	`instagram\.com/(?:p|reel|reels|tv)/[\w\-]+|` +
	`(?:facebook\.com|fb\.watch)/[^\s"'<>\\]+|` +
	`(?:x|twitter)\.com/\w+/status/\d+|` +
	`youtube\.com/(?:watch\?v=|shorts/)[\w\-]+|youtu\.be/[\w\-]+|` +
	`pinterest\.[a-z.]+/pin/\d+)`)

// reImgrefurl saca imgrefurl=... de los enlaces a /imgres que traiga la página.
var reImgrefurl = regexp.MustCompile(`imgrefurl=([^&"'<>\s]+)`)

// destinoEnPaginaGoogle lee la página intermedia de Google (como mucho maximoPagina bytes) y devuelve el
// primer enlace de publicación que encuentre; si no hay, el imgrefurl de algún /imgres.
func destinoEnPaginaGoogle(ctx context.Context, enlace string) (string, error) {
	u, err := url.Parse(enlace)
	if err != nil {
		return "", err
	}
	if err := verificarDestino(u); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, enlace, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", uaNavegador)
	resp, err := clienteConTimeout(tiempoResolver).Do(req)
	if err != nil {
		return "", errors.New(motivoRed(err))
	}
	defer resp.Body.Close()
	cuerpo, err := io.ReadAll(io.LimitReader(resp.Body, maximoPagina))
	if err != nil {
		return "", errors.New(motivoRed(err))
	}
	html := strings.ReplaceAll(string(cuerpo), "&amp;", "&")
	html = strings.ReplaceAll(html, `\u0026`, "&")
	html = strings.ReplaceAll(html, `\/`, "/")
	if m := reDestinoGoogle.FindString(html); m != "" {
		return m, nil
	}
	if m := reImgrefurl.FindStringSubmatch(html); m != nil {
		if d, err := url.QueryUnescape(m[1]); err == nil && esHTTP(d) {
			return d, nil
		}
	}
	return "", errors.New("la página no trae ningún enlace conocido")
}

// limpiarRastreo quita los parámetros de seguimiento de la URL.
func limpiarRastreo(u *url.URL) {
	q := u.Query()
	cambio := false
	for _, k := range parametrosRastreo {
		if q.Has(k) {
			q.Del(k)
			cambio = true
		}
	}
	if cambio {
		u.RawQuery = q.Encode()
	}
}

// googleImgres saca la página (imgrefurl o el parámetro q de /url) y la imagen (imgurl) de un enlace de Google.
// ok es false si no es un enlace de Google Imágenes o no trae nada útil.
func googleImgres(u *url.URL) (pagina, imagen string, ok bool) {
	host := strings.ToLower(u.Hostname())
	if !(strings.HasPrefix(host, "google.") || strings.HasPrefix(host, "www.google.") || strings.HasSuffix(host, ".google.com")) {
		return "", "", false
	}
	q := u.Query()
	switch u.Path {
	case "/imgres":
		pagina = q.Get("imgrefurl")
	case "/url":
		pagina = q.Get("q")
	default:
		return "", "", false
	}
	imagen = q.Get("imgurl")
	if !esHTTP(pagina) {
		pagina = ""
	}
	if !esHTTP(imagen) {
		imagen = ""
	}
	if pagina == "" && imagen == "" {
		return "", "", false
	}
	return pagina, imagen, true
}

// esAcortadorReal dice si el host solo redirige (acortadores y enlaces de compartir de Facebook).
func esAcortadorReal(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	if hostsAcortadores[host] {
		return true
	}
	return (host == "facebook.com" || strings.HasSuffix(host, ".facebook.com")) && strings.HasPrefix(u.Path, "/share/")
}

// esHTTP dice si el texto es una URL http o https.
func esHTTP(texto string) bool {
	u, err := url.Parse(texto)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// verificarDestino rechaza esquemas que no son web y direcciones de la PC o de la red de casa.
func verificarDestino(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("esquema no permitido")
	}
	if rechazarLocal(u.Hostname()) {
		return errors.New("dirección no permitida")
	}
	return nil
}

// clienteConTimeout es el cliente de las descargas de red: sigue hasta maximoSaltos redirecciones y revisa
// cada destino.
func clienteConTimeout(tiempo time.Duration) *http.Client {
	return &http.Client{
		Timeout: tiempo,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maximoSaltos {
				return errors.New("demasiados saltos")
			}
			return verificarDestino(req.URL)
		},
	}
}

// sondear hace un GET (sin leer el cuerpo) y devuelve la URL final y su Content-Type.
func sondear(ctx context.Context, enlace string) (*url.URL, string, error) {
	u, err := url.Parse(enlace)
	if err != nil {
		return nil, "", err
	}
	if err := verificarDestino(u); err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, enlace, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", uaNavegador)
	resp, err := clienteConTimeout(tiempoResolver).Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	return resp.Request.URL, resp.Header.Get("Content-Type"), nil
}

// bajarArchivo baja un archivo a la carpeta dir con un tope de bytes. Devuelve la ruta.
func bajarArchivo(ctx context.Context, enlace, dir string, tope int64) (string, error) {
	u, err := url.Parse(enlace)
	if err != nil {
		return "", err
	}
	if err := verificarDestino(u); err != nil {
		return "", err
	}
	ctx, cancelar := context.WithTimeout(ctx, tiempoArchivo)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, enlace, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", uaNavegador)
	resp, err := clienteConTimeout(tiempoArchivo).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("el archivo respondió con HTTP " + http.StatusText(resp.StatusCode))
	}
	ruta := filepath.Join(dir, "bajado")
	f, err := os.Create(ruta)
	if err != nil {
		return "", err
	}
	n, err := io.Copy(f, io.LimitReader(resp.Body, tope+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if n > tope {
		_ = os.Remove(ruta)
		return "", errors.New("el archivo supera el tope de descarga")
	}
	return ruta, nil
}

// motivoRed deja el motivo de un error de red sin la URL (el enlace es un dato de la persona).
func motivoRed(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) && ue.Err != nil {
		return ue.Err.Error()
	}
	return err.Error()
}
