package bot

// Canal por grupo (.canal): el resultado de cada pedido se publica primero en un canal de WhatsApp y
// llega al grupo después de una espera al azar.
//
// Por cada pedido: se publica en el canal, se esperan 105 ms, se tira un dado de 6 lados y se espera
// lo que diga la cara antes de reenviar al grupo. La cara que sale es la "random time". La escalera
// va de 40 s a 5 minutos en saltos iguales de 52 s:
//
//	cara 1:  40 s
//	cara 2:  92 s (1 min 32 s)
//	cara 3: 144 s (2 min 24 s)
//	cara 4: 196 s (3 min 16 s)
//	cara 5: 248 s (4 min 8 s)
//	cara 6: 300 s (5 min)
//
// Si un pedido da varios archivos (varias fotos, carátula y canción), comparten una sola tirada y
// llegan juntos, en orden, con 105 ms entre uno y otro. Los pedidos esperando se guardan en memoria:
// si se cierra la app antes de que se cumpla el plazo, no llegan al grupo (ya están en el canal).

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/wa"
)

// pausaCanal es la espera antes de tirar el dado y entre dos envíos de un mismo pedido.
const pausaCanal = 105 * time.Millisecond

// escaleraDado es el tiempo de cada cara del dado (la cara n es escaleraDado[n-1]).
var escaleraDado = [6]time.Duration{
	40 * time.Second, 92 * time.Second, 144 * time.Second,
	196 * time.Second, 248 * time.Second, 300 * time.Second,
}

const (
	textoCanalUso = "Escribí .canal y el enlace del canal para activarlo, o .canal off para apagarlo.\n" +
		"El número del bot tiene que ser administrador del canal."
	textoCanalSoloGrupo = "El canal se activa dentro de un grupo."
	textoCanalSinAdmin  = "No puedo publicar en ese canal: hacé administrador del canal al número del bot y probá de nuevo."
	textoCanalNoHallado = "No encontré ese canal. Revisá el enlace."
	textoCanalNoDispo   = "Los canales no están disponibles en esta versión."
	textoCanalApagado   = "Canal apagado: los pedidos vuelven a llegar directo al grupo."
	textoCanalNo        = "Este grupo no tiene canal activado."
)

var reCanal = regexp.MustCompile(`https?://(?:www\.)?whatsapp\.com/channel/[A-Za-z0-9_-]+`)

// CanalGrupo es el canal que un grupo tiene activado (se guarda en config.json).
type CanalGrupo struct {
	JID    string `json:"jid"`
	Nombre string `json:"nombre"`
}

// publicadorCanal es lo que hace falta de WhatsApp para usar canales. wa.Cliente lo cumple.
type publicadorCanal interface {
	BuscarCanal(ctx context.Context, enlace string) (wa.Canal, bool, error)
	PublicarCanal(ctx context.Context, canal types.JID, p wa.Publicacion) (types.MessageServerID, error)
}

var _ publicadorCanal = (*wa.Cliente)(nil)

// canalDe devuelve el canal activado en el chat.
func (b *Bot) canalDe(chat types.JID) (CanalGrupo, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.cfg.Canales[chat.ToNonAD().String()]
	return c, ok
}

// fijarCanal activa (c != nil) o apaga el canal del chat y guarda la configuración.
func (b *Bot) fijarCanal(chat types.JID, c *CanalGrupo) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Mapa nuevo: las copias de la configuración comparten el anterior.
	mapa := make(map[string]CanalGrupo, len(b.cfg.Canales)+1)
	for k, v := range b.cfg.Canales {
		mapa[k] = v
	}
	if c == nil {
		delete(mapa, chat.ToNonAD().String())
	} else {
		mapa[chat.ToNonAD().String()] = *c
	}
	nueva := b.cfg
	nueva.Canales = mapa
	return b.guardarLocked(nueva)
}

// comandoCanal implementa .canal [enlace|off] (solo dueño y administradores del bot).
func (b *Bot) comandoCanal(e *events.Message, resto string) string {
	if e.Info.Chat.Server != types.GroupServer {
		b.responder(e, textoCanalSoloGrupo)
		return "uso"
	}
	a := strings.TrimSpace(resto)
	actual, hay := b.canalDe(e.Info.Chat)
	switch {
	case a == "":
		if hay {
			b.responder(e, "Canal activado: *"+actual.Nombre+"*. Para apagarlo: .canal off")
		} else {
			b.responder(e, textoCanalNo+"\n"+textoCanalUso)
		}
		return "ok"
	case accionesApagar[strings.ToLower(a)]:
		if err := b.fijarCanal(e.Info.Chat, nil); err != nil {
			return b.fallo(e, textoBotNoGuardo, err)
		}
		b.responder(e, textoCanalApagado)
		return "ok"
	}
	enlace := reCanal.FindString(a)
	if enlace == "" {
		b.responder(e, textoCanalUso)
		return "uso"
	}
	pub, ok := b.envio.(publicadorCanal)
	if !ok {
		b.responder(e, textoCanalNoDispo)
		return "error"
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
	defer cancelar()
	canal, puede, err := pub.BuscarCanal(ctx, enlace)
	if canal.JID.IsEmpty() {
		log.Printf("[bot] /canal: %v", err)
		b.responder(e, textoCanalNoHallado)
		return "error_usuario"
	}
	if !puede {
		if err != nil {
			log.Printf("[bot] /canal: %v", err)
		}
		b.responder(e, textoCanalSinAdmin)
		return "error_usuario"
	}
	if err := b.fijarCanal(e.Info.Chat, &CanalGrupo{JID: canal.JID.String(), Nombre: canal.Nombre}); err != nil {
		return b.fallo(e, textoBotNoGuardo, err)
	}
	b.responder(e, "Canal activado: *"+canal.Nombre+"*.\n"+
		"Desde ahora, lo que se pida en este grupo *se publica en ese canal* (lo ve cualquiera que lo siga) "+
		"y llega acá entre 40 segundos y 5 minutos después. Para apagarlo: .canal off")
	return "ok"
}

// salidaCanal es el Enviador por el que salen los resultados de los pedidos. En un grupo sin canal
// manda directo; con canal, publica y programa el reenvío.
type salidaCanal struct {
	Enviador // envío directo (y todo lo que no son archivos)
	b        *Bot

	mu    sync.Mutex
	lotes map[string]*lote // reenvíos esperando, por chat y mensaje del pedido
}

type lote struct{ envios []func(context.Context) error }

// pasar publica las partes en el canal del chat y deja el envío al grupo para más tarde. Sin canal,
// o si no se pudo publicar, manda directo.
func (s *salidaCanal) pasar(ctx context.Context, chat types.JID, cita *wa.Cita, partes []wa.Publicacion,
	mandar func(context.Context, *wa.Cita) error) error {
	canal, hay := s.b.canalDe(chat)
	pub, puede := s.Enviador.(publicadorCanal)
	if !hay || !puede || cita == nil {
		return mandar(ctx, cita)
	}
	jid, err := types.ParseJID(canal.JID)
	var id types.MessageServerID
	for i := 0; err == nil && i < len(partes); i++ {
		var n types.MessageServerID
		n, err = pub.PublicarCanal(ctx, jid, partes[i])
		if i == 0 {
			id = n
		}
	}
	if err != nil {
		log.Printf("[bot] canal: no pude publicar, mando directo: %v", err)
		return mandar(ctx, cita)
	}
	reenviada := *cita
	reenviada.Reenvio = &wa.Reenvio{Canal: jid, Nombre: canal.Nombre, ServidorID: id}
	s.programar(chat, cita, func(ctx context.Context) error { return mandar(ctx, &reenviada) })
	return nil
}

// programar suma el envío al lote del pedido; el primero del lote tira el dado.
func (s *salidaCanal) programar(chat types.JID, cita *wa.Cita, envio func(context.Context) error) {
	clave := chat.String() + "|" + cita.ID
	s.mu.Lock()
	defer s.mu.Unlock()
	if l := s.lotes[clave]; l != nil {
		l.envios = append(l.envios, envio)
		return
	}
	s.lotes[clave] = &lote{envios: []func(context.Context) error{envio}}
	s.b.trabajos.Add(1)
	go func() {
		defer s.b.trabajos.Done()
		s.b.dormir(pausaCanal)
		cara := s.b.dado(len(escaleraDado))
		espera := escaleraDado[cara-1]
		log.Printf("[bot] canal: salió %d, reenvío en %s", cara, espera)
		s.b.avisarEspera(chat, cita, espera)
		s.b.dormir(espera)

		s.mu.Lock()
		envios := s.lotes[clave].envios
		delete(s.lotes, clave)
		s.mu.Unlock()
		if s.b.Pausado() {
			log.Printf("[bot] canal: bot apagado, no reenvío %d archivo(s)", len(envios))
			return
		}
		for i, f := range envios {
			if i > 0 {
				s.b.dormir(pausaCanal)
			}
			if err := s.b.enviar(context.Background(), f); err != nil {
				log.Printf("[bot] canal: no pude reenviar al grupo: %v", err)
			}
		}
	}()
}

// responderTras responde con texto. Si el pedido tiene archivos esperando su reenvío, el texto va
// después de ellos.
func (b *Bot) responderTras(e *events.Message, texto string) {
	if s, ok := b.salida.(*salidaCanal); ok {
		clave := e.Info.Chat.String() + "|" + e.Info.ID
		s.mu.Lock()
		if l := s.lotes[clave]; l != nil {
			l.envios = append(l.envios, func(context.Context) error { b.responder(e, texto); return nil })
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
	}
	b.responder(e, texto)
}

// avisarEspera le dice al que pidió cuánto falta.
func (b *Bot) avisarEspera(chat types.JID, cita *wa.Cita, espera time.Duration) {
	seg := int(espera / time.Second)
	cuanto := fmt.Sprintf("%d s", seg)
	if seg >= 60 {
		cuanto = fmt.Sprintf("%d min", seg/60)
		if seg%60 != 0 {
			cuanto += fmt.Sprintf(" %d s", seg%60)
		}
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
	defer cancelar()
	if _, err := b.envio.EnviarTexto(ctx, chat, "_Publicado en el canal. Llega acá en "+cuanto+"._", cita); err != nil {
		log.Printf("[bot] canal: no pude avisar: %v", err)
	}
}

func tirarDado(lados int) int { return rand.IntN(lados) + 1 }

func (s *salidaCanal) EnviarSticker(ctx context.Context, chat types.JID, webp []byte, animado bool, cita *wa.Cita) error {
	return s.pasar(ctx, chat, cita, []wa.Publicacion{{Tipo: "sticker", Datos: webp, Animado: animado}},
		func(ctx context.Context, c *wa.Cita) error {
			return s.Enviador.EnviarSticker(ctx, chat, webp, animado, c)
		})
}

// Al canal el sticker con sonido va como sticker y audio aparte.
func (s *salidaCanal) EnviarStickerConSonido(ctx context.Context, chat types.JID, webp []byte, animado bool, ogg []byte, segundos int, cita *wa.Cita) error {
	partes := []wa.Publicacion{
		{Tipo: "sticker", Datos: webp, Animado: animado},
		{Tipo: "ptt", Datos: ogg, Mimetype: "audio/ogg; codecs=opus", Segundos: segundos},
	}
	return s.pasar(ctx, chat, cita, partes, func(ctx context.Context, c *wa.Cita) error {
		err := s.Enviador.EnviarStickerConSonido(ctx, chat, webp, animado, ogg, segundos, c)
		if err == nil || c == cita {
			return err // sin canal, el respaldo lo hace enviarStickerSonido
		}
		log.Printf("[bot] canal: sticker con sonido no admitido: %v", err)
		if err := s.Enviador.EnviarSticker(ctx, chat, webp, animado, c); err != nil {
			return err
		}
		return s.Enviador.EnviarAudioPTT(ctx, chat, ogg, segundos, c)
	})
}

func (s *salidaCanal) EnviarAudioPTT(ctx context.Context, chat types.JID, ogg []byte, segundos int, cita *wa.Cita) error {
	return s.pasar(ctx, chat, cita, []wa.Publicacion{{Tipo: "ptt", Datos: ogg, Mimetype: "audio/ogg; codecs=opus", Segundos: segundos}},
		func(ctx context.Context, c *wa.Cita) error {
			return s.Enviador.EnviarAudioPTT(ctx, chat, ogg, segundos, c)
		})
}

func (s *salidaCanal) EnviarAudio(ctx context.Context, chat types.JID, datos []byte, mimetype string, segundos int, cita *wa.Cita) error {
	return s.pasar(ctx, chat, cita, []wa.Publicacion{{Tipo: "audio", Datos: datos, Mimetype: mimetype, Segundos: segundos}},
		func(ctx context.Context, c *wa.Cita) error {
			return s.Enviador.EnviarAudio(ctx, chat, datos, mimetype, segundos, c)
		})
}

func (s *salidaCanal) EnviarDocumento(ctx context.Context, chat types.JID, datos []byte, mimetype, nombre, pie string, cita *wa.Cita) error {
	return s.pasar(ctx, chat, cita, []wa.Publicacion{{Tipo: "documento", Datos: datos, Mimetype: mimetype, Nombre: nombre, Pie: pie}},
		func(ctx context.Context, c *wa.Cita) error {
			return s.Enviador.EnviarDocumento(ctx, chat, datos, mimetype, nombre, pie, c)
		})
}

func (s *salidaCanal) EnviarImagen(ctx context.Context, chat types.JID, datos []byte, mimetype, pie string, cita *wa.Cita) error {
	return s.pasar(ctx, chat, cita, []wa.Publicacion{{Tipo: "imagen", Datos: datos, Mimetype: mimetype, Pie: pie}},
		func(ctx context.Context, c *wa.Cita) error {
			return s.Enviador.EnviarImagen(ctx, chat, datos, mimetype, pie, c)
		})
}

func (s *salidaCanal) EnviarVideo(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, pie string, cita *wa.Cita) error {
	p := wa.Publicacion{Tipo: "video", Datos: mp4, Segundos: segundos, Ancho: ancho, Alto: alto, Miniatura: miniatura, Pie: pie}
	return s.pasar(ctx, chat, cita, []wa.Publicacion{p}, func(ctx context.Context, c *wa.Cita) error {
		return s.Enviador.EnviarVideo(ctx, chat, mp4, segundos, ancho, alto, miniatura, pie, c)
	})
}

// Al canal el video circular va como video cuadrado normal (whatsmeow no sabe publicar circulares en
// canales); al grupo llega circular.
func (s *salidaCanal) EnviarCircular(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, cita *wa.Cita) error {
	p := wa.Publicacion{Tipo: "video", Datos: mp4, Segundos: segundos, Ancho: ancho, Alto: alto, Miniatura: miniatura}
	return s.pasar(ctx, chat, cita, []wa.Publicacion{p}, func(ctx context.Context, c *wa.Cita) error {
		return s.Enviador.EnviarCircular(ctx, chat, mp4, segundos, ancho, alto, miniatura, c)
	})
}
