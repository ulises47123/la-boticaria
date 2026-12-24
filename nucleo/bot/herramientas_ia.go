// Herramientas de la IA en el bot: /mica (y /<asistente>) puede pedir crear una nota, buscar música, hacer un
// sticker (con o sin sonido), pasar un sticker a imagen o bajar un enlace. El bot decide quién puede pedir cada
// una y las ejecuta con los mismos comandos que usan /nota, /buscar, /s, /sa, /imagen e /ins; no hay lógica
// duplicada. La IA no ve los enlaces ni los archivos: recibe variables (ver variables.go).
package bot

import (
	"log"
	"regexp"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/medios"
)

// Textos de las herramientas de la IA.
const (
	textoHerramientaDueno      = "Eso solo lo puede hacer el dueño."
	textoHerramientaDuenoAdmin = "Eso solo lo puede hacer el dueño o un administrador."
	textoHerramientaApagada    = "Eso no está disponible ahora."
	textoStickerSinMedio       = "Respondé a una imagen o video para hacer el sticker."
	textoDescargaSinEnlace     = "No encontré ese enlace en tu mensaje."
	textoMusicaOpciones        = "Busco *%s*. Si no es esa, puede ser: %s."
)

// herramientasOrden son las herramientas en el orden en que se ofrecen a la IA.
var herramientasOrden = []string{ia.HerramientaCrearNota, ia.HerramientaMusica, ia.HerramientaSticker,
	ia.HerramientaStickerSonido, ia.HerramientaImagen, ia.HerramientaDescargar, ia.HerramientaRecordatorio}

// razonHerramienta dice por qué no se puede usar la herramienta con este mensaje. Vacío si se puede.
// crear_nota: solo el dueño, con Mis notas encendido. musica, stickers e imagen: cualquiera, con su comando
// encendido.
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
	case ia.HerramientaStickerSonido:
		if !b.comandoEncendido(idComando("sa")) {
			return textoHerramientaApagada
		}
	case ia.HerramientaImagen:
		if !b.comandoEncendido(idComando("imagen")) {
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
// permitidas, pero el bot no depende de eso) y los enlaces salen solo de las variables del mensaje o del citado.
// Devuelve el resultado para el registro.
func (b *Bot) ejecutarAccion(e *events.Message, contenido *waE2E.Message, v variables, acc ia.Accion, rx *reaccion) string {
	if razon := b.razonHerramienta(e, acc.Herramienta); razon != "" {
		b.responder(e, razon)
		return "sin_permiso"
	}
	log.Printf("[bot] mica: herramienta %s", acc.Herramienta)
	switch acc.Herramienta {
	case ia.HerramientaCrearNota:
		cuerpo := strings.TrimSpace(v.restaurar(acc.Args["texto"]))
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
		return b.stickerPedido(e, contenido, v, acc.Args["link"], false, rx)
	case ia.HerramientaStickerSonido:
		return b.stickerPedido(e, contenido, v, acc.Args["link"], true, rx)
	case ia.HerramientaImagen:
		return b.comandoImagen(e, contenido)
	case ia.HerramientaDescargar:
		enlace, ok := v.enlace(acc.Args["link"])
		if !ok {
			b.responder(e, textoDescargaSinEnlace)
			return "uso"
		}
		res, _ := b.comandoDescarga(e, "enlace", enlace, rx)
		return res
	case ia.HerramientaRecordatorio:
		return b.crearRecordatorio(e, strings.TrimSpace(v.restaurar(acc.Args["cuando"]+" "+acc.Args["texto"])))
	}
	return "uso"
}

// stickerPedido hace el sticker que pidió la IA: del enlace que nombró; si no nombró ninguno, del archivo del
// mensaje o del citado, y si no hay archivo, del único enlace que haya.
func (b *Bot) stickerPedido(e *events.Message, contenido *waE2E.Message, v variables, nombre string, conSonido bool, rx *reaccion) string {
	if enlace, ok := v.enlace(nombre); ok {
		return b.comandoStickerEnlace(e, enlace, conSonido, medios.Recorte{}, rx)
	}
	if _, hay := buscarMedio(contenido, e.Info.ID); hay {
		return b.comandoSticker(e, contenido, "", conSonido, rx)
	}
	if len(v.enlaces) == 1 {
		return b.comandoStickerEnlace(e, v.enlaces[0], conSonido, medios.Recorte{}, rx)
	}
	b.responder(e, textoStickerSinMedio)
	return "uso"
}

// rePedirDescarga y rePedirSticker reconocen pedidos claros en español (con o sin tildes y faltas comunes).
var (
	rePedirDescarga = regexp.MustCompile(`(?i)\b(baj[aáe]|bajame|bajalo|bajarlo|bajar|descarg\w*|guard[aá]me|guardalo)\b`)
	rePedirSticker  = regexp.MustCompile(`(?i)\b(sticker|stiker|estiker|stikers|stickers|figurita)\b`)
	rePedirSonido   = regexp.MustCompile(`(?i)\bcon\s+(el\s+|su\s+)?(sonido|audio)\b`)
)

// intencionDirecta reconoce pedidos que no necesitan a la IA: bajar un enlace que está en el mensaje (o en el
// citado) o hacer un sticker de la imagen/video del mensaje o del citado. Devuelve nil si no es un pedido claro
// o si quien escribe no puede usar esa herramienta (en ese caso decide la IA, que solo recibe las permitidas).
func (b *Bot) intencionDirecta(e *events.Message, pregunta string) *ia.Accion {
	contenido := events.UnwrapMessage(e.RawMessage)
	if rePedirDescarga.MatchString(pregunta) && b.razonHerramienta(e, ia.HerramientaDescargar) == "" {
		// link1 es el primer enlace del pedido o, si no tiene, del citado (ver prepararVariables).
		if _, v := prepararVariables(contenido, e.Info.ID, pregunta); len(v.enlaces) > 0 {
			return &ia.Accion{Herramienta: ia.HerramientaDescargar, Args: map[string]string{"link": "link1"}}
		}
	}
	if acc := b.intencionRecordatorio(e, pregunta); acc != nil {
		return acc
	}
	herramienta := ia.HerramientaSticker
	if rePedirSonido.MatchString(pregunta) {
		herramienta = ia.HerramientaStickerSonido
	}
	if rePedirSticker.MatchString(pregunta) && b.razonHerramienta(e, herramienta) == "" {
		if _, hay := buscarMedio(contenido, e.Info.ID); hay {
			return &ia.Accion{Herramienta: herramienta, Args: map[string]string{}}
		}
	}
	return nil
}
