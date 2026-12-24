// TABLA DE COMANDOS. Para agregar, quitar o cambiar un comando, editá esta lista.
// Campos: ID (nombre interno, lo que usa Ejecutar), Alias (otras formas de escribirlo, sin barra),
// Categoria ("juegos" | "economia" | "grupo" | "avanzadas"), PorDefecto (encendido de fábrica;
// las "avanzadas" vienen apagadas), SoloGrupos y SoloAdmins.

package juegos

// Info describe un comando para el bot y para la ayuda.
type Info struct {
	ID, Nombre, Descripcion, Ejemplo string
	Alias                            []string
	Categoria                        string // "juegos" | "economia" | "grupo" | "avanzadas"
	PorDefecto                       bool   // encendido por defecto (las "avanzadas" vienen APAGADAS)
	SoloGrupos, SoloAdmins           bool
}

var catalogo = []Info{
	// ---- economía (monedas por grupo, solo en grupos). Apagada por defecto: así estaba en escritorio. ----
	{ID: "saldo", Nombre: "Saldo", Descripcion: "Ver cuántas monedas tenés, o las de otra persona.", Ejemplo: "/saldo @persona",
		Alias: []string{"balance", "bal", "coins", "monedas"}, Categoria: "economia", SoloGrupos: true},
	{ID: "diario", Nombre: "Recompensa diaria", Descripcion: "Reclamar tu recompensa de cada día.", Ejemplo: "/diario",
		Alias: []string{"daily"}, Categoria: "economia", SoloGrupos: true},
	{ID: "trabajar", Nombre: "Trabajar", Descripcion: "Ganar monedas trabajando.", Ejemplo: "/trabajar",
		Alias: []string{"work", "chambear"}, Categoria: "economia", SoloGrupos: true},
	{ID: "depositar", Nombre: "Depositar", Descripcion: "Guardar monedas en el banco, donde no te las pueden robar.", Ejemplo: "/depositar 500",
		Alias: []string{"deposit", "dep", "d"}, Categoria: "economia", SoloGrupos: true},
	{ID: "retirar", Nombre: "Retirar", Descripcion: "Sacar monedas del banco.", Ejemplo: "/retirar 500",
		Alias: []string{"withdraw", "with"}, Categoria: "economia", SoloGrupos: true},
	{ID: "pagar", Nombre: "Pagar", Descripcion: "Regalarle monedas a alguien.", Ejemplo: "/pagar @persona 100",
		Alias: []string{"pay", "dar", "givecoins"}, Categoria: "economia", SoloGrupos: true},
	{ID: "top", Nombre: "Ranking", Descripcion: "Ver el ranking del grupo.", Ejemplo: "/top 2",
		Alias: []string{"baltop", "ranking", "eboard"}, Categoria: "economia", SoloGrupos: true},
	{ID: "economia", Nombre: "Tu economía", Descripcion: "Ver tu información de economía y cuánto falta para cada cosa.", Ejemplo: "/economia",
		Alias: []string{"economía", "einfo", "economyinfo"}, Categoria: "economia", SoloGrupos: true},

	// ---- juegos de azar y recompensas arriesgadas (solo en grupos) ----
	{ID: "crimen", Nombre: "Crimen", Descripcion: "Ganar monedas cometiendo un crimen. Si te agarran, pagás multa.", Ejemplo: "/crimen",
		Alias: []string{"crime"}, Categoria: "juegos", SoloGrupos: true},
	{ID: "caraocruz", Nombre: "Cara o cruz", Descripcion: "Apostar monedas a cara o cruz.", Ejemplo: "/caraocruz 100 cara",
		Alias: []string{"coinflip", "flip", "cf"}, Categoria: "juegos", SoloGrupos: true},
	{ID: "ruleta", Nombre: "Ruleta", Descripcion: "Apostar en la ruleta. Rojo y negro pagan el doble; verde o un número, 36 veces.", Ejemplo: "/ruleta rojo 100",
		Alias: []string{"roulette", "rt"}, Categoria: "juegos", SoloGrupos: true},

	// ---- avanzadas: mueven monedas de otras personas o sacan gente del grupo. Apagadas. ----
	{ID: "robar", Nombre: "Robar", Descripcion: "Intentar robarle a alguien las monedas que tiene encima.", Ejemplo: "/robar @persona",
		Alias: []string{"rob", "steal"}, Categoria: "avanzadas", SoloGrupos: true},
	{ID: "kill", Nombre: "Sacar del grupo", Descripcion: "Saca a la persona del grupo (el bot tiene que ser admin).", Ejemplo: ".kill @persona",
		Alias: []string{"sacar", "expulsar", "kick"}, Categoria: "avanzadas", SoloGrupos: true, SoloAdmins: true},

	// ---- grupo: admitir gente que pidió entrar (o agregar un número). Encendido, como en escritorio. ----
	{ID: "admitir", Nombre: "Admitir", Descripcion: "Acepta las solicitudes para entrar, o agrega un número.", Ejemplo: ".admitir 5492215555555",
		Alias: []string{"aceptar", "add", "agregar"}, Categoria: "grupo", PorDefecto: true, SoloGrupos: true, SoloAdmins: true},
	{ID: "cerrar", Nombre: "Cerrar el grupo", Descripcion: "Solo los admins pueden escribir (el bot tiene que ser admin).", Ejemplo: ".cerrar",
		Alias: []string{"cerrargrupo"}, Categoria: "grupo", PorDefecto: true, SoloGrupos: true, SoloAdmins: true},
	{ID: "abrir", Nombre: "Abrir el grupo", Descripcion: "Todos pueden volver a escribir (el bot tiene que ser admin).", Ejemplo: ".abrir",
		Alias: []string{"abrirgrupo"}, Categoria: "grupo", PorDefecto: true, SoloGrupos: true, SoloAdmins: true},
	{ID: "promover", Nombre: "Dar admin", Descripcion: "Hace admin del grupo a una persona.", Ejemplo: ".promover @persona",
		Alias: []string{"daradmin", "promote"}, Categoria: "grupo", PorDefecto: true, SoloGrupos: true, SoloAdmins: true},
	{ID: "degradar", Nombre: "Quitar admin", Descripcion: "Le saca el admin del grupo a una persona.", Ejemplo: ".degradar @persona",
		Alias: []string{"quitaradmin", "demote"}, Categoria: "grupo", PorDefecto: true, SoloGrupos: true, SoloAdmins: true},
	{ID: "todos", Nombre: "Mencionar a todos", Descripcion: "Manda un aviso que les llega como mención a todos los del grupo.", Ejemplo: ".todos mañana hay reunión",
		Alias: []string{"tagall", "avisar"}, Categoria: "grupo", PorDefecto: true, SoloGrupos: true, SoloAdmins: true},
	{ID: "eliminar", Nombre: "Borrar un mensaje", Descripcion: "Borra para todos el mensaje al que respondés.", Ejemplo: ".eliminar  (respondiendo al mensaje)",
		Alias: []string{"del", "delete"}, Categoria: "grupo", PorDefecto: true, SoloGrupos: true, SoloAdmins: true},

	// ---- interacciones con GIF (diversión). El GIF lo busca el bot; el motor da la frase. Apagadas. ----
	{ID: "matar", Nombre: "Matar", Descripcion: "Eliminar a alguien en una batalla ficticia.", Ejemplo: "/matar @persona", Categoria: "juegos"},
	{ID: "abrazar", Nombre: "Abrazar", Descripcion: "Darle un abrazo a alguien.", Ejemplo: "/abrazar @persona", Categoria: "juegos"},
	{ID: "besar", Nombre: "Besar", Descripcion: "Darle un beso a alguien.", Ejemplo: "/besar @persona", Categoria: "juegos"},
	{ID: "golpear", Nombre: "Golpear", Descripcion: "Golpear a alguien (de mentira).", Ejemplo: "/golpear @persona", Categoria: "juegos"},
	{ID: "saludar", Nombre: "Saludar", Descripcion: "Saludar a alguien.", Ejemplo: "/saludar @persona", Categoria: "juegos"},
	{ID: "acariciar", Nombre: "Acariciar", Descripcion: "Acariciarle la cabeza a alguien.", Ejemplo: "/acariciar @persona", Categoria: "juegos"},
	{ID: "huir", Nombre: "Huir", Descripcion: "Salir corriendo de alguien.", Ejemplo: "/huir @persona", Categoria: "juegos"},
	{ID: "felicitar", Nombre: "Felicitar", Descripcion: "Felicitar a alguien.", Ejemplo: "/felicitar @persona", Categoria: "juegos"},
}

// Lista devuelve el catálogo completo (una copia de la tabla).
func Lista() []Info {
	return append([]Info(nil), catalogo...)
}
