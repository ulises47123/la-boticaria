package descargas

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// enlacePrueba es un video público de 19 s.
const enlacePrueba = "https://www.youtube.com/watch?v=jNQXAC9IVRw"

// descargadorReal arma un Descargador con los binarios de las variables de entorno.
// Se salta si faltan YTDLP_PRUEBA o FFMPEG_PRUEBA. JS_RUNTIME_PRUEBA es opcional (por defecto "node").
func descargadorReal(t *testing.T) *Descargador {
	t.Helper()
	ytdlp := os.Getenv("YTDLP_PRUEBA")
	ffmpeg := os.Getenv("FFMPEG_PRUEBA")
	if ytdlp == "" || ffmpeg == "" {
		t.Skip("faltan YTDLP_PRUEBA o FFMPEG_PRUEBA: se salta la prueba de integración")
	}
	js := os.Getenv("JS_RUNTIME_PRUEBA")
	if js == "" {
		js = "node"
	}
	return &Descargador{
		YtDlp:     []string{ytdlp},
		FFmpeg:    ffmpeg,
		JSRuntime: js,
		Temp:      t.TempDir(),
		Limites:   LimitesPorDefecto(),
	}
}

// muestras guarda una copia en nucleo\build\muestras (si la carpeta existe o se puede crear).
func muestra(t *testing.T, nombre string, datos []byte) {
	t.Helper()
	carpeta := filepath.Join("..", "build", "muestras")
	if err := os.MkdirAll(carpeta, 0o755); err != nil {
		t.Logf("no pude crear %s: %v", carpeta, err)
		return
	}
	ruta := filepath.Join(carpeta, nombre)
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		t.Logf("no pude guardar %s: %v", ruta, err)
		return
	}
	t.Logf("muestra guardada: %s (%d bytes)", ruta, len(datos))
}

// infoFfmpeg devuelve lo que ffmpeg -i imprime del archivo (stderr).
func infoFfmpeg(t *testing.T, ffmpeg string, ruta string) string {
	t.Helper()
	var salida bytes.Buffer
	cmd := exec.Command(ffmpeg, "-hide_banner", "-i", ruta)
	cmd.Stderr = &salida
	_ = cmd.Run()
	return salida.String()
}

func TestIntegracionBuscarMp3ConMetadatos(t *testing.T) {
	d := descargadorReal(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancelar()

	var etapas []string
	inicio := time.Now()
	c, err := d.Buscar(ctx, enlacePrueba, func(e Etapa, p int) {
		etapas = append(etapas, string(e))
	})
	if err != nil {
		t.Fatalf("Buscar: %v", err)
	}
	t.Logf("Buscar tardó %v; etapas: %v", time.Since(inicio).Round(time.Millisecond), etapas)
	t.Logf("título=%q artista=%q segundos=%d mp3=%d bytes carátula=%d bytes nombre=%q documento=%v",
		c.Titulo, c.Artista, c.Segundos, len(c.MP3), len(c.Caratula), c.NombreArchivo, c.ComoDocumento)

	if len(c.MP3) == 0 {
		t.Fatal("el mp3 está vacío")
	}
	if !strings.HasPrefix(string(c.MP3), "ID3") {
		t.Errorf("el mp3 no empieza con ID3: %q", c.MP3[:min(8, len(c.MP3))])
	}
	if c.Titulo == "" || !bytes.Contains(c.MP3, []byte("TIT2")) {
		t.Errorf("falta la etiqueta de título (TIT2); título=%q", c.Titulo)
	}
	if !bytes.Contains(c.MP3, []byte("TPE1")) {
		t.Errorf("falta la etiqueta de artista (TPE1)")
	}
	if len(c.Caratula) == 0 {
		t.Fatal("no llegó la carátula")
	}
	cfg, formato, err := image.DecodeConfig(bytes.NewReader(c.Caratula))
	if err != nil || formato != "jpeg" {
		t.Fatalf("la carátula no es JPEG: %v (%s)", err, formato)
	}
	if cfg.Width != cfg.Height || cfg.Width > 720 {
		t.Errorf("la carátula debe ser cuadrada de lado ≤720: %dx%d", cfg.Width, cfg.Height)
	}
	t.Logf("carátula %dx%d", cfg.Width, cfg.Height)
	if !strings.HasSuffix(c.NombreArchivo, ".mp3") {
		t.Errorf("nombre = %q", c.NombreArchivo)
	}

	// el mp3 debe llevar título, artista y el stream de imagen "attached pic"
	ruta := filepath.Join(t.TempDir(), "cancion.mp3")
	if err := os.WriteFile(ruta, c.MP3, 0o644); err != nil {
		t.Fatal(err)
	}
	info := infoFfmpeg(t, d.FFmpeg, ruta)
	for _, esperado := range []string{"title", "artist", "attached pic"} {
		if !strings.Contains(info, esperado) {
			t.Errorf("ffmpeg -i no muestra %q:\n%s", esperado, info)
		}
	}
	if !strings.Contains(info, c.Titulo) {
		t.Errorf("el título %q no aparece en ffmpeg -i", c.Titulo)
	}

	muestra(t, "cancion.mp3", c.MP3)
	muestra(t, "caratula.jpg", c.Caratula)
}

func TestIntegracionVideoYoutubeEsH264Aac(t *testing.T) {
	d := descargadorReal(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancelar()

	inicio := time.Now()
	v, err := d.VideoYoutube(ctx, enlacePrueba, nil)
	if err != nil {
		t.Fatalf("VideoYoutube: %v", err)
	}
	t.Logf("VideoYoutube tardó %v: %d bytes, %dx%d, nombre %q", time.Since(inicio).Round(time.Millisecond), len(v.MP4), v.Ancho, v.Alto, v.NombreArchivo)
	if len(v.MP4) == 0 {
		t.Fatal("el mp4 está vacío")
	}
	ruta := filepath.Join(t.TempDir(), "video.mp4")
	if err := os.WriteFile(ruta, v.MP4, 0o644); err != nil {
		t.Fatal(err)
	}
	info := infoFfmpeg(t, d.FFmpeg, ruta)
	lineaVideo := parseInfoVideo(info)
	if lineaVideo.Codec != "h264" || lineaVideo.PixFmt != "yuv420p" {
		t.Errorf("video = %s / %s, se esperaba h264 / yuv420p\n%s", lineaVideo.Codec, lineaVideo.PixFmt, info)
	}
	if !strings.Contains(info, "Audio: aac") {
		t.Errorf("el audio no es AAC:\n%s", info)
	}
	if lineaVideo.Ancho == 0 || v.Ancho != lineaVideo.Ancho {
		t.Errorf("dimensiones: %dx%d en el resultado, %dx%d en ffmpeg", v.Ancho, v.Alto, lineaVideo.Ancho, lineaVideo.Alto)
	}
	muestra(t, "video.mp4", v.MP4)
}

func TestIntegracionBuscarPorTexto(t *testing.T) {
	d := descargadorReal(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancelar()

	var etapas []string
	c, err := d.Buscar(ctx, "me at the zoo", func(e Etapa, p int) { etapas = append(etapas, string(e)) })
	if err != nil {
		t.Fatalf("Buscar por texto: %v", err)
	}
	t.Logf("etapas: %v; título=%q artista=%q segundos=%d mp3=%d bytes", etapas, c.Titulo, c.Artista, c.Segundos, len(c.MP3))
	if !strings.HasPrefix(string(c.MP3), "ID3") || len(c.MP3) == 0 {
		t.Errorf("mp3 inválido")
	}
	if !strings.Contains(strings.Join(etapas, ","), "buscando") {
		t.Errorf("no se avisó la etapa buscando: %v", etapas)
	}
}
