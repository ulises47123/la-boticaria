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

	_ "modernc.org/sqlite" // driver SQLite sin cgo, registrado como "sqlite"
)

// esquema es el de rag.db desde la versión 2 (cada fuente tiene formato y tipo; no hay bases).
const esquema = `
CREATE TABLE IF NOT EXISTS fuentes(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	nombre TEXT NOT NULL,
	formato TEXT NOT NULL,
	alcance TEXT NOT NULL,
	creado INTEGER NOT NULL,
	bytes INTEGER NOT NULL);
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

// Base es "Mis notas": las fuentes (con su tipo) en rag.db y la configuración en rag.json. Es seguro para uso
// concurrente. La base de datos se abre y se indexa recién cuando hace falta (salvo que ya exista: entonces se
// migra al abrir).
type Base struct {
	carpeta string
	emb     Embedder
	mu      sync.Mutex
	cfg     Config
	roto    error      // error al leer rag.json; mientras exista no se escribe la configuración
	db      *sql.DB    // se abre en el primer uso
	version int64      // cambia con cada escritura de fragmentos; invalida el índice
	indice  *indiceRag // índice BM25 y vectores, creado al buscar
}

// fragmento es un trozo de una fuente, listo para buscar.
type fragmento struct {
	id     int64
	fuente int64
	texto  string
	fechas []string
}

// indiceRag es el índice de todos los fragmentos. Lo inmutable (fragmentos, BM25) no cambia tras crearse; los
// vectores se cargan y completan bajo Base.mu.
type indiceRag struct {
	version  int64
	frags    []fragmento
	nombres  map[int64]string
	bm       *bm25
	vectores map[string]map[int64][]float32
}

// Abrir prepara "Mis notas" en la carpeta (rag.json, rag.db y textos/). carpeta es <datos>/rag. Si ya existe
// rag.db, la migra al esquema actual (sin perder fuentes). Si no existe, no abre la base de datos: eso pasa
// en el primer uso. emb puede ser nil.
//
// Si rag.json tiene un error, devuelve la Base con la configuración por defecto junto con el error; en ese caso
// no se guarda ninguna configuración hasta corregir el archivo.
func Abrir(carpeta string, emb Embedder) (*Base, error) {
	b := &Base{carpeta: carpeta, emb: emb, cfg: configPorDefecto()}
	datos, err := os.ReadFile(b.rutaCfg())
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		b.roto = fmt.Errorf("No pude leer rag.json: %v", err)
		return b, b.roto
	default:
		c := configPorDefecto()
		if err := json.Unmarshal(datos, &c); err != nil {
			b.roto = fmt.Errorf("rag.json tiene un error (%v). Corregilo a mano y reiniciá; hasta entonces no se guarda la configuración de Mis notas.", err)
			return b, b.roto
		}
		n, err := normalizarConfig(c)
		if err != nil {
			b.roto = fmt.Errorf("rag.json no es válido (%v). Corregilo a mano y reiniciá.", err)
			return b, b.roto
		}
		b.cfg = n
	}
	// Una base de una versión anterior (con bases) se migra ahora, para que un problema salga al iniciar.
	if _, err := os.Stat(b.rutaDB()); err == nil {
		if _, err := b.conexion(); err != nil {
			return b, err
		}
	}
	return b, nil
}

func (b *Base) rutaCfg() string { return filepath.Join(b.carpeta, "rag.json") }
func (b *Base) rutaDB() string  { return filepath.Join(b.carpeta, "rag.db") }
func (b *Base) rutaTexto(id int64) string {
	return filepath.Join(b.carpeta, "textos", strconv.FormatInt(id, 10)+".txt")
}

// conexion abre rag.db la primera vez (creando o migrando el esquema). Quien llama tiene el candado.
func (b *Base) conexion() (*sql.DB, error) {
	if b.db != nil {
		return b.db, nil
	}
	if err := os.MkdirAll(b.carpeta, 0o755); err != nil {
		return nil, fmt.Errorf("No pude crear la carpeta de Mis notas: %v", err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(b.rutaDB())+"?_pragma=foreign_keys(0)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("No pude abrir la base de notas: %v", err)
	}
	// Una sola conexión: las escrituras no se pisan y no hay «database is locked».
	db.SetMaxOpenConns(1)
	if err := migrar(db); err != nil {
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

// Config devuelve una copia de la configuración actual.
func (b *Base) Config() Config {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cfg
}

// Ajustar cambia el interruptor y la clave/modelo de embeddings. Valida y guarda rag.json.
func (b *Base) Ajustar(c Config) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	n, err := normalizarConfig(c)
	if err != nil {
		return err
	}
	return b.guardarConfig(n)
}

// Fuentes devuelve todas las fuentes, en orden de creación.
func (b *Base) Fuentes() []Fuente {
	b.mu.Lock()
	defer b.mu.Unlock()
	conn, err := b.conexion()
	if err != nil {
		log.Printf("rag: no pude listar las fuentes: %v", err)
		return []Fuente{}
	}
	out, err := listarFuentes(conn)
	if err != nil {
		log.Printf("rag: no pude listar las fuentes: %v", err)
		return []Fuente{}
	}
	return out
}

// listarFuentes lee todas las fuentes con su cantidad de fragmentos.
func listarFuentes(conn *sql.DB) ([]Fuente, error) {
	rows, err := conn.Query(`SELECT f.id, f.nombre, f.formato, f.alcance, f.creado, f.bytes,
		(SELECT COUNT(*) FROM fragmentos g WHERE g.fuente_id=f.id) FROM fuentes f ORDER BY f.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Fuente{}
	for rows.Next() {
		var id, creado, bytes int64
		var nombre, formato, alcance string
		var frags int
		if err := rows.Scan(&id, &nombre, &formato, &alcance, &creado, &bytes, &frags); err != nil {
			return nil, err
		}
		out = append(out, Fuente{ID: strconv.FormatInt(id, 10), Nombre: nombre, Formato: formato, Tipo: alcance,
			Creado: time.UnixMilli(creado), Fragmentos: frags, Bytes: bytes})
	}
	return out, rows.Err()
}

// CambiarTipo pasa una fuente a personal o publica. Las búsquedas siguientes ya usan el tipo nuevo.
func (b *Base) CambiarTipo(fuenteID, tipo string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	id, err := strconv.ParseInt(fuenteID, 10, 64)
	if err != nil {
		return errors.New("No encontré esa fuente.")
	}
	alcance, err := validarAlcance(tipo)
	if err != nil {
		return err
	}
	conn, err := b.conexion()
	if err != nil {
		return err
	}
	res, err := conn.Exec("UPDATE fuentes SET alcance=? WHERE id=?", alcance, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("No encontré esa fuente.")
	}
	return nil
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
	var n int
	if err := conn.QueryRow("SELECT COUNT(*) FROM fuentes WHERE id=?", id).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return errors.New("No encontré esa fuente.")
	}
	return b.aplicar(func(tx *sql.Tx, _ *[]func()) error {
		if err := exec(tx, "DELETE FROM vectores WHERE fragmento_id IN (SELECT id FROM fragmentos WHERE fuente_id=?)", id); err != nil {
			return err
		}
		if err := exec(tx, "DELETE FROM fragmentos WHERE fuente_id=?", id); err != nil {
			return err
		}
		return exec(tx, "DELETE FROM fuentes WHERE id=?", id)
	}, nil, []string{b.rutaTexto(id)})
}

// indiceDe devuelve el índice de los fragmentos, reconstruyéndolo si cambió. Quien llama tiene el candado.
func (b *Base) indiceDe() (*indiceRag, error) {
	if b.indice != nil && b.indice.version == b.version {
		return b.indice, nil
	}
	conn, err := b.conexion()
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(`SELECT f.id, f.fuente_id, f.texto, f.fechas, u.nombre
		FROM fragmentos f JOIN fuentes u ON u.id=f.fuente_id ORDER BY f.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	idx := &indiceRag{version: b.version, nombres: map[int64]string{}, vectores: map[string]map[int64][]float32{}}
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
	b.indice = idx
	return idx, nil
}

// guardarConfig escribe rag.json y aplica la configuración. Quien llama tiene el candado.
func (b *Base) guardarConfig(nueva Config) error {
	if b.roto != nil {
		return fmt.Errorf("No se guarda la configuración de Mis notas mientras rag.json tenga un error (%v).", b.roto)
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
// de confirmar, borra borrarDespues y sube la versión de los fragmentos (el índice se rehace). Quien llama tiene
// el candado.
func (b *Base) aplicar(cambios func(tx *sql.Tx, deshacer *[]func()) error, nueva *Config, borrarDespues []string) error {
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
	b.version++
	b.indice = nil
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
