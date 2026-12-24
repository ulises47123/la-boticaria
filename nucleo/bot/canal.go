package bot

// Canal por chat (.canal, en un grupo o en un privado): el resultado de cada pedido se publica primero
// en un canal de WhatsApp y llega a quien lo pidió (ese grupo o privado) después de una espera al azar.
// En un chat sin canal va directo y ahí termina.
//
// Por cada pedido: se publica en el canal, se esperan 15 ms, se tira un dado de 6 lados y se espera
// lo que diga la cara antes de reenviar al grupo. El tiempo de la cara que sale es randomTime. La escalera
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
// llegan juntos, en orden, con 15 ms entre uno y otro. Los pedidos esperando se guardan en memoria:
// si se cierra la app antes de que se cumpla el plazo, no llegan al chat (ya están en el canal). Si con un
// pedido se pasara de topeCanal, ese pedido se entrega al chat sin esperar.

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

// topeCanal es lo máximo de archivos retenidos en memoria esperando su reenvío, entre todos los chats.
const topeCanal = 100 << 20

// pausaCanal es la espera antes de tirar el dado y entre dos envíos de un mismo pedido.
const pausaCanal = 15 * time.Millisecond

// tiempoMaximoLote es la cara más larga del dado.
const tiempoMaximoLote = 5 * time.Minute

// escaleraDado es el tiempo de cada cara del dado (la cara n es escaleraDado[n-1]).
var escaleraDado = [6]time.Duration{
	40 * time.Second, 92 * time.Second, 144 * time.Second,
	196 * time.Second, 248 * time.Second, 300 * time.Second,
}

const (
	textoCanalUso = "Escribí .canal y el enlace del canal para activarlo, o .canal off para apagarlo.\n" +
		"El número del bot tiene que ser administrador del canal."
	textoCanalSinAdmin  = "No puedo publicar en ese canal: hacé administrador del canal al número del bot y probá de nuevo."
	textoCanalNoHallado = "No encontré ese canal. Revisá el enlace."
	textoCanalNoDispo   = "Los canales no están disponibles en esta versión."
	textoCanalApagado   = "Canal apagado: los pedidos vuelven a llegar directo a este chat."
	textoCanalNo        = "Este chat no tiene canal activado."
)

var reCanal = regexp.MustCompile(`https?://(?:www\.)?whatsapp\.com/channel/[A-Za-z0-9_-]+`)

// CanalGrupo es el canal que un chat tiene activado (se guarda en config.json).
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
		"Desde ahora, lo que se pida en este chat *se publica en ese canal* (lo ve cualquiera que lo siga) "+
		"y llega acá entre 40 segundos y 5 minutos después. Para apagarlo: .canal off")
	return "ok"
}

// salidaCanal es el Enviador por el que salen los resultados de los pedidos. En un chat sin canal
// manda directo; con canal, publica y programa el reenvío.
type salidaCanal struct {
	Enviador // envío directo (y todo lo que no son archivos)
	b        *Bot

	mu       sync.Mutex
	lotes    map[string]*lote     // reenvíos esperando, por chat y mensaje del pedido
	retenido int                  // bytes de los archivos que están esperando
	tope     int                  // máximo de retenido
	directos map[string]time.Time // pedidos que pasaron el tope: el resto de sus archivos tampoco espera
}

type lote struct {
	envios []func(context.Context) error
	bytes  int
}

// pasar publica las partes en el canal del chat y deja el envío al chat para más tarde. Sin canal,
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
		// plazo nuevo: la publicación que falló pudo gastarlo entero y el archivo se perdería
		ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), tiempoEnvio)
		defer cancelar()
		return mandar(ctx, cita)
	}
	reenviada := *cita
	reenviada.Reenvio = &wa.Reenvio{Canal: jid, Nombre: canal.Nombre, ServidorID: id}
	tam := 0
	for _, p := range partes {
		tam += len(p.Datos) + len(p.Miniatura)
	}
	antes, entra := s.programar(chat, cita, tam, func(ctx context.Context) error { return mandar(ctx, &reenviada) })
	if entra {
		return nil
	}
	// pasa el tope: salen ya los que este pedido tenía esperando y después este
	for _, f := range antes {
		if err := s.b.enviar(context.Background(), f); err != nil {
			log.Printf("[bot] canal: no pude reenviar: %v", err)
		}
		s.b.dormir(pausaCanal)
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), tiempoEnvio)
	defer cancelar()
	return mandar(ctx, &reenviada)
}

// programar suma el envío al lote del pedido; el primero del lote tira el dado. Si con tam bytes más se
// pasa el tope, no lo guarda: devuelve entra=false y los envíos que el pedido tenía esperando, para que
// quien llama los mande ya.
func (s *salidaCanal) programar(chat types.JID, cita *wa.Cita, tam int, envio func(context.Context) error) (antes []func(context.Context) error, entra bool) {
	clave := chat.String() + "|" + cita.ID
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, cuando := range s.directos {
		if time.Since(cuando) > 2*tiempoMaximoLote {
			delete(s.directos, k)
		}
	}
	l := s.lotes[clave]
	if _, directo := s.directos[clave]; directo || s.retenido+tam > s.tope {
		s.directos[clave] = time.Now()
		if l != nil {
			antes = l.envios
			s.retenido -= l.bytes
			l.envios, l.bytes = nil, 0
			delete(s.lotes, clave)
		}
		log.Printf("[bot] canal: demasiado en espera, este pedido va sin esperar")
		return antes, false
	}
	s.retenido += tam
	if l != nil {
		l.envios = append(l.envios, envio)
		l.bytes += tam
		return nil, true
	}
	l = &lote{envios: []func(context.Context) error{envio}, bytes: tam}
	s.lotes[clave] = l
	s.b.trabajos.Add(1)
	go func() {
		defer s.b.trabajos.Done()
		s.b.dormir(pausaCanal)
		cara := s.b.dado(len(escaleraDado))
		randomTime := escaleraDado[cara-1]
		log.Printf("[bot] canal: salió %d, reenvío en %s", cara, randomTime)
		s.mu.Lock()
		vigente := s.lotes[clave] == l
		s.mu.Unlock()
		if !vigente {
			return // ya salió sin esperar (tope de memoria)
		}
		s.b.avisarEspera(chat, cita, randomTime)
		s.b.dormir(randomTime)

		s.mu.Lock()
		if s.lotes[clave] != l {
			s.mu.Unlock()
			return
		}
		envios, tam := l.envios, l.bytes
		delete(s.lotes, clave)
		s.mu.Unlock()
		defer func() {
			s.mu.Lock()
			s.retenido -= tam
			s.mu.Unlock()
		}()
		if s.b.Pausado() {
			log.Printf("[bot] canal: bot apagado, no reenvío %d archivo(s)", len(envios))
			return
		}
		for i, f := range envios {
			if i > 0 {
				s.b.dormir(pausaCanal)
			}
			if err := s.b.enviar(context.Background(), f); err != nil {
				log.Printf("[bot] canal: no pude reenviar: %v", err)
			}
		}
	}()
	return nil, true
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
