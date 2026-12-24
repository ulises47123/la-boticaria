package alarmas

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAlarmas(t *testing.T) {
	dir := t.TempDir()
	// Jueves 24/12/2026 a las 4:00.
	ahora := time.Date(2026, 12, 24, 4, 0, 0, 0, time.Local)
	reloj := func() time.Time { return ahora }
	s, err := Abrir(dir, reloj)
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		entrada, texto string
		vence          time.Time
	}{
		{"7:00 levantarme", "levantarme", time.Date(2026, 12, 24, 7, 0, 0, 0, time.Local)},
		{"a las 7", "Alarma", time.Date(2026, 12, 24, 7, 0, 0, 0, time.Local)},
		{"3:30", "Alarma", time.Date(2026, 12, 25, 3, 30, 0, 0, time.Local)},
		{"7 de la tarde", "Alarma", time.Date(2026, 12, 24, 19, 0, 0, 0, time.Local)},
		{"mañana a las 6:30 gimnasio", "gimnasio", time.Date(2026, 12, 25, 6, 30, 0, 0, time.Local)},
		{"en 20 minutos pizza", "pizza", ahora.Add(20 * time.Minute)},
	}
	for _, c := range casos {
		a, err := s.Crear(c.entrada)
		if err != nil {
			t.Fatalf("%q: %v", c.entrada, err)
		}
		if a.Texto != c.texto || !a.Vence().Equal(c.vence) {
			t.Errorf("%q = %q %v, quería %q %v", c.entrada, a.Texto, a.Vence(), c.texto, c.vence)
		}
	}
	for entrada, parte := range map[string]string{"": "¿A qué hora?", "todos los días a las 7": "una sola vez"} {
		if _, err := s.Crear(entrada); err == nil || !strings.Contains(err.Error(), parte) {
			t.Errorf("%q: error %v, quería %q", entrada, err, parte)
		}
	}

	// Se guardan y vuelven a cargarse; el formato es el que lee Alarmas.java.
	datos, err := os.ReadFile(filepath.Join(dir, "alarmas.json"))
	if err != nil || !strings.Contains(string(datos), `"vence_ms":`) {
		t.Fatalf("archivo: %v %s", err, datos)
	}
	s, err = Abrir(dir, reloj)
	if err != nil {
		t.Fatal(err)
	}
	lista := s.Listar()
	if len(lista) != len(casos) || lista[0].Texto != "pizza" {
		t.Fatalf("lista: %+v", lista)
	}
	if _, err := s.Borrar(lista[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Borrar(lista[0].ID); err == nil {
		t.Fatal("borrar dos veces debe fallar")
	}

	// Lo que ya sonó sale de la lista.
	ahora = time.Date(2026, 12, 24, 12, 0, 0, 0, time.Local)
	if n := len(s.Listar()); n != 3 {
		t.Fatalf("quedan %d, quería 3", n)
	}
}

func TestLimite(t *testing.T) {
	s, err := Abrir(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for range Max {
		if _, err := s.Crear("en 30 minutos"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Crear("en 30 minutos"); err == nil {
		t.Fatal("pasó el límite")
	}
}
