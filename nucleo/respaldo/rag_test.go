package respaldo

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// ragDoble es un RAG de mentira: guarda sus archivos en memoria y los exporta como lo haría el paquete rag.
type ragDoble struct {
	archivos   map[string][]byte
	errImport  error
	importados int
}

func (r *ragDoble) Exportar(w io.Writer) error {
	zw := zip.NewWriter(w)
	for nombre, datos := range r.archivos {
		f, err := zw.Create(nombre)
		if err != nil {
			return err
		}
		f.Write(datos)
	}
	return zw.Close()
}

func (r *ragDoble) ImportarRespaldo(archivos map[string][]byte) error {
	r.importados++
	if r.errImport != nil {
		return r.errImport
	}
	r.archivos = archivos
	return nil
}

// archivosRAGDeEjemplo son dos fuentes: rag.json, fuentes.json y dos textos.
func archivosRAGDeEjemplo() map[string][]byte {
	return map[string][]byte{
		"rag.json":           []byte(`{"activo":true,"top_k":4}`),
		"fuentes.json":       []byte(`{"version":1,"fuentes":[{"id":"a1","nombre":"apuntes.txt","base":"personal"},{"id":"b2","nombre":"partidos.md","base":"futbol"}]}`),
		"textos/a1" + ".txt": []byte("El examen es el viernes 18."),
		"textos/b2" + ".txt": []byte("Juega el sábado."),
	}
}

// entornoRAG arma un origen con bot, IA y "Mis notas" (el doble) y lo exporta con rag=1.
func entornoRAG(t *testing.T, r *ragDoble) (*entorno, string) {
	t.Helper()
	e := nuevoEntorno(t)
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.0", Bot: e.bot, IA: e.ia, Ayuda: e.ayuda, Juegos: e.juegos, Propios: e.propios, RAG: r})
	var buf bytes.Buffer
	if err := e.svc.Exportar(&buf, false, false, true, false); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "respaldo.zip")
	if err := os.WriteFile(ruta, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return e, ruta
}

func TestExportarIncluyeMisNotasPorDefecto(t *testing.T) {
	r := &ragDoble{archivos: archivosRAGDeEjemplo()}
	e := nuevoEntorno(t)
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.0", Bot: e.bot, RAG: r})
	var buf bytes.Buffer
	if err := e.svc.Exportar(&buf, false, false, true, false); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var nombres []string
	for _, f := range zr.File {
		nombres = append(nombres, f.Name)
	}
	for _, esperado := range []string{"rag/rag.json", "rag/fuentes.json", "rag/textos/a1.txt"} {
		if !slices.Contains(nombres, esperado) {
			t.Errorf("falta %s en el zip: %v", esperado, nombres)
		}
	}
}

func TestExportarSinRAGNoTrae(t *testing.T) {
	r := &ragDoble{archivos: archivosRAGDeEjemplo()}
	e := nuevoEntorno(t)
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.0", Bot: e.bot, RAG: r})
	ruta := exportar(t, e.svc, false, false)
	an, err := e.svc.Analizar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range an.Partes {
		if p.ID == ParteRAG {
			t.Fatal("con conRAG=false no debe venir la parte rag")
		}
	}
}

func TestAnalizarMuestraCantidadDeFuentes(t *testing.T) {
	r := &ragDoble{archivos: archivosRAGDeEjemplo()}
	e, ruta := entornoRAG(t, r)
	an, err := e.svc.Analizar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var detalle string
	for _, p := range an.Partes {
		if p.ID == ParteRAG {
			detalle = p.Detalle
			if p.Nombre != "Mis notas" {
				t.Errorf("nombre = %q", p.Nombre)
			}
		}
	}
	if detalle != "2 fuentes" {
		t.Fatalf("detalle = %q; quiero \"2 fuentes\"", detalle)
	}
}

func TestIdaYVueltaMisNotas(t *testing.T) {
	origen := &ragDoble{archivos: archivosRAGDeEjemplo()}
	_, ruta := entornoRAG(t, origen)
	destino := &ragDoble{}
	d := nuevoEntorno(t)
	d.svc = Nuevo(Opciones{Carpeta: d.dir, Version: "1.3.0", Bot: d.bot, RAG: destino})
	aplicadas, err := d.svc.Importar(ruta, []string{"rag"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(aplicadas, []string{"rag"}) || destino.importados != 1 {
		t.Fatalf("aplicadas = %v, importados = %d", aplicadas, destino.importados)
	}
	if string(destino.archivos["textos/b2.txt"]) != "Juega el sábado." || len(destino.archivos) != 4 {
		t.Fatalf("archivos importados = %v", destino.archivos)
	}
}

func TestMisNotasRechazaArchivoExtra(t *testing.T) {
	ruta := zipManual(t, manifiesto(2, "rag"),
		entrada{"rag/rag.json", `{}`}, entrada{"rag/fuentes.json", `{"fuentes":[]}`}, entrada{"rag/otro.json", `{}`})
	e := nuevoEntorno(t)
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.0", Bot: e.bot, RAG: &ragDoble{}})
	if _, err := e.svc.Analizar(ruta); err == nil {
		t.Fatal("un archivo fuera de la lista cerrada debe rechazar el zip")
	}
}

func TestMisNotasSinFuentesDa400(t *testing.T) {
	ruta := zipManual(t, manifiesto(2, "rag"), entrada{"rag/rag.json", `{}`})
	e := nuevoEntorno(t)
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.0", Bot: e.bot, RAG: &ragDoble{}})
	_, err := e.svc.Analizar(ruta)
	if !errors.As(err, new(*Error)) || err.(*Error).Estado != http.StatusBadRequest {
		t.Fatalf("falta fuentes.json: %v", err)
	}
}

func TestMisNotasSinModuloDa409(t *testing.T) {
	r := &ragDoble{archivos: archivosRAGDeEjemplo()}
	_, ruta := entornoRAG(t, r)
	e := nuevoEntorno(t) // sin RAG en este celular
	_, err := e.svc.Importar(ruta, []string{"rag"})
	if !errors.As(err, new(*Error)) || err.(*Error).Estado != http.StatusConflict {
		t.Fatalf("sin RAG: %v", err)
	}
}

func TestFallaEnMisNotasDeshaceElBot(t *testing.T) {
	origen := &ragDoble{archivos: archivosRAGDeEjemplo()}
	e, ruta := entornoRAG(t, origen)
	antes := estado(t, e)
	destino := &ragDoble{errImport: errors.New("índice roto")}
	d := nuevoEntorno(t)
	d.svc = Nuevo(Opciones{Carpeta: d.dir, Version: "1.3.0", Bot: d.bot, IA: d.ia, Ayuda: d.ayuda, Juegos: d.juegos, Propios: d.propios, RAG: destino})
	_, err := d.svc.Importar(ruta, []string{"bot", "rag"})
	if err == nil {
		t.Fatal("debía fallar")
	}
	if !errors.As(err, new(*Error)) || err.(*Error).Estado != http.StatusInternalServerError {
		t.Fatalf("error = %v; quiero 500", err)
	}
	if got := estado(t, d); got["bot"] != antes["bot"] {
		t.Error("el bot debía quedar como estaba tras la falla de Mis notas")
	}
}
