package descargas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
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
	Nombre   string // nombre visible de quien publicó
	Usuario  string // sin la arroba
	Fecha    string // como la manda X: "Wed Dec 23 20:15:00 +0000 2026"
	Texto    string
	Sensible bool
	Medios   []vxMedio
}

// vxRespuesta es el JSON de api.vxtwitter.com/Twitter/status/<id> (solo los campos que usamos).
type vxRespuesta struct {
	Text              string `json:"text"`
	UserName          string `json:"user_name"`
	UserScreenName    string `json:"user_screen_name"`
	Date              string `json:"date"`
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
	out := vxPublicacion{Nombre: r.UserName, Usuario: r.UserScreenName, Fecha: r.Date, Texto: r.Text, Sensible: r.PossiblySensitive}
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

// planVxTwitter baja la publicación por vxTwitter: los videos (el mismo camino que los demás) y las fotos.
func (d *Descargador) planVxTwitter(enlace string, lim Limites) plan {
	return plan{nombre: "vxtwitter", activo: vxActivo, correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
		id, ok := idStatusX(enlace)
		if !ok {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "no es un status de X"}
		}
		pub, err := leerVxTwitter(ctx, baseVxTwitter, id)
		if err != nil {
			if errors.Is(err, errHTTP(http.StatusNotFound)) {
				_, est := estadoDe(ctx)
				est.noExiste = true
			}
			return nil, tecnico("vxtwitter: "+err.Error(), textoGenerico)
		}
		titulo := limpiarTitulo(pub.Texto)
		var origenes []origenVideo
		var rutas []string
		videos := 0
		var errVideo error
		for i, m := range pub.Medios {
			if m.Tipo != "image" {
				if videos++; videos > max(lim.maxVideos, 1) {
					continue
				}
			}
			// cada medio en su subcarpeta: bajarArchivo siempre escribe el mismo nombre dentro de la carpeta
			sub := filepath.Join(dir, fmt.Sprintf("medio-%d", i))
			if err := os.MkdirAll(sub, 0o755); err != nil {
				return nil, ErrorUsuario{Texto: textoGenerico, Detalle: err.Error()}
			}
			archivo, err := bajarArchivo(ctx, m.URL, sub, int64(lim.MegasDocumentoVideoMax)*megaByte)
			switch {
			case err != nil && m.Tipo != "image":
				errVideo = tecnico(err.Error(), textoGenerico)
			case err != nil:
			case m.Tipo == "image":
				rutas = append(rutas, archivo)
			default:
				origenes = append(origenes, origenVideo{archivo: archivo})
			}
		}
		if len(origenes) > 0 {
			r, err := d.videosListos(ctx, origenes, videos, titulo, dir, lim, em)
			if err != nil {
				return nil, err
			}
			r.Sensible = pub.Sensible
			if len(rutas) > 0 {
				d.agregarFotos(ctx, r, dir, rutas, em)
			}
			return r, nil
		}
		if errVideo != nil {
			return nil, errVideo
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

// planCaptura es el último recurso para un status de X sin nada para bajar (por ejemplo, solo texto): manda
// una imagen de la publicación dibujada con los datos de vxTwitter. No es una captura del navegador: el motor
// no tiene uno.
func (d *Descargador) planCaptura(enlace string) plan {
	activo := func(ctx context.Context) bool { return d.Tarjeta != nil && vxActivo(ctx) }
	return plan{nombre: "captura", activo: activo, correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
		id, _ := idStatusX(enlace)
		pub, err := leerVxTwitter(ctx, baseVxTwitter, id)
		if err != nil {
			return nil, tecnico("captura: "+err.Error(), textoGenerico)
		}
		if strings.TrimSpace(pub.Texto) == "" || pub.Usuario == "" {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "captura: la publicación no trae texto ni autor"}
		}
		em.etapa(EtapaConvirtiendo, 0)
		fecha := ""
		if f, err := time.Parse(time.RubyDate, pub.Fecha); err == nil {
			fecha = f.Local().Format("02/01/2006 15:04")
		}
		imagen, err := d.Tarjeta(pub.Nombre, pub.Usuario, fecha, pub.Texto)
		if err != nil {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "captura: " + err.Error()}
		}
		info, err := analizarImagen(imagen)
		if err != nil {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "captura: " + err.Error()}
		}
		return &Resultado{
			Titulo:   "Publicación de @" + pub.Usuario,
			Fotos:    []Foto{{Datos: imagen, Mimetype: info.Mimetype, Ancho: info.Ancho, Alto: info.Alto}},
			Sensible: pub.Sensible,
		}, nil
	}}
}
