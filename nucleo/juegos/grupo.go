package juegos

// Comandos de administración de grupo: /kill (sacar a alguien) y /admitir (aprobar solicitudes de
// ingreso o agregar un número). El motor NO hace la acción: valida permisos y devuelve Accion, y el
// bot la ejecuta (groupParticipantsUpdate / groupRequestParticipantsUpdate). Textos de grupo.js y
// comandos.js del escritorio. Requiere que el bot sea admin (Contexto.BotEsAdmin).

import (
	"fmt"
	"regexp"
	"strings"
)

var reNumeroLargo = regexp.MustCompile(`\d{8,}`)

// numeroEscrito devuelve el primer número de 8+ dígitos del texto (ignorando espacios, + y -), o "".
func numeroEscrito(texto string) string {
	limpio := strings.NewReplacer(" ", "", "\t", "", "\n", "", "+", "", "-", "").Replace(texto)
	return reNumeroLargo.FindString(limpio)
}

// ejecutarGrupo atiende /kill y /admitir. No usa el estado de economía, así que no toma el candado.
func ejecutarGrupo(ctx Contexto, id string, args []string) (Respuesta, error) {
	if !ctx.EsGrupo {
		return Respuesta{Texto: "Esto solo funciona en grupos."}, nil
	}
	switch id {
	case "kill":
		return ejecutarKill(ctx)
	case "admitir":
		return ejecutarAdmitir(ctx, args)
	}
	return ejecutarAdministracion(ctx, id), nil
}

// esAdminOAdueno: quien pide puede usar comandos de grupo.
func esAdminOAdueno(ctx Contexto) bool { return ctx.EsAdmin || ctx.EsDueno }

func contiene(lista []string, id string) bool {
	for _, x := range lista {
		if x == id {
			return true
		}
	}
	return false
}

func ejecutarKill(ctx Contexto) (Respuesta, error) {
	if ctx.Objetivo == "" {
		return Respuesta{Texto: "Decime a quién: mencionalo con @, respondé a su mensaje o escribí su nombre o número."}, nil
	}
	if !ctx.BotEsAdmin {
		return Respuesta{Texto: "No puedo sacar a nadie: necesito ser admin del grupo."}, nil
	}
	if !esAdminOAdueno(ctx) {
		return Respuesta{Texto: "Solo los admins del grupo pueden usar .kill."}, nil
	}
	if len(ctx.Participantes) > 0 && !contiene(ctx.Participantes, ctx.Objetivo) {
		return Respuesta{Texto: "Esa persona no está en el grupo."}, nil
	}
	if ctx.Objetivo == normalizarID(ctx.Bot) {
		return Respuesta{Texto: "No me puedo sacar a mí mismo."}, nil
	}
	// nombre a mostrar; si no hay, la mención (nunca el número en claro)
	var menciones []string
	nombre := ctx.NombreObjetivo
	if nombre == "" {
		nombre = arroba(ctx.Objetivo)
		menciones = []string{ctx.Objetivo}
	}
	if contiene(ctx.Admins, ctx.Objetivo) {
		return Respuesta{Texto: fmt.Sprintf("No puedo sacar a %s porque es admin.", negrita(nombre)), Menciones: menciones}, nil
	}
	// Texto es el aviso de éxito: el bot lo manda solo si la expulsión salió bien
	return Respuesta{
		Texto:     fmt.Sprintf("Listo, saqué a %s del grupo.", negrita(nombre)),
		Menciones: menciones,
		Accion:    "expulsar",
		Objetivo:  ctx.Objetivo,
	}, nil
}

func ejecutarAdmitir(ctx Contexto, args []string) (Respuesta, error) {
	if !ctx.BotEsAdmin {
		return Respuesta{Texto: "No puedo admitir a nadie: necesito ser admin del grupo."}, nil
	}
	if !esAdminOAdueno(ctx) {
		return Respuesta{Texto: "Solo los admins del grupo pueden usar .admitir."}, nil
	}
	// Texto vacío: el resultado lo arma el bot con TextoAdmision / TextoAgregado / TextoSinPendientes.
	// Objetivo: el número escrito, o "" para aprobar todas las solicitudes pendientes.
	return Respuesta{Accion: "admitir", Objetivo: numeroEscrito(strings.Join(args, " "))}, nil
}

// TextoAdmision arma el resultado de aprobar solicitudes: cuántas salieron y con qué fallos
// (cada fallo es "número (código X)").
func TextoAdmision(aprobadas int, fallos []string) string {
	plural := "s"
	if aprobadas == 1 {
		plural = ""
	}
	salida := fmt.Sprintf("Admití a %d persona%s.", aprobadas, plural)
	if len(fallos) > 0 {
		salida += " No se pudo con: " + strings.Join(fallos, ", ") + "."
	}
	return salida
}

// TextoAgregado arma el resultado de agregar un número que no pidió entrar. estado es el código
// que devolvió WhatsApp ("200", "403", "409"...); "" si no hubo respuesta.
func TextoAgregado(numero, estado string) string {
	switch estado {
	case "200":
		return fmt.Sprintf("Listo, agregué a %s al grupo.", numero)
	case "403":
		return fmt.Sprintf("No pude agregar a %s: su privacidad no deja agregarla directamente. Mandale el enlace de invitación del grupo para que entre.", numero)
	}
	if estado == "" {
		estado = "sin respuesta"
	}
	return fmt.Sprintf("No pude agregar a %s (código %s).", numero, estado)
}

// TextoSinPendientes es el mensaje cuando no hay nada que aprobar. conTexto: se escribió algo
// (nombre o número) que no coincidió con ninguna solicitud.
func TextoSinPendientes(conTexto bool) string {
	if conTexto {
		return "No encontré una solicitud pendiente con ese nombre o número. Para agregar a alguien escribí .admitir número."
	}
	return "No hay solicitudes de ingreso pendientes."
}

// TextoExpulsionFallida es el mensaje cuando WhatsApp no dejó sacar a alguien. estado: el código.
func TextoExpulsionFallida(nombre, estado string) string {
	if estado == "" {
		estado = "sin respuesta"
	}
	return fmt.Sprintf("No pude sacar a %s (código %s).", negrita(nombre), estado)
}
