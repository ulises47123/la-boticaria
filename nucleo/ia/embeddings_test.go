package ia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// respuestaEmbeddings arma un 200 de embeddings: un vector de dos dimensiones por texto, en orden inverso
// para comprobar que se reordena por "index".
func respuestaEmbeddings(n int) map[string]any {
	datos := make([]any, 0, n)
	for i := n - 1; i >= 0; i-- {
		datos = append(datos, map[string]any{"index": i, "embedding": []float32{float32(i), 0.5}})
	}
	return map[string]any{"data": datos}
}

func TestEmbeddingsCompatibleSinInputType(t *testing.T) {
	srv, f := servidor(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(respuestaEmbeddings(2))
	})
	m, _ := nuevoMotor(t)
	cl := agregar(t, m, srv.URL, "clave-secreta-123")

	vs, err := m.Embeddings(context.Background(), cl.ID, "modelo-emb", []string{"uno", "dos"}, true)
	if err != nil {
		t.Fatalf("Embeddings: %v", err)
	}
	if len(vs) != 2 || vs[0][0] != 0 || vs[1][0] != 1 {
		t.Fatalf("vectores fuera de orden: %v", vs)
	}
	var c map[string]any
	if err := json.Unmarshal([]byte(f.cuerpos[0]), &c); err != nil {
		t.Fatalf("cuerpo: %v", err)
	}
	if _, ok := c["input_type"]; ok {
		t.Errorf("compatible no debe mandar input_type: %v", c)
	}
	if c["model"] != "modelo-emb" || len(c["input"].([]any)) != 2 {
		t.Errorf("cuerpo inesperado: %v", c)
	}
}

// redirigir cambia el host de cada pedido por el del servidor de prueba (para NVIDIA y OpenRouter, que
// tienen URL fija).
type redirigir struct{ destino *url.URL }

func (r redirigir) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	req2.URL.Scheme = r.destino.Scheme
	req2.URL.Host = r.destino.Host
	return http.DefaultTransport.RoundTrip(req2)
}

func motorRedirigido(t *testing.T, srv *httptest.Server) *Motor {
	t.Helper()
	m, _ := nuevoMotor(t)
	u, _ := url.Parse(srv.URL)
	m.cliente = &http.Client{Transport: redirigir{destino: u}}
	return m
}

func TestEmbeddingsNvidiaYOpenRouterTipoEntrada(t *testing.T) {
	casos := []struct {
		proveedor, tipo, esperado string
		consulta                  bool
	}{
		{"nvidia", "query", "query", true},
		{"nvidia", "passage", "passage", false},
		{"openrouter", "query", "query", true},
		{"openrouter", "document", "document", false},
	}
	for _, c := range casos {
		srv, f := servidor(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			json.NewEncoder(w).Encode(respuestaEmbeddings(1))
		})
		m := motorRedirigido(t, srv)
		cl, err := m.AgregarClave(c.proveedor, "x", "clave-de-prueba-1234567", "modelo", "")
		if err != nil {
			t.Fatalf("AgregarClave %s: %v", c.proveedor, err)
		}
		if _, err := m.Embeddings(context.Background(), cl.ID, "modelo", []string{"hola"}, c.consulta); err != nil {
			t.Fatalf("%s: %v", c.proveedor, err)
		}
		var body map[string]any
		json.Unmarshal([]byte(f.cuerpos[0]), &body)
		if body["input_type"] != c.esperado {
			t.Errorf("%s consulta=%v: input_type %v, quiero %s", c.proveedor, c.consulta, body["input_type"], c.esperado)
		}
		if c.proveedor == "nvidia" && (body["encoding_format"] != "float" || body["truncate"] != "END") {
			t.Errorf("nvidia sin encoding_format/truncate: %v", body)
		}
	}
}

func TestEmbeddingsSinSoporte(t *testing.T) {
	m, _ := nuevoMotor(t)
	for _, p := range []string{"groq", "xai"} {
		cl, err := m.AgregarClave(p, "x", "clave-de-prueba-1234567", "modelo", "")
		if err != nil {
			t.Fatalf("AgregarClave %s: %v", p, err)
		}
		_, err = m.Embeddings(context.Background(), cl.ID, "modelo", []string{"a"}, true)
		if err == nil || !strings.Contains(err.Error(), "no tiene embeddings") {
			t.Errorf("%s: error %v, quiero el de falta de embeddings", p, err)
		}
	}
}

func TestEmbeddingsErroresYClaveInexistente(t *testing.T) {
	srv, _ := servidorCodigo(t, 401, nil)
	m, _ := nuevoMotor(t)
	cl := agregar(t, m, srv.URL, "clave-secreta-999999")
	_, err := m.Embeddings(context.Background(), cl.ID, "modelo", []string{"a"}, true)
	if err == nil || strings.Contains(err.Error(), "clave-secreta") {
		t.Fatalf("error 401: %v", err)
	}
	if _, err := m.Embeddings(context.Background(), "no-existe", "modelo", []string{"a"}, true); err == nil {
		t.Error("clave inexistente debe fallar")
	}
	if _, err := m.Embeddings(context.Background(), cl.ID, "", []string{"a"}, true); err == nil {
		t.Error("sin modelo debe fallar")
	}
	if vs, err := m.Embeddings(context.Background(), cl.ID, "modelo", nil, true); err != nil || vs != nil {
		t.Errorf("lista vacía: %v %v", vs, err)
	}
}

func TestEmbeddingsCantidadIncorrecta(t *testing.T) {
	srv, _ := servidor(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(respuestaEmbeddings(1))
	})
	m, _ := nuevoMotor(t)
	cl := agregar(t, m, srv.URL, "clave-secreta-999999")
	if _, err := m.Embeddings(context.Background(), cl.ID, "modelo", []string{"a", "b"}, false); err == nil {
		t.Error("menos vectores que textos debe fallar")
	}
}
