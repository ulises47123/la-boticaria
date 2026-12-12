package api

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/respaldo"
	"laboticaria/nucleo/wa"
)

// servidorRespaldo arma el servidor completo (todos los módulos) en una carpeta temporal.
// Devuelve el manejador y la carpeta de datos.
func servidorRespaldo(t *testing.T, conJuegos bool) (http.Handler, string) {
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
	almacenPropios, err := propios.Abrir(filepath.Join(dir, "propios"), nil)
	if err != nil {
		t.Fatal(err)
	}
	almacenAyuda, err := ayuda.Abrir(filepath.Join(dir, "ayuda"))
	if err != nil {
		t.Fatal(err)
	}
	var motorJuegos *juegos.Motor
	if conJuegos {
		motorJuegos, err = juegos.Abrir(filepath.Join(dir, "juegos"))
		if err != nil {
			t.Fatal(err)
		}
	}
	b := bot.Nuevo(bot.Opciones{
		Enviador:   cli,
		Config:     bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()},
		RutaConfig: filepath.Join(dir, "config.json"),
		Reloj:      time.Now,
	})
	h := NuevoServidor(cli, b, Opciones{VersionApp: "1.3.0", Carpeta: dir, IA: motorIA, Propios: almacenPropios,
		Juegos: motorJuegos, Ayuda: almacenAyuda})
	return h, dir
}

// peticionRespaldo manda un multipart con el archivo (si no es nil) y el campo de texto "partes".
func peticionRespaldo(t *testing.T, h http.Handler, ruta string, archivo []byte, partes string) *httptest.ResponseRecorder {
	t.Helper()
	var cuerpo bytes.Buffer
	w := multipart.NewWriter(&cuerpo)
	if archivo != nil {
		fw, err := w.CreateFormFile("archivo", "respaldo.zip")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(archivo); err != nil {
			t.Fatal(err)
		}
	}
	if partes != "" {
		if err := w.WriteField("partes", partes); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, ruta, &cuerpo)
	req.Host = "127.0.0.1:8796"
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// exportarRespaldo baja el respaldo por HTTP y devuelve sus bytes.
func exportarRespaldo(t *testing.T, h http.Handler, consulta string) []byte {
	t.Helper()
	rec := peticion(t, h, http.MethodGet, "/respaldo/exportar?"+consulta, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("exportar: %d %s", rec.Code, rec.Body.String())
	}
	return rec.Body.Bytes()
}

// zipHecho arma un zip a mano con las entradas dadas.
func zipHecho(t *testing.T, nombres map[string]string, orden ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range orden {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, nombres[n]); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRespaldoExportarYAnalizar(t *testing.T) {
	h, _ := servidorRespaldo(t, true)
	rec := peticion(t, h, http.MethodGet, "/respaldo/exportar?claves=0&economia=1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("exportar: %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "application/zip" || !strings.Contains(rec.Header().Get("Content-Disposition"), "boticaria-respaldo-") {
		t.Errorf("cabeceras = %v", rec.Header())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	nombres := map[string]bool{}
	for _, f := range zr.File {
		nombres[f.Name] = true
	}
	for _, n := range []string{"manifiesto.json", "bot/config.json", "ia/ia.json", "ayuda/ayuda.json", "juegos/ajustes.json", "juegos/economia.json", "propios/comandos.json"} {
		if !nombres[n] {
			t.Errorf("falta %s en el respaldo; trae %v", n, nombres)
		}
	}

	rec = peticionRespaldo(t, h, "/respaldo/analizar", rec.Body.Bytes(), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("analizar: %d %s", rec.Code, rec.Body.String())
	}
	r := decodificar(t, rec)
	partes, _ := r["partes"].([]any)
	if len(partes) != 6 {
		t.Fatalf("partes = %v", r["partes"])
	}
	propiosParte := partes[5].(map[string]any)
	if propiosParte["id"] != "propios" || propiosParte["detalle"] == "" {
		t.Errorf("parte de propios = %v", propiosParte)
	}
}

func TestRespaldoFlagInvalidoDa400(t *testing.T) {
	h, _ := servidorRespaldo(t, true)
	if rec := peticion(t, h, http.MethodGet, "/respaldo/exportar?claves=si", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("claves=si: %d", rec.Code)
	}
}

func TestRespaldoImportarHTTP(t *testing.T) {
	origen, _ := servidorRespaldo(t, true)
	zipBytes := exportarRespaldo(t, origen, "claves=0&economia=0")

	h, _ := servidorRespaldo(t, true)
	if rec := peticionRespaldo(t, h, "/respaldo/importar", zipBytes, ""); rec.Code != http.StatusBadRequest {
		t.Errorf("sin partes: %d %s", rec.Code, rec.Body.String())
	}
	rec := peticionRespaldo(t, h, "/respaldo/importar", zipBytes, "ayuda, bot")
	if rec.Code != http.StatusOK {
		t.Fatalf("importar: %d %s", rec.Code, rec.Body.String())
	}
	aplicadas, _ := decodificar(t, rec)["aplicadas"].([]any)
	if len(aplicadas) != 2 || aplicadas[0] != "bot" || aplicadas[1] != "ayuda" {
		t.Errorf("aplicadas = %v", aplicadas)
	}
	if rec := peticionRespaldo(t, h, "/respaldo/importar", zipBytes, "sesion"); rec.Code != http.StatusBadRequest {
		t.Errorf("parte inventada: %d", rec.Code)
	}
}

func TestRespaldoSesionDbDa400(t *testing.T) {
	h, _ := servidorRespaldo(t, true)
	zipMalo := zipHecho(t, map[string]string{
		"manifiesto.json": `{"formato":2,"partes":["bot"]}`,
		"bot/config.json": `{}`,
		"sesion.db":       "datos",
	}, "manifiesto.json", "bot/config.json", "sesion.db")
	if rec := peticionRespaldo(t, h, "/respaldo/analizar", zipMalo, ""); rec.Code != http.StatusBadRequest {
		t.Errorf("analizar con sesion.db: %d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionRespaldo(t, h, "/respaldo/importar", zipMalo, "bot"); rec.Code != http.StatusBadRequest {
		t.Errorf("importar con sesion.db: %d %s", rec.Code, rec.Body.String())
	}
}

func TestRespaldoSinJuegosDa409(t *testing.T) {
	origen, _ := servidorRespaldo(t, true)
	zipBytes := exportarRespaldo(t, origen, "claves=0&economia=1")

	h, _ := servidorRespaldo(t, false)
	if rec := peticionRespaldo(t, h, "/respaldo/importar", zipBytes, "juegos"); rec.Code != http.StatusConflict {
		t.Errorf("juegos sin motor: %d %s", rec.Code, rec.Body.String())
	}
}

// fallaJuegos es el motor de juegos real con PonerAjustesJSON fallando.
type fallaJuegos struct{ respaldo.Juegos }

func (f fallaJuegos) PonerAjustesJSON([]byte) error { return errors.New("fallo de prueba") }

func TestRespaldoFallaDa500ConAplicadasVacio(t *testing.T) {
	origen, _ := servidorRespaldo(t, true)
	zipBytes := exportarRespaldo(t, origen, "claves=0&economia=0")

	h, dir := servidorRespaldo(t, true)
	s := h.(*servidor)
	s.respaldo = respaldo.Nuevo(respaldo.Opciones{Carpeta: dir, Version: "1.3.0", Bot: s.bot, IA: s.ia,
		Ayuda: s.ayuda, Juegos: fallaJuegos{s.juegos}, Propios: s.propios})

	rec := peticionRespaldo(t, h, "/respaldo/importar", zipBytes, "bot,juegos")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("código = %d (%s); quería 500", rec.Code, rec.Body.String())
	}
	r := decodificar(t, rec)
	if msg, _ := r["error"].(string); msg == "" {
		t.Errorf("sin mensaje de error: %v", r)
	}
	if aplicadas, ok := r["aplicadas"].([]any); !ok || len(aplicadas) != 0 {
		t.Errorf("aplicadas = %v; quería una lista vacía", r["aplicadas"])
	}
}
