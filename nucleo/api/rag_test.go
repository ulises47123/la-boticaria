package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/wa"
)

// notasDoble es un Notas de mentira: guarda lo que le piden.
type notasDoble struct {
	activo     bool
	caracteres int
	fuentes    []FuenteNotas
	llamadas   []string
}

func (n *notasDoble) Activo() bool { return n.activo }

func (n *notasDoble) Ajustar(activo bool) error {
	n.activo = activo
	n.llamadas = append(n.llamadas, fmt.Sprintf("ajustar:%v", activo))
	return nil
}

func (n *notasDoble) Fuentes() []FuenteNotas { return n.fuentes }

func (n *notasDoble) Caracteres() int { return n.caracteres }

func (n *notasDoble) Importar(tipo, nombre string, datos []byte) (FuenteNotas, error) {
	n.llamadas = append(n.llamadas, "importar:"+tipo+":"+nombre)
	f := FuenteNotas{ID: fmt.Sprint(len(n.fuentes) + 1), Nombre: nombre, Formato: "txt", Tipo: tipo, Creado: time.Now()}
	n.fuentes = append(n.fuentes, f)
	return f, nil
}

func (n *notasDoble) AgregarNota(tipo, texto string) (FuenteNotas, error) {
	n.llamadas = append(n.llamadas, "nota:"+tipo+":"+texto)
	return FuenteNotas{ID: "9", Nombre: "Notas de WhatsApp", Formato: "nota", Tipo: tipo, Creado: time.Now()}, nil
}

func (n *notasDoble) CambiarTipo(id, tipo string) error {
	n.llamadas = append(n.llamadas, "tipo:"+id+":"+tipo)
	return nil
}

func (n *notasDoble) Borrar(id string) error {
	n.llamadas = append(n.llamadas, "borrar:"+id)
	return nil
}

// servidorRAG arma el servidor con las notas dadas (sin IA: "Mis notas" no la necesita).
func servidorRAG(t *testing.T, n Notas) http.Handler {
	t.Helper()
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cli.Cerrar)
	b := bot.Nuevo(bot.Opciones{Enviador: cli, Config: bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()},
		RutaConfig: filepath.Join(dir, "config.json"), Reloj: time.Now})
	return NuevoServidor(cli, b, Opciones{VersionApp: "1.3.0", Carpeta: dir, Notas: n})
}

// subidaRAG arma un multipart con el campo tipo y los archivos dados (nombre -> contenido).
func subidaRAG(t *testing.T, h http.Handler, tipo string, archivos map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var cuerpo bytes.Buffer
	w := multipart.NewWriter(&cuerpo)
	_ = w.WriteField("tipo", tipo)
	for nombre, datos := range archivos {
		fw, err := w.CreateFormFile("archivo", nombre)
		if err != nil {
			t.Fatal(err)
		}
		fw.Write([]byte(datos))
	}
	w.Close()
	req := httptest.NewRequest(http.MethodPost, "/rag/fuentes", &cuerpo)
	req.Host = "127.0.0.1:8796"
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRAGSin503SiNoHayNotas(t *testing.T) {
	h := servidorRAG(t, nil)
	for _, c := range []struct{ m, r, cuerpo string }{
		{http.MethodGet, "/rag", ""}, {http.MethodPut, "/rag", `{}`},
		{http.MethodPost, "/rag/nota", `{"texto":"x"}`}, {http.MethodPut, "/rag/fuentes/1", `{"tipo":"publica"}`},
		{http.MethodDelete, "/rag/fuentes/1", ""},
	} {
		if rec := peticion(t, h, c.m, c.r, c.cuerpo); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s sin notas: %d", c.m, c.r, rec.Code)
		}
	}
}

func TestRAGGetVistaConTiposYAviso(t *testing.T) {
	n := &notasDoble{activo: true, caracteres: 45000, fuentes: []FuenteNotas{
		{ID: "1", Nombre: "garantia.txt", Formato: "txt", Tipo: "personal", Creado: time.Now(), Fragmentos: 3, Bytes: 100},
	}}
	rec := peticion(t, servidorRAG(t, n), http.MethodGet, "/rag", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /rag: %d %s", rec.Code, rec.Body.String())
	}
	var v struct {
		Activo          bool   `json:"activo"`
		TotalCaracteres int    `json:"total_caracteres"`
		Aviso           string `json:"aviso"`
		Fuentes         []struct {
			Nombre string `json:"nombre"`
			Tipo   string `json:"tipo"`
		} `json:"fuentes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if !v.Activo || v.TotalCaracteres != 45000 || v.Aviso == "" {
		t.Fatalf("vista: %+v", v)
	}
	if len(v.Fuentes) != 1 || v.Fuentes[0].Tipo != "personal" {
		t.Fatalf("fuentes con tipo: %+v", v.Fuentes)
	}
}

func TestRAGGetSinAvisoSiEsChico(t *testing.T) {
	n := &notasDoble{activo: true, caracteres: 300}
	rec := peticion(t, servidorRAG(t, n), http.MethodGet, "/rag", "")
	if strings.Contains(rec.Body.String(), "muchas notas") {
		t.Fatalf("no debe avisar con poco texto: %s", rec.Body.String())
	}
}

func TestRAGPutActivo(t *testing.T) {
	n := &notasDoble{activo: true}
	rec := peticion(t, servidorRAG(t, n), http.MethodPut, "/rag", `{"activo":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /rag: %d %s", rec.Code, rec.Body.String())
	}
	if len(n.llamadas) != 1 || n.llamadas[0] != "ajustar:false" {
		t.Fatalf("llamadas: %v", n.llamadas)
	}
}

func TestRAGSubidaConTipo(t *testing.T) {
	n := &notasDoble{activo: true}
	h := servidorRAG(t, n)
	if rec := subidaRAG(t, h, "publica", map[string]string{"horarios.txt": "De 9 a 13."}); rec.Code != http.StatusOK {
		t.Fatalf("subida pública: %d %s", rec.Code, rec.Body.String())
	}
	if len(n.llamadas) != 1 || n.llamadas[0] != "importar:publica:horarios.txt" {
		t.Fatalf("llamadas: %v", n.llamadas)
	}
	if rec := subidaRAG(t, h, "secreto", map[string]string{"x.txt": "x"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("un tipo inválido tiene que dar 400: %d", rec.Code)
	}
}

func TestRAGNotaPublicaYValidaciones(t *testing.T) {
	n := &notasDoble{activo: true}
	h := servidorRAG(t, n)
	if rec := peticion(t, h, http.MethodPost, "/rag/nota", `{"texto":"Abrimos de 9 a 13","tipo":"publica"}`); rec.Code != http.StatusOK {
		t.Fatalf("nota pública: %d %s", rec.Code, rec.Body.String())
	}
	if len(n.llamadas) != 1 || n.llamadas[0] != "nota:publica:Abrimos de 9 a 13" {
		t.Fatalf("llamadas: %v", n.llamadas)
	}
	if rec := peticion(t, h, http.MethodPost, "/rag/nota", `{"texto":"   "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("nota vacía: %d", rec.Code)
	}
	if rec := peticion(t, h, http.MethodPost, "/rag/nota", `{"texto":"x","tipo":"otra"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("tipo inválido: %d", rec.Code)
	}
}

func TestRAGPutFuenteTipoYBorrar(t *testing.T) {
	n := &notasDoble{activo: true, fuentes: []FuenteNotas{{ID: "1", Nombre: "x.txt", Formato: "txt", Tipo: "personal"}}}
	h := servidorRAG(t, n)
	if rec := peticion(t, h, http.MethodPut, "/rag/fuentes/1", `{"tipo":"publica"}`); rec.Code != http.StatusOK {
		t.Fatalf("cambiar tipo: %d %s", rec.Code, rec.Body.String())
	}
	if rec := peticion(t, h, http.MethodPut, "/rag/fuentes/1", `{"tipo":"todos"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("tipo inválido: %d", rec.Code)
	}
	if rec := peticion(t, h, http.MethodDelete, "/rag/fuentes/1", ""); rec.Code != http.StatusOK {
		t.Fatalf("borrar: %d", rec.Code)
	}
	if len(n.llamadas) != 2 || n.llamadas[0] != "tipo:1:publica" || n.llamadas[1] != "borrar:1" {
		t.Fatalf("llamadas: %v", n.llamadas)
	}
}

// Las rutas de bases y de prueba ya no existen.
func TestRAGRutasDeBasesYPruebaYaNoExisten(t *testing.T) {
	h := servidorRAG(t, &notasDoble{activo: true})
	for _, c := range []struct{ m, r, cuerpo string }{
		{http.MethodPost, "/rag/bases", `{"nombre":"x"}`},
		{http.MethodPut, "/rag/chat", `{"chat":"x","base":"y"}`},
		{http.MethodPost, "/rag/probar", `{"pregunta":"x"}`},
	} {
		if rec := peticion(t, h, c.m, c.r, c.cuerpo); rec.Code == http.StatusOK {
			t.Errorf("%s %s no debe existir", c.m, c.r)
		}
	}
}
