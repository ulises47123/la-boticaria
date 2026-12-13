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

// versionRespaldo es la versión de fuentes.json que se escribe. La 1 (con bases) también se lee.
const versionRespaldo = 2

// envFuentes es la forma de fuentes.json dentro del respaldo.
type envFuentes struct {
	Version int              `json:"version"`
	Fuentes []fuenteRespaldo `json:"fuentes"`
}

// fuenteRespaldo es una fuente en fuentes.json. En la versión 1, Tipo era el formato y había Base; ahora Formato
// y Tipo (personal o publica). Un respaldo viejo queda todo como personal.
type fuenteRespaldo struct {
	ID      string `json:"id"`
	Base    string `json:"base,omitempty"`
	Nombre  string `json:"nombre"`
	Formato string `json:"formato,omitempty"`
	Tipo    string `json:"tipo"`
	Creado  string `json:"creado"`
	Bytes   int64  `json:"bytes"`
}

// formatos son los formatos que puede tener una fuente.
var formatos = map[string]bool{"txt": true, "md": true, "csv": true, "json": true, "pdf": true, "docx": true, formatoNota: true}

// formatoYTipo saca el formato y el tipo de una fuente del respaldo, sea de la versión que sea.
func formatoYTipo(f fuenteRespaldo) (string, string, error) {
	if f.Formato == "" {
		// Versión 1: Tipo era el formato y todo era personal.
		if !formatos[f.Tipo] {
			return "", "", errors.New("El respaldo de Mis notas tiene una fuente con datos no válidos.")
		}
		return f.Tipo, AlcancePersonal, nil
	}
	alcance, err := validarAlcance(f.Tipo)
	if err != nil || !formatos[f.Formato] {
		return "", "", errors.New("El respaldo de Mis notas tiene una fuente con datos no válidos.")
	}
	return f.Formato, alcance, nil
}

// Exportar escribe un zip con la configuración (rag.json), la lista de fuentes con su tipo (fuentes.json) y el
// texto extraído de cada una (textos/<id>.txt).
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
	fuentes, err := listarFuentes(conn)
	if err != nil {
		return err
	}
	lista := make([]fuenteRespaldo, 0, len(fuentes))
	for _, f := range fuentes {
		lista = append(lista, fuenteRespaldo{
			ID: f.ID, Nombre: f.Nombre, Formato: f.Formato, Tipo: f.Tipo,
			Creado: f.Creado.Format(time.RFC3339Nano), Bytes: f.Bytes,
		})
	}
	datosFuentes, err := serializar(envFuentes{Version: versionRespaldo, Fuentes: lista})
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

// ImportarRespaldo reemplaza todo "Mis notas" por el contenido de un respaldo (claves = nombres del zip sin el
// prefijo de carpeta: "rag.json", "fuentes.json", "textos/<id>.txt"). Acepta respaldos de la versión con bases
// (todo queda como personal). Valida todo antes de tocar nada, y reindexa: si algo falla, queda como estaba.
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
	if err := json.Unmarshal(d, &env); err != nil || env.Version < 1 || env.Version > versionRespaldo {
		return errors.New("El respaldo de Mis notas tiene una lista de fuentes que no se puede leer.")
	}
	if len(env.Fuentes) > MaxFuentes {
		return errors.New(msgMaxFuentes)
	}

	type fuenteNueva struct {
		nombre, formato, alcance, texto string
		creado                          time.Time
		bytes                           int64
		frags                           []string
	}
	var nuevas []fuenteNueva
	total := 0
	for _, f := range env.Fuentes {
		formato, alcance, err := formatoYTipo(f)
		if err != nil {
			return err
		}
		if strings.TrimSpace(f.Nombre) == "" {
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
		frags := fragmentosDeTexto(formato, texto)
		if len(frags) == 0 {
			return fmt.Errorf("«%s» no tiene texto en el respaldo.", f.Nombre)
		}
		total += len(frags)
		creado, err := time.Parse(time.RFC3339Nano, f.Creado)
		if err != nil {
			creado = time.Now()
		}
		nuevas = append(nuevas, fuenteNueva{nombre: f.Nombre, formato: formato, alcance: alcance, texto: texto,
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
	viejas, err := b.rutasDeTodas(conn)
	if err != nil {
		return err
	}
	err = b.aplicar(func(tx *sql.Tx, deshacer *[]func()) error {
		for _, q := range []string{"DELETE FROM vectores", "DELETE FROM fragmentos", "DELETE FROM fuentes"} {
			if err := exec(tx, q); err != nil {
				return err
			}
		}
		for _, n := range nuevas {
			res, err := tx.Exec("INSERT INTO fuentes(nombre, formato, alcance, creado, bytes) VALUES(?,?,?,?,?)",
				n.nombre, n.formato, n.alcance, n.creado.UnixMilli(), n.bytes)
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
	}, &nc, viejas)
	if err != nil {
		return err
	}
	// El índice se reconstruye ahora, para que un problema salga aquí y no en la primera pregunta.
	if _, err := b.indiceDe(); err != nil {
		log.Printf("rag: no pude reindexar tras importar: %v", err)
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
