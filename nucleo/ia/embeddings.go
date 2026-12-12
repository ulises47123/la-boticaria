// Embeddings para el RAG: vectores de textos con una clave existente. Solo NVIDIA, OpenRouter y
// "compatible" tienen embeddings; los demás proveedores devuelven un error claro.
package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
)

// errSinEmbeddings se devuelve para proveedores que no ofrecen embeddings.
var errSinEmbeddings = errors.New("Ese proveedor no tiene embeddings: usá una clave de NVIDIA, OpenRouter o compatible.")

// Embeddings devuelve un vector por texto, en el mismo orden. consulta=true marca la pregunta (query) y
// false, los fragmentos (passage o document, según el proveedor). Nunca incluye la clave en el error.
func (m *Motor) Embeddings(ctx context.Context, claveID, modelo string, textos []string, consulta bool) ([][]float32, error) {
	if len(textos) == 0 {
		return nil, nil
	}
	if modelo == "" {
		return nil, errors.New("Falta el modelo de embeddings.")
	}
	cl, err := m.claveCopia(claveID)
	if err != nil {
		return nil, err
	}
	cuerpo := map[string]any{"model": modelo, "input": textos}
	switch cl.Proveedor {
	case "nvidia":
		cuerpo["encoding_format"] = "float"
		cuerpo["truncate"] = "END"
		cuerpo["input_type"] = tipoEntrada(consulta, "query", "passage")
	case "openrouter":
		cuerpo["input_type"] = tipoEntrada(consulta, "query", "document")
	case "compatible":
		// sin input_type: la mayoría de las APIs compatibles con OpenAI no lo conocen
	default:
		return nil, errSinEmbeddings
	}
	status, datos, cab, err := m.pedir(ctx, cl, http.MethodPost, "/embeddings", cuerpo)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, m.clasificar(status, datos, cab)
	}
	return decodificarEmbeddings(datos, len(textos))
}

// tipoEntrada elige el input_type según sea consulta o fragmento.
func tipoEntrada(consulta bool, de, otro string) string {
	if consulta {
		return de
	}
	return otro
}

// decodificarEmbeddings lee {"data":[{"index":i,"embedding":[...]}]} y lo devuelve en el orden de entrada.
func decodificarEmbeddings(datos []byte, n int) ([][]float32, error) {
	var r struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(datos, &r); err != nil {
		return nil, &fallo{motivo: "Respuesta ilegible del proveedor (embeddings)."}
	}
	if len(r.Data) != n {
		return nil, &fallo{motivo: fmt.Sprintf("El proveedor devolvió %d vectores de %d textos.", len(r.Data), n)}
	}
	sort.SliceStable(r.Data, func(i, j int) bool { return r.Data[i].Index < r.Data[j].Index })
	out := make([][]float32, n)
	for i, d := range r.Data {
		if len(d.Embedding) == 0 {
			return nil, &fallo{motivo: "El proveedor devolvió un vector vacío."}
		}
		out[i] = d.Embedding
	}
	return out, nil
}
