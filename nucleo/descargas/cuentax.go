package descargas

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Cuenta de X (CONTRATO-CUENTA-X.md). La app guarda las cookies de X en <carpeta>/cookies.txt (formato
// Netscape) y el @usuario en <carpeta>/usuario.txt. El motor solo las lee: gallery-dl y yt-dlp las usan
// con --cookies, y únicamente para hosts de X. Las cookies nunca se imprimen ni se devuelven.

const (
	nombreCookies = "cookies.txt"
	nombreUsuario = "usuario.txt"
	// nombreCookiesTikTok es la sesión de TikTok, en la misma carpeta. Solo se usa para enlaces de TikTok.
	nombreCookiesTikTok = "tiktok-cookies.txt"
	// NombreVencida es el archivo, dentro de la carpeta de datos, que marca la sesión como vencida.
	NombreVencida = "cuenta-x-vencida.json"
)

// reSesionX reconoce en la salida de gallery-dl o yt-dlp que X pide una sesión (o que no la acepta).
var reSesionX = regexp.MustCompile(`(?i)\b401\b|login|could not authenticate|unavailable|auth(entication)?.?required|iniciar sesi`)

// claveEstadoX es la clave del estado de la cuenta en el contexto de una llamada a Contenido.
type claveEstadoX struct{}

// estadoX es lo que una llamada a Contenido necesita saber de la cuenta de X. Es un puntero compartido por
// todo el contexto de la llamada, así quien llama lo puede leer al final (VencioCuentaX).
type estadoX struct {
	usar        bool // la persona puede usar la cuenta (ConCuentaX)
	vx          bool // el plan vxTwitter está encendido (ConVxTwitter)
	vencio      bool // esta llamada marcó la sesión como vencida (solo la primera vez por vencimiento)
	fallaSesion bool // algún plan falló pidiendo sesión
	noExiste    bool // el sitio dijo que la publicación no existe
	// de los planes que fallaron: el primer motivo conocido (conexión, tiempo, ffmpeg) y si alguno dijo que no existe
	causa        string
	dijoNoExiste bool
	tiktok       bool // este plan de TikTok usa la sesión guardada (conSesionTikTok)
}

// conEstado copia el estado que ya hay en el contexto, lo cambia y lo devuelve en un contexto nuevo.
func conEstado(ctx context.Context, cambiar func(*estadoX)) context.Context {
	e := &estadoX{}
	if prev, ok := ctx.Value(claveEstadoX{}).(*estadoX); ok {
		*e = *prev
	}
	cambiar(e)
	return context.WithValue(ctx, claveEstadoX{}, e)
}

// ConCuentaX marca el contexto para que los enlaces de X usen la cuenta (si hay cookies).
func ConCuentaX(ctx context.Context) context.Context {
	return conEstado(ctx, func(e *estadoX) { e.usar = true })
}

// ConVxTwitter dice si el plan vxTwitter (sin sesión, de un tercero) está encendido para esta llamada.
func ConVxTwitter(ctx context.Context, activo bool) context.Context {
	return conEstado(ctx, func(e *estadoX) { e.vx = activo })
}

// estadoDe devuelve el estado del contexto; si no hay, lo crea y devuelve también el contexto nuevo.
func estadoDe(ctx context.Context) (context.Context, *estadoX) {
	if e, ok := ctx.Value(claveEstadoX{}).(*estadoX); ok {
		return ctx, e
	}
	e := &estadoX{}
	return context.WithValue(ctx, claveEstadoX{}, e), e
}

// usaCuentaX dice si la llamada puede usar la cuenta de X.
func usaCuentaX(ctx context.Context) bool {
	e, ok := ctx.Value(claveEstadoX{}).(*estadoX)
	return ok && e.usar
}

// vxActivo dice si el plan vxTwitter está encendido para la llamada.
func vxActivo(ctx context.Context) bool {
	e, ok := ctx.Value(claveEstadoX{}).(*estadoX)
	return ok && e.vx
}

// VencioCuentaX dice si, en esta llamada, la sesión de X quedó marcada como vencida (para avisar al dueño).
func VencioCuentaX(ctx context.Context) bool {
	e, ok := ctx.Value(claveEstadoX{}).(*estadoX)
	return ok && e.vencio
}

// rutaCookies devuelve la ruta de cookies.txt (X) solo si existe y no está vacío.
func rutaCookies(carpeta string) (string, bool) { return rutaSesion(carpeta, nombreCookies) }

// rutaSesion devuelve la ruta de un archivo de cookies de la carpeta solo si existe y no está vacío.
func rutaSesion(carpeta, nombre string) (string, bool) {
	if carpeta == "" {
		return "", false
	}
	ruta := filepath.Join(carpeta, nombre)
	info, err := os.Stat(ruta)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return "", false
	}
	return ruta, true
}

// esX dice si el enlace es de X o de Twitter (x.com, twitter.com, con www. o mobile. delante).
func esX(enlace string) bool {
	u, err := url.Parse(strings.TrimSpace(enlace))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	host = strings.TrimPrefix(host, "www.")
	host = strings.TrimPrefix(host, "mobile.")
	return host == "x.com" || host == "twitter.com"
}

// argsCookiesX devuelve ["--cookies", ruta] si la llamada puede usar la cuenta, hay cookies y el enlace es de
// X. Para cualquier otro caso devuelve nil: las cookies nunca van a otros sitios.
func (d *Descargador) argsCookiesX(ctx context.Context, enlace string) []string {
	if !usaCuentaX(ctx) || !esX(enlace) {
		return nil
	}
	ruta, ok := rutaCookies(d.CuentaX)
	if !ok {
		return nil
	}
	return []string{"--cookies", ruta}
}

// argsCookies devuelve las cookies que corresponden al enlace: las de X, o las de TikTok si el plan es con sesión.
func (d *Descargador) argsCookies(ctx context.Context, enlace string) []string {
	if e, ok := ctx.Value(claveEstadoX{}).(*estadoX); ok && e.tiktok && esTikTok(enlace) {
		if ruta, ok := rutaSesion(d.CuentaX, nombreCookiesTikTok); ok {
			return []string{"--cookies", ruta}
		}
	}
	return d.argsCookiesX(ctx, enlace)
}

// conSesionTikTok repite un plan de TikTok con la sesión guardada. Solo corre si la persona puede usar las
// cuentas (igual que la de X) y hay una sesión de TikTok.
func (d *Descargador) conSesionTikTok(p plan) plan {
	correr := p.correr
	return plan{
		nombre: p.nombre + " con sesión",
		activo: func(ctx context.Context) bool {
			_, hay := rutaSesion(d.CuentaX, nombreCookiesTikTok)
			return hay && usaCuentaX(ctx)
		},
		correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
			return correr(conEstado(ctx, func(e *estadoX) { e.tiktok = true }), dir, em)
		},
	}
}

// registrarFallaSesion mira la salida de gallery-dl o yt-dlp. Si X pidió sesión, lo anota en el estado de la
// llamada y, si la llamada usó cookies, marca la sesión como vencida (una sola vez por vencimiento).
func (d *Descargador) registrarFallaSesion(ctx context.Context, usoCookies bool, texto string) {
	if !reSesionX.MatchString(texto) {
		return
	}
	_, est := estadoDe(ctx)
	est.fallaSesion = true
	if usoCookies && d.marcarVencida() {
		est.vencio = true
	}
}

// marcarVencida escribe <VencidaArchivo> con el mtime actual de cookies.txt. Devuelve true solo si la sesión
// no estaba marcada como vencida antes (así el aviso sale una sola vez por vencimiento).
func (d *Descargador) marcarVencida() bool {
	ruta, ok := rutaCookies(d.CuentaX)
	if !ok || d.VencidaArchivo == "" {
		return false
	}
	info, err := os.Stat(ruta)
	if err != nil {
		return false
	}
	mtime := info.ModTime().UnixNano()
	if vencidaCon(d.VencidaArchivo, mtime) {
		return false
	}
	datos, err := json.Marshal(map[string]int64{"mtime": mtime})
	if err != nil {
		return false
	}
	if err := escribirAtomico(d.VencidaArchivo, datos); err != nil {
		log.Printf("descargas: no pude anotar que la sesión de X venció: %v", err)
		return false
	}
	return true
}

// vencidaCon dice si el archivo de vencimiento existe y su mtime coincide con el de las cookies.
func vencidaCon(archivo string, mtime int64) bool {
	if archivo == "" {
		return false
	}
	datos, err := os.ReadFile(archivo)
	if err != nil {
		return false
	}
	var v struct {
		Mtime int64 `json:"mtime"`
	}
	if json.Unmarshal(datos, &v) != nil {
		return false
	}
	return v.Mtime == mtime
}

// escribirAtomico escribe en un archivo temporal y lo renombra, para no dejar un JSON a medias.
func escribirAtomico(ruta string, datos []byte) error {
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, ruta); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// EstadoCuentaX es lo que muestra la API: si hay sesión, el @usuario y si la sesión venció.
type EstadoCuentaX struct {
	Sesion  bool
	Usuario string
	Vencida bool
	TikTok  bool // hay una sesión de TikTok guardada
}

// LeerEstadoCuentaX lee el estado de la cuenta desde la carpeta de cuenta y el archivo de vencimiento.
// No devuelve las cookies.
func LeerEstadoCuentaX(carpeta, archivoVencida string) EstadoCuentaX {
	var e EstadoCuentaX
	if carpeta == "" {
		return e
	}
	if datos, err := os.ReadFile(filepath.Join(carpeta, nombreUsuario)); err == nil {
		e.Usuario = strings.TrimSpace(string(datos))
	}
	_, e.TikTok = rutaSesion(carpeta, nombreCookiesTikTok)
	ruta, ok := rutaCookies(carpeta)
	e.Sesion = ok
	if ok {
		if info, err := os.Stat(ruta); err == nil {
			e.Vencida = vencidaCon(archivoVencida, info.ModTime().UnixNano())
		}
	}
	return e
}

// RutaVencida es la ruta del archivo de vencimiento dentro de la carpeta de datos.
func RutaVencida(carpetaDatos string) string {
	return filepath.Join(carpetaDatos, NombreVencida)
}

// textoError junta el mensaje y el detalle de un error, para buscar en él si X pidió sesión.
func textoError(err error) string {
	var eu ErrorUsuario
	if errors.As(err, &eu) {
		return eu.Texto + " " + eu.Detalle
	}
	return err.Error()
}

// insertarAntesDe pone extra en args antes de los últimos n elementos (el enlace, y en yt-dlp también "--").
func insertarAntesDe(args []string, n int, extra []string) []string {
	if len(extra) == 0 || n > len(args) {
		return args
	}
	corte := len(args) - n
	out := make([]string, 0, len(args)+len(extra))
	out = append(out, args[:corte]...)
	out = append(out, extra...)
	return append(out, args[corte:]...)
}
