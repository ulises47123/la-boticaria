package rag

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite" // driver SQLite sin cgo, registrado como "sqlite"
)

const esquema = `
CREATE TABLE IF NOT EXISTS fuentes(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	base_id TEXT NOT NULL,
	nombre TEXT NOT NULL,
	tipo TEXT NOT NULL,
	creado INTEGER NOT NULL,
	bytes INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_fuentes_base ON fuentes(base_id);
CREATE TABLE IF NOT EXISTS fragmentos(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	fuente_id INTEGER NOT NULL,
	orden INTEGER NOT NULL,
	texto TEXT NOT NULL,
	fechas TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS ix_frag_fuente ON fragmentos(fuente_id);
CREATE TABLE IF NOT EXISTS vectores(
	fragmento_id INTEGER NOT NULL,
	modelo TEXT NOT NULL,
	v BLOB NOT NULL,
	PRIMARY KEY(fragmento_id, modelo));`

// Base es el RAG personal: varias bases de notas, cada una con sus fuentes, y la configuración en rag.json.
// Es seguro para uso concurrente. La base de datos se abre y se indexa recién cuando hace falta.
type Base struct {
	carpeta   string
	emb       Embedder
	mu        sync.Mutex
	cfg       Config
	roto      error                 // error al leer rag.json; mientras exista no se escribe la configuración
	db        *sql.DB               // se abre en el primer uso
	versiones map[string]int64      // cambia con cada escritura en una base; invalida su índice
	indices   map[string]*indiceRag // índice BM25 y vectores por base, creados al buscar
}

// fragmento es un trozo de una fuente, listo para buscar.
type fragmento struct {
	id     int64
	fuente int64
	texto  string
	fechas []string
}

// indiceRag es el índice de una base. Lo inmutable (fragmentos, BM25) no cambia tras crearse; los vectores
// se cargan y completan bajo Base.mu.
type indiceRag struct {
	base     string
	version  int64
	frags    []fragmento
	nombres  map[int64]string
	bm       *bm25
	vectores map[string]map[int64][]float32
}

// Abrir prepara el RAG en la carpeta (rag.json, rag.db y textos/). carpeta es <datos>/rag. No abre la base de
// datos ni indexa nada: eso pasa en el primer Importar, Buscar, etc. emb puede ser nil.
//
// Si rag.json tiene un error, devuelve la Base con la configuración por defecto (RAG apagado) junto con el
// error; en ese caso no se guarda ninguna configuración hasta corregir el archivo y reiniciar.
func Abrir(carpeta string, emb Embedder) (*Base, error) {
	b := &Base{
		carpeta:   carpeta,
		emb:       emb,
		cfg:       configPorDefecto(),
		versiones: map[string]int64{},
		indices:   map[string]*indiceRag{},
	}
	datos, err := os.ReadFile(b.rutaCfg())
	if errors.Is(err, fs.ErrNotExist) {
		return b, nil
	}
	if err != nil {
		b.roto = fmt.Errorf("No pude leer rag.json: %v", err)
		return b, b.roto
	}
	c := configPorDefecto()
	if err := json.Unmarshal(datos, &c); err != nil {
		b.roto = fmt.Errorf("rag.json tiene un error (%v). Corregilo a mano y reiniciá; hasta entonces no se guarda la configuración del RAG.", err)
		return b, b.roto
	}
	n, err := normalizarConfig(c)
	if err != nil {
		b.roto = fmt.Errorf("rag.json no es válido (%v). Corregilo a mano y reiniciá.", err)
		return b, b.roto
	}
	b.cfg = n
	return b, nil
}

func (b *Base) rutaCfg() string { return filepath.Join(b.carpeta, "rag.json") }
func (b *Base) rutaTexto(id int64) string {
	return filepath.Join(b.carpeta, "textos", strconv.FormatInt(id, 10)+".txt")
}

// conexion abre rag.db la primera vez (creando el esquema). Quien llama tiene el candado.
func (b *Base) conexion() (*sql.DB, error) {
	if b.db != nil {
		return b.db, nil
	}
	if err := os.MkdirAll(b.carpeta, 0o755); err != nil {
		return nil, fmt.Errorf("No pude crear la carpeta del RAG: %v", err)
	}
	ruta := filepath.Join(b.carpeta, "rag.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(ruta)+"?_pragma=foreign_keys(0)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("No pude abrir la base de notas: %v", err)
	}
	// Una sola conexión: las escrituras no se pisan y no hay «database is locked».
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(esquema); err != nil {
		db.Close()
		return nil, fmt.Errorf("No pude preparar la base de notas: %v", err)
	}
	b.db = db
	return db, nil
}

// Cerrar cierra la base de datos si estaba abierta. Después de Cerrar, la Base sigue sirviendo: vuelve a abrir
// rag.db la próxima vez que haga falta.
func (b *Base) Cerrar() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.db == nil {
		return nil
	}
	err := b.db.Close()
	b.db = nil
	return err
}

// Config devuelve una copia de la configuración actual, con las bases y las asignaciones por chat.
func (b *Base) Config() Config {
	b.mu.Lock()
	defer b.mu.Unlock()
	return clonarConfig(b.cfg)
}

// Ajustar cambia el interruptor, los resultados por pregunta y la clave/modelo de embeddings. Las bases y las
// asignaciones se cambian con sus propios métodos. Valida y guarda rag.json.
func (b *Base) Ajustar(c Config) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	nueva := clonarConfig(b.cfg)
	nueva.Activo = c.Activo
	nueva.TopK = c.TopK
	nueva.ClaveEmbeddings = c.ClaveEmbeddings
	nueva.ModeloEmbeddings = c.ModeloEmbeddings
	n, err := normalizarConfig(nueva)
	if err != nil {
		return err
	}
	return b.guardarConfig(n)
}

// CrearBase agrega una base vacía con ese nombre.
func (b *Base) CrearBase(nombre string) (BaseInfo, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.cfg.Bases) >= MaxBases {
		return BaseInfo{}, errors.New("Ya hay 20 bases, que es el máximo. Borrá alguna antes de crear otra.")
	}
	n, err := nombreBaseLibre(b.cfg, nombre, "")
	if err != nil {
		return BaseInfo{}, err
	}
	id, err := nuevoIDBase()
	if err != nil {
		return BaseInfo{}, err
	}
	bi := BaseInfo{ID: id, Nombre: n}
	nueva := clonarConfig(b.cfg)
	nueva.Bases = append(nueva.Bases, bi)
	if err := b.guardarConfig(nueva); err != nil {
		return BaseInfo{}, err
	}
	return bi, nil
}

// RenombrarBase cambia el nombre de una base.
func (b *Base) RenombrarBase(id, nombre string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := buscarBase(b.cfg, id); !ok {
		return errors.New("No encontré esa base.")
	}
	n, err := nombreBaseLibre(b.cfg, nombre, id)
	if err != nil {
		return err
	}
	nueva := clonarConfig(b.cfg)
	for i := range nueva.Bases {
		if nueva.Bases[i].ID == id {
			nueva.Bases[i].Nombre = n
		}
	}
	return b.guardarConfig(nueva)
}

// BorrarBase borra la base con todas sus fuentes y quita las asignaciones de chats a ella. La base personal
// no se puede borrar.
func (b *Base) BorrarBase(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if id == BasePersonal {
		return errors.New("La base Personal no se puede borrar.")
	}
	if _, ok := buscarBase(b.cfg, id); !ok {
		return errors.New("No encontré esa base.")
	}
	conn, err := b.conexion()
	if err != nil {
		return err
	}
	rutas, err := b.rutasDeBase(conn, id)
	if err != nil {
		return err
	}
	nueva := clonarConfig(b.cfg)
	bases := nueva.Bases[:0]
	for _, bi := range nueva.Bases {
		if bi.ID != id {
			bases = append(bases, bi)
		}
	}
	nueva.Bases = bases
	for chat, bc := range nueva.BasePorChat {
		if bc.Base == id {
			delete(nueva.BasePorChat, chat)
		}
	}
	return b.aplicar(func(tx *sql.Tx, _ *[]func()) error {
		if err := exec(tx, "DELETE FROM vectores WHERE fragmento_id IN (SELECT f.id FROM fragmentos f JOIN fuentes u ON u.id=f.fuente_id WHERE u.base_id=?)", id); err != nil {
			return err
		}
		if err := exec(tx, "DELETE FROM fragmentos WHERE fuente_id IN (SELECT id FROM fuentes WHERE base_id=?)", id); err != nil {
			return err
		}
		return exec(tx, "DELETE FROM fuentes WHERE base_id=?", id)
	}, &nueva, rutas, []string{id})
}

// AsignarBase pone una base a un chat. baseID "" quita la asignación. nombreChat es el nombre del chat para
// mostrarlo en el panel (si viene vacío se conserva el que había).
func (b *Base) AsignarBase(chatID, baseID, nombreChat string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	chatID = strings.TrimSpace(chatID)
	if chatID == "" {
		return errors.New("Falta el chat.")
	}
	nueva := clonarConfig(b.cfg)
	if baseID == "" {
		delete(nueva.BasePorChat, chatID)
		return b.guardarConfig(nueva)
	}
	if _, ok := buscarBase(b.cfg, baseID); !ok {
		return errors.New("No encontré esa base.")
	}
	nombre := strings.TrimSpace(nombreChat)
	if utf8.RuneCountInString(nombre) > maxNombreChat {
		nombre = string([]rune(nombre)[:maxNombreChat])
	}
	if nombre == "" {
		nombre = nueva.BasePorChat[chatID].Nombre
	}
	nueva.BasePorChat[chatID] = BaseChat{Base: baseID, Nombre: nombre}
	return b.guardarConfig(nueva)
}

// BaseDeChat devuelve la base asignada a un chat. Si el chat no tiene una y es el chat propio («Yo»), usa la
// personal. El segundo valor dice si hay base.
func (b *Base) BaseDeChat(chatID string, esChatPropio bool) (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if bc, ok := b.cfg.BasePorChat[chatID]; ok {
		if _, existe := buscarBase(b.cfg, bc.Base); existe {
			return bc.Base, true
		}
	}
	if esChatPropio {
		return BasePersonal, true
	}
	return "", false
}

// Fuentes devuelve las fuentes de una base (baseID "" = todas las bases), en orden de creación.
func (b *Base) Fuentes(baseID string) []Fuente {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := []Fuente{}
	conn, err := b.conexion()
	if err != nil {
		log.Printf("rag: no pude listar las fuentes: %v", err)
		return out
	}
	q := "SELECT f.id, f.base_id, f.nombre, f.tipo, f.creado, f.bytes, (SELECT COUNT(*) FROM fragmentos g WHERE g.fuente_id=f.id) FROM fuentes f"
	var args []any
	if baseID != "" {
		q += " WHERE f.base_id=?"
		args = append(args, baseID)
	}
	q += " ORDER BY f.id"
	rows, err := conn.Query(q, args...)
	if err != nil {
		log.Printf("rag: no pude listar las fuentes: %v", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id, creado, bytes int64
		var base, nombre, tipo string
		var frags int
		if err := rows.Scan(&id, &base, &nombre, &tipo, &creado, &bytes, &frags); err != nil {
			log.Printf("rag: no pude leer una fuente: %v", err)
			return out
		}
		out = append(out, Fuente{
			ID: strconv.FormatInt(id, 10), Base: base, Nombre: nombre, Tipo: tipo,
			Creado: time.UnixMilli(creado), Fragmentos: frags, Bytes: bytes,
		})
	}
	return out
}

// Borrar quita una fuente y sus fragmentos. Las búsquedas siguientes ya no la usan.
func (b *Base) Borrar(fuenteID string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	id, err := strconv.ParseInt(fuenteID, 10, 64)
	if err != nil {
		return errors.New("No encontré esa fuente.")
	}
	conn, err := b.conexion()
	if err != nil {
		return err
	}
	var base string
	if err := conn.QueryRow("SELECT base_id FROM fuentes WHERE id=?", id).Scan(&base); errors.Is(err, sql.ErrNoRows) {
		return errors.New("No encontré esa fuente.")
	} else if err != nil {
		return err
	}
	return b.aplicar(func(tx *sql.Tx, _ *[]func()) error {
		if err := exec(tx, "DELETE FROM vectores WHERE fragmento_id IN (SELECT id FROM fragmentos WHERE fuente_id=?)", id); err != nil {
			return err
		}
		if err := exec(tx, "DELETE FROM fragmentos WHERE fuente_id=?", id); err != nil {
			return err
		}
		return exec(tx, "DELETE FROM fuentes WHERE id=?", id)
	}, nil, []string{b.rutaTexto(id)}, []string{base})
}

// rutasDeBase devuelve los archivos de texto de las fuentes de una base.
func (b *Base) rutasDeBase(conn *sql.DB, baseID string) ([]string, error) {
	rows, err := conn.Query("SELECT id FROM fuentes WHERE base_id=?", baseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rutas []string
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		rutas = append(rutas, b.rutaTexto(id))
	}
	return rutas, rows.Err()
}

// indiceDe devuelve el índice de una base, reconstruyéndolo si cambió. Quien llama tiene el candado.
func (b *Base) indiceDe(baseID string) (*indiceRag, error) {
	if idx := b.indices[baseID]; idx != nil && idx.version == b.versiones[baseID] {
		return idx, nil
	}
	conn, err := b.conexion()
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(`SELECT f.id, f.fuente_id, f.texto, f.fechas, u.nombre
		FROM fragmentos f JOIN fuentes u ON u.id=f.fuente_id WHERE u.base_id=? ORDER BY f.id`, baseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	idx := &indiceRag{base: baseID, version: b.versiones[baseID], nombres: map[int64]string{},
		vectores: map[string]map[int64][]float32{}}
	var docs [][]string
	for rows.Next() {
		var f fragmento
		var fechas, nombre string
		if err := rows.Scan(&f.id, &f.fuente, &f.texto, &fechas, &nombre); err != nil {
			return nil, err
		}
		if fechas != "" {
			f.fechas = strings.Split(fechas, ",")
		}
		idx.frags = append(idx.frags, f)
		idx.nombres[f.fuente] = nombre
		docs = append(docs, tokens(f.texto))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	idx.bm = nuevoBM25(docs)
	b.indices[baseID] = idx
	return idx, nil
}

// guardarConfig escribe rag.json y aplica la configuración. Quien llama tiene el candado.
func (b *Base) guardarConfig(nueva Config) error {
	if b.roto != nil {
		return fmt.Errorf("No se guarda la configuración del RAG mientras rag.json tenga un error (%v).", b.roto)
	}
	datos, err := serializar(nueva)
	if err != nil {
		return err
	}
	if err := escribirAtomico(b.rutaCfg(), datos); err != nil {
		return err
	}
	b.cfg = nueva
	return nil
}

// aplicar hace cambios en la base de datos y, si nueva no es nil, la configuración, como una sola operación:
// si algo falla, no queda nada a medias. cambios puede agregar funciones a deshacer (archivos nuevos). Después
// de confirmar, borra borrarDespues y sube la versión de las bases afectadas. Quien llama tiene el candado.
func (b *Base) aplicar(cambios func(tx *sql.Tx, deshacer *[]func()) error, nueva *Config, borrarDespues, afectadas []string) error {
	if nueva != nil && b.roto != nil {
		return fmt.Errorf("No se guarda nada mientras rag.json tenga un error (%v).", b.roto)
	}
	conn, err := b.conexion()
	if err != nil {
		return err
	}
	var deshacer []func()
	deshacerTodo := func() {
		for i := len(deshacer) - 1; i >= 0; i-- {
			deshacer[i]()
		}
	}
	var prev []byte
	prevExiste := false
	tmp := b.rutaCfg() + ".tmp"
	if nueva != nil {
		datos, err := serializar(*nueva)
		if err != nil {
			return err
		}
		prev, err = os.ReadFile(b.rutaCfg())
		switch {
		case err == nil:
			prevExiste = true
		case errors.Is(err, fs.ErrNotExist):
		default:
			return fmt.Errorf("No pude leer rag.json: %v", err)
		}
		if err := os.WriteFile(tmp, datos, 0o644); err != nil {
			return fmt.Errorf("No pude guardar rag.json: %v", err)
		}
		deshacer = append(deshacer, func() { _ = os.Remove(tmp) })
	}
	tx, err := conn.Begin()
	if err != nil {
		deshacerTodo()
		return err
	}
	if err := cambios(tx, &deshacer); err != nil {
		_ = tx.Rollback()
		deshacerTodo()
		return err
	}
	if nueva != nil {
		if err := os.Rename(tmp, b.rutaCfg()); err != nil {
			_ = tx.Rollback()
			deshacerTodo()
			return fmt.Errorf("No pude guardar rag.json: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		if nueva != nil {
			if prevExiste {
				_ = os.WriteFile(b.rutaCfg(), prev, 0o644)
			} else {
				_ = os.Remove(b.rutaCfg())
			}
		}
		deshacerTodo()
		return err
	}
	if nueva != nil {
		b.cfg = *nueva
	}
	for _, p := range borrarDespues {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Printf("rag: no pude borrar un archivo de texto viejo: %v", err)
		}
	}
	for _, a := range afectadas {
		b.versiones[a]++
		delete(b.indices, a)
	}
	return nil
}

// exec ejecuta una sentencia dentro de una transacción.
func exec(tx *sql.Tx, q string, args ...any) error {
	_, err := tx.Exec(q, args...)
	return err
}

// serializar pasa v a JSON con sangría de dos espacios, sin escapar <, > ni &.
func serializar(v any) ([]byte, error) {
	datos, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("No pude preparar los datos: %v", err)
	}
	return datos, nil
}

// escribirAtomico escribe en un temporal de la misma carpeta y lo renombra encima: si algo falla, el archivo
// viejo queda intacto.
func escribirAtomico(ruta string, datos []byte) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return fmt.Errorf("No pude guardar %s: %v", filepath.Base(ruta), err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(ruta), filepath.Base(ruta)+".*.tmp")
	if err != nil {
		return fmt.Errorf("No pude guardar %s: %v", filepath.Base(ruta), err)
	}
	nombre := tmp.Name()
	_, err = tmp.Write(datos)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(nombre, ruta)
	}
	if err != nil {
		_ = os.Remove(nombre)
		return fmt.Errorf("No pude guardar %s: %v", filepath.Base(ruta), err)
	}
	return nil
}
