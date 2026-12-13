package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/recordatorios"
	"laboticaria/nucleo/wa"
)

// envioNuloAPI es un envío que nunca se usa en estos tests.
type envioNuloAPI struct{}

func (envioNuloAPI) Conectado() bool                                        { return true }
func (envioNuloAPI) Enviar(context.Context, string, string, []string) error { return nil }

// servidorRecordatorios arma el servidor con un servicio de recordatorios real (o nil si conServicio es false).
func servidorRecordatorios(t *testing.T, conServicio bool) (http.Handler, *recordatorios.Servicio) {
	t.Helper()
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cli.Cerrar)
	b := bot.Nuevo(bot.Opciones{Enviador: cli, Config: bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()}, Reloj: time.Now})
	var s *recordatorios.Servicio
	opc := Opciones{VersionApp: "1.3.3", Carpeta: dir}
	if conServicio {
		s, err = recordatorios.Abrir(dir, recordatorios.Opciones{Envio: envioNuloAPI{}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Cerrar)
		opc.Recordatorios = s
	}
	return NuevoServidor(cli, b, opc), s
}

func TestRecordatoriosListarYBorrar(t *testing.T) {
	h, s := servidorRecordatorios(t, true)
	if _, err := s.Crear("120363000000000001@g.us", "5491100000002@s.whatsapp.net", "Ana", "en 3 horas comprar pan"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Crear("5491100000001@s.whatsapp.net", "5491100000001@s.whatsapp.net", "Yo", "mañana a las 9 dentista"); err != nil {
		t.Fatal(err)
	}
	w := peticion(t, h, http.MethodGet, "/recordatorios", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /recordatorios: %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		Recordatorios []struct {
			ID        string `json:"id"`
			ChatCorto string `json:"chat_corto"`
			Texto     string `json:"texto"`
		} `json:"recordatorios"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Recordatorios) != 2 {
		t.Fatalf("lista: %+v", resp.Recordatorios)
	}
	if resp.Recordatorios[0].Texto != "comprar pan" || resp.Recordatorios[0].ChatCorto != "Grupo …0001" {
		t.Fatalf("primero por vencimiento, con chat abreviado: %+v", resp.Recordatorios[0])
	}
	if resp.Recordatorios[1].ChatCorto != "Chat …0001" {
		t.Fatalf("chat privado: %+v", resp.Recordatorios[1])
	}

	id := resp.Recordatorios[0].ID
	if w := peticion(t, h, http.MethodDelete, "/recordatorios/"+id, ""); w.Code != http.StatusOK {
		t.Fatalf("DELETE: %d %s", w.Code, w.Body.String())
	}
	if n := len(s.Todos()); n != 1 {
		t.Fatalf("tras borrar quedan %d", n)
	}
	if w := peticion(t, h, http.MethodDelete, "/recordatorios/no-existe", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("un id que no existe: %d", w.Code)
	}
}

func TestRecordatoriosSinServicioResponde503(t *testing.T) {
	h, _ := servidorRecordatorios(t, false)
	if w := peticion(t, h, http.MethodGet, "/recordatorios", ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("sin servicio: %d", w.Code)
	}
}
