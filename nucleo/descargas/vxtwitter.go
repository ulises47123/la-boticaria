package descargas

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Plan vxTwitter (CONTRATO-CUENTA-X.md, «Sin sesión»): pide la publicación a api.vxtwitter.com, un servicio de
// terceros, y baja sus medios. Solo corre si está encendido (ConVxTwitter) y la URL es un status de X.

// baseVxTwitter es la raíz de la API. Los tests la cambian por un servidor de prueba.
var baseVxTwitter = "https://api.vxtwitter.com"

var reStatusX = regexp.MustCompile(`/status/(\d+)`)

// idStatusX devuelve el id de la publicación si el enlace es un status de X (también x.com/i/status/<id>).
func idStatusX(enlace string) (string, bool) {
	if !esX(enlace) {
		return "", false
	}
	u, err := url.Parse(strings.TrimSpace(enlace))
	if err != nil {
		return "", false
	}
	m := reStatusX.FindStringSubmatch(u.Path)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// vxMedio es un medio de la publicación: "image", "video" o "gif" y su URL de descarga.
type vxMedio struct {
	Tipo, URL string
}

// vxPublicacion son los datos útiles de la respuesta de vxTwitter.
type vxPublicacion struct {
	Texto    string
	Sensible bool
	Medios   []vxMedio
}

// vxRespuesta es el JSON de api.vxtwitter.com/Twitter/status/<id> (solo los campos que usamos).
type vxRespuesta struct {
	Text              string `json:"text"`
	PossiblySensitive bool   `json:"possibly_sensitive"`
	MediaExtended     []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"media_extended"`
}

// parsearVxTwitter lee la respuesta. Los medios de otro tipo se descartan.
func parsearVxTwitter(datos []byte) (vxPublicacion, error) {
	var r vxRespuesta
	if err := json.Unmarshal(datos, &r); err != nil {
		return vxPublicacion{}, err
	}
	out := vxPublicacion{Texto: r.Text, Sensible: r.PossiblySensitive}
	for _, m := range r.MediaExtended {
		switch m.Type {
		case "image", "video", "gif":
		default:
			continue
		}
		if strings.TrimSpace(m.URL) == "" {
			continue
		}
		u := m.URL
		if m.Type == "image" {
			u = origenFoto(u)
		}
		out.Medios = append(out.Medios, vxMedio{Tipo: m.Type, URL: u})
	}
	return out, nil
}

// origenFoto pide la foto original (name=orig) cuando es de pbs.twimg.com/media.
func origenFoto(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.Hostname() != "pbs.twimg.com" || !strings.HasPrefix(p.Path, "/media/") {
		return u
	}
	q := p.Query()
	q.Set("name", "orig")
	p.RawQuery = q.Encode()
	return p.String()
}

// leerVxTwitter pide la publicación a la API (15 s como máximo, con tope de bytes).
func leerVxTwitter(ctx context.Context, base, id string) (vxPublicacion, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/Twitter/status/"+id, nil)
	if err != nil {
		return vxPublicacion{}, err
	}
	req.Header.Set("User-Agent", uaNavegador)
	resp, err := clienteConTimeout(tiempoPagina).Do(req)
	if err != nil {
		return vxPublicacion{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return vxPublicacion{}, errHTTP(resp.StatusCode)
	}
	cuerpo, err := io.ReadAll(io.LimitReader(resp.Body, maximoPagina))
	if err != nil {
		return vxPublicacion{}, err
	}
	return parsearVxTwitter(cuerpo)
}

// planVxTwitter baja la publicación por vxTwitter: un video (el mismo camino que los demás) o las fotos.
func (d *Descargador) planVxTwitter(enlace string, lim Limites) plan {
	return plan{nombre: "vxtwitter", activo: vxActivo, correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
		id, ok := idStatusX(enlace)
		if !ok {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "no es un status de X"}
		}
		pub, err := leerVxTwitter(ctx, baseVxTwitter, id)
		if err != nil {
			return nil, tecnico("vxtwitter: "+err.Error(), textoGenerico)
		}
		titulo := limpiarTitulo(pub.Texto)
		for _, m := range pub.Medios {
			if m.Tipo == "image" {
				continue
			}
			archivo, err := bajarArchivo(ctx, m.URL, dir, int64(lim.MegasDocumentoVideoMax)*megaByte)
			if err != nil {
				return nil, tecnico(err.Error(), textoGenerico)
			}
			v, err := d.videoListo(ctx, archivo, dir, titulo, 0, lim, em)
			if err != nil {
				return nil, err
			}
			return &Resultado{Titulo: titulo, Video: v, Sensible: pub.Sensible}, nil
		}
		var rutas []string
		for i, m := range pub.Medios {
			// cada foto en su subcarpeta: bajarArchivo siempre escribe el mismo nombre dentro de la carpeta
			sub := filepath.Join(dir, fmt.Sprintf("foto-%d", i))
			if err := os.MkdirAll(sub, 0o755); err != nil {
				return nil, ErrorUsuario{Texto: textoGenerico, Detalle: err.Error()}
			}
			archivo, err := bajarArchivo(ctx, m.URL, sub, int64(lim.MegasDocumentoVideoMax)*megaByte)
			if err != nil {
				continue
			}
			rutas = append(rutas, archivo)
		}
		fotos, omitidas, err := d.fotosDe(ctx, dir, rutas, em)
		if err != nil {
			return nil, err
		}
		if len(fotos) == 0 {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "vxtwitter no dejó fotos válidas"}
		}
		return &Resultado{Titulo: titulo, Fotos: fotos, Omitidas: omitidas, Sensible: pub.Sensible}, nil
	}}
}
