package bot

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/wa"
)

// Las funciones de WhatsApp de los comandos propios y de juegos van en interfaces aparte, para que
// los dobles de test que solo cumplen Enviador sigan sirviendo. wa.Cliente cumple las tres.
type enviadorMedios interface {
	EnviarTextoMencion(ctx context.Context, chat types.JID, texto string, menciones []string, cita *wa.Cita) (string, error)
	EnviarImagenMencion(ctx context.Context, chat types.JID, datos []byte, mimetype, pie string, menciones []string, cita *wa.Cita) error
	EnviarGif(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, pie string, menciones []string, cita *wa.Cita) error
}

type enviadorGrupos interface {
	InfoGrupo(ctx context.Context, grupo types.JID) (*types.GroupInfo, error)
	Expulsar(ctx context.Context, grupo, usuario types.JID) (string, error)
	SolicitudesIngreso(ctx context.Context, grupo types.JID) ([]types.GroupParticipantRequest, error)
	AprobarIngreso(ctx context.Context, grupo types.JID, usuarios []types.JID) (map[string]string, error)
	AgregarParticipante(ctx context.Context, grupo, usuario types.JID) (string, error)
	FotoPerfil(ctx context.Context, jid types.JID) ([]byte, error)
}

// enviadorAdministracion son las acciones del módulo de administración (ver administracion_grupo.go).
type enviadorAdministracion interface {
	CambiarAdmin(ctx context.Context, grupo, usuario types.JID, admin bool) (string, error)
	CerrarGrupo(ctx context.Context, grupo types.JID, cerrado bool) error
	EliminarMensaje(ctx context.Context, chat, autor types.JID, id string) error
}

// detectorEnviados dice si un mensaje (por id) lo mandó el propio bot: evita que un comando propio
// responda a su propia respuesta.
type detectorEnviados interface {
	EsEnviado(id string) bool
}

// conversorGif es la conversión de GIF a MP4 (medios.Herramientas). Opcional en el Conversor.
type conversorGif interface {
	GifAMP4(ctx context.Context, origen, destino string) error
}

// Plazo para buscar la info de un grupo y para armar la respuesta de un comando de juegos o propio.
const (
	vidaInfoGrupo   = 60 * time.Second
	plazoInfoGrupo  = 10 * time.Second
	plazoComandoExt = 2 * time.Minute
)

// cacheGrupos guarda la info de grupo (nombre, participantes) por 60 s.
type cacheGrupos struct {
	mu sync.Mutex
	m  map[string]entradaGrupo
}

type entradaGrupo struct {
	info  *types.GroupInfo
	hasta time.Time
}

// infoGrupo devuelve la info del grupo (con caché de 60 s). Error si el enviador no puede consultarla.
func (b *Bot) infoGrupo(jid types.JID) (*types.GroupInfo, error) {
	g, ok := b.envio.(enviadorGrupos)
	if !ok {
		return nil, errors.New("el enviador no consulta grupos")
	}
	clave := jid.String()
	ahora := b.reloj()
	b.grupos.mu.Lock()
	if e, ok := b.grupos.m[clave]; ok && ahora.Before(e.hasta) {
		b.grupos.mu.Unlock()
		return e.info, nil
	}
	b.grupos.mu.Unlock()

	ctx, cancelar := context.WithTimeout(context.Background(), plazoInfoGrupo)
	defer cancelar()
	info, err := g.InfoGrupo(ctx, jid)
	if err != nil {
		return nil, err
	}
	b.grupos.mu.Lock()
	if b.grupos.m == nil {
		b.grupos.m = map[string]entradaGrupo{}
	}
	b.grupos.m[clave] = entradaGrupo{info: info, hasta: ahora.Add(vidaInfoGrupo)}
	b.grupos.mu.Unlock()
	return info, nil
}

// olvidarGrupo borra la info guardada de un grupo: la próxima consulta la pide de nuevo.
func (b *Bot) olvidarGrupo(jid types.JID) {
	b.grupos.mu.Lock()
	defer b.grupos.mu.Unlock()
	delete(b.grupos.m, jid.String())
}

// nombreGrupo devuelve el nombre del grupo, o "" si no se puede saber.
func (b *Bot) nombreGrupo(jid types.JID) string {
	info, err := b.infoGrupo(jid)
	if err != nil || info == nil {
		return ""
	}
	return info.Name
}

// nombreBot es el nombre del asistente (IA) o "La Boticaria".
func (b *Bot) nombreBot() string {
	if b.ia != nil {
		if n := strings.TrimSpace(b.ia.Nombre()); n != "" {
			return n
		}
	}
	return "La Boticaria"
}

// esDeBot dice si el mensaje lo mandó el propio bot (para no responderse a sí mismo).
func (b *Bot) esDeBot(e *events.Message) bool {
	d, ok := b.envio.(detectorEnviados)
	return ok && d.EsEnviado(string(e.Info.ID))
}

// valorJuego dice si un comando de juegos está encendido: su valor en config.json, o el valor por
// defecto del catálogo si no está en el mapa. Debe llamarse con mu tomado.
func (b *Bot) valorJuego(id string, porDefecto bool) bool {
	if v, ok := b.cfg.Comandos[id]; ok {
		return v
	}
	return porDefecto
}

// catalogoJuegos devuelve los comandos de juegos (vacío si el motor no se abrió).
func (b *Bot) catalogoJuegos() []juegos.Info {
	if b.juegos == nil {
		return nil
	}
	return juegos.Lista()
}

// juegoEncendido aplica los interruptores: el maestro de juegos y economía, el de avanzadas y el valor
// de cada comando. Comando apagado = se ignora en silencio.
func (b *Bot) juegoEncendido(info juegos.Info) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch info.Categoria {
	case "juegos", "economia":
		if !b.cfg.JuegosActivos {
			return false
		}
	case "avanzadas":
		if !b.cfg.AvanzadasActivas {
			return false
		}
	}
	return b.valorJuego(info.ID, info.PorDefecto)
}

// quitarPrefijo: si el texto empieza con uno de los prefijos, devuelve lo que sigue (sin espacios) y true.
// El prefijo más largo gana.
func quitarPrefijo(texto string, prefijos []string) (string, bool) {
	t := strings.TrimSpace(texto)
	orden := append([]string(nil), prefijos...)
	sort.SliceStable(orden, func(i, j int) bool { return len(orden[i]) > len(orden[j]) })
	for _, p := range orden {
		if p != "" && strings.HasPrefix(t, p) {
			return strings.TrimSpace(t[len(p):]), true
		}
	}
	return t, false
}

// partirPalabra separa la primera palabra (en minúsculas) del resto.
func partirPalabra(s string) (palabra, resto string) {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, " \t\n"); i >= 0 {
		return strings.ToLower(s[:i]), strings.TrimSpace(s[i:])
	}
	return strings.ToLower(s), ""
}

// contextoMensaje devuelve el ContextInfo del mensaje (menciones y citas), si lo tiene.
func contextoMensaje(m *waE2E.Message) *waE2E.ContextInfo {
	switch {
	case m.GetExtendedTextMessage() != nil:
		return m.GetExtendedTextMessage().GetContextInfo()
	case m.GetImageMessage() != nil:
		return m.GetImageMessage().GetContextInfo()
	case m.GetVideoMessage() != nil:
		return m.GetVideoMessage().GetContextInfo()
	case m.GetDocumentMessage() != nil:
		return m.GetDocumentMessage().GetContextInfo()
	case m.GetStickerMessage() != nil:
		return m.GetStickerMessage().GetContextInfo()
	}
	return nil
}

// objetivoDe devuelve las menciones reales del mensaje y el objetivo: la primera mención o, si no hay,
// el autor del mensaje citado. Los IDs van sin dispositivo.
func objetivoDe(m *waE2E.Message) (menciones []string, objetivo string) {
	ci := contextoMensaje(m)
	for _, j := range ci.GetMentionedJID() {
		if jid, err := types.ParseJID(j); err == nil {
			menciones = append(menciones, jid.ToNonAD().String())
		}
	}
	if len(menciones) > 0 {
		return menciones, menciones[0]
	}
	if p := ci.GetParticipant(); p != "" {
		if jid, err := types.ParseJID(p); err == nil {
			return nil, jid.ToNonAD().String()
		}
	}
	return nil, ""
}

// reMencionTexto es "@{n}" en las plantillas de los comandos propios.
var reMencionTexto = regexp.MustCompile(`@\{(\d+)\}`)

// sustituirMenciones cambia "@{n}" por "@<numero>" y devuelve los JID de mención.
func sustituirMenciones(texto string, menciones []string) string {
	return reMencionTexto.ReplaceAllStringFunc(texto, func(m string) string {
		n := 0
		for _, c := range m[2 : len(m)-1] {
			n = n*10 + int(c-'0')
		}
		if n < 1 || n > len(menciones) {
			return ""
		}
		return "@" + numeroDeJID(menciones[n-1])
	})
}

// numeroDeJID devuelve la parte de usuario de un JID ("5491...@s.whatsapp.net" -> "5491...").
func numeroDeJID(j string) string {
	if jid, err := types.ParseJID(j); err == nil {
		return jid.User
	}
	if i := strings.IndexByte(j, '@'); i >= 0 {
		return j[:i]
	}
	return j
}

// ejecutarExtras atiende un mensaje que no es comando fijo: primero comandos de juegos (con prefijo) y
// después comandos propios (con o sin prefijo). Con el bot en pausa no responde nada.
func (b *Bot) ejecutarExtras(e *events.Message, contenido *waE2E.Message, texto string, prefijos []string) {
	if b.Pausado() || b.esDeBot(e) {
		return
	}
	sin, conPrefijo := quitarPrefijo(texto, prefijos)
	if conPrefijo && b.juegos != nil {
		if b.ejecutarJuego(e, contenido, sin) {
			return
		}
	}
	if b.propios != nil {
		b.ejecutarPropio(e, contenido, texto, sin, conPrefijo)
	}
}

// JuegoEncendido dice si el comando de juegos con ese id está encendido, teniendo en cuenta los
// interruptores maestros. Lo usa GET /juegos.
func (b *Bot) JuegoEncendido(id string) bool {
	info, ok := buscarJuego(id)
	return ok && b.juegoEncendido(info)
}

// PalabrasReservadas son los disparos que los comandos propios no pueden usar: los de los comandos
// fijos (con sus alias), los ids y alias de juegos (salvo las interacciones con GIF) y los ids de la
// tabla de comandos.
func PalabrasReservadas() []string {
	out := []string{"s", "sticker", "stiker", "stickers", "sa", "stickeraudio", "sticker-audio", "con-sonido",
		"a", "mp3", "z", "zz", "canal", "imagen", "toimg", "toimage", "circular", "círculo", "circulo", "ptv", "buscar", "play", "musica", "música",
		"yt-m", "youtube-m", "ytm", "yt", "youtube", "ins", "insta", "instagram", "ig", "tiktok", "tt", "descargar",
		"bot", "boton", "botoff", "mica", "on", "off", "ayuda", "help", "menu", "comandos", "nota", "alarmas"}
	for _, c := range ListaComandos {
		out = append(out, c.ID)
	}
	for _, i := range juegos.Lista() {
		// Las interacciones con GIF (abrazar, besar...) no se reservan: un comando propio de tipo
		// "accion" con ese disparo es el GIF que se usa para esa interacción. Juegos atiende primero.
		if _, _, esGif := juegos.GifDeInteraccion(i.ID); esGif {
			continue
		}
		out = append(out, i.ID)
		out = append(out, i.Alias...)
	}
	return out
}

// Comprobación en compilación: wa.Cliente cumple las interfaces opcionales (si no, los comandos
// propios, de juegos y de grupo quedarían sin función en silencio).
var (
	_ enviadorMedios         = (*wa.Cliente)(nil)
	_ enviadorGrupos         = (*wa.Cliente)(nil)
	_ enviadorAdministracion = (*wa.Cliente)(nil)
	_ detectorEnviados       = (*wa.Cliente)(nil)
	_ Reaccionador           = (*wa.Cliente)(nil)
)
