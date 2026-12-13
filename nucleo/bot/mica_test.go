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

// asistenteFalso es un Asistente de mentira: anota cada consulta (usuario|nombre|texto) y el chat de
// cada una, y guarda las asignaciones de prompt por chat en memoria.
type asistenteFalso struct {
	mu            sync.Mutex
	activo        bool
	nombre        string
	respuesta     string
	err           error
	consultas     []string
	chats         []string
	prompts       []ia.Prompt
	promptGeneral string
	porChat       map[string]string
	// notasRecibidas guarda las notas de cada consulta (notas_test.go).
	notasRecibidas [][]ia.Nota
	// herramientasRecibidas guarda las herramientas ofrecidas en cada consulta; accion es lo que la IA "pide".
	herramientasRecibidas [][]string
	accion                *ia.Accion
}

func (a *asistenteFalso) Responder(_ context.Context, chat, usuario, nombre, texto string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.consultas = append(a.consultas, usuario+"|"+nombre+"|"+texto)
	a.chats = append(a.chats, chat)
	if a.err != nil {
		return "", a.err
	}
	return a.respuesta, nil
}

func (a *asistenteFalso) Activo() bool   { return a.activo }
func (a *asistenteFalso) Nombre() string { return a.nombre }

func (a *asistenteFalso) Prompts() []ia.Prompt {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]ia.Prompt(nil), a.prompts...)
}

func (a *asistenteFalso) PromptActivo() string { return a.promptGeneral }

func (a *asistenteFalso) PromptDeChat(chat string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id, ok := a.porChat[chat]
	return id, ok
}

// AsignarPromptChat sigue las mismas reglas que ia.Motor: "" quita, un id inexistente es error.
func (a *asistenteFalso) AsignarPromptChat(chat, id, _ string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if id == "" {
		delete(a.porChat, chat)
		return nil
	}
	for _, p := range a.prompts {
		if p.ID == id {
			if a.porChat == nil {
				a.porChat = map[string]string{}
			}
			a.porChat[chat] = id
			return nil
		}
	}
	return fmt.Errorf("No encontré ese prompt.")
}

func (a *asistenteFalso) lista() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.consultas...)
}

// promptsDePrueba son los prompts que ve el asistente falso en las pruebas de /mica modo.
func promptsDePrueba() []ia.Prompt {
	return []ia.Prompt{
		{ID: "normal", Nombre: "Normal", Texto: "x"},
		{ID: "coqueta", Nombre: "Coqueta", Texto: "x"},
		{ID: "picara", Nombre: "Pícara", Texto: "x"},
	}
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

// mensajeDueno arma un mensaje enviado desde la propia cuenta (el dueño), en el chat dado.
func mensajeDueno(chat types.JID, id, texto string) *events.Message {
	return evento(chat, id, texto0(texto), true)
}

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

// asistenteConPrompts arma un asistente falso con prompts de prueba y el general "normal".
func asistenteConPrompts(nombre string) *asistenteFalso {
	return &asistenteFalso{activo: true, nombre: nombre, respuesta: "ok", prompts: promptsDePrueba(), promptGeneral: "normal"}
}

// textosDe devuelve solo los textos enviados (sin el prefijo "texto:").
func textosDe(g *grabador) []string {
	var out []string
	for _, ev := range g.lista() {
		if strings.HasPrefix(ev, "texto:") {
			out = append(out, strings.TrimPrefix(ev, "texto:"))
		}
	}
	return out
}

func TestMicaModoSinArgumentoMuestraModoYLista(t *testing.T) {
	g := &grabador{}
	a := asistenteConPrompts("Mica")
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica modo", "Ana"))
	textos := textosDe(g)
	if len(textos) != 1 {
		t.Fatalf("textos = %q", textos)
	}
	for _, want := range []string{"Modo de este chat: general (*Normal*).", "- Coqueta (coqueta)", "- Pícara (picara)", "/mica modo general"} {
		if !strings.Contains(textos[0], want) {
			t.Errorf("falta %q en la respuesta: %q", want, textos[0])
		}
	}
	if len(a.lista()) != 0 {
		t.Fatal("/mica modo no debe consultar al motor")
	}
}

func TestMicaModoAsignaPorNombreSinMayusculasNiTildes(t *testing.T) {
	g := &grabador{}
	a := asistenteConPrompts("Mica")
	b := botMica(g, a, Config{})
	clave := otro.ToNonAD().String()
	correr(b, mensajeDueno(otro, "M1", "/mica modo COQUETA"))
	if id, ok := a.PromptDeChat(clave); !ok || id != "coqueta" {
		t.Fatalf("asignación = %q, %v; se esperaba coqueta", id, ok)
	}
	correr(b, mensajeDueno(otro, "M2", "/mica modo pICARA"))
	if id, _ := a.PromptDeChat(clave); id != "picara" {
		t.Fatalf("por nombre con tilde no asignó: %q", id)
	}
	correr(b, mensajeDueno(otro, "M3", "/mica modo normal"))
	if _, ok := a.PromptDeChat(clave); ok {
		t.Fatal("/mica modo normal debe quitar la asignación")
	}
	textos := textosDe(g)
	if !containsStr(textos, "Listo: en este chat Mica usa el prompt *Coqueta*.") {
		t.Errorf("falta el aviso de asignación: %q", textos)
	}
	if !containsStr(textos, "Listo: en este chat Mica vuelve al prompt general.") {
		t.Errorf("falta el aviso de quitar: %q", textos)
	}
}

func TestMicaModoPorIdYGeneral(t *testing.T) {
	g := &grabador{}
	a := asistenteConPrompts("Mica")
	b := botMica(g, a, Config{})
	clave := otro.ToNonAD().String()
	correr(b, mensajeDueno(otro, "M1", "/mica modo picara"))
	if id, _ := a.PromptDeChat(clave); id != "picara" {
		t.Fatalf("por id no asignó: %q", id)
	}
	correr(b, mensajeDueno(otro, "M2", "/mica modo General"))
	if _, ok := a.PromptDeChat(clave); ok {
		t.Fatal("/mica modo general debe quitar la asignación")
	}
}

func TestMicaModoPromptInexistente(t *testing.T) {
	g := &grabador{}
	a := asistenteConPrompts("Mica")
	b := botMica(g, a, Config{})
	correr(b, mensajeDueno(otro, "M1", "/mica modo rarisima"))
	if _, ok := a.PromptDeChat(otro.ToNonAD().String()); ok {
		t.Fatal("un prompt inexistente no debe asignarse")
	}
	if textos := textosDe(g); !containsStr(textos, "No encontré ese prompt. Escribí solo /mica modo para ver la lista.") {
		t.Fatalf("respuesta = %q", textos)
	}
}

func TestMicaModoSoloDuenoYAdministradores(t *testing.T) {
	// Un extraño recibe el aviso y no cambia nada.
	g := &grabador{ident: []types.JID{yo}}
	a := asistenteConPrompts("Mica")
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica modo coqueta", "Ana"))
	if _, ok := a.PromptDeChat(otro.ToNonAD().String()); ok {
		t.Fatal("un extraño cambió el modo")
	}
	if !containsStr(textosDe(g), textoModoSinPermiso) {
		t.Fatalf("falta el aviso de permisos: %q", textosDe(g))
	}

	// El dueño de la cuenta (mensaje propio) sí puede.
	correr(b, evento(otro, "M2", texto0("/mica modo coqueta"), true))
	if id, _ := a.PromptDeChat(otro.ToNonAD().String()); id != "coqueta" {
		t.Fatalf("el dueño no pudo cambiar el modo: %q", id)
	}

	// Un administrador de la lista también puede.
	admin := types.NewJID("5491155550001", types.DefaultUserServer)
	ba := Nuevo(Opciones{Enviador: g, Config: Config{Responder: ResponderTodos, Administradores: []string{admin.String()}},
		Reloj: func() time.Time { return ahora }, IA: a})
	chatAdmin := types.NewJID("5491177770000", types.DefaultUserServer)
	correr(ba, mensajeDe(chatAdmin, "M3", "/mica modo picara", "Ana"))
	if _, ok := a.PromptDeChat(chatAdmin.ToNonAD().String()); ok {
		t.Fatal("el mensaje de un administrador que no es el remitente no debe contar")
	}
	e := mensajeDe(chatAdmin, "M4", "/mica modo picara", "Ana")
	e.Info.Sender = admin
	correr(ba, e)
	if id, _ := a.PromptDeChat(chatAdmin.ToNonAD().String()); id != "picara" {
		t.Fatalf("el administrador no pudo cambiar el modo: %q", id)
	}
}

func TestMicaModoConNombreDelAsistente(t *testing.T) {
	g := &grabador{}
	a := asistenteConPrompts("Soledad")
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", ".soledad modo", "Ana"))
	if textos := textosDe(g); len(textos) != 1 || !strings.Contains(textos[0], "/soledad modo general") {
		t.Fatalf("con el nombre Soledad debe mostrar el comando con ese nombre: %q", textos)
	}
	correr(b, mensajeDueno(otro, "M2", ".soledad modo coqueta"))
	if id, _ := a.PromptDeChat(otro.ToNonAD().String()); id != "coqueta" {
		t.Fatalf("con .soledad no asignó: %q", id)
	}
	// /mica sigue funcionando junto al nombre del asistente.
	correr(b, mensajeDueno(otro, "M3", "/mica modo normal"))
	if _, ok := a.PromptDeChat(otro.ToNonAD().String()); ok {
		t.Fatal("/mica modo normal debe quitar la asignación también con otro nombre")
	}
}

func TestMicaPasaElChatAlMotor(t *testing.T) {
	g := &grabador{}
	a := asistenteConPrompts("Mica")
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica hola", "Ana"))
	if len(a.chats) != 1 || a.chats[0] != otro.ToNonAD().String() {
		t.Fatalf("el chat que llegó al motor = %q", a.chats)
	}
}

func TestMicaModoAsistenteApagadoEnSilencio(t *testing.T) {
	g := &grabador{}
	a := asistenteConPrompts("Mica")
	a.activo = false
	b := botMica(g, a, Config{})
	correr(b, mensajeDe(otro, "M1", "/mica modo coqueta", "Ana"))
	if len(g.lista()) != 0 {
		t.Fatalf("con la IA apagada /mica modo no debe responder: %q", g.lista())
	}
}
