package bot

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/recordatorios"
)

// ahoraRec es sábado 12/12/2026 a las 10:00 (Jujuy). Los mensajes de estos tests llevan la hora fija de evento().
var ahoraRec = time.Date(2026, 12, 12, 10, 0, 0, 0, time.FixedZone("ART", -3*3600))

// otroAdmin es un segundo administrador del bot.
var otroAdmin = types.NewJID("5491100000009", types.DefaultUserServer)

// envioNuloRec es un envío que siempre funciona: los tests no esperan que salga ningún aviso.
type envioNuloRec struct{}

func (envioNuloRec) Conectado() bool                                         { return true }
func (envioNuloRec) Enviar(_ context.Context, _, _ string, _ []string) error { return nil }

// servicioRec abre los recordatorios en una carpeta temporal con el reloj de ahoraRec.
func servicioRec(t *testing.T) *recordatorios.Servicio {
	t.Helper()
	s, err := recordatorios.Abrir(t.TempDir(), recordatorios.Opciones{Envio: envioNuloRec{}, Ahora: func() time.Time { return ahoraRec }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Cerrar)
	return s
}

// botRec arma un bot que responde a todos, con el reloj de ahoraRec y los administradores dados.
func botRec(g *grabador, r Recordatorios, admins ...string) *Bot {
	return Nuevo(Opciones{
		Enviador:      g,
		Config:        Config{Responder: ResponderTodos, Administradores: admins},
		Reloj:         func() time.Time { return ahoraRec },
		Recordatorios: r,
	})
}

func TestRecordarSoloDuenoYAdministradores(t *testing.T) {
	g := &grabador{}
	s := servicioRec(t)
	b := botRec(g, s)
	correr(b, mensajeDe(otro, "R1", ".recordar mañana 9:00 comprar pan", "Ana"))
	want := []string{"texto:" + textoRecordarSoloAdmin}
	if got := g.lista(); !reflect.DeepEqual(got, want) {
		t.Fatalf("eventos = %q, se esperaba %q", got, want)
	}
	if n := len(s.Todos()); n != 0 {
		t.Fatalf("un no admin no debe crear: quedan %d", n)
	}
}

func TestRecordarDelDuenoConfirmaListaYBorra(t *testing.T) {
	g := &grabador{}
	s := servicioRec(t)
	b := botRec(g, s)
	correr(b,
		mensajeDueno(yo, "R1", ".recordar mañana 9:00 comprar pan"),
		mensajeDueno(yo, "R2", ".recordatorios"),
		mensajeDueno(yo, "R3", ".borrar 1"),
		mensajeDueno(yo, "R4", ".recordatorios"),
	)
	want := []string{
		"texto:Listo, te aviso el domingo 13/12 a las 9:00: comprar pan.",
		"texto:*Recordatorios pendientes:*\n1. el domingo 13/12 a las 9:00: comprar pan",
		"texto:Borrado: comprar pan.",
		"texto:No hay recordatorios pendientes.",
	}
	if got := g.lista(); !reflect.DeepEqual(got, want) {
		t.Fatalf("eventos:\n%q\nse esperaba:\n%q", got, want)
	}
}

func TestBorrarSoloElCreadorOElDueno(t *testing.T) {
	g := &grabador{}
	s := servicioRec(t)
	b := botRec(g, s, otro.User, otroAdmin.User)
	correr(b, mensajeDe(otro, "R1", ".recordar mañana 9:00 pan", "Ana"))
	correr(b, mensajeDe(otroAdmin, "R2", ".borrar 1", "Beto"))
	if n := len(s.Todos()); n != 1 {
		t.Fatalf("el otro admin no puede borrar lo de Ana: quedan %d", n)
	}
	if got := g.lista(); len(got) < 2 || got[len(got)-1] != "texto:"+textoBorrarNumero {
		t.Fatalf("el otro admin ve su lista vacía: %q", got)
	}
	correr(b, mensajeDe(otro, "R3", ".borrar 1", "Ana"))
	if n := len(s.Todos()); n != 0 {
		t.Fatalf("el creador sí puede borrar: quedan %d", n)
	}
}

func TestRecordarLimitePorPersona(t *testing.T) {
	g := &grabador{}
	s := servicioRec(t)
	b := botRec(g, s)
	for i := 0; i < recordatorios.MaxPorPersona; i++ {
		correr(b, mensajeDueno(yo, "R"+strings.Repeat("x", i), ".recordar mañana 9:00 pan"))
	}
	correr(b, mensajeDueno(yo, "Rfin", ".recordar mañana 9:00 pan"))
	eventos := g.lista()
	if ultimo := eventos[len(eventos)-1]; !strings.Contains(ultimo, "Ya tenés 10 recordatorios pendientes") {
		t.Fatalf("el undécimo debe explicar el límite: %q", ultimo)
	}
}

func TestRecordarSinFechaPideCuando(t *testing.T) {
	g := &grabador{}
	b := botRec(g, servicioRec(t))
	correr(b, mensajeDueno(yo, "R1", ".recordar comprar pan"))
	if got := g.lista(); !reflect.DeepEqual(got, []string{"texto:" + recordatorios.ErrSinCuando.Texto}) {
		t.Fatalf("eventos = %q", got)
	}
}

func TestAtajoRecordameCreaDirecto(t *testing.T) {
	g := &grabador{}
	s := servicioRec(t)
	b := botRec(g, s)
	e := mensajeDueno(yo, "R1", "recordame el viernes a las 10 que tengo dentista")
	acc := b.intencionDirecta(e, "recordame el viernes a las 10 que tengo dentista")
	if acc == nil || acc.Herramienta != ia.HerramientaRecordatorio {
		t.Fatalf("el atajo debe reconocer el recordatorio: %+v", acc)
	}
	b.ejecutarAccion(e, events.UnwrapMessage(e.RawMessage), variables{}, *acc, nil)
	todos := s.Todos()
	if len(todos) != 1 || todos[0].Texto != "tengo dentista" {
		t.Fatalf("recordatorios: %+v", todos)
	}
	if got := g.lista(); len(got) != 1 || !strings.HasPrefix(got[0], "texto:Listo, te aviso el viernes 18/12 a las 10:00: tengo dentista.") {
		t.Fatalf("confirmación: %q", got)
	}
}

func TestAtajoNoSeAplicaSinFecha(t *testing.T) {
	b := botRec(&grabador{}, servicioRec(t))
	e := mensajeDueno(yo, "R1", "recordame comprar pan")
	if acc := b.intencionDirecta(e, "recordame comprar pan"); acc != nil {
		t.Fatalf("sin fecha decide la IA, no el atajo: %+v", acc)
	}
	e2 := mensajeDe(otro, "R2", "recordame mañana a las 9 pan", "Ana")
	if acc := b.intencionDirecta(e2, "recordame mañana a las 9 pan"); acc != nil {
		t.Fatalf("quien no es admin no crea ni por el atajo: %+v", acc)
	}
}

func TestHerramientaRecordatorioSoloParaQuienPuede(t *testing.T) {
	b := botRec(&grabador{}, servicioRec(t), otro.User)
	if !contiene(b.herramientasPara(mensajeDueno(yo, "R1", "hola")), ia.HerramientaRecordatorio) {
		t.Fatal("el dueño debe tener la herramienta recordatorio")
	}
	if !contiene(b.herramientasPara(mensajeDe(otro, "R2", "hola", "Ana")), ia.HerramientaRecordatorio) {
		t.Fatal("un administrador debe tenerla")
	}
	sinPermiso := mensajeDe(types.NewJID("5491100000008", types.DefaultUserServer), "R3", "hola", "Caro")
	if contiene(b.herramientasPara(sinPermiso), ia.HerramientaRecordatorio) {
		t.Fatal("quien no es admin no debe recibir la herramienta")
	}
}

func TestHerramientaRecordatorioEjecutaConArgs(t *testing.T) {
	g := &grabador{}
	s := servicioRec(t)
	b := botRec(g, s)
	e := mensajeDueno(yo, "R1", "recuérdame algo")
	acc := ia.Accion{Herramienta: ia.HerramientaRecordatorio, Args: map[string]string{"cuando": "mañana a las 9", "texto": "llamar al médico"}}
	b.ejecutarAccion(e, events.UnwrapMessage(e.RawMessage), variables{}, acc, nil)
	if todos := s.Todos(); len(todos) != 1 || todos[0].Texto != "llamar al médico" {
		t.Fatalf("recordatorios: %+v", todos)
	}
}

func TestRecordatoriosApagadosNoRespondenConCrash(t *testing.T) {
	g := &grabador{}
	b := botRec(g, nil)
	correr(b, mensajeDueno(yo, "R1", ".recordar mañana 9:00 pan"), mensajeDueno(yo, "R2", ".recordatorios"))
	want := []string{"texto:" + textoRecordatoriosNo, "texto:" + textoRecordatoriosNo}
	if got := g.lista(); !reflect.DeepEqual(got, want) {
		t.Fatalf("eventos = %q", got)
	}
	if acc := b.intencionDirecta(mensajeDueno(yo, "R3", "recordame mañana a las 9 pan"), "recordame mañana a las 9 pan"); acc != nil {
		t.Fatal("sin servicio no hay atajo")
	}
}
