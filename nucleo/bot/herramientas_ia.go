// Herramientas de la IA en el bot: /mica (y /<asistente>) puede pedir crear una nota, buscar música, hacer un
// sticker o bajar un enlace. El bot decide quién puede pedir cada una y las ejecuta con los mismos comandos que
// usan /nota, /buscar, /s e /ins; no hay lógica duplicada.
package bot

import (
	"log"
	"regexp"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ia"
)

// Textos de las herramientas de la IA.
const (
	textoHerramientaDueno      = "Eso solo lo puede hacer el dueño."
	textoHerramientaDuenoAdmin = "Eso solo lo puede hacer el dueño o un administrador."
	textoHerramientaApagada    = "Eso no está disponible ahora."
	textoStickerSinMedio       = "Respondé a una imagen o video para hacer el sticker."
	textoDescargaSinEnlace     = "No encontré ese enlace en tu mensaje."
)

// herramientasOrden son las herramientas en el orden en que se ofrecen a la IA.
var herramientasOrden = []string{ia.HerramientaCrearNota, ia.HerramientaMusica, ia.HerramientaSticker, ia.HerramientaDescargar,
	ia.HerramientaRecordatorio}

// razonHerramienta dice por qué no se puede usar la herramienta con este mensaje. Vacío si se puede.
// crear_nota: solo el dueño, con Mis notas encendido. musica y sticker: cualquiera, con su comando encendido.
// descargar: el dueño o un administrador, con /ins encendido.
func (b *Bot) razonHerramienta(e *events.Message, herramienta string) string {
	switch herramienta {
	case ia.HerramientaCrearNota:
		if !b.esDueno(e) {
			return textoHerramientaDueno
		}
		if !b.notasActivas() {
			return textoHerramientaApagada
		}
	case ia.HerramientaMusica:
		if !b.comandoEncendido(idComando("buscar")) || b.descargas() == nil {
			return textoHerramientaApagada
		}
	case ia.HerramientaSticker:
		if !b.comandoEncendido(idComando("s")) {
			return textoHerramientaApagada
		}
	case ia.HerramientaDescargar:
		if !b.puedeAdministrar(e) {
			return textoHerramientaDuenoAdmin
		}
		if !b.comandoEncendido(idComando("enlace")) || b.descargas() == nil {
			return textoHerramientaApagada
		}
	case ia.HerramientaRecordatorio:
		if !b.puedeAdministrar(e) {
			return textoRecordarSoloAdmin
		}
		if !b.recordatoriosActivos() {
			return textoHerramientaApagada
		}
	default:
		return textoHerramientaApagada
	}
	return ""
}

// herramientasPara arma la lista de herramientas que se le ofrecen a la IA para este mensaje: solo las que quien
// escribe puede usar ahora.
func (b *Bot) herramientasPara(e *events.Message) []string {
	var out []string
	for _, h := range herramientasOrden {
		if b.razonHerramienta(e, h) == "" {
			out = append(out, h)
		}
	}
	return out
}

// ejecutarAccion hace lo que pidió la IA. Vuelve a validar el permiso (la IA solo recibe las herramientas
// permitidas, pero el bot no depende de eso) y, en descargar, que el enlace esté literal en el mensaje o en el
// citado. Devuelve el resultado para el registro.
func (b *Bot) ejecutarAccion(e *events.Message, contenido *waE2E.Message, acc ia.Accion, rx *reaccion) string {
	if razon := b.razonHerramienta(e, acc.Herramienta); razon != "" {
		b.responder(e, razon)
		return "sin_permiso"
	}
	log.Printf("[bot] mica: herramienta %s", acc.Herramienta)
	switch acc.Herramienta {
	case ia.HerramientaCrearNota:
		cuerpo := strings.TrimSpace(acc.Args["texto"])
		if cuerpo == "" {
			b.responder(e, textoNotaVacia)
			return "uso"
		}
		// Siempre personal: no se interpreta «publica» dentro del texto que dictó la IA.
		return b.guardarNota(e, tipoNotaPersonal, cuerpo)
	case ia.HerramientaMusica:
		res, _ := b.comandoDescarga(e, idComando("buscar"), acc.Args["busqueda"], rx)
		return res
	case ia.HerramientaSticker:
		if _, hay := buscarMedio(contenido, e.Info.ID); !hay {
			b.responder(e, textoStickerSinMedio)
			return "uso"
		}
		return b.comandoSticker(e, contenido, "", false, rx)
	case ia.HerramientaDescargar:
		enlace := acc.Args["url"]
		if !estaEnMensaje(enlace, textoDe(contenido), textoDe(citadoDe(contenido))) {
			b.responder(e, textoDescargaSinEnlace)
			return "uso"
		}
		res, _ := b.comandoDescarga(e, "enlace", enlace, rx)
		return res
	case ia.HerramientaRecordatorio:
		return b.crearRecordatorio(e, strings.TrimSpace(acc.Args["cuando"]+" "+acc.Args["texto"]))
	}
	return "uso"
}

// estaEnMensaje dice si el enlace está literal en alguno de los textos, comparando con los espacios normalizados.
// Un enlace inventado, o que no sea una URL http o https completa, no pasa.
func estaEnMensaje(enlace string, textos ...string) bool {
	u := strings.Join(strings.Fields(enlace), " ")
	if u == "" || reEnlace.FindString(u) != u {
		return false
	}
	for _, t := range textos {
		if strings.Contains(strings.Join(strings.Fields(t), " "), u) {
			return true
		}
	}
	return false
}

// rePedirDescarga y rePedirSticker reconocen pedidos claros en español (con o sin tildes y faltas comunes).
var (
	rePedirDescarga = regexp.MustCompile(`(?i)\b(baj[aáe]|bajame|bajalo|bajarlo|bajar|descarg\w*|guard[aá]me|guardalo)\b`)
	rePedirSticker  = regexp.MustCompile(`(?i)\b(sticker|stiker|estiker|stikers|stickers|figurita)\b`)
)

// intencionDirecta reconoce pedidos que no necesitan a la IA: bajar un enlace que está en el mensaje (o en el
// citado) o hacer un sticker de la imagen/video del mensaje o del citado. Devuelve nil si no es un pedido claro
// o si quien escribe no puede usar esa herramienta (en ese caso decide la IA, que solo recibe las permitidas).
func (b *Bot) intencionDirecta(e *events.Message, pregunta string) *ia.Accion {
	contenido := events.UnwrapMessage(e.RawMessage)
	if rePedirDescarga.MatchString(pregunta) && b.razonHerramienta(e, ia.HerramientaDescargar) == "" {
		enlace := reEnlace.FindString(pregunta)
		if enlace == "" {
			enlace = reEnlace.FindString(textoDe(citadoDe(contenido)))
		}
		if enlace != "" {
			return &ia.Accion{Herramienta: ia.HerramientaDescargar, Args: map[string]string{"url": enlace}}
		}
	}
	if acc := b.intencionRecordatorio(e, pregunta); acc != nil {
		return acc
	}
	if rePedirSticker.MatchString(pregunta) && b.razonHerramienta(e, ia.HerramientaSticker) == "" {
		if _, hay := buscarMedio(contenido, e.Info.ID); hay {
			return &ia.Accion{Herramienta: ia.HerramientaSticker, Args: map[string]string{}}
		}
	}
	return nil
}
