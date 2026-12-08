package bot

import (
	"context"
	"log"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/wa"
)

const (
	// umbralReaccion: un pedido que sigue en curso pasado este tiempo pone la reacción de espera.
	umbralReaccion = 1500 * time.Millisecond
	// plazoReaccion limita cada envío de reacción; si falla, se ignora.
	plazoReaccion = 10 * time.Second
)

// Reaccionador es lo que el bot necesita para reaccionar a un mensaje. wa.Cliente lo cumple.
// Es opcional: si el enviador no lo cumple (dobles de test), los pedidos no reaccionan.
type Reaccionador interface {
	Reaccionar(ctx context.Context, clave wa.Clave, emoji string) error
}

type faseReaccion int

const (
	reaccionNada faseReaccion = iota
	reaccionEspera
	reaccionEnviando
	reaccionFin
)

// reaccion es el estado de reacción de un pedido. Hay una sola reacción visible a la vez: cada
// envío reemplaza al anterior. Todo cambio de fase se hace con mu tomado, así el temporizador
// (⏳) y el final (✅ o ❌) no se pisan: si el final gana, el temporizador ya no hace nada.
// Un *reaccion nil no hace nada, así los comandos no necesitan comprobarlo.
type reaccion struct {
	mu           sync.Mutex
	envio        Reaccionador
	clave        wa.Clave
	emojis       Reacciones
	fase         faseReaccion
	temporizador *time.Timer
}

// iniciarReaccion empieza a seguir el pedido del mensaje e. Devuelve nil si las reacciones están
// apagadas, si el enviador no reacciona o si el umbral es negativo.
func (b *Bot) iniciarReaccion(e *events.Message) *reaccion {
	return b.iniciarReaccionCon(e, true)
}

// iniciarReaccionCon es iniciarReaccion; con conEspera=false no pone ⏳ (solo ✅ o ❌ al final).
func (b *Bot) iniciarReaccionCon(e *events.Message, conEspera bool) *reaccion {
	b.mu.Lock()
	emojis := b.cfg.Reacciones
	umbral := b.umbral
	b.mu.Unlock()
	envio, ok := b.envio.(Reaccionador)
	if !emojis.Activas || !ok || umbral < 0 {
		return nil
	}
	r := &reaccion{envio: envio, clave: claveDe(e), emojis: emojis}
	if !conEspera {
		return r
	}
	r.mu.Lock()
	r.temporizador = time.AfterFunc(umbral, r.pasarUmbral)
	r.mu.Unlock()
	return r
}

// pasarUmbral es el temporizador: si el pedido sigue sin terminar, pone ⏳.
func (r *reaccion) pasarUmbral() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.temporizador = nil
	if r.fase != reaccionNada {
		return
	}
	r.fase = reaccionEspera
	r.enviar(r.emojis.Espera)
}

// enviando cambia ⏳ por 📤 cuando empieza a mandarse el resultado de una tarea larga. Si el
// pedido todavía no mostró ⏳ (fue rápido), no hace nada.
func (r *reaccion) enviando() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fase != reaccionEspera {
		return
	}
	r.fase = reaccionEnviando
	r.enviar(r.emojis.Enviando)
}

// terminar deja el estado final: ✅ si salió bien, ❌ si falló. Cancela el temporizador.
func (r *reaccion) terminar(ok bool) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fase == reaccionFin {
		return
	}
	if r.temporizador != nil {
		r.temporizador.Stop()
		r.temporizador = nil
	}
	r.fase = reaccionFin
	emoji := r.emojis.Listo
	if !ok {
		emoji = r.emojis.Error
	}
	r.enviar(emoji)
}

// enviar manda la reacción. Debe llamarse con mu tomado (así los envíos salen en orden).
func (r *reaccion) enviar(emoji string) {
	ctx, cancelar := context.WithTimeout(context.Background(), plazoReaccion)
	defer cancelar()
	if err := r.envio.Reaccionar(ctx, r.clave, emoji); err != nil {
		log.Printf("[bot] no pude reaccionar: %v", err)
	}
}

// claveDe identifica el mensaje del pedido para reaccionar a él.
func claveDe(e *events.Message) wa.Clave {
	remitente := e.Info.Sender
	if remitente.IsEmpty() {
		remitente = e.Info.Chat
	}
	return wa.Clave{Chat: e.Info.Chat, Remitente: remitente, ID: e.Info.ID}
}
