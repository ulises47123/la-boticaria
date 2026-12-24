package bot

import (
	"context"
	"log"
	"time"
)

// Etapas de espera de una conversión: si a los 10 s no terminó se le da x4 (40 s), después
// 1 minuto y después 3 minutos. Si sigue, se cancela (4 min 50 s en total) y pasa el siguiente.
// El reloj arranca cuando le toca el turno: la espera en la fila no cuenta.
var etapasPorDefecto = []time.Duration{10 * time.Second, 40 * time.Second, time.Minute, 3 * time.Minute}

// graciaCancelacion es lo que se espera a que una conversión cancelada termine antes de
// soltar el turno igual.
const graciaCancelacion = 5 * time.Second

const textoDemoroMucho = "*Tu pedido demoró mucho y lo cancelé.*\n" +
	"Probá de nuevo con un archivo más corto o más liviano."

var errDemoro = ErrorUsuario{Texto: textoDemoroMucho}

// convertir espera el turno en la cola del tipo y corre la conversión con las etapas de
// espera. Devuelve errDemoro si hubo que cancelarla.
func convertir[T any](b *Bot, tipo string, f func(context.Context) (T, error)) (T, error) {
	liberar := b.cola(tipo)
	defer liberar()

	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	type resultado struct {
		valor T
		err   error
	}
	listo := make(chan resultado, 1)
	go func() {
		v, err := f(ctx)
		listo <- resultado{v, err}
	}()

	var llevaba time.Duration
	for i, etapa := range b.etapas {
		reloj := time.NewTimer(etapa)
		select {
		case r := <-listo:
			reloj.Stop()
			return r.valor, r.err
		case <-reloj.C:
			llevaba += etapa
			log.Printf("[bot] conversión de %s sin terminar tras %v (etapa %d de %d)", tipo, llevaba, i+1, len(b.etapas))
		}
	}

	cancelar()
	select {
	case <-listo:
	case <-time.After(graciaCancelacion):
		log.Printf("[bot] la conversión cancelada no terminó; suelto el turno igual")
	}
	var cero T
	return cero, errDemoro
}
