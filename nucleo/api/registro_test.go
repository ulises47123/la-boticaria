package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"laboticaria/nucleo/bot"
)

// TestRegistroDaHoraCorta: /registro devuelve la hora ISO (hora) y la hora corta local (hora_corta, HH:MM:SS),
// y el detalle técnico de un error de descarga.
func TestRegistroDaHoraCorta(t *testing.T) {
	b := bot.Nuevo(bot.Opciones{Config: bot.Config{Responder: bot.ResponderTodos}})
	momento := time.Date(2026, 12, 7, 15, 4, 5, 0, time.UTC)
	b.Registro().Agregar(bot.Entrada{Hora: momento, Comando: "enlace", Resultado: "error_usuario", DuracionMs: 12, Detalle: "HTTP Error 403"})

	h := NuevoServidor(nil, b, Opciones{})
	req := httptest.NewRequest(http.MethodGet, "/registro?n=5", nil)
	req.Host = "127.0.0.1:8791"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("código %d: %s", rec.Code, rec.Body.String())
	}
	var salida struct {
		Entradas []map[string]any `json:"entradas"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &salida); err != nil || len(salida.Entradas) != 1 {
		t.Fatalf("respuesta inesperada: %s (%v)", rec.Body.String(), err)
	}
	en := salida.Entradas[0]
	if en["hora"] != momento.Format(time.RFC3339Nano) {
		t.Errorf("hora = %v; quiero la ISO %s", en["hora"], momento.Format(time.RFC3339Nano))
	}
	if en["hora_corta"] != momento.Local().Format("15:04:05") {
		t.Errorf("hora_corta = %v; quiero %s", en["hora_corta"], momento.Local().Format("15:04:05"))
	}
	if en["detalle"] != "HTTP Error 403" {
		t.Errorf("detalle = %v", en["detalle"])
	}
}
