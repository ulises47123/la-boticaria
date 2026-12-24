package descargas

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// modo es el tipo de descarga: decide formato, límites y mensajes de error.
type modo int

const (
	modoBuscar modo = iota // música: mp3 con metadatos y carátula (/buscar)
	modoVideo              // video de YouTube en MP4
	modoEnlace             // video de cualquier página (/ins)
)

// sitiosYoutube son los dominios que acepta Buscar y VideoYoutube cuando reciben un enlace.
var sitiosYoutube = map[string]bool{
	"youtube.com": true, "www.youtube.com": true, "m.youtube.com": true,
	"music.youtube.com": true, "youtu.be": true,
}

var (
	reHttp        = regexp.MustCompile(`(?i)^https?://`)
	reHex         = regexp.MustCompile(`^[0-9a-f:]+$`)
	reIPv4        = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)\.(\d+)$`)
	reCaracteres  = regexp.MustCompile("[\\\\/:*?\"<>|\\x00-\\x1f]")
	reProgreso    = regexp.MustCompile(`^PROG\s+(.*)$`)
	rePostproceso = regexp.MustCompile(`^\[(ExtractAudio|Merger|VideoConvertor|VideoRemuxer|FixupM3u8|FixupM4a|FixupTimestamp|FixupStretched|EmbedThumbnail|Metadata|ModifyChapters|SponsorBlock)\]`)
	reLogin       = regexp.MustCompile(`(?i)login|log in|cookies|rate.?limit|not available|empty media|private`)
	reSinFormatos = regexp.MustCompile(`(?i)no video formats|there is no video|unsupported url`)
	reTamano      = regexp.MustCompile(`(?i)file is larger than max-filesize`)
	reLineaVideo  = regexp.MustCompile(`Stream #.*Video:`)
	reCodec       = regexp.MustCompile(`Video:\s*(\w+)`)
	rePixFmt      = regexp.MustCompile(`(?i)\b(yuv\w+|nv12)\b`)
	reDimension   = regexp.MustCompile(`\b(\d{2,5})x(\d{2,5})\b`)
	reDuracion    = regexp.MustCompile(`Duration:\s*(\d+):(\d{2}):(\d{2}(?:\.\d+)?)`)
	reFPS         = regexp.MustCompile(`(\d+(?:\.\d+)?) fps`)
	reTBR         = regexp.MustCompile(`(\d+(?:\.\d+)?) tbr`)
	reLineaAudio  = regexp.MustCompile(`Stream #.*Audio:\s*(\w+)`)
	reGiro        = regexp.MustCompile(`rotation of (-?\d+(?:\.\d+)?) degrees`)
)

// Límites de la reducción de videos de /ins y TikTok (igual que procesarVideo de galeria.js de escritorio).
const (
	ladoMaximoVideo = 720 // lado mayor, en píxeles
	fpsMaximoVideo  = 30
)

// argumentosYtdlp arma los argumentos de yt-dlp para cada modo. Sin shell: cada elemento es un argumento.
// La búsqueda baja solo el audio (-f ba) y ffmpeg lo convierte después; los videos siguen la versión de PC.
func argumentosYtdlp(m modo, objetivo, dir string, minutos, megas, preferidos int, ffmpeg, jsRuntime string) []string {
	args := []string{
		"--no-playlist", "--no-quiet", "--no-warnings", "--newline", "--progress",
		// Solo porcentaje, total, velocidad y eta reales de yt-dlp. Sin dato, el campo llega como NA.
		"--progress-template", "download:PROG %(progress._percent_str)s|%(progress._total_bytes_str)s|%(progress._speed_str)s|%(progress._eta_str)s",
		"--restrict-filenames",
	}
	if jsRuntime != "" {
		args = append(args, "--js-runtimes", jsRuntime)
	}
	args = append(args,
		"--encoding", "utf-8", // sin esto, en Windows los títulos con ñ o acentos llegan rotos
		"--ffmpeg-location", ffmpeg,
		// "duration<=?N": también deja pasar cuando el sitio no informa la duración
		"--match-filter", fmt.Sprintf("duration<=?%d & !is_live", minutos*60),
		"--max-filesize", fmt.Sprintf("%dM", megas),
		"--max-downloads", "1", // en una búsqueda, se queda con el primer resultado que pasa los filtros
	)
	var impresion string
	if m == modoBuscar {
		args = append(args, "-f", "ba")
		impresion = "after_move:FIN %(title)s\t%(artist,creator,uploader)s\t%(duration)s\t%(thumbnail)s\t%(filepath)s"
	} else {
		formato, resolucion := "bv*+ba/b", resolucionPreferida
		if m == modoEnlace {
			// /ins: hasta 720 px, y primero los formatos que entran en MegasVideoMax (si los hay)
			formato, resolucion = fmt.Sprintf("bv*[filesize<%dM]+ba/bv*+ba/b", preferidos), ladoMaximoVideo
		}
		args = append(args,
			"-f", formato,
			"-S", fmt.Sprintf("res:%d,vcodec:h264,acodec:aac,ext:mp4:m4a", resolucion),
			"--merge-output-format", "mp4",
		)
		impresion = "after_move:FIN %(title)s\t%(duration)s\t%(thumbnail)s\t%(filepath)s"
	}
	return append(args, "-P", dir, "-o", "%(id)s.%(ext)s", "--print", impresion, "--", objetivo)
}

// argsMp3 convierte el audio a MP3 y, en la misma pasada, incrusta ID3v2.3 (título, artista, álbum)
// y la carátula como imagen adjunta si hay una.
func argsMp3(origen, caratula, salida string, bitrate int, titulo, artista string) []string {
	args := []string{"-i", origen}
	if caratula != "" {
		args = append(args, "-i", caratula, "-map", "0:a", "-map", "1:v")
	} else {
		args = append(args, "-map", "0:a")
	}
	args = append(args, "-c:a", "libmp3lame", "-b:a", fmt.Sprintf("%dk", bitrate), "-id3v2_version", "3")
	if caratula != "" {
		args = append(args,
			"-c:v", "mjpeg",
			"-metadata:s:v", "title=Album cover",
			"-metadata:s:v", "comment=Cover (front)",
			"-disposition:v", "attached_pic",
		)
	}
	args = append(args, "-metadata", "title="+titulo, "-metadata", "album="+titulo)
	if artista != "" {
		args = append(args, "-metadata", "artist="+artista)
	}
	return append(args, salida)
}

// argsCompatible recodifica a H.264 yuv420p + AAC con faststart (lo que WhatsApp reproduce en cualquier Android).
func argsCompatible(origen, salida string, info infoVideo) []string {
	args := []string{"-i", origen, "-sn", "-dn"}
	var filtros []string
	if info.Ancho%2 != 0 || info.Alto%2 != 0 {
		filtros = append(filtros, filtroPar)
	}
	if len(filtros) > 0 {
		args = append(args, "-vf", strings.Join(filtros, ","))
	}
	return append(args,
		"-c:v", "libx264", "-profile:v", "main", "-pix_fmt", "yuv420p", "-preset", "veryfast", "-crf", "23",
		"-c:a", "aac", "-b:a", "128k", "-ac", "2",
		"-movflags", "+faststart", salida,
	)
}

// filtroPar recorta como mucho un píxel por lado para que las medidas sean pares.
const filtroPar = `scale=trunc(iw/2)*2:trunc(ih/2)*2`

// dimensionesEscaladas devuelve el ancho y el alto con el lado mayor en ladoMaximoVideo, sin agrandar
// y siempre con dimensiones pares (requisito de h264 yuv420p: con una medida impar, libx264 no arranca).
func dimensionesEscaladas(ancho, alto int) (int, int) {
	lado := max(ancho, alto)
	if lado <= ladoMaximoVideo {
		return ancho / 2 * 2, alto / 2 * 2
	}
	factor := float64(ladoMaximoVideo) / float64(lado)
	par := func(x float64) int { return max(2, 2*int(math.Round(x/2))) }
	return par(float64(ancho) * factor), par(float64(alto) * factor)
}

// argsReducido recodifica a H.264 yuv420p + AAC (libx264 main, veryfast, crf 24, 128k, faststart) con el
// lado mayor en 720 px y 30 fps como máximo. Son los parámetros de procesarVideo (galeria.js de escritorio).
func argsReducido(origen, salida string, info infoVideo) []string {
	args := []string{"-i", origen, "-sn", "-dn"}
	var filtros []string
	if ancho, alto := dimensionesEscaladas(info.Ancho, info.Alto); ancho > 0 && alto > 0 && (ancho != info.Ancho || alto != info.Alto) {
		filtros = append(filtros, fmt.Sprintf("scale=%d:%d", ancho, alto))
	}
	if info.FPS > fpsMaximoVideo {
		filtros = append(filtros, fmt.Sprintf("fps=%d", fpsMaximoVideo))
	}
	if len(filtros) > 0 {
		args = append(args, "-vf", strings.Join(filtros, ","))
	}
	return append(args,
		"-c:v", "libx264", "-profile:v", "main", "-pix_fmt", "yuv420p",
		"-preset", "veryfast", "-crf", "24",
		"-c:a", "aac", "-b:a", "128k", "-ac", "2",
		"-movflags", "+faststart", salida,
	)
}

// argsFaststart solo reacomoda el índice del MP4 (moov al frente) sin recodificar.
func argsFaststart(origen, salida string) []string {
	return []string{"-i", origen, "-c", "copy", "-movflags", "+faststart", salida}
}

// argsSoloAudio deja la imagen como está (ya es compatible) y pasa solo el audio a AAC estéreo.
func argsSoloAudio(origen, salida string) []string {
	return []string{
		"-i", origen, "-sn", "-dn", "-c:v", "copy",
		"-c:a", "aac", "-b:a", "128k", "-ac", "2", "-movflags", "+faststart", salida,
	}
}

// argsCaratula pasa la miniatura a JPEG cuadrado centrado, de lado máximo 720 (sin agrandar).
func argsCaratula(origen, salida string) []string {
	return []string{
		"-i", origen,
		"-vf", `crop=min(iw\,ih):min(iw\,ih),scale=min(720\,iw):min(720\,iw)`,
		"-frames:v", "1", "-q:v", "2", salida,
	}
}

// bitrateMp3 baja el bitrate según la duración para que el archivo sea razonable.
func bitrateMp3(segundos int) int {
	minutos := float64(segundos) / 60
	switch {
	case minutos <= 12:
		return 128
	case minutos <= 30:
		return 96
	default:
		return 64
	}
}

// saneaNombre deja un nombre de archivo sin \ / : * ? " < > | ni saltos de línea, de hasta 80 caracteres.
func saneaNombre(titulo string) string {
	s := strings.Join(strings.Fields(reCaracteres.ReplaceAllString(titulo, " ")), " ")
	s = strings.TrimSpace(truncaRunas(s, largoNombre))
	if s == "" {
		return "descarga"
	}
	return s
}

// destino convierte lo que escribió la persona en algo seguro para yt-dlp: un enlace permitido o una búsqueda.
func destino(texto string, m modo) (string, error) {
	limpio := strings.TrimSpace(texto)
	esEnlace := m == modoEnlace
	if limpio == "" {
		if esEnlace {
			return "", ErrorUsuario{Texto: "Falta el enlace. Ejemplo: /ins https://www.instagram.com/reel/..."}
		}
		return "", ErrorUsuario{Texto: "Falta el enlace o el nombre. Ejemplo: /youtube-m nombre de la canción"}
	}
	if reHttp.MatchString(limpio) {
		u, err := url.Parse(strings.Fields(limpio)[0])
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return "", ErrorUsuario{Texto: "Ese enlace no es válido."}
		}
		host := u.Hostname()
		if esEnlace {
			// /ins acepta cualquier página de Internet, pero no direcciones de la PC ni de la red de casa
			if esDireccionLocal(host) {
				return "", ErrorUsuario{Texto: "Ese enlace no es de una página de Internet."}
			}
		} else if !sitiosYoutube[strings.ToLower(host)] {
			return "", ErrorUsuario{Texto: "Solo acepto enlaces de YouTube. Para otras páginas usá /ins."}
		}
		return u.String(), nil
	}
	if esEnlace {
		return "", ErrorUsuario{Texto: "Con /ins tenés que pegar el enlace del video."}
	}
	return fmt.Sprintf("ytsearch%d:%s", resultadosBusqueda, truncaRunas(limpio, largoBusqueda)), nil
}

// esDireccionLocal reconoce la PC y la red de casa (localhost, 10.x, 192.168.x, etc.) para no pedirlas.
func esDireccionLocal(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	if h == "localhost" || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".lan") ||
		strings.HasSuffix(h, ".internal") || !strings.Contains(h, ".") {
		// nombres sin punto, ::1, fc00::/7 y fe80::/10
		return !reHex.MatchString(h) || h == "::1" ||
			strings.HasPrefix(h, "fc") || strings.HasPrefix(h, "fd") || strings.HasPrefix(h, "fe")
	}
	m := reIPv4.FindStringSubmatch(h)
	if m == nil {
		return false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	return a == 0 || a == 10 || a == 127 || (a == 169 && b == 254) ||
		(a == 172 && b >= 16 && b <= 31) || (a == 192 && b == 168) || (a == 100 && b >= 64 && b <= 127)
}

// parsearProgreso lee una línea "PROG porcentaje|total|velocidad|eta". ok es false si no es de progreso
// o si yt-dlp no sabe el porcentaje (NA).
func parsearProgreso(linea string) (porcentaje int, ok bool) {
	m := reProgreso.FindStringSubmatch(linea)
	if m == nil {
		return 0, false
	}
	pct := strings.TrimSpace(strings.Split(m[1], "|")[0])
	pct = strings.TrimSpace(strings.TrimSuffix(pct, "%"))
	if pct == "" || isNA(pct) {
		return 0, false
	}
	f, err := strconv.ParseFloat(pct, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f < 0 {
		return 0, false
	}
	if f > 100 {
		f = 100
	}
	return int(f), true
}

// infoFin son los datos de la línea "FIN ..." que imprime yt-dlp al terminar la descarga.
type infoFin struct {
	titulo, artista, portada, archivo string
	segundos                          int
}

// parsearFin separa "FIN titulo<TAB>[artista<TAB>]duración<TAB>portada<TAB>ruta". Se lee desde el final
// porque el título podría traer tabs. La portada queda vacía si yt-dlp no dio una URL.
func parsearFin(linea string, conArtista bool) infoFin {
	partes := strings.Split(strings.TrimPrefix(linea, "FIN "), "\t")
	pop := func() string {
		if len(partes) == 0 {
			return ""
		}
		ultimo := strings.TrimSpace(partes[len(partes)-1])
		partes = partes[:len(partes)-1]
		return ultimo
	}
	var info infoFin
	info.archivo = pop()
	info.portada = pop()
	if !reHttp.MatchString(info.portada) {
		info.portada = ""
	}
	info.segundos = segundosDe(pop())
	if conArtista {
		info.artista = datoYtdlp(pop())
	}
	info.titulo = strings.TrimSpace(strings.Join(partes, "\t"))
	return info
}

// segundosDe convierte la duración de yt-dlp; sin dato válido, 0.
func segundosDe(texto string) int {
	f, err := strconv.ParseFloat(strings.TrimSpace(texto), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f < 0 {
		return 0
	}
	return int(f)
}

// datoYtdlp devuelve "" cuando yt-dlp no tiene el dato (NA, N/A, Unknown).
func datoYtdlp(texto string) string {
	t := strings.TrimSpace(texto)
	if isNA(t) {
		return ""
	}
	return t
}

func isNA(t string) bool {
	return t == "" || strings.EqualFold(t, "NA") || strings.EqualFold(t, "N/A") || strings.EqualFold(t, "Unknown")
}

var reReintentar = regexp.MustCompile(`(?i)http error 403|http error 429|403[: ]|forbidden|sign in to confirm|unable to download|transport error|connection reset|timed out|temporarily unavailable`)

// esErrorReintentable indica errores transitorios (ej. 403 de YouTube) donde conviene cortar y reintentar.
func esErrorReintentable(linea string) bool {
	return reReintentar.MatchString(linea)
}

// limiteTexto es el aviso de límite de minutos que se muestra cuando el contenido es demasiado largo.
func limiteTexto(m modo, minutos int) string {
	if m == modoBuscar {
		return fmt.Sprintf("Solo bajo música de hasta %d minutos.", minutos)
	}
	return fmt.Sprintf("Solo bajo videos de hasta %d minutos.", minutos)
}

// errorDeYtdlp traduce el error de yt-dlp a un mensaje para la persona.
func errorDeYtdlp(lineas []string, m modo, limiteMegas int) error {
	detalle := ""
	for _, l := range lineas {
		if strings.Contains(l, "ERROR") {
			detalle = l
			break
		}
	}
	if m == modoEnlace && reLogin.MatchString(detalle) {
		return ErrorUsuario{Texto: "La página no dejó bajarlo: el video es privado, pide iniciar sesión o bloqueó la descarga por ahora.", Detalle: detalle}
	}
	if m == modoEnlace && reSinFormatos.MatchString(detalle) {
		return ErrorUsuario{Texto: textoSinFormatos, Detalle: detalle}
	}
	if reTamano.MatchString(detalle) {
		return ErrorUsuario{Texto: fmt.Sprintf("El archivo pesa más de %d MB, no lo puedo mandar.", limiteMegas)}
	}
	// lo que no tiene mensaje propio se traduce a un texto corto; el ERROR de yt-dlp queda en Detalle
	return tecnico(detalle, textoGenerico)
}

// infoVideo es lo que ffmpeg dice del primer stream de video (ffmpeg -i lo imprime en stderr).
type infoVideo struct {
	Codec, PixFmt string
	Audio         string  // códec del primer audio ("aac", "opus"...); "" si no tiene
	Ancho, Alto   int     // medidas como se ven: con el giro del celular ya aplicado
	FPS           float64 // cuadros por segundo (línea "fps", o "tbr" si no hay); 0 si no se pudo leer
	Segundos      float64 // duración del archivo (línea "Duration:"); 0 si no se pudo leer
}

// parseInfoVideo lee códec, formato de píxeles y dimensiones de la línea "Stream ... Video:".
func parseInfoVideo(texto string) infoVideo {
	linea := ""
	for _, l := range strings.Split(texto, "\n") {
		if !reLineaVideo.MatchString(l) {
			continue
		}
		// la carátula incrustada también figura como video: solo vale si no hay otro
		if caratula := strings.Contains(l, "(attached pic)"); linea == "" || !caratula {
			linea = l
			if !caratula {
				break
			}
		}
	}
	var r infoVideo
	if m := reCodec.FindStringSubmatch(linea); m != nil {
		r.Codec = strings.ToLower(m[1])
	}
	if m := rePixFmt.FindStringSubmatch(linea); m != nil {
		r.PixFmt = strings.ToLower(m[1])
	}
	if m := reDimension.FindStringSubmatch(linea); m != nil {
		r.Ancho, _ = strconv.Atoi(m[1])
		r.Alto, _ = strconv.Atoi(m[2])
	}
	if m := reGiro.FindStringSubmatch(texto); m != nil {
		// ffmpeg aplica el giro solo al convertir: las medidas tienen que ser las del video ya girado
		if grados, _ := strconv.ParseFloat(m[1], 64); math.Mod(math.Abs(math.Round(grados)), 180) == 90 {
			r.Ancho, r.Alto = r.Alto, r.Ancho
		}
	}
	if m := reLineaAudio.FindStringSubmatch(texto); m != nil {
		r.Audio = strings.ToLower(m[1])
	}
	if m := reFPS.FindStringSubmatch(linea); m != nil {
		r.FPS, _ = strconv.ParseFloat(m[1], 64)
	} else if m := reTBR.FindStringSubmatch(linea); m != nil {
		r.FPS, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reDuracion.FindStringSubmatch(texto); m != nil {
		h, _ := strconv.Atoi(m[1])
		min, _ := strconv.Atoi(m[2])
		s, _ := strconv.ParseFloat(m[3], 64)
		r.Segundos = float64(h*3600+min*60) + s
	}
	return r
}

// moovAlFrente indica si el átomo "moov" (índice del MP4) va antes que "mdat" (datos).
// Si está al final, el video no arranca hasta bajarlo entero: hay que reacomodarlo.
func moovAlFrente(r io.ReaderAt, tamano int64) bool {
	var pos int64
	cab := make([]byte, 16)
	for pos+8 <= tamano {
		if n, _ := r.ReadAt(cab[:8], pos); n < 8 {
			return false
		}
		tam := uint64(binary.BigEndian.Uint32(cab[:4]))
		switch string(cab[4:8]) {
		case "moov":
			return true
		case "mdat":
			return false
		}
		if tam == 0 { // la caja llega hasta el final del archivo
			return false
		}
		if tam == 1 { // tamaño de 64 bits
			if pos+16 > tamano {
				return false
			}
			if n, _ := r.ReadAt(cab[8:16], pos+8); n < 8 {
				return false
			}
			tam = binary.BigEndian.Uint64(cab[8:16])
		}
		if tam < 8 || tam > uint64(tamano-pos) {
			return false
		}
		pos += int64(tam)
	}
	return false
}

// truncaRunas corta un texto a n caracteres (no bytes) sin partir una letra.
func truncaRunas(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// minutosMusica son los minutos máximos de música: nunca más de 50, aunque el límite pida más.
func minutosMusica(l Limites) int {
	return min(l.MinutosMusica, topeMinutosMusica)
}

// mb pasa bytes a megas (MiB) para los mensajes.
func mb(bytes int64) float64 {
	return float64(bytes) / megaByte
}

// hayError dice si yt-dlp dejó alguna línea de error.
func hayError(lineas []string) bool {
	for _, l := range lineas {
		if strings.Contains(l, "ERROR") {
			return true
		}
	}
	return false
}

// ultimaLinea devuelve la última línea no vacía de un texto (lo que ffmpeg usa para explicar un fallo).
func ultimaLinea(texto string) string {
	ultima := ""
	for _, l := range strings.Split(texto, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			ultima = t
		}
	}
	return ultima
}

// motivoFfmpeg junta la primera línea de error de ffmpeg (la causa) con la última (en qué terminó).
func motivoFfmpeg(texto string) string {
	ultima := ultimaLinea(texto)
	for _, l := range strings.Split(texto, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			if l == ultima {
				break
			}
			return truncaRunas(l, 200) + " | " + ultima
		}
	}
	return ultima
}
