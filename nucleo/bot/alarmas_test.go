package bot

import (
	"reflect"
	"testing"
	"time"

	"laboticaria/nucleo/alarmas"
)

func TestAlarmaDelDuenoPoneListaYBorra(t *testing.T) {
	g := &grabador{}
	s, err := alarmas.Abrir(t.TempDir(), func() time.Time { return ahoraRec })
	if err != nil {
		t.Fatal(err)
	}
	b := Nuevo(Opciones{Enviador: g, Config: Config{Responder: ResponderTodos},
		Reloj: func() time.Time { return ahoraRec }, Alarmas: s})
	correr(b,
		mensajeDueno(yo, "A1", ".alarma mañana 7:00 levantarme"),
		mensajeDueno(yo, "A2", ".alarmas"),
		mensajeDueno(yo, "A3", ".alarma borrar 1"),
		mensajeDueno(yo, "A4", ".alarmas"),
	)
	want := []string{
		"texto:⏰ Alarma puesta el domingo 13/12 a las 7:00: levantarme.",
		"texto:*Alarmas puestas:*\n1. el domingo 13/12 a las 7:00: levantarme",
		"texto:Alarma borrada: levantarme.",
		"texto:No hay alarmas puestas.",
	}
	if got := g.lista(); !reflect.DeepEqual(got, want) {
		t.Fatalf("eventos:\n%q\nse esperaba:\n%q", got, want)
	}
}

func TestAlarmaSoloElDueno(t *testing.T) {
	g := &grabador{}
	s, err := alarmas.Abrir(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	b := Nuevo(Opciones{Enviador: g, Config: Config{Responder: ResponderTodos, Administradores: []string{otro.User}},
		Reloj: func() time.Time { return ahoraRec }, Alarmas: s})
	correr(b, mensajeDe(otro, "A1", ".alarma 7:00", "Ana"))
	if got := g.lista(); !reflect.DeepEqual(got, []string{"texto:" + textoAlarmaSoloDueno}) {
		t.Fatalf("eventos = %q", got)
	}
	if n := len(s.Listar()); n != 0 {
		t.Fatalf("un administrador no debe poner alarmas: quedan %d", n)
	}
}
