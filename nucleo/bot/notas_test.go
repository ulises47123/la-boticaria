package bot

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/ia"
)

// notasFalsas es un Notas de mentira: bases fijas, asignaciones en memoria y registro de llamadas.
type notasFalsas struct {
	mu         sync.Mutex
	activo     bool
	bases      []BaseNotas
	asignadas  map[string]string // chat sin dispositivo -> base
	hallazgos  []Hallazgo
	errBuscar  error
	agregadas  []string // base|texto
	asignadasL []string // chat|base|nombre
	buscadas   []string // base|pregunta
}

func nuevasNotas(activo bool) *notasFalsas {
	return &notasFalsas{
		activo:    activo,
		bases:     []BaseNotas{{ID: "personal", Nombre: "Personal"}, {ID: "futbol", Nombre: "Fútbol"}},
		asignadas: map[string]string{},
	}
}

func (n *notasFalsas) Activo() bool { return n.activo }

func (n *notasFalsas) BaseDeChat(chat string, esChatPropio bool) (string, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if id, ok := n.asignadas[chat]; ok {
		return id, true
	}
	if esChatPropio {
		return "personal", true
	}
	return "", false
}

func (n *notasFalsas) Buscar(_ context.Context, base, pregunta string, _ time.Time) ([]Hallazgo, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.buscadas = append(n.buscadas, base+"|"+pregunta)
	if n.errBuscar != nil {
		return nil, n.errBuscar
	}
	return append([]Hallazgo(nil), n.hallazgos...), nil
}

func (n *notasFalsas) AgregarNota(base, texto string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.agregadas = append(n.agregadas, base+"|"+texto)
	return nil
}

func (n *notasFalsas) Bases() []BaseNotas {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]BaseNotas(nil), n.bases...)
}

func (n *notasFalsas) AsignarBase(chat, base, nombre string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.asignadasL = append(n.asignadasL, chat+"|"+base+"|"+nombre)
	if base == "" {
		delete(n.asignadas, chat)
	} else {
		n.asignadas[chat] = base
	}
	return nil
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

// chatDe devuelve el JID sin dispositivo que usa claveChat para ese chat.
func chatDe(j types.JID) string { return j.ToNonAD().String() }

func TestNotaDelDuenoAgregaALaBaseDelChat(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.asignadas[chatDe(otro)] = "futbol"
	b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	correr(b, mensajeDueno(otro, "N1", "/nota comprar pan el viernes"))
	if !reflect.DeepEqual(n.agregadas, []string{"futbol|comprar pan el viernes"}) {
		t.Fatalf("agregadas = %q", n.agregadas)
	}
	if !reflect.DeepEqual(g.lista(), []string{"texto:Anotado."}) {
		t.Fatalf("eventos = %q", g.lista())
	}
}

func TestNotaEnChatYoUsaPersonal(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	correr(b, mensajeDueno(yo, "N2", "/nota llamar a Ana"))
	if !reflect.DeepEqual(n.agregadas, []string{"personal|llamar a Ana"}) {
		t.Fatalf("agregadas = %q", n.agregadas)
	}
}

func TestNotaSinTextoPideElTexto(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	correr(b, mensajeDueno(yo, "N3", "/nota"))
	want := "texto:Escribí la nota después del comando: /nota comprar pan el viernes"
	if !reflect.DeepEqual(g.lista(), []string{want}) || len(n.agregadas) != 0 {
		t.Fatalf("eventos = %q, agregadas = %q", g.lista(), n.agregadas)
	}
}

func TestNotaDeOtroOApagadaEnSilencio(t *testing.T) {
	casos := map[string]struct {
		n *notasFalsas
		e *events.Message
	}{
		"otro remitente": {nuevasNotas(true), mensajeDe(otro, "N4", "/nota secreto", "Ana")},
		"RAG apagado":    {nuevasNotas(false), mensajeDueno(yo, "N5", "/nota algo")},
		"admin no dueño": {nuevasNotas(true), mensajeDe(otro, "N6", "/nota algo", "Ana")},
	}
	for nombre, c := range casos {
		g := &grabador{ident: []types.JID{yo}}
		if nombre == "admin no dueño" {
			c.n.asignadas[chatDe(otro)] = "personal"
		}
		b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, c.n)
		correr(b, c.e)
		if len(g.lista()) != 0 || len(c.n.agregadas) != 0 {
			t.Errorf("%s: eventos %q, agregadas %q (silencio total)", nombre, g.lista(), c.n.agregadas)
		}
	}
}

func TestNotaEnChatSinBaseAvisa(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	correr(b, mensajeDueno(otro, "N7", "/nota algo"))
	want := "texto:Este chat no tiene una base de notas. Asigná una con /mica base <nombre>."
	if !reflect.DeepEqual(g.lista(), []string{want}) || len(n.agregadas) != 0 {
		t.Fatalf("eventos = %q", g.lista())
	}
}

func TestMicaEnChatConBaseUsaLasNotas(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.asignadas[chatDe(grupo)] = "futbol"
	n.hallazgos = []Hallazgo{{Fuente: "partidos.txt", Texto: "Juega el sábado"}}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "El sábado"}
	b := botNotas(g, a, n)
	// Lo pregunta un extraño en el grupo: también usa las notas del chat.
	correr(b, mensajeDe(grupo, "M2", "/mica cuándo juega", "Ana"))
	if !reflect.DeepEqual(n.buscadas, []string{"futbol|cuándo juega"}) {
		t.Fatalf("buscadas = %q", n.buscadas)
	}
	if !reflect.DeepEqual(a.notasRecibidas, [][]ia.Nota{{{Fuente: "partidos.txt", Texto: "Juega el sábado"}}}) {
		t.Fatalf("notas que llegaron a la IA = %v", a.notasRecibidas)
	}
	if !reflect.DeepEqual(g.lista(), []string{"texto:💬 *Mica:* El sábado"}) {
		t.Fatalf("eventos = %q", g.lista())
	}
}

func TestMicaChatConBaseSinNotasRelevantes(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.asignadas[chatDe(grupo)] = "futbol"
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "x"}
	b := botNotas(g, a, n)
	correr(b, mensajeDe(grupo, "M3", "/mica algo", "Ana"))
	if len(a.notasRecibidas) != 1 || len(a.notasRecibidas[0]) != 0 {
		t.Fatalf("debe llamar al modo personal sin notas: %v", a.notasRecibidas)
	}
}

func TestMicaSinBaseOApagadoNoLeeNotas(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.hallazgos = []Hallazgo{{Fuente: "f", Texto: "dato"}}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "ok"}
	correr(botNotas(g, a, n), mensajeDe(otro, "M4", "/mica hola", "Ana"))

	apagado := nuevasNotas(false)
	apagado.asignadas[chatDe(otro)] = "personal"
	apagado.hallazgos = n.hallazgos
	correr(botNotas(g, a, apagado), mensajeDe(otro, "M5", "/mica hola", "Ana"))

	if len(a.notasRecibidas) != 0 || len(n.buscadas) != 0 || len(apagado.buscadas) != 0 {
		t.Fatalf("sin base o con RAG apagado no se deben leer notas: %v", a.notasRecibidas)
	}
	if len(a.lista()) != 2 {
		t.Fatalf("la IA debe responder igual: %q", a.lista())
	}
}

func TestMicaYoUsaPersonalPorDefecto(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "ok"}
	correr(botNotas(g, a, n), mensajeDueno(yo, "M6", "/mica qué tengo hoy"))
	if !reflect.DeepEqual(n.buscadas, []string{"personal|qué tengo hoy"}) {
		t.Fatalf("buscadas = %q", n.buscadas)
	}
}

func TestMicaMaximoCuatroNotas(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.asignadas[chatDe(grupo)] = "personal"
	for i := 0; i < 6; i++ {
		n.hallazgos = append(n.hallazgos, Hallazgo{Fuente: "f", Texto: fmt.Sprint("t", i)})
	}
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "ok"}
	correr(botNotas(g, a, n), mensajeDe(grupo, "M7", "/mica algo", "Ana"))
	if len(a.notasRecibidas) != 1 || len(a.notasRecibidas[0]) != maxHallazgos {
		t.Fatalf("notas = %v; máximo %d", a.notasRecibidas, maxHallazgos)
	}
}

func TestMicaErrorAlBuscarNoRespondeConInventos(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	n.asignadas[chatDe(grupo)] = "personal"
	n.errBuscar = fmt.Errorf("base rota")
	a := &asistenteFalso{activo: true, nombre: "Mica", respuesta: "ok"}
	correr(botNotas(g, a, n), mensajeDe(grupo, "M8", "/mica algo", "Ana"))
	if len(a.lista()) != 0 || !reflect.DeepEqual(g.lista(), []string{"texto:" + textoBaseBusqFalla}) {
		t.Fatalf("eventos = %q, consultas = %q", g.lista(), a.lista())
	}
}

func TestBaseMuestraAsignaYQuita(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)

	correr(b, mensajeDueno(otro, "B1", "/mica base"))
	if txt := g.lista()[0]; !strings.Contains(txt, "Este chat no tiene base de notas.") || !strings.Contains(txt, "- Fútbol (futbol)") {
		t.Fatalf("lista sin base: %q", txt)
	}

	correr(b, mensajeDueno(otro, "B2", "/mica base Fútbol"))
	if n.asignadas[chatDe(otro)] != "futbol" {
		t.Fatalf("no asignó por nombre sin tildes: %v", n.asignadas)
	}
	if !strings.Contains(g.lista()[1], "*Fútbol*") {
		t.Fatalf("confirmación: %q", g.lista()[1])
	}

	correr(b, mensajeDueno(otro, "B3", "/mica base ninguna"))
	if _, ok := n.asignadas[chatDe(otro)]; ok {
		t.Fatal("ninguna debe quitar la base")
	}
}

func TestBaseSoloDuenoYAdministradores(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	correr(b, mensajeDe(otro, "B4", "/mica base futbol", "Ana"))
	if len(n.asignadasL) != 0 || !reflect.DeepEqual(g.lista(), []string{"texto:" + textoBaseSinPerm}) {
		t.Fatalf("un extraño cambió la base: %q / %q", n.asignadasL, g.lista())
	}
	// Con la consulta sin argumento sí se muestra (no cambia nada).
	correr(b, mensajeDe(otro, "B5", "/mica base", "Ana"))
	if len(n.asignadasL) != 0 {
		t.Fatal("ver la lista no debe asignar")
	}
}

func TestBaseNoEncontradaYSinRAG(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	n := nuevasNotas(true)
	b := botNotas(g, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	correr(b, mensajeDueno(otro, "B6", "/mica base Inexistente"))
	if !reflect.DeepEqual(g.lista(), []string{"texto:No encontré esa base. Escribí solo /mica base para ver la lista."}) {
		t.Fatalf("eventos = %q", g.lista())
	}

	g2 := &grabador{ident: []types.JID{yo}}
	b2 := botNotas(g2, &asistenteFalso{activo: true, nombre: "Mica"}, nil)
	correr(b2, mensajeDueno(otro, "B7", "/mica base"))
	if !reflect.DeepEqual(g2.lista(), []string{"texto:" + textoBaseSinRAG}) {
		t.Fatalf("sin RAG: %q", g2.lista())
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

func TestAyudaMuestraNotasSoloConRAGActivoYAdmin(t *testing.T) {
	n := nuevasNotas(true)
	b := botNotas(&grabador{ident: []types.JID{yo}}, &asistenteFalso{activo: true, nombre: "Mica"}, n)
	if !tieneComando(b.ComandosAyuda(true, false), "nota") {
		t.Fatal("con RAG activo y admin debe listarse /nota")
	}
	if tieneComando(b.ComandosAyuda(false, false), "nota") {
		t.Fatal("sin ser admin no debe listarse /nota")
	}
	n.activo = false
	if tieneComando(b.ComandosAyuda(true, false), "nota") {
		t.Fatal("con RAG apagado no debe listarse /nota")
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

// ResponderPersonal de asistenteFalso: registra las notas que recibió la IA.
func (a *asistenteFalso) ResponderPersonal(ctx context.Context, chat, usuario, nombre, texto string, notas []ia.Nota) (string, error) {
	a.mu.Lock()
	a.notasRecibidas = append(a.notasRecibidas, append([]ia.Nota{}, notas...))
	a.mu.Unlock()
	return a.Responder(ctx, chat, usuario, nombre, texto)
}
