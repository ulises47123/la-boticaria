// Parte "rag" del respaldo: "Mis notas" (todas las bases, sus fuentes y los textos extraídos). El paquete
// rag hace el trabajo de escribir y leer; acá solo se mueven los archivos dentro del zip (bajo rag/).
package respaldo

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// RAG es lo que el respaldo necesita de "Mis notas" (lo cumple el puente de main.go sobre rag.Base).
// Exportar escribe un zip con rag.json, fuentes.json y textos/<id>.txt. ImportarRespaldo recibe esos mismos
// nombres (sin el prefijo rag/), revisa y reemplaza todas las bases, y reindexa; si algo no sirve, no cambia
// nada y devuelve el error.
type RAG interface {
	Exportar(w io.Writer) error
	ImportarRespaldo(archivos map[string][]byte) error
}

// prefijoRAG es la carpeta del zip de respaldo que tiene los archivos de "Mis notas".
const prefijoRAG = "rag/"

// Nombres de los archivos de la parte rag (dentro de rag/).
const (
	archivoRAGConfig  = "rag.json"
	archivoRAGFuentes = "fuentes.json"
)

// exportarRAG saca los archivos del RAG (nombres sin prefijo) del zip que escribe RAG.Exportar.
func (s *Servicio) exportarRAG() (map[string][]byte, error) {
	var buf bytes.Buffer
	if err := s.rag.Exportar(&buf); err != nil {
		return nil, fmt.Errorf("mis notas: %w", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		return nil, fmt.Errorf("mis notas: %w", err)
	}
	out := map[string][]byte{}
	for _, e := range zr.File {
		rc, err := e.Open()
		if err != nil {
			return nil, fmt.Errorf("mis notas: %w", err)
		}
		datos, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("mis notas: %w", err)
		}
		out[e.Name] = datos
	}
	return out, nil
}

// leerRAGDelRespaldo junta los archivos de rag/ del respaldo ya extraído (nombres sin prefijo).
func leerRAGDelRespaldo(l *respaldoLeido) (map[string][]byte, error) {
	raiz := filepath.Join(l.dir, "rag")
	out := map[string][]byte{}
	err := filepath.WalkDir(raiz, func(ruta string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(raiz, ruta)
		if err != nil {
			return err
		}
		datos, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = datos
		return nil
	})
	if err != nil {
		return nil, pedido("No pude leer «Mis notas» del respaldo.")
	}
	return out, nil
}

// revisarRAG revisa lo que se puede revisar sin tocar nada (JSON bien formado, nombres de la lista cerrada)
// y cuenta las fuentes de fuentes.json ({"version": n, "fuentes": [...]}).
func revisarRAG(archivos map[string][]byte) (fuentes int, err error) {
	cfg, ok := archivos[archivoRAGConfig]
	if !ok || !json.Valid(cfg) {
		return 0, pedido("«Mis notas» del respaldo no tiene una configuración válida.")
	}
	fs, ok := archivos[archivoRAGFuentes]
	if !ok {
		return 0, pedido("A «Mis notas» del respaldo le falta la lista de fuentes.")
	}
	var lista struct {
		Fuentes []json.RawMessage `json:"fuentes"`
	}
	if err := json.Unmarshal(fs, &lista); err != nil {
		return 0, pedido("La lista de fuentes de «Mis notas» no se entiende (%v).", err)
	}
	for nombre := range archivos {
		if nombre != archivoRAGConfig && nombre != archivoRAGFuentes && !strings.HasPrefix(nombre, "textos/") {
			return 0, pedido("«Mis notas» trae un archivo que no corresponde («%s»).", nombre)
		}
	}
	return len(lista.Fuentes), nil
}
