package bot

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/ia"
)

// notasFalsas es un Notas de mentira: el contexto que devuelve, y el registro de llamadas.
type notasFalsas struct {
	mu          sync.Mutex
	activo      bool
	hallazgos   []Hallazgo
	errContexto error
	agregadas   []string // tipo|texto
	pedidas     []string // personal|pregunta
}

func nuevasNotas(activo bool) *notasFalsas {
	return &notasFalsas{activo: activo}
}

func (n *notasFalsas) Activo() bool { return n.activo }

func (n *notasFalsas) Contexto(_ context.Context, personal bool, pregunta string, _ time.Time) ([]Hallazgo, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.pedidas = append(n.pedidas, boolTexto(personal)+"|"+pregunta)
	if n.errContexto != nil {
		return nil, n.errContexto
	}
	return append([]Hallazgo(nil), n.hallazgos...), nil
}

func (n *notasFalsas) AgregarNota(tipo, texto string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.agregadas = append(n.agregadas, tipo+"|"+texto)
	return nil
}

func boolTexto(b bool) string {
	if b {
		return "personal"
	}
	return "publica"
}

// ResponderConHerramientas de asistenteFalso: registra las notas y las herramientas que recibió la IA, y
// devuelve el texto y la acción que se le pusieron.
func (a *asistenteFalso) ResponderConHerramientas(ctx context.Context, chat, usuario, nombre, texto string, notas []ia.Nota, herramientas []string) (ia.Respuesta, error) {
	a.mu.Lock()
	a.notasRecibidas = append(a.notasRecibidas, append([]ia.Nota{}, notas...))
	a.herramientasRecibidas = append(a.herramientasRecibidas, append([]string{}, herramientas...))
	accion := a.accion
	a.mu.Unlock()
	t, err := a.Responder(ctx, chat, usuario, nombre, texto)
	if err != nil {
		return ia.Respuesta{}, err
	}
	return ia.Respuesta{Texto: t, Accion: accion}, nil
}

// botNotas arma un bot de prueba con el asistente y las notas dados; el dueño es yo.
func botNotas(g *grabador, a Asistente, n Notas) *Bot {
	return Nuevo(Opciones{
		Enviador: g,
		Config:   Config{Responder: ResponderTodos},
		Reloj:    func() time.Time { return ahora },
		IA:       a,
		Notas:    n,
	})
}

func TestNotaDelDuenoPersonalPorDefecto(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	correr(b, mensajeDueno(yo, "N2", "/nota llamar a Ana"))
	if !reflect.DeepEqual(n.agregadas, []string{"personal|llamar a Ana"}) {
		t.Fatalf("agregadas = %q", n.agregadas)
	}
	if !reflect.DeepEqual(g.lista(), []string{"texto:Anotado (personal)."}) {
		t.Fatalf("eventos = %q", g.lista())
	}
}

func TestNotaPublicaConPublicaOPublicaConTilde(t *testing.T) {
	for _, cmd := range []string{"/nota publica Abrimos de 9 a 13", "/nota pública Abrimos de 9 a 13"} {
		g := &grabador{ident: []types.JID{yo}}
		n := nuevasNotas(true)
		b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
		correr(b, mensajeDueno(grupo, "NP", cmd))
		if !reflect.DeepEqual(n.agregadas, []string{"publica|Abrimos de 9 a 13"}) {
			t.Fatalf("%s: agregadas = %q", cmd, n.agregadas)
		}
		if !reflect.DeepEqual(g.lista(), []string{"texto:Anotado (pública: la puede consultar cualquiera)."}) {
			t.Fatalf("%s: eventos = %q", cmd, g.lista())
		}
	}
}

func TestNotaSinTextoPideElTexto(t *testing.T) {
	for _, cmd := range []string{"/nota", "/nota publica"} {
		g := &grabador{ident: []types.JID{yo}}
		n := nuevasNotas(true)
		b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
		correr(b, mensajeDueno(yo, "N3", cmd))
		want := "texto:Escribí la nota después del comando: /nota comprar pan el viernes"
		if !reflect.DeepEqual(g.lista(), []string{want}) || len(n.agregadas) != 0 {
			t.Fatalf("%s: eventos = %q, agregadas = %q", cmd, g.lista(), n.agregadas)
		}
	}
}

func TestNotaDeOtroOApagadaEnSilencio(t *testing.T) {
	casos := map[string]struct {
		n *notasFalsas
		e *events.Message
	}{
		"otro remitente":    {nuevasNotas(true), mensajeDe(otro, "N4", "/nota secreto", "Ana")},
		"Mis notas apagado": {nuevasNotas(false), mensajeDueno(yo, "N5", "/nota algo")},
	}
	for nombre, c := range casos {
		g := &grabador{ident: []types.JID{yo}}
		b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, c.n)
		correr(b, c.e)
		if len(g.lista()) != 0 || len(c.n.agregadas) != 0 {
			t.Errorf("%s: eventos %q, agregadas %q (silencio total)", nombre, g.lista(), c.n.agregadas)
		}
	}
}

// Quien pregunta es el dueño en «Yo»: la IA recibe el pedido con personal=true.
func TestMicaEnYoPideConPersonal(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.hallazgos = []Hallazgo{{Fuente: "Notas de WhatsApp", Texto: "dentista el viernes 18", Personal: true}}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "El viernes 18"}
	b := botNotas(g, a, n)
	correr(b, mensajeDueno(yo, "M1", "/mica cuándo es el dentista"))
	if !reflect.DeepEqual(n.pedidas, []string{"personal|cuándo es el dentista"}) {
		t.Fatalf("pedidas = %q", n.pedidas)
	}
	if !reflect.DeepEqual(a.notasRecibidas, [][]ia.Nota{{{Fuente: "Notas de WhatsApp", Texto: "dentista el viernes 18", Personal: true}}}) {
		t.Fatalf("notas que llegaron a la IA = %+v", a.notasRecibidas)
	}
}

// El dueño en un grupo no tiene el chat «Yo»: pide sin personal, aunque sea él quien escribe.
func TestMicaDuenoEnGrupoNoEsPersonal(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "x"}
	b := botNotas(g, a, n)
	correr(b, mensajeDueno(grupo, "M2", "/mica cuándo es el dentista"))
	if !reflect.DeepEqual(n.pedidas, []string{"publica|cuándo es el dentista"}) {
		t.Fatalf("en un grupo, aunque sea el dueño, no es personal: %q", n.pedidas)
	}
}

// Otro en un grupo: solo ve las públicas (personal=false).
func TestMicaOtroEnGrupoSoloPublicas(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.hallazgos = []Hallazgo{{Fuente: "Horario", Texto: "De 9 a 13", Personal: false}}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "De 9 a 13"}
	b := botNotas(g, a, n)
	correr(b, mensajeDe(grupo, "M3", "/mica a qué hora abren", "Ana"))
	if !reflect.DeepEqual(n.pedidas, []string{"publica|a qué hora abren"}) {
		t.Fatalf("pedidas = %q", n.pedidas)
	}
	if !reflect.DeepEqual(a.notasRecibidas, [][]ia.Nota{{{Fuente: "Horario", Texto: "De 9 a 13"}}}) {
		t.Fatalf("notas = %+v", a.notasRecibidas)
	}
}

// Si no hay notas aplicables, la IA recibe una lista vacía y responde normal.
func TestMicaSinNotasAplicablesRespondeNormal(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "hola"}
	b := botNotas(g, a, n)
	correr(b, mensajeDe(grupo, "M4", "/mica hola", "Ana"))
	if len(a.notasRecibidas) != 1 || len(a.notasRecibidas[0]) != 0 {
		t.Fatalf("sin notas aplicables la lista va vacía: %+v", a.notasRecibidas)
	}
}

func TestMicaConNotasApagadasNoBusca(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(false)
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "hola"}
	b := botNotas(g, a, n)
	correr(b, mensajeDe(grupo, "M5", "/mica hola", "Ana"))
	if len(n.pedidas) != 0 {
		t.Fatalf("con Mis notas apagado no se busca: %q", n.pedidas)
	}
}

func TestMicaErrorAlLeerNotasNoRespondeConInventos(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.errContexto = errors.New("falla de prueba")
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "inventado"}
	b := botNotas(g, a, n)
	correr(b, mensajeDe(grupo, "M6", "/mica algo", "Ana"))
	if !reflect.DeepEqual(g.lista(), []string{"texto:*No pude leer tus notas ahora.*"}) {
		t.Fatalf("eventos = %q", g.lista())
	}
	if len(a.notasRecibidas) != 0 {
		t.Fatal("con error de notas no se debe llamar a la IA")
	}
}

// /mica base ya no es un comando: es una pregunta más.
func TestMicaBaseYaNoEsComando(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "ok"}
	b := botNotas(g, a, n)
	correr(b, mensajeDueno(grupo, "M7", "/mica base"))
	if len(n.agregadas) != 0 || len(a.notasRecibidas) != 1 {
		t.Fatalf("/mica base tiene que tratarse como pregunta: agregadas %q, IA %+v", n.agregadas, a.notasRecibidas)
	}
}

func TestInterpretarNota(t *testing.T) {
	casos := []struct{ entrada, tipo, cuerpo string }{
		{"llamar a Ana", "personal", "llamar a Ana"},
		{"publica Abrimos a las 9", "publica", "Abrimos a las 9"},
		{"Pública  con dos espacios", "publica", "con dos espacios"},
		{"publicación del mes", "personal", "publicación del mes"},
		{"publica", "publica", ""},
	}
	for _, c := range casos {
		tipo, cuerpo := interpretarNota(c.entrada)
		if tipo != c.tipo || cuerpo != c.cuerpo {
			t.Errorf("interpretarNota(%q) = %q, %q; se esperaba %q, %q", c.entrada, tipo, cuerpo, c.tipo, c.cuerpo)
		}
	}
}

func TestNotaEsPalabraReservada(t *testing.T) {
	for _, p := range PalabrasReservadas() {
		if p == "nota" {
			return
		}
	}
	t.Fatal("nota debe estar en las palabras reservadas")
}

func TestAyudaMuestraNotaSoloConRAGActivoYAdmin(t *testing.T) {
	n := nuevasNotas(true)
	b := botNotas(&grabador{ident: []types.JID{yo}}, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	if !tieneComando(b.ComandosAyuda(true, false), "nota") {
		t.Fatal("con Mis notas activo y admin debe listarse /nota")
	}
	if tieneComando(b.ComandosAyuda(false, false), "nota") {
		t.Fatal("sin ser admin no debe listarse /nota")
	}
	for _, c := range b.ComandosAyuda(true, false) {
		if c.Nombre == "mica base" {
			t.Fatal("la ayuda no debe listar /<asistente> base")
		}
	}
	n.activo = false
	if tieneComando(b.ComandosAyuda(true, false), "nota") {
		t.Fatal("con Mis notas apagado no debe listarse /nota")
	}
}

func tieneComando(lista []ayuda.Comando, nombre string) bool {
	for _, c := range lista {
		if c.Nombre == nombre {
			return true
		}
	}
	return false
}
