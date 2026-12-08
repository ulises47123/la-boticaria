package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/wa"
)

// peticion llama al servidor como lo haría el panel (Host 127.0.0.1).
func peticion(t *testing.T, h http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	req.Host = "127.0.0.1:8796"
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodificar(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("respuesta no JSON: %s", rec.Body.String())
	}
	return m
}

// Un núcleo sin conectar (datos vacíos): /estado trae fase, progreso y pausado; /ajustes trae los campos nuevos.
func TestEstadoYAjustesNuevos(t *testing.T) {
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Cerrar()
	b := bot.Nuevo(bot.Opciones{
		Enviador:   cli,
		Config:     bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()},
		RutaConfig: filepath.Join(dir, "config.json"),
		Reloj:      time.Now,
	})
	h := NuevoServidor(cli, b, Opciones{VersionApp: "1.2.0"})

	est := decodificar(t, peticion(t, h, http.MethodGet, "/estado", ""))
	if est["fase"] != "desconectado" || est["progreso"] != float64(-1) || est["pausado"] != false {
		t.Fatalf("/estado = %v", est)
	}
	if est["version"] != "1.2.0" {
		t.Errorf("version = %v", est["version"])
	}

	ajs := decodificar(t, peticion(t, h, http.MethodGet, "/ajustes", ""))
	reac, _ := ajs["reacciones"].(map[string]any)
	if reac["activas"] != true || reac["espera"] != "⏳" || reac["enviando"] != "📤" || reac["listo"] != "✅" || reac["error"] != "❌" {
		t.Fatalf("reacciones = %v", ajs["reacciones"])
	}
	if pre, _ := ajs["prefijos"].([]any); len(pre) != 3 {
		t.Errorf("prefijos = %v", ajs["prefijos"])
	}

	// PUT con cambios parciales: pausado, administradores, prefijos y un emoji.
	cambio := `{"pausado":true,"administradores":["+54 9 11 5555-0001"],"prefijos":["/","#"],"reacciones":{"espera":"⌛"}}`
	rec := peticion(t, h, http.MethodPut, "/ajustes", cambio)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /ajustes = %d %s", rec.Code, rec.Body.String())
	}
	ajs = decodificar(t, rec)
	if ajs["pausado"] != true {
		t.Errorf("pausado tras PUT = %v", ajs["pausado"])
	}
	if adm, _ := ajs["administradores"].([]any); len(adm) != 1 || adm[0] != "5491155550001@s.whatsapp.net" {
		t.Errorf("administradores = %v", ajs["administradores"])
	}
	if reac, _ := ajs["reacciones"].(map[string]any); reac["espera"] != "⌛" || reac["listo"] != "✅" {
		t.Errorf("reacciones tras PUT parcial = %v", reac)
	}

	est = decodificar(t, peticion(t, h, http.MethodGet, "/estado", ""))
	if est["pausado"] != true {
		t.Fatalf("/estado no vio la pausa: %v", est)
	}

	// Validación: prefijos de 0 o con letras, emojis con espacio, administradores inválidos.
	malos := []string{
		`{"prefijos":[]}`,
		`{"prefijos":["a"]}`,
		`{"prefijos":["@"]}`,
		`{"prefijos":["/","/","/","/","/","/","/","/","/"]}`,
		`{"reacciones":{"espera":"x y"}}`,
		`{"reacciones":{"listo":""}}`,
		`{"administradores":["no es un numero"]}`,
	}
	for _, m := range malos {
		if rec := peticion(t, h, http.MethodPut, "/ajustes", m); rec.Code != http.StatusBadRequest {
			t.Errorf("PUT %s = %d; quiero 400", m, rec.Code)
		}
	}
	// Tras los rechazos, la configuración es la misma.
	ajs = decodificar(t, peticion(t, h, http.MethodGet, "/ajustes", ""))
	if pre, _ := ajs["prefijos"].([]any); len(pre) != 2 {
		t.Errorf("prefijos cambiaron tras rechazos: %v", ajs["prefijos"])
	}

	// El nombre del asistente aparece en la lista de comandos (sin IA: "Mica").
	lista, _ := ajs["lista_comandos"].([]any)
	encontrada := false
	for _, c := range lista {
		m, _ := c.(map[string]any)
		if m["id"] == "mica" {
			encontrada = true
			if !strings.HasPrefix(m["ejemplo"].(string), "/mica") && !strings.HasPrefix(m["ejemplo"].(string), "/") {
				t.Errorf("ejemplo de mica = %v", m["ejemplo"])
			}
		}
	}
	if !encontrada {
		t.Error("falta la entrada mica en lista_comandos")
	}
}
