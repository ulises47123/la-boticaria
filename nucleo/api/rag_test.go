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
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/wa"
)

// notasDoble es un Notas de mentira que guarda lo que le piden.
type notasDoble struct {
	ajustes     AjustesNotas
	bases       []BaseNotas
	chats       []ChatBase
	fuentes     []FuenteNotas
	hallazgos   []HallazgoNotas
	errImportar string
	llamadas    []string
}

func (n *notasDoble) Config() AjustesNotas { return n.ajustes }
func (n *notasDoble) Ajustar(a AjustesNotas) error {
	n.llamadas = append(n.llamadas, "ajustar")
	n.ajustes = a
	return nil
}
func (n *notasDoble) Bases() []BaseNotas       { return n.bases }
func (n *notasDoble) ChatsConBase() []ChatBase { return n.chats }
func (n *notasDoble) CrearBase(nombre string) (BaseNotas, error) {
	b := BaseNotas{ID: "b1", Nombre: nombre}
	n.bases = append(n.bases, b)
	return b, nil
}
func (n *notasDoble) RenombrarBase(id, nombre string) error {
	n.llamadas = append(n.llamadas, "renombrar "+id+" "+nombre)
	return nil
}
func (n *notasDoble) BorrarBase(id string) error {
	n.llamadas = append(n.llamadas, "borrar "+id)
	return nil
}
func (n *notasDoble) AsignarBase(chat, base, nombre string) error {
	n.llamadas = append(n.llamadas, "asignar "+chat+"|"+base+"|"+nombre)
	return nil
}
func (n *notasDoble) Fuentes(base string) []FuenteNotas {
	var out []FuenteNotas
	for _, f := range n.fuentes {
		if base == "" || f.Base == base {
			out = append(out, f)
		}
	}
	return out
}
func (n *notasDoble) Importar(base, nombre string, datos []byte) (FuenteNotas, error) {
	if n.errImportar != "" && strings.Contains(nombre, "malo") {
		return FuenteNotas{}, fmt.Errorf("%s", n.errImportar)
	}
	f := FuenteNotas{ID: "f" + nombre, Nombre: nombre, Tipo: "txt", Base: base, Creado: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC), Fragmentos: 2, Bytes: int64(len(datos))}
	n.fuentes = append(n.fuentes, f)
	return f, nil
}
func (n *notasDoble) AgregarNota(base, texto string) (FuenteNotas, error) {
	n.llamadas = append(n.llamadas, "nota "+base+"|"+texto)
	return FuenteNotas{ID: "nota1", Nombre: "Notas de WhatsApp", Tipo: "nota", Base: base}, nil
}
func (n *notasDoble) Borrar(id string) error {
	n.llamadas = append(n.llamadas, "borrar fuente "+id)
	return nil
}
func (n *notasDoble) Buscar(_ context.Context, base, pregunta string, _ time.Time) ([]HallazgoNotas, error) {
	n.llamadas = append(n.llamadas, "buscar "+base+"|"+pregunta)
	return n.hallazgos, nil
}

// servidorRAG arma el servidor con el doble de notas y, opcionalmente, un motor de IA apuntando a url.
func servidorRAG(t *testing.T, n Notas, urlIA string) http.Handler {
	t.Helper()
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cli.Cerrar)
	var motor *ia.Motor
	if urlIA != "" {
		motor, err = ia.Nuevo(filepath.Join(dir, "ia.json"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := motor.AgregarClave("compatible", "x", "clave-de-prueba-123456", "modelo", urlIA); err != nil {
			t.Fatal(err)
		}
	}
	b := bot.Nuevo(bot.Opciones{Enviador: cli, Config: bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()},
		RutaConfig: filepath.Join(dir, "config.json"), Reloj: time.Now})
	return NuevoServidor(cli, b, Opciones{VersionApp: "1.3.0", Carpeta: dir, IA: motor, Notas: n})
}

// subidaRAG arma un multipart con el campo base y los archivos dados (nombre -> contenido).
func subidaRAG(t *testing.T, h http.Handler, base string, archivos map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var cuerpo bytes.Buffer
	w := multipart.NewWriter(&cuerpo)
	_ = w.WriteField("base", base)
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

func TestRAGSin503SiNoHayBase(t *testing.T) {
	h := servidorRAG(t, nil, "")
	for _, c := range []struct{ m, r, cuerpo string }{
		{http.MethodGet, "/rag", ""}, {http.MethodPut, "/rag", `{}`}, {http.MethodPost, "/rag/bases", `{"nombre":"x"}`},
		{http.MethodPost, "/rag/nota", `{"texto":"x"}`}, {http.MethodPost, "/rag/probar", `{"pregunta":"x"}`},
		{http.MethodDelete, "/rag/fuentes/abc", ""},
	} {
		if rec := peticion(t, h, c.m, c.r, c.cuerpo); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s: código %d, quiero 503", c.m, c.r, rec.Code)
		}
	}
}

func TestRAGGetVistaConBasesChatsYFuentes(t *testing.T) {
	n := &notasDoble{
		ajustes: AjustesNotas{Activo: true, TopK: 4, ClaveEmbeddings: "c1", ModeloEmbeddings: "m"},
		bases:   []BaseNotas{{ID: "personal", Nombre: "Personal"}, {ID: "futbol", Nombre: "Fútbol"}},
		chats:   []ChatBase{{Chat: "549@s.whatsapp.net", Base: "futbol", Nombre: "Grupo"}},
		fuentes: []FuenteNotas{{ID: "f1", Nombre: "a.txt", Tipo: "txt", Base: "futbol", Creado: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Fragmentos: 3, Bytes: 9}},
	}
	v := decodificar(t, peticion(t, servidorRAG(t, n, ""), http.MethodGet, "/rag", ""))
	if v["activo"] != true || v["top_k"] != float64(4) || v["clave_embeddings"] != "c1" {
		t.Fatalf("ajustes: %v", v)
	}
	bases := v["bases"].([]any)
	if len(bases) != 2 || bases[1].(map[string]any)["fuentes"] != float64(1) {
		t.Fatalf("bases: %v", bases)
	}
	chats := v["chats"].([]any)
	if len(chats) != 1 || chats[0].(map[string]any)["base"] != "futbol" {
		t.Fatalf("chats: %v", chats)
	}
	if len(v["fuentes"].([]any)) != 1 {
		t.Fatalf("fuentes: %v", v["fuentes"])
	}
}

func TestRAGPutAjustesValida(t *testing.T) {
	n := &notasDoble{}
	h := servidorRAG(t, n, "")
	if rec := peticion(t, h, http.MethodPut, "/rag", `{"activo":true,"top_k":0}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("top_k 0: %d", rec.Code)
	}
	rec := peticion(t, h, http.MethodPut, "/rag", `{"activo":true,"top_k":3,"clave_embeddings":" c2 ","modelo_embeddings":"m2"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT: %d %s", rec.Code, rec.Body.String())
	}
	if n.ajustes != (AjustesNotas{Activo: true, TopK: 3, ClaveEmbeddings: "c2", ModeloEmbeddings: "m2"}) {
		t.Fatalf("ajustes guardados: %+v", n.ajustes)
	}
}

func TestRAGBasesYAsignacion(t *testing.T) {
	n := &notasDoble{}
	h := servidorRAG(t, n, "")
	if rec := peticion(t, h, http.MethodPost, "/rag/bases", `{"nombre":" Fútbol "}`); rec.Code != http.StatusOK {
		t.Fatalf("crear base: %d", rec.Code)
	}
	if n.bases[0].Nombre != "Fútbol" {
		t.Fatalf("nombre sin espacios: %q", n.bases[0].Nombre)
	}
	peticion(t, h, http.MethodPut, "/rag/bases/b1", `{"nombre":"Negocio"}`)
	peticion(t, h, http.MethodDelete, "/rag/bases/b1", "")
	peticion(t, h, http.MethodPut, "/rag/chat", `{"chat":"549@s.whatsapp.net","base":"b1","nombre":"Grupo"}`)
	if rec := peticion(t, h, http.MethodPut, "/rag/chat", `{"base":"b1"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("sin chat: %d", rec.Code)
	}
	want := []string{"renombrar b1 Negocio", "borrar b1", "asignar 549@s.whatsapp.net|b1|Grupo"}
	if fmt.Sprint(n.llamadas) != fmt.Sprint(want) {
		t.Fatalf("llamadas = %v, quiero %v", n.llamadas, want)
	}
}

func TestRAGSubidaVariosArchivosYTope(t *testing.T) {
	n := &notasDoble{errImportar: "Ese PDF no tiene texto (parece escaneado)."}
	h := servidorRAG(t, n, "")
	rec := subidaRAG(t, h, "futbol", map[string]string{"uno.txt": "hola mundo", "malo.pdf": "x"})
	if rec.Code != http.StatusOK {
		t.Fatalf("subida mixta: %d %s", rec.Code, rec.Body.String())
	}
	v := decodificar(t, rec)
	if len(v["importadas"].([]any)) != 1 || len(v["errores"].([]any)) != 1 {
		t.Fatalf("respuesta: %v", v)
	}
	if n.fuentes[0].Base != "futbol" {
		t.Fatalf("base de la fuente: %q", n.fuentes[0].Base)
	}
	// Si ninguno entra: 400.
	if rec := subidaRAG(t, h, "", map[string]string{"malo.pdf": "x"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("ninguno importado: %d", rec.Code)
	}
	// Sin archivos: 400.
	if rec := subidaRAG(t, h, "", map[string]string{}); rec.Code != http.StatusBadRequest {
		t.Fatalf("sin archivos: %d", rec.Code)
	}
}

func TestRAGSubidaArchivoMayorA10MB(t *testing.T) {
	n := &notasDoble{}
	h := servidorRAG(t, n, "")
	grande := strings.Repeat("a", maxArchivoRAG+1)
	rec := subidaRAG(t, h, "", map[string]string{"grande.txt": grande, "chico.txt": "ok"})
	v := decodificar(t, rec)
	errores := v["errores"].([]any)
	if rec.Code != http.StatusOK || len(errores) != 1 || len(v["importadas"].([]any)) != 1 {
		t.Fatalf("archivo grande: %d %v", rec.Code, v)
	}
}

func TestRAGNotaYBorrarFuente(t *testing.T) {
	n := &notasDoble{}
	h := servidorRAG(t, n, "")
	if rec := peticion(t, h, http.MethodPost, "/rag/nota", `{"texto":"  comprar pan  ","base":"personal"}`); rec.Code != http.StatusOK {
		t.Fatalf("nota: %d", rec.Code)
	}
	if rec := peticion(t, h, http.MethodPost, "/rag/nota", `{"texto":"   "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("nota vacía: %d", rec.Code)
	}
	peticion(t, h, http.MethodDelete, "/rag/fuentes/f1", "")
	if fmt.Sprint(n.llamadas) != "[nota personal|comprar pan borrar fuente f1]" {
		t.Fatalf("llamadas = %v", n.llamadas)
	}
}

func TestRAGProbarUsaLaIASinWhatsApp(t *testing.T) {
	var recibido string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := new(bytes.Buffer)
		buf.ReadFrom(r.Body)
		recibido = buf.String()
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": "Juega el sábado."}}}})
	}))
	defer srv.Close()
	n := &notasDoble{hallazgos: []HallazgoNotas{{FuenteID: "f1", Fuente: "partidos.txt", Texto: "Juega el sábado", Puntaje: 1.5}}}
	h := servidorRAG(t, n, srv.URL)
	rec := peticion(t, h, http.MethodPost, "/rag/probar", `{"pregunta":"cuándo juega","base":"futbol"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("probar: %d %s", rec.Code, rec.Body.String())
	}
	v := decodificar(t, rec)
	if v["respuesta"] != "Juega el sábado." || len(v["hallazgos"].([]any)) != 1 {
		t.Fatalf("respuesta: %v", v)
	}
	if !strings.Contains(recibido, "NOTAS PERSONALES") || !strings.Contains(recibido, "Juega el sábado") {
		t.Fatalf("la IA no recibió las notas: %s", recibido)
	}
	if n.llamadas[0] != "buscar futbol|cuándo juega" {
		t.Fatalf("buscar: %v", n.llamadas)
	}
}

func TestRAGProbarPreguntaVacia(t *testing.T) {
	h := servidorRAG(t, &notasDoble{}, "")
	if rec := peticion(t, h, http.MethodPost, "/rag/probar", `{"pregunta":"  "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("pregunta vacía: %d", rec.Code)
	}
}
