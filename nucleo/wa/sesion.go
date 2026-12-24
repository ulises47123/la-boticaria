package wa

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// plazoCerrarSesion limita la petición de desvinculación a WhatsApp.
const plazoCerrarSesion = 30 * time.Second

// CerrarSesion desvincula la cuenta en WhatsApp (Logout: el teléfono deja de mostrar el
// dispositivo) y borra la sesión local. Después el cliente queda desconectado y listo para
// vincular de nuevo. Si WhatsApp no confirma la baja, no borra nada y devuelve el error.
func (c *Cliente) CerrarSesion() error {
	if c.wm().Store.ID == nil {
		return errors.New("no hay una cuenta vinculada")
	}
	c.finQR()
	if !c.wm().IsConnected() {
		// Logout necesita la conexión para pedir la baja.
		if err := c.wm().ConnectContext(context.Background()); err != nil {
			return fmt.Errorf("conectar para desvincular: %w", err)
		}
	}
	ctx, cancelar := context.WithTimeout(context.Background(), plazoCerrarSesion)
	defer cancelar()
	if err := c.wm().Logout(ctx); err != nil {
		return fmt.Errorf("WhatsApp no confirmó la desvinculación: %w", err)
	}
	c.wm().Disconnect()
	c.codigoPendiente.Store(false)
	c.finQR()
	// El dispositivo quedó borrado: se prepara uno nuevo para poder vincular otra vez.
	c.renovarSiBorrado()
	return nil
}

// Cuenta devuelve el nombre de la cuenta vinculada o, si no tiene, su número. Vacío si no hay
// ninguna cuenta vinculada.
func (c *Cliente) Cuenta() string {
	if c.wm().Store.ID == nil {
		return ""
	}
	if nombre := c.wm().Store.PushName; nombre != "" {
		return nombre
	}
	return c.wm().Store.ID.ToNonAD().User
}

// Vinculada dice si hay una cuenta guardada en la sesión (aunque no esté conectada ahora).
func (c *Cliente) Vinculada() bool {
	return c.wm().Store.ID != nil
}
