package bot

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
)

// TestIntegracionBuscarReal baja de verdad una canción corta con yt-dlp y ffmpeg, y comprueba
// el orden de los envíos: imagen (carátula) → texto → audio. Se salta si no están
// YTDLP_PRUEBA y FFMPEG_PRUEBA (rutas a los ejecutables). Usa un enviador doble: no manda nada a WhatsApp.
func TestIntegracionBuscarReal(t *testing.T) {
	ytdlp, ffmpeg := os.Getenv("YTDLP_PRUEBA"), os.Getenv("FFMPEG_PRUEBA")
	if ytdlp == "" || ffmpeg == "" {
		t.Skip("se necesitan YTDLP_PRUEBA y FFMPEG_PRUEBA para la descarga real")
	}
	g := &grabador{ident: []types.JID{yo}}
	bj := &descargas.Descargador{YtDlp: []string{ytdlp}, FFmpeg: ffmpeg, JSRuntime: "node", Temp: t.TempDir()}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "R1", texto("/buscar https://www.youtube.com/watch?v=jNQXAC9IVRw"), true))

	// Solo los envíos de contenido (sin el progreso).
	var orden []string
	for _, e := range g.lista() {
		switch {
		case strings.HasPrefix(e, "imagen:"):
			orden = append(orden, "imagen")
		case strings.HasPrefix(e, "texto:") && !strings.HasPrefix(e, "texto:🔎") && !strings.Contains(e, "Ese pedido") && !strings.Contains(e, "No se pudo"):
			orden = append(orden, "texto")
		case strings.HasPrefix(e, "audio:"), strings.HasPrefix(e, "documento:"):
			orden = append(orden, "audio")
		}
	}
	if !reflect.DeepEqual(orden, []string{"imagen", "texto", "audio"}) {
		t.Errorf("orden de envíos: %q; want [imagen texto audio]. Todos: %q", orden, g.lista())
	}
}
