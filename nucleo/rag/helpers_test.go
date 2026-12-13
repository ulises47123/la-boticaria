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

// abrirTest abre "Mis notas" nuevo en una carpeta temporal.
func abrirTest(t *testing.T, emb Embedder) *Base {
	t.Helper()
	b, err := Abrir(filepath.Join(t.TempDir(), "rag"), emb)
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

// llenar agrega n notas de ese tipo, sin relación con las preguntas de los tests.
func llenar(t *testing.T, b *Base, tipo string, n int) {
	t.Helper()
	temas := []string{"jardín con geranios", "bicicleta de carrera", "receta de lentejas", "tren a Tucumán",
		"libro de cuentos chinos", "planta de albahaca", "cuaderno de dibujo", "concierto de jazz"}
	for i := 0; i < n; i++ {
		if _, err := b.AgregarNota(tipo, fmt.Sprintf("Apunte %d: %s.", i, temas[i%len(temas)])); err != nil {
			t.Fatalf("AgregarNota de relleno: %v", err)
		}
	}
}

// grande importa un TXT de ese tipo con unos caracteres de relleno (sin palabras de las preguntas de los tests).
func grande(t *testing.T, b *Base, tipo, nombre string, caracteres int) {
	t.Helper()
	const frase = "Esto es relleno sin relación con nada que se pregunte aquí. "
	var sb strings.Builder
	for sb.Len() < caracteres {
		sb.WriteString(frase)
	}
	if _, err := b.Importar(tipo, nombre, []byte(sb.String())); err != nil {
		t.Fatalf("Importar de relleno: %v", err)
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
	textos    []string // los pasajes que se mandaron a embeber
}

// enviados devuelve los pasajes que se mandaron a embeber.
func (e *embFalso) enviados() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.textos...)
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
			e.textos = append(e.textos, s)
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
