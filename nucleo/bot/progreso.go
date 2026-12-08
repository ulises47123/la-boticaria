package bot

import (
	"context"
	"log"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/wa"
)

// intervaloEdicion es el mínimo entre dos ediciones del mensaje de progreso.
const intervaloEdicion = 3 * time.Second

// progreso es el mensaje de estado de un pedido: se envía una vez y después se edita.
// Las ediciones se espacian (como mucho una cada cadaEdicion): si llegan varias seguidas,
// queda la última, que sale cuando vence el intervalo. Si una edición falla, se ignora.
type progreso struct {
	envio       Enviador
	chat        types.JID
	cita        *wa.Cita
	reloj       func() time.Time
	cadaEdicion time.Duration

	mu           sync.Mutex
	id           string // id del mensaje de progreso; vacío si no se pudo enviar
	mostrado     string
	ultima       time.Time
	pendiente    string
	hayPendiente bool
	temporizador *time.Timer
	cerrado      bool
	// alEnviar se llama (fuera del cerrojo) cuando el progreso pasa a "Enviando…".
	alEnviar func()
}

// nuevoProgreso crea el progreso de un pedido. No envía nada hasta iniciar().
func nuevoProgreso(envio Enviador, chat types.JID, cita *wa.Cita, reloj func() time.Time, cadaEdicion time.Duration) *progreso {
	return &progreso{envio: envio, chat: chat, cita: cita, reloj: reloj, cadaEdicion: cadaEdicion}
}

// iniciar envía el mensaje de progreso. Si falla, el progreso queda desactivado (no edita nada).
func (p *progreso) iniciar(texto string) {
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
	defer cancelar()
	id, err := p.envio.EnviarTexto(ctx, p.chat, texto, p.cita)
	if err != nil {
		log.Printf("[bot] no pude mostrar el progreso: %v", err)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.id = id
	p.mostrado = texto
	p.ultima = p.reloj()
}

// actualizar muestra un nuevo texto de progreso, respetando el intervalo entre ediciones.
func (p *progreso) actualizar(texto string) {
	if texto == textoEnviando && p.alEnviar != nil {
		p.alEnviar()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cerrado || p.id == "" {
		return
	}
	p.pendiente, p.hayPendiente = texto, true
	espera := p.cadaEdicion - p.reloj().Sub(p.ultima)
	if espera <= 0 {
		p.editarLocked()
		return
	}
	if p.temporizador == nil {
		p.temporizador = time.AfterFunc(espera, p.vencer)
	}
}

// vencer es el temporizador: aplica el último texto pendiente.
func (p *progreso) vencer() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.temporizador = nil
	if !p.cerrado && p.hayPendiente {
		p.editarLocked()
	}
}

// cerrar deja el estado final (✅ o ❌). Cancela lo pendiente y edita sin esperar el intervalo.
func (p *progreso) cerrar(texto string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cerrado {
		return
	}
	if p.temporizador != nil {
		p.temporizador.Stop()
		p.temporizador = nil
	}
	p.pendiente, p.hayPendiente = texto, true
	if p.id != "" {
		p.editarLocked()
	}
	p.cerrado = true
}

// editarLocked edita el mensaje con el texto pendiente. Debe llamarse con p.mu tomado.
func (p *progreso) editarLocked() {
	texto := p.pendiente
	p.hayPendiente = false
	if texto == p.mostrado {
		return
	}
	p.mostrado = texto
	p.ultima = p.reloj()
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
	defer cancelar()
	if err := p.envio.EditarTexto(ctx, p.chat, p.id, texto); err != nil {
		// Si la edición falla no se insiste: el resto del pedido sigue sin el progreso.
		log.Printf("[bot] no pude editar el progreso: %v", err)
		p.id = ""
	}
}

// avance traduce los avisos de descargas.Descargador al texto de progreso.
func (p *progreso) avance(etapa descargas.Etapa, porcentaje int) {
	switch etapa {
	case descargas.EtapaBuscando:
		p.actualizar(textoBuscando)
	case descargas.EtapaDescargando:
		p.actualizar(textoDescargando(porcentaje))
	case descargas.EtapaConvirtiendo:
		p.actualizar(textoConvirtiendo)
	}
}
