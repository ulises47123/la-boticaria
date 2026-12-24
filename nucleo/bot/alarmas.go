// Alarma desde WhatsApp: .alarma <cuándo> [nombre] la pone, .alarmas lista y .alarma borrar <n> la quita. Solo
// el dueño, porque suena en su celular. A diferencia de .recordar no manda ningún mensaje: hace sonar la app.
package bot

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/alarmas"
	"laboticaria/nucleo/recordatorios"
)

const (
	textoAlarmaSoloDueno = "La alarma suena en el celular del bot: solo la puede poner el dueño."
	textoAlarmasNo       = "Las alarmas no están disponibles."
	textoSinAlarmas      = "No hay alarmas puestas."
	textoAlarmaNumero    = "Escribí el número de la alarma, el que sale en .alarmas. Ejemplo: .alarma borrar 1"
)

// Alarmas es lo que el bot necesita del paquete alarmas (lo cumple *alarmas.Servicio).
type Alarmas interface {
	Crear(entrada string) (alarmas.Alarma, error)
	Listar() []alarmas.Alarma
	Borrar(id string) (alarmas.Alarma, error)
}

var reBorrarAlarma = regexp.MustCompile(`(?i)^(?:borrar|quitar|cancelar)(?:\s+(.*))?$`)

// comandoAlarma implementa .alarma y .alarmas (resto = "lista").
func (b *Bot) comandoAlarma(e *events.Message, resto string) string {
	if !b.esDueno(e) {
		b.responder(e, textoAlarmaSoloDueno)
		return "sin_permiso"
	}
	if b.alarmas == nil {
		b.responder(e, textoAlarmasNo)
		return "apagado"
	}
	ahora := b.reloj().Local()
	if strings.EqualFold(resto, "lista") {
		lista := b.alarmas.Listar()
		if len(lista) == 0 {
			b.responder(e, textoSinAlarmas)
			return "ok"
		}
		var sb strings.Builder
		sb.WriteString("*Alarmas puestas:*")
		for i, a := range lista {
			fmt.Fprintf(&sb, "\n%d. %s: %s", i+1, recordatorios.CuandoTexto(a.Vence().Local(), ahora), a.Texto)
		}
		b.responder(e, sb.String())
		return "ok"
	}
	if m := reBorrarAlarma.FindStringSubmatch(resto); m != nil {
		n, err := strconv.Atoi(strings.TrimSpace(m[1]))
		lista := b.alarmas.Listar()
		if err != nil || n < 1 || n > len(lista) {
			b.responder(e, textoAlarmaNumero)
			return "uso"
		}
		a, err := b.alarmas.Borrar(lista[n-1].ID)
		if err != nil {
			b.responder(e, err.Error())
			return "error_usuario"
		}
		b.responder(e, "Alarma borrada: "+a.Texto+".")
		return "ok"
	}
	a, err := b.alarmas.Crear(resto)
	if err != nil {
		b.responder(e, err.Error())
		return "error_usuario"
	}
	b.responder(e, "⏰ Alarma puesta "+recordatorios.CuandoTexto(a.Vence().Local(), ahora)+": "+a.Texto+".")
	return "ok"
}
