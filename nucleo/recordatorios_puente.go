// Puente entre el paquete recordatorios y WhatsApp: el planificador manda por la interfaz Enviador y acá se
// traduce a las llamadas del cliente de wa.
package main

import (
	"context"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/recordatorios"
	"laboticaria/nucleo/wa"
)

// puenteEnvioRecordatorios cumple recordatorios.Enviador sobre el cliente de WhatsApp.
type puenteEnvioRecordatorios struct{ c *wa.Cliente }

// Conectado dice si WhatsApp está conectado y listo para enviar.
func (p puenteEnvioRecordatorios) Conectado() bool {
	return p.c.Estado() == wa.Conectado
}

// Enviar manda el texto al chat. Con menciones, son menciones reales (el texto trae «@numero»).
func (p puenteEnvioRecordatorios) Enviar(ctx context.Context, chat, texto string, menciones []string) error {
	if !p.Conectado() {
		return recordatorios.ErrSinConexion
	}
	jid, err := types.ParseJID(chat)
	if err != nil {
		return err
	}
	if len(menciones) > 0 {
		_, err = p.c.EnviarTextoMencion(ctx, jid, texto, menciones, nil)
	} else {
		_, err = p.c.EnviarTexto(ctx, jid, texto, nil)
	}
	return err
}
