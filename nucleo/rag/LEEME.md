# Paquete rag (Mis notas)

RAG personal de La boticaria: varias bases de notas, cada una con sus fuentes. Un chat usa como mucho una base.
Go puro (sin cgo): `modernc.org/sqlite`, `github.com/kljensen/snowball` (MIT) y `github.com/ledongthuc/pdf`
(BSD-3). Solo usa `rag/`; el cliente HTTP de los embeddings vive en `ia/`.

## Dónde se guarda

`carpeta` es `<datos>/rag/`:

- `rag.json`: configuración (interruptor, TopK, clave y modelo de embeddings, bases y asignaciones por chat).
  No guarda claves de IA: solo el id de la clave.
- `rag.db`: SQLite con `fuentes(id, base_id, nombre, tipo, creado, bytes)`, `fragmentos(id, fuente_id, orden,
  texto, fechas)` y `vectores(fragmento_id, modelo, v)`. Se crea en el primer uso.
- `textos/<id>.txt`: el texto extraído de cada fuente (para el respaldo y para reindexar).

## API

```go
func Abrir(carpeta string, emb Embedder) (*Base, error)   // emb puede ser nil
func (b *Base) Cerrar() error                              // cierra rag.db; la Base sigue sirviendo

func (b *Base) Config() Config
func (b *Base) Ajustar(c Config) error                    // Activo, TopK, ClaveEmbeddings, ModeloEmbeddings

func (b *Base) CrearBase(nombre string) (BaseInfo, error)
func (b *Base) RenombrarBase(id, nombre string) error
func (b *Base) BorrarBase(id string) error                // no se puede borrar "personal"; borra sus fuentes y asignaciones
func (b *Base) AsignarBase(chatID, baseID, nombreChat string) error // baseID "" quita la asignación
func (b *Base) BaseDeChat(chatID string, esChatPropio bool) (string, bool)

func (b *Base) Importar(baseID, nombre string, datos []byte) (Fuente, error)
func (b *Base) AgregarNota(baseID, texto string) (Fuente, error)
func (b *Base) Fuentes(baseID string) []Fuente            // "" = todas las bases
func (b *Base) Borrar(fuenteID string) error
func (b *Base) Buscar(ctx context.Context, baseID, pregunta string, ahora time.Time) ([]Hallazgo, error)

func (b *Base) Exportar(w io.Writer) error
func (b *Base) ImportarRespaldo(archivos map[string][]byte) error

type Embedder interface {
    Embeddings(ctx context.Context, claveID, modelo string, textos []string, consulta bool) ([][]float32, error)
}
```

`baseID` "" significa la base personal en `Importar`, `AgregarNota` y `Buscar`. Los tipos `BaseInfo`,
`BaseChat`, `Config`, `Fuente` (con `Base`) y `Hallazgo` están en `tipos.go`.

## Reglas

- Abrir no toca la base de datos ni indexa nada. La base se abre en el primer uso, y el índice BM25 de cada base
  se arma en su primera búsqueda y se rehace cuando cambian sus fuentes. Con el RAG apagado, el llamador no
  debe llamar a Buscar.
- Si `rag.json` tiene un error, `Abrir` devuelve la Base con la configuración por defecto y el error, y no se
  escribe la configuración hasta corregir el archivo.
- Topes: 10 MB por archivo, 200 fuentes entre todas las bases, 20.000 fragmentos, 20 bases (con personal),
  5.000 caracteres por nota, TopK entre 1 y 20.
- Formatos: TXT, MD, CSV y JSON como texto (UTF-8, o latin-1 si no es UTF-8 válido); DOCX leyendo
  `word/document.xml`; PDF con su capa de texto (un PDF escaneado da error).
- Las notas de una base van a una sola fuente «Notas de WhatsApp». Cada nota se guarda separada por un
  delimitador de registro (`\u001e`), así al reimportar se trocea igual que al agregarla.

## Troceo y fechas

- Párrafos de 120 a 200 palabras; un párrafo más largo se parte en bloques de 160 con 30 de solapamiento.
- Un renglón que empieza con fecha (`14/02`, `14 de febrero`, `lunes 3`, `2027-02-14`) es un fragmento propio,
  con el último título (`# ...` o línea corta sin puntuación final) pegado delante.
- Las fechas de cada fragmento se guardan normalizadas: `MM-DD` y, si traía año, `AAAA-MM-DD`. «lunes 3»
  sin mes no tiene fecha normalizada.
- El lector de fechas de la pregunta (portado de `Consulta.kt`): hoy, mañana (y «a la mañana», que es la parte
  del día y no el día siguiente), pasado mañana, día de la semana («que viene» suma 7), finde, «14 de febrero»,
  «14/2», «el 25». Una fecha ya pasada apunta al próximo año.

## Búsqueda

1. Tokens: minúsculas, sin tildes (la ñ se conserva), sin stopwords ni palabras de menos de 2 letras, raíz
   española de snowball.
2. BM25 (k1 = 1.4, b = 0.75) sobre los fragmentos de la base pedida.
3. Fechas: los fragmentos con un día que cubre la pregunta forman una lista más.
4. Embeddings, solo si hay clave y modelo: la pregunta con `consulta = true`, los fragmentos con
   `consulta = false`, en lotes de 16, guardados por modelo y reutilizados. Coseno.
5. Fusión RRF (k = 60) y TopK.
6. Umbral: sin hallazgos si el mejor BM25 es menor que 1.0 y no hay fecha coincidente ni coseno de 0.3 o más.

Si el embedder falla, se registra con `log.Printf` sin contenido (solo el tipo de error) y la búsqueda sigue con
BM25 y fechas. El `Puntaje` de un hallazgo es la puntuación RRF: sirve para ordenar, no para comparar entre
consultas.

## Respaldo

`Exportar` escribe un zip con `rag.json` (configuración, bases y asignaciones), `fuentes.json` (versión 1: id,
base, nombre, tipo, creado, bytes) y `textos/<id>.txt` por fuente. `ImportarRespaldo` recibe el mapa de esos
archivos, valida todo antes de tocar nada, reemplaza las fuentes y la configuración en una sola operación y
reindexa las bases. Si algo falla, queda como estaba.
