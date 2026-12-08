package descargas

import (
	"context"
	"errors"
	"regexp"
)

// textoGenerico es el mensaje para cualquier error que no se sepa traducir.
const textoGenerico = "No se pudo bajar ese enlace."

// Mensajes fijos para los casos que se reconocen.
const (
	textoBloqueoTikTok = "TikTok no dejó bajar ese video. Probá de nuevo en un rato o con otro enlace."
	textoBloqueoWeb    = "La página no dejó bajar ese video. Probá de nuevo en un rato o con otro enlace."
	textoTiempo        = "La descarga tardó demasiado y se canceló."
	textoTamano        = "El archivo es demasiado grande para mandarlo por WhatsApp."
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
		"No pude conectarme con el sitio. Revisá la conexión y probá de nuevo."},
	{regexp.MustCompile(`(?i)http error 404|404 not found|notfound|could not be found|does not exist|no longer available|no longer exists|removed|deleted|unavailable|this (video|content|post|page) (is )?not available|no existe|borrad|eliminad|no results`),
		"Ese video no existe o fue borrado."},
	{regexp.MustCompile(`(?i)unsupported|no video formats|there is no video|no compatible|no se encontr[oó] ning`),
		"Ese enlace no es compatible. Probá con el enlace directo del video."},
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
