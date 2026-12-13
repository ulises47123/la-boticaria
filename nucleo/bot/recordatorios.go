// Recordatorios desde WhatsApp: .recordar crea uno (solo el dueño y los administradores), .recordatorios lista
// los del chat y .borrar <n> quita uno. La IA tiene la herramienta «recordatorio» con el mismo lector de fechas,
// y «recordame…» a Soledad se crea directo si el lector lo entiende. El envío lo hace el paquete recordatorios.
package bot

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/recordatorios"
)

// Textos de los recordatorios.
const (
	textoRecordarSoloAdmin = "Los recordatorios solo los puede crear el dueño o un administrador."
	textoRecordatoriosNo   = "Los recordatorios no están disponibles."
	textoSinRecordatorios  = "No hay recordatorios pendientes."
	textoBorrarUso         = "Escribí el número del recordatorio. Ejemplo: .borrar 2 (el número sale en .recordatorios)."
	textoBorrarNumero      = "No hay un recordatorio con ese número."
)

// Recordatorios es lo que el bot necesita del paquete recordatorios (lo cumple *recordatorios.Servicio).
// Puede ser nil: entonces los comandos responden que no están disponibles.
type Recordatorios interface {
	Crear(chat, creador, nombreCreador, entrada string) (recordatorios.Recordatorio, error)
	Listar(chat, quien string, dueno bool) []recordatorios.Recordatorio
	Borrar(id, quien string, dueno bool) (recordatorios.Recordatorio, error)
}

// rePedirRecordatorio reconoce «recordame…», «recordá…» y «acordame…» al principio del pedido a la IA.
var rePedirRecordatorio = regexp.MustCompile(`(?i)^\s*(recordame|recordá|recorda|acordame|acordá|acordate)(?:\s|$)`)

// recordatoriosActivos dice si hay servicio de recordatorios (abierto al arrancar).
func (b *Bot) recordatoriosActivos() bool {
	return b.recordatorios != nil
}

// claveChatRecordatorio es el chat tal como lo guarda el recordatorio (JID sin dispositivo).
func claveChatRecordatorio(e *events.Message) string {
	return e.Info.Chat.ToNonAD().String()
}

// claveCreador es quien pide el recordatorio (JID sin dispositivo).
func claveCreador(e *events.Message) string {
	return remitenteDe(e).ToNonAD().String()
}

// comandoRecordar implementa .recordar <cuándo> <qué>. Solo el dueño y los administradores pueden crear.
func (b *Bot) comandoRecordar(e *events.Message, entrada string) string {
	if !b.puedeAdministrar(e) {
		b.responder(e, textoRecordarSoloAdmin)
		return "sin_permiso"
	}
	if !b.recordatoriosActivos() {
		b.responder(e, textoRecordatoriosNo)
		return "apagado"
	}
	return b.crearRecordatorio(e, entrada)
}

// crearRecordatorio crea el recordatorio con el lector de fechas y confirma con día, fecha y hora. Lo usan
// .recordar, la herramienta de la IA y el atajo directo (los permisos los revisa quien llama).
func (b *Bot) crearRecordatorio(e *events.Message, entrada string) string {
	ahora := b.reloj()
	r, err := b.recordatorios.Crear(claveChatRecordatorio(e), claveCreador(e), e.Info.PushName, entrada)
	if err != nil {
		b.responder(e, err.Error())
		return "error_usuario"
	}
	b.responder(e, "Listo, te aviso "+recordatorios.CuandoTexto(r.Vence.Local(), ahora.Local())+": "+r.Texto+".")
	return "ok"
}

// comandoRecordatorios lista los pendientes que puede ver quien pregunta (el dueño ve los del chat).
func (b *Bot) comandoRecordatorios(e *events.Message) string {
	if !b.recordatoriosActivos() {
		b.responder(e, textoRecordatoriosNo)
		return "apagado"
	}
	lista := b.listaRecordatorios(e)
	if len(lista) == 0 {
		b.responder(e, textoSinRecordatorios)
		return "ok"
	}
	ahora := b.reloj().Local()
	var sb strings.Builder
	sb.WriteString("*Recordatorios pendientes:*")
	for i, r := range lista {
		sb.WriteString(fmt.Sprintf("\n%d. %s: %s", i+1, recordatorios.CuandoTexto(r.Vence.Local(), ahora), r.Texto))
	}
	b.responder(e, sb.String())
	return "ok"
}

// listaRecordatorios devuelve los pendientes que ve quien escribe, en el orden de .recordatorios (y de .borrar).
func (b *Bot) listaRecordatorios(e *events.Message) []recordatorios.Recordatorio {
	return b.recordatorios.Listar(claveChatRecordatorio(e), claveCreador(e), b.esDueno(e))
}

// comandoBorrar implementa .borrar <n>: quita el recordatorio n de la lista de .recordatorios de quien escribe.
// Solo el creador o el dueño pueden borrar.
func (b *Bot) comandoBorrar(e *events.Message, resto string) string {
	if !b.recordatoriosActivos() {
		b.responder(e, textoRecordatoriosNo)
		return "apagado"
	}
	n, err := strconv.Atoi(strings.TrimSpace(resto))
	if err != nil || n < 1 {
		b.responder(e, textoBorrarUso)
		return "uso"
	}
	lista := b.listaRecordatorios(e)
	if n > len(lista) {
		b.responder(e, textoBorrarNumero)
		return "uso"
	}
	r, err := b.recordatorios.Borrar(lista[n-1].ID, claveCreador(e), b.esDueno(e))
	if err != nil {
		b.responder(e, err.Error())
		return "error_usuario"
	}
	b.responder(e, "Borrado: "+r.Texto+".")
	return "ok"
}

// intencionRecordatorio reconoce «recordame el viernes a las 10 …» para crearlo sin IA, cuando el lector lo
// entiende entero. Si no lo entiende, decide la IA.
func (b *Bot) intencionRecordatorio(e *events.Message, pregunta string) *ia.Accion {
	if !rePedirRecordatorio.MatchString(pregunta) || b.razonHerramienta(e, ia.HerramientaRecordatorio) != "" {
		return nil
	}
	if _, err := recordatorios.Leer(pregunta, b.reloj()); err != nil {
		return nil
	}
	return &ia.Accion{Herramienta: ia.HerramientaRecordatorio, Args: map[string]string{"cuando": pregunta}}
}
