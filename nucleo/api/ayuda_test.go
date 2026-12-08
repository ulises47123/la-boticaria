package api

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/wa"
)

// servidorAyuda arma un núcleo sin conectar con la ayuda y la biblioteca de propios de la carpeta dada.
func servidorAyuda(t *testing.T, dir string) (http.Handler, *propios.Almacen) {
	t.Helper()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cli.Cerrar)
	// Con ayuda.json roto, Abrir devuelve el almacén (con valores por defecto) y el error: se sigue.
	a, err := ayuda.Abrir(filepath.Join(dir, "ayuda"))
	if a == nil {
		t.Fatalf("ayuda.Abrir: %v", err)
	}
	p, err := propios.Abrir(filepath.Join(dir, "propios"), nil)
	if err != nil {
		t.Fatalf("propios.Abrir: %v", err)
	}
	b := bot.Nuevo(bot.Opciones{
		Enviador:   cli,
		Config:     bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()},
		RutaConfig: filepath.Join(dir, "config.json"),
		Reloj:      time.Now,
		Propios:    p,
		Ayuda:      a,
		Version:    "1.2.0",
	})
	return NuevoServidor(cli, b, Opciones{VersionApp: "1.2.0", Ayuda: a, Propios: p}), p
}

func TestAyudaAPIGetPutYValidacion(t *testing.T) {
	h, _ := servidorAyuda(t, t.TempDir())

	rec := peticion(t, h, http.MethodGet, "/ayuda", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /ayuda = %d: %s", rec.Code, rec.Body.String())
	}
	g := decodificar(t, rec)
	if cfg, _ := g["config"].(map[string]any); cfg["activo"] != true || cfg["titulo"] != "Ayuda de {bot}" {
		t.Errorf("config por defecto = %v", g["config"])
	}
	if e, _ := g["estilos"].([]any); len(e) != 6 {
		t.Errorf("estilos = %d, quiero 6", len(e))
	}
	if c, _ := g["categorias"].([]any); len(c) != 6 {
		t.Errorf("categorias = %d, quiero 6", len(c))
	}
	if _, ok := g["error_carga"]; ok {
		t.Errorf("no debe haber error_carga: %v", g)
	}

	casos := []struct {
		nombre, cuerpo, quiero string
	}{
		{"campo fuera de rango", `{"limite_caracteres":10}`, "limite_caracteres"},
		{"estilo desconocido", `{"estilos":{"categorias":"fantasma"}}`, "fantasma"},
		{"banner inexistente", `{"banner":{"tipo":"imagen","archivo":"noexiste"}}`, "no existe"},
		{"JSON roto", `{"titulo":`, "JSON"},
		{"comodín desconocido", `{"titulo":"Hola {nombre}"}`, "{nombre}"},
	}
	for _, c := range casos {
		rec := peticion(t, h, http.MethodPut, "/ayuda", c.cuerpo)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), c.quiero) {
			t.Errorf("%s: PUT = %d %s, quiero 400 con %q", c.nombre, rec.Code, rec.Body.String(), c.quiero)
		}
	}

	rec = peticion(t, h, http.MethodPut, "/ayuda", `{"titulo":"Mi ayuda","estilos":{"titulo":"normal"},"enlace":{"activo":false}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT válido = %d: %s", rec.Code, rec.Body.String())
	}
	cfg, _ := decodificar(t, peticion(t, h, http.MethodGet, "/ayuda", ""))["config"].(map[string]any)
	if cfg["titulo"] != "Mi ayuda" || cfg["limite_caracteres"] != float64(1000) {
		t.Errorf("el PUT no se guardó con los valores por defecto para lo que falta: %v", cfg)
	}
}

func TestAyudaAPIBannerTipoCorrecto(t *testing.T) {
	h, p := servidorAyuda(t, t.TempDir())
	img, err := p.Agregar(context.Background(), propios.TipoImagen, "banner.png", bytes.NewReader(pngPrueba(t)))
	if err != nil {
		t.Fatalf("subir imagen: %v", err)
	}
	rec := peticion(t, h, http.MethodPut, "/ayuda", `{"banner":{"tipo":"gif","archivo":"`+img.ID+`"}}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "es un imagen") {
		t.Errorf("un banner gif con una imagen debe fallar: %d %s", rec.Code, rec.Body.String())
	}
	rec = peticion(t, h, http.MethodPut, "/ayuda", `{"banner":{"tipo":"imagen","archivo":"`+img.ID+`"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("banner imagen válido = %d: %s", rec.Code, rec.Body.String())
	}
	cfg, _ := decodificar(t, peticion(t, h, http.MethodGet, "/ayuda", ""))["config"].(map[string]any)
	if b, _ := cfg["banner"].(map[string]any); b["tipo"] != "imagen" || b["archivo"] != img.ID {
		t.Errorf("banner guardado = %v", cfg["banner"])
	}
}

func TestAyudaAPIVistaYPagina(t *testing.T) {
	h, _ := servidorAyuda(t, t.TempDir())

	rec := peticion(t, h, http.MethodPost, "/ayuda/vista", `{"config":{"estilos":{"titulo":"normal"},"titulo":"Prueba"},"categoria":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /ayuda/vista = %d: %s", rec.Code, rec.Body.String())
	}
	v := decodificar(t, rec)
	texto, _ := v["texto"].(string)
	if !strings.HasPrefix(texto, "*Prueba*") {
		t.Errorf("el título sin guardar no se usó: %q", texto)
	}
	for _, campo := range []string{"banner", "recortado", "categorias", "caracteres", "lineas", "linea_mas_larga"} {
		if _, ok := v[campo]; !ok {
			t.Errorf("falta %s en la respuesta", campo)
		}
	}
	// linea_mas_larga mide solo comando, t\u00edtulo e informaci\u00f3n: ni descripciones ni la URL.
	if v["linea_mas_larga"].(float64) > 34 {
		t.Errorf("linea_mas_larga = %v, pasa de 34", v["linea_mas_larga"])
	}

	rec = peticion(t, h, http.MethodPost, "/ayuda/vista", "")
	if rec.Code != http.StatusOK {
		t.Errorf("POST /ayuda/vista sin cuerpo = %d", rec.Code)
	}
	rec = peticion(t, h, http.MethodPost, "/ayuda/vista", `{"config":{"estilos":{"titulo":"fantasma"}}}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("config inválida en la vista = %d, quiero 400", rec.Code)
	}

	rec = peticion(t, h, http.MethodGet, "/ayuda/vista.html?categoria=basicos&tema=claro", "")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "<!DOCTYPE html>") ||
		!strings.Contains(rec.Header().Get("Content-Type"), "text/html") || !strings.Contains(rec.Body.String(), "classList.add('claro')") {
		t.Errorf("GET /ayuda/vista.html = %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestAyudaAPIJSONRotoSeExpone(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "ayuda"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ayuda", "ayuda.json"), []byte(`{"titulo":`), 0o644); err != nil {
		t.Fatal(err)
	}
	h, _ := servidorAyuda(t, dir)
	g := decodificar(t, peticion(t, h, http.MethodGet, "/ayuda", ""))
	if e, _ := g["error_carga"].(string); !strings.Contains(e, "ayuda.json") {
		t.Errorf("GET /ayuda debe mostrar el error de ayuda.json: %v", g)
	}
	if rec := peticion(t, h, http.MethodPut, "/ayuda", `{"titulo":"x"}`); rec.Code == http.StatusOK {
		t.Error("con ayuda.json roto no debe guardarse nada")
	}
}
