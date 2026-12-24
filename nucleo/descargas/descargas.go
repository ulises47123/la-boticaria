// Package descargas envuelve yt-dlp y ffmpeg para bajar música (con metadatos y carátula), videos de
// YouTube y videos de otras páginas. Todo se devuelve en memoria; las carpetas temporales se borran siempre.
package descargas

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	tiempoMaximoTarea   = 600 * time.Second // tiempo máximo por tarea, desde que le toca su turno
	topeMinutosMusica   = 50                // tope duro: la música nunca pasa de 50 minutos
	resultadosBusqueda  = 8                 // ytsearch8: se queda con el primero que pase los filtros
	resolucionPreferida = 480               // igual que resolucionPreferida de config.json de la versión de PC
	largoNombre         = 80                // largo máximo del nombre de archivo
	largoBusqueda       = 120               // largo máximo del texto que se manda a yt-dlp
	maximoCaratula      = 20 << 20          // tope de bajada de la miniatura
	megaByte            = 1 << 20
)

// Etapa es en qué paso va la descarga.
type Etapa string

const (
	EtapaBuscando     Etapa = "buscando"
	EtapaDescargando  Etapa = "descargando"
	EtapaConvirtiendo Etapa = "convirtiendo"
	EtapaListo        Etapa = "listo"
)

// Avance avisa el progreso. Puede ser nil. El porcentaje solo se informa en "descargando"; en el resto va 0,
// y en "listo" va 100.
type Avance func(etapa Etapa, porcentaje int)

// Descargador ejecuta las descargas. Una sola a la vez en todo el paquete.
type Descargador struct {
	GalleryDL []string // comando base de gallery-dl (TikTok), p. ej. {"C:\...\gallery-dl.exe"} o {"/ruta/libpython.so", "-m", "gallery_dl"}; vacío = no usar gallery-dl
	YtDlp     []string // comando base, p. ej. {"C:\\...\\yt-dlp.exe"} o {"/ruta/libpython.so", "/ruta/yt-dlp"}
	FFmpeg    string   // ruta del ejecutable ffmpeg
	JSRuntime string   // valor para --js-runtimes (p. ej. "node"); vacío = no pasar la opción
	Entorno   []string // variables extra "CLAVE=valor"
	Temp      string   // carpeta temporal; subcarpeta única por descarga, borrada siempre al terminar
	Limites   Limites  // los campos en cero toman el valor de LimitesPorDefecto
	// CuentaX es la carpeta de la cuenta de X (cookies.txt y usuario.txt). Vacía = sin cuenta.
	CuentaX string
	// VencidaArchivo es <datos>/cuenta-x-vencida.json: marca la sesión de X como vencida. Vacío = no se marca.
	VencidaArchivo string
	// Tarjeta dibuja la imagen de una publicación de X que no tiene nada para bajar. nil = no se manda imagen.
	Tarjeta func(nombre, usuario, fecha, texto string) ([]byte, error)
}

// Limites son los topes de minutos y megas, iguales a la sección "descargas" de config-por-defecto.json.
type Limites struct {
	MinutosMusica          int
	MinutosVideo           int
	MinutosEnlace          int
	MegasAudioMax          int
	MegasVideoMax          int // el video que pese más de esto se comprime; si no entra, va como documento
	MegasDocumentoVideoMax int // tope del video como documento (el envío carga el archivo entero en el celular)
	MegasDocumentoDesde    int // el audio que pese más de esto se manda como documento
	maxVideos              int // videos por enlace: lo pone contenido; 0 cuenta como uno
}

// LimitesPorDefecto devuelve los límites de la versión de PC.
func LimitesPorDefecto() Limites {
	return Limites{
		MinutosMusica:          30,
		MinutosVideo:           10,
		MinutosEnlace:          20,
		MegasAudioMax:          100,
		MegasVideoMax:          64,
		MegasDocumentoVideoMax: 100,
		MegasDocumentoDesde:    16,
	}
}

// ErrorUsuario es un mensaje para mostrar tal cual a la persona.
type ErrorUsuario struct {
	Texto   string // mensaje para mostrar tal cual a la persona (en español, corto)
	Detalle string // detalle técnico (salida de yt-dlp, gallery-dl, ffmpeg) para el registro; nunca se muestra
	// PideSesionX: el enlace es de X y pidió sesión (y no se pudo bajar). El bot muestra su propio texto.
	PideSesionX bool
}

func (e ErrorUsuario) Error() string { return e.Texto }

// Cancion es el resultado de Buscar. La carátula va aparte para mandarla antes que el audio.
type Cancion struct {
	Titulo, Artista string
	Segundos        int
	MP3             []byte // con ID3 (título, artista, carátula incrustada)
	Caratula        []byte // JPEG cuadrado (nil si no hubo)
	NombreArchivo   string // "<título saneado ≤80>.mp3"
	ComoDocumento   bool   // true si supera el umbral para mandarse como documento
}

// Video es el resultado de VideoYoutube y Enlace.
type Video struct {
	Titulo        string
	Segundos      int
	MP4           []byte // H.264 + AAC, yuv420p, faststart (compatible con WhatsApp)
	Ancho, Alto   int
	NombreArchivo string
	ComoDocumento bool
}

// Buscar baja la primera canción que coincida con el texto (ytsearch8) o el enlace de YouTube dado.
func (d *Descargador) Buscar(ctx context.Context, consulta string, avance Avance) (*Cancion, error) {
	if err := d.validar(); err != nil {
		return nil, err
	}
	objetivo, err := destino(consulta, modoBuscar)
	if err != nil {
		return nil, err
	}
	lim := d.limites()
	minutos := minutosMusica(lim)
	var c *Cancion
	err = d.ejecutar(ctx, avance, func(ctx context.Context, dir string, em *emisor) error {
		r, err := d.bajar(ctx, dir, modoBuscar, objetivo, minutos, lim.MegasAudioMax, 0, em)
		if err != nil {
			return err
		}
		caratula := d.caratula(ctx, dir, r.portada)
		em.etapa(EtapaConvirtiendo, 0)
		salida := filepath.Join(dir, "audio.mp3")
		if err := d.correrFfmpeg(ctx, argsMp3(r.archivo, caratula, salida, bitrateMp3(r.segundos), r.titulo, r.artista)); err != nil {
			return err
		}
		tam, err := tamano(salida)
		if err != nil {
			return ErrorUsuario{Texto: "No pude leer el audio convertido."}
		}
		if tam > int64(lim.MegasAudioMax)*megaByte {
			return ErrorUsuario{Texto: fmt.Sprintf("El archivo pesa %.1f MB y el máximo es %d MB, no lo puedo mandar.", mb(tam), lim.MegasAudioMax)}
		}
		mp3, err := os.ReadFile(salida)
		if err != nil {
			return ErrorUsuario{Texto: "No pude leer el audio convertido."}
		}
		var imagen []byte
		if caratula != "" {
			imagen, _ = os.ReadFile(caratula) // si no se puede leer, se manda sin carátula
		}
		em.etapa(EtapaListo, 100)
		c = &Cancion{
			Titulo:        r.titulo,
			Artista:       r.artista,
			Segundos:      r.segundos,
			MP3:           mp3,
			Caratula:      imagen,
			NombreArchivo: saneaNombre(r.titulo) + ".mp3",
			ComoDocumento: tam > int64(lim.MegasDocumentoDesde)*megaByte,
		}
		return nil
	})
	if err != nil {
		return nil, publico(err)
	}
	return c, nil
}

// VideoYoutube baja un video de YouTube (por texto o enlace) en MP4 compatible con WhatsApp.
func (d *Descargador) VideoYoutube(ctx context.Context, consulta string, avance Avance) (*Video, error) {
	v, err := d.video(ctx, consulta, modoVideo, avance)
	if err != nil {
		return nil, publico(err)
	}
	return v, nil
}

// Enlace baja el video de una página para /circular. Usa Contenido; si la página no tiene video, no sirve.
func (d *Descargador) Enlace(ctx context.Context, url string, avance Avance) (*Video, error) {
	r, err := d.contenido(ctx, url, avance, 1)
	if err != nil {
		return nil, err
	}
	if r.Video == nil {
		return nil, ErrorUsuario{Texto: "Ese enlace tiene fotos, no un video."}
	}
	return r.Video, nil
}

// video es el flujo común de VideoYoutube y Enlace.
func (d *Descargador) video(ctx context.Context, texto string, m modo, avance Avance) (*Video, error) {
	if err := d.validar(); err != nil {
		return nil, err
	}
	objetivo, err := destino(texto, m)
	if err != nil {
		return nil, err
	}
	lim := d.limites()
	minutos := lim.MinutosVideo
	var v *Video
	err = d.ejecutar(ctx, avance, func(ctx context.Context, dir string, em *emisor) error {
		r, err := d.bajar(ctx, dir, m, objetivo, minutos, lim.MegasVideoMax, 0, em)
		if err != nil {
			return err
		}
		mp4, info, err := d.aMp4Compatible(ctx, r.archivo, dir, em, m == modoEnlace)
		if err != nil {
			return err
		}
		tam, err := tamano(mp4)
		if err != nil {
			return ErrorUsuario{Texto: "No pude leer el video convertido."}
		}
		if tam > int64(lim.MegasVideoMax)*megaByte {
			return ErrorUsuario{Texto: fmt.Sprintf("El archivo pesa %.1f MB y el máximo es %d MB, no lo puedo mandar.", mb(tam), lim.MegasVideoMax)}
		}
		datos, err := os.ReadFile(mp4)
		if err != nil {
			return ErrorUsuario{Texto: "No pude leer el video convertido."}
		}
		em.etapa(EtapaListo, 100)
		v = &Video{
			Titulo:        r.titulo,
			Segundos:      r.segundos,
			MP4:           datos,
			Ancho:         info.Ancho,
			Alto:          info.Alto,
			NombreArchivo: saneaNombre(r.titulo) + ".mp4",
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}

// validar revisa que estén las rutas de yt-dlp y ffmpeg.
func (d *Descargador) validar() error {
	if len(d.YtDlp) == 0 || d.YtDlp[0] == "" {
		return ErrorUsuario{Texto: "yt-dlp no está configurado."}
	}
	if d.FFmpeg == "" {
		return ErrorUsuario{Texto: "ffmpeg no está configurado."}
	}
	return nil
}

// limites completa con los valores por defecto los campos que llegaron en cero.
func (d *Descargador) limites() Limites {
	l := d.Limites
	def := LimitesPorDefecto()
	if l.MinutosMusica <= 0 {
		l.MinutosMusica = def.MinutosMusica
	}
	if l.MinutosVideo <= 0 {
		l.MinutosVideo = def.MinutosVideo
	}
	if l.MinutosEnlace <= 0 {
		l.MinutosEnlace = def.MinutosEnlace
	}
	if l.MegasAudioMax <= 0 {
		l.MegasAudioMax = def.MegasAudioMax
	}
	if l.MegasVideoMax <= 0 {
		l.MegasVideoMax = def.MegasVideoMax
	}
	if l.MegasDocumentoVideoMax <= 0 {
		l.MegasDocumentoVideoMax = def.MegasDocumentoVideoMax
	}
	if l.MegasDocumentoDesde <= 0 {
		l.MegasDocumentoDesde = def.MegasDocumentoDesde
	}
	return l
}

// cola deja pasar una sola tarea a la vez. Es un canal (no un mutex) para poder abandonar la espera al cancelar.
var cola = make(chan struct{}, 1)

// ejecutar espera su turno, crea la carpeta temporal, corre la tarea y borra todo al terminar.
// Aplica el tiempo máximo de 600 s y traduce la cancelación a un mensaje para la persona.
func (d *Descargador) ejecutar(ctx context.Context, avance Avance, tarea func(ctx context.Context, dir string, em *emisor) error) error {
	select {
	case cola <- struct{}{}:
	case <-ctx.Done():
		return errCancelada()
	}
	defer func() { <-cola }()
	if ctx.Err() != nil {
		return errCancelada()
	}

	tctx, cancelar := context.WithTimeout(ctx, tiempoMaximoTarea)
	defer cancelar()

	base := d.Temp
	if base == "" {
		base = os.TempDir()
	}
	if err := os.MkdirAll(base, 0o755); err != nil {
		return ErrorUsuario{Texto: "No pude preparar la carpeta temporal."}
	}
	dir, err := os.MkdirTemp(base, "yt-")
	if err != nil {
		return ErrorUsuario{Texto: "No pude preparar la carpeta temporal."}
	}
	defer os.RemoveAll(dir)
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}

	em := &emisor{avance: avance, ahora: time.Now}
	err = tarea(tctx, dir, em)
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return errCancelada()
	}
	if tctx.Err() == context.DeadlineExceeded {
		return ErrorUsuario{Texto: "La descarga tardó más de 10 minutos y se canceló."}
	}
	return err
}

func errCancelada() error { return ErrorUsuario{Texto: "Descarga cancelada."} }

// bajar corre yt-dlp para un modo y valida lo que devolvió (duración, errores, búsqueda sin resultados).
// El resultado son los datos de la línea FIN (título, artista, portada, ruta del archivo bajado).
func (d *Descargador) bajar(ctx context.Context, dir string, m modo, objetivo string, minutos, megas, preferidos int, em *emisor) (infoFin, error) {
	return d.bajarConArgs(ctx, dir, m, objetivo, minutos, megas, preferidos, em, nil)
}

// bajarConArgs es bajar con argumentos extra para yt-dlp (por ejemplo --cookies de X), puestos antes del objetivo.
func (d *Descargador) bajarConArgs(ctx context.Context, dir string, m modo, objetivo string, minutos, megas, preferidos int, em *emisor, extra []string) (infoFin, error) {
	infos, _, err := d.bajarTodos(ctx, dir, m, objetivo, minutos, megas, preferidos, em, extra)
	if err != nil {
		return infoFin{}, err
	}
	return infos[0], nil
}

// bajarTodos es bajarConArgs con todos los videos que bajó yt-dlp (al menos uno si no hay error) y cuántos
// tiene la publicación según yt-dlp (0 = sin dato).
func (d *Descargador) bajarTodos(ctx context.Context, dir string, m modo, objetivo string, minutos, megas, preferidos int, em *emisor, extra []string) ([]infoFin, int, error) {
	esBusqueda := strings.HasPrefix(objetivo, "ytsearch")
	if esBusqueda {
		em.etapa(EtapaBuscando, 0)
	}
	// argumentosYtdlp termina con "--" y el objetivo: los extra van antes de esos dos
	args := insertarAntesDe(argumentosYtdlp(m, objetivo, dir, minutos, megas, preferidos, d.FFmpeg, d.JSRuntime), 2, extra)
	res, err := d.correrYtdlp(ctx, args, em)
	if err != nil {
		return nil, 0, err
	}
	// Reintento único ante errores transitorios (403/429/red) detectados por el lector.
	if res.fin == "" && res.reintentar && ctx.Err() == nil {
		res, err = d.correrYtdlp(ctx, args, em)
		if err != nil {
			return nil, 0, err
		}
	}
	if res.fin == "" {
		// yt-dlp sale con 101 al llegar a --max-downloads: no es error si ya bajó algo (por eso se mira la línea FIN)
		if res.codigo != 0 && hayError(res.errores) {
			return nil, 0, errorDeYtdlp(res.errores, m, megas)
		}
		limite := limiteTexto(m, minutos)
		if esBusqueda {
			return nil, 0, ErrorUsuario{Texto: fmt.Sprintf("No encontré ningún resultado válido. %s Probá con más palabras, por ejemplo el nombre y el artista.", limite)}
		}
		return nil, 0, ErrorUsuario{Texto: "No se descargó. " + limite}
	}
	var infos []infoFin
	for _, fin := range res.fines {
		// segundo control, por si la página no informaba la duración antes de descargar
		if info := parsearFin(fin, m == modoBuscar); info.segundos <= minutos*60 {
			infos = append(infos, info)
		}
	}
	if len(infos) == 0 {
		return nil, 0, errDefinitivo{ErrorUsuario{Texto: limiteTexto(m, minutos)}}
	}
	return infos, max(res.total, len(res.fines)), nil
}

// aMp4Compatible deja el MP4 en H.264 yuv420p (con AAC) y con el índice al frente. Si ya lo está, no toca nada.
// Con reducir (enlaces de /ins y TikTok), además baja el lado mayor a 720 px y los fps a 30 como máximo, igual
// que el escritorio. Devuelve la ruta del archivo final y los datos de ese archivo (dimensiones, duración).
func (d *Descargador) aMp4Compatible(ctx context.Context, archivo, dir string, em *emisor, reducir bool) (string, infoVideo, error) {
	info, err := d.probar(ctx, archivo)
	if err != nil {
		return "", infoVideo{}, err
	}
	if info.Codec == "" {
		// en una publicación de fotos, yt-dlp puede bajar solo la música: no es un video, sigue el próximo plan
		return "", infoVideo{}, ErrorUsuario{Texto: textoSinVideo, Detalle: "el archivo bajado no tiene imagen"}
	}
	imagenOk := info.Codec == "h264" && info.PixFmt == "yuv420p"
	audioOk := info.Audio == "" || info.Audio == "aac"
	reducirAhora := reducir && (max(info.Ancho, info.Alto) > ladoMaximoVideo || info.FPS > fpsMaximoVideo)
	if imagenOk && audioOk && !reducirAhora {
		ok, err := moovAlFrenteArchivo(archivo)
		if err != nil {
			return "", infoVideo{}, ErrorUsuario{Texto: "No pude leer el video descargado."}
		}
		if ok {
			return archivo, info, nil
		}
	}
	em.etapa(EtapaConvirtiendo, 0)
	salida := filepath.Join(dir, "listo.mp4")
	listo := false
	if imagenOk && !reducirAhora {
		// la imagen ya sirve: se copia, que es rápido y no pierde calidad. Si no se puede, se recodifica todo
		args := argsFaststart(archivo, salida)
		if !audioOk {
			args = argsSoloAudio(archivo, salida)
		}
		err := d.correrFfmpeg(ctx, args)
		if ctx.Err() != nil {
			return "", infoVideo{}, ctx.Err()
		}
		listo = err == nil
	}
	if !listo {
		if err := d.recodificar(ctx, archivo, dir, info.Codec, func(origen string) []string {
			if reducir {
				return argsReducido(origen, salida, info)
			}
			return argsCompatible(origen, salida, info)
		}); err != nil {
			return "", infoVideo{}, err
		}
	}
	final, err := d.probar(ctx, salida)
	if err != nil {
		return "", infoVideo{}, err
	}
	return salida, final, nil
}

// bsfColor reescribe la cabecera de color a bt709 sin recodificar, por códec (igual que medios/reparar.go).
var bsfColor = map[string]string{
	"h264": "h264_metadata=matrix_coefficients=1:colour_primaries=1:transfer_characteristics=1",
	"hevc": "hevc_metadata=matrix_coefficients=1:colour_primaries=1:transfer_characteristics=1",
}

// recodificar corre la conversión que arma armar para un origen. Si ffmpeg falla, la repite una vez con el
// color corregido y tolerando partes dañadas: el ffmpeg del celular (7.1.1) no acepta los videos que traen el
// espacio de color "reserved". Si tampoco se puede, devuelve el primer error, que es el que dice la causa.
func (d *Descargador) recodificar(ctx context.Context, origen, dir, codec string, armar func(origen string) []string) error {
	err := d.correrFfmpeg(ctx, armar(origen))
	if err == nil || ctx.Err() != nil {
		return err
	}
	log.Printf("descargas: la conversión falló, reintento con el video reparado")
	if bsf, ok := bsfColor[codec]; ok {
		reparado := filepath.Join(dir, "reparado.mkv") // mkv admite cualquier códec de audio
		if d.correrFfmpeg(ctx, []string{"-i", origen, "-sn", "-dn", "-c", "copy", "-bsf:v", bsf, reparado}) == nil {
			origen = reparado
		}
	}
	tolerante := []string{"-fflags", "+genpts+discardcorrupt", "-err_detect", "ignore_err"}
	if ctx.Err() == nil && d.correrFfmpeg(ctx, append(tolerante, armar(origen)...)) == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// caratula baja la miniatura (15 s como máximo) y la deja en JPEG cuadrado. Si algo falla, devuelve "" y
// el audio se manda sin carátula.
func (d *Descargador) caratula(ctx context.Context, dir, url string) string {
	if url == "" {
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ""
	}
	cliente := &http.Client{Timeout: 15 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	origen := filepath.Join(dir, "caratula-origen")
	f, err := os.Create(origen)
	if err != nil {
		return ""
	}
	n, err := io.Copy(f, io.LimitReader(resp.Body, maximoCaratula))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil || n == 0 {
		return ""
	}
	jpg := filepath.Join(dir, "caratula.jpg")
	if err := d.correrFfmpeg(ctx, argsCaratula(origen, jpg)); err != nil {
		return ""
	}
	return jpg
}

// tamano devuelve el tamaño en bytes de un archivo.
func tamano(ruta string) (int64, error) {
	info, err := os.Stat(ruta)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// moovAlFrenteArchivo abre el archivo y mira si el índice MP4 va al frente.
func moovAlFrenteArchivo(ruta string) (bool, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return false, err
	}
	return moovAlFrente(f, info.Size()), nil
}
