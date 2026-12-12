package rag

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// ahoraFijo es miércoles 18/11/2026 a las 10:00, en la zona de Jujuy (UTC-3).
var ahoraFijo = time.Date(2026, 11, 18, 10, 0, 0, 0, time.FixedZone("ART", -3*3600))

// abrirTest abre un RAG nuevo en una carpeta temporal.
func abrirTest(t *testing.T, emb Embedder) *Base {
	t.Helper()
	b, err := Abrir(filepath.Join(t.TempDir(), "rag"), emb)
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

// rellenos agrega n notas sin relación con las preguntas de los tests, para que el BM25 tenga un corpus
// razonable (con muy pocos fragmentos la idf baja y el umbral no deja pasar nada).
func rellenos(t *testing.T, b *Base, baseID string, n int) {
	t.Helper()
	temas := []string{"jardín con geranios", "bicicleta de carrera", "receta de lentejas", "tren a Tucumán",
		"libro de cuentos chinos", "planta de albahaca", "cuaderno de dibujo", "concierto de jazz"}
	for i := 0; i < n; i++ {
		if _, err := b.AgregarNota(baseID, fmt.Sprintf("Apunte %d: %s.", i, temas[i%len(temas)])); err != nil {
			t.Fatalf("AgregarNota de relleno: %v", err)
		}
	}
}

// textoDeFuente lee el texto extraído que quedó guardado de una fuente.
func textoDeFuente(t *testing.T, b *Base, fuenteID string) string {
	t.Helper()
	datos, err := os.ReadFile(b.rutaTexto(mustID(fuenteID)))
	if err != nil {
		t.Fatalf("leer el texto de la fuente %s: %v", fuenteID, err)
	}
	return string(datos)
}

// embFalso es un Embedder de prueba: vector [1,0,0] si el texto habla de plata, [0,1,0] si no. Cuenta las
// llamadas y puede fallar a propósito.
type embFalso struct {
	mu        sync.Mutex
	pasajes   int
	consultas int
	falla     bool
	modelos   []string
}

func (e *embFalso) Embeddings(ctx context.Context, claveID, modelo string, textos []string, consulta bool) ([][]float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.modelos = append(e.modelos, modelo)
	if e.falla {
		return nil, errors.New("HTTP 503 con el texto de la consulta")
	}
	out := make([][]float32, len(textos))
	for i, s := range textos {
		if consulta {
			e.consultas++
		} else {
			e.pasajes++
		}
		if strings.Contains(strings.ToLower(s), "plata") || strings.Contains(strings.ToLower(s), "dinero") {
			out[i] = []float32{1, 0, 0}
		} else {
			out[i] = []float32{0, 1, 0}
		}
	}
	return out, nil
}

func (e *embFalso) contadores() (int, int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.pasajes, e.consultas
}
