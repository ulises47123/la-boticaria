package bot

import (
	"context"
	"errors"
	"fmt"
	"log"

	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/descargas"
)

// Cuenta de X (CONTRATO-CUENTA-X.md). Los ajustes viven en config.json bajo "cuenta_x". La cuenta la usan
// el dueño y los administradores (quien = "admins") o todos (quien = "todos").

const (
	QuienAdmins = "admins"
	QuienTodos  = "todos"
)

// Textos fijos de la cuenta de X.
const (
	textoSensibleGrupo = "Ese contenido está marcado como sensible y en los grupos está desactivado."
	textoPideSesionX   = "Este link de X pide iniciar sesión. El dueño puede hacerlo en Ajustes > Cuenta de X."
	textoVencidaX      = "Se cerró la sesión de X. Volvé a iniciarla en Ajustes > Cuenta de X."
)

// CuentaX son los ajustes de la cuenta de X.
type CuentaX struct {
	// Quien usa la cuenta: QuienAdmins (dueño y administradores) o QuienTodos.
	Quien string `json:"quien"`
	// VxTwitter: plan sin sesión con vxTwitter (servicio de terceros) para los links de X.
	VxTwitter bool `json:"vxtwitter"`
	// SensibleGrupos: permitir mandar en grupos el contenido marcado como sensible.
	SensibleGrupos bool `json:"sensible_grupos"`
}

// CuentaXPorDefecto son los ajustes de la cuenta de X que usa el bot si el config.json no los trae.
func CuentaXPorDefecto() CuentaX {
	return CuentaX{Quien: QuienAdmins, VxTwitter: true, SensibleGrupos: false}
}

// CambioCuentaX es el cuerpo parcial de POST /cuenta-x/ajustes: los campos ausentes no cambian.
type CambioCuentaX struct {
	Quien          *string `json:"quien,omitempty"`
	VxTwitter      *bool   `json:"vxtwitter,omitempty"`
	SensibleGrupos *bool   `json:"sensible_grupos,omitempty"`
}

// validarQuien dice si el valor es uno de los dos admitidos.
func validarQuien(q string) error {
	if q != QuienAdmins && q != QuienTodos {
		return fmt.Errorf("quien debe ser %q o %q", QuienAdmins, QuienTodos)
	}
	return nil
}

// AjustesCuentaX devuelve los ajustes de la cuenta de X.
func (b *Bot) AjustesCuentaX() CuentaX {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cfg.CuentaX
}

// CambiarAjustesCuentaX aplica el cambio parcial y guarda la configuración. Si algo no es válido, no cambia nada.
func (b *Bot) CambiarAjustesCuentaX(c CambioCuentaX) (CuentaX, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	nuevo := b.cfg.CuentaX
	if c.Quien != nil {
		if err := validarQuien(*c.Quien); err != nil {
			return CuentaX{}, err
		}
		nuevo.Quien = *c.Quien
	}
	if c.VxTwitter != nil {
		nuevo.VxTwitter = *c.VxTwitter
	}
	if c.SensibleGrupos != nil {
		nuevo.SensibleGrupos = *c.SensibleGrupos
	}
	cfg := b.cfg
	cfg.CuentaX = nuevo
	if err := b.guardarLocked(cfg); err != nil {
		return CuentaX{}, fmt.Errorf("no se pudo guardar la configuración: %w", err)
	}
	return nuevo, nil
}

// validarCuentaX completa y revisa los ajustes de la cuenta de X de una configuración.
func validarCuentaX(c CuentaX) (CuentaX, error) {
	if c.Quien == "" {
		c.Quien = QuienAdmins
	}
	if err := validarQuien(c.Quien); err != nil {
		return CuentaX{}, err
	}
	return c, nil
}

// puedeCuentaX dice si la persona puede usar la cuenta de X: todos, o el dueño y los administradores.
func (b *Bot) puedeCuentaX(e *events.Message) bool {
	if b.AjustesCuentaX().Quien == QuienTodos {
		return true
	}
	return b.puedeAdministrar(e)
}

// contextoCuentaX prepara el contexto de una descarga de un enlace: usa la cuenta de X si la persona puede
// (ConCuentaX) y enciende o apaga el plan vxTwitter según los ajustes.
func (b *Bot) contextoCuentaX(ctx context.Context, e *events.Message) context.Context {
	if b.puedeCuentaX(e) {
		ctx = descargas.ConCuentaX(ctx)
	}
	return descargas.ConVxTwitter(ctx, b.AjustesCuentaX().VxTwitter)
}

// bloqueaSensible dice si el resultado no se manda: está marcado como sensible, es un grupo y los grupos
// tienen el contenido sensible apagado.
func (b *Bot) bloqueaSensible(e *events.Message, r *descargas.Resultado) bool {
	return r.Sensible && e.Info.IsGroup && !b.AjustesCuentaX().SensibleGrupos
}

// errorDescargaX cambia el error de un enlace de X que pidió sesión por el texto que explica cómo iniciarla.
// Los demás errores pasan tal cual.
func errorDescargaX(err error) error {
	var eu descargas.ErrorUsuario
	if errors.As(err, &eu) && eu.PideSesionX {
		return descargas.ErrorUsuario{Texto: textoPideSesionX, Detalle: eu.Detalle}
	}
	return err
}

// avisarSesionVencidaX manda el aviso de sesión vencida al chat «Yo» de la cuenta. Lo llama el bot una vez
// por vencimiento (descargas.VencioCuentaX).
func (b *Bot) avisarSesionVencidaX() {
	for _, yo := range b.envio.Identidades() {
		if yo.User == "" {
			continue
		}
		ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
		_, err := b.envio.EnviarTexto(ctx, yo.ToNonAD(), textoVencidaX, nil)
		cancelar()
		if err != nil {
			log.Printf("[bot] no pude avisar que venció la sesión de X: %v", err)
		}
		return
	}
}
