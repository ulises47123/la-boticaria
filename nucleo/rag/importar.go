package rag

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

const (
	// separadorNotas separa las notas dentro del texto guardado de la fuente de notas. Es un carácter de
	// control, que limpiarNota no deja entrar en una nota.
	separadorNotas   = "\n\u001e\n"
	maxTextoDocx     = 50 << 20
	msgDocxIlegible  = "Ese Word no se puede leer (puede estar dañado)."
	msgPdfIlegible   = "Ese PDF no se pudo leer (puede estar dañado o protegido)."
	msgSinTexto      = "Ese archivo no tiene texto."
	msgFormato       = "Formato no soportado: solo TXT, MD, CSV, JSON, PDF y DOCX."
	msgMaxFuentes    = "Ya hay 200 fuentes entre todas las bases, que es el máximo. Borrá alguna antes de agregar otra."
	msgMaxFragmentos = "Con este texto la base pasaría de 20.000 fragmentos, que es el máximo. Borrá alguna fuente antes."
)

var (
	reLinkMd    = regexp.MustCompile(`\[([^\]\n]+)\]\([^)\n]+\)`)
	reCursivaMd = regexp.MustCompile(`\*([^*\n]+)\*`)
)

// Importar agrega un archivo (TXT, MD, CSV, JSON, PDF o DOCX) a una base. baseID "" es la base personal.
// Valida el tamaño y el formato, extrae el texto, lo trocea y lo guarda todo junto.
func (b *Base) Importar(baseID, nombre string, datos []byte) (Fuente, error) {
	if len(datos) > MaxBytes {
		return Fuente{}, errors.New("El archivo pesa más de 10 MB.")
	}
	if len(datos) == 0 {
		return Fuente{}, errors.New("El archivo está vacío.")
	}
	nombre = filepath.Base(strings.TrimSpace(nombre))
	if nombre == "" || nombre == "." {
		nombre = "archivo"
	}
	tipo, err := tipoDeArchivo(nombre)
	if err != nil {
		return Fuente{}, err
	}
	texto, err := extraer(tipo, datos)
	if err != nil {
		return Fuente{}, err
	}
	frags := trocear(texto)
	if len(frags) == 0 {
		return Fuente{}, errors.New(msgSinTexto)
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	base := resolverBase(baseID)
	if _, ok := buscarBase(b.cfg, base); !ok {
		return Fuente{}, errors.New("No encontré esa base.")
	}
	return b.insertarFuente(base, nombre, tipo, int64(len(datos)), frags, texto)
}

// AgregarNota suma un texto a la fuente «Notas de WhatsApp» de la base (la crea si no existe). Las notas se
// acumulan: cada una se trocea y se agrega al final.
func (b *Base) AgregarNota(baseID, texto string) (Fuente, error) {
	t := limpiarNota(texto)
	if t == "" {
		return Fuente{}, errors.New("La nota está vacía.")
	}
	if utf8.RuneCountInString(t) > MaxNotaRunes {
		return Fuente{}, errors.New("La nota es muy larga (máximo 5.000 caracteres).")
	}
	frags := trocear(t)
	if len(frags) == 0 {
		return Fuente{}, errors.New("La nota está vacía.")
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	base := resolverBase(baseID)
	if _, ok := buscarBase(b.cfg, base); !ok {
		return Fuente{}, errors.New("No encontré esa base.")
	}
	conn, err := b.conexion()
	if err != nil {
		return Fuente{}, err
	}
	var id int64
	err = conn.QueryRow("SELECT id FROM fuentes WHERE base_id=? AND nombre=? AND tipo=? ORDER BY id LIMIT 1",
		base, NombreNotas, TipoNota).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return b.insertarFuente(base, NombreNotas, TipoNota, int64(len(t)), frags, t)
	}
	if err != nil {
		return Fuente{}, err
	}
	var nfr int
	if err := conn.QueryRow("SELECT COUNT(*) FROM fragmentos").Scan(&nfr); err != nil {
		return Fuente{}, err
	}
	if nfr+len(frags) > MaxFragmentos {
		return Fuente{}, errors.New(msgMaxFragmentos)
	}

	ruta := b.rutaTexto(id)
	prev, err := os.ReadFile(ruta)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Fuente{}, fmt.Errorf("No pude leer las notas guardadas: %v", err)
	}
	// Cada nota queda separada por el delimitador: así, al reimportar, cada una se trocea sola.
	nuevo := append(append(append([]byte{}, prev...), []byte(separadorNotas)...), []byte(t)...)
	if len(prev) == 0 {
		nuevo = []byte(t)
	}
	err = b.aplicar(func(tx *sql.Tx, deshacer *[]func()) error {
		var desde int
		if err := tx.QueryRow("SELECT COALESCE(MAX(orden), -1) + 1 FROM fragmentos WHERE fuente_id=?", id).Scan(&desde); err != nil {
			return err
		}
		if err := guardarFragmentos(tx, id, desde, frags); err != nil {
			return err
		}
		if err := exec(tx, "UPDATE fuentes SET bytes=bytes+? WHERE id=?", int64(len(t)), id); err != nil {
			return err
		}
		*deshacer = append(*deshacer, func() { _ = escribirAtomico(ruta, prev) })
		return escribirAtomico(ruta, nuevo)
	}, nil, nil, []string{base})
	if err != nil {
		return Fuente{}, err
	}
	return b.leerFuente(conn, id)
}

// leerFuente devuelve una fuente con su cantidad de fragmentos. Quien llama tiene el candado.
func (b *Base) leerFuente(conn *sql.DB, id int64) (Fuente, error) {
	var base, nombre, tipo string
	var creado, bytes int64
	var frags int
	err := conn.QueryRow(`SELECT f.base_id, f.nombre, f.tipo, f.creado, f.bytes,
		(SELECT COUNT(*) FROM fragmentos g WHERE g.fuente_id=f.id) FROM fuentes f WHERE f.id=?`, id).
		Scan(&base, &nombre, &tipo, &creado, &bytes, &frags)
	if err != nil {
		return Fuente{}, err
	}
	return Fuente{ID: strconv.FormatInt(id, 10), Base: base, Nombre: nombre, Tipo: tipo,
		Creado: time.UnixMilli(creado), Fragmentos: frags, Bytes: bytes}, nil
}

// insertarFuente guarda una fuente nueva con su texto y sus fragmentos. Quien llama tiene el candado.
func (b *Base) insertarFuente(base, nombre, tipo string, bytes int64, frags []string, texto string) (Fuente, error) {
	conn, err := b.conexion()
	if err != nil {
		return Fuente{}, err
	}
	var nf, nfr int
	if err := conn.QueryRow("SELECT COUNT(*) FROM fuentes").Scan(&nf); err != nil {
		return Fuente{}, err
	}
	if err := conn.QueryRow("SELECT COUNT(*) FROM fragmentos").Scan(&nfr); err != nil {
		return Fuente{}, err
	}
	if nf >= MaxFuentes {
		return Fuente{}, errors.New(msgMaxFuentes)
	}
	if nfr+len(frags) > MaxFragmentos {
		return Fuente{}, errors.New(msgMaxFragmentos)
	}
	creado := time.Now()
	var id int64
	err = b.aplicar(func(tx *sql.Tx, deshacer *[]func()) error {
		res, err := tx.Exec("INSERT INTO fuentes(base_id, nombre, tipo, creado, bytes) VALUES(?,?,?,?,?)",
			base, nombre, tipo, creado.UnixMilli(), bytes)
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		ruta := b.rutaTexto(id)
		if err := escribirAtomico(ruta, []byte(texto)); err != nil {
			return err
		}
		*deshacer = append(*deshacer, func() { _ = os.Remove(ruta) })
		return guardarFragmentos(tx, id, 0, frags)
	}, nil, nil, []string{base})
	if err != nil {
		return Fuente{}, err
	}
	return Fuente{ID: strconv.FormatInt(id, 10), Base: base, Nombre: nombre, Tipo: tipo,
		Creado: creado, Fragmentos: len(frags), Bytes: bytes}, nil
}

// guardarFragmentos inserta los fragmentos de una fuente, numerados desde «desde». Dentro de una transacción.
func guardarFragmentos(tx *sql.Tx, fuente int64, desde int, frags []string) error {
	st, err := tx.Prepare("INSERT INTO fragmentos(fuente_id, orden, texto, fechas) VALUES(?,?,?,?)")
	if err != nil {
		return err
	}
	defer st.Close()
	for i, f := range frags {
		if _, err := st.Exec(fuente, desde+i, f, strings.Join(fechasDe(f), ",")); err != nil {
			return err
		}
	}
	return nil
}

// limpiarNota quita espacios sobrantes y los caracteres de control (salvo saltos de línea y tabs), para que el
// delimitador de notas nunca aparezca dentro de una nota.
func limpiarNota(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 0x20 && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s))
}

// fragmentosDeTexto trocea el texto de una fuente. Las notas se trocean de a una (están separadas por
// separadorNotas), igual que cuando se agregaron.
func fragmentosDeTexto(tipo, texto string) []string {
	if tipo != TipoNota {
		return trocear(texto)
	}
	var out []string
	for _, parte := range strings.Split(texto, separadorNotas) {
		out = append(out, trocear(parte)...)
	}
	return out
}

// tipoDeArchivo devuelve el tipo interno del archivo según su extensión.
func tipoDeArchivo(nombre string) (string, error) {
	switch strings.ToLower(filepath.Ext(nombre)) {
	case ".txt":
		return "txt", nil
	case ".md", ".markdown":
		return "md", nil
	case ".csv":
		return "csv", nil
	case ".json":
		return "json", nil
	case ".pdf":
		return "pdf", nil
	case ".docx":
		return "docx", nil
	}
	return "", errors.New(msgFormato)
}

// extraer saca el texto plano de un archivo según su tipo.
func extraer(tipo string, datos []byte) (string, error) {
	var texto string
	var err error
	switch tipo {
	case "pdf":
		texto, err = extraerPDF(datos)
	case "docx":
		texto, err = extraerDOCX(datos)
	default:
		texto = decodificar(datos)
		if tipo == "md" {
			texto = limpiarMarkdown(texto)
		}
	}
	if err != nil {
		return "", err
	}
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return "", errors.New(msgSinTexto)
	}
	return texto, nil
}

// decodificar lee el texto como UTF-8; si no lo es, lo toma como latin-1 (Windows-1252 casi siempre coincide).
func decodificar(datos []byte) string {
	datos = bytes.TrimPrefix(datos, []byte("\xef\xbb\xbf"))
	if utf8.Valid(datos) {
		return string(datos)
	}
	r := make([]rune, len(datos))
	for i, c := range datos {
		r[i] = rune(c)
	}
	return string(r)
}

// limpiarMarkdown quita la sintaxis de Markdown que no aporta texto (negritas, cursivas, código, links).
// Los títulos (#) se dejan: el troceo los usa para saber de qué sección es cada fragmento.
func limpiarMarkdown(t string) string {
	t = reLinkMd.ReplaceAllString(t, "$1")
	t = strings.ReplaceAll(t, "**", "")
	t = strings.ReplaceAll(t, "`", "")
	return reCursivaMd.ReplaceAllString(t, "$1")
}

// extraerDOCX lee los párrafos de word/document.xml.
func extraerDOCX(datos []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return "", errors.New(msgDocxIlegible)
	}
	var f *zip.File
	for _, x := range zr.File {
		if x.Name == "word/document.xml" {
			f = x
		}
	}
	if f == nil {
		return "", errors.New(msgDocxIlegible)
	}
	rc, err := f.Open()
	if err != nil {
		return "", errors.New(msgDocxIlegible)
	}
	defer rc.Close()
	xmlDatos, err := io.ReadAll(io.LimitReader(rc, maxTextoDocx+1))
	if err != nil {
		return "", errors.New(msgDocxIlegible)
	}
	if len(xmlDatos) > maxTextoDocx {
		return "", errors.New("El documento Word es demasiado grande.")
	}
	dec := xml.NewDecoder(bytes.NewReader(xmlDatos))
	var parrafos []string
	var actual strings.Builder
	enParrafo, enTexto := false, false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", errors.New(msgDocxIlegible)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "p":
				enParrafo = true
				actual.Reset()
			case "t":
				enTexto = true
			case "tab":
				if enParrafo {
					actual.WriteString("\t")
				}
			case "br":
				if enParrafo {
					actual.WriteString("\n")
				}
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "p":
				if s := strings.TrimSpace(actual.String()); s != "" {
					parrafos = append(parrafos, s)
				}
				enParrafo = false
			case "t":
				enTexto = false
			}
		case xml.CharData:
			if enTexto {
				actual.Write([]byte(el))
			}
		}
	}
	return strings.Join(parrafos, "\n\n"), nil
}

// extraerPDF lee el texto de todas las páginas. Un PDF sin texto (escaneado) es un error.
func extraerPDF(datos []byte) (texto string, err error) {
	defer func() {
		if recover() != nil {
			texto, err = "", errors.New(msgPdfIlegible)
		}
	}()
	r, err := pdf.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return "", errors.New(msgPdfIlegible)
	}
	var partes []string
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		contenido, err := p.GetPlainText(nil)
		if err != nil {
			continue
		}
		if s := strings.TrimSpace(contenido); s != "" {
			partes = append(partes, s)
		}
	}
	if len(partes) == 0 {
		return "", errors.New("Ese PDF no tiene texto (parece escaneado).")
	}
	return strings.Join(partes, "\n\n"), nil
}
