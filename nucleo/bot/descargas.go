package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/wa"
)

// Descargas es lo que el bot necesita del paquete descargas (yt-dlp + ffmpeg).
// *descargas.Descargador lo implementa; los tests usan dobles.
type Descargas interface {
	Buscar(ctx context.Context, consulta string, avance descargas.Avance) (*descargas.Cancion, error)
	VideoYoutube(ctx context.Context, consulta string, avance descargas.Avance) (*descargas.Video, error)
	// Enlace baja solo video (lo usa /circular con enlace).
	Enlace(ctx context.Context, url string, avance descargas.Avance) (*descargas.Video, error)
	// Contenido baja video o fotos de un enlace (lo usa /ins).
	Contenido(ctx context.Context, url string, avance descargas.Avance) (*descargas.Resultado, error)
}

// Textos de progreso (los de la versión de boticaria) y de ayuda (los del JS, con prefijo /).
const (
	textoBuscando      = "🔎 *Buscando…*"
	textoConvirtiendo  = "⚙️ *Convirtiendo…*"
	textoEnviando      = "📤 *Enviando…*"
	textoListo         = "✅ *Listo*"
	textoNoSeBajo      = "❌ *No se pudo bajar*"
	textoCancelado     = "❌ *Cancelado*"
	textoSinDescargas  = "Las descargas no están disponibles en esta versión."
	textoPedirBajar    = "*Decime qué bajar*\n/buscar nombre de la canción\n/yt-m nombre o enlace\n/yt nombre o enlace"
	textoFaltaEnlace   = "*Falta el enlace*\nPegalo después del comando:\n/ins https://vt.tiktok.com/...\nTambién podés pegar varios enlaces juntos, o responder a un video con /ins para convertirlo."
	textoPedidoDup     = "Ese pedido ya se está haciendo."
	textoPedidoUsuario = "Ya tenés varios pedidos en espera. Esperá a que terminen."
	textoPedidoLlena   = "Hay muchos pedidos en espera. Probá de nuevo en un rato."
	textoNoBajoDetalle = "*No se pudo bajar.*"
)

func textoDescargando(porcentaje int) string {
	if porcentaje > 0 {
		return fmt.Sprintf("⬇️ *Descargando*: %d%%", porcentaje)
	}
	return "⬇️ *Descargando*…"
}

// duracionTexto formatea segundos como m:ss.
func duracionTexto(segundos int) string {
	if segundos < 0 {
		segundos = 0
	}
	return fmt.Sprintf("%d:%02d", segundos/60, segundos%60)
}

// esYoutube dice si el enlace es de YouTube (youtube.com, m.youtube.com, youtu.be...).
func esYoutube(enlace string) bool {
	u, err := url.Parse(enlace)
	if err != nil {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	return host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") || host == "youtu.be"
}

// usuarioDe es la cuenta que pide el comando (para los límites por usuario).
func usuarioDe(e *events.Message) string {
	if e.Info.Sender.User != "" {
		return e.Info.Sender.ToNonAD().String()
	}
	return e.Info.Chat.ToNonAD().String()
}

// comandoDescarga atiende /buscar, /youtube-m, /youtube y /ins. Devuelve el resultado para el registro y
// el detalle técnico del error (vacío si no hubo error de descarga).
func (b *Bot) comandoDescarga(e *events.Message, cmd, resto string, rx *reaccion) (string, string) {
	if b.descargas() == nil {
		b.responder(e, textoSinDescargas)
		return "sin_descargas", ""
	}
	switch cmd {
	case "buscar", "youtube-m":
		if resto == "" {
			b.responder(e, textoPedirBajar)
			return "uso", ""
		}
		return b.pedido(e, cmd, resto, textoBuscando, rx, func(ctx context.Context, p *progreso) error {
			return b.enviarCancion(ctx, e, p, resto)
		})
	case "youtube":
		if resto == "" {
			b.responder(e, textoPedirBajar)
			return "uso", ""
		}
		inicial := textoBuscando
		if reEnlace.FindString(resto) != "" {
			inicial = textoDescargando(0)
		}
		return b.pedido(e, cmd, resto, inicial, rx, func(ctx context.Context, p *progreso) error {
			v, err := b.descargas().VideoYoutube(ctx, resto, p.avance)
			if err != nil {
				return err
			}
			return b.enviarVideo(ctx, e, p, v)
		})
	case "enlace":
		forzar, enlace := separarSticker(resto)
		if enlace == "" {
			if res, detalle, hay := b.comandoConvertir(e, rx); hay {
				return res, detalle
			}
			b.responder(e, textoFaltaEnlace)
			return "uso", ""
		}
		if enlaces := enlacesDe(enlace); len(enlaces) > 1 {
			return b.comandoVariosEnlaces(e, enlaces, forzar, rx)
		}
		return b.pedido(e, cmd, enlace, textoDescargando(0), rx, func(ctx context.Context, p *progreso) error {
			r, err := b.bajarContenido(ctx, e, enlace, p.avance)
			if err != nil {
				return err
			}
			return b.enviarContenido(ctx, e, p, r, forzar)
		})
	}
	return "", ""
}

// bajarContenido baja un enlace de /ins con la cuenta de X si corresponde, y aplica el filtro de contenido
// sensible en los grupos.
func (b *Bot) bajarContenido(ctx context.Context, e *events.Message, enlace string, avance descargas.Avance) (*descargas.Resultado, error) {
	ctx = b.contextoCuentaX(ctx, e)
	r, err := b.descargas().Contenido(ctx, enlace, avance)
	if descargas.VencioCuentaX(ctx) {
		b.avisarSesionVencidaX()
	}
	if err != nil {
		return nil, errorDescargaX(err)
	}
	if b.bloqueaSensible(e, r) {
		return nil, descargas.ErrorUsuario{Texto: textoSensibleGrupo}
	}
	return r, nil
}

// separarSticker quita el modificador "s" o "sticker" que puede ir antes del enlace de /ins
// ("/ins s https://..."): las fotos se mandan como sticker. Devuelve si estaba y lo que queda (el enlace).
func separarSticker(resto string) (bool, string) {
	resto = strings.TrimSpace(resto)
	campos := strings.Fields(resto)
	if len(campos) == 0 {
		return false, ""
	}
	if p := strings.ToLower(campos[0]); p == "s" || p == "sticker" {
		return true, strings.TrimSpace(strings.TrimPrefix(resto, campos[0]))
	}
	return false, resto
}

// enviarContenido manda lo que bajó /ins: los videos, cada uno en su mensaje, y después las fotos en orden. El
// pie (título) va en los videos o, si no hay, en la primera foto. Si algo quedó afuera, avisa cuánto se mandó.
func (b *Bot) enviarContenido(ctx context.Context, e *events.Message, p *progreso, r *descargas.Resultado, forzarSticker bool) error {
	videos := r.Videos()
	for _, v := range videos {
		if err := b.enviarVideo(ctx, e, p, v); err != nil {
			return err
		}
	}
	return b.enviarFotos(ctx, e, p, r, forzarSticker, len(videos) == 0)
}

// enviarFotos manda las fotos del resultado y los avisos de lo que quedó afuera. conPie: el título va en la
// primera foto.
func (b *Bot) enviarFotos(ctx context.Context, e *events.Message, p *progreso, r *descargas.Resultado, forzarSticker, conPie bool) error {
	if len(r.Fotos) == 0 && r.Video == nil {
		return errors.New("descargas no devolvió ni video ni fotos")
	}
	p.actualizar(textoEnviando)
	chat, cita := e.Info.Chat, citaDe(e)
	for i, f := range r.Fotos {
		pie := ""
		if conPie && i == 0 && r.Titulo != "" {
			pie = "*" + r.Titulo + "*"
		}
		if err := b.enviarFoto(ctx, chat, cita, f, forzarSticker, pie); err != nil {
			return err
		}
	}
	var avisos []string
	if n := len(r.Videos()); r.VideosOmitidos > 0 {
		avisos = append(avisos, fmt.Sprintf("Mandé %d de %d videos.", n, n+r.VideosOmitidos))
	}
	if r.Omitidas > 0 {
		avisos = append(avisos, fmt.Sprintf("Mandé %d de %d fotos.", len(r.Fotos), len(r.Fotos)+r.Omitidas))
	}
	if len(avisos) > 0 {
		aviso := strings.Join(avisos, "\n")
		if _, err := b.envio.EnviarTexto(ctx, chat, aviso, cita); err != nil {
			log.Printf("[bot] /ins: no pude mandar el aviso de lo que quedó afuera: %v", err)
		}
	}
	return nil
}

// enviarFoto manda una foto como sticker si corresponde (ComoSticker o forzado) y, si la conversión falla
// o no hay conversor, como imagen. Un sticker no lleva pie: en ese caso el pie va como texto aparte.
func (b *Bot) enviarFoto(ctx context.Context, chat types.JID, cita *wa.Cita, f descargas.Foto, forzarSticker bool, pie string) error {
	if forzarSticker || f.ComoSticker {
		if webp, ok := b.fotoAWebp(f); ok {
			if err := b.enviar(ctx, func(ctx context.Context) error {
				return b.salida.EnviarSticker(ctx, chat, webp, f.Animada, cita)
			}); err != nil {
				return err
			}
			if pie != "" {
				if _, err := b.envio.EnviarTexto(ctx, chat, pie, cita); err != nil {
					log.Printf("[bot] /ins: no pude mandar el pie del sticker: %v", err)
				}
			}
			return nil
		}
	}
	return b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarImagen(ctx, chat, f.Datos, f.Mimetype, pie, cita)
	})
}

// fotoAWebp convierte la foto en sticker (animado si es Animada). Devuelve ok = false si no hay conversor
// o la conversión falla: entonces la foto se manda como imagen.
func (b *Bot) fotoAWebp(f descargas.Foto) ([]byte, bool) {
	conv := b.conversorActual()
	if conv == nil {
		return nil, false
	}
	tipo := "imagen"
	if f.Animada {
		tipo = "video"
	}
	webp, err := convertir(b, tipo, func(ctx context.Context) ([]byte, error) {
		if f.Animada {
			return conv.StickerAnimado(ctx, f.Datos, segundosAnimado)
		}
		return conv.StickerDeImagen(ctx, f.Datos)
	})
	if err != nil {
		log.Printf("[bot] /ins: foto sin sticker, va como imagen: %v", err)
		return nil, false
	}
	return webp, true
}

// pedido aplica los límites y el anti-duplicado, muestra el progreso y ejecuta el trabajo.
// Los errores de descargas (ErrorUsuario) muestran al chat solo su Texto; su Detalle va al log y al
// registro. Los demás errores van como "No se pudo bajar" y su detalle solo al log.
// Devuelve el resultado para el registro y el detalle técnico (vacío si no hubo).
func (b *Bot) pedido(e *events.Message, tipo, texto, inicial string, rx *reaccion, trabajo func(context.Context, *progreso) error) (string, string) {
	usuario := usuarioDe(e)
	clave := tipo + "|" + e.Info.Chat.ToNonAD().String() + "|" + strings.ToLower(texto)
	switch b.pedidos.tomar(usuario, clave) {
	case pedidoDuplicado:
		b.responder(e, textoPedidoDup)
		return "duplicado", ""
	case pedidoUsuario:
		b.responder(e, textoPedidoUsuario)
		return "limite", ""
	case pedidoLlena:
		b.responder(e, textoPedidoLlena)
		return "limite", ""
	}
	defer b.pedidos.soltar(usuario, clave)

	p := nuevoProgreso(b.envio, e.Info.Chat, citaDe(e), b.reloj, b.intervalo)
	p.alEnviar = rx.enviando // ⏳ pasa a 📤 cuando empieza a mandarse el resultado
	p.iniciar(inicial)
	if err := trabajo(context.Background(), p); err != nil {
		if errors.Is(err, errDemoro) {
			p.cerrar(textoCancelado)
		} else {
			p.cerrar(textoNoSeBajo)
		}
		var deDescargas descargas.ErrorUsuario
		if errors.As(err, &deDescargas) {
			log.Printf("[bot] /%s: %s (detalle: %s)", tipo, deDescargas.Texto, deDescargas.Detalle)
			b.responder(e, deDescargas.Texto)
			return "error_usuario", deDescargas.Detalle
		}
		if t, ok := textoUsuario(err); ok {
			log.Printf("[bot] /%s: %s", tipo, t)
			b.responder(e, t)
			return "error_usuario", ""
		}
		log.Printf("[bot] /%s: %v", tipo, err)
		b.responder(e, textoNoBajoDetalle)
		return "error", ""
	}
	p.cerrar(textoListo)
	return "ok", ""
}

// enviarCancion baja la canción y la manda: carátula (sin pie), texto con el nombre y el audio.
// Sin carátula, va solo el texto y el audio. Todo cita el pedido.
func (b *Bot) enviarCancion(ctx context.Context, e *events.Message, p *progreso, consulta string) error {
	c, err := b.descargas().Buscar(ctx, consulta, p.avance)
	if err != nil {
		return err
	}
	p.actualizar(textoEnviando)
	chat, cita := e.Info.Chat, citaDe(e)
	if len(c.Caratula) > 0 {
		if err := b.salida.EnviarImagen(ctx, chat, c.Caratula, "image/jpeg", "", cita); err != nil {
			return err
		}
	}
	pie := "*" + c.Titulo + "*"
	if c.Artista != "" {
		pie += "\n_" + c.Artista + " · " + duracionTexto(c.Segundos) + "_"
	} else {
		pie += "\n_" + duracionTexto(c.Segundos) + "_"
	}
	if _, err := b.envio.EnviarTexto(ctx, chat, pie, cita); err != nil {
		return err
	}
	if c.ComoDocumento {
		return b.salida.EnviarDocumento(ctx, chat, c.MP3, "audio/mpeg", c.NombreArchivo, "", cita)
	}
	return b.salida.EnviarAudio(ctx, chat, c.MP3, "audio/mpeg", c.Segundos, cita)
}

// enviarVideo manda el video con pie (título y duración) y su miniatura. Como documento si hace falta.
func (b *Bot) enviarVideo(ctx context.Context, e *events.Message, p *progreso, v *descargas.Video) error {
	p.actualizar(textoEnviando)
	chat, cita := e.Info.Chat, citaDe(e)
	pie := "*" + v.Titulo + "*\n_Duración " + duracionTexto(v.Segundos) + "_"
	if v.ComoDocumento {
		return b.salida.EnviarDocumento(ctx, chat, v.MP4, "video/mp4", v.NombreArchivo, pie, cita)
	}
	miniatura := b.miniatura(ctx, v.MP4)
	return b.salida.EnviarVideo(ctx, chat, v.MP4, v.Segundos, v.Ancho, v.Alto, miniatura, pie, cita)
}

// miniatura saca el JPEG de vista previa del video. Sin conversor o si falla, devuelve nil.
func (b *Bot) miniatura(ctx context.Context, mp4 []byte) []byte {
	if b.conversorActual() == nil {
		return nil
	}
	jpeg, _, _, err := b.conversorActual().Miniatura(ctx, mp4)
	if err != nil {
		log.Printf("[bot] sin miniatura del video: %v", err)
		return nil
	}
	return jpeg
}

// comandoCircularEnlace baja el video del enlace (YouTube con VideoYoutube, el resto con Enlace)
// y lo manda como mensaje circular. Devuelve el resultado para el registro y el detalle técnico.
func (b *Bot) comandoCircularEnlace(e *events.Message, enlace string, rx *reaccion) (string, string) {
	if b.descargas() == nil {
		b.responder(e, textoSinDescargas)
		return "sin_descargas", ""
	}
	return b.pedido(e, "circular", enlace, textoDescargando(0), rx, func(ctx context.Context, p *progreso) error {
		var v *descargas.Video
		var err error
		if esYoutube(enlace) {
			v, err = b.descargas().VideoYoutube(ctx, enlace, p.avance)
		} else {
			ctx = b.contextoCuentaX(ctx, e)
			v, err = b.descargas().Enlace(ctx, enlace, p.avance)
			if descargas.VencioCuentaX(ctx) {
				b.avisarSesionVencidaX()
			}
		}
		if err != nil {
			return errorDescargaX(err)
		}
		conv, err := b.conversor()
		if err != nil {
			return err
		}
		p.actualizar(textoConvirtiendo)
		res, err := convertir(b, "video", func(ctx context.Context) (c circular, err error) {
			if c.mp4, c.seg, err = conv.Circular(ctx, v.MP4); err != nil {
				return c, err
			}
			c.ancho, c.alto, _, err = conv.Dimensiones(ctx, c.mp4)
			return c, err
		})
		if errors.Is(err, errDemoro) {
			return err
		}
		if err != nil {
			log.Printf("[bot] /circular con enlace: %v", err)
			return ErrorUsuario{Texto: textoCircularFalla}
		}
		mp4, seg, ancho, alto := res.mp4, res.seg, res.ancho, res.alto
		miniatura := b.miniatura(ctx, mp4)
		p.actualizar(textoEnviando)
		return b.salida.EnviarCircular(ctx, e.Info.Chat, mp4, seg, ancho, alto, miniatura, citaDe(e))
	})
}
