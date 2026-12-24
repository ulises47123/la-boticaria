package descargas

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Publicaciones con varios videos, o con videos y fotos, y el control de los planes que no avanzan.

const (
	megasVideosTotal = 150              // tope de la suma de videos de un enlace: van todos en memoria
	tiempoFotosExtra = 60 * time.Second // tope para buscar las fotos que acompañan a un video
)

// tiempoQuieto es cuánto puede estar un plan sin escribir nada en su carpeta. Los tests lo achican.
var tiempoQuieto = 2 * time.Minute

var errTrabado = errors.New("el plan se cortó: no avanzó durante el tiempo máximo")

// vigilar devuelve un contexto que se cancela con errTrabado si en dir no cambia nada durante tiempoQuieto.
// Las descargas y las conversiones escriben ahí todo el tiempo: una lenta sigue y una trabada se corta.
func vigilar(ctx context.Context, dir string) (context.Context, context.CancelFunc) {
	ctx, cancelar := context.WithCancelCause(ctx)
	quieto := tiempoQuieto
	go func() {
		reloj := time.NewTicker(quieto / 20)
		defer reloj.Stop()
		antes, ultimo := huella(dir), time.Now()
		for {
			select {
			case <-ctx.Done():
				return
			case <-reloj.C:
			}
			if ahora := huella(dir); ahora != antes {
				antes, ultimo = ahora, time.Now()
			} else if time.Since(ultimo) >= quieto {
				cancelar(errTrabado)
				return
			}
		}
	}()
	return ctx, func() { cancelar(nil) }
}

// huellaDir resume el contenido de una carpeta: cambia cuando se escribe algo.
type huellaDir struct {
	archivos, bytes, fecha int64
}

func huella(dir string) huellaDir {
	var h huellaDir
	_ = filepath.WalkDir(dir, func(_ string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil // un temporal pudo borrarse en el medio
		}
		if info, err := e.Info(); err == nil {
			h.archivos++
			h.bytes += info.Size()
			h.fecha = max(h.fecha, info.ModTime().UnixNano())
		}
		return nil
	})
	return h
}

// esPublicacionMixta dice si el enlace es de una publicación que puede traer varios videos y fotos: un status
// de X o un /p/ de Instagram. Con /video/N o /photo/N, la persona eligió uno solo.
func esPublicacionMixta(enlace string) bool {
	if _, ok := idStatusX(enlace); ok {
		return !strings.Contains(enlace, "/video/") && !strings.Contains(enlace, "/photo/")
	}
	u, err := url.Parse(enlace)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return (host == "instagram.com" || strings.HasSuffix(host, ".instagram.com")) && strings.Contains(u.Path, "/p/")
}

// argsVarios le pide a yt-dlp cuántos videos hay y, si es una publicación, que baje hasta maximo. En los demás
// enlaces sigue bajando uno solo: una lista de reproducción puede tener cientos.
func argsVarios(enlace string, maximo int) []string {
	args := []string{"--print", "after_move:TOTAL %(playlist_count|0)s"}
	if maximo > 1 && esPublicacionMixta(enlace) {
		args = append(args, "--max-downloads", strconv.Itoa(maximo), "-o", "%(id)s-%(playlist_index|0)s.%(ext)s")
	}
	return args
}

// origenVideo es un archivo bajado y su duración según la página (0 = sin dato).
type origenVideo struct {
	archivo  string
	segundos float64
}

// videosListos pasa cada archivo por videoListo. Si alguno falla, sigue con los demás y lo cuenta como omitido;
// solo es un error si no sale ninguno. total es cuántos videos tiene la publicación (0 = los que llegaron).
func (d *Descargador) videosListos(ctx context.Context, origenes []origenVideo, total int, titulo, dir string, lim Limites, em *emisor) (*Resultado, error) {
	total = max(total, len(origenes))
	var listos []*Video
	var primero error
	bytes := 0
	for i, o := range origenes {
		if len(listos) >= max(lim.maxVideos, 1) {
			break
		}
		// cada video en su subcarpeta: las conversiones escriben siempre los mismos nombres
		sub := filepath.Join(dir, fmt.Sprintf("video-%d", i))
		if err := os.MkdirAll(sub, 0o755); err != nil {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: err.Error()}
		}
		v, err := d.videoListo(ctx, o.archivo, sub, titulo, o.segundos, lim, em)
		if ctx.Err() != nil {
			// se acabó el tiempo: se manda lo que ya está. Si la persona canceló, no se manda nada
			if v == nil && (len(listos) == 0 || errors.Is(context.Cause(ctx), context.Canceled)) {
				return nil, ctx.Err()
			}
		}
		if err != nil {
			if primero == nil {
				primero = err
			}
			log.Printf("descargas: un video de la publicación no salió: %s", publico(err).Error())
			continue
		}
		if len(listos) > 0 && bytes+len(v.MP4) > megasVideosTotal*megaByte {
			continue
		}
		bytes += len(v.MP4)
		listos = append(listos, v)
	}
	if len(listos) == 0 {
		return nil, primero
	}
	return &Resultado{Titulo: titulo, Video: listos[0], MasVideos: listos[1:], VideosOmitidos: total - len(listos)}, nil
}

// agregarFotos suma las fotos de una publicación que ya tiene video. Si no se pueden leer, va solo el video.
func (d *Descargador) agregarFotos(ctx context.Context, r *Resultado, dir string, rutas []string, em *emisor) {
	fotos, omitidas, err := d.fotosDe(ctx, dir, rutas, em)
	if err != nil {
		log.Printf("descargas: no pude leer las fotos que acompañan al video")
		return
	}
	r.Fotos, r.Omitidas = fotos, omitidas
}

// sumarFotos busca con gallery-dl las fotos que acompañan a los videos: yt-dlp no las baja ni avisa que están.
func (d *Descargador) sumarFotos(ctx context.Context, r *Resultado, enlace, dir string, cookies []string, em *emisor) {
	ctx, cancelar := context.WithTimeout(ctx, tiempoFotosExtra)
	defer cancelar()
	sub := filepath.Join(dir, "fotos")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		return
	}
	extra := append([]string{"--filter", "extension in ('jpg', 'jpeg', 'png', 'webp')"}, cookies...)
	if _, err := d.correrGalleryDl(ctx, insertarAntesDe(argsGalleryDl(sub, enlace), 1, extra)); err != nil {
		log.Printf("descargas: no pude revisar si la publicación también tiene fotos")
	}
	if g, err := leerGaleria(sub); err == nil && len(g.imagenes) > 0 {
		d.agregarFotos(ctx, r, sub, g.imagenes, em)
		r.Sensible = r.Sensible || g.sensible
	}
}
