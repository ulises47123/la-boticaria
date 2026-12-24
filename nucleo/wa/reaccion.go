package wa

import (
	"context"

	"go.mau.fi/whatsmeow/types"
)

// Clave identifica un mensaje al que se reacciona: el chat, quien lo mandó (para un mensaje propio,
// la cuenta vinculada) y el id del mensaje.
type Clave struct {
	Chat      types.JID
	Remitente types.JID
	ID        string
}

// Reaccionar pone (o reemplaza) la reacción del mensaje clave con el emoji dado. Con emoji vacío
// quita la reacción. WhatsApp reemplaza la reacción anterior del mismo mensaje.
// Usa BuildReaction (whatsmeow send.go:551), que arma el ReactionMessage con la clave del mensaje.
func (c *Cliente) Reaccionar(ctx context.Context, clave Clave, emoji string) error {
	msg := c.wm().BuildReaction(clave.Chat, clave.Remitente, types.MessageID(clave.ID), emoji)
	_, err := c.wm().SendMessage(ctx, clave.Chat, msg)
	return err
}
