package bot

import (
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/propios"
)

// ManejarCambioGrupo recibe los cambios de participantes de un grupo (alguien entra o sale). Dispara las
// bienvenidas y despedidas de los comandos propios. Respeta el modo "responder", el chat permitido y la
// pausa. Sin reacciones. Se registra con wa.Cliente.AlCambiarGrupo.
func (b *Bot) ManejarCambioGrupo(e *events.GroupInfo) {
	if e == nil || e.JID.IsEmpty() {
		return
	}
	// Cambió quién está o quién es admin: la info guardada ya no sirve para decidir permisos.
	if len(e.Join)+len(e.Leave)+len(e.Promote)+len(e.Demote) > 0 {
		b.olvidarGrupo(e.JID)
	}
	if b.propios == nil {
		return
	}
	if !b.chatPermitido(types.MessageInfo{Chat: e.JID, IsGroup: true}) || b.Pausado() {
		return
	}
	propias := b.envio.Identidades()
	esBot := func(j types.JID) bool {
		for _, y := range propias {
			if y.User != "" && y.ToNonAD().String() == j.ToNonAD().String() {
				return true
			}
		}
		return false
	}
	b.trabajos.Add(1)
	go func() {
		defer b.trabajos.Done()
		for _, j := range e.Join {
			if !esBot(j) {
				b.ejecutarPropioEvento(e.JID, j, propios.EventoEntrar)
			}
		}
		for _, j := range e.Leave {
			if !esBot(j) {
				b.ejecutarPropioEvento(e.JID, j, propios.EventoSalir)
			}
		}
	}()
}
