package descargas

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// escribirCookies deja un cookies.txt de prueba (contenido ficticio) en la carpeta.
func escribirCookies(t *testing.T, carpeta, contenido string) string {
	t.Helper()
	ruta := filepath.Join(carpeta, nombreCookies)
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestEsX(t *testing.T) {
	buenos := []string{
		"https://x.com/i/status/2132177572494750082",
		"https://www.x.com/usuario/status/1",
		"https://mobile.twitter.com/usuario/status/1",
		"https://twitter.com/usuario/status/1",
	}
	for _, u := range buenos {
		if !esX(u) {
			t.Errorf("esX(%q) = false, se esperaba true", u)
		}
	}
	malos := []string{
		"https://x.com.evil.invalid/status/1",
		"https://notx.com/a",
		"https://tiktok.com/@a/video/1",
		"ftp://x.com/a",
		"no es un enlace",
	}
	for _, u := range malos {
		if esX(u) {
			t.Errorf("esX(%q) = true, se esperaba false", u)
		}
	}
}

func TestIDStatusX(t *testing.T) {
	if id, ok := idStatusX("https://x.com/i/status/2132177572494750082"); !ok || id != "2132177572494750082" {
		t.Errorf("idStatusX(i/status) = %q, %v", id, ok)
	}
	if id, ok := idStatusX("https://twitter.com/alguien/status/42?s=20"); !ok || id != "42" {
		t.Errorf("idStatusX(con query) = %q, %v", id, ok)
	}
	if _, ok := idStatusX("https://x.com/alguien"); ok {
		t.Error("un perfil no es un status")
	}
	if _, ok := idStatusX("https://tiktok.com/@a/video/1"); ok {
		t.Error("un enlace que no es de X no tiene id de X")
	}
}

func TestArgsCookiesXSoloConCuentaHostYCookies(t *testing.T) {
	carpeta := t.TempDir()
	ruta := escribirCookies(t, carpeta, "# Netscape HTTP Cookie File\n.x.com\tTRUE\t/\tTRUE\t0\tauth_token\tfalso\n")
	d := &Descargador{CuentaX: carpeta}
	const enlaceX = "https://x.com/i/status/1"

	if got := d.argsCookiesX(context.Background(), enlaceX); got != nil {
		t.Errorf("sin ConCuentaX no debe haber cookies: %v", got)
	}
	ctx := ConCuentaX(context.Background())
	want := []string{"--cookies", ruta}
	if got := d.argsCookiesX(ctx, enlaceX); !slices.Equal(got, want) {
		t.Errorf("argsCookiesX(x) = %v, se esperaba %v", got, want)
	}
	if got := d.argsCookiesX(ctx, "https://vt.tiktok.com/abc/"); got != nil {
		t.Errorf("las cookies nunca van a otros sitios: %v", got)
	}
	sinCookies := &Descargador{CuentaX: t.TempDir()}
	if got := sinCookies.argsCookiesX(ctx, enlaceX); got != nil {
		t.Errorf("sin cookies.txt no debe haber argumentos: %v", got)
	}
}

func TestRutaCookiesSoloSiNoEstaVacio(t *testing.T) {
	carpeta := t.TempDir()
	if _, ok := rutaCookies(carpeta); ok {
		t.Error("sin archivo no hay ruta")
	}
	escribirCookies(t, carpeta, "")
	if _, ok := rutaCookies(carpeta); ok {
		t.Error("un cookies.txt vacío no cuenta como sesión")
	}
	escribirCookies(t, carpeta, "algo")
	if _, ok := rutaCookies(carpeta); !ok {
		t.Error("un cookies.txt con contenido sí cuenta")
	}
	if _, ok := rutaCookies(""); ok {
		t.Error("sin carpeta no hay cookies")
	}
}

func TestInsertarAntesDe(t *testing.T) {
	args := []string{"-D", "c", "https://x.com/a"}
	got := insertarAntesDe(args, 1, []string{"--cookies", "r"})
	want := []string{"-D", "c", "--cookies", "r", "https://x.com/a"}
	if !slices.Equal(got, want) {
		t.Errorf("insertarAntesDe = %v, se esperaba %v", got, want)
	}
	if got := insertarAntesDe(args, 1, nil); !slices.Equal(got, args) {
		t.Errorf("sin extra no debe cambiar la lista: %v", got)
	}
}

func TestSesionVencidaSeMarcaUnaVez(t *testing.T) {
	carpeta := t.TempDir()
	escribirCookies(t, carpeta, "cookies de prueba")
	datos := t.TempDir()
	d := &Descargador{CuentaX: carpeta, VencidaArchivo: RutaVencida(datos)}

	ctx1, est1 := estadoDe(ConCuentaX(context.Background()))
	d.registrarFallaSesion(ctx1, true, "ERROR: AbortExtraction: 'Unavailable'")
	if !est1.fallaSesion || !est1.vencio {
		t.Fatalf("primera falla: fallaSesion=%v vencio=%v", est1.fallaSesion, est1.vencio)
	}
	if !VencioCuentaX(ctx1) {
		t.Error("VencioCuentaX debe ver la marca desde el mismo contexto")
	}
	if _, err := os.Stat(RutaVencida(datos)); err != nil {
		t.Fatalf("debe existir el archivo de vencimiento: %v", err)
	}
	if e := LeerEstadoCuentaX(carpeta, RutaVencida(datos)); !e.Sesion || !e.Vencida {
		t.Errorf("estado = %+v, se esperaba sesión y vencida", e)
	}

	// otra llamada con el mismo vencimiento: ya no avisa
	ctx2, est2 := estadoDe(ConCuentaX(context.Background()))
	d.registrarFallaSesion(ctx2, true, "login required")
	if est2.vencio {
		t.Error("el mismo vencimiento no debe avisar dos veces")
	}

	// cookies nuevas (otro mtime): la sesión deja de figurar vencida
	ruta := filepath.Join(carpeta, nombreCookies)
	nuevo := time.Now().Add(time.Hour)
	if err := os.Chtimes(ruta, nuevo, nuevo); err != nil {
		t.Fatal(err)
	}
	if e := LeerEstadoCuentaX(carpeta, RutaVencida(datos)); e.Vencida {
		t.Error("con cookies nuevas la sesión no debe figurar vencida")
	}
}

func TestSinCookiesUsadasNoMarcaVencida(t *testing.T) {
	carpeta := t.TempDir()
	escribirCookies(t, carpeta, "cookies")
	datos := t.TempDir()
	d := &Descargador{CuentaX: carpeta, VencidaArchivo: RutaVencida(datos)}
	ctx, est := estadoDe(context.Background())
	d.registrarFallaSesion(ctx, false, "401 Unauthorized")
	if !est.fallaSesion {
		t.Error("la falla de sesión igual se anota")
	}
	if est.vencio {
		t.Error("sin cookies usadas no hay vencimiento")
	}
	if _, err := os.Stat(RutaVencida(datos)); err == nil {
		t.Error("no debe escribirse el archivo de vencimiento")
	}
}

func TestTextoAjenoNoEsFallaDeSesion(t *testing.T) {
	d := &Descargador{}
	ctx, est := estadoDe(context.Background())
	d.registrarFallaSesion(ctx, true, "ERROR: No video could be found in this tweet")
	if est.fallaSesion || est.vencio {
		t.Error("'no video' no es una falla de sesión")
	}
}

func TestLeerEstadoCuentaX(t *testing.T) {
	carpeta := t.TempDir()
	if e := LeerEstadoCuentaX(carpeta, ""); e.Sesion || e.Usuario != "" {
		t.Errorf("sin nada, estado = %+v", e)
	}
	if err := os.WriteFile(filepath.Join(carpeta, nombreUsuario), []byte("mi_usuario\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	escribirCookies(t, carpeta, "cookies")
	e := LeerEstadoCuentaX(carpeta, "")
	if !e.Sesion || e.Usuario != "mi_usuario" || e.Vencida {
		t.Errorf("estado = %+v", e)
	}
	if LeerEstadoCuentaX("", "").Sesion {
		t.Error("sin carpeta no hay sesión")
	}
}

func TestPlanesParaX(t *testing.T) {
	lim := LimitesPorDefecto()
	nombres := func(ps []plan) []string {
		var n []string
		for _, p := range ps {
			n = append(n, p.nombre)
		}
		return n
	}
	const status = "https://x.com/i/status/2132177572494750082"
	d := &Descargador{GalleryDL: []string{"gdl"}}
	res := enlaceResuelto{url: status}
	want := []string{"gallery-dl", "yt-dlp", "vxtwitter", "vista previa"}
	if got := nombres(d.planesPara(res, lim)); !slices.Equal(got, want) {
		t.Errorf("planes X = %v, se esperaba %v", got, want)
	}
	// sin gallery-dl
	d.GalleryDL = nil
	want = []string{"yt-dlp", "vxtwitter", "vista previa"}
	if got := nombres(d.planesPara(res, lim)); !slices.Equal(got, want) {
		t.Errorf("planes X sin gallery-dl = %v, se esperaba %v", got, want)
	}
	// un perfil de X no es un status: sin vxtwitter
	res = enlaceResuelto{url: "https://x.com/alguien"}
	want = []string{"yt-dlp", "vista previa"}
	if got := nombres(d.planesPara(res, lim)); !slices.Equal(got, want) {
		t.Errorf("planes de perfil = %v, se esperaba %v", got, want)
	}
}

func TestPlanVxTwitterSoloSiEstaEncendido(t *testing.T) {
	p := (&Descargador{}).planVxTwitter("https://x.com/i/status/1", LimitesPorDefecto())
	if p.activo == nil {
		t.Fatal("el plan vxtwitter debe tener condición de encendido")
	}
	if p.activo(context.Background()) {
		t.Error("sin ConVxTwitter el plan está apagado")
	}
	if !p.activo(ConVxTwitter(context.Background(), true)) {
		t.Error("con ConVxTwitter(true) el plan está encendido")
	}
}

func TestCadenaSaltaPlanInactivo(t *testing.T) {
	var corrio []string
	r := &Resultado{Titulo: "ok"}
	p := doblePlan("vxtwitter", &corrio, nil, r)
	p.activo = func(context.Context) bool { return false }
	_, err := (&Descargador{}).cadena(context.Background(), t.TempDir(), &emisor{ahora: time.Now}, []plan{p}, nil)
	if len(corrio) != 0 {
		t.Errorf("un plan inactivo no debe correr: %v", corrio)
	}
	if err == nil {
		t.Error("sin planes que corran debe haber error")
	}
}

func TestPideSesionXEnErrorUsuario(t *testing.T) {
	err := ErrorUsuario{Texto: textoGenerico, PideSesionX: true}
	var eu ErrorUsuario
	if !errors.As(publico(err), &eu) || !eu.PideSesionX {
		t.Error("publico debe conservar PideSesionX")
	}
}

func TestLeerSensibleGallery(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "01.json")
	if err := os.WriteFile(ruta, []byte(`{"desc":"x","possibly_sensitive":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if !leerSensibleGallery(ruta) {
		t.Error("possibly_sensitive true debe marcar sensible")
	}
	if err := os.WriteFile(ruta, []byte(`{"desc":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if leerSensibleGallery(ruta) {
		t.Error("sin el dato no es sensible")
	}
	if leerSensibleGallery(filepath.Join(dir, "no-existe.json")) {
		t.Error("un archivo inexistente no es sensible")
	}
}
