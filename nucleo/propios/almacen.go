package propios

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	mrand "math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"
)

const (
	archivoComandos   = "comandos.json"
	archivoBiblioteca = "archivos.json"
	dirImagenes       = "imagenes"
	dirGifs           = "gifs"
	sufijoConversion  = ".convirtiendo.mp4"
	esperaPorDefecto  = 5
)

// envComandos y envArchivos son la forma de los dos archivos JSON. "version" queda para cambios
// futuros del formato.
type envComandos struct {
	Version  int       `json:"version"`
	Comandos []Comando `json:"comandos"`
}

type envArchivos struct {
	Version  int       `json:"version"`
	Archivos []Archivo `json:"archivos"`
}

// Almacen tiene los comandos y la biblioteca de imágenes y GIF, y los guarda en la carpeta de datos.
// Es seguro para uso concurrente. Si comandos.json o archivos.json tienen un error, el Almacen
// sigue respondiendo con lo último que se leyó bien, pero no escribe nada hasta que se corrija y
// se llame a Recargar: así no se pisa lo que el usuario editó a mano.
type Almacen struct {
	carpeta   string
	convertir func(ctx context.Context, origen, destinoMP4 string) error
	lim       Limites
	ahora     func() time.Time
	azar      func(n int) int

	subida sync.Mutex // una subida, importación o recarga a la vez
	mu     sync.Mutex // protege lo que sigue

	comandos   []Comando
	archivos   []Archivo
	reservados map[string]bool
	roto       error                // error al leer los JSON; mientras exista no se escribe nada
	usadas     map[string]time.Time // antirrepetición por chat y comando
	eventos    map[string]time.Time // tope de bienvenidas y despedidas por grupo
}

// Abrir prepara la carpeta (comandos.json, archivos.json, imagenes/ y gifs/). Si es la primera vez,
// deja tres comandos de ejemplo desactivados.
//
// Si comandos.json o archivos.json tienen un error, devuelve el Almacen igual de usable (sin
// comandos cargados) junto con el error; en ese caso no se guarda nada hasta Recargar con los
// archivos corregidos. convertirGif convierte un GIF a MP4 con ffmpeg; puede ser nil (entonces
// no se pueden subir GIF, pero sí MP4 cortos).
func Abrir(carpeta string, convertirGif func(ctx context.Context, origen, destinoMP4 string) error) (*Almacen, error) {
	a := &Almacen{
		carpeta:    carpeta,
		convertir:  convertirGif,
		lim:        limitesPorDefecto(),
		ahora:      time.Now,
		azar:       mrand.IntN,
		reservados: map[string]bool{},
		usadas:     map[string]time.Time{},
		eventos:    map[string]time.Time{},
	}
	for _, d := range []string{carpeta, a.ruta(dirImagenes), a.ruta(dirGifs)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, fmt.Errorf("No se pudo crear la carpeta %s: %v", d, err)
		}
	}
	cmds, arch, existe, err := a.leer()
	if err != nil {
		a.roto = err
		return a, err
	}
	if !existe {
		ej, err := ejemplos()
		if err != nil {
			return nil, err
		}
		if err := a.guardar(ej, arch); err != nil {
			return nil, err
		}
		a.comandos, a.archivos = ej, arch
		return a, nil
	}
	lista, err := a.validarCarga(cmds, arch)
	if err != nil {
		a.roto = err
		return a, err
	}
	a.comandos, a.archivos = lista, arch
	return a, nil
}

// Limites devuelve los cupos y tamaños en uso.
func (a *Almacen) Limites() Limites { return a.lim }

// Recargar vuelve a leer comandos.json y archivos.json (por ejemplo, después de editarlos a mano).
// Si hay un error, lo devuelve, conserva lo que estaba cargado y no toca los archivos.
func (a *Almacen) Recargar() error {
	a.subida.Lock()
	defer a.subida.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	cmds, arch, _, err := a.leer()
	if err != nil {
		a.roto = err
		return err
	}
	lista, err := a.validarCarga(cmds, arch)
	if err != nil {
		a.roto = err
		return err
	}
	a.comandos, a.archivos, a.roto = lista, arch, nil
	return nil
}

// Comandos devuelve copias de todos los comandos, en el orden del archivo.
func (a *Almacen) Comandos() []Comando {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]Comando, 0, len(a.comandos))
	for _, c := range a.comandos {
		out = append(out, copiarComando(c))
	}
	return out
}

// Guardar crea un comando (ID vacío) o reemplaza el que tiene ese ID. Valida todo: nombre, textos,
// plantillas, disparos (sin choques entre activos ni con los reservados) y referencias a la
// biblioteca. Devuelve el comando como quedó guardado, con su ID.
func (a *Almacen) Guardar(c Comando) (Comando, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.puedeEscribir(); err != nil {
		return Comando{}, err
	}
	n, err := normalizarComando(c)
	if err != nil {
		return Comando{}, err
	}
	if err := verificarRefs(n, tiposPorID(a.archivos)); err != nil {
		return Comando{}, err
	}
	lista := slices.Clone(a.comandos)
	if n.ID == "" {
		if len(lista) >= a.lim.MaxComandos {
			return Comando{}, fmt.Errorf("Ya hay %d comandos, que es el máximo. Borrá alguno antes de crear otro.", a.lim.MaxComandos)
		}
		id, err := nuevoID()
		if err != nil {
			return Comando{}, err
		}
		n.ID = id
		lista = append(lista, n)
	} else {
		idx := indiceComando(lista, n.ID)
		if idx < 0 {
			return Comando{}, errors.New("No encontré ese comando; quizás lo borraron desde otro lado.")
		}
		lista[idx] = n
	}
	if err := chequearChoques(lista, n, a.reservados); err != nil {
		return Comando{}, err
	}
	if err := a.guardar(lista, a.archivos); err != nil {
		return Comando{}, err
	}
	a.comandos = lista
	return copiarComando(n), nil
}

// BorrarComando quita un comando.
func (a *Almacen) BorrarComando(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.puedeEscribir(); err != nil {
		return err
	}
	idx := indiceComando(a.comandos, id)
	if idx < 0 {
		return errors.New("No encontré ese comando.")
	}
	lista := slices.Delete(slices.Clone(a.comandos), idx, idx+1)
	if err := a.guardar(lista, a.archivos); err != nil {
		return err
	}
	a.comandos = lista
	return nil
}

// Reservar fija las palabras que ya usa el bot (sus comandos fijos). Ningún comando del panel puede
// dispararse con ellas. Reemplaza la lista anterior.
func (a *Almacen) Reservar(nombres []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.reservados = map[string]bool{}
	for _, n := range nombres {
		if k := plano(n); k != "" {
			a.reservados[k] = true
		}
	}
}

// Palabras devuelve los disparos de los comandos activos (sin los reservados), en forma normalizada
// (minúsculas, sin tildes), ordenados y sin repetir.
func (a *Almacen) Palabras() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	set := map[string]bool{}
	for _, c := range a.comandos {
		if !c.Activo {
			continue
		}
		for _, d := range c.Disparos {
			if k := plano(d); k != "" && !a.reservados[k] {
				set[k] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---------- lectura y escritura de los JSON ----------

// leer lee comandos.json y archivos.json sin validar nada. existe dice si comandos.json estaba.
func (a *Almacen) leer() ([]Comando, []Archivo, bool, error) {
	var com envComandos
	existe := true
	datos, err := os.ReadFile(a.ruta(archivoComandos))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		existe = false
	case err != nil:
		return nil, nil, false, fmt.Errorf("No pude leer %s: %v", archivoComandos, err)
	default:
		if err := json.Unmarshal(datos, &com); err != nil {
			return nil, nil, false, fmt.Errorf("%s tiene un error (%v). Corregilo a mano y recargá; hasta entonces no se guarda nada para no pisarlo.", archivoComandos, err)
		}
	}
	var bib envArchivos
	datos, err = os.ReadFile(a.ruta(archivoBiblioteca))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, nil, false, fmt.Errorf("No pude leer %s: %v", archivoBiblioteca, err)
	default:
		if err := json.Unmarshal(datos, &bib); err != nil {
			return nil, nil, false, fmt.Errorf("%s tiene un error (%v). Corregilo a mano y recargá; hasta entonces no se guarda nada para no pisarlo.", archivoBiblioteca, err)
		}
	}
	return com.Comandos, bib.Archivos, existe, nil
}

// guardar escribe los dos JSON de forma atómica (primero la biblioteca, después los comandos).
// Quien llama tiene que tener el candado.
func (a *Almacen) guardar(cmds []Comando, arch []Archivo) error {
	if cmds == nil {
		cmds = []Comando{}
	}
	if arch == nil {
		arch = []Archivo{}
	}
	bib, err := serializar(envArchivos{Version: 1, Archivos: arch})
	if err != nil {
		return err
	}
	com, err := serializar(envComandos{Version: 1, Comandos: cmds})
	if err != nil {
		return err
	}
	if err := escribirAtomico(a.ruta(archivoBiblioteca), bib); err != nil {
		return err
	}
	return escribirAtomico(a.ruta(archivoComandos), com)
}

// puedeEscribir corta cualquier escritura mientras el JSON esté roto. Quien llama tiene el candado.
func (a *Almacen) puedeEscribir() error {
	if a.roto != nil {
		return fmt.Errorf("No se guarda nada mientras haya un error en los archivos de propios (%v). Corregilo y recargá.", a.roto)
	}
	return nil
}

func (a *Almacen) ruta(partes ...string) string {
	return filepath.Join(append([]string{a.carpeta}, partes...)...)
}

// serializar lo pasa a JSON con sangría de dos espacios, sin escapar <, > ni &, para que se pueda leer.
func serializar(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// escribirAtomico escribe en un archivo temporal de la misma carpeta y lo renombra encima: si algo
// falla a mitad de camino, el archivo viejo queda intacto.
func escribirAtomico(ruta string, datos []byte) error {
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

// validarCarga revisa lo que se leyó de los JSON: IDs, formatos, comandos válidos y sin choques.
// Las referencias a imágenes o GIF que ya no existen se quitan en silencio.
func (a *Almacen) validarCarga(cmds []Comando, arch []Archivo) ([]Comando, error) {
	ids := map[string]bool{}
	for _, f := range arch {
		if !reIDArchivo.MatchString(f.ID) {
			return nil, fmt.Errorf("La biblioteca tiene un archivo con un ID no válido («%s»).", f.ID)
		}
		if ids[f.ID] {
			return nil, fmt.Errorf("La biblioteca repite el archivo «%s».", f.ID)
		}
		if !formatoValido(f) {
			return nil, fmt.Errorf("El archivo «%s» tiene un tipo o formato desconocido (%s/%s).", f.ID, f.Tipo, f.Formato)
		}
		ids[f.ID] = true
	}
	if len(cmds) > a.lim.MaxComandos {
		return nil, fmt.Errorf("Hay %d comandos, y el máximo es %d.", len(cmds), a.lim.MaxComandos)
	}
	tipos := tiposPorID(arch)
	cmdIDs := map[string]bool{}
	out := make([]Comando, 0, len(cmds))
	for _, c := range cmds {
		n, err := normalizarComando(c)
		if err != nil {
			return nil, fmt.Errorf("Comando «%s»: %v", c.Nombre, err)
		}
		if n.ID == "" {
			id, err := nuevoID()
			if err != nil {
				return nil, err
			}
			n.ID = id
		}
		if cmdIDs[n.ID] {
			return nil, fmt.Errorf("Hay dos comandos con el mismo ID («%s»).", n.ID)
		}
		cmdIDs[n.ID] = true
		out = append(out, filtrarRefs(n, tipos))
	}
	for _, n := range out {
		if err := chequearChoques(out, n, nil); err != nil {
			return nil, fmt.Errorf("Comando «%s»: %v", n.Nombre, err)
		}
	}
	return out, nil
}

// ---------- ayudas ----------

func copiarComando(c Comando) Comando {
	c.Disparos = clonarLista(c.Disparos)
	c.Textos = clonarLista(c.Textos)
	c.Imagenes = clonarLista(c.Imagenes)
	c.Gifs = clonarLista(c.Gifs)
	return c
}

func clonarLista(s []string) []string {
	if s == nil {
		return []string{}
	}
	return slices.Clone(s)
}

func indiceComando(lista []Comando, id string) int {
	for i := range lista {
		if lista[i].ID == id {
			return i
		}
	}
	return -1
}

// nuevoID devuelve 32 caracteres hexadecimales al azar.
func nuevoID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("No pude generar un ID: %v", err)
	}
	return hex.EncodeToString(b), nil
}

// ejemplos son los tres comandos que se crean la primera vez: desactivados, sin imágenes, para que
// el usuario vea cómo se arman.
func ejemplos() ([]Comando, error) {
	base := []Comando{
		{
			Nombre: "Saludo", Tipo: TipoRespuesta, Disparos: []string{"hola", "buenas"}, AlEntrar: true,
			Textos: []string{"¡Hola {nombre}!", "Buenas, {nombre}. ¿Todo bien?", "Bienvenido {nombre} a {grupo}."},
		},
		{
			Nombre: "Despedida", Tipo: TipoRespuesta, Disparos: []string{"chau", "adiós"}, AlSalir: true,
			Textos: []string{"Chau {nombre}, que te vaya bien.", "{nombre} se fue. ¡Nos vemos!"},
		},
		{
			Nombre: "Abrazar", Tipo: TipoAccion, Disparos: []string{"abrazar"}, PideObjetivo: true,
			TextoSinObjetivo: "{nombre} se abrazó a sí mismo.",
			Textos:           []string{"{nombre} abrazó a {objetivo}", "{nombre} le dio un abrazo enorme a {objetivo}"},
		},
	}
	out := make([]Comando, 0, len(base))
	for _, c := range base {
		id, err := nuevoID()
		if err != nil {
			return nil, err
		}
		c.ID = id
		c.Activo = false
		n, err := normalizarComando(c)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
