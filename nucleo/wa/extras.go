package wa

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// enviados recuerda los últimos ids de mensajes enviados. Su valor cero sirve.
type enviados struct {
	mu    sync.Mutex
	ids   map[string]bool
	orden []string
}

const maxEnviados = 2000

func (e *enviados) agregar(id string) {
	if id == "" {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.ids == nil {
		e.ids = map[string]bool{}
	}
	if e.ids[id] {
		return
	}
	e.ids[id] = true
	e.orden = append(e.orden, id)
	if len(e.orden) > maxEnviados {
		delete(e.ids, e.orden[0])
		e.orden = e.orden[1:]
	}
}

// EsEnviado dice si el mensaje con ese id lo mandó este cliente (desde que arrancó).
func (c *Cliente) EsEnviado(id string) bool {
	c.enviados.mu.Lock()
	defer c.enviados.mu.Unlock()
	return c.enviados.ids[id]
}

// AlCambiarGrupo fija la función que recibe los cambios de participantes de los grupos.
// Llamar antes de Conectar.
func (c *Cliente) AlCambiarGrupo(f func(*events.GroupInfo)) {
	c.alCambiarGrupo = f
}

// AlConectar fija la función que se llama cada vez que WhatsApp queda conectado (los recordatorios la usan para
// mandar lo que venció mientras no había conexión). Llamar antes de Conectar.
func (c *Cliente) AlConectar(f func()) {
	c.alConectar = f
}

// conMenciones devuelve el ContextInfo con las menciones (lo crea si hace falta).
func conMenciones(ci *waE2E.ContextInfo, menciones []string) *waE2E.ContextInfo {
	if len(menciones) == 0 {
		return ci
	}
	if ci == nil {
		ci = &waE2E.ContextInfo{}
	}
	ci.MentionedJID = append([]string(nil), menciones...)
	return ci
}

// EnviarTextoMencion manda texto con menciones reales: en el texto aparece "@numero" y en menciones
// van los JID (numero@s.whatsapp.net o @lid) que WhatsApp convierte en mención.
func (c *Cliente) EnviarTextoMencion(ctx context.Context, chat types.JID, texto string, menciones []string, cita *Cita) (string, error) {
	return c.enviar(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		ci = conMenciones(ci, menciones)
		if ci == nil {
			return &waE2E.Message{Conversation: ptr(texto)}
		}
		return &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: ptr(texto), ContextInfo: ci}}
	})
}

// EnviarImagenMencion es EnviarImagen con menciones en el pie.
func (c *Cliente) EnviarImagenMencion(ctx context.Context, chat types.JID, datos []byte, mimetype, pie string, menciones []string, cita *Cita) error {
	up, err := c.subir(ctx, datos, whatsmeow.MediaImage)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		im := &waE2E.ImageMessage{
			URL:           ptr(up.URL),
			DirectPath:    ptr(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    ptr(up.FileLength),
			Mimetype:      ptr(mimetype),
			ContextInfo:   conMenciones(ci, menciones),
		}
		if pie != "" {
			im.Caption = ptr(pie)
		}
		return &waE2E.Message{ImageMessage: im}
	})
}

// EnviarGif manda un MP4 mudo con gifPlayback: WhatsApp lo reproduce en bucle como GIF.
// pie es opcional (con menciones si las hay).
func (c *Cliente) EnviarGif(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, pie string, menciones []string, cita *Cita) error {
	up, err := c.subir(ctx, mp4, whatsmeow.MediaVideo)
	if err != nil {
		return err
	}
	return c.enviarSin(ctx, chat, cita, func(ci *waE2E.ContextInfo) *waE2E.Message {
		vm := &waE2E.VideoMessage{
			URL:           ptr(up.URL),
			DirectPath:    ptr(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    ptr(up.FileLength),
			Mimetype:      ptr(mimeMP4),
			Seconds:       ptr(u32NoNeg(segundos)),
			Width:         ptr(u32NoNeg(ancho)),
			Height:        ptr(u32NoNeg(alto)),
			GifPlayback:   ptr(true),
			JPEGThumbnail: miniatura,
			ContextInfo:   conMenciones(ci, menciones),
		}
		if pie != "" {
			vm.Caption = ptr(pie)
		}
		return &waE2E.Message{VideoMessage: vm}
	})
}

// InfoGrupo devuelve el nombre, los participantes y los administradores del grupo.
func (c *Cliente) InfoGrupo(ctx context.Context, grupo types.JID) (*types.GroupInfo, error) {
	return c.wm().GetGroupInfo(ctx, grupo)
}

// codigoDe convierte la respuesta de WhatsApp a un código: 0 (sin atributo de error) es "200".
func codigoDe(p []types.GroupParticipant, jid types.JID) (string, bool) {
	for _, x := range p {
		if x.JID.User == jid.User || (x.PhoneNumber.User != "" && x.PhoneNumber.User == jid.User) {
			if x.Error == 0 {
				return "200", true
			}
			return strconv.Itoa(x.Error), true
		}
	}
	if len(p) == 1 {
		if p[0].Error == 0 {
			return "200", true
		}
		return strconv.Itoa(p[0].Error), true
	}
	return "", false
}

// Expulsar saca a un participante del grupo (whatsmeow: UpdateGroupParticipants con ParticipantChangeRemove).
// Devuelve el código de WhatsApp: "200" si salió bien. Error = no hubo respuesta usable.
func (c *Cliente) Expulsar(ctx context.Context, grupo, usuario types.JID) (string, error) {
	p, err := c.wm().UpdateGroupParticipants(ctx, grupo, []types.JID{usuario}, whatsmeow.ParticipantChangeRemove)
	if err != nil {
		return "", err
	}
	codigo, ok := codigoDe(p, usuario)
	if !ok {
		return "", errors.New("WhatsApp no devolvió el resultado de la expulsión")
	}
	return codigo, nil
}

// CambiarAdmin da (true) o quita (false) el admin del grupo a un participante. Devuelve el código de WhatsApp.
func (c *Cliente) CambiarAdmin(ctx context.Context, grupo, usuario types.JID, admin bool) (string, error) {
	cambio := whatsmeow.ParticipantChangeDemote
	if admin {
		cambio = whatsmeow.ParticipantChangePromote
	}
	p, err := c.wm().UpdateGroupParticipants(ctx, grupo, []types.JID{usuario}, cambio)
	if err != nil {
		return "", err
	}
	codigo, ok := codigoDe(p, usuario)
	if !ok {
		return "", errors.New("WhatsApp no devolvió el resultado del cambio de admin")
	}
	return codigo, nil
}

// CerrarGrupo deja escribir solo a los admins (true) o a todos (false).
func (c *Cliente) CerrarGrupo(ctx context.Context, grupo types.JID, cerrado bool) error {
	return c.wm().SetGroupAnnounce(ctx, grupo, cerrado)
}

// EliminarMensaje borra un mensaje para todos. autor es quien lo escribió: si no es la cuenta vinculada,
// hace falta ser admin del grupo.
func (c *Cliente) EliminarMensaje(ctx context.Context, chat, autor types.JID, id string) error {
	_, err := c.wm().SendMessage(ctx, chat, c.wm().BuildRevoke(chat, autor, types.MessageID(id)))
	return err
}

// SolicitudesIngreso lista las personas que pidieron entrar al grupo (aprobación de miembros).
func (c *Cliente) SolicitudesIngreso(ctx context.Context, grupo types.JID) ([]types.GroupParticipantRequest, error) {
	return c.wm().GetGroupRequestParticipants(ctx, grupo)
}

// AprobarIngreso aprueba solicitudes pendientes. Devuelve el código de cada una (por número de usuario).
func (c *Cliente) AprobarIngreso(ctx context.Context, grupo types.JID, usuarios []types.JID) (map[string]string, error) {
	p, err := c.wm().UpdateGroupRequestParticipants(ctx, grupo, usuarios, whatsmeow.ParticipantChangeApprove)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, u := range usuarios {
		if codigo, ok := codigoDe(p, u); ok {
			out[u.User] = codigo
		}
	}
	return out, nil
}

// AgregarParticipante agrega un número al grupo (sin pedido previo). Devuelve el código de WhatsApp.
func (c *Cliente) AgregarParticipante(ctx context.Context, grupo, usuario types.JID) (string, error) {
	p, err := c.wm().UpdateGroupParticipants(ctx, grupo, []types.JID{usuario}, whatsmeow.ParticipantChangeAdd)
	if err != nil {
		return "", err
	}
	codigo, ok := codigoDe(p, usuario)
	if !ok {
		return "", errors.New("WhatsApp no devolvió el resultado de agregar")
	}
	return codigo, nil
}

// FotoPerfil baja la foto de perfil (imagen completa) de un usuario o grupo. Límite de 5 MB.
func (c *Cliente) FotoPerfil(ctx context.Context, jid types.JID) ([]byte, error) {
	info, err := c.wm().GetProfilePictureInfo(ctx, jid, &whatsmeow.GetProfilePictureParams{})
	if err != nil {
		return nil, err
	}
	if info == nil || info.URL == "" {
		return nil, errors.New("sin foto de perfil")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.URL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la foto respondió %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 5<<20))
}
