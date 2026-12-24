package bot

// .z y .zz: juntar archivos. Cada .z guarda en disco el archivo adjunto o citado dentro del "join" de
// quien lo pidió (uno por persona y por chat) y .zz los une:
//
//	imagen + audio        -> video
//	imagen + nota de voz  -> sticker con sonido (hasta 40 s; más larga, video)
//	imagen + video        -> el video, con la imagen de miniatura
//
// El join guarda dos archivos como mucho: uno del mismo tipo reemplaza al anterior y un tercero que no
// combina se rechaza. Se borra al confirmar con .zz, con ".z borrar" o a los vidaJoin sin tocarlo.

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

const (
	// vidaJoin es cuánto dura el join sin confirmar, contado desde el último .z.
	vidaJoin = 30 * time.Minute
	// maxArchivoJoin es el tamaño máximo de cada archivo que se guarda.
	maxArchivoJoin = 64 << 20
	// segundosNotaSticker es el largo máximo de una nota de voz para salir como sticker (el tope
	// del sticker con sonido).
	segundosNotaSticker = 40
)

// Las piezas del join son también los nombres de los archivos en su carpeta.
const (
	piezaImagen = "imagen"
	piezaVideo  = "video"
	piezaAudio  = "audio"
	piezaNota   = "nota" // nota de voz: ocupa el mismo lugar que el audio
)

const (
	textoJoinUso = "*Juntar archivos*\n" +
		"Mandá .z con una foto o un video, o respondiendo a uno. Para un audio o una nota de voz, respondelo con .z.\n" +
		"Con las dos cosas guardadas, mandá .zz.\nPara empezar de nuevo: .z borrar"
	textoJoinVacio      = "No tenés archivos guardados. Empezá con .z"
	textoJoinBorrado    = "Listo, borré lo que tenías guardado."
	textoJoinNoCombina  = "Eso no combina con lo que ya guardaste. Se puede imagen + audio o imagen + video.\nPara empezar de nuevo: .z borrar"
	textoJoinGrande     = "Ese archivo es muy pesado: el máximo son 64 MB."
	textoJoinBajaFalla  = "*No pude bajar ese archivo.*\nVolvé a mandarlo al chat y respondelo con .z"
	textoJoinFalla      = "*No pude unir los archivos.*"
	textoJoinNoDisp     = "Unir archivos no está disponible en esta versión."
	textoJoinGuardaFall = "*No pude guardar el archivo.*"
)

// unidor es la parte del conversor que usa .zz (medios.Herramientas la cumple).
type unidor interface {
	VideoDeImagenYAudio(ctx context.Context, imagen, audio []byte) (mp4 []byte, segundos int, err error)
	VideoConPortada(ctx context.Context, video, imagen []byte) (mp4 []byte, segundos int, err error)
}

var reNoCarpeta = regexp.MustCompile(`[^0-9A-Za-z._-]`)

// joins cuida las carpetas de los archivos sin confirmar.
type joins struct {
	raiz   string
	candad sync.Map // carpeta -> *sync.Mutex: los .z y .zz de una persona van de a uno
}

func (j *joins) carpeta(e *events.Message) string {
	nombre := "join-" + e.Info.Chat.ToNonAD().String() + "_" + e.Info.Sender.ToNonAD().User
	return filepath.Join(j.raiz, reNoCarpeta.ReplaceAllString(nombre, "-"))
}

func (j *joins) tomar(carpeta string) func() {
	m, _ := j.candad.LoadOrStore(carpeta, &sync.Mutex{})
	m.(*sync.Mutex).Lock()
	return m.(*sync.Mutex).Unlock
}

// limpiar borra los join vencidos, de cualquier persona.
func (j *joins) limpiar(ahora time.Time) {
	entradas, err := os.ReadDir(j.raiz)
	if err != nil {
		return
	}
	for _, d := range entradas {
		if !d.IsDir() || !strings.HasPrefix(d.Name(), "join-") {
			continue
		}
		ruta := filepath.Join(j.raiz, d.Name())
		liberar := j.tomar(ruta)
		if info, err := os.Stat(ruta); err == nil && ahora.Sub(info.ModTime()) >= vidaJoin {
			if err := os.RemoveAll(ruta); err != nil {
				log.Printf("[bot] join: no pude borrar uno vencido: %v", err)
			}
		}
		liberar()
	}
}

// piezasDe lista lo que hay guardado en la carpeta.
func piezasDe(carpeta string) map[string]bool {
	out := map[string]bool{}
	for _, p := range []string{piezaImagen, piezaVideo, piezaAudio, piezaNota} {
		if _, err := os.Stat(filepath.Join(carpeta, p)); err == nil {
			out[p] = true
		}
	}
	return out
}

// piezaDe clasifica el archivo de un mensaje. Los stickers no entran.
func piezaDe(c *waE2E.Message) (string, bool) {
	if a := c.GetAudioMessage(); a != nil {
		if a.GetPTT() {
			return piezaNota, true
		}
		return piezaAudio, true
	}
	if strings.HasPrefix(c.GetDocumentMessage().GetMimetype(), "audio/") {
		return piezaAudio, true
	}
	if c.GetStickerMessage() != nil {
		return "", false
	}
	// "imagen" y "video" de medioDe son los mismos nombres de pieza
	return medioDe(c)
}

func pesoDe(c *waE2E.Message) uint64 {
	switch {
	case c.GetImageMessage() != nil:
		return c.GetImageMessage().GetFileLength()
	case c.GetVideoMessage() != nil:
		return c.GetVideoMessage().GetFileLength()
	case c.GetAudioMessage() != nil:
		return c.GetAudioMessage().GetFileLength()
	}
	return c.GetDocumentMessage().GetFileLength()
}

// faltaPara dice qué tiene el join y qué falta para poder confirmarlo.
func faltaPara(piezas map[string]bool) string {
	imagen, video := piezas[piezaImagen], piezas[piezaVideo]
	sonido := piezas[piezaAudio] || piezas[piezaNota]
	switch {
	case imagen && (video || sonido):
		return "Ya está todo: mandá .zz"
	case imagen:
		return "Guardé la imagen. Ahora mandá .z con un video, o respondé un audio con .z"
	case video:
		return "Guardé el video. Ahora mandá .z con la imagen para la miniatura."
	default:
		return "Guardé el audio. Ahora mandá .z con la imagen."
	}
}

// comandoJoin implementa .z [borrar].
func (b *Bot) comandoJoin(e *events.Message, contenido *waE2E.Message, resto string) string {
	carpeta := b.joins.carpeta(e)
	b.joins.limpiar(b.reloj())
	liberar := b.joins.tomar(carpeta)
	defer liberar()

	switch strings.ToLower(strings.TrimSpace(resto)) {
	case "borrar", "off", "cancelar":
		if err := os.RemoveAll(carpeta); err != nil {
			return b.fallo(e, textoJoinGuardaFall, err)
		}
		b.responder(e, textoJoinBorrado)
		return "ok"
	}

	medio := contenido
	pieza, hay := piezaDe(medio)
	if !hay {
		if medio = citadoDe(contenido); medio != nil {
			pieza, hay = piezaDe(medio)
		}
	}
	if !hay {
		if piezas := piezasDe(carpeta); len(piezas) > 0 {
			b.responder(e, faltaPara(piezas))
		} else {
			b.responder(e, textoJoinUso)
		}
		return "uso"
	}

	piezas := piezasDe(carpeta)
	if pieza == piezaVideo && (piezas[piezaAudio] || piezas[piezaNota]) ||
		(pieza == piezaAudio || pieza == piezaNota) && piezas[piezaVideo] {
		b.responder(e, textoJoinNoCombina)
		return "uso"
	}
	if pesoDe(medio) > maxArchivoJoin {
		b.responder(e, textoJoinGrande)
		return "error_usuario"
	}
	datos, err := b.bajar(Medio{Contenido: medio}, tiempoDescargaVideo)
	if err != nil {
		return b.fallo(e, textoJoinBajaFalla, err)
	}
	if len(datos) > maxArchivoJoin {
		b.responder(e, textoJoinGrande)
		return "error_usuario"
	}
	if err := b.guardarPieza(carpeta, pieza, datos); err != nil {
		return b.fallo(e, textoJoinGuardaFall, err)
	}
	b.responder(e, faltaPara(piezasDe(carpeta)))
	return "ok"
}

func (b *Bot) guardarPieza(carpeta, pieza string, datos []byte) error {
	if err := os.MkdirAll(carpeta, 0o700); err != nil {
		return err
	}
	// el audio y la nota de voz comparten lugar
	switch pieza {
	case piezaAudio:
		os.Remove(filepath.Join(carpeta, piezaNota))
	case piezaNota:
		os.Remove(filepath.Join(carpeta, piezaAudio))
	}
	if err := os.WriteFile(filepath.Join(carpeta, pieza), datos, 0o600); err != nil {
		return err
	}
	// la fecha de la carpeta es la del último .z
	ahora := b.reloj()
	if err := os.Chtimes(carpeta, ahora, ahora); err != nil {
		return err
	}
	// se borra solo aunque nadie vuelva a escribir
	time.AfterFunc(vidaJoin+time.Second, func() { b.joins.limpiar(b.reloj()) })
	return nil
}

// comandoUnir implementa .zz: confirma el join, lo une y manda el resultado. Si algo falla, los
// archivos quedan guardados para reintentar.
func (b *Bot) comandoUnir(e *events.Message, rx *reaccion) string {
	carpeta := b.joins.carpeta(e)
	b.joins.limpiar(b.reloj())
	liberar := b.joins.tomar(carpeta)
	defer liberar()

	piezas := piezasDe(carpeta)
	if len(piezas) == 0 {
		b.responder(e, textoJoinVacio)
		return "uso"
	}
	sonido := ""
	switch {
	case piezas[piezaNota]:
		sonido = piezaNota
	case piezas[piezaAudio]:
		sonido = piezaAudio
	}
	if !piezas[piezaImagen] || (sonido == "" && !piezas[piezaVideo]) {
		b.responder(e, faltaPara(piezas))
		return "uso"
	}

	conv, err := b.conversor()
	if err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}
	union, ok := conv.(unidor)
	if !ok {
		return b.fallo(e, textoJoinFalla, ErrorUsuario{Texto: textoJoinNoDisp})
	}
	imagen, err := os.ReadFile(filepath.Join(carpeta, piezaImagen))
	if err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}
	otra := sonido
	if otra == "" {
		otra = piezaVideo
	}
	datos, err := os.ReadFile(filepath.Join(carpeta, otra))
	if err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}

	if sonido == piezaNota && b.notaCorta(conv, datos) {
		if res := b.unirEnSticker(e, conv, union, imagen, datos); res != "ok" {
			return res
		}
	} else if res := b.unirEnVideo(e, conv, union, imagen, datos, sonido != ""); res != "ok" {
		return res
	}
	if err := os.RemoveAll(carpeta); err != nil {
		log.Printf("[bot] join: no pude borrar: %v", err)
	}
	return "ok"
}

func (b *Bot) notaCorta(conv Conversor, nota []byte) bool {
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoDescarga)
	defer cancelar()
	_, _, segundos, err := conv.Dimensiones(ctx, nota)
	return err == nil && segundos <= segundosNotaSticker
}

// unirEnSticker arma primero el video y de ahí el sticker animado con sonido, como /sa.
func (b *Bot) unirEnSticker(e *events.Message, conv Conversor, union unidor, imagen, nota []byte) string {
	res, err := convertir(b, "video", func(ctx context.Context) (r resultadoSticker, err error) {
		mp4, _, err := union.VideoDeImagenYAudio(ctx, imagen, nota)
		if err != nil {
			return r, err
		}
		r.webp, r.ogg, err = conv.StickerConSonido(ctx, mp4)
		return r, err
	})
	if err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}
	return b.enviarConSonido(context.Background(), e, conv, res.webp, res.ogg)
}

func (b *Bot) unirEnVideo(e *events.Message, conv Conversor, union unidor, imagen, otra []byte, conAudio bool) string {
	res, err := convertir(b, "video", func(ctx context.Context) (v circular, err error) {
		if conAudio {
			v.mp4, v.seg, err = union.VideoDeImagenYAudio(ctx, imagen, otra)
		} else {
			v.mp4, v.seg, err = union.VideoConPortada(ctx, otra, imagen)
		}
		if err != nil {
			return v, err
		}
		if v.miniatura, _, _, err = conv.Miniatura(ctx, v.mp4); err != nil {
			return v, err
		}
		v.ancho, v.alto, _, err = conv.Dimensiones(ctx, v.mp4)
		return v, err
	})
	if err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}
	if err := b.enviar(context.Background(), func(ctx context.Context) error {
		return b.salida.EnviarVideo(ctx, e.Info.Chat, res.mp4, res.seg, res.ancho, res.alto, res.miniatura, "", citaDe(e))
	}); err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}
	return "ok"
}
