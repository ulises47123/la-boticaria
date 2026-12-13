package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/wa"
)

// TestCuentaXEstadoYAjustes revisa GET /cuenta-x y POST /cuenta-x/ajustes: la sesión y el @usuario salen, las
// cookies nunca, y el cambio parcial se guarda en config.json.
func TestCuentaXEstadoYAjustes(t *testing.T) {
	dir := t.TempDir()
	cuenta := filepath.Join(dir, "cuenta-x")
	if err := os.MkdirAll(cuenta, 0o755); err != nil {
		t.Fatal(err)
	}
	const secreto = "auth_token\tSECRETO-DE-PRUEBA"
	if err := os.WriteFile(filepath.Join(cuenta, "cookies.txt"), []byte(secreto), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cuenta, "usuario.txt"), []byte("ulises\n"), 0o600); err != nil {
		t.Fatal(err)
	}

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
	h := NuevoServidor(cli, b, Opciones{VersionApp: "1.4.0", Carpeta: dir, CarpetaCuentaX: cuenta})

	rec := peticion(t, h, http.MethodGet, "/cuenta-x", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /cuenta-x = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "SECRETO") {
		t.Fatal("la respuesta no debe incluir las cookies")
	}
	est := decodificar(t, rec)
	if est["sesion"] != true || est["usuario"] != "ulises" || est["vencida"] != false {
		t.Errorf("estado = %v", est)
	}
	if est["quien"] != "admins" || est["vxtwitter"] != true || est["sensible_grupos"] != false {
		t.Errorf("ajustes por defecto = %v", est)
	}

	// la sesión venció: el archivo de vencimiento coincide con el mtime actual de las cookies
	info, err := os.Stat(filepath.Join(cuenta, "cookies.txt"))
	if err != nil {
		t.Fatal(err)
	}
	marca, _ := json.Marshal(map[string]int64{"mtime": info.ModTime().UnixNano()})
	if err := os.WriteFile(descargas.RutaVencida(dir), marca, 0o600); err != nil {
		t.Fatal(err)
	}
	if est := decodificar(t, peticion(t, h, http.MethodGet, "/cuenta-x", "")); est["vencida"] != true {
		t.Errorf("con la marca de vencimiento, vencida = %v", est["vencida"])
	}

	rec = peticion(t, h, http.MethodPost, "/cuenta-x/ajustes", `{"quien":"todos","sensible_grupos":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST ajustes = %d: %s", rec.Code, rec.Body.String())
	}
	est = decodificar(t, rec)
	if est["quien"] != "todos" || est["sensible_grupos"] != true || est["vxtwitter"] != true {
		t.Errorf("después del cambio = %v", est)
	}
	guardado, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(guardado), `"cuenta_x"`) || !strings.Contains(string(guardado), `"quien": "todos"`) {
		t.Errorf("config.json no guardó cuenta_x: %s", guardado)
	}

	if rec := peticion(t, h, http.MethodPost, "/cuenta-x/ajustes", `{"quien":"nadie"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("quien inválido = %d, se esperaba 400", rec.Code)
	}
}
