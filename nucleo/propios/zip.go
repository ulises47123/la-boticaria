package propios

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// reEntrada son las únicas entradas que acepta una exportación. Al ser una lista cerrada y sin "..",
// ni rutas absolutas ni carpetas extra pueden escaparse de la carpeta de datos.
var reEntrada = regexp.MustCompile(`^(comandos\.json|archivos\.json|imagenes/[0-9a-f]{32}\.(jpg|png|webp)|gifs/[0-9a-f]{32}\.(gif|mp4))$`)

const maxJSONExportacion = 4 << 20

// elementosBiblioteca son lo que una importación reemplaza en la carpeta de propios.
var elementosBiblioteca = []string{dirImagenes, dirGifs, archivoComandos, archivoBiblioteca}

// Exportar escribe un zip con comandos.json, archivos.json y los archivos de la biblioteca. Sirve para
// pasar la configuración a otro teléfono con Importar.
func (a *Almacen) Exportar(w io.Writer) error {
	zw := zip.NewWriter(w)
	if err := a.EscribirEnZip(zw, ""); err != nil {
		return err
	}
	return zw.Close()
}

// EscribirEnZip agrega a un zip abierto las mismas entradas que Exportar, con prefijo delante de cada
// nombre (por ejemplo "propios/" dentro del respaldo completo). No cierra el zip.
func (a *Almacen) EscribirEnZip(zw *zip.Writer, prefijo string) error {
	a.mu.Lock()
	cmds := make([]Comando, 0, len(a.comandos))
	for _, c := range a.comandos {
		cmds = append(cmds, copiarComando(c))
	}
	arch := slices.Clone(a.archivos)
	a.mu.Unlock()

	com, err := serializar(envComandos{Version: 1, Comandos: cmds})
	if err != nil {
		return err
	}
	bib, err := serializar(envArchivos{Version: 1, Archivos: arch})
	if err != nil {
		return err
	}
	if err := agregarBytes(zw, prefijo+archivoComandos, com); err != nil {
		return err
	}
	if err := agregarBytes(zw, prefijo+archivoBiblioteca, bib); err != nil {
		return err
	}
	for _, f := range arch {
		if f.Tipo == TipoImagen {
			if err := agregarArchivo(zw, a.rutaMostrar(f), prefijo+"imagenes/"+f.ID+"."+f.Formato); err != nil {
				return err
			}
			continue
		}
		if err := agregarArchivo(zw, a.rutaEnvio(f), prefijo+"gifs/"+f.ID+".mp4"); err != nil {
			return err
		}
		if f.Formato == "gif" {
			if err := agregarArchivo(zw, a.rutaMostrar(f), prefijo+"gifs/"+f.ID+".gif"); err != nil {
				return err
			}
		}
	}
	return nil
}

// Importar reemplaza toda la configuración (comandos y biblioteca) por la de una exportación. Revisa
// cada entrada: nombres permitidos, tamaños, cupos, y que cada imagen o GIF sea lo que dice ser.
// Si algo no cuadra, no cambia nada.
func (a *Almacen) Importar(r io.Reader) error {
	tmp, err := os.MkdirTemp(a.carpeta, "importar-")
	if err != nil {
		return fmt.Errorf("No pude preparar la importación: %v", err)
	}
	defer os.RemoveAll(tmp)

	zipPath := filepath.Join(tmp, "entrada.zip")
	tope := a.topeImportacion()
	if err := copiarHasta(zipPath, r, tope); err != nil {
		return err
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return errors.New("El archivo no es una exportación de comandos válida (no es un zip).")
	}
	defer zr.Close()

	stage := filepath.Join(tmp, "datos")
	vistos := map[string]bool{}
	for _, e := range zr.File {
		if !reEntrada.MatchString(e.Name) || vistos[e.Name] {
			return fmt.Errorf("La exportación tiene una entrada no permitida o repetida: «%s».", e.Name)
		}
		vistos[e.Name] = true
		max := a.maxEntrada(e.Name)
		if int64(e.UncompressedSize64) > max {
			return fmt.Errorf("«%s» es demasiado grande.", e.Name)
		}
		if err := extraer(e, filepath.Join(stage, filepath.FromSlash(e.Name)), max); err != nil {
			return err
		}
	}

	im, err := a.preparar(stage)
	if err != nil {
		return err
	}
	defer im.Descartar()
	if _, err := a.Aplicar(im); err != nil {
		return err
	}
	return nil
}

// Importacion es una exportación ya revisada (comandos, biblioteca y archivos extraídos), todavía sin
// aplicar. Aplicar la mete en la biblioteca; Descartar borra lo que quedó guardado para poder deshacerla.
type Importacion struct {
	// Comandos y Archivos son las cantidades que trae la exportación.
	Comandos int
	Archivos int

	origen string   // carpeta con comandos.json, archivos.json, imagenes/ y gifs/
	medios []string // rutas relativas (con /) de las imágenes y GIF dentro de origen
	lista  []Comando
	arch   []Archivo
	previo string // carpeta con lo que había antes; existe desde Aplicar hasta Descartar
}

// Preparar revisa una carpeta con la forma de una exportación (comandos.json, archivos.json, imagenes/ y
// gifs/) sin tocar ninguna biblioteca. Usa los cupos por defecto, que son los de todos los Almacen.
func Preparar(origen string) (*Importacion, error) {
	a := &Almacen{lim: limitesPorDefecto(), ahora: time.Now}
	return a.preparar(origen)
}

// preparar revisa la carpeta con los cupos de este almacén: lee los JSON, valida cada archivo contra su
// contenido real y deja listo lo que se aplicará.
func (a *Almacen) preparar(origen string) (*Importacion, error) {
	vistos := map[string]bool{}
	var medios []string
	err := filepath.WalkDir(origen, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(origen, ruta)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		vistos[rel] = true
		if !strings.HasSuffix(rel, ".json") {
			medios = append(medios, rel)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("No pude leer la exportación: %v", err)
	}
	cmds, arch, err := a.leerImportacion(origen, vistos)
	if err != nil {
		return nil, err
	}
	lista, err := a.validarCarga(cmds, arch)
	if err != nil {
		return nil, err
	}
	return &Importacion{Comandos: len(lista), Archivos: len(arch), origen: origen, medios: medios, lista: lista, arch: arch}, nil
}

// Aplicar reemplaza los comandos y la biblioteca por los de la importación. Devuelve una función que
// vuelve todo a como estaba (la usa el respaldo completo si una parte posterior falla). Si algo falla
// aquí, deja todo como estaba y devuelve el error.
func (a *Almacen) Aplicar(im *Importacion) (func() error, error) {
	a.subida.Lock()
	defer a.subida.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()

	if im.previo != "" {
		return nil, errors.New("Esa importación ya se aplicó.")
	}
	previo, err := os.MkdirTemp(a.carpeta, "previo-")
	if err != nil {
		return nil, fmt.Errorf("No pude preparar la importación: %v", err)
	}
	im.previo = previo
	prevCmds, prevArch, prevRoto := a.comandos, a.archivos, a.roto

	// Lo que hay ahora se aparta (mover dentro de la misma carpeta es instantáneo, aunque haya muchos archivos).
	var apartados []string
	fallo := func(err error) (func() error, error) {
		if verr := a.volver(previo, apartados); verr != nil {
			err = fmt.Errorf("%w (y no pude volver atrás: %v)", err, verr)
		}
		a.comandos, a.archivos, a.roto = prevCmds, prevArch, prevRoto
		return nil, err
	}
	for _, e := range elementosBiblioteca {
		if _, err := os.Stat(a.ruta(e)); err != nil {
			continue
		}
		if err := os.Rename(a.ruta(e), filepath.Join(previo, e)); err != nil {
			return fallo(fmt.Errorf("No pude apartar «%s»: %v", e, err))
		}
		apartados = append(apartados, e)
	}
	for _, dir := range []string{dirImagenes, dirGifs} {
		if err := os.MkdirAll(a.ruta(dir), 0o755); err != nil {
			return fallo(err)
		}
	}
	for _, name := range im.medios {
		destino := a.ruta(filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return fallo(err)
		}
		if err := os.Rename(filepath.Join(im.origen, filepath.FromSlash(name)), destino); err != nil {
			return fallo(fmt.Errorf("No pude mover «%s»: %v", name, err))
		}
	}
	if err := a.guardar(im.lista, im.arch); err != nil {
		return fallo(err)
	}
	a.comandos, a.archivos, a.roto = im.lista, im.arch, nil

	deshacer := func() error {
		a.subida.Lock()
		defer a.subida.Unlock()
		a.mu.Lock()
		defer a.mu.Unlock()
		if err := a.volver(previo, apartados); err != nil {
			return err
		}
		a.comandos, a.archivos, a.roto = prevCmds, prevArch, prevRoto
		return nil
	}
	return deshacer, nil
}

// volver quita de la biblioteca lo que se puso y devuelve a su sitio lo que estaba apartado en previo.
// Quien llama tiene el candado.
func (a *Almacen) volver(previo string, apartados []string) error {
	var errs []error
	for _, e := range elementosBiblioteca {
		if err := os.RemoveAll(a.ruta(e)); err != nil {
			errs = append(errs, err)
		}
	}
	for _, e := range apartados {
		if err := os.Rename(filepath.Join(previo, e), a.ruta(e)); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Descartar borra la copia de lo que había antes de Aplicar. Después de esto no se puede deshacer.
func (im *Importacion) Descartar() {
	if im.previo != "" {
		_ = os.RemoveAll(im.previo)
		im.previo = ""
	}
}

// leerImportacion lee los dos JSON de la carpeta temporal y revisa cada archivo de la biblioteca
// contra su contenido real. Cada archivo extraído tiene que estar en archivos.json.
func (a *Almacen) leerImportacion(stage string, vistos map[string]bool) ([]Comando, []Archivo, error) {
	var com envComandos
	datos, err := os.ReadFile(filepath.Join(stage, archivoComandos))
	if err != nil {
		return nil, nil, errors.New("Faltan comandos.json en la exportación.")
	}
	if err := json.Unmarshal(datos, &com); err != nil {
		return nil, nil, fmt.Errorf("comandos.json de la exportación tiene un error: %v", err)
	}
	var bib envArchivos
	datos, err = os.ReadFile(filepath.Join(stage, archivoBiblioteca))
	if err != nil {
		return nil, nil, errors.New("Faltan archivos.json en la exportación.")
	}
	if err := json.Unmarshal(datos, &bib); err != nil {
		return nil, nil, fmt.Errorf("archivos.json de la exportación tiene un error: %v", err)
	}

	leer := func(rel string, max int64) ([]byte, error) {
		if !vistos[rel] {
			return nil, fmt.Errorf("Falta «%s» en la exportación.", rel)
		}
		d, err := os.ReadFile(filepath.Join(stage, filepath.FromSlash(rel)))
		if err != nil {
			return nil, fmt.Errorf("No pude leer «%s».", rel)
		}
		if int64(len(d)) > max {
			return nil, fmt.Errorf("«%s» es demasiado grande.", rel)
		}
		return d, nil
	}

	esperados := map[string]bool{}
	ids := map[string]bool{}
	arch := []Archivo{}
	for _, f := range bib.Archivos {
		if !reIDArchivo.MatchString(f.ID) || ids[f.ID] || !formatoValido(f) {
			return nil, nil, fmt.Errorf("La biblioteca de la exportación tiene un archivo no válido («%s»).", f.ID)
		}
		ids[f.ID] = true
		out := Archivo{ID: f.ID, Nombre: etiquetaArchivo(f.Nombre), Tipo: f.Tipo, Formato: f.Formato, Subido: f.Subido}
		if out.Subido == "" {
			out.Subido = a.ahora().Format(time.RFC3339)
		}
		if f.Tipo == TipoImagen {
			rel := "imagenes/" + f.ID + "." + f.Formato
			d, err := leer(rel, a.lim.MaxBytesImagen)
			if err != nil {
				return nil, nil, err
			}
			if detectarFormato(d) != f.Formato {
				return nil, nil, fmt.Errorf("«%s» no es lo que dice ser en la exportación.", f.Nombre)
			}
			out.Bytes = int64(len(d))
			out.Ancho, out.Alto = dimensiones(f.Formato, d)
			esperados[rel] = true
		} else {
			mp4, err := leer("gifs/"+f.ID+".mp4", a.lim.MaxBytesGif)
			if err != nil {
				return nil, nil, err
			}
			if detectarFormato(mp4) != "mp4" {
				return nil, nil, fmt.Errorf("El video de «%s» no es un MP4.", f.Nombre)
			}
			esperados["gifs/"+f.ID+".mp4"] = true
			out.Bytes = int64(len(mp4))
			if f.Formato == "gif" {
				orig, err := leer("gifs/"+f.ID+".gif", a.lim.MaxBytesGif)
				if err != nil {
					return nil, nil, err
				}
				if detectarFormato(orig) != "gif" {
					return nil, nil, fmt.Errorf("«%s» no es un GIF.", f.Nombre)
				}
				esperados["gifs/"+f.ID+".gif"] = true
				out.Bytes = int64(len(orig))
				out.Ancho, out.Alto = dimensiones("gif", orig)
			}
		}
		arch = append(arch, out)
	}
	imagenes, gifs := 0, 0
	for _, f := range arch {
		if f.Tipo == TipoImagen {
			imagenes++
		} else {
			gifs++
		}
	}
	if imagenes > a.lim.MaxImagenes {
		return nil, nil, fmt.Errorf("La exportación trae %d imágenes y el máximo es %d.", imagenes, a.lim.MaxImagenes)
	}
	if gifs > a.lim.MaxGifs {
		return nil, nil, fmt.Errorf("La exportación trae %d GIF y el máximo es %d.", gifs, a.lim.MaxGifs)
	}
	for name := range vistos {
		if !strings.HasSuffix(name, ".json") && !esperados[name] {
			return nil, nil, fmt.Errorf("La exportación trae «%s», que no está en la biblioteca.", name)
		}
	}
	return com.Comandos, arch, nil
}

func (a *Almacen) maxEntrada(nombre string) int64 {
	switch {
	case strings.HasPrefix(nombre, "imagenes/"):
		return a.lim.MaxBytesImagen
	case strings.HasPrefix(nombre, "gifs/"):
		return a.lim.MaxBytesGif
	}
	return maxJSONExportacion
}

// topeImportacion es lo máximo que puede pesar el zip: todos los cupos al tope, más margen.
func (a *Almacen) topeImportacion() int64 {
	return int64(a.lim.MaxImagenes)*a.lim.MaxBytesImagen +
		2*int64(a.lim.MaxGifs)*a.lim.MaxBytesGif +
		2*maxJSONExportacion + 1<<20
}

func copiarHasta(ruta string, r io.Reader, tope int64) error {
	f, err := os.Create(ruta)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(r, tope+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("No pude leer la exportación: %v", err)
	}
	if n > tope {
		return errors.New("La exportación pesa más de lo que puede tener la configuración de propios.")
	}
	return nil
}

func extraer(e *zip.File, destino string, max int64) error {
	rc, err := e.Open()
	if err != nil {
		return fmt.Errorf("No pude abrir «%s» en la exportación.", e.Name)
	}
	defer rc.Close()
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return err
	}
	out, err := os.Create(destino)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(rc, max+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("No pude extraer «%s»: %v", e.Name, err)
	}
	if n > max {
		return fmt.Errorf("«%s» es demasiado grande.", e.Name)
	}
	return nil
}

func agregarBytes(zw *zip.Writer, nombre string, datos []byte) error {
	w, err := zw.Create(nombre)
	if err != nil {
		return err
	}
	_, err = w.Write(datos)
	return err
}

func agregarArchivo(zw *zip.Writer, disco, nombre string) error {
	f, err := os.Open(disco)
	if err != nil {
		return fmt.Errorf("Falta en disco un archivo de la biblioteca (%s).", filepath.Base(disco))
	}
	defer f.Close()
	w, err := zw.Create(nombre)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}
