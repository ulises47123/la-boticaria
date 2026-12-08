package bot

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
)

// servidorDeEnlaces sirve un contenido fijo con un Content-Type y cuenta las visitas.
func servidorDeEnlaces(t *testing.T, ct string, cuerpo []byte) (*httptest.Server, *int32) {
	t.Helper()
	var visitas int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&visitas, 1)
		if ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		_, _ = w.Write(cuerpo)
	}))
	t.Cleanup(srv.Close)
	return srv, &visitas
}

func TestIpPrivada(t *testing.T) {
	privadas := []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "172.31.255.255", "192.168.1.1", "169.254.10.10", "::1", "fc00::1", "fd12::5", "fe80::1", "0.0.0.0"}
	publicas := []string{"8.8.8.8", "172.32.0.1", "190.1.2.3", "2606:4700::1111"}
	for _, ip := range privadas {
		if !ipPrivada(parseIP(t, ip)) {
			t.Errorf("%s debía ser privada", ip)
		}
	}
	for _, ip := range publicas {
		if ipPrivada(parseIP(t, ip)) {
			t.Errorf("%s no debía ser privada", ip)
		}
	}
}

func TestBajarDirectoBloqueaRedLocal(t *testing.T) {
	srv, visitas := servidorDeEnlaces(t, "image/png", []byte("png"))
	_, err := bajarDirectoConCliente(t, nuevoClienteEnlaces(false), srv.URL+"/foto.png")
	if err == nil {
		t.Fatal("una dirección 127.0.0.1 no debía bajarse")
	}
	if n := atomic.LoadInt32(visitas); n != 0 {
		t.Fatalf("el servidor local recibió %d visitas", n)
	}
	// Por nombre: localhost resuelve a 127.0.0.1 y también se bloquea.
	host := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
	if _, err := bajarDirectoConCliente(t, nuevoClienteEnlaces(false), host+"/foto.png"); err == nil {
		t.Fatal("localhost no debía bajarse")
	}
	if n := atomic.LoadInt32(visitas); n != 0 {
		t.Fatalf("localhost llegó al servidor local (%d visitas)", n)
	}
}

func TestBajarDirectoImagenYPagina(t *testing.T) {
	cliente := nuevoClienteEnlaces(true)
	srv, _ := servidorDeEnlaces(t, "image/png", []byte("png-datos"))
	datos, esImagen, err := bajarDirecto(context.Background(), cliente, srv.URL+"/x")
	if err != nil || !esImagen || string(datos) != "png-datos" {
		t.Fatalf("imagen: datos=%q esImagen=%v err=%v", datos, esImagen, err)
	}

	pagina, _ := servidorDeEnlaces(t, "text/html; charset=utf-8", []byte("<html></html>"))
	_, esImagen, err = bajarDirecto(context.Background(), cliente, pagina.URL+"/video")
	if err != nil || esImagen {
		t.Fatalf("página: esImagen=%v err=%v; quiero false sin error", esImagen, err)
	}

	// Sin Content-Type de imagen, la extensión decide.
	jpg, _ := servidorDeEnlaces(t, "application/octet-stream", []byte("jpg-datos"))
	datos, esImagen, err = bajarDirecto(context.Background(), cliente, jpg.URL+"/foto.jpg")
	if err != nil || !esImagen || string(datos) != "jpg-datos" {
		t.Fatalf("por extensión: esImagen=%v err=%v", esImagen, err)
	}
}

func TestBajarDirectoTamanoMaximo(t *testing.T) {
	grande := make([]byte, tamanoMaxEnlace+10)
	srv, _ := servidorDeEnlaces(t, "image/jpeg", grande)
	if _, _, err := bajarDirecto(context.Background(), nuevoClienteEnlaces(true), srv.URL+"/g.jpg"); err == nil {
		t.Fatal("una imagen de más de 15 MB no debía bajarse")
	}
}

func TestBajarDirectoRechazaEsquemaYRedireccionPrivada(t *testing.T) {
	if _, _, err := bajarDirecto(context.Background(), nuevoClienteEnlaces(true), "ftp://ejemplo.com/a.png"); err == nil {
		t.Fatal("un esquema ftp no debía aceptarse")
	}
	// Una redirección a una dirección local se bloquea aunque el enlace inicial sea público (aquí se
	// simula: el primer salto va a un servidor local permitido por el cliente de prueba, y el cliente
	// real bloquea el segundo salto a la misma dirección).
	destino, visitas := servidorDeEnlaces(t, "image/png", []byte("png"))
	salto := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destino.URL+"/png", http.StatusFound)
	}))
	t.Cleanup(salto.Close)
	if _, _, err := bajarDirecto(context.Background(), nuevoClienteEnlaces(false), salto.URL+"/inicio"); err == nil {
		t.Fatal("una redirección a red local no debía seguirse")
	}
	if n := atomic.LoadInt32(visitas); n != 0 {
		t.Fatalf("la redirección llegó al destino local (%d visitas)", n)
	}
}

// Sticker de imagen desde un enlace (/s): se baja la imagen y sale un sticker estático.
func TestStickerDeEnlaceImagen(t *testing.T) {
	srv, _ := servidorDeEnlaces(t, "image/png", []byte("png"))
	g := &grabador{ident: []types.JID{yo}}
	b := botTodos(g, &convFake{g: g}, nil)
	b.clienteEnlaces = nuevoClienteEnlaces(true)
	correr(b, evento(otro, "E1", texto("/s "+srv.URL+"/foto.png"), false))
	verificarSecuencia(t, g, []string{"conv:StickerDeImagen", "sticker:webp:false"})
}

// Un enlace citado sirve igual.
func TestStickerDeEnlaceCitado(t *testing.T) {
	srv, _ := servidorDeEnlaces(t, "image/png", []byte("png"))
	g := &grabador{ident: []types.JID{yo}}
	b := botTodos(g, &convFake{g: g}, nil)
	b.clienteEnlaces = nuevoClienteEnlaces(true)
	citado := texto("mirá esto " + srv.URL + "/foto.png")
	correr(b, evento(otro, "E2", conCita("/s", "STANZA", citado), false))
	verificarSecuencia(t, g, []string{"conv:StickerDeImagen", "sticker:webp:false"})
}

// /sa con una imagen: no hay sonido que sacar.
func TestStickerConSonidoDeImagenAvisa(t *testing.T) {
	srv, _ := servidorDeEnlaces(t, "image/png", []byte("png"))
	g := &grabador{ident: []types.JID{yo}}
	b := botTodos(g, &convFake{g: g}, nil)
	b.clienteEnlaces = nuevoClienteEnlaces(true)
	correr(b, evento(otro, "E3", texto("/sa "+srv.URL+"/foto.png"), false))
	verificarSecuencia(t, g, []string{"texto:/sa solo saca el audio de un video."})
}

// Una página (p. ej. TikTok) se baja con descargas y sale un sticker animado.
func TestStickerDePaginaAnimado(t *testing.T) {
	pagina, _ := servidorDeEnlaces(t, "text/html", []byte("<html></html>"))
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{video: videoPrueba}
	b := botTodos(g, &convFake{g: g}, bj)
	b.clienteEnlaces = nuevoClienteEnlaces(true)
	enlace := pagina.URL + "/video"
	correr(b, evento(otro, "E4", texto("/s "+enlace), false))
	if got := bj.lista(); len(got) != 1 || got[0] != "enlace:"+enlace {
		t.Fatalf("descargas recibió %q", got)
	}
	verificarSecuencia(t, g, []string{"conv:StickerAnimado:6", "sticker:webp:true"})
}

// Una página con /sa: el video se convierte con sonido.
func TestStickerConSonidoDePagina(t *testing.T) {
	pagina, _ := servidorDeEnlaces(t, "text/html", []byte("<html></html>"))
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{video: videoPrueba}
	b := botTodos(g, &convFake{g: g}, bj)
	b.clienteEnlaces = nuevoClienteEnlaces(true)
	correr(b, evento(otro, "E5", texto("/sa "+pagina.URL+"/v"), false))
	verificarSecuencia(t, g, []string{"conv:StickerConSonido", "conv:Dimensiones", "sticker-sonido"})
}

// Sin el permiso de red local, un enlace a 127.0.0.1 no se baja: queda el texto genérico y no sale sticker.
func TestStickerDeEnlaceLocalNoSeBaja(t *testing.T) {
	srv, visitas := servidorDeEnlaces(t, "image/png", []byte("png"))
	g := &grabador{ident: []types.JID{yo}}
	b := botTodos(g, &convFake{g: g}, nil)
	correr(b, evento(otro, "E6", texto("/s "+srv.URL+"/foto.png"), false))
	if n := atomic.LoadInt32(visitas); n != 0 {
		t.Fatalf("se visitó la red local (%d)", n)
	}
	for _, e := range g.lista() {
		if strings.HasPrefix(e, "sticker") {
			t.Fatalf("no debía salir sticker: %q", g.lista())
		}
	}
}

// Un /s con texto (sin enlace) sigue haciendo el sticker de texto.
func TestStickerDeTextoSigueIgual(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	b := botTodos(g, &convFake{g: g}, nil)
	correr(b, evento(otro, "E7", texto("/s hola mundo"), false))
	verificarSecuencia(t, g, []string{"conv:StickerDeTexto:hola mundo", "sticker:webp:false"})
}

// bajarDirectoConCliente prueba bajarDirecto con un plazo corto.
func bajarDirectoConCliente(t *testing.T, cliente *http.Client, enlace string) ([]byte, error) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	datos, _, err := bajarDirecto(ctx, cliente, enlace)
	return datos, err
}

func parseIP(t *testing.T, s string) net.IP {
	t.Helper()
	ip := net.ParseIP(s)
	if ip == nil {
		t.Fatalf("IP inválida %q", s)
	}
	return ip
}

var _ = descargas.Video{}

// botTodos arma un bot que responde a cualquier chat, con los dobles dados y sin espera entre ediciones.
func botTodos(g *grabador, c Conversor, bj Descargas) *Bot {
	return Nuevo(Opciones{
		Enviador:         g,
		Conversor:        c,
		Descargas:        bj,
		Config:           Config{Responder: ResponderTodos},
		Reloj:            func() time.Time { return ahora },
		IntervaloEdicion: -1,
	})
}

// verificarSecuencia comprueba que los eventos esperados aparecen en el orden dado (puede haber otros
// en medio: el progreso de cada pedido, por ejemplo).
func verificarSecuencia(t *testing.T, g *grabador, esperados []string) {
	t.Helper()
	got := g.lista()
	i := 0
	for _, e := range got {
		if i < len(esperados) && e == esperados[i] {
			i++
		}
	}
	if i != len(esperados) {
		t.Errorf("envíos:\n got  %q\n want (en orden) %q", got, esperados)
	}
}
