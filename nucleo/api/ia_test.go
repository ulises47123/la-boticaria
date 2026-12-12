package api

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/wa"
)

// servidorIA arma el servidor con un motor de IA real (sin proveedores: solo se prueba la configuración).
func servidorIA(t *testing.T) (http.Handler, *ia.Motor) {
	t.Helper()
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cli.Cerrar)
	motorIA, err := ia.Nuevo(filepath.Join(dir, "ia.json"))
	if err != nil {
		t.Fatal(err)
	}
	b := bot.Nuevo(bot.Opciones{
		Enviador:   cli,
		Config:     bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()},
		RutaConfig: filepath.Join(dir, "config.json"),
		Reloj:      time.Now,
	})
	h := NuevoServidor(cli, b, Opciones{VersionApp: "1.3.0", Carpeta: dir, IA: motorIA})
	return h, motorIA
}

const chatAPI = "5491100000100@s.whatsapp.net"

func TestIAPromptPorChatGetYPut(t *testing.T) {
	h, motor := servidorIA(t)

	// Sin asignaciones, la lista existe y está vacía; los prompts de la 1.3 están.
	v := decodificar(t, peticion(t, h, http.MethodGet, "/ia", ""))
	if lista, ok := v["prompt_por_chat"].([]any); !ok || len(lista) != 0 {
		t.Fatalf("prompt_por_chat inicial = %v", v["prompt_por_chat"])
	}
	if n := len(v["prompts"].([]any)); n != 5 {
		t.Errorf("prompts = %d, se esperaban 5", n)
	}

	// Asignar Coqueta a un chat.
	rec := peticion(t, h, http.MethodPut, "/ia/prompt-chat", `{"chat":"`+chatAPI+`","prompt":"coqueta"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT prompt-chat = %d: %s", rec.Code, rec.Body.String())
	}
	v = decodificar(t, rec)
	lista := v["prompt_por_chat"].([]any)
	if len(lista) != 1 {
		t.Fatalf("lista = %v", lista)
	}
	fila := lista[0].(map[string]any)
	if fila["chat"] != chatAPI || fila["prompt"] != "coqueta" {
		t.Errorf("fila = %v", fila)
	}
	if id, ok := motor.PromptDeChat(chatAPI); !ok || id != "coqueta" {
		t.Errorf("el motor no tiene la asignación: %q, %v", id, ok)
	}

	// Con prompt vacío se quita.
	rec = peticion(t, h, http.MethodPut, "/ia/prompt-chat", `{"chat":"`+chatAPI+`","prompt":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("quitar = %d: %s", rec.Code, rec.Body.String())
	}
	if l := decodificar(t, rec)["prompt_por_chat"].([]any); len(l) != 0 {
		t.Errorf("después de quitar quedó %v", l)
	}
}

func TestIAPromptPorChatValidacion(t *testing.T) {
	h, _ := servidorIA(t)
	casos := map[string]string{
		"prompt inexistente": `{"chat":"` + chatAPI + `","prompt":"no-existe"}`,
		"chat vacío":         `{"chat":"","prompt":"coqueta"}`,
		"chat roto":          `{"chat":"@@@","prompt":"coqueta"}`,
	}
	for nombre, cuerpo := range casos {
		if rec := peticion(t, h, http.MethodPut, "/ia/prompt-chat", cuerpo); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: código %d, se esperaba 400 (%s)", nombre, rec.Code, rec.Body.String())
		}
	}
}

func TestIAPromptPorChatSinIADa503(t *testing.T) {
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cli.Cerrar)
	b := bot.Nuevo(bot.Opciones{Enviador: cli, Config: bot.Config{Responder: bot.ResponderTodos}, RutaConfig: filepath.Join(dir, "config.json"), Reloj: time.Now})
	h := NuevoServidor(cli, b, Opciones{VersionApp: "1.3.0", Carpeta: dir})
	if rec := peticion(t, h, http.MethodPut, "/ia/prompt-chat", `{"chat":"`+chatAPI+`","prompt":"coqueta"}`); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("sin IA: código %d, se esperaba 503", rec.Code)
	}
}
