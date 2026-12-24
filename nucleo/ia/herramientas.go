// Herramientas de la IA (tool calling estilo OpenAI). La IA puede pedir una acción; el bot decide quién puede
// pedir cada herramienta, la ejecuta con sus propios comandos y es quien valida los permisos. Acá solo se
// describen las herramientas, se arma el pedido y se validan las respuestas del modelo.
package ia

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Nombres de las herramientas. Son los que ve el modelo y los que valida el bot.
const (
	HerramientaCrearNota     = "crear_nota"
	HerramientaMusica        = "musica"
	HerramientaSticker       = "sticker"
	HerramientaStickerSonido = "sticker_sonido"
	HerramientaImagen        = "imagen"
	HerramientaDescargar     = "descargar"
	HerramientaRecordatorio  = "recordatorio"
)

// Accion es lo que la IA pidió: una herramienta con sus argumentos ya validados (sin espacios sobrantes).
type Accion struct {
	Herramienta string
	Args        map[string]string
}

// Respuesta es lo que contesta la IA: el texto que se manda (sin la línea ACCION) y, si pidió una herramienta
// permitida y con sus argumentos completos, la acción. Puede venir con texto vacío y con acción.
type Respuesta struct {
	Texto  string
	Accion *Accion
}

// parametroHerramienta es un argumento de texto de una herramienta. Son obligatorios salvo los opcionales.
type parametroHerramienta struct {
	nombre, descripcion string
	opcional            bool
}

// definicionHerramienta describe una herramienta para el modelo (una línea en español por cada cosa).
type definicionHerramienta struct {
	nombre, descripcion string
	parametros          []parametroHerramienta
}

// definicionesHerramientas es la lista fija, en el orden en que se ofrecen al modelo.
var definicionesHerramientas = []definicionHerramienta{
	{
		nombre:      HerramientaCrearNota,
		descripcion: "Guarda una nota personal del dueño. Usala solo si pide anotar algo.",
		parametros:  []parametroHerramienta{{nombre: "texto", descripcion: "Lo que hay que anotar."}},
	},
	{
		nombre:      HerramientaMusica,
		descripcion: "Comando .buscar: busca una canción y la manda como audio. Usala si pide una canción.",
		parametros: []parametroHerramienta{
			{nombre: "busqueda", descripcion: "Nombre exacto de la canción y del artista (no la descripción que dio la persona)."},
			{nombre: "otras", descripcion: "Solo si la describieron: 1 o 2 nombres más que podrían ser, separados por punto y coma.", opcional: true},
		},
	},
	{
		nombre:      HerramientaSticker,
		descripcion: "Comando .s: hace un sticker de {imagen}, {video} o un enlace. Usala si pide un sticker.",
		parametros:  []parametroHerramienta{{nombre: "link", descripcion: "Solo si el sticker sale de un enlace: su variable, por ejemplo link1.", opcional: true}},
	},
	{
		nombre:      HerramientaStickerSonido,
		descripcion: "Comando .sa: hace un sticker con sonido de {video} o un enlace. Usala si pide un sticker con sonido o audio.",
		parametros:  []parametroHerramienta{{nombre: "link", descripcion: "Solo si el sticker sale de un enlace: su variable, por ejemplo link1.", opcional: true}},
	},
	{
		nombre:      HerramientaImagen,
		descripcion: "Comando .imagen: convierte {sticker} en imagen. Usala si pide pasar un sticker a foto o imagen.",
	},
	{
		nombre:      HerramientaDescargar,
		descripcion: "Comando .ins: baja el video o las fotos de un enlace. Usala solo si pide bajar un enlace.",
		parametros:  []parametroHerramienta{{nombre: "link", descripcion: "La variable del enlace, por ejemplo link1."}},
	},
	{
		nombre:      HerramientaRecordatorio,
		descripcion: "Crea un recordatorio en este chat. cuando: la fecha y hora tal como la dijo la persona (ej. 'mañana a las 9'); texto: qué recordar.",
		parametros: []parametroHerramienta{
			{nombre: "cuando", descripcion: "Fecha y hora tal como la dijo la persona."},
			{nombre: "texto", descripcion: "Qué recordar."},
		},
	},
}

// herramientasPermitidas devuelve las definiciones de los nombres dados, en el orden de la lista fija. Los
// nombres que no existen se ignoran.
func herramientasPermitidas(nombres []string) []definicionHerramienta {
	var out []definicionHerramienta
	for _, d := range definicionesHerramientas {
		for _, n := range nombres {
			if n == d.nombre {
				out = append(out, d)
				break
			}
		}
	}
	return out
}

// esquema arma la herramienta en el formato de tools de OpenAI.
func (d definicionHerramienta) esquema() map[string]any {
	props := map[string]any{}
	var req []string
	for _, p := range d.parametros {
		props[p.nombre] = map[string]any{"type": "string", "description": p.descripcion}
		if !p.opcional {
			req = append(req, p.nombre)
		}
	}
	params := map[string]any{"type": "object", "properties": props}
	if len(req) > 0 {
		params["required"] = req
	}
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        d.nombre,
			"description": d.descripcion,
			"parameters":  params,
		},
	}
}

// esquemas arma la lista de tools para el pedido al proveedor.
func esquemas(defs []definicionHerramienta) []map[string]any {
	out := make([]map[string]any, 0, len(defs))
	for _, d := range defs {
		out = append(out, d.esquema())
	}
	return out
}

// validarArgs comprueba que estén todos los argumentos obligatorios, no vacíos, y devuelve solo los de la
// herramienta (sin espacios sobrantes). Una herramienta sin argumentos siempre pasa.
func (d definicionHerramienta) validarArgs(args map[string]string) (map[string]string, bool) {
	out := map[string]string{}
	for _, p := range d.parametros {
		v := strings.TrimSpace(args[p.nombre])
		if v == "" {
			if p.opcional {
				continue
			}
			return nil, false
		}
		out[p.nombre] = v
	}
	return out, true
}

// buscarPermitida devuelve la definición de la herramienta si está entre las permitidas.
func buscarPermitida(nombre string, permitidas []definicionHerramienta) (definicionHerramienta, bool) {
	for _, d := range permitidas {
		if d.nombre == nombre {
			return d, true
		}
	}
	return definicionHerramienta{}, false
}

// accionDe arma la acción si la herramienta está permitida y los argumentos están completos.
func accionDe(nombre string, args map[string]string, permitidas []definicionHerramienta) *Accion {
	d, ok := buscarPermitida(nombre, permitidas)
	if !ok {
		return nil
	}
	va, ok := d.validarArgs(args)
	if !ok {
		return nil
	}
	return &Accion{Herramienta: d.nombre, Args: va}
}

// reAccion reconoce una línea "ACCION: {...}" (el plan B, sin tool calling nativo).
var reAccion = regexp.MustCompile(`(?m)^[ \t]*ACCION:[ \t]*(.*)$`)

// extraerAccion quita de texto todas las líneas ACCION y devuelve la primera acción válida. Un JSON inválido,
// una herramienta que no está permitida o argumentos incompletos dejan la acción en nil; la línea se quita igual.
func extraerAccion(texto string, permitidas []definicionHerramienta) (string, *Accion) {
	var accion *Accion
	for _, m := range reAccion.FindAllStringSubmatch(texto, -1) {
		if accion != nil {
			continue
		}
		var pedido struct {
			Herramienta string          `json:"herramienta"`
			Args        json.RawMessage `json:"args"`
		}
		if err := json.Unmarshal([]byte(m[1]), &pedido); err != nil {
			continue
		}
		args, _ := leerArgs(pedido.Args) // sin args o mal formados: vacío, y lo decide accionDe
		accion = accionDe(pedido.Herramienta, args, permitidas)
	}
	return strings.TrimSpace(reAccion.ReplaceAllString(texto, "")), accion
}

// instruccionAccion es la regla que se agrega al sistema en el plan B (sin herramientas nativas).
func instruccionAccion(permitidas []definicionHerramienta) string {
	var sb strings.Builder
	sb.WriteString(reglasDe(permitidas) + "\n")
	sb.WriteString("Podés pedir una acción con una herramienta cuando la persona lo pida. Si la usás, terminá la respuesta con una línea exacta:\n")
	sb.WriteString(`ACCION: {"herramienta":"<nombre>","args":{...}}`)
	sb.WriteString("\nHerramientas disponibles:")
	for _, d := range permitidas {
		sb.WriteString("\n- " + d.nombre + ": " + d.descripcion)
		for _, p := range d.parametros {
			tipo := " Argumento "
			if p.opcional {
				tipo = " Argumento opcional "
			}
			sb.WriteString(tipo + p.nombre + ": " + p.descripcion)
		}
	}
	sb.WriteString("\nSi no hace falta ninguna herramienta, no escribas esa línea.")
	return sb.String()
}

// reglaHerramientas va en el sistema cuando hay herramientas nativas: algunos modelos se niegan a «bajar un
// video» o a «buscar una canción» por prudencia, aunque sea un pedido común del bot.
const reglaHerramientas = "Tenés herramientas del bot. Cuando la persona pida anotar algo, un recordatorio, una canción, un sticker " +
	"o bajar un enlace, usá la herramienta que corresponde en vez de negarte: el bot ya controla los permisos y las reglas. " +
	"Los enlaces y archivos te llegan como variables ({link1}, {imagen}, {video}, {sticker}): no podés ver su contenido " +
	"ni lo necesitás; elegí la herramienta y pasale el nombre de la variable."

// reglaMusica va además cuando se ofrece la herramienta de música.
const reglaMusica = "Si piden una canción describiéndola (una película, una escena, parte de la letra), primero pensá de 2 a 3 " +
	"nombres exactos. Si estás seguro de uno, decí cuáles pensaste y usá la herramienta con ese. Si no estás seguro, " +
	"no uses la herramienta: escribí los 2 o 3 nombres y preguntá cuál es."

// reglasDe son las reglas del sistema para las herramientas permitidas.
func reglasDe(permitidas []definicionHerramienta) string {
	if _, ok := buscarPermitida(HerramientaMusica, permitidas); ok {
		return reglaHerramientas + " " + reglaMusica
	}
	return reglaHerramientas
}

// conReglaHerramientas copia los mensajes y agrega las reglas de las herramientas al mensaje de sistema.
func conReglaHerramientas(mensajes []mensaje, permitidas []definicionHerramienta) []mensaje {
	out := append([]mensaje(nil), mensajes...)
	if len(out) > 0 && out[0].Role == "system" {
		out[0].Content += "\n" + reglasDe(permitidas)
	}
	return out
}

// conInstruccionAccion copia los mensajes y agrega la instrucción de acciones al mensaje de sistema.
func conInstruccionAccion(mensajes []mensaje, permitidas []definicionHerramienta) []mensaje {
	out := append([]mensaje(nil), mensajes...)
	if len(out) > 0 && out[0].Role == "system" {
		out[0].Content += "\n" + instruccionAccion(permitidas)
	}
	return out
}
