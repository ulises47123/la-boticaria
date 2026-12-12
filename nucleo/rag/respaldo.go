package rag

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// envFuentes es la forma de fuentes.json dentro del respaldo.
type envFuentes struct {
	Version int              `json:"version"`
	Fuentes []fuenteRespaldo `json:"fuentes"`
}

type fuenteRespaldo struct {
	ID     string `json:"id"`
	Base   string `json:"base"`
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"`
	Creado string `json:"creado"`
	Bytes  int64  `json:"bytes"`
}

var tiposFuente = map[string]bool{"txt": true, "md": true, "csv": true, "json": true, "pdf": true, "docx": true, "nota": true}

// Exportar escribe un zip con todas las bases: rag.json (configuración, con las bases y las asignaciones),
// fuentes.json (cada fuente con su base) y textos/<id>.txt (el texto extraído de cada una).
func (b *Base) Exportar(w io.Writer) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	conn, err := b.conexion()
	if err != nil {
		return err
	}
	datosCfg, err := serializar(b.cfg)
	if err != nil {
		return err
	}
	rows, err := conn.Query("SELECT id, base_id, nombre, tipo, creado, bytes FROM fuentes ORDER BY id")
	if err != nil {
		return err
	}
	var lista []fuenteRespaldo
	for rows.Next() {
		var id, creado, bytes int64
		var base, nombre, tipo string
		if err := rows.Scan(&id, &base, &nombre, &tipo, &creado, &bytes); err != nil {
			rows.Close()
			return err
		}
		lista = append(lista, fuenteRespaldo{
			ID: strconv.FormatInt(id, 10), Base: base, Nombre: nombre, Tipo: tipo,
			Creado: time.UnixMilli(creado).Format(time.RFC3339Nano), Bytes: bytes,
		})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	datosFuentes, err := serializar(envFuentes{Version: 1, Fuentes: lista})
	if err != nil {
		return err
	}

	zw := zip.NewWriter(w)
	escribir := func(nombre string, datos []byte) error {
		f, err := zw.Create(nombre)
		if err != nil {
			return err
		}
		_, err = f.Write(datos)
		return err
	}
	if err := escribir("rag.json", datosCfg); err != nil {
		return err
	}
	if err := escribir("fuentes.json", datosFuentes); err != nil {
		return err
	}
	for _, f := range lista {
		texto, err := os.ReadFile(b.rutaTexto(mustID(f.ID)))
		if err != nil {
			return fmt.Errorf("No pude leer el texto de «%s»: %v", f.Nombre, err)
		}
		if err := escribir("textos/"+f.ID+".txt", texto); err != nil {
			return err
		}
	}
	return zw.Close()
}

// mustID convierte el id de una fuente (que salió de la base) de texto a número.
func mustID(s string) int64 {
	id, _ := strconv.ParseInt(s, 10, 64)
	return id
}

// ImportarRespaldo reemplaza todo el RAG por el contenido de un respaldo (claves = nombres del zip sin el
// prefijo de carpeta: "rag.json", "fuentes.json", "textos/<id>.txt"). Valida todo antes de tocar nada, y
// reindexa: si algo falla, queda como estaba.
func (b *Base) ImportarRespaldo(archivos map[string][]byte) error {
	cfg := configPorDefecto()
	if d, ok := archivos["rag.json"]; ok {
		if err := json.Unmarshal(d, &cfg); err != nil {
			return errors.New("El respaldo de Mis notas tiene una configuración que no se puede leer.")
		}
	}
	nc, err := normalizarConfig(cfg)
	if err != nil {
		return fmt.Errorf("El respaldo de Mis notas tiene una configuración no válida (%v).", err)
	}
	d, ok := archivos["fuentes.json"]
	if !ok {
		return errors.New("El respaldo de Mis notas no tiene fuentes.json.")
	}
	var env envFuentes
	if err := json.Unmarshal(d, &env); err != nil || env.Version != 1 {
		return errors.New("El respaldo de Mis notas tiene una lista de fuentes que no se puede leer.")
	}
	if len(env.Fuentes) > MaxFuentes {
		return errors.New(msgMaxFuentes)
	}

	type fuenteNueva struct {
		base, nombre, tipo, texto string
		creado                    time.Time
		bytes                     int64
		frags                     []string
	}
	var nuevas []fuenteNueva
	total := 0
	for _, f := range env.Fuentes {
		base := resolverBase(f.Base)
		if _, ok := buscarBase(nc, base); !ok {
			return errors.New("El respaldo de Mis notas tiene fuentes de una base que no existe.")
		}
		if strings.TrimSpace(f.Nombre) == "" || !tiposFuente[f.Tipo] {
			return errors.New("El respaldo de Mis notas tiene una fuente con datos no válidos.")
		}
		crudo, ok := archivos["textos/"+f.ID+".txt"]
		if !ok {
			return fmt.Errorf("Falta el texto de «%s» en el respaldo.", f.Nombre)
		}
		if !utf8.Valid(crudo) {
			return fmt.Errorf("El texto de «%s» en el respaldo no es UTF-8 válido.", f.Nombre)
		}
		texto := string(crudo)
		frags := fragmentosDeTexto(f.Tipo, texto)
		if len(frags) == 0 {
			return fmt.Errorf("«%s» no tiene texto en el respaldo.", f.Nombre)
		}
		total += len(frags)
		creado, err := time.Parse(time.RFC3339Nano, f.Creado)
		if err != nil {
			creado = time.Now()
		}
		nuevas = append(nuevas, fuenteNueva{base: base, nombre: f.Nombre, tipo: f.Tipo, texto: texto,
			creado: creado, bytes: f.Bytes, frags: frags})
	}
	if total > MaxFragmentos {
		return errors.New(msgMaxFragmentos)
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	conn, err := b.conexion()
	if err != nil {
		return err
	}
	afectadas := map[string]bool{}
	for _, bi := range nc.Bases {
		afectadas[bi.ID] = true
	}
	for _, bi := range b.cfg.Bases {
		afectadas[bi.ID] = true
	}
	viejas, err := b.rutasDeTodas(conn)
	if err != nil {
		return err
	}
	var ids []string
	for id := range afectadas {
		ids = append(ids, id)
	}
	err = b.aplicar(func(tx *sql.Tx, deshacer *[]func()) error {
		for _, q := range []string{"DELETE FROM vectores", "DELETE FROM fragmentos", "DELETE FROM fuentes"} {
			if err := exec(tx, q); err != nil {
				return err
			}
		}
		for _, n := range nuevas {
			res, err := tx.Exec("INSERT INTO fuentes(base_id, nombre, tipo, creado, bytes) VALUES(?,?,?,?,?)",
				n.base, n.nombre, n.tipo, n.creado.UnixMilli(), n.bytes)
			if err != nil {
				return err
			}
			id, err := res.LastInsertId()
			if err != nil {
				return err
			}
			ruta := b.rutaTexto(id)
			if err := escribirAtomico(ruta, []byte(n.texto)); err != nil {
				return err
			}
			*deshacer = append(*deshacer, func() { _ = os.Remove(ruta) })
			if err := guardarFragmentos(tx, id, 0, n.frags); err != nil {
				return err
			}
		}
		return nil
	}, &nc, viejas, ids)
	if err != nil {
		return err
	}
	// El índice se reconstruye ahora, para que un problema salga aquí y no en la primera pregunta.
	for _, bi := range nc.Bases {
		if _, err := b.indiceDe(bi.ID); err != nil {
			log.Printf("rag: no pude reindexar una base tras importar: %v", err)
		}
	}
	return nil
}

// rutasDeTodas devuelve los archivos de texto de todas las fuentes actuales (para borrarlos al reemplazar).
func (b *Base) rutasDeTodas(conn *sql.DB) ([]string, error) {
	rows, err := conn.Query("SELECT id FROM fuentes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, b.rutaTexto(id))
	}
	return out, rows.Err()
}
