// Package propios guarda y resuelve los comandos que crea el usuario desde el panel:
// respuestas con texto e imagen al azar, acciones con GIF y frase con menciones, y las
// bibliotecas de imágenes y de GIF que esos comandos usan. Todo queda en archivos legibles
// dentro de la carpeta de datos (ver LEEME.md).
package propios

// Limites son los cupos y tamaños máximos. Abrir los deja en sus valores por defecto:
// 200 imágenes, 50 GIF, 100 comandos, 5 MB por imagen y 8 MB por GIF.
type Limites struct {
	MaxImagenes    int
	MaxGifs        int
	MaxComandos    int
	MaxBytesImagen int64
	MaxBytesGif    int64
}

func limitesPorDefecto() Limites {
	return Limites{
		MaxImagenes:    200,
		MaxGifs:        50,
		MaxComandos:    100,
		MaxBytesImagen: 5 << 20,
		MaxBytesGif:    8 << 20,
	}
}

// Valores de Archivo.Tipo, de Comando.Tipo, de Pedido.Evento y de Respuesta.Tipo.
const (
	TipoImagen    = "imagen"
	TipoGif       = "gif"
	TipoRespuesta = "respuesta"
	TipoAccion    = "accion"
	EventoEntrar  = "entrar"
	EventoSalir   = "salir"

	RespuestaTexto  = "texto"
	RespuestaImagen = "imagen"
	RespuestaGif    = "gif"
)

// Archivo es una imagen o un GIF de la biblioteca. En disco el archivo se llama por su ID; Nombre
// es solo la etiqueta saneada que se muestra en el panel.
type Archivo struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Tipo    string `json:"tipo"`    // TipoImagen o TipoGif
	Formato string `json:"formato"` // jpg, png, webp (imagen); gif o mp4 (GIF)
	Bytes   int64  `json:"bytes"`
	Ancho   int    `json:"ancho"`
	Alto    int    `json:"alto"`
	Subido  string `json:"subido"` // RFC 3339
}

// Comando es una respuesta o una acción que el usuario arma desde el panel.
type Comando struct {
	ID               string   `json:"id"`
	Nombre           string   `json:"nombre"`
	Tipo             string   `json:"tipo"`
	Disparos         []string `json:"disparos"`
	ConPrefijo       bool     `json:"conPrefijo"`
	AlEntrar         bool     `json:"alEntrar"`
	AlSalir          bool     `json:"alSalir"`
	Textos           []string `json:"textos"`
	Imagenes         []string `json:"imagenes"`
	Gifs             []string `json:"gifs"`
	PideObjetivo     bool     `json:"pideObjetivo"`
	TextoSinObjetivo string   `json:"textoSinObjetivo"`
	SoloGrupos       bool     `json:"soloGrupos"`
	EsperaSegundos   int      `json:"esperaSegundos"`
	Activo           bool     `json:"activo"`
}

// Pedido es un mensaje (o un evento de grupo) que el bot le pasa a Resolver.
//   - Texto: el mensaje completo. Si empieza con "/", cuenta como comando con prefijo.
//   - ConPrefijo: el bot ya sacó el "/" por su cuenta.
//   - Palabra: opcional. Si viene, solo se consideran comandos con ese disparo.
//   - Objetivo: ID (JID) de a quien se menciona o se responde. NombreObjetivo es el nombre, por si
//     no hay ID para mencionar.
//   - Evento: "" para un mensaje; EventoEntrar o EventoSalir para un cambio en el grupo.
type Pedido struct {
	Texto          string
	ConPrefijo     bool
	Palabra        string
	ChatID         string
	UsuarioID      string
	Nombre         string
	Objetivo       string
	NombreObjetivo string
	Grupo          string
	Bot            string
	EsGrupo        bool
	Evento         string
}

// Respuesta es lo que hay que mandar. Texto ya tiene las plantillas resueltas: "@{1}" es quien
// escribe (Menciones[0]) y "@{2}" es el objetivo (Menciones[1]); el bot las reemplaza por la
// mención real. Ruta es el archivo a mandar ("" si es solo texto); para GIF es el MP4.
type Respuesta struct {
	Texto     string
	Menciones []string
	Ruta      string
	Tipo      string // RespuestaTexto, RespuestaImagen o RespuestaGif
}
