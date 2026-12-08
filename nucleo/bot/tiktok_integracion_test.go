package bot

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/medios"
	"laboticaria/nucleo/wa"
)

// enviadorTikTok es un enviador doble que además guarda las dimensiones de los videos (/ins).
type enviadorTikTok struct {
	*enviadorRegistro
}

func (r enviadorTikTok) EnviarVideo(_ context.Context, _ types.JID, mp4 []byte, segundos, ancho, alto int, _ []byte, pie string, _ *wa.Cita) error {
	r.add(envio{tipo: "video", datos: mp4, segundos: segundos, ancho: ancho, alto: alto, pie: pie})
	return nil
}

// TestIntegracionTikTokCircularEIns baja un TikTok real con gallery-dl y ffmpeg y comprueba lo que se
// mandaría a WhatsApp: `.circular <enlace>` debe dar un circular de 480x480 y `/ins <enlace>` un video de
// lado mayor <= 720. El enviador es un doble: no hay red de WhatsApp. Se salta sin GALLERYDL_PRUEBA,
// FFMPEG_PRUEBA o TIKTOK_PRUEBA. YTDLP_PRUEBA es opcional (solo se usa si gallery-dl falla).
func TestIntegracionTikTokCircularEIns(t *testing.T) {
	gdl, ffmpeg, enlace := os.Getenv("GALLERYDL_PRUEBA"), os.Getenv("FFMPEG_PRUEBA"), os.Getenv("TIKTOK_PRUEBA")
	if gdl == "" || ffmpeg == "" || enlace == "" {
		t.Skip("faltan GALLERYDL_PRUEBA, FFMPEG_PRUEBA o TIKTOK_PRUEBA: se salta la prueba real")
	}
	ytdlp := os.Getenv("YTDLP_PRUEBA")
	if ytdlp == "" {
		ytdlp = "yt-dlp-no-usado" // Enlace exige una ruta; solo se ejecutaría si gallery-dl fallara
	}
	bj := &descargas.Descargador{
		GalleryDL: []string{gdl},
		YtDlp:     []string{ytdlp},
		FFmpeg:    ffmpeg,
		Temp:      t.TempDir(),
	}
	conv := &medios.Herramientas{FFmpeg: ffmpeg, Temp: t.TempDir()}
	r := enviadorTikTok{&enviadorRegistro{}}
	b := Nuevo(Opciones{
		Enviador:         r,
		Conversor:        conv,
		Descargas:        bj,
		Config:           Config{Permitidos: []string{yo.String()}},
		Reloj:            func() time.Time { return ahora },
		IntervaloEdicion: -1,
	})

	inicio := time.Now()
	correr(b, evento(yo, "TK1", texto(".circular "+enlace), true))
	tCircular := time.Since(inicio)

	inicio = time.Now()
	correr(b, evento(yo, "TK2", texto("/ins "+enlace), true))
	tIns := time.Since(inicio)

	var circular, video *envio
	for _, e := range r.lista() {
		e := e
		switch e.tipo {
		case "circular":
			circular = &e
		case "video":
			video = &e
		}
	}

	if circular == nil {
		t.Fatalf("/circular no mandó ningún video circular; envíos: %v", tipos(r.lista()))
	}
	if circular.ancho != 480 || circular.alto != 480 {
		t.Errorf("circular de %dx%d; quiero 480x480", circular.ancho, circular.alto)
	}
	t.Logf("/circular: %.1f s, %.2f MB, %dx%d, %d s", tCircular.Seconds(), float64(len(circular.datos))/(1<<20), circular.ancho, circular.alto, circular.segundos)

	if video == nil {
		t.Fatalf("/ins no mandó ningún video; envíos: %v", tipos(r.lista()))
	}
	if video.ancho <= 0 || video.alto <= 0 || max(video.ancho, video.alto) > 720 {
		t.Errorf("/ins video de %dx%d; quiero lado mayor entre 1 y 720", video.ancho, video.alto)
	}
	t.Logf("/ins: %.1f s, %.2f MB, %dx%d, %d s, pie %q", tIns.Seconds(), float64(len(video.datos))/(1<<20), video.ancho, video.alto, video.segundos, video.pie)
}
