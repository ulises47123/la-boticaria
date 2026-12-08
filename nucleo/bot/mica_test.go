package bot

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/ia"
)

// asistenteFalso es un Asistente de mentira: anota cada consulta (usuario|nombre|texto).
type asistenteFalso struct {
	mu        sync.Mutex
	activo    bool
	nombre    string
	respuesta string
	err       error
	consultas []string
}

func (a *asistenteFalso) Responder(_ context.Context, usuario, nombre, texto string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.consultas = append(a.consultas, usuario+"|"+nombre+"|"+texto)
	if a.err != nil {
		return "", a.err
	}
	return a.respuesta, nil
}

func (a *asistenteFalso) Activo() bool   { return a.activo }
func (a *asistenteFalso) Nombre() string { return a.nombre }

func (a *asistenteFalso) lista() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.consultas...)
}

// botMica arma un bot que responde a todos, con el asistente dado.
func botMica(g *grabador, a Asistente, cfg Config) *Bot {
	cfg.Responder = ResponderTodos
	return Nuevo(Opciones{
		Enviador: g,
		Config:   cfg,
		Reloj:    func() time.Time { return ahora },
		IA:       a,
	})
}

// mensajeDe arma un mensaje de otro chat con nombre de perfil.
func mensajeDe(remitente types.JID, id, texto, nombre string) *events.Message {
	e := evento(remitente, id, texto0(texto), false)
	e.Info.Sender = remitente
	e.Info.PushName = nombre
	return e
}

func texto0(s string) *waE2E.Message { return texto(s) }

func TestMicaRespondeCitandoElMensaje(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "¡Hola!"}
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica hola", "Ana"))
	if got := a.lista(); !reflect.DeepEqual(got, []string{"5491199999999|Ana|hola"}) {
		t.Fatalf("consultas = %q; se esperaba el número como ID y el PushName como nombre", got)
	}
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"texto:💬 *Mica:* ¡Hola!"}) {
		t.Fatalf("eventos = %q", ev)
	}
}

func TestMicaPrefijosYNombreDelAsistente(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: true, nombre: "Luna", respuesta: "ok"}
	b := botMica(g, a, Config{})
	correr(b,
		mensajeDe(otro, "M1", "!mica uno", "Ana"),
		mensajeDe(otro, "M2", "/luna dos", "Ana"),
		mensajeDe(otro, "M3", ".LUNA tres", "Ana"),
		mensajeDe(otro, "M4", "/micas no", "Ana"),
	)
	want := []string{"5491199999999|Ana|uno", "5491199999999|Ana|dos", "5491199999999|Ana|tres"}
	if got := a.lista(); !reflect.DeepEqual(got, want) {
		t.Fatalf("consultas = %q, se esperaba %q", got, want)
	}
}

func TestMicaAyudaSinPregunta(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: true, nombre: "Mica"}
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica", "Ana"))
	if len(a.lista()) != 0 {
		t.Fatalf("sin pregunta no debe consultar: %q", a.lista())
	}
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"texto:" + textoMicaVacia}) {
		t.Fatalf("eventos = %q", ev)
	}
}

func TestMicaPreguntaLarga(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: true, nombre: "Mica"}
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica "+strings.Repeat("a", 401), "Ana"))
	if len(a.lista()) != 0 {
		t.Fatal("una pregunta de más de 400 caracteres no debe llegar al motor")
	}
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"texto:" + textoMicaLarga}) {
		t.Fatalf("eventos = %q", ev)
	}
}

func TestMicaErrorDeUsuarioSeMuestra(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: true, nombre: "Mica",
		err: ia.ErrorUsuario{Texto: "Has alcanzado tus 5 consultas de hoy con Mica."}}
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica hola", "Ana"))
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"texto:Has alcanzado tus 5 consultas de hoy con Mica."}) {
		t.Fatalf("eventos = %q", ev)
	}
}

func TestMicaErrorTecnicoNoSaleAlChat(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: true, nombre: "Mica",
		err: fmt.Errorf("status 500: {\"error\":\"stack secreto sk-or-v1-abc\"}")}
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica hola", "Ana"))
	if ev := g.lista(); !reflect.DeepEqual(ev, []string{"texto:" + textoMicaFalla}) {
		t.Fatalf("eventos = %q; se esperaba solo el texto genérico", ev)
	}
}

func TestMicaIADesactivadaEnSilencio(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: false, nombre: "Mica", respuesta: "x"}
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica hola", "Ana"))
	if len(a.lista()) != 0 || len(g.lista()) != 0 {
		t.Fatalf("con la IA apagada no debe responder ni consultar: %q %q", a.lista(), g.lista())
	}
	if n := len(b.Registro().Ultimas(10)); n != 0 {
		t.Fatalf("con la IA apagada no debe quedar en el registro: %d entradas", n)
	}
}

func TestMicaComandoApagadoEnSilencio(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "x"}
	b := botMica(g, a, Config{Comandos: map[string]bool{"mica": false}})
	correr(b, mensajeDe(otro, "M1", "/mica hola", "Ana"))
	if len(a.lista()) != 0 || len(g.lista()) != 0 {
		t.Fatalf("con el comando mica apagado no debe responder: %q %q", a.lista(), g.lista())
	}
}

func TestMicaChatNoPermitidoCeroEnvios(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "x"}
	b := Nuevo(Opciones{
		Enviador: g,
		Config:   Config{Responder: ResponderLista, Permitidos: []string{yo.String()}},
		Reloj:    func() time.Time { return ahora },
		IA:       a,
	})
	correr(b, mensajeDe(otro, "M1", "/mica hola", "Ana"))
	if len(a.lista()) != 0 || len(g.lista()) != 0 {
		t.Fatalf("un chat no permitido no debe recibir nada: %q %q", a.lista(), g.lista())
	}
}

func TestMicaLIDUsaNumeroAlternativo(t *testing.T) {
	g := &grabador{}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "x"}
	b := botMica(g, a, Config{})
	e := mensajeDe(yoLID, "M1", "/mica hola", "Ana")
	e.Info.SenderAlt = types.NewJID("5491100000002", types.DefaultUserServer)
	correr(b, e)
	if got := a.lista(); !reflect.DeepEqual(got, []string{"5491100000002|Ana|hola"}) {
		t.Fatalf("con LID debía usar el número alternativo: %q", got)
	}
	// Sin número alternativo, queda el LID.
	a2 := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "x"}
	b2 := botMica(&grabador{}, a2, Config{})
	correr(b2, mensajeDe(yoLID, "M2", "/mica hola", "Ana"))
	if got := a2.lista(); !reflect.DeepEqual(got, []string{"123456789|Ana|hola"}) {
		t.Fatalf("sin número alternativo debía usar el LID: %q", got)
	}
}

func TestNumeroSueltoEnPermitidos(t *testing.T) {
	lista, err := normalizarJIDs([]string{"5491100000001", " 5491100000002@s.whatsapp.net "})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"5491100000001@s.whatsapp.net", "5491100000002@s.whatsapp.net"}; !reflect.DeepEqual(lista, want) {
		t.Fatalf("lista = %q, se esperaba %q", lista, want)
	}
}

// Los errores de descargas no muestran el detalle técnico (salida de yt-dlp) en el chat.
func TestErrorDeDescargaNoFiltraElDetalle(t *testing.T) {
	const salidaYtDlp = "exit status 1\nERROR: [youtube] abc123: Sign in to confirm you're not a bot. Use --cookies-from-browser"
	g := &grabador{ident: []types.JID{yo}}
	bd := &bajadorFalso{errBuscar: fmt.Errorf("%s", salidaYtDlp)}
	b := Nuevo(Opciones{Enviador: g, Config: Config{Responder: ResponderTodos}, Descargas: bd,
		Reloj: func() time.Time { return ahora }, IntervaloEdicion: -1})
	correr(b, mensajeDe(otro, "D1", "/buscar una canción", "Ana"))
	for _, ev := range g.lista() {
		if strings.Contains(ev, "ERROR") || strings.Contains(ev, "yt-dlp") || strings.Contains(ev, "cookies") || strings.Contains(ev, "Sign in") {
			t.Fatalf("se filtró el detalle técnico al chat: %q", ev)
		}
	}
	if ev := g.lista(); !containsStr(ev, "texto:"+textoNoBajoDetalle) {
		t.Fatalf("se esperaba el texto genérico de la descarga: %q", ev)
	}
}

// Un ErrorUsuario de descargas sí se muestra, pero sin el detalle.
func TestErrorDeDescargaUsuarioSinDetalle(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bd := &bajadorFalso{errBuscar: descargas.ErrorUsuario{Texto: "Ese video es privado o pide iniciar sesión.", Detalle: "ERROR: login required"}}
	b := Nuevo(Opciones{Enviador: g, Config: Config{Responder: ResponderTodos}, Descargas: bd,
		Reloj: func() time.Time { return ahora }, IntervaloEdicion: -1})
	correr(b, mensajeDe(otro, "D1", "/buscar algo", "Ana"))
	if ev := g.lista(); !containsStr(ev, "texto:Ese video es privado o pide iniciar sesión.") {
		t.Fatalf("falta el texto para el usuario: %q", ev)
	}
	for _, ev := range g.lista() {
		if strings.Contains(ev, "login required") {
			t.Fatalf("se filtró el detalle: %q", ev)
		}
	}
}

func containsStr(lista []string, s string) bool {
	for _, x := range lista {
		if x == s {
			return true
		}
	}
	return false
}
