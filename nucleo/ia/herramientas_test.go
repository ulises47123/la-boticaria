package ia

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const claveHerramientas = "clave-secreta-herramientas-123"

// servidorCuerpo responde con h, que recibe el cuerpo de cada petición (como texto).
func servidorCuerpo(t *testing.T, h func(cuerpo string, w http.ResponseWriter)) (*httptest.Server, *falso) {
	t.Helper()
	f := &falso{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.llamadas++
		f.cuerpos = append(f.cuerpos, string(b))
		f.mu.Unlock()
		h(string(b), w)
	}))
	t.Cleanup(srv.Close)
	return srv, f
}

// escribirMensaje responde un chat con ese mensaje (content y tool_calls).
func escribirMensaje(w http.ResponseWriter, msg map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": msg}}})
}

// llamada arma un tool_call en formato OpenAI.
func llamada(nombre, argumentos string) map[string]any {
	return map[string]any{"id": "c1", "type": "function", "function": map[string]any{"name": nombre, "arguments": argumentos}}
}

// sinTools dice si el cuerpo mandado al proveedor lleva el campo tools.
func sinTools(cuerpo string) bool { return strings.Contains(cuerpo, `"tools"`) }

// rechazaTools responde 400 si el pedido trae tools (el proveedor no las acepta) y, si no, usa responder.
func rechazaTools(responder func(w http.ResponseWriter)) func(string, http.ResponseWriter) {
	return func(cuerpo string, w http.ResponseWriter) {
		if sinTools(cuerpo) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":{"message":"tools is not supported by this model"}}`))
			return
		}
		responder(w)
	}
}

var todasLasHerramientas = []string{HerramientaCrearNota, HerramientaMusica, HerramientaSticker, HerramientaDescargar}

func TestHerramientaNativaSeEnvíaYSeParsea(t *testing.T) {
	srv, f := servidorCuerpo(t, func(_ string, w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "", "tool_calls": []any{
			llamada("musica", `{"busqueda":"  Soda Stereo  "}`),
		}})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "Ulises", "poneme Soda", nil, []string{HerramientaMusica, HerramientaSticker})
	if err != nil {
		t.Fatalf("ResponderConHerramientas: %v", err)
	}
	if r.Accion == nil || r.Accion.Herramienta != HerramientaMusica || !reflect.DeepEqual(r.Accion.Args, map[string]string{"busqueda": "Soda Stereo"}) {
		t.Fatalf("acción = %+v", r.Accion)
	}
	if r.Texto != "" {
		t.Errorf("texto = %q; con solo la llamada el texto va vacío", r.Texto)
	}
	cuerpo := f.ultimoCuerpo()
	if !strings.Contains(cuerpo, `"tool_choice":"auto"`) || !strings.Contains(cuerpo, `"name":"musica"`) || !strings.Contains(cuerpo, `"name":"sticker"`) {
		t.Errorf("el pedido no trae las herramientas permitidas: %s", cuerpo)
	}
	if strings.Contains(cuerpo, `"name":"crear_nota"`) || strings.Contains(cuerpo, `"name":"descargar"`) {
		t.Errorf("se ofrecieron herramientas no permitidas: %s", cuerpo)
	}
	if strings.Contains(cuerpo, "ACCION:") {
		t.Error("con tool calling nativo no debe agregarse la instrucción ACCION")
	}
}

func TestTextoMasLlamadaVaSeparado(t *testing.T) {
	srv, _ := servidorCuerpo(t, func(_ string, w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "Ahí va.", "tool_calls": []any{
			llamada("crear_nota", `{"texto":"llamar a Ana"}`),
		}})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "Ulises", "anotá llamar a Ana", nil, []string{HerramientaCrearNota})
	if err != nil {
		t.Fatal(err)
	}
	if r.Texto != "Ahí va." || r.Accion == nil || r.Accion.Herramienta != HerramientaCrearNota || r.Accion.Args["texto"] != "llamar a Ana" {
		t.Fatalf("respuesta = %+v / %+v", r, r.Accion)
	}
}

func TestSoloLaPrimeraLlamadaCuenta(t *testing.T) {
	srv, _ := servidorCuerpo(t, func(_ string, w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "", "tool_calls": []any{
			llamada("musica", `{"busqueda":"Charly"}`),
			llamada("sticker", `{}`),
		}})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "algo", nil, todasLasHerramientas)
	if err != nil {
		t.Fatal(err)
	}
	if r.Accion == nil || r.Accion.Herramienta != HerramientaMusica {
		t.Fatalf("debía ganar la primera llamada: %+v", r.Accion)
	}
}

func TestPlanBAnteErrorDeToolsUsaLineaAccion(t *testing.T) {
	srv, f := servidorCuerpo(t, rechazaTools(func(w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "Dale.\nACCION: {\"herramienta\":\"musica\",\"args\":{\"busqueda\":\"Soda\"}}"})
	}))
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "pon algo", nil, []string{HerramientaMusica})
	if err != nil {
		t.Fatal(err)
	}
	if r.Texto != "Dale." || strings.Contains(r.Texto, "ACCION") {
		t.Errorf("texto = %q; la línea ACCION no debe mostrarse", r.Texto)
	}
	if r.Accion == nil || r.Accion.Herramienta != HerramientaMusica || r.Accion.Args["busqueda"] != "Soda" {
		t.Fatalf("acción = %+v", r.Accion)
	}
	if f.cuantas() != 2 {
		t.Fatalf("pedidos = %d; se esperaba el intento con tools y un solo reintento", f.cuantas())
	}
	if !strings.Contains(f.ultimoCuerpo(), "ACCION:") {
		t.Error("el reintento debe llevar la instrucción ACCION en el sistema")
	}
}

func TestPlanBSeRecuerdaPorClaveYModelo(t *testing.T) {
	srv, f := servidorCuerpo(t, rechazaTools(func(w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "Hola."})
	}))
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	if _, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "uno", nil, []string{HerramientaMusica}); err != nil {
		t.Fatal(err)
	}
	antes := f.cuantas()
	if _, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "dos", nil, []string{HerramientaMusica}); err != nil {
		t.Fatal(err)
	}
	if f.cuantas()-antes != 1 {
		t.Fatalf("la segunda consulta hizo %d pedidos; con el modelo ya marcado debe ser 1", f.cuantas()-antes)
	}
	if sinTools(f.ultimoCuerpo()) {
		t.Error("con el modelo marcado no debe volver a mandar tools")
	}
}

func TestAccionInvalidaSoloTexto(t *testing.T) {
	casos := map[string]string{
		"json roto":             "Listo.\nACCION: {\"herramienta\":\"musica\",\"args\":",
		"herramienta inventada": "Listo.\nACCION: {\"herramienta\":\"borrar_todo\",\"args\":{\"busqueda\":\"x\"}}",
		"fuera de la lista":     "Listo.\nACCION: {\"herramienta\":\"descargar\",\"args\":{\"url\":\"https://x.example/v\"}}",
		"args incompletos":      "Listo.\nACCION: {\"herramienta\":\"musica\",\"args\":{}}",
		"args no textos":        "Listo.\nACCION: {\"herramienta\":\"musica\",\"args\":{\"busqueda\":5}}",
	}
	for nombre, contenido := range casos {
		srv, _ := servidorCuerpo(t, rechazaTools(func(w http.ResponseWriter) {
			escribirMensaje(w, map[string]any{"content": contenido})
		}))
		m, _ := nuevoMotor(t)
		agregar(t, m, srv.URL, claveHerramientas)
		r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "algo", nil, []string{HerramientaMusica})
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		if r.Accion != nil {
			t.Errorf("%s: no debía haber acción: %+v", nombre, r.Accion)
		}
		if r.Texto != "Listo." {
			t.Errorf("%s: texto = %q", nombre, r.Texto)
		}
	}
}

func TestHerramientaNoPermitidaNativaNoSeEjecuta(t *testing.T) {
	srv, _ := servidorCuerpo(t, func(_ string, w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "Mirá.", "tool_calls": []any{
			llamada("descargar", `{"url":"https://x.example/v"}`),
		}})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "algo", nil, []string{HerramientaMusica})
	if err != nil {
		t.Fatal(err)
	}
	if r.Accion != nil || r.Texto != "Mirá." {
		t.Fatalf("respuesta = %+v", r)
	}
}

func TestStickerSinArgumentos(t *testing.T) {
	srv, _ := servidorCuerpo(t, func(_ string, w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "", "tool_calls": []any{llamada("sticker", `{}`)}})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "hacé un sticker", nil, []string{HerramientaSticker})
	if err != nil {
		t.Fatal(err)
	}
	if r.Accion == nil || r.Accion.Herramienta != HerramientaSticker || len(r.Accion.Args) != 0 {
		t.Fatalf("acción = %+v", r.Accion)
	}
}

func TestSinHerramientasNoHayToolsNiAccion(t *testing.T) {
	srv, f := servidorCuerpo(t, func(_ string, w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "hola", "tool_calls": []any{llamada("musica", `{"busqueda":"x"}`)}})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	r, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "hola", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if sinTools(f.ultimoCuerpo()) || strings.Contains(f.ultimoCuerpo(), "ACCION") {
		t.Error("sin herramientas el pedido es el de siempre")
	}
	if r.Accion != nil || r.Texto != "hola" {
		t.Fatalf("respuesta = %+v", r)
	}
}

func TestMemoriaGuardaSoloElTextoVisible(t *testing.T) {
	srv, f := servidorCuerpo(t, func(_ string, w http.ResponseWriter) {
		escribirMensaje(w, map[string]any{"content": "Dale.", "tool_calls": []any{llamada("musica", `{"busqueda":"Soda"}`)}})
	})
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	if _, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "pon algo", nil, []string{HerramientaMusica}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Responder(context.Background(), "chat", "1", "U", "y ahora?"); err != nil {
		t.Fatal(err)
	}
	ultimo := f.ultimoCuerpo()
	if !strings.Contains(ultimo, `{"role":"assistant","content":"Dale."}`) {
		t.Errorf("la memoria debe tener el texto visible: %s", ultimo)
	}
	if strings.Contains(ultimo, "Soda") || strings.Contains(ultimo, "arguments") {
		t.Errorf("la memoria no debe guardar la acción: %s", ultimo)
	}
}

func TestClaveNuncaApareceEnErrores(t *testing.T) {
	srv, _ := servidorCuerpo(t, rechazaTools(func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"` + claveHerramientas + `"}`))
	}))
	m, _ := nuevoMotor(t)
	agregar(t, m, srv.URL, claveHerramientas)
	_, err := m.ResponderConHerramientas(context.Background(), "chat", "1", "U", "algo", nil, []string{HerramientaMusica})
	if err == nil {
		t.Fatal("con la clave rechazada debe haber error")
	}
	if strings.Contains(err.Error(), claveHerramientas) || strings.Contains(textoDelError(t, err), claveHerramientas) {
		t.Fatalf("la clave apareció en el error: %v", err)
	}
	m.mu.Lock()
	ultimo := m.cfg.Claves[0].UltimoError
	m.mu.Unlock()
	if strings.Contains(ultimo, claveHerramientas) {
		t.Fatalf("la clave quedó en UltimoError: %q", ultimo)
	}
}

func TestArgumentosOpcionalesYListas(t *testing.T) {
	permitidas := herramientasPermitidas([]string{HerramientaMusica, HerramientaSticker})
	a := accionNativa(llamadaDe("musica", `{"busqueda":"A","otras":["B","C"]}`), permitidas)
	if a == nil || !reflect.DeepEqual(a.Args, map[string]string{"busqueda": "A", "otras": "B; C"}) {
		t.Fatalf("acción = %+v", a)
	}
	if got := resumenAccion(*a); got != "(Usé la herramienta musica: A. Otras posibles: B; C.)" {
		t.Errorf("resumen = %q", got)
	}
	if a := accionNativa(llamadaDe("sticker", `{}`), permitidas); a == nil || len(a.Args) != 0 {
		t.Errorf("sticker sin enlace = %+v", a)
	}
	if a := accionNativa(llamadaDe("musica", `{"otras":"B"}`), permitidas); a != nil {
		t.Errorf("sin búsqueda no hay acción: %+v", a)
	}
	if !strings.Contains(reglasDe(permitidas), reglaMusica) || strings.Contains(reglasDe(herramientasPermitidas([]string{HerramientaSticker})), reglaMusica) {
		t.Error("la regla de música va solo con la herramienta de música")
	}
}

func llamadaDe(nombre, argumentos string) llamadaOA {
	var l llamadaOA
	l.Function.Name, l.Function.Arguments = nombre, argumentos
	return l
}
