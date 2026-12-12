package ia

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- utilidades de prueba -------------------------------------------------

// falso es un proveedor de mentira: cuenta las llamadas y guarda los cuerpos.
type falso struct {
	mu       sync.Mutex
	llamadas int
	cuerpos  []string
}

func (f *falso) cuantas() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.llamadas
}

func (f *falso) ultimoCuerpo() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.cuerpos) == 0 {
		return ""
	}
	return f.cuerpos[len(f.cuerpos)-1]
}

func servidor(t *testing.T, h func(n int, w http.ResponseWriter, r *http.Request)) (*httptest.Server, *falso) {
	t.Helper()
	f := &falso{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.llamadas++
		n := f.llamadas
		f.cuerpos = append(f.cuerpos, string(b))
		f.mu.Unlock()
		h(n, w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, f
}

// servidorOK responde siempre con un texto fijo.
func servidorOK(t *testing.T, texto string) (*httptest.Server, *falso) {
	return servidor(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": texto}}},
		})
	})
}

// servidorCodigo responde siempre con un código de error.
func servidorCodigo(t *testing.T, codigo int, cabeceras map[string]string) (*httptest.Server, *falso) {
	return servidor(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		for k, v := range cabeceras {
			w.Header().Set(k, v)
		}
		w.WriteHeader(codigo)
		w.Write([]byte(`{"error":{"message":"x"}}`))
	})
}

// reloj es un reloj de prueba que se adelanta a mano.
type reloj struct{ t time.Time }

func nuevoMotor(t *testing.T) (*Motor, *reloj) {
	t.Helper()
	m, err := Nuevo(filepath.Join(t.TempDir(), "ia.json"))
	if err != nil {
		t.Fatalf("Nuevo: %v", err)
	}
	r := &reloj{t: time.Date(2026, 12, 7, 10, 0, 0, 0, time.Local)}
	m.ahora = func() time.Time { return r.t }
	m.timeout = 2 * time.Second
	return m, r
}

func agregar(t *testing.T, m *Motor, url, clave string) Clave {
	t.Helper()
	cl, err := m.AgregarClave("compatible", "prueba", clave, "modelo-test", url)
	if err != nil {
		t.Fatalf("AgregarClave: %v", err)
	}
	return cl
}

func claveDe(t *testing.T, m *Motor, id string) Clave {
	t.Helper()
	cl, err := m.claveCopia(id)
	if err != nil {
		t.Fatalf("claveCopia: %v", err)
	}
	return cl
}

func textoDelError(t *testing.T, err error) string {
	t.Helper()
	var eu ErrorUsuario
	if !errors.As(err, &eu) {
		t.Fatalf("se esperaba ErrorUsuario, llegó %v", err)
	}
	return eu.Texto
}

// ---- limpieza, enmascarado y formato de claves ----------------------------

func TestLimpiarClave(t *testing.T) {
	casos := map[string]string{
		"  sk-or-abc \n":         "sk-or-abc",
		"\"sk-or-abc\"":          "sk-or-abc",
		"Bearer sk-or-abc":       "sk-or-abc",
		"Bearer \"gsk_abc\"\n":   "gsk_abc",
		"sk-or-ab\n c":           "sk-or-abc",
		"'  bearer   xai-123  '": "xai-123",
	}
	for entrada, esperado := range casos {
		if got := limpiarClave(entrada); got != esperado {
			t.Errorf("limpiarClave(%q) = %q, se esperaba %q", entrada, got, esperado)
		}
	}
}

func TestEnmascarado(t *testing.T) {
	m, _ := nuevoMotor(t)
	cl, err := m.AgregarClave("openrouter", "", "sk-or-v1-secreto-a1b2", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(cl.Clave, "secreto") {
		t.Errorf("AgregarClave devolvió la clave completa: %q", cl.Clave)
	}
	if cl.Clave != "sk-or-…a1b2" {
		t.Errorf("enmascarado = %q, se esperaba sk-or-…a1b2", cl.Clave)
	}
	for _, c := range m.Config().Claves {
		if strings.Contains(c.Clave, "secreto") {
			t.Errorf("Config() expone la clave: %q", c.Clave)
		}
	}
}

func TestPrefijoAvisaSinRechazar(t *testing.T) {
	m, _ := nuevoMotor(t)
	cl, err := m.AgregarClave("groq", "", "sk-or-no-es-groq", "", "")
	if err != nil {
		t.Fatalf("no debía rechazar: %v", err)
	}
	if !strings.Contains(cl.UltimoError, "no parece de Groq") {
		t.Errorf("UltimoError = %q, falta el aviso de prefijo", cl.UltimoError)
	}
	if cl.Modelo != "openai/gpt-oss-20b" {
		t.Errorf("modelo = %q, se esperaba el del proveedor", cl.Modelo)
	}
}

func TestCompatibleNormalizaURL(t *testing.T) {
	m, _ := nuevoMotor(t)
	if _, err := m.AgregarClave("compatible", "", "k", "m", ""); err == nil {
		t.Error("compatible sin URL base debía fallar")
	}
	if _, err := m.AgregarClave("compatible", "", "k", "", "http://ejemplo.test/v1/chat/completions/"); err == nil {
		t.Error("compatible sin modelo debía fallar")
	}
	if _, err := m.AgregarClave("compatible", "", "k", "m", "ejemplo.test/v1"); err == nil {
		t.Error("URL sin http(s) debía fallar")
	}
	cl, err := m.AgregarClave("compatible", "", "k", "m", "http://ejemplo.test/v1/chat/completions/")
	if err != nil {
		t.Fatal(err)
	}
	if got := claveDe(t, m, cl.ID).URLBase; got != "http://ejemplo.test/v1" {
		t.Errorf("URLBase = %q, se esperaba http://ejemplo.test/v1", got)
	}
}

func TestProveedoresTienenLosCuatroMasCompatible(t *testing.T) {
	ids := map[string]bool{}
	for _, p := range Proveedores() {
		ids[p.ID] = true
	}
	for _, id := range []string{"openrouter", "groq", "nvidia", "xai", "compatible"} {
		if !ids[id] {
			t.Errorf("falta el proveedor %s", id)
		}
	}
}

// ---- respaldo entre claves -------------------------------------------------

func TestRespaldoPorCodigo(t *testing.T) {
	casos := []struct {
		nombre string
		codigo int
		motivo string
	}{
		{"401", 401, "Clave inválida o vencida"},
		{"402", 402, "Sin crédito"},
		{"404", 404, "El modelo no existe"},
		{"500", 500, "problemas (500)"},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			m, _ := nuevoMotor(t)
			malo, _ := servidorCodigo(t, tc.codigo, nil)
			bueno, _ := servidorOK(t, "hola")
			a := agregar(t, m, malo.URL, "clave-mala")
			b := agregar(t, m, bueno.URL, "clave-buena")

			resp, err := m.Responder(context.Background(), "", "5491100000001", "Ana", "hola")
			if err != nil {
				t.Fatalf("Responder: %v", err)
			}
			if resp != "hola" {
				t.Errorf("respuesta = %q", resp)
			}
			if !strings.Contains(claveDe(t, m, a.ID).UltimoError, tc.motivo) {
				t.Errorf("UltimoError = %q, falta %q", claveDe(t, m, a.ID).UltimoError, tc.motivo)
			}
			if d := claveDe(t, m, b.ID); d.UltimoError != "" || d.UltimoUso == "" {
				t.Errorf("la clave que anduvo debía quedar sin error y con UltimoUso: %+v", d)
			}
		})
	}
}

func TestRespaldoTimeout(t *testing.T) {
	m, _ := nuevoMotor(t)
	m.timeout = 100 * time.Millisecond
	lenta, _ := servidor(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
	})
	bueno, _ := servidorOK(t, "hola")
	a := agregar(t, m, lenta.URL, "clave-lenta")
	agregar(t, m, bueno.URL, "clave-buena")

	resp, err := m.Responder(context.Background(), "", "5491100000002", "Ana", "hola")
	if err != nil || resp != "hola" {
		t.Fatalf("Responder = %q, %v", resp, err)
	}
	if !strings.Contains(claveDe(t, m, a.ID).UltimoError, "Tiempo agotado") {
		t.Errorf("UltimoError = %q, se esperaba Tiempo agotado", claveDe(t, m, a.ID).UltimoError)
	}
}

func TestRespaldo429PausaSinBorrar(t *testing.T) {
	m, r := nuevoMotor(t)
	limitada, contador := servidorCodigo(t, 429, map[string]string{"Retry-After": "30"})
	bueno, _ := servidorOK(t, "hola")
	a := agregar(t, m, limitada.URL, "clave-limitada")
	agregar(t, m, bueno.URL, "clave-buena")
	ctx := context.Background()

	// primera vez: la clave limitada responde 429 y queda en pausa
	if resp, err := m.Responder(ctx, "", "5491100000003", "Ana", "uno"); err != nil || resp != "hola" {
		t.Fatalf("primera consulta: %q, %v", resp, err)
	}
	if contador.cuantas() != 1 {
		t.Fatalf("llamadas a la limitada = %d, se esperaba 1", contador.cuantas())
	}
	if !strings.Contains(claveDe(t, m, a.ID).UltimoError, "Límite alcanzado") {
		t.Errorf("UltimoError = %q", claveDe(t, m, a.ID).UltimoError)
	}

	// dentro de la pausa no se la vuelve a llamar
	if _, err := m.Responder(ctx, "", "5491100000003", "Ana", "dos"); err != nil {
		t.Fatalf("segunda consulta: %v", err)
	}
	if contador.cuantas() != 1 {
		t.Errorf("la clave en pausa fue llamada de nuevo: %d", contador.cuantas())
	}

	// pasado Retry-After vuelve a probarse, y la clave sigue en la lista
	r.t = r.t.Add(31 * time.Second)
	if _, err := m.Responder(ctx, "", "5491100000003", "Ana", "tres"); err != nil {
		t.Fatalf("tercera consulta: %v", err)
	}
	if contador.cuantas() != 2 {
		t.Errorf("después de la pausa debía volver a probarse: llamadas = %d", contador.cuantas())
	}
	if len(m.Config().Claves) != 2 {
		t.Errorf("el 429 no debe borrar la clave")
	}
}

func TestSinClavesYTodasFallan(t *testing.T) {
	m, _ := nuevoMotor(t)
	_, err := m.Responder(context.Background(), "", "5491100000004", "Ana", "hola")
	if got := textoDelError(t, err); got != "Todavía no hay ninguna clave de IA cargada. Agregá una desde el panel." {
		t.Errorf("texto = %q", got)
	}

	malo, _ := servidorCodigo(t, 500, nil)
	agregar(t, m, malo.URL, "clave-mala")
	_, err = m.Responder(context.Background(), "", "5491100000004", "Ana", "hola")
	textoDelError(t, err)
	// la consulta fallida no gasta cupo del día
	m.mu.Lock()
	n := m.diario["5491100000004"].n
	m.mu.Unlock()
	if n != 0 {
		t.Errorf("cupo gastado por una consulta fallida: %d", n)
	}
}

func TestPrioridadYDosClavesDelMismoProveedor(t *testing.T) {
	m, _ := nuevoMotor(t)
	a, _ := servidorOK(t, "a")
	b, contadorB := servidorOK(t, "b")
	ca := agregar(t, m, a.URL, "clave-A")
	cb := agregar(t, m, b.URL, "clave-B")
	ctx := context.Background()

	resp, _ := m.Responder(ctx, "", "5491100000005", "Ana", "hola")
	if resp != "a" || contadorB.cuantas() != 0 {
		t.Fatalf("debía usar la primera clave: resp=%q, llamadas B=%d", resp, contadorB.cuantas())
	}

	// mover B al frente cambia la prioridad
	if err := m.MoverClave(cb.ID, 0); err != nil {
		t.Fatal(err)
	}
	resp, _ = m.Responder(ctx, "", "5491100000005", "Ana", "hola")
	if resp != "b" {
		t.Errorf("después de mover, respuesta = %q, se esperaba b", resp)
	}

	// desactivar la de adelante hace que pase la siguiente
	off := false
	if _, err := m.EditarClave(cb.ID, nil, nil, nil, nil, &off); err != nil {
		t.Fatal(err)
	}
	resp, _ = m.Responder(ctx, "", "5491100000005", "Ana", "hola")
	if resp != "a" {
		t.Errorf("con B desactivada, respuesta = %q, se esperaba a", resp)
	}
	_ = ca
}

// ---- memoria ---------------------------------------------------------------

type cuerpoChat struct {
	Messages []mensaje `json:"messages"`
}

func mensajesDe(t *testing.T, cuerpo string) []mensaje {
	t.Helper()
	var c cuerpoChat
	if err := json.Unmarshal([]byte(cuerpo), &c); err != nil {
		t.Fatalf("cuerpo inválido: %v", err)
	}
	return c.Messages
}

func TestMemoriaDiezMensajes(t *testing.T) {
	m, _ := nuevoMotor(t)
	srv, f := servidorOK(t, "ok")
	agregar(t, m, srv.URL, "clave")
	if err := m.Ajustar(func(c *Config) { c.LimiteDiario = 0 }); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i := 1; i <= 6; i++ {
		if _, err := m.Responder(ctx, "", "5491100000006", "Ana", "m"+string(rune('0'+i))); err != nil {
			t.Fatal(err)
		}
	}
	// la séptima consulta manda: sistema + 10 de historia + la pregunta nueva
	if _, err := m.Responder(ctx, "", "5491100000006", "Ana", "m7"); err != nil {
		t.Fatal(err)
	}
	msgs := mensajesDe(t, f.ultimoCuerpo())
	if len(msgs) != 12 {
		t.Fatalf("mensajes enviados = %d, se esperaban 12", len(msgs))
	}
	if msgs[1].Content != "m2" {
		t.Errorf("el más viejo debía haberse expulsado: primer historial = %q", msgs[1].Content)
	}
	if msgs[11].Content != "m7" || msgs[11].Role != "user" {
		t.Errorf("la pregunta nueva no está al final: %+v", msgs[11])
	}
}

func TestOlvidoPorTiempoYOlvidar(t *testing.T) {
	m, r := nuevoMotor(t)
	srv, f := servidorOK(t, "ok")
	agregar(t, m, srv.URL, "clave")
	ctx := context.Background()
	m.Responder(ctx, "", "5491100000007", "Ana", "uno")

	r.t = r.t.Add(61 * time.Minute) // pasan más de MemoriaMinutos sin hablar
	m.Responder(ctx, "", "5491100000007", "Ana", "dos")
	if msgs := mensajesDe(t, f.ultimoCuerpo()); len(msgs) != 2 {
		t.Errorf("tras el olvido por tiempo, mensajes = %d, se esperaban 2 (sistema y pregunta)", len(msgs))
	}

	m.Responder(ctx, "", "5491100000007", "Ana", "tres")
	m.Olvidar("5491100000007")
	m.Responder(ctx, "", "5491100000007", "Ana", "cuatro")
	if msgs := mensajesDe(t, f.ultimoCuerpo()); len(msgs) != 2 {
		t.Errorf("tras Olvidar, mensajes = %d, se esperaban 2", len(msgs))
	}
}

// ---- nombre, número y prompts ---------------------------------------------

func TestNombreLlegaYNumeroNo(t *testing.T) {
	m, _ := nuevoMotor(t)
	srv, f := servidorOK(t, "ok")
	agregar(t, m, srv.URL, "clave")
	const numero = "5491199887766"

	p, err := m.GuardarPrompt(Prompt{Nombre: "Simple", Texto: "Sos {bot}."})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Ajustar(func(c *Config) { c.PromptActivo = p.ID }); err != nil {
		t.Fatal(err)
	}

	if _, err := m.Responder(context.Background(), "", numero, "Ana", "hola"); err != nil {
		t.Fatal(err)
	}
	cuerpo := f.ultimoCuerpo()
	if !strings.Contains(cuerpo, "Estás hablando con Ana. Llamalo por ese nombre, nunca por su número.") {
		t.Errorf("falta la línea con el nombre: %s", cuerpo)
	}
	if strings.Contains(cuerpo, numero) {
		t.Errorf("el número de teléfono llegó al proveedor")
	}

	// si el nombre es un número o está vacío, se usa "amigo"
	m.Responder(context.Background(), "", numero, numero, "hola")
	if !strings.Contains(f.ultimoCuerpo(), "Estás hablando con amigo.") || strings.Contains(f.ultimoCuerpo(), numero) {
		t.Errorf("nombre numérico no reemplazado por amigo")
	}
}

func TestRenderPrompt(t *testing.T) {
	ahora := time.Date(2026, 12, 7, 9, 5, 0, 0, time.Local)
	got := renderPrompt("{bot} con {nombre}, {fecha} {hora}", "Mica", "Ana", ahora)
	if got != "Mica con Ana, 07/12/2026 09:05" {
		t.Errorf("renderPrompt = %q", got)
	}
	got = renderPrompt("Sos {bot}.", "Mica", "", ahora)
	if got != "Sos Mica.\nEstás hablando con amigo. Llamalo por ese nombre, nunca por su número." {
		t.Errorf("renderPrompt sin nombre = %q", got)
	}
}

func TestLimpiarRespuesta(t *testing.T) {
	if got := limpiarRespuesta("<think>pienso mucho</think>Hola!"); got != "Hola!" {
		t.Errorf("bloque cerrado: %q", got)
	}
	if got := limpiarRespuesta("Hola <think>sin cerrar"); got != "Hola" {
		t.Errorf("bloque sin cerrar: %q", got)
	}
	if got := limpiarRespuesta("razonando...</think>Respuesta"); got != "Respuesta" {
		t.Errorf("cierre sin apertura: %q", got)
	}
	largo := strings.Repeat("Hola. ", 200)
	got := limpiarRespuesta(largo)
	if n := len([]rune(got)); n > maxRespuesta {
		t.Errorf("largo = %d, pasa el máximo %d", n, maxRespuesta)
	}
	if !strings.HasSuffix(got, ".") {
		t.Errorf("debía cortar en un punto: termina en %q", got[len(got)-5:])
	}
}

func TestRespuestaConRazonamientoEnCampoAparte(t *testing.T) {
	m, _ := nuevoMotor(t)
	srv, _ := servidor(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"<think>x</think>Listo","reasoning_content":"no va"}}]}`))
	})
	agregar(t, m, srv.URL, "clave")
	resp, err := m.Responder(context.Background(), "", "5491100000008", "Ana", "hola")
	if err != nil || resp != "Listo" {
		t.Errorf("respuesta = %q, %v", resp, err)
	}
}

func TestRespuestaVaciaPasaALaSiguiente(t *testing.T) {
	m, _ := nuevoMotor(t)
	vacia, _ := servidor(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"choices":[]}`))
	})
	bueno, _ := servidorOK(t, "hola")
	agregar(t, m, vacia.URL, "vacia")
	agregar(t, m, bueno.URL, "buena")
	resp, err := m.Responder(context.Background(), "", "5491100000009", "Ana", "hola")
	if err != nil || resp != "hola" {
		t.Errorf("respuesta = %q, %v", resp, err)
	}
}

// ---- límite diario ---------------------------------------------------------

func TestLimiteDiario(t *testing.T) {
	m, r := nuevoMotor(t)
	srv, _ := servidorOK(t, "ok")
	agregar(t, m, srv.URL, "clave")
	if err := m.Ajustar(func(c *Config) { c.LimiteDiario = 2 }); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	m.Responder(ctx, "", "5491100000010", "Ana", "uno")
	m.Responder(ctx, "", "5491100000010", "Ana", "dos")
	_, err := m.Responder(ctx, "", "5491100000010", "Ana", "tres")
	if got := textoDelError(t, err); !strings.Contains(got, "2 consultas de hoy") {
		t.Errorf("texto del límite = %q", got)
	}
	// otro usuario tiene su propio cupo
	if _, err := m.Responder(ctx, "", "5491100000011", "Bruno", "hola"); err != nil {
		t.Errorf("otro usuario no debía quedar limitado: %v", err)
	}
	// al día siguiente se reinicia
	r.t = time.Date(2026, 12, 8, 8, 0, 0, 0, time.Local)
	if _, err := m.Responder(ctx, "", "5491100000010", "Ana", "cuatro"); err != nil {
		t.Errorf("al día siguiente debía poder consultar: %v", err)
	}
}

// ---- ajustes, claves y prompts ---------------------------------------------

func TestAjustarNoTocaClavesNiPrompts(t *testing.T) {
	m, _ := nuevoMotor(t)
	srv, _ := servidorOK(t, "ok")
	agregar(t, m, srv.URL, "clave")
	cantPrompts := len(m.Config().Prompts)
	if err := m.Ajustar(func(c *Config) {
		c.Claves = nil
		c.Prompts = nil
		c.Nombre = "Lola"
	}); err != nil {
		t.Fatal(err)
	}
	c := m.Config()
	if len(c.Claves) != 1 || len(c.Prompts) != cantPrompts || c.Nombre != "Lola" {
		t.Errorf("Ajustar tocó claves/prompts o no aplicó el nombre: %d claves, %d prompts, %q", len(c.Claves), len(c.Prompts), c.Nombre)
	}
}

func TestPromptsCRUD(t *testing.T) {
	m, _ := nuevoMotor(t)
	nuevo, err := m.GuardarPrompt(Prompt{Nombre: "Formal", Texto: "Sos {bot}, formal."})
	if err != nil || nuevo.ID == "" {
		t.Fatalf("crear prompt: %+v, %v", nuevo, err)
	}
	nuevo.Texto = "Sos {bot}, muy formal."
	if _, err := m.GuardarPrompt(nuevo); err != nil {
		t.Fatalf("actualizar prompt: %v", err)
	}
	if err := m.BorrarPrompt(m.Config().PromptActivo); err == nil {
		t.Error("no debía borrar el prompt en uso")
	}
	if err := m.BorrarPrompt(nuevo.ID); err != nil {
		t.Errorf("borrar prompt que no está en uso: %v", err)
	}
	// dejar uno solo y tratar de borrarlo
	for _, p := range m.Config().Prompts[1:] {
		m.BorrarPrompt(p.ID)
	}
	if err := m.BorrarPrompt(m.Config().Prompts[0].ID); err == nil {
		t.Error("no debía borrar el último prompt")
	}
}

func TestEditarYBorrarClave(t *testing.T) {
	m, _ := nuevoMotor(t)
	cl := agregar(t, m, "http://ejemplo.test/v1", "clave-uno")
	nueva := "clave-dos"
	edit, err := m.EditarClave(cl.ID, nil, &nueva, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(edit.Clave, "clave-dos") {
		t.Errorf("EditarClave devolvió la clave completa")
	}
	if claveDe(t, m, cl.ID).Clave != "clave-dos" {
		t.Errorf("la clave no se actualizó")
	}
	if err := m.BorrarClave(cl.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := m.claveCopia(cl.ID); err == nil {
		t.Error("la clave sigue después de borrarla")
	}
}

func TestMoverClaveClampea(t *testing.T) {
	m, _ := nuevoMotor(t)
	a := agregar(t, m, "http://ejemplo.test/v1", "a")
	b := agregar(t, m, "http://ejemplo.test/v1", "b")
	c := agregar(t, m, "http://ejemplo.test/v1", "c")
	if err := m.MoverClave(a.ID, 99); err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, cl := range m.Config().Claves {
		ids = append(ids, cl.ID)
	}
	if ids[2] != a.ID || ids[0] != b.ID || ids[1] != c.ID {
		t.Errorf("orden tras mover = %v", ids)
	}
	if err := m.MoverClave(a.ID, -1); err == nil {
		t.Error("posición negativa debía fallar")
	}
}

func TestProbarYModelos(t *testing.T) {
	m, _ := nuevoMotor(t)
	srv, _ := servidor(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			w.Write([]byte(`{"data":[{"id":"zeta"},{"id":"alfa"}]}`))
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	})
	cl := agregar(t, m, srv.URL, "clave")
	ids, err := m.Modelos(context.Background(), cl.ID)
	if err != nil || len(ids) != 2 || ids[0] != "alfa" {
		t.Errorf("Modelos = %v, %v", ids, err)
	}
	if _, err := m.ProbarClave(context.Background(), cl.ID); err != nil {
		t.Errorf("ProbarClave con clave buena: %v", err)
	}

	malo, _ := servidorCodigo(t, 401, nil)
	cm := agregar(t, m, malo.URL, "mala")
	if _, err := m.ProbarClave(context.Background(), cm.ID); err == nil || !strings.Contains(err.Error(), "Clave inválida") {
		t.Errorf("ProbarClave con clave mala = %v", err)
	}
	if !strings.Contains(claveDe(t, m, cm.ID).UltimoError, "Clave inválida") {
		t.Errorf("ProbarClave no actualizó UltimoError")
	}
}

// ---- persistencia y concurrencia ------------------------------------------

func TestPersistencia(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "ia.json")
	m, err := Nuevo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.AgregarClave("groq", "mi groq", "gsk_clave_completa_123", "", ""); err != nil {
		t.Fatal(err)
	}
	m2, err := Nuevo(ruta)
	if err != nil {
		t.Fatalf("recargar: %v", err)
	}
	if len(m2.cfg.Claves) != 1 || m2.cfg.Claves[0].Clave != "gsk_clave_completa_123" {
		t.Errorf("la clave no sobrevivió a recargar: %+v", m2.cfg.Claves)
	}
	entradas, _ := os.ReadDir(filepath.Dir(ruta))
	for _, e := range entradas {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("quedó un temporal: %s", e.Name())
		}
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(ruta)
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("permisos demasiado abiertos: %v", info.Mode().Perm())
		}
	}
}

func TestConcurrencia(t *testing.T) {
	m, _ := nuevoMotor(t)
	srv, _ := servidorOK(t, "ok")
	agregar(t, m, srv.URL, "clave")
	if err := m.Ajustar(func(c *Config) { c.LimiteDiario = 0 }); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, id := range []string{"5491100000020", "5491100000021"} {
		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func(id string) {
				defer wg.Done()
				m.Responder(context.Background(), "", id, "Ana", "hola")
				m.Config()
			}(id)
		}
	}
	wg.Wait()
}

// ---- prompts por chat y ejemplos de la versión 1.3 ------------------------

const chatPrueba = "5491100000100@s.whatsapp.net"

func TestPromptPorChatUsaElDelChat(t *testing.T) {
	m, _ := nuevoMotor(t)
	srv, f := servidorOK(t, "ok")
	agregar(t, m, srv.URL, "clave")
	if err := m.AsignarPromptChat(chatPrueba, "coqueta", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Responder(context.Background(), chatPrueba, "5491100000101", "Ana", "hola"); err != nil {
		t.Fatal(err)
	}
	if cuerpo := f.ultimoCuerpo(); !strings.Contains(cuerpo, "Sos Mica, una asistente pícara") {
		t.Errorf("el chat con prompt asignado no usó Coqueta: %s", cuerpo)
	}
	// Otro chat sin asignación usa el prompt en uso (Normal).
	if _, err := m.Responder(context.Background(), "5491100000199@s.whatsapp.net", "5491100000102", "Ana", "hola"); err != nil {
		t.Fatal(err)
	}
	if cuerpo := f.ultimoCuerpo(); !strings.Contains(cuerpo, "Sos Mica, una asistente amable y alegre") {
		t.Errorf("el chat sin asignación no usó el prompt en uso: %s", cuerpo)
	}
	// El prompt de seguridad sigue en el texto de Coqueta.
	if cuerpo := f.ultimoCuerpo(); strings.Contains(cuerpo, "pícara") {
		t.Errorf("el prompt general no debe llevar Coqueta")
	}
}

func TestAsignarPromptChatValidaYQuita(t *testing.T) {
	m, _ := nuevoMotor(t)
	if err := m.AsignarPromptChat(chatPrueba, "noexiste", ""); err == nil {
		t.Error("asignar un prompt inexistente debía fallar")
	}
	if err := m.AsignarPromptChat("", "coqueta", ""); err == nil {
		t.Error("asignar sin chat debía fallar")
	}
	if err := m.AsignarPromptChat(chatPrueba, "agresiva", "Familia"); err != nil {
		t.Fatal(err)
	}
	if id, ok := m.PromptDeChat(chatPrueba); !ok || id != "agresiva" {
		t.Fatalf("PromptDeChat = %q, %v", id, ok)
	}
	// Sin nombre nuevo, se conserva el que ya estaba.
	if err := m.AsignarPromptChat(chatPrueba, "coqueta", ""); err != nil {
		t.Fatal(err)
	}
	if c := m.Config().PromptPorChat[chatPrueba]; c.Prompt != "coqueta" || c.Nombre != "Familia" {
		t.Errorf("asignación = %+v; se esperaba coqueta con el nombre Familia", c)
	}
	if err := m.AsignarPromptChat(chatPrueba, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.PromptDeChat(chatPrueba); ok {
		t.Error("con promptID vacío la asignación debía quitarse")
	}
}

func TestAsignacionSobreviveRecargarYBorrarPromptLaQuita(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "ia.json")
	m, err := Nuevo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.AsignarPromptChat(chatPrueba, "coqueta", "Familia"); err != nil {
		t.Fatal(err)
	}
	m2, err := Nuevo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if id, ok := m2.PromptDeChat(chatPrueba); !ok || id != "coqueta" {
		t.Fatalf("la asignación no sobrevivió a recargar: %q, %v", id, ok)
	}
	if err := m2.BorrarPrompt("coqueta"); err != nil {
		t.Fatal(err)
	}
	if _, ok := m2.PromptDeChat(chatPrueba); ok {
		t.Error("al borrar el prompt, la asignación debía quitarse")
	}
	if n := len(m2.Config().PromptPorChat); n != 0 {
		t.Errorf("quedaron %d asignaciones de un prompt borrado", n)
	}
}

func TestAjustarNoTocaPromptPorChat(t *testing.T) {
	m, _ := nuevoMotor(t)
	if err := m.AsignarPromptChat(chatPrueba, "coqueta", ""); err != nil {
		t.Fatal(err)
	}
	if err := m.Ajustar(func(c *Config) { c.PromptPorChat = nil; c.Nombre = "Lola" }); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.PromptDeChat(chatPrueba); !ok {
		t.Error("Ajustar no debe tocar las asignaciones por chat")
	}
}

func TestCopiarConfigCopiaElMapa(t *testing.T) {
	c := configPorDefecto()
	c.PromptPorChat[chatPrueba] = PromptChat{Prompt: "normal"}
	copia := copiarConfig(c)
	copia.PromptPorChat[chatPrueba] = PromptChat{Prompt: "loca"}
	if c.PromptPorChat[chatPrueba].Prompt != "normal" {
		t.Error("copiarConfig compartió el mapa de asignaciones con el original")
	}
}

func TestConfigPorDefectoTieneEjemplos13(t *testing.T) {
	c := configPorDefecto()
	if !c.Ejemplos13 || indicePrompt(c.Prompts, "coqueta") < 0 || indicePrompt(c.Prompts, "agresiva") < 0 {
		t.Fatalf("la config por defecto debe traer Coqueta y Agresiva marcadas: %+v", c.Ejemplos13)
	}
	if n := len(c.Prompts); n != 5 {
		t.Errorf("prompts por defecto = %d, se esperaban 5", n)
	}
}

// Un ia.json de antes de la versión 1.3 (sin ejemplos13 ni promptPorChat) recibe los dos prompts una sola vez.
func TestMigracionEjemplos13UnaSolaVez(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "ia.json")
	viejo := `{"activo":true,"nombre":"Mica","promptActivo":"normal","prompts":[{"id":"normal","nombre":"Normal","texto":"Sos {bot}."}],"claves":[],"memoriaMensajes":10,"memoriaMinutos":60,"limiteDiario":5,"maxTokens":400,"temperatura":0.6}`
	if err := os.WriteFile(ruta, []byte(viejo), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := Nuevo(ruta)
	if err != nil {
		t.Fatalf("un ia.json viejo no debe fallar: %v", err)
	}
	if n := len(m.Config().Prompts); n != 3 {
		t.Fatalf("prompts tras migrar = %d, se esperaban 3 (Normal, Coqueta, Agresiva)", n)
	}
	if len(m.Config().PromptPorChat) != 0 {
		t.Error("un ia.json viejo no tiene asignaciones")
	}
	if err := m.BorrarPrompt("coqueta"); err != nil {
		t.Fatal(err)
	}
	// Al recargar, la persona borró Coqueta: no vuelve.
	m2, err := Nuevo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if indicePrompt(m2.Config().Prompts, "coqueta") >= 0 {
		t.Error("Coqueta volvió a agregarse después de borrarla")
	}
	if indicePrompt(m2.Config().Prompts, "agresiva") < 0 {
		t.Error("Agresiva debía quedar")
	}
}

func TestLimpiarPromptPorChatAlCargar(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "ia.json")
	raro := `{"activo":true,"nombre":"Mica","promptActivo":"normal","prompts":[{"id":"normal","nombre":"Normal","texto":"Sos {bot}."}],"promptPorChat":{"` + chatPrueba + `":{"prompt":"fantasma","nombre":"X"},"":{"prompt":"normal"},"` + chatPrueba + `2":{"prompt":"normal"}},"ejemplos13":true}`
	if err := os.WriteFile(ruta, []byte(raro), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := Nuevo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.PromptDeChat(chatPrueba); ok {
		t.Error("una asignación a un prompt que no existe debía quitarse")
	}
	if id, ok := m.PromptDeChat(chatPrueba + "2"); !ok || id != "normal" {
		t.Errorf("la asignación válida se perdió: %q, %v", id, ok)
	}
	if _, ok := m.Config().PromptPorChat[""]; ok {
		t.Error("una clave vacía debía quitarse")
	}
}
