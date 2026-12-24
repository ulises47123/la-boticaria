package descargas

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Contenido (PLANES.md): baja lo que haya en un enlace de /ins. Primero resuelve el enlace (paso 0), y
// después prueba los planes en orden; cada plan trabaja en su propia subcarpeta.

const (
	tiempoCompresion    = 5 * time.Minute // tope de la compresión de video (escalón B)
	margenCompresion    = 4               // MB por debajo de MegasVideoMax al que apunta la compresión
	kbpsAudioCompresion = 128             // audio AAC de la compresión
	kbpsMinimoVideo     = 100             // por debajo de esto el video ya no sirve; no bajamos más
)

// plan es un intento de bajar el contenido de un enlace.
type plan struct {
	nombre string
	activo func(ctx context.Context) bool // nil = siempre; si devuelve false, el plan se salta sin contar como falla
	correr func(ctx context.Context, dir string, em *emisor) (*Resultado, error)
}

// errDefinitivo es un error que corta la cadena de planes: probar otro no tiene sentido.
type errDefinitivo struct{ err error }

func (e errDefinitivo) Error() string { return e.err.Error() }
func (e errDefinitivo) Unwrap() error { return e.err }

// esDefinitivo dice si un error corta la cadena: los marcados como definitivos y la cancelación.
func esDefinitivo(err error) bool {
	var d errDefinitivo
	return errors.As(err, &d) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// Contenido baja lo que haya en el enlace: uno o más videos, una o más fotos, o las dos cosas.
func (d *Descargador) Contenido(ctx context.Context, enlace string, avance Avance) (*Resultado, error) {
	return d.contenido(ctx, enlace, avance, VideosMaximos)
}

// contenido es Contenido con un tope de videos.
func (d *Descargador) contenido(ctx context.Context, enlace string, avance Avance, maxVideos int) (*Resultado, error) {
	ctx, est := estadoDe(ctx)
	est.causa, est.dijoNoExiste = "", false
	if err := d.validar(); err != nil {
		return nil, publico(err)
	}
	objetivo, err := destino(enlace, modoEnlace)
	if err != nil {
		return nil, publico(err)
	}
	res := resolverEnlace(ctx, objetivo)
	if esBloqueoGoogle(res.url) {
		return nil, ErrorUsuario{Texto: textoBloqueoGoogle}
	}
	if final, err := destino(res.url, modoEnlace); err == nil {
		res.url = final
	} else {
		res.url = objetivo
	}
	if res.imgurl != "" {
		if imagen, err := destino(res.imgurl, modoEnlace); err == nil {
			res.imgurl = imagen
		} else {
			res.imgurl = ""
		}
	}
	lim := d.limites()
	lim.maxVideos = maxVideos
	var r *Resultado
	err = d.ejecutar(ctx, avance, func(ctx context.Context, dir string, em *emisor) error {
		var err error
		r, err = d.cadena(ctx, dir, em, d.planesPara(res, lim), []string{objetivo, res.url, res.imgurl})
		if err != nil {
			return err
		}
		em.etapa(EtapaListo, 100)
		return nil
	})
	if err != nil {
		// X pidió sesión en algún plan: el bot lo explica (la persona puede pedirle al dueño que la inicie)
		if est.fallaSesion && !est.noExiste && (esX(objetivo) || esX(res.url)) {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "el enlace de X pide iniciar sesión", PideSesionX: true}
		}
		if esTikTok(res.url) || esX(res.url) {
			return nil, avisoEnlace(publico(err), est)
		}
		return nil, publico(err)
	}
	terminarResultado(r, res.url)
	return r, nil
}

// planesPara arma los planes en orden: el archivo directo (si la URL ya es un archivo), luego la tabla de
// PLANES.md (TikTok o no), la vista previa y, al final, la imagen de Google Imágenes.
func (d *Descargador) planesPara(res enlaceResuelto, lim Limites) []plan {
	var planes []plan
	if strings.HasPrefix(res.tipo, "image/") || strings.HasPrefix(res.tipo, "video/") {
		planes = append(planes, d.planDirecto(res.url, lim))
	}
	switch {
	case esTikTok(res.url):
		// TikTok: yt-dlp y gallery-dl sin sesión; después, los dos con la sesión guardada (si la hay)
		planes = append(planes, d.planYtdlp(res.url, lim))
		if d.galleryConfigurado() {
			planes = append(planes, d.planGalleryDl(res.url, lim))
		}
		planes = append(planes, d.conSesionTikTok(d.planYtdlp(res.url, lim)))
		if d.galleryConfigurado() {
			planes = append(planes, d.conSesionTikTok(d.planGalleryDl(res.url, lim)))
		}
	case esX(res.url):
		// X: yt-dlp y gallery-dl, los dos con la sesión guardada si la hay; vxTwitter y, si no hay nada para
		// bajar, la imagen de la publicación (estos dos solo si vxTwitter está encendido y es un status)
		planes = append(planes, d.planYtdlp(res.url, lim))
		if d.galleryConfigurado() {
			planes = append(planes, d.planGalleryDl(res.url, lim))
		}
		if _, ok := idStatusX(res.url); ok {
			planes = append(planes, d.planVxTwitter(res.url, lim), d.planCaptura(res.url))
		}
	default:
		planes = append(planes, d.planYtdlp(res.url, lim))
		if d.galleryConfigurado() {
			planes = append(planes, d.planGalleryDl(res.url, lim))
		}
	}
	// la vista previa de TikTok y de X no sirve: da una foto suelta sin sonido o el logo del sitio
	if !esTikTok(res.url) && !esX(res.url) {
		planes = append(planes, d.planVistaPrevia(res.url, lim))
	}
	if res.imgurl != "" && res.imgurl != res.url {
		planes = append(planes, d.planDirecto(res.imgurl, lim))
	}
	return planes
}

// galleryConfigurado dice si hay gallery-dl. Sin él, los planes que lo usan se saltan.
func (d *Descargador) galleryConfigurado() bool {
	return len(d.GalleryDL) > 0 && d.GalleryDL[0] != ""
}

// planYtdlp baja el video con yt-dlp (formatos hasta 720p, preferidos los que entran en MegasVideoMax).
func (d *Descargador) planYtdlp(enlace string, lim Limites) plan {
	return plan{nombre: "yt-dlp", correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
		extra := d.argsCookies(ctx, enlace)
		infos, total, err := d.bajarTodos(ctx, dir, modoEnlace, enlace, lim.MinutosEnlace, lim.MegasDocumentoVideoMax, lim.MegasVideoMax, em,
			append(argsVarios(enlace, lim.maxVideos), extra...))
		if err != nil {
			d.registrarFallaSesion(ctx, extra != nil && esX(enlace), textoError(err))
			if esTikTok(enlace) && reNoExisteTikTok.MatchString(textoError(err)) {
				_, est := estadoDe(ctx)
				est.noExiste = true
			}
			return nil, err
		}
		origenes := make([]origenVideo, len(infos))
		for i, info := range infos {
			origenes[i] = origenVideo{info.archivo, float64(info.segundos)}
		}
		r, err := d.videosListos(ctx, origenes, total, infos[0].titulo, dir, lim, em)
		if err != nil {
			return nil, err
		}
		if lim.maxVideos > 1 && esPublicacionMixta(enlace) && d.galleryConfigurado() {
			d.sumarFotos(ctx, r, enlace, dir, extra, em)
		}
		return r, nil
	}}
}

// planGalleryDl baja la publicación con gallery-dl: video, fotos con música (video) o fotos.
func (d *Descargador) planGalleryDl(enlace string, lim Limites) plan {
	return plan{nombre: "gallery-dl", correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
		extra := d.argsCookies(ctx, enlace)
		salida, err := d.correrGalleryDl(ctx, insertarAntesDe(argsGalleryDl(dir, enlace), 1, extra))
		if err != nil {
			d.registrarFallaSesion(ctx, extra != nil && esX(enlace), salida)
			return nil, tecnico("gallery-dl: "+detalleGallery(salida), "")
		}
		g, err := leerGaleria(dir)
		if err != nil {
			return nil, ErrorUsuario{Texto: "No pude leer lo que bajé.", Detalle: err.Error()}
		}
		switch {
		case len(g.videos) > 0:
			origenes := make([]origenVideo, len(g.videos))
			for i, v := range g.videos {
				origenes[i] = origenVideo{archivo: v}
			}
			origenes[0].segundos = g.duracion
			r, err := d.videosListos(ctx, origenes, 0, g.titulo, dir, lim, em)
			if err != nil {
				return nil, err
			}
			r.Sensible = g.sensible
			if len(g.imagenes) > 0 && !esTikTok(enlace) {
				d.agregarFotos(ctx, r, dir, g.imagenes, em)
			}
			return r, nil
		case len(g.imagenes) > 0 && g.audio != "":
			v, err := d.galeriaFotos(ctx, g, g.titulo, dir, lim, em)
			if err != nil {
				return nil, err
			}
			return &Resultado{Titulo: g.titulo, Video: v, Sensible: g.sensible}, nil
		case len(g.imagenes) > 0:
			fotos, omitidas, err := d.fotosDe(ctx, dir, g.imagenes, em)
			if err != nil {
				return nil, err
			}
			return &Resultado{Titulo: g.titulo, Fotos: fotos, Omitidas: omitidas, Sensible: g.sensible}, nil
		}
		d.registrarFallaSesion(ctx, extra != nil && esX(enlace), salida)
		return nil, ErrorUsuario{Texto: textoSinArchivos, Detalle: "gallery-dl no dejó archivos"}
	}}
}

// planVistaPrevia usa las etiquetas og de la página: video, o imagen si no hay video.
// Sus fallos son genéricos para que no tapen el mensaje más específico de yt-dlp o gallery-dl.
func (d *Descargador) planVistaPrevia(pagina string, lim Limites) plan {
	return plan{nombre: "vista previa", correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
		pv, err := leerVistaPrevia(ctx, pagina)
		if err != nil {
			return nil, tecnico(err.Error(), textoGenerico)
		}
		titulo := pv.Titulo
		if titulo == "" {
			titulo = pv.Sitio
		}
		var errVideo error
		if pv.Video != "" {
			archivo, err := bajarArchivo(ctx, pv.Video, dir, int64(lim.MegasDocumentoVideoMax)*megaByte)
			if err == nil {
				v, err := d.videoListo(ctx, archivo, dir, titulo, 0, lim, em)
				if err == nil {
					return &Resultado{Titulo: titulo, Video: v}, nil
				}
				if esDefinitivo(err) {
					return nil, err
				}
				errVideo = err
			} else {
				errVideo = tecnico(err.Error(), textoGenerico)
			}
		}
		if pv.Imagen != "" {
			archivo, err := bajarArchivo(ctx, pv.Imagen, dir, int64(lim.MegasDocumentoVideoMax)*megaByte)
			if err == nil {
				fotos, omitidas, err := d.fotosDe(ctx, dir, []string{archivo}, em)
				if err == nil {
					return &Resultado{Titulo: titulo, Fotos: fotos, Omitidas: omitidas}, nil
				}
			}
		}
		if errVideo != nil {
			return nil, errVideo
		}
		return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "la vista previa no tiene video ni imagen"}
	}}
}

// planDirecto baja el enlace tal cual: si es una imagen, fotos; si no, un video.
func (d *Descargador) planDirecto(enlace string, lim Limites) plan {
	return plan{nombre: "directo", correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
		archivo, err := bajarArchivo(ctx, enlace, dir, int64(lim.MegasDocumentoVideoMax)*megaByte)
		if err != nil {
			return nil, tecnico(err.Error(), textoGenerico)
		}
		if esImagenArchivo(archivo) {
			fotos, omitidas, err := d.fotosDe(ctx, dir, []string{archivo}, em)
			if err != nil {
				return nil, err
			}
			return &Resultado{Fotos: fotos, Omitidas: omitidas}, nil
		}
		v, err := d.videoListo(ctx, archivo, dir, "", 0, lim, em)
		if err != nil {
			return nil, err
		}
		return &Resultado{Video: v}, nil
	}}
}

// cadena prueba los planes en orden. Un error definitivo corta; los demás pasan al siguiente plan. Si todos
// fallan, devuelve el error más específico.
func (d *Descargador) cadena(ctx context.Context, dir string, em *emisor, planes []plan, ocultar []string) (*Resultado, error) {
	var fallas []error
	for i, p := range planes {
		if p.activo != nil && !p.activo(ctx) {
			continue
		}
		sub := filepath.Join(dir, fmt.Sprintf("plan-%d", i))
		if err := os.MkdirAll(sub, 0o755); err != nil {
			return nil, ErrorUsuario{Texto: textoGenerico, Detalle: err.Error()}
		}
		// un plan que no avanza se corta y sigue el próximo, para que uno trabado no gaste todo el tiempo
		pctx, soltar := vigilar(ctx, sub)
		r, err := p.correr(pctx, sub, em)
		trabado := errors.Is(context.Cause(pctx), errTrabado)
		soltar()
		if err == nil {
			r.Plan = p.nombre
			return r, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if trabado {
			err = ErrorUsuario{Texto: textoTiempo, Detalle: errTrabado.Error()}
		}
		logFalla(p.nombre, err, append(ocultar, dir, sub))
		if esDefinitivo(err) {
			return nil, err
		}
		_, est := estadoDe(ctx)
		est.anotarFalla(err)
		fallas = append(fallas, err)
	}
	if len(fallas) == 0 {
		return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "no hay planes para este enlace"}
	}
	elegido := publico(fallas[0])
	for _, f := range fallas[1:] {
		elegido = masEspecifico(elegido, f)
	}
	return nil, elegido
}

// logFalla anota en el registro por qué falló un plan. Quita los enlaces y las rutas de trabajo del detalle.
func logFalla(nombre string, err error, ocultar []string) {
	detalle := err.Error()
	var eu ErrorUsuario
	if errors.As(err, &eu) && eu.Detalle != "" {
		detalle = eu.Detalle
	}
	for _, o := range ocultar {
		if o != "" {
			detalle = strings.ReplaceAll(detalle, o, "<dato oculto>")
		}
	}
	log.Printf("descargas: plan %s falló: %s", nombre, detalle)
}

// terminarResultado deja el pie limpio (y el nombre del archivo) en el resultado.
func terminarResultado(r *Resultado, enlace string) {
	titulo := limpiarTitulo(r.Titulo)
	if titulo == "" {
		titulo = tituloPorDefecto(enlace)
	}
	r.Titulo = titulo
	for i, v := range r.Videos() {
		v.Titulo = titulo
		v.NombreArchivo = saneaNombre(titulo) + ".mp4"
		if i > 0 {
			v.NombreArchivo = fmt.Sprintf("%s (%d).mp4", saneaNombre(titulo), i+1)
		}
	}
}

// tituloPorDefecto es el nombre del sitio, para cuando la página no trae título.
func tituloPorDefecto(enlace string) string {
	if esTikTok(enlace) {
		return "TikTok"
	}
	u, err := url.Parse(enlace)
	if err != nil || u.Hostname() == "" {
		return "Descarga"
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// videoListo deja un archivo bajado como video que WhatsApp reproduce. Escalera de PLANES.md: H.264 si entra
// en MegasVideoMax; si no, compresión a ese tamaño; si no alcanza, como documento hasta MegasDocumentoVideoMax;
// si tampoco, error definitivo.
func (d *Descargador) videoListo(ctx context.Context, archivo, dir, titulo string, segundos float64, lim Limites, em *emisor) (*Video, error) {
	mp4, info, err := d.aMp4Compatible(ctx, archivo, dir, em, true)
	if err != nil {
		return nil, err
	}
	seg := info.Segundos
	if seg <= 0 {
		seg = segundos
	}
	if seg > float64(lim.MinutosEnlace*60) {
		return nil, errDefinitivo{ErrorUsuario{Texto: limiteTexto(modoEnlace, lim.MinutosEnlace)}}
	}
	tam, err := tamano(mp4)
	if err != nil {
		return nil, ErrorUsuario{Texto: "No pude leer el video convertido.", Detalle: err.Error()}
	}
	v := &Video{
		Titulo:        titulo,
		Segundos:      int(math.Round(seg)),
		Ancho:         info.Ancho,
		Alto:          info.Alto,
		NombreArchivo: saneaNombre(titulo) + ".mp4",
	}
	maximo := int64(lim.MegasVideoMax) * megaByte
	if tam <= maximo {
		return cargarMP4(mp4, v)
	}
	// escalón B: comprimir a un tamaño que entre como video
	if c, err := d.comprimir(ctx, mp4, dir, seg, info, lim, em); err == nil {
		if tc, err := tamano(c); err == nil && tc <= maximo {
			final, err := d.probar(ctx, c)
			if err != nil {
				return nil, err
			}
			v.Ancho, v.Alto = final.Ancho, final.Alto
			return cargarMP4(c, v)
		}
	} else {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		log.Printf("descargas: compresión de video sin resultado: %s", motivoCompresion(err))
	}
	// escalón C: el MP4 compatible como documento
	if tam <= int64(lim.MegasDocumentoVideoMax)*megaByte {
		v.ComoDocumento = true
		return cargarMP4(mp4, v)
	}
	// escalón D
	return nil, errDefinitivo{ErrorUsuario{Texto: fmt.Sprintf("El video pesa %.1f MB: es demasiado grande para mandarlo por WhatsApp.", mb(tam))}}
}

// motivoCompresion deja el motivo de una compresión fallida sin datos del archivo.
func motivoCompresion(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "pasó el tiempo máximo"
	}
	var eu ErrorUsuario
	if errors.As(err, &eu) && eu.Detalle != "" {
		return eu.Detalle
	}
	return "ffmpeg no pudo comprimir"
}

// cargarMP4 carga el archivo en el video. Si no se puede leer, no devuelve video.
func cargarMP4(ruta string, v *Video) (*Video, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, ErrorUsuario{Texto: "No pude leer el video convertido.", Detalle: err.Error()}
	}
	v.MP4 = datos
	return v, nil
}

// comprimir recodifica el video en una sola pasada a un tamaño objetivo (MegasVideoMax menos el margen).
func (d *Descargador) comprimir(ctx context.Context, origen, dir string, segundos float64, info infoVideo, lim Limites, em *emisor) (string, error) {
	if segundos <= 0 {
		return "", ErrorUsuario{Texto: "No pude saber la duración del video."}
	}
	kbps, lado := bitrateObjetivo(segundos, lim.MegasVideoMax-margenCompresion)
	em.etapa(EtapaConvirtiendo, 0)
	salida := filepath.Join(dir, "comprimido.mp4")
	cctx, cancelar := context.WithTimeout(ctx, tiempoCompresion)
	defer cancelar()
	if err := d.recodificar(cctx, origen, dir, info.Codec, func(origen string) []string {
		return argsComprimir(origen, salida, kbps, lado, info.Ancho, info.Alto)
	}); err != nil {
		return "", err
	}
	return salida, nil
}

// bitrateObjetivo calcula el bitrate de video para que el archivo pese megas MB: (bits / duración) menos el
// audio. Si el bitrate queda bajo 700 kbps baja a 480p (lado menor), y bajo 400 kbps a 360p (0 = sin escalar).
func bitrateObjetivo(segundos float64, megas int) (kbps, lado int) {
	bits := float64(megas) * megaByte * 8
	kbps = int(bits/segundos/1000) - kbpsAudioCompresion
	switch {
	case kbps < 400:
		lado = 360
	case kbps < 700:
		lado = 480
	}
	return max(kbps, kbpsMinimoVideo), lado
}

// dimensionesParaLadoMenor escala ancho y alto para que el lado menor sea lado (sin agrandar), con medidas pares.
func dimensionesParaLadoMenor(ancho, alto, lado int) (int, int) {
	par := func(x float64) int { return 2 * int(math.Round(x/2)) }
	if lado <= 0 || ancho <= 0 || alto <= 0 || min(ancho, alto) <= lado {
		return par(float64(ancho)), par(float64(alto))
	}
	f := float64(lado) / float64(min(ancho, alto))
	return par(float64(ancho) * f), par(float64(alto) * f)
}

// argsComprimir recodifica a H.264 main yuv420p con AAC 128k, faststart, tasa objetivo con maxrate 1,5× y
// bufsize 2×, y escala al lado pedido.
func argsComprimir(origen, salida string, kbps, lado, ancho, alto int) []string {
	filtro := `scale=trunc(iw/2)*2:trunc(ih/2)*2`
	if ancho > 0 && alto > 0 {
		w, h := dimensionesParaLadoMenor(ancho, alto, lado)
		filtro = fmt.Sprintf("scale=%d:%d", w, h)
	}
	return []string{
		"-i", origen, "-vf", filtro,
		"-c:v", "libx264", "-profile:v", "main", "-pix_fmt", "yuv420p", "-preset", "veryfast",
		"-b:v", fmt.Sprintf("%dk", kbps), "-maxrate", fmt.Sprintf("%dk", kbps*3/2), "-bufsize", fmt.Sprintf("%dk", kbps*2),
		"-c:a", "aac", "-b:a", fmt.Sprintf("%dk", kbpsAudioCompresion),
		"-movflags", "+faststart", salida,
	}
}
