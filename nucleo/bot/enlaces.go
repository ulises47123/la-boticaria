package bot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/medios"
)

const (
	// tamanoMaxEnlace es el tope de una imagen bajada de un enlace directo.
	tamanoMaxEnlace = 15 << 20
	// tiempoEnlace es el plazo de la descarga directa (la imagen o la comprobación de la página).
	tiempoEnlace = 20 * time.Second
	// maxRedirecciones: cuántas redirecciones se siguen.
	maxRedirecciones = 5
)

var (
	errDireccionNoPermitida = errors.New("el enlace apunta a una dirección que no se permite")
	// rangosPrivados son las direcciones a las que no se conecta una descarga de enlace.
	rangosPrivados = mustCIDRs(
		"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16",
		"0.0.0.0/8", "::1/128", "::/128", "fc00::/7", "fe80::/10",
	)
	// extensionesImagen son las que cuentan como imagen directa si el Content-Type no dice otra cosa.
	extensionesImagen = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true, ".bmp": true}
)

func mustCIDRs(cidrs ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}

// ipPrivada dice si la dirección es local o privada (no se descarga de ahí).
func ipPrivada(ip net.IP) bool {
	for _, n := range rangosPrivados {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// nuevoClienteEnlaces crea el cliente de las descargas directas. Con permitirPrivadas = false, cada
// nombre se resuelve antes de conectar y, si alguna dirección es local o privada, no se conecta.
// Como se conecta a la IP ya resuelta, un DNS que cambie de respuesta no sirve para saltarse el control.
// Las redirecciones pasan por el mismo control. Los tests usan permitirPrivadas = true (servidor local).
func nuevoClienteEnlaces(permitirPrivadas bool) *http.Client {
	marcador := &net.Dialer{Timeout: 10 * time.Second}
	tr := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, red, direccion string) (net.Conn, error) {
			host, puerto, err := net.SplitHostPort(direccion)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("sin direcciones para %s", host)
			}
			if !permitirPrivadas {
				for _, ip := range ips {
					if ipPrivada(ip.IP) {
						return nil, errDireccionNoPermitida
					}
				}
			}
			var ultimo error
			for _, ip := range ips {
				c, err := marcador.DialContext(ctx, red, net.JoinHostPort(ip.IP.String(), puerto))
				if err == nil {
					return c, nil
				}
				ultimo = err
			}
			return nil, ultimo
		},
	}
	return &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirecciones {
				return errors.New("demasiadas redirecciones")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return errors.New("esquema de redirección no permitido")
			}
			return nil
		},
	}
}

// tipoMedio devuelve el Content-Type sin parámetros y en minúsculas.
func tipoMedio(ct string) string {
	ct, _, _ = strings.Cut(ct, ";")
	return strings.ToLower(strings.TrimSpace(ct))
}

// esImagenDirecta dice si la respuesta es una imagen: por Content-Type image/*, o por la extensión
// del archivo cuando el servidor no dice que es texto, video o audio.
func esImagenDirecta(ct, ext string) bool {
	if strings.HasPrefix(ct, "image/") {
		return true
	}
	if strings.HasPrefix(ct, "text/") || strings.HasPrefix(ct, "video/") || strings.HasPrefix(ct, "audio/") {
		return false
	}
	return extensionesImagen[ext]
}

// bajarDirecto pide el enlace. Si la respuesta es una imagen, devuelve sus bytes (esImagen = true).
// Si es otra cosa (una página, un video), no baja el cuerpo y devuelve esImagen = false: el llamador
// lo baja con descargas.
func bajarDirecto(ctx context.Context, cliente *http.Client, enlace string) ([]byte, bool, error) {
	u, err := url.Parse(enlace)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, false, errors.New("enlace inválido")
	}
	ctx, cancelar := context.WithTimeout(ctx, tiempoEnlace)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, enlace, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "*/*")
	resp, err := cliente.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	ct := tipoMedio(resp.Header.Get("Content-Type"))
	ext := strings.ToLower(path.Ext(resp.Request.URL.Path))
	if !esImagenDirecta(ct, ext) {
		return nil, false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("HTTP %d al bajar la imagen", resp.StatusCode)
	}
	if resp.ContentLength > tamanoMaxEnlace {
		return nil, false, errors.New("la imagen pasa los 15 MB")
	}
	datos, err := io.ReadAll(io.LimitReader(resp.Body, tamanoMaxEnlace+1))
	if err != nil {
		return nil, false, err
	}
	if len(datos) > tamanoMaxEnlace {
		return nil, false, errors.New("la imagen pasa los 15 MB")
	}
	return datos, true, nil
}

// enlaceDeSticker devuelve el enlace de un /s o /sa sin medio: el del propio texto o, si no, el
// del mensaje citado. Vacío si no hay ninguno.
func enlaceDeSticker(resto string, contenido *waE2E.Message) string {
	if e := reEnlace.FindString(resto); e != "" {
		return e
	}
	return reEnlace.FindString(textoDe(citadoDe(contenido)))
}

// comandoStickerEnlace implementa /s y /sa con un enlace (sin foto ni video adjunto). Imagen directa:
// sticker de imagen. Otra cosa (TikTok, YouTube, Instagram...): se baja el video y se hace sticker
// animado (/s) o con sonido (/sa). Devuelve el resultado para el registro.
func (b *Bot) comandoStickerEnlace(e *events.Message, enlace string, conSonido bool, recorte medios.Recorte, rx *reaccion) string {
	tipo := "s"
	if conSonido {
		tipo = "sa"
	}
	res, _ := b.pedido(e, tipo, enlace+" "+claveRecorte(recorte), textoDescargando(0), rx, func(ctx context.Context, p *progreso) error {
		return b.trabajoStickerEnlace(ctx, e, p, enlace, conSonido, recorte)
	})
	return res
}

// trabajoStickerEnlace hace el sticker de un enlace. Los errores de usuario van como ErrorUsuario.
func (b *Bot) trabajoStickerEnlace(ctx context.Context, e *events.Message, p *progreso, enlace string, conSonido bool, recorte medios.Recorte) error {
	datos, esImagen, err := bajarDirecto(ctx, b.clienteEnlaces, enlace)
	if err != nil {
		log.Printf("[bot] enlace de sticker: %v", err)
		return err
	}
	chat, cita := e.Info.Chat, citaDe(e)
	if esImagen {
		if conSonido {
			return ErrorUsuario{Texto: textoSoloVideoSonido}
		}
		conv, err := b.conversor()
		if err != nil {
			return err
		}
		webp, err := convertir(b, "imagen", func(ctx context.Context) ([]byte, error) {
			return conv.StickerDeImagen(ctx, datos)
		})
		if errors.Is(err, errDemoro) {
			return err
		}
		if err != nil {
			log.Printf("[bot] sticker de enlace (imagen): %v", err)
			return ErrorUsuario{Texto: textoSinStickerFalla}
		}
		p.actualizar(textoEnviando)
		return b.enviar(ctx, func(ctx context.Context) error {
			return b.salida.EnviarSticker(ctx, chat, webp, false, cita)
		})
	}

	// Página o video: se baja con descargas.
	bajador := b.descargas()
	if bajador == nil {
		return ErrorUsuario{Texto: textoSinDescargas}
	}
	var v *descargas.Video
	if esYoutube(enlace) {
		v, err = bajador.VideoYoutube(ctx, enlace, p.avance)
	} else {
		v, err = bajador.Enlace(ctx, enlace, p.avance)
	}
	if err != nil {
		return err
	}
	conv, err := b.conversor()
	if err != nil {
		return err
	}
	p.actualizar(textoConvirtiendo)
	if conSonido {
		res, err := convertir(b, "video", func(ctx context.Context) (r resultadoSticker, err error) {
			r.webp, r.ogg, err = conv.StickerConSonidoRecortado(ctx, v.MP4, recorte)
			return r, err
		})
		if errors.Is(err, errDemoro) {
			return err
		}
		if err != nil {
			log.Printf("[bot] sticker de enlace con sonido: %v", err)
			if texto, ok := textoUsuario(err); ok {
				return ErrorUsuario{Texto: texto}
			}
			return ErrorUsuario{Texto: textoSinStickerFalla}
		}
		webp, ogg := res.webp, res.ogg
		p.actualizar(textoEnviando)
		sinSonido, err := b.enviarStickerSonido(ctx, chat, cita, conv, webp, ogg)
		if err != nil {
			log.Printf("[bot] envío de sticker con sonido: %v", err)
			return ErrorUsuario{Texto: textoSinStickerFalla}
		}
		if sinSonido {
			b.responder(e, textoSinSonido)
		}
		return nil
	}
	webp, err := convertir(b, "video", func(ctx context.Context) ([]byte, error) {
		return conv.StickerAnimado(ctx, v.MP4, segundosAnimado)
	})
	if errors.Is(err, errDemoro) {
		return err
	}
	if err != nil {
		log.Printf("[bot] sticker animado de enlace: %v", err)
		return ErrorUsuario{Texto: textoSinStickerFalla}
	}
	p.actualizar(textoEnviando)
	return b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarSticker(ctx, chat, webp, true, cita)
	})
}
