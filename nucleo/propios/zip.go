package propios

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

// Exportar escribe un zip con comandos.json, archivos.json y los archivos de la biblioteca. Sirve para
// pasar la configuración a otro teléfono con Importar.
func (a *Almacen) Exportar(w io.Writer) error {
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
	zw := zip.NewWriter(w)
	if err := agregarBytes(zw, archivoComandos, com); err != nil {
		return err
	}
	if err := agregarBytes(zw, archivoBiblioteca, bib); err != nil {
		return err
	}
	for _, f := range arch {
		if f.Tipo == TipoImagen {
			if err := agregarArchivo(zw, a.rutaMostrar(f), "imagenes/"+f.ID+"."+f.Formato); err != nil {
				return err
			}
			continue
		}
		if err := agregarArchivo(zw, a.rutaEnvio(f), "gifs/"+f.ID+".mp4"); err != nil {
			return err
		}
		if f.Formato == "gif" {
			if err := agregarArchivo(zw, a.rutaMostrar(f), "gifs/"+f.ID+".gif"); err != nil {
				return err
			}
		}
	}
	return zw.Close()
}

// Importar reemplaza toda la configuración (comandos y biblioteca) por la de una exportación. Revisa
// cada entrada: nombres permitidos, tamaños, cupos, y que cada imagen o GIF sea lo que dice ser.
// Si algo no cuadra, no cambia nada.
func (a *Almacen) Importar(r io.Reader) error {
	a.subida.Lock()
	defer a.subida.Unlock()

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

	cmds, arch, err := a.leerImportacion(stage, vistos)
	if err != nil {
		return err
	}
	lista, err := a.validarCarga(cmds, arch)
	if err != nil {
		return err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	var medios []string
	for name := range vistos {
		if !strings.HasSuffix(name, ".json") {
			medios = append(medios, name)
		}
	}
	for _, name := range medios {
		destino := a.ruta(filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(stage, filepath.FromSlash(name)), destino); err != nil {
			return fmt.Errorf("No pude mover «%s»: %v", name, err)
		}
	}
	if err := a.guardar(lista, arch); err != nil {
		return err
	}
	a.comandos, a.archivos, a.roto = lista, arch, nil
	// Lo que había antes y no vino en la exportación se borra.
	for _, dir := range []string{dirImagenes, dirGifs} {
		ents, _ := os.ReadDir(a.ruta(dir))
		for _, e := range ents {
			if !vistos[dir+"/"+e.Name()] {
				_ = os.Remove(a.ruta(dir, e.Name()))
			}
		}
	}
	return nil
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
