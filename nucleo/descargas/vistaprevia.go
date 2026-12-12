package descargas

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Vista previa (plan C de PLANES.md): se lee la página como lo haría un visor de enlaces y se toma el video
// o la imagen de sus etiquetas Open Graph.

var (
	reMeta         = regexp.MustCompile(`(?is)<meta\s[^>]*>`)
	reAtributoMeta = regexp.MustCompile(`(?i)\s(property|name|content)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	// contadores de Facebook e Instagram al principio: "2.9K reactions · 172 shares | "
	reContadores = regexp.MustCompile(`(?i)^\s*(?:[\d.,]+\s*[KMB]?\s+(?:reactions?|reacciones|views?|reproducciones|shares?|veces\s+compartid[oa]s?|comments?|comentarios|likes?|me\s+gusta)\s*(?:[·|]\s*|$))+`)
	// "| Facebook" o "| Instagram" al final
	reSitioFinal = regexp.MustCompile(`(?i)\s*\|\s*(facebook|instagram)\s*$`)
)

const uaVistaPrevia = "facebookexternalhit/1.1"

// paginaPreview son los datos útiles de la vista previa de una página.
type paginaPreview struct {
	Video, Imagen, Titulo, Sitio string
}

// leerVistaPrevia baja la página (como facebookexternalhit, con tope de bytes y de tiempo) y saca sus etiquetas.
func leerVistaPrevia(ctx context.Context, pagina string) (paginaPreview, error) {
	u, err := url.Parse(pagina)
	if err != nil {
		return paginaPreview{}, err
	}
	if err := verificarDestino(u); err != nil {
		return paginaPreview{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pagina, nil)
	if err != nil {
		return paginaPreview{}, err
	}
	req.Header.Set("User-Agent", uaVistaPrevia)
	resp, err := clienteConTimeout(tiempoPagina).Do(req)
	if err != nil {
		return paginaPreview{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return paginaPreview{}, errHTTP(resp.StatusCode)
	}
	cuerpo, err := io.ReadAll(io.LimitReader(resp.Body, maximoPagina))
	if err != nil {
		return paginaPreview{}, err
	}
	return parsearVistaPrevia(string(cuerpo), resp.Request.URL), nil
}

type errHTTP int

func (e errHTTP) Error() string { return "la página respondió con HTTP " + http.StatusText(int(e)) }

// parsearVistaPrevia elige video (secure_url, url, a secas) e imagen de las etiquetas og, con las URL relativas
// resueltas contra la página, y el título limpio.
func parsearVistaPrevia(cuerpo string, base *url.URL) paginaPreview {
	og := parsearMetas(cuerpo)
	pv := paginaPreview{
		Video:  absoluta(base, primero(og, "og:video:secure_url", "og:video:url", "og:video")),
		Imagen: absoluta(base, primero(og, "og:image:secure_url", "og:image:url", "og:image")),
		Sitio:  primero(og, "og:site_name"),
	}
	pv.Titulo = limpiarTitulo(primero(og, "og:title"))
	return pv
}

// parsearMetas devuelve el contenido de cada <meta property|name="..."> (la primera vez que aparece), con las
// entidades HTML decodificadas.
func parsearMetas(cuerpo string) map[string]string {
	salida := map[string]string{}
	for _, etiqueta := range reMeta.FindAllString(cuerpo, -1) {
		atributos := map[string]string{}
		for _, m := range reAtributoMeta.FindAllStringSubmatch(etiqueta, -1) {
			valor := m[2]
			if m[3] != "" {
				valor = m[3]
			}
			atributos[strings.ToLower(m[1])] = html.UnescapeString(valor)
		}
		clave := strings.ToLower(atributos["property"])
		if clave == "" {
			clave = strings.ToLower(atributos["name"])
		}
		if _, ok := salida[clave]; clave != "" && !ok {
			salida[clave] = atributos["content"]
		}
	}
	return salida
}

// primero devuelve el primer valor no vacío de las claves dadas.
func primero(m map[string]string, claves ...string) string {
	for _, c := range claves {
		if v := strings.TrimSpace(m[c]); v != "" {
			return v
		}
	}
	return ""
}

// absoluta resuelve una URL contra la página; "" si no es http o https.
func absoluta(base *url.URL, valor string) string {
	if valor == "" {
		return ""
	}
	ref, err := url.Parse(valor)
	if err != nil {
		return ""
	}
	u := base.ResolveReference(ref)
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return u.String()
}

// limpiarTitulo quita los contadores de reacciones y compartidos del principio y el "| Facebook" o
// "| Instagram" del final. Devuelve "" si no queda nada (el llamador usa el nombre del sitio).
func limpiarTitulo(titulo string) string {
	t := reContadores.ReplaceAllString(titulo, "")
	t = reSitioFinal.ReplaceAllString(t, "")
	return strings.Join(strings.Fields(t), " ")
}
