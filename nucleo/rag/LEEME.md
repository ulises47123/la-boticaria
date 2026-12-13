# Paquete rag (Mis notas)

«Mis notas» de La boticaria: las notas y archivos que la IA puede leer para responder. Cada fuente tiene un
formato (de qué archivo vino: txt, md, csv, json, pdf, docx o nota) y un tipo, que dice quién la puede usar:

- `personal` (por defecto): solo cuando el dueño pregunta en su chat «Yo».
- `publica`: en cualquier chat, para cualquiera.

El filtro por tipo lo hace el código (`Base.Contexto` recibe `personal bool`), no el prompt. Go puro (sin cgo):
`modernc.org/sqlite`, `github.com/kljensen/snowball` (MIT) y `github.com/ledongthuc/pdf` (BSD-3).

## Dónde se guarda

`carpeta` es `<datos>/rag/`:

- `rag.json`: `activo` (por defecto true), `clave_embeddings` y `modelo_embeddings` (sin interfaz; si no hay
  clave, la búsqueda usa solo texto y fechas). No guarda claves de IA: solo el id.
- `rag.db`: SQLite con `fuentes(id, nombre, formato, alcance, creado, bytes)`, `fragmentos(id, fuente_id, orden,
  texto, fechas)` y `vectores(fragmento_id, modelo, v)`. Se crea en el primer uso.
- `textos/<id>.txt`: el texto extraído de cada fuente (para el respaldo, para reindexar y para mandar el texto
  completo a la IA cuando es chico).

Versiones anteriores tenían bases y `rag.db` con `base_id` y `tipo` (= formato). Al abrir, si existe `rag.db`, se
migra: las fuentes conservan su id (y su texto), quedan como `personal`, y las bases y las asignaciones por chat
de `rag.json` se ignoran (al guardar, el archivo ya no las escribe).

## API

```go
func Abrir(carpeta string, emb Embedder) (*Base, error)   // migra rag.db si existe; emb puede ser nil
func (b *Base) Cerrar() error

func (b *Base) Config() Config
func (b *Base) Ajustar(c Config) error                    // Activo, ClaveEmbeddings, ModeloEmbeddings

func (b *Base) Fuentes() []Fuente                         // todas, en orden de creación
func (b *Base) Importar(tipo, nombre string, datos []byte) (Fuente, error) // tipo: personal o publica
func (b *Base) AgregarNota(tipo, texto string) (Fuente, error)  // notas personales o públicas, se acumulan
func (b *Base) CambiarTipo(fuenteID, tipo string) error
func (b *Base) Borrar(fuenteID string) error
func (b *Base) Caracteres() int                           // total de caracteres de todas las fuentes

func (b *Base) Contexto(ctx context.Context, personal bool, pregunta string, ahora time.Time) ([]Hallazgo, error)
func (b *Base) Exportar(w io.Writer) error
func (b *Base) ImportarRespaldo(archivos map[string][]byte) error
```

`tipo` vacío cuenta como `personal`. Otro valor es un error.

## Contexto (qué recibe la IA)

Sea N el total de caracteres de las fuentes que aplican (personales solo si `personal`; públicas siempre):

- N ≤ 6.000: se mandan todas, completas. Sin búsqueda.
- 6.000 < N ≤ 20.000: BM25 con las 3 más relevantes, tope 2.400 caracteres.
- N > 20.000: 4 más relevantes, tope 3.000.
- Sin hallazgos (con N > 6.000): los títulos (máximo 500) y la nota más reciente cortada a 1.000.
- Sin fuentes que apliquen: vacío (la IA responde como siempre, sin bloque de notas).

Las notas se mandan separadas por línea (sin el delimitador interno). El paquete `ia` arma el bloque y la regla.

## Búsqueda

1. Tokens: minúsculas, sin tildes (conservar ñ), raíz española con snowball, sin stopwords ni palabras de menos de
   2 letras.
2. BM25 (k1 = 1.4, b = 0.75) sobre todos los fragmentos; luego se descartan los de fuentes que no aplican.
3. Fechas: `leerVentana` (hoy, mañana, el viernes, 14/2, el 25, etc.) suma una lista al ranking.
4. Embeddings (solo si hay clave): coseno contra la pregunta, calculados solo para fragmentos que aplican.
5. Fusión RRF (k = 60) de las listas disponibles. Umbral: BM25 con una palabra en común o ≥ 1.0, o una fecha, o
   coseno ≥ 0.3.

## Reglas

- Abrir sin `rag.db` no toca la base de datos. Con `rag.db`, la migra al abrir.
- Si `rag.json` tiene un error, `Abrir` devuelve la Base con la configuración por defecto y el error, y no se
  escribe la configuración hasta corregir el archivo.
- Topes: 10 MB por archivo, 200 fuentes, 20.000 fragmentos, 5.000 caracteres por nota.
- Formatos: TXT, MD, CSV y JSON como texto (UTF-8, o latin-1 si no lo es); DOCX con `archivo/zip` y `encoding/xml`;
  PDF con `ledongthuc/pdf` (si no tiene texto: «Ese PDF no tiene texto (parece escaneado).»).
- Fragmentos: por párrafos de 120 a 200 palabras; párrafos largos en bloques de 160 con 30 de solapamiento; los
  renglones que empiezan con una fecha son fragmento propio con el título de su sección delante.

## Respaldo

`Exportar` escribe `rag.json`, `fuentes.json` (versión 2: cada fuente con `formato` y `tipo`) y
`textos/<id>.txt`. `ImportarRespaldo` acepta la versión 2 y la 1 (con bases: todo queda como personal). Valida
todo antes de tocar nada, reemplaza las fuentes y reindexa.
