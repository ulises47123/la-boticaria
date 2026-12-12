package bot

import (
	"context"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/wa"
)

// reaccionesExt suma Reaccionar a dobleExt y anota cada emoji en orden.
type reaccionesExt struct {
	*dobleExt
	mu         sync.Mutex
	reacciones []string
}

func (r *reaccionesExt) Reaccionar(_ context.Context, _ wa.Clave, emoji string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reacciones = append(r.reacciones, emoji)
	return nil
}

func (r *reaccionesExt) lista() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.reacciones...)
}

// TestPrefijoDesconocidoNoReacciona: un ".algo" que no es comando propio ni juego no recibe ninguna
// reacción (ni ✅) ni mensaje.
func TestPrefijoDesconocidoNoReacciona(t *testing.T) {
	d := nuevoDobleExt()
	r := &reaccionesExt{dobleExt: d}
	a := almacenPrueba(t, nil)
	if _, err := a.Guardar(propios.Comando{Nombre: "Saludo", Disparos: []string{"saludo"}, Textos: []string{"Hola!"}, Activo: true}); err != nil {
		t.Fatalf("Guardar: %v", err)
	}
	b := Nuevo(Opciones{
		Enviador:         r,
		Config:           Config{Responder: ResponderTodos, Reacciones: ReaccionesPorDefecto()},
		Reloj:            func() time.Time { return ahora },
		Propios:          a,
		Juegos:           juegosPrueba(t),
		UmbralReaccion:   time.Hour,
		IntervaloEdicion: -1,
	})
	correr(b, evento(otro, "P1", texto(".se"), false))
	if got := r.lista(); len(got) != 0 {
		t.Errorf("reacciones con .se: %q; want ninguna", got)
	}
	if got := d.lista(); len(got) != 0 {
		t.Errorf("envíos con .se: %q; want ninguno", got)
	}
}

// TestPrefijoConComandoPropioReacciona: el mismo bot sí reacciona con ✅ cuando el disparo existe.
func TestPrefijoConComandoPropioReacciona(t *testing.T) {
	d := nuevoDobleExt()
	r := &reaccionesExt{dobleExt: d}
	a := almacenPrueba(t, nil)
	if _, err := a.Guardar(propios.Comando{Nombre: "Saludo", Disparos: []string{"saludo"}, Textos: []string{"Hola!"}, Activo: true}); err != nil {
		t.Fatalf("Guardar: %v", err)
	}
	b := Nuevo(Opciones{
		Enviador:         r,
		Config:           Config{Responder: ResponderTodos, Reacciones: ReaccionesPorDefecto()},
		Reloj:            func() time.Time { return ahora },
		Propios:          a,
		Juegos:           juegosPrueba(t),
		UmbralReaccion:   time.Hour,
		IntervaloEdicion: -1,
	})
	correr(b, evento(otro, "P2", texto(".saludo"), false))
	if got := r.lista(); !reflect.DeepEqual(got, []string{"✅"}) {
		t.Errorf("reacciones con .saludo: %q; want [✅]", got)
	}
	if len(d.lista()) == 0 || !strings.HasPrefix(d.lista()[0], "mencion:Hola!|") {
		t.Errorf("no mandó la respuesta del comando propio: %q", d.lista())
	}
}
