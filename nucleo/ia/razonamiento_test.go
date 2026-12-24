package ia

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestElRazonamientoSiempreVaBajo(t *testing.T) {
	srv, f := servidorCuerpo(t, func(_ string, w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "hola"})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	if _, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "Ana", "hola", nil, []string{HerramientaMusica}); err != nil {
		t.Fatal(err)
	}
	if c := f.ultimoCuerpo(); !strings.Contains(c, `"reasoning_effort":"low"`) {
		t.Errorf("cuerpo = %s", c)
	}
	cuerpo := map[string]any{}
	ponerRazonamiento(cuerpo, "openrouter")
	if !reflect.DeepEqual(cuerpo, map[string]any{"reasoning": map[string]any{"effort": "low"}}) {
		t.Errorf("openrouter = %v", cuerpo)
	}
}

func TestModeloSinRazonamientoSeReintentaYSeRecuerda(t *testing.T) {
	srv, f := servidorCuerpo(t, func(cuerpo string, w http.ResponseWriter) {
		if strings.Contains(cuerpo, "reasoning_effort") {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":{"message":"reasoning_effort is not supported with this model"}}`))
			return
		}
		escribirMensaje(w, map[string]any{"content": "hola"})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	for i, llamadas := range []int{2, 3} {
		r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "Ana", "hola", nil, []string{HerramientaMusica})
		if err != nil || r.Texto != "hola" {
			t.Fatalf("consulta %d: %q, %v", i, r.Texto, err)
		}
		if f.llamadas != llamadas {
			t.Errorf("consulta %d: llamadas = %d; se esperaban %d", i, f.llamadas, llamadas)
		}
	}
	// Las herramientas siguen yendo en el reintento.
	if c := f.ultimoCuerpo(); !sinTools(c) {
		t.Errorf("sin herramientas: %s", c)
	}
}
