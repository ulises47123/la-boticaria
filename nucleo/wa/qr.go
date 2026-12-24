package wa

import (
	"context"
	"errors"
	"fmt"
	"log"

	"go.mau.fi/whatsmeow"
)

// evento "success" de GetQRChannel: el teléfono escaneó y la vinculación salió bien.
const qrExito = "success"

// VincularConQR inicia la vinculación por QR. Debe llamarse con el cliente desconectado
// (GetQRChannel exige que todavía no se haya conectado). El código vigente se obtiene
// con QR(); cada renovación reemplaza el anterior. El vínculo termina con el escaneo
// (success) o con un timeout/error de WhatsApp, que limpian el estado.
func (c *Cliente) VincularConQR() error {
	c.renovarSiBorrado()
	if c.wm().IsLoggedIn() {
		return errors.New("ya hay una cuenta vinculada")
	}
	c.qrMu.Lock()
	if c.qrActivo {
		c.qrMu.Unlock()
		return errors.New("ya hay un vínculo por QR en curso")
	}
	c.qrActivo = true
	c.qrCodigo = ""
	c.qrRenovaciones = 0
	c.qrMu.Unlock()

	if c.wm().IsConnected() {
		c.wm().Disconnect()
	}
	// El canal vive hasta el final del vínculo; no usa el contexto de la petición HTTP.
	canal, err := c.wm().GetQRChannel(context.Background())
	if err != nil {
		c.finQR()
		return fmt.Errorf("canal QR: %w", err)
	}
	go c.leerQR(canal)

	// No usar aquí un contexto con timeout ni con cancelar(): whatsmeow usa el contexto de
	// ConnectContext como vida de la conexión (bucle de nodos, keepalive, reconexión). Si se
	// cancela al volver de esta función, el stream de vinculación deja de procesarse y el QR
	// nunca llega. La conexión se cierra con Desconectar.
	if err := c.wm().ConnectContext(context.Background()); err != nil {
		c.wm().Disconnect()
		c.finQR()
		return fmt.Errorf("conectar: %w", err)
	}
	return nil
}

// QR devuelve el texto del código QR vigente. ok es false si no hay vínculo por QR en curso.
func (c *Cliente) QR() (codigo string, ok bool) {
	c.qrMu.Lock()
	defer c.qrMu.Unlock()
	return c.qrCodigo, c.qrActivo && c.qrCodigo != ""
}

// RenovacionesQR cuenta cuántos códigos QR nuevos llegaron en el vínculo actual.
func (c *Cliente) RenovacionesQR() int {
	c.qrMu.Lock()
	defer c.qrMu.Unlock()
	return c.qrRenovaciones
}

// enQR indica si hay un vínculo por QR en curso.
func (c *Cliente) enQR() bool {
	c.qrMu.Lock()
	defer c.qrMu.Unlock()
	return c.qrActivo
}

// finQR borra el estado del QR. Es seguro llamarla varias veces.
func (c *Cliente) finQR() {
	c.qrMu.Lock()
	defer c.qrMu.Unlock()
	c.qrActivo = false
	c.qrCodigo = ""
}

// leerQR consume el canal de whatsmeow hasta que se cierra.
func (c *Cliente) leerQR(canal <-chan whatsmeow.QRChannelItem) {
	defer c.finQR()
	for item := range canal {
		switch item.Event {
		case whatsmeow.QRChannelEventCode:
			c.qrMu.Lock()
			c.qrCodigo = item.Code
			c.qrRenovaciones++
			n := c.qrRenovaciones
			c.qrMu.Unlock()
			log.Printf("[WA] código QR nuevo (renovación %d)", n)
		case qrExito:
			log.Println("[WA] vinculación por QR exitosa")
		default:
			// timeout o error de WhatsApp: el canal se cierra enseguida.
			log.Printf("[WA] vínculo QR terminó: %s (%v)", item.Event, item.Error)
		}
	}
	c.finQR()
}
