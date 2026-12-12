package rag

import (
	"context"
	"time"
)

const (
	// BasePersonal es la base que existe siempre y no se puede borrar.
	BasePersonal = "personal"
	// NombreBasePersonal es el nombre con que se muestra la base personal.
	NombreBasePersonal = "Personal"
	// NombreNotas es el nombre de la fuente donde se acumulan las notas de WhatsApp de cada base.
	NombreNotas = "Notas de WhatsApp"
	// TipoNota es el tipo de las fuentes creadas con AgregarNota.
	TipoNota = "nota"

	// MaxBytes es el tamaño máximo de un archivo importado.
	MaxBytes = 10 << 20
	// MaxFuentes es la cantidad máxima de fuentes entre todas las bases.
	MaxFuentes = 200
	// MaxFragmentos es la cantidad máxima de fragmentos entre todas las bases.
	MaxFragmentos = 20000
	// MaxBases es la cantidad máxima de bases, contando la personal.
	MaxBases = 20
	// MaxNotaRunes es el largo máximo de una nota.
	MaxNotaRunes = 5000

	topKPorDefecto         = 4
	topKMaximo             = 20
	modeloEmbeddingsNvidia = "nvidia/llama-3.2-nv-embedqa-1b-v2"
	umbralBM25             = 1.0
	umbralCoseno           = 0.3
	rrfK                   = 60
	listaMaxima            = 20
	loteEmbeddings         = 16
	maxNombreBase          = 40
	maxNombreChat          = 80
)

// BaseInfo es una base de notas: una colección de fuentes con nombre.
type BaseInfo struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// BaseChat dice qué base usa un chat. Nombre es el nombre del chat, recordado para mostrarlo en el panel.
type BaseChat struct {
	Base   string `json:"base"`
	Nombre string `json:"nombre"`
}

// Config es la configuración del RAG (rag.json). Las claves de IA no se guardan acá: solo su id.
type Config struct {
	Activo           bool                `json:"activo"`
	TopK             int                 `json:"top_k"`
	ClaveEmbeddings  string              `json:"clave_embeddings"`
	ModeloEmbeddings string              `json:"modelo_embeddings"`
	Bases            []BaseInfo          `json:"bases"`
	BasePorChat      map[string]BaseChat `json:"base_por_chat"`
}

// Fuente es un documento o nota guardado en una base.
type Fuente struct {
	ID         string
	Base       string
	Nombre     string
	Tipo       string
	Creado     time.Time
	Fragmentos int
	Bytes      int64
}

// Hallazgo es un fragmento encontrado por Buscar.
type Hallazgo struct {
	FuenteID string
	Fuente   string
	Texto    string
	Puntaje  float64
}

// Embedder calcula los embeddings de un lote de textos. consulta es true para la pregunta y false para los
// fragmentos. Lo implementa el paquete ia; rag no hace llamadas HTTP.
type Embedder interface {
	Embeddings(ctx context.Context, claveID, modelo string, textos []string, consulta bool) ([][]float32, error)
}

// configPorDefecto es el RAG apagado, con la base personal.
func configPorDefecto() Config {
	return Config{
		TopK:        topKPorDefecto,
		Bases:       []BaseInfo{{ID: BasePersonal, Nombre: NombreBasePersonal}},
		BasePorChat: map[string]BaseChat{},
	}
}
