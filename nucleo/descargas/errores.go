package descargas

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

// textoGenerico es el mensaje para cualquier error que no se sepa traducir.
const textoGenerico = "No se pudo bajar ese enlace."

// Mensajes fijos para los casos que se reconocen.
const (
	textoBloqueoTikTok = "TikTok no dejó bajar ese video. Probá de nuevo en un rato o con otro enlace."
	textoBloqueoWeb    = "La página no dejó bajar ese video. Probá de nuevo en un rato o con otro enlace."
	textoTiempo        = "La descarga tardó demasiado y se canceló."
	textoTamano        = "El archivo es demasiado grande para mandarlo por WhatsApp."
	textoNoExiste      = "Ese video no existe o fue borrado."
	textoNoCompatible  = "Ese enlace no es compatible. Probá con el enlace directo del video."
	textoSinFormatos   = "No encontré ningún video en ese enlace."
	textoSinArchivos   = "No encontré video ni fotos en ese enlace."
	textoSinVideo      = "Lo que bajé no tiene video."
	textoLinkRoto      = "Ese link está roto o incompleto. Copialo de nuevo desde la app y probá otra vez."
	textoRed           = "No pude conectarme con el sitio. Revisá la conexión y probá de nuevo."
	textoConversion    = "No pude convertir el archivo."
)

type reglaError struct {
	re    *regexp.Regexp
	texto string
}

// reglasError se revisan en orden; la primera que coincide manda.
var reglasError = []reglaError{
	{regexp.MustCompile(`(?i)not available in your (country|region)|geo.?restrict|georestrict|region|country`),
		"Ese video no está disponible en esta región."},
	{regexp.MustCompile(`(?i)\bage\b|age.restricted|confirm your age|edad`),
		"Ese video tiene restricción de edad y no lo puedo bajar."},
	{regexp.MustCompile(`(?i)login|log in|sign in|cookies|private|privad|iniciar sesi`),
		"Ese video es privado o pide iniciar sesión."},
	{regexp.MustCompile(`(?i)is live|live event|is_live|livestream|en vivo|premiere`),
		"No bajo transmisiones en vivo."},
	{regexp.MustCompile(`(?i)larger than max-filesize|file is larger|demasiado grande|too large`),
		textoTamano},
	{regexp.MustCompile(`(?i)timed out|timeout|deadline exceeded|tard[oó]`),
		textoTiempo},
	{regexp.MustCompile(`(?i)getaddrinfo|name or service|no such host|name resolution|connection refused|network is unreachable|connection reset|no route to host|connection aborted|\bssl\b|certificate|\bdns\b|conexi[oó]n`),
		textoRed},
	{regexp.MustCompile(`(?i)http error 404|404 not found|notfound|could not be found|does not exist|no longer available|no longer exists|removed|deleted|unavailable|this (video|content|post|page) (is )?not available|no existe|borrad|eliminad|no results`),
		textoNoExiste},
	{regexp.MustCompile(`(?i)unsupported|no video formats|there is no video|no compatible|no se encontr[oó] ning`),
		textoNoCompatible},
}

var (
	reBloqueo = regexp.MustCompile(`(?i)403|forbidden|blocked`)
	reTikTok  = regexp.MustCompile(`(?i)tiktok`)
)

// mensajeUsuario traduce un detalle técnico (salida de yt-dlp, gallery-dl, ffmpeg o Go) a un texto corto
// en español para WhatsApp. Lo desconocido cae en textoGenerico.
func mensajeUsuario(detalle string) string {
	for _, r := range reglasError {
		if r.re.MatchString(detalle) {
			return r.texto
		}
	}
	if reBloqueo.MatchString(detalle) {
		if reTikTok.MatchString(detalle) {
			return textoBloqueoTikTok
		}
		return textoBloqueoWeb
	}
	return textoGenerico
}

// tecnico arma un ErrorUsuario con el texto para la persona y el detalle técnico para el registro.
// Si el detalle no se reconoce y hay fallback, se usa el fallback (un mensaje fijo y curado).
func tecnico(detalle, fallback string) ErrorUsuario {
	texto := mensajeUsuario(detalle)
	if texto == textoGenerico && fallback != "" {
		texto = fallback
	}
	return ErrorUsuario{Texto: texto, Detalle: detalle}
}

// reNoExisteTikTok reconoce en yt-dlp un video borrado o un id que no existe (código 10204 de TikTok).
var reNoExisteTikTok = regexp.MustCompile(`(?i)status code 10204|http error 404`)

// linkRoto cambia por textoLinkRoto los errores de TikTok y X que quieren decir que en el link no hay nada.
// Los que tienen otra causa conocida (sin conexión, privado, región, tamaño, bloqueo) quedan como están.
func linkRoto(err error, noExiste bool) error {
	var eu ErrorUsuario
	if !errors.As(err, &eu) {
		return err
	}
	switch eu.Texto {
	case textoGenerico, textoNoExiste, textoNoCompatible, textoSinFormatos, textoSinArchivos, textoSinVideo:
		noExiste = true
	}
	if noExiste {
		eu.Texto = textoLinkRoto
	}
	return eu
}

// causaConocida devuelve el aviso que corresponde a una falla de la que se sabe el motivo (conexión, tiempo
// agotado o ffmpeg); "" si no es ninguna de esas.
func causaConocida(err error) string {
	var eu ErrorUsuario
	if !errors.As(publico(err), &eu) {
		return ""
	}
	switch {
	case eu.Texto == textoRed || eu.Texto == textoTiempo:
		return eu.Texto
	case strings.HasPrefix(eu.Detalle, "ffmpeg"):
		return textoConversion // ffmpeg puede decir "does not exist" o "unsupported": no es el enlace
	}
	return ""
}

// anotarFalla guarda en el estado lo que dejó la falla de un plan, para avisoEnlace.
func (e *estadoX) anotarFalla(err error) {
	if causa := causaConocida(err); causa != "" {
		if e.causa == "" {
			e.causa = causa
		}
		return
	}
	var eu ErrorUsuario
	if errors.As(publico(err), &eu) && eu.Texto == textoNoExiste {
		e.dijoNoExiste = true
	}
}

// avisoEnlace es linkRoto para la cadena entera de planes de X o TikTok: textoLinkRoto queda para cuando el
// sitio dijo que no existe o no se sabe la causa. Si algún plan falló por conexión, tiempo o ffmpeg y ninguno
// dijo que no existe, va ese aviso aunque otro plan posterior no haya encontrado nada.
func avisoEnlace(err error, est *estadoX) error {
	final := linkRoto(err, est.noExiste)
	var eu ErrorUsuario
	if errors.As(final, &eu) && eu.Texto == textoLinkRoto && !est.noExiste && !est.dijoNoExiste && est.causa != "" {
		eu.Texto = est.causa
		return eu
	}
	return final
}

// publico convierte cualquier error de una descarga en ErrorUsuario apto para mostrar en WhatsApp.
// Los ErrorUsuario se dejan tal cual (su Texto ya es para la persona); lo demás se traduce.
func publico(err error) error {
	if err == nil {
		return nil
	}
	var eu ErrorUsuario
	if errors.As(err, &eu) {
		return eu
	}
	if errors.Is(err, context.Canceled) {
		return errCancelada()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrorUsuario{Texto: "La descarga tardó más de 10 minutos y se canceló.", Detalle: err.Error()}
	}
	return tecnico(err.Error(), "")
}

// masEspecifico elige el error más útil entre dos intentos: el que tiene texto propio gana al genérico.
func masEspecifico(a, b error) error {
	pa, pb := publico(a), publico(b)
	if pb.Error() == textoGenerico && pa.Error() != textoGenerico {
		return pa
	}
	return pb
}
