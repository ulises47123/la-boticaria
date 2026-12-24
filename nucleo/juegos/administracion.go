package juegos

// Módulo de administración: cerrar y abrir el grupo, dar y quitar admin, mencionar a todos y borrar
// mensajes. Como en grupo.go, el motor solo valida permisos y devuelve la Accion; la ejecuta el bot.

import "fmt"

// comandosGrupo son los comandos que atiende ejecutarGrupo (no usan la economía).
var comandosGrupo = map[string]bool{
	"kill": true, "admitir": true,
	"cerrar": true, "abrir": true, "promover": true, "degradar": true, "todos": true, "eliminar": true,
}

func esDeGrupo(id string) bool { return comandosGrupo[id] }

// ejecutarAdministracion valida el pedido. Texto es el aviso de éxito: el bot lo manda solo si la acción
// salió bien ("todos" y "eliminar" no llevan aviso).
func ejecutarAdministracion(ctx Contexto, id string) Respuesta {
	if !esAdminOAdueno(ctx) {
		return Respuesta{Texto: fmt.Sprintf("Solo los admins del grupo pueden usar .%s.", id)}
	}
	switch id {
	case "todos", "eliminar":
		// "todos" no necesita que el bot sea admin; en "eliminar" depende de quién escribió el mensaje
		// (el bot siempre puede borrar los suyos): lo decide el bot.
		return Respuesta{Accion: id}
	}
	if !ctx.BotEsAdmin {
		return Respuesta{Texto: TextoBotSinAdmin}
	}
	switch id {
	case "cerrar":
		return Respuesta{Accion: id, Texto: "🔒 Grupo cerrado: solo los admins pueden escribir."}
	case "abrir":
		return Respuesta{Accion: id, Texto: "🔓 Grupo abierto: todos pueden escribir."}
	}
	return cambiarAdmin(ctx, id)
}

// cambiarAdmin valida .promover y .degradar.
func cambiarAdmin(ctx Contexto, id string) Respuesta {
	if ctx.Objetivo == "" {
		return Respuesta{Texto: "Decime a quién: mencionalo con @ o respondé a su mensaje."}
	}
	if ctx.Objetivo == ctx.Bot {
		return Respuesta{Texto: "No puedo cambiar mi propio admin."}
	}
	if len(ctx.Participantes) > 0 && !contiene(ctx.Participantes, ctx.Objetivo) {
		return Respuesta{Texto: "Esa persona no está en el grupo."}
	}
	quien := arroba(ctx.Objetivo)
	menciones := []string{ctx.Objetivo}
	esAdmin := contiene(ctx.Admins, ctx.Objetivo)
	r := Respuesta{Menciones: menciones}
	switch {
	case id == "promover" && esAdmin:
		r.Texto = quien + " ya es admin."
	case id == "degradar" && !esAdmin:
		r.Texto = quien + " no es admin."
	case id == "promover":
		r.Accion, r.Objetivo, r.Texto = id, ctx.Objetivo, "Listo, "+quien+" ahora es admin."
	default:
		r.Accion, r.Objetivo, r.Texto = id, ctx.Objetivo, "Listo, "+quien+" ya no es admin."
	}
	return r
}

// Textos que usa el bot al ejecutar las acciones.
const (
	TextoBotSinAdmin        = "No puedo hacer eso: necesito ser admin del grupo."
	TextoEliminarSinCita    = "Respondé con .eliminar al mensaje que querés borrar."
	TextoAvisoTodos         = "📣 *Aviso para todos*"
	TextoAccionGrupoFallida = "*WhatsApp no me dejó hacer ese cambio.* Fijate que yo siga siendo admin y probá de nuevo."
)

// TextoAdminFallido es el mensaje cuando WhatsApp no dejó cambiar el admin de alguien. estado: el código.
func TextoAdminFallido(objetivo, estado string) string {
	if estado == "" {
		estado = "sin respuesta"
	}
	return fmt.Sprintf("No pude cambiar el admin de %s (código %s). Al creador del grupo no se le puede sacar.", arroba(objetivo), estado)
}
