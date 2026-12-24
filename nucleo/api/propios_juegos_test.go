package api

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/wa"
)

type archivoSubida struct {
	nombre string
	datos  []byte
}

// peticionMultipart manda un multipart/form-data con el campo "archivo" repetido.
func peticionMultipart(t *testing.T, h http.Handler, ruta string, archivos ...archivoSubida) *httptest.ResponseRecorder {
	t.Helper()
	var cuerpo bytes.Buffer
	w := multipart.NewWriter(&cuerpo)
	for _, a := range archivos {
		fw, err := w.CreateFormFile("archivo", a.nombre)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(a.datos); err != nil {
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

func pngPrueba(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	img.Set(2, 2, color.RGBA{0, 128, 255, 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// servidorPrueba arma el servidor con comandos propios y juegos en carpetas temporales.
func servidorPrueba(t *testing.T, conPropios bool) (http.Handler, *propios.Almacen, *bot.Bot) {
	t.Helper()
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cli.Cerrar)
	var almacen *propios.Almacen
	if conPropios {
		almacen, err = propios.Abrir(filepath.Join(dir, "propios"), nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	motor, err := juegos.Abrir(filepath.Join(dir, "juegos"))
	if err != nil {
		t.Fatal(err)
	}
	b := bot.Nuevo(bot.Opciones{
		Enviador:   cli,
		Config:     bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()},
		RutaConfig: filepath.Join(dir, "config.json"),
		Reloj:      time.Now,
		Propios:    almacen,
		Juegos:     motor,
	})
	h := NuevoServidor(cli, b, Opciones{VersionApp: "1.2.0", Propios: almacen, Juegos: motor})
	return h, almacen, b
}

func TestPropiosSubidaValidaEInvalida(t *testing.T) {
	h, _, _ := servidorPrueba(t, true)
	rec := peticionMultipart(t, h, "/propios/archivos?tipo=imagen",
		archivoSubida{"foto.png", pngPrueba(t)},
		archivoSubida{"malo.jpg", []byte("esto no es una imagen")})
	if rec.Code != http.StatusOK {
		t.Fatalf("subida: %d %s", rec.Code, rec.Body.String())
	}
	r := decodificar(t, rec)
	if n := len(r["agregados"].([]any)); n != 1 {
		t.Errorf("agregados = %d, quería 1: %v", n, r)
	}
	errs := r["errores"].([]any)
	if len(errs) != 1 || errs[0].(map[string]any)["nombre"] != "malo.jpg" {
		t.Errorf("errores = %v", errs)
	}
	if rec := peticionMultipart(t, h, "/propios/archivos?tipo=otra", archivoSubida{"x.png", pngPrueba(t)}); rec.Code != http.StatusBadRequest {
		t.Errorf("tipo inválido: %d", rec.Code)
	}
	if rec := peticionMultipart(t, h, "/propios/archivos?tipo=imagen"); rec.Code != http.StatusBadRequest {
		t.Errorf("sin archivos: %d", rec.Code)
	}
}

func TestPropiosComandosCRUDMiniaturaExportarImportar(t *testing.T) {
	h, _, _ := servidorPrueba(t, true)
	rec := peticionMultipart(t, h, "/propios/archivos?tipo=imagen", archivoSubida{"foto.png", pngPrueba(t)})
	id := decodificar(t, rec)["agregados"].([]any)[0].(map[string]any)["id"].(string)

	cuerpo := `{"nombre":"Hola","disparos":["hola"],"textos":["Hola {nombre}!"],"imagenes":["` + id + `"],"activo":true,"con_prefijo":false}`
	rec = peticion(t, h, http.MethodPost, "/propios/comandos", cuerpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("crear comando: %d %s", rec.Code, rec.Body.String())
	}
	cmd := decodificar(t, rec)
	cmdID, _ := cmd["id"].(string)
	if cmdID == "" || cmd["tipo"] != "respuesta" {
		t.Fatalf("comando creado = %v", cmd)
	}
	if rec := peticion(t, h, http.MethodPost, "/propios/comandos", `{"nombre":"","disparos":["x"],"textos":["y"]}`); rec.Code != http.StatusBadRequest {
		t.Errorf("comando sin nombre: %d", rec.Code)
	}

	est := decodificar(t, peticion(t, h, http.MethodGet, "/propios", ""))
	if len(est["comandos"].([]any)) != 4 { // 3 de ejemplo + el nuevo
		t.Errorf("comandos en /propios: %d", len(est["comandos"].([]any)))
	}
	if est["limites"].(map[string]any)["max_imagenes"] != float64(200) {
		t.Errorf("límites = %v", est["limites"])
	}

	cuerpo2 := strings.Replace(cuerpo, `"Hola {nombre}!"`, `"Buenas {nombre}!"`, 1)
	if rec := peticion(t, h, http.MethodPut, "/propios/comandos/"+cmdID, cuerpo2); rec.Code != http.StatusOK {
		t.Fatalf("editar: %d %s", rec.Code, rec.Body.String())
	}
	if rec := peticion(t, h, http.MethodPut, "/propios/comandos/no-existe", cuerpo2); rec.Code != http.StatusNotFound {
		t.Errorf("editar inexistente: %d", rec.Code)
	}

	// miniatura: la imagen tal cual
	rec = peticion(t, h, http.MethodGet, "/propios/archivos/"+id, "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || rec.Header().Get("Cache-Control") != "private, max-age=3600" {
		t.Errorf("miniatura: %d %v", rec.Code, rec.Header())
	}

	// exportar y volver a importar
	rec = peticion(t, h, http.MethodGet, "/propios/exportar", "")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment; filename=\"boticaria-comandos-") {
		t.Fatalf("exportar: %d %v", rec.Code, rec.Header())
	}
	zipDatos := rec.Body.Bytes()
	rec = peticionMultipart(t, h, "/propios/importar", archivoSubida{"comandos.zip", zipDatos})
	if rec.Code != http.StatusOK {
		t.Fatalf("importar: %d %s", rec.Code, rec.Body.String())
	}
	if rec := peticionMultipart(t, h, "/propios/importar", archivoSubida{"basura.zip", []byte("no es zip")}); rec.Code != http.StatusBadRequest {
		t.Errorf("importar basura: %d", rec.Code)
	}

	if rec := peticion(t, h, http.MethodDelete, "/propios/comandos/"+cmdID, ""); rec.Code != http.StatusOK {
		t.Errorf("borrar comando: %d", rec.Code)
	}
	if rec := peticion(t, h, http.MethodDelete, "/propios/archivos/"+id, ""); rec.Code != http.StatusOK {
		t.Errorf("borrar archivo: %d", rec.Code)
	}
	if rec := peticion(t, h, http.MethodGet, "/propios/archivos/"+id, ""); rec.Code != http.StatusNotFound {
		t.Errorf("archivo borrado: %d", rec.Code)
	}
}

func TestPropiosSinAlmacenResponde503(t *testing.T) {
	h, _, _ := servidorPrueba(t, false)
	if rec := peticion(t, h, http.MethodGet, "/propios", ""); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("sin propios: %d", rec.Code)
	}
}

func TestJuegosGetPutAjustesEInterruptores(t *testing.T) {
	h, _, _ := servidorPrueba(t, true)
	rec := peticion(t, h, http.MethodGet, "/juegos", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /juegos: %d %s", rec.Code, rec.Body.String())
	}
	r := decodificar(t, rec)
	lista := r["lista"].([]any)
	if len(lista) < 20 {
		t.Errorf("lista de juegos = %d", len(lista))
	}
	for _, x := range lista {
		m := x.(map[string]any)
		if m["id"] == "diario" && m["encendido"] != false {
			t.Errorf("diario debería estar apagado: %v", m)
		}
		if m["id"] == "admitir" && m["encendido"] != true {
			t.Errorf("admitir debería estar encendido: %v", m)
		}
	}
	if r["ajustes"].(map[string]any)["diario"] == nil {
		t.Errorf("ajustes sin sección diario: %v", r["ajustes"])
	}

	if rec := peticion(t, h, http.MethodPut, "/juegos/ajustes", `{"diario":{"premio":0}}`); rec.Code != http.StatusBadRequest {
		t.Errorf("premio 0 debería ser inválido: %d %s", rec.Code, rec.Body.String())
	}
	cambio := `{"diario":{"premio":750,"esperaMinutos":60}}`
	if rec := peticion(t, h, http.MethodPut, "/juegos/ajustes", cambio); rec.Code != http.StatusOK {
		t.Fatalf("PUT /juegos/ajustes: %d %s", rec.Code, rec.Body.String())
	}
	if premio := decodificar(t, peticion(t, h, http.MethodGet, "/juegos", ""))["ajustes"].(map[string]any)["diario"].(map[string]any)["premio"]; premio != float64(750) {
		t.Errorf("premio = %v", premio)
	}

	// interruptores maestros por /ajustes
	rec = peticion(t, h, http.MethodPut, "/ajustes", `{"juegos_activos": true, "avanzadas_activas": true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /ajustes: %d %s", rec.Code, rec.Body.String())
	}
	aj := decodificar(t, rec)
	if aj["juegos_activos"] != true || aj["avanzadas_activas"] != true {
		t.Errorf("interruptores = %v", aj)
	}
	comandos := aj["comandos"].(map[string]any)
	if comandos["diario"] != false || comandos["admitir"] != true || comandos["sticker"] != true {
		t.Errorf("mapa comandos = %v", comandos)
	}
}

func TestJuegosSinMotorResponde503(t *testing.T) {
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Cerrar()
	b := bot.Nuevo(bot.Opciones{Enviador: cli, Config: bot.Config{Responder: bot.ResponderTodos}, Reloj: time.Now})
	h := NuevoServidor(cli, b, Opciones{})
	if rec := peticion(t, h, http.MethodGet, "/juegos", ""); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("sin juegos: %d", rec.Code)
	}
}
