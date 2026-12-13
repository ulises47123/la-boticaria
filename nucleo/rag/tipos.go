package rag

import (
	"context"
	"time"
)

const (
	// AlcancePersonal es la fuente que solo se usa cuando el dueño pregunta en su chat «Yo». Es el tipo por defecto.
	AlcancePersonal = "personal"
	// AlcancePublica es la fuente que se usa en cualquier chat, para cualquiera que pregunte.
	AlcancePublica = "publica"

	// NombreNotas es el nombre de la fuente donde se acumulan las notas personales de WhatsApp.
	NombreNotas = "Notas de WhatsApp"
	// NombreNotasPublicas es el nombre de la fuente donde se acumulan las notas públicas de WhatsApp.
	NombreNotasPublicas = "Notas de WhatsApp (públicas)"
	// formatoNota es el formato de las fuentes creadas con AgregarNota.
	formatoNota = "nota"

	// MaxBytes es el tamaño máximo de un archivo importado.
	MaxBytes = 10 << 20
	// MaxFuentes es la cantidad máxima de fuentes.
	MaxFuentes = 200
	// MaxFragmentos es la cantidad máxima de fragmentos.
	MaxFragmentos = 20000
	// MaxNotaRunes es el largo máximo de una nota.
	MaxNotaRunes = 5000
	// LimiteAviso es el total de caracteres a partir del cual el panel avisa que la IA solo ve partes.
	LimiteAviso = 40000

	// versionEsquema es la versión del esquema de rag.db (1 tenía bases; 2 tiene formato y alcance).
	versionEsquema = 2

	// Tamaños de Contexto, en caracteres (contrato Mis notas simple).
	limiteTodo   = 6000
	limiteMedio  = 20000
	topMedio     = 3
	topGrande    = 4
	topeMedio    = 2400
	topeGrande   = 3000
	topeTitulos  = 500
	topeReciente = 1000
	// NombreTitulos es el nombre con que se pasan a la IA los títulos de las fuentes, cuando la búsqueda no encuentra nada.
	NombreTitulos = "Títulos de tus notas"

	umbralBM25             = 1.0
	umbralCoseno           = 0.3
	rrfK                   = 60
	listaMaxima            = 20
	loteEmbeddings         = 16
	modeloEmbeddingsNvidia = "nvidia/llama-3.2-nv-embedqa-1b-v2"
)

// Config es la configuración de "Mis notas" (rag.json). Las claves de IA no se guardan acá: solo su id. Los
// campos de embeddings no tienen interfaz: si no hay clave, la búsqueda usa solo texto y fechas.
type Config struct {
	Activo           bool   `json:"activo"`
	ClaveEmbeddings  string `json:"clave_embeddings"`
	ModeloEmbeddings string `json:"modelo_embeddings"`
}

// Fuente es un documento o un grupo de notas. Formato dice de qué archivo vino (txt, md, pdf, nota…) y Tipo
// quién la puede usar: personal o publica.
type Fuente struct {
	ID         string
	Nombre     string
	Formato    string
	Tipo       string
	Creado     time.Time
	Fragmentos int
	Bytes      int64
}

// Hallazgo es un fragmento (o un texto completo, si son pocas notas) que se le pasa a la IA. Tipo es el tipo de
// la fuente (personal o publica).
type Hallazgo struct {
	FuenteID string
	Fuente   string
	Tipo     string
	Texto    string
	Puntaje  float64
}

// Embedder calcula los embeddings de un lote de textos. consulta es true para la pregunta y false para los
// fragmentos. Lo implementa el paquete ia; rag no hace llamadas HTTP.
type Embedder interface {
	Embeddings(ctx context.Context, claveID, modelo string, textos []string, consulta bool) ([][]float32, error)
}

// configPorDefecto es "Mis notas" encendido, sin embeddings.
func configPorDefecto() Config {
	return Config{Activo: true}
}
