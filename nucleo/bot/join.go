package bot

// .z y .zz: juntar archivos. Cada .z guarda en disco el archivo adjunto o citado dentro del "join" de
// quien lo pidió (uno por persona y por chat) y .zz los une:
//
//	imagen + audio        -> video
//	imagen + nota de voz  -> sticker con sonido (hasta 40 s; más larga, video)
//	imagen + video        -> el video, con la imagen de miniatura
//
// Con un audio se puede elegir el tramo: ".z 0:40" o ".z 0:40 1:10" (ver tramo.go). Sin eso, .zz saca
// solo el silencio del principio.
//
// El join guarda dos archivos como mucho: uno del mismo tipo reemplaza al anterior y un tercero que no
// combina se rechaza.
//
// El join es el padre de sus archivos: solo se borran con él (o cuando él mismo reemplaza uno), al
// confirmar con .zz, con ".z borrar" o al vencer. Vence a los vidaJoin del último .z. Con más de
// muchosJoins abiertos la vida baja a la mitad, y si a los esperaSegundoRecorte siguen siendo
// demasiados, a la mitad otra vez. Cuando vuelven a ser pocos, vuelve a vidaJoin.

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/medios"
)

const (
	// vidaJoin es cuánto dura el join sin confirmar, contado desde el último .z.
	vidaJoin = 30 * time.Minute
	// muchosJoins: con más joins abiertos que estos (entre todos los chats) se recorta la vida.
	muchosJoins = 10
	// esperaSegundoRecorte es cuánto tienen que seguir siendo muchos para recortar otra vez.
	esperaSegundoRecorte = 4 * time.Minute
	// revisionJoin es cada cuánto se revisan los vencidos mientras haya alguno abierto.
	revisionJoin = time.Minute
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
		"Con las dos cosas guardadas, mandá .zz.\n" +
		"Para usar una parte del audio: .z 0:40 (desde ahí) o .z 0:40 1:10 (solo ese tramo).\nPara empezar de nuevo: .z borrar"
	textoJoinVacio      = "No tenés archivos guardados. Empezá con .z"
	textoJoinBorrado    = "Listo, borré lo que tenías guardado."
	textoJoinCitadoNo   = "Ese mensaje no tiene una foto, un video ni un audio que pueda usar."
	textoJoinNoCombina  = "Eso no combina con lo que ya guardaste. Se puede imagen + audio o imagen + video.\nPara empezar de nuevo: .z borrar"
	textoJoinGrande     = "Ese archivo es muy pesado: el máximo son 64 MB."
	textoJoinBajaFalla  = "*No pude bajar ese archivo.*\nVolvé a mandarlo al chat y respondelo con .z"
	textoJoinFalla      = "*No pude unir los archivos.*"
	textoJoinNoDisp     = "Unir archivos no está disponible en esta versión."
	textoJoinGuardaFall = "*No pude guardar el archivo.*"
)

// unidor es la parte del conversor que usa .zz (medios.Herramientas la cumple).
type unidor interface {
	VideoDeImagenYAudio(ctx context.Context, imagen, audio []byte, tramo medios.Tramo) (mp4 []byte, segundos int, err error)
	VideoConPortada(ctx context.Context, video, imagen []byte) (mp4 []byte, segundos int, err error)
}

var reNoCarpeta = regexp.MustCompile(`[^0-9A-Za-z._-]`)

// joins cuida las carpetas de los archivos sin confirmar.
type joins struct {
	raiz   string
	candad sync.Map // carpeta -> *sync.Mutex: los .z y .zz de una persona van de a uno

	mu         sync.Mutex // protege lo de abajo
	llenoDesde time.Time  // desde cuándo hay más de muchosJoins; cero = no los hay
	revision   bool       // ya hay una revisión programada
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

func (j *joins) probar(carpeta string) (func(), bool) {
	m, _ := j.candad.LoadOrStore(carpeta, &sync.Mutex{})
	if !m.(*sync.Mutex).TryLock() {
		return nil, false
	}
	return m.(*sync.Mutex).Unlock, true
}

// abiertos devuelve las carpetas de join que hay en disco.
func (j *joins) abiertos() []string {
	entradas, err := os.ReadDir(j.raiz)
	if err != nil {
		return nil
	}
	var out []string
	for _, d := range entradas {
		if d.IsDir() && strings.HasPrefix(d.Name(), "join-") {
			out = append(out, filepath.Join(j.raiz, d.Name()))
		}
	}
	return out
}

// vida dice cuánto dura hoy un join, habiendo n abiertos.
func (j *joins) vida(n int, ahora time.Time) time.Duration {
	j.mu.Lock()
	defer j.mu.Unlock()
	switch {
	case n <= muchosJoins:
		j.llenoDesde = time.Time{}
		return vidaJoin
	case j.llenoDesde.IsZero():
		j.llenoDesde = ahora
	case ahora.Sub(j.llenoDesde) >= esperaSegundoRecorte:
		return vidaJoin / 4
	}
	return vidaJoin / 2
}

// limpiar borra los join vencidos, de cualquier persona, con todos sus archivos. Devuelve la vida
// que se aplicó y cuántos quedan.
func (j *joins) limpiar(ahora time.Time) (vida time.Duration, quedan int) {
	carpetas := j.abiertos()
	vida = j.vida(len(carpetas), ahora)
	for _, ruta := range carpetas {
		// Uno ocupado se está usando: no se borra ni se espera por él.
		liberar, libre := j.probar(ruta)
		if !libre {
			quedan++
			continue
		}
		if info, err := os.Stat(ruta); err == nil {
			if ahora.Sub(info.ModTime()) < vida {
				quedan++
			} else if err := os.RemoveAll(ruta); err != nil {
				log.Printf("[bot] join: no pude borrar uno vencido: %v", err)
			}
		}
		liberar()
	}
	return vida, quedan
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
	if c.GetAudioMessage().GetPTT() {
		return piezaNota, true
	}
	if c.GetStickerMessage() != nil {
		return "", false
	}
	// "imagen", "video" y "audio" de tipoArchivo son los mismos nombres de pieza
	return tipoArchivo(c)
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

// guardadoDe dice qué tiene el join.
func guardadoDe(piezas map[string]bool) string {
	var hay []string
	for _, p := range []struct{ pieza, nombre string }{
		{piezaImagen, "una imagen"}, {piezaVideo, "un video"}, {piezaAudio, "un audio"}, {piezaNota, "una nota de voz"},
	} {
		if piezas[p.pieza] {
			hay = append(hay, p.nombre)
		}
	}
	return "Tenés guardado: " + strings.Join(hay, " y ") + "."
}

// comandoJoin implementa .z [borrar].
func (b *Bot) comandoJoin(e *events.Message, contenido *waE2E.Message, resto string) string {
	carpeta := b.joins.carpeta(e)
	b.joins.limpiar(b.reloj())
	// corre después de soltar el candado: el join nuevo también cuenta para el recorte
	defer b.revisarJoins()
	liberar := b.joins.tomar(carpeta)
	defer liberar()

	resto = strings.TrimSpace(resto)
	switch strings.ToLower(resto) {
	case "borrar", "off", "cancelar":
		if err := os.RemoveAll(carpeta); err != nil {
			return b.fallo(e, textoJoinGuardaFall, err)
		}
		b.responder(e, textoJoinBorrado)
		return "ok"
	}

	tramo, problema := medios.Tramo{}, ""
	if resto != "" {
		tramo, problema = leerTramo(resto)
	}

	medio := contenido
	pieza, hay := piezaDe(medio)
	if !hay {
		if medio = citadoDe(contenido); medio != nil {
			pieza, hay = piezaDe(medio)
		}
	}
	if !hay {
		// ".z 1:10" sin archivo cambia el tramo del audio que ya está guardado
		if resto != "" {
			if otra := piezaSonido(piezasDe(carpeta)); otra != "" {
				return b.cambiarTramo(e, carpeta, otra, tramo, problema)
			}
		}
		anotarUso("z", "sin_archivo", e, contenido)
		if citadoDe(contenido) != nil {
			b.responder(e, textoJoinCitadoNo)
		} else if problema != "" {
			b.responder(e, problema)
		} else if resto != "" {
			b.responder(e, textoTramoSinAudio)
		} else if piezas := piezasDe(carpeta); len(piezas) > 0 {
			b.responder(e, faltaPara(piezas))
		} else {
			b.responder(e, textoJoinUso)
		}
		return "uso"
	}

	piezas := piezasDe(carpeta)
	if pieza == piezaVideo && (piezas[piezaAudio] || piezas[piezaNota]) ||
		(pieza == piezaAudio || pieza == piezaNota) && piezas[piezaVideo] {
		anotarUso("z", "no_combina", e, contenido)
		b.responder(e, textoJoinNoCombina+"\n"+guardadoDe(piezas))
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
	respuesta := faltaPara(piezasDe(carpeta))
	switch {
	case pieza == piezaAudio || pieza == piezaNota:
		// un audio nuevo no hereda el tramo del anterior
		if err := os.Remove(filepath.Join(carpeta, archivoTramo)); err != nil && !os.IsNotExist(err) {
			return b.fallo(e, textoJoinGuardaFall, err)
		}
		if resto != "" {
			aviso := problema
			if aviso == "" {
				if respuesta, aviso, err = b.ponerTramo(carpeta, pieza, datos, tramo); err != nil {
					return b.fallo(e, textoJoinGuardaFall, err)
				}
			}
			if aviso != "" {
				respuesta = aviso + "\nGuardé " + nombreSonido(pieza) + " sin recortar. " + siguiente(piezasDe(carpeta))
			}
		}
	case problema != "":
		respuesta += "\n" + problema
	case resto != "":
		respuesta += "\n_El tiempo es solo para audios: acá no se usa._"
	}
	// escribir o borrar el tramo cambia la fecha de la carpeta: tiene que quedar la de este .z
	if err := b.tocar(carpeta); err != nil {
		return b.fallo(e, textoJoinGuardaFall, err)
	}
	n := len(b.joins.abiertos())
	if vida := b.joins.vida(n, b.reloj()); vida < vidaJoin {
		respuesta += "\n_Hay muchos pedidos: tenés " + strconv.Itoa(int(vida/time.Minute)) + " min para confirmar._"
	}
	b.responder(e, respuesta)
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
	return b.tocar(carpeta)
}

// tocar marca la carpeta con la hora del último .z, desde la que se cuenta el vencimiento.
func (b *Bot) tocar(carpeta string) error {
	ahora := b.reloj()
	return os.Chtimes(carpeta, ahora, ahora)
}

// revisarJoins borra los vencidos y, mientras queden, vuelve a mirar cada revisionJoin, para que se
// borren aunque nadie escriba.
func (b *Bot) revisarJoins() {
	if _, quedan := b.joins.limpiar(b.reloj()); quedan == 0 {
		return
	}
	b.joins.mu.Lock()
	defer b.joins.mu.Unlock()
	if b.joins.revision {
		return
	}
	b.joins.revision = true
	time.AfterFunc(revisionJoin, func() {
		b.joins.mu.Lock()
		b.joins.revision = false
		b.joins.mu.Unlock()
		b.revisarJoins()
	})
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

	tramo := tramoGuardado(carpeta)
	if sonido == piezaNota && b.notaCorta(conv, datos, tramo) {
		if res := b.unirEnSticker(e, conv, union, imagen, datos, tramo); res != "ok" {
			return res
		}
	} else if res := b.unirEnVideo(e, conv, union, imagen, datos, sonido != "", tramo); res != "ok" {
		return res
	}
	if err := os.RemoveAll(carpeta); err != nil {
		log.Printf("[bot] join: no pude borrar: %v", err)
	}
	return "ok"
}

func (b *Bot) notaCorta(conv Conversor, nota []byte, tramo medios.Tramo) bool {
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoDescarga)
	defer cancelar()
	_, _, segundos, err := conv.Dimensiones(ctx, nota)
	if tramo.Fijo {
		segundos = tramo.Duracion(segundos)
	}
	return err == nil && segundos <= segundosNotaSticker
}

// unirEnSticker arma primero el video y de ahí el sticker animado con sonido, como /sa.
func (b *Bot) unirEnSticker(e *events.Message, conv Conversor, union unidor, imagen, nota []byte, tramo medios.Tramo) string {
	res, err := convertir(b, "video", func(ctx context.Context) (r resultadoSticker, err error) {
		mp4, _, err := union.VideoDeImagenYAudio(ctx, imagen, nota, tramo)
		if err != nil {
			return r, err
		}
		antes := time.Now()
		r.webp, r.ogg, err = conv.StickerConSonidoRecortado(ctx, mp4, medios.Recorte{})
		log.Printf("[bot] zz: sticker %v", time.Since(antes).Round(time.Millisecond))
		return r, err
	})
	if err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}
	antes := time.Now()
	defer func() { log.Printf("[bot] zz: envío %v", time.Since(antes).Round(time.Millisecond)) }()
	return b.enviarConSonido(context.Background(), e, conv, res.webp, res.ogg)
}

func (b *Bot) unirEnVideo(e *events.Message, conv Conversor, union unidor, imagen, otra []byte, conAudio bool, tramo medios.Tramo) string {
	res, err := convertir(b, "video", func(ctx context.Context) (v circular, err error) {
		if conAudio {
			v.mp4, v.seg, err = union.VideoDeImagenYAudio(ctx, imagen, otra, tramo)
		} else {
			v.mp4, v.seg, err = union.VideoConPortada(ctx, otra, imagen)
		}
		if err != nil {
			return v, err
		}
		antes := time.Now()
		defer func() { log.Printf("[bot] zz: miniatura y medidas %v", time.Since(antes).Round(time.Millisecond)) }()
		if v.miniatura, _, _, err = conv.Miniatura(ctx, v.mp4); err != nil {
			return v, err
		}
		v.ancho, v.alto, _, err = conv.Dimensiones(ctx, v.mp4)
		return v, err
	})
	if err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}
	antes := time.Now()
	defer func() { log.Printf("[bot] zz: envío %v", time.Since(antes).Round(time.Millisecond)) }()
	if err := b.enviar(context.Background(), func(ctx context.Context) error {
		return b.salida.EnviarVideo(ctx, e.Info.Chat, res.mp4, res.seg, res.ancho, res.alto, res.miniatura, "", citaDe(e))
	}); err != nil {
		return b.fallo(e, textoJoinFalla, err)
	}
	return "ok"
}
