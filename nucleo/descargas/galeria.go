package descargas

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Descarga de TikTok con gallery-dl, igual que la versión de escritorio (galeria.js): video directo, o
// publicación de fotos con música armada en un video (2-8 s por foto con audio, 3 s sin audio, 720 px, 25 fps).

const (
	gdlSegMin      = 2.0 // segundos mínimos por foto con audio
	gdlSegMax      = 8.0 // segundos máximos por foto con audio
	gdlSegSinAudio = 3.0 // segundos por foto sin audio
	gdlLado        = 720 // lado máximo del video de fotos
	gdlFotoFPS     = 25  // cuadros por segundo del video de fotos
)

var (
	extVideo  = map[string]bool{".mp4": true, ".mov": true, ".webm": true, ".m4v": true}
	extImagen = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	extAudio  = map[string]bool{".mp3": true, ".m4a": true, ".aac": true, ".opus": true, ".ogg": true}
)

// esTikTok dice si el texto es un enlace de TikTok (tiktok.com, www., vm., vt. o cualquier subdominio).
func esTikTok(texto string) bool {
	u, err := url.Parse(strings.TrimSpace(texto))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "tiktok.com" || strings.HasSuffix(host, ".tiktok.com")
}

// argsGalleryDl son los argumentos de gallery-dl para bajar una publicación a carpeta (mismos que galeria.js).
func argsGalleryDl(carpeta, enlace string) []string {
	return []string{
		"-D", carpeta,
		"--write-metadata",
		"-o", "extractor.tiktok.audio=true",
		"-o", "extractor.tiktok.videos=true",
		"-o", "filename={num:>02}.{extension}",
		"-o", "directory=[]",
		enlace,
	}
}

// segundosPorFoto devuelve los segundos por foto y el total. Con audio: duración/n acotada entre 2 y 8 s.
// Sin audio: 3 s por foto.
func segundosPorFoto(duracionAudio float64, cantidad int) (segundos, total float64) {
	if duracionAudio <= 0 {
		return gdlSegSinAudio, gdlSegSinAudio * float64(cantidad)
	}
	segundos = math.Min(gdlSegMax, math.Max(gdlSegMin, duracionAudio/float64(cantidad)))
	return segundos, segundos * float64(cantidad)
}

// argsFotosVideo arma los argumentos de ffmpeg para el video de fotos con música (como procesarFotos en galeria.js).
func argsFotosVideo(imagenes []string, audio string, segundos, total float64, salida string) []string {
	n := len(imagenes)
	cuadros := int(math.Round(segundos * gdlFotoFPS))
	var args []string
	for _, img := range imagenes {
		args = append(args, "-i", img)
	}
	if audio != "" {
		args = append(args, "-i", audio)
	}
	partes := make([]string, 0, n+1)
	etiquetas := make([]string, 0, n)
	for i := range imagenes {
		partes = append(partes,
			fmt.Sprintf("[%d:v]split=2[a%d][b%d];", i, i, i)+
				fmt.Sprintf("[a%d]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,boxblur=20:5[fondo%d];", i, gdlLado, gdlLado, gdlLado, gdlLado, i)+
				fmt.Sprintf("[b%d]scale=%d:%d:force_original_aspect_ratio=decrease[frente%d];", i, gdlLado, gdlLado, i)+
				// loop antes de fps: con un solo cuadro de entrada, fps antes de loop no emite nada
				fmt.Sprintf("[fondo%d][frente%d]overlay=(W-w)/2:(H-h)/2,setsar=1,format=yuv420p,loop=loop=%d:size=1:start=0,fps=%d[v%d]",
					i, i, cuadros-1, gdlFotoFPS, i))
		etiquetas = append(etiquetas, fmt.Sprintf("[v%d]", i))
	}
	filtro := strings.Join(partes, ";") + ";" + strings.Join(etiquetas, "") + fmt.Sprintf("concat=n=%d:v=1:a=0[vout]", n)
	mapas := []string{"-map", "[vout]"}
	audioArgs := []string{"-an"}
	if audio != "" {
		// apad rellena con silencio si la música es más corta; -t recorta si es más larga
		filtro += fmt.Sprintf(";[%d:a]apad[aout]", n)
		mapas = append(mapas, "-map", "[aout]")
		audioArgs = []string{"-c:a", "aac", "-b:a", "128k", "-ar", "44100", "-ac", "2"}
	}
	args = append(args, "-filter_complex", filtro)
	args = append(args, mapas...)
	args = append(args,
		"-c:v", "libx264", "-profile:v", "main", "-level", "3.1", "-pix_fmt", "yuv420p",
		"-color_range", "tv", "-colorspace", "bt709", "-preset", "veryfast", "-crf", "23", "-r", fmt.Sprint(gdlFotoFPS),
	)
	args = append(args, audioArgs...)
	return append(args, "-t", fmt.Sprintf("%.3f", total), "-movflags", "+faststart", salida)
}

// correrGalleryDl ejecuta gallery-dl y devuelve su salida (stdout y stderr juntos).
func (d *Descargador) correrGalleryDl(ctx context.Context, args []string) (string, error) {
	argv := append(append([]string{}, d.GalleryDL[1:]...), args...)
	cmd := exec.CommandContext(ctx, d.GalleryDL[0], argv...)
	prepararProceso(cmd, d.Entorno)
	var salida bytes.Buffer
	cmd.Stdout = &salida
	cmd.Stderr = &salida
	err := cmd.Run()
	if ctx.Err() != nil {
		return salida.String(), ctx.Err()
	}
	return salida.String(), err
}

// detalleGallery elige la línea de error de la salida de gallery-dl (la última que diga "error").
func detalleGallery(salida string) string {
	lineas := strings.Split(salida, "\n")
	for i := len(lineas) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lineas[i]); strings.Contains(strings.ToLower(l), "error") {
			return l
		}
	}
	return ultimaLinea(salida)
}

// descargaGallery son los archivos que dejó gallery-dl en la carpeta.
type descargaGallery struct {
	titulo   string
	duracion float64
	videos   []string
	imagenes []string
	audio    string
}

// leerGaleria clasifica los archivos de la carpeta y lee título y duración del primer JSON de metadatos.
func leerGaleria(dir string) (descargaGallery, error) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return descargaGallery{}, err
	}
	var nombres []string
	for _, e := range entradas {
		if !e.IsDir() {
			nombres = append(nombres, e.Name())
		}
	}
	sort.Strings(nombres)
	var g descargaGallery
	for _, n := range nombres {
		ext := strings.ToLower(filepath.Ext(n))
		ruta := filepath.Join(dir, n)
		switch {
		case ext == ".json":
			if g.titulo == "" && g.duracion == 0 {
				g.titulo, g.duracion = leerMetaGallery(ruta)
			}
		case extVideo[ext]:
			g.videos = append(g.videos, ruta)
		case extImagen[ext]:
			g.imagenes = append(g.imagenes, ruta)
		case extAudio[ext] && g.audio == "":
			g.audio = ruta
		}
	}
	return g, nil
}

// leerMetaGallery lee "desc" (o "title") y "duration" del JSON de metadatos. Si no se puede leer, devuelve vacío.
func leerMetaGallery(ruta string) (string, float64) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return "", 0
	}
	var meta struct {
		Desc     string  `json:"desc"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
	}
	if json.Unmarshal(datos, &meta) != nil {
		return "", 0
	}
	titulo := strings.TrimSpace(meta.Desc)
	if titulo == "" {
		titulo = strings.TrimSpace(meta.Title)
	}
	return strings.Join(strings.Fields(titulo), " "), meta.Duration
}

// enlaceTikTok baja una publicación de TikTok con gallery-dl y devuelve el MP4 listo para WhatsApp.
func (d *Descargador) enlaceTikTok(ctx context.Context, enlace string, avance Avance) (*Video, error) {
	objetivo, err := destino(enlace, modoEnlace)
	if err != nil {
		return nil, err
	}
	lim := d.limites()
	var v *Video
	err = d.ejecutar(ctx, avance, func(ctx context.Context, dir string, em *emisor) error {
		salida, err := d.correrGalleryDl(ctx, argsGalleryDl(dir, objetivo))
		if err != nil {
			return tecnico("gallery-dl: "+detalleGallery(salida), "")
		}
		g, err := leerGaleria(dir)
		if err != nil {
			return ErrorUsuario{Texto: "No pude leer lo que bajé.", Detalle: err.Error()}
		}
		titulo := g.titulo
		if titulo == "" {
			titulo = "TikTok"
		}
		switch {
		case len(g.videos) > 0:
			v, err = d.galeriaVideo(ctx, g, titulo, dir, lim, em)
		case len(g.imagenes) > 0:
			v, err = d.galeriaFotos(ctx, g, titulo, dir, lim, em)
		default:
			return ErrorUsuario{Texto: "No encontré video ni fotos en ese enlace.", Detalle: "gallery-dl no dejó archivos"}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}

// galeriaVideo convierte el video de gallery-dl a MP4 compatible y aplica los límites.
func (d *Descargador) galeriaVideo(ctx context.Context, g descargaGallery, titulo, dir string, lim Limites, em *emisor) (*Video, error) {
	mp4, info, err := d.aMp4Compatible(ctx, g.videos[0], dir, em, true)
	if err != nil {
		return nil, err
	}
	segundos := info.Segundos
	if segundos <= 0 {
		segundos = g.duracion
	}
	if segundos > float64(lim.MinutosEnlace*60) {
		return nil, ErrorUsuario{Texto: limiteTexto(modoEnlace, lim.MinutosEnlace)}
	}
	tam, err := tamano(mp4)
	if err != nil {
		return nil, ErrorUsuario{Texto: "No pude leer el video convertido.", Detalle: err.Error()}
	}
	if tam > int64(lim.MegasVideoMax)*megaByte {
		return nil, ErrorUsuario{Texto: fmt.Sprintf("El archivo pesa %.1f MB y el máximo es %d MB, no lo puedo mandar.", mb(tam), lim.MegasVideoMax)}
	}
	datos, err := os.ReadFile(mp4)
	if err != nil {
		return nil, ErrorUsuario{Texto: "No pude leer el video convertido.", Detalle: err.Error()}
	}
	final, err := d.probar(ctx, mp4)
	if err != nil {
		return nil, err
	}
	em.etapa(EtapaListo, 100)
	return &Video{
		Titulo:        titulo,
		Segundos:      int(math.Round(segundos)),
		MP4:           datos,
		Ancho:         final.Ancho,
		Alto:          final.Alto,
		NombreArchivo: saneaNombre(titulo) + ".mp4",
	}, nil
}

// galeriaFotos arma un video con las fotos y la música (si hay), con las mismas duraciones que galeria.js.
func (d *Descargador) galeriaFotos(ctx context.Context, g descargaGallery, titulo, dir string, lim Limites, em *emisor) (*Video, error) {
	duracionAudio := 0.0
	if g.audio != "" {
		info, err := d.probar(ctx, g.audio)
		if err != nil {
			return nil, err
		}
		duracionAudio = info.Segundos
	}
	segundos, total := segundosPorFoto(duracionAudio, len(g.imagenes))
	if total > float64(lim.MinutosEnlace*60) {
		return nil, ErrorUsuario{Texto: fmt.Sprintf("La presentación de fotos duraría %d s y el máximo es %d s.", int(math.Round(total)), lim.MinutosEnlace*60)}
	}
	em.etapa(EtapaConvirtiendo, 0)
	salida := filepath.Join(dir, "fotos.mp4")
	if err := d.correrFfmpeg(ctx, argsFotosVideo(g.imagenes, g.audio, segundos, total, salida)); err != nil {
		return nil, err
	}
	info, err := d.probar(ctx, salida)
	if err != nil {
		return nil, err
	}
	if info.Codec == "" {
		return nil, ErrorUsuario{Texto: textoGenerico, Detalle: "ffmpeg no generó la pista de video de las fotos"}
	}
	tam, err := tamano(salida)
	if err != nil {
		return nil, ErrorUsuario{Texto: "No pude leer el video convertido.", Detalle: err.Error()}
	}
	if tam > int64(lim.MegasVideoMax)*megaByte {
		return nil, ErrorUsuario{Texto: fmt.Sprintf("El archivo pesa %.1f MB y el máximo es %d MB, no lo puedo mandar.", mb(tam), lim.MegasVideoMax)}
	}
	datos, err := os.ReadFile(salida)
	if err != nil {
		return nil, ErrorUsuario{Texto: "No pude leer el video convertido.", Detalle: err.Error()}
	}
	em.etapa(EtapaListo, 100)
	return &Video{
		Titulo:        titulo,
		Segundos:      int(math.Round(total)),
		MP4:           datos,
		Ancho:         info.Ancho,
		Alto:          info.Alto,
		NombreArchivo: saneaNombre(titulo) + ".mp4",
	}, nil
}
