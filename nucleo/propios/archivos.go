package propios

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // para leer las dimensiones de los GIF
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxLado    = 10000
	maxPixeles = 40_000_000
)

// Archivos devuelve la biblioteca: tipo "imagen", "gif" o "" para todo. Los más nuevos primero.
func (a *Almacen) Archivos(tipo string) []Archivo {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := []Archivo{}
	for _, f := range a.archivos {
		if tipo == "" || f.Tipo == tipo {
			out = append(out, f)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Subido > out[j].Subido })
	return out
}

// Ruta devuelve el archivo para mostrar en el panel (la miniatura): la imagen, el GIF original o el
// MP4 si el usuario subió un MP4.
func (a *Almacen) Ruta(id string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, ok := a.buscar(id)
	if !ok {
		return "", false
	}
	return a.rutaMostrar(f), true
}

// Agregar guarda una imagen (JPEG, PNG o WEBP) o un GIF/MP4 corto en la biblioteca. Detecta el tipo
// real por el contenido, no por la extensión. Los GIF se convierten a MP4 con convertirGif.
//
// Las subidas van de a una (no hay dos a la vez), así el cupo no se puede pasar.
func (a *Almacen) Agregar(ctx context.Context, tipo, nombreOriginal string, contenido io.Reader) (Archivo, error) {
	if tipo != TipoImagen && tipo != TipoGif {
		return Archivo{}, errors.New(`El tipo tiene que ser "imagen" o "gif".`)
	}
	if err := ctx.Err(); err != nil {
		return Archivo{}, err
	}
	a.subida.Lock()
	defer a.subida.Unlock()

	etiqueta := etiquetaArchivo(nombreOriginal)
	max := a.lim.MaxBytesImagen
	if tipo == TipoGif {
		max = a.lim.MaxBytesGif
	}
	datos, err := io.ReadAll(io.LimitReader(contenido, max+1))
	if err != nil {
		return Archivo{}, fmt.Errorf("No pude leer «%s»: %v", etiqueta, err)
	}
	if len(datos) == 0 {
		return Archivo{}, fmt.Errorf("«%s» está vacío.", etiqueta)
	}
	if int64(len(datos)) > max {
		return Archivo{}, fmt.Errorf("«%s» es muy grande: el máximo para %s es %d MB.", etiqueta, nombrePlural(tipo), max>>20)
	}
	formato := detectarFormato(datos)
	if err := validarFormato(tipo, formato, etiqueta); err != nil {
		return Archivo{}, err
	}
	ancho, alto := dimensiones(formato, datos)
	if (formato == "jpg" || formato == "png" || formato == "gif") && ancho == 0 {
		return Archivo{}, fmt.Errorf("«%s» está dañado: no se pudo leer como %s.", etiqueta, formato)
	}
	if ancho > maxLado || alto > maxLado || ancho*alto > maxPixeles {
		return Archivo{}, fmt.Errorf("«%s» tiene demasiados píxeles (%d×%d); el máximo es %d por lado.", etiqueta, ancho, alto, maxLado)
	}

	a.mu.Lock()
	ocupados := a.contar(tipo)
	a.mu.Unlock()
	if ocupados >= a.cupo(tipo) {
		return Archivo{}, fmt.Errorf("Ya hay %d %s (el máximo). Borrá alguna antes de subir otra.", ocupados, nombrePlural(tipo))
	}

	id, err := nuevoID()
	if err != nil {
		return Archivo{}, err
	}
	f := Archivo{
		ID:      id,
		Nombre:  etiqueta,
		Tipo:    tipo,
		Formato: formato,
		Bytes:   int64(len(datos)),
		Ancho:   ancho,
		Alto:    alto,
		Subido:  a.ahora().Format(time.RFC3339),
	}
	if err := a.escribirMedio(ctx, f, datos); err != nil {
		a.borrarMedio(f)
		return Archivo{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.puedeEscribir(); err != nil {
		a.borrarMedio(f)
		return Archivo{}, err
	}
	nuevos := append(slices.Clone(a.archivos), f)
	if err := a.guardar(a.comandos, nuevos); err != nil {
		a.borrarMedio(f)
		return Archivo{}, err
	}
	a.archivos = nuevos
	return f, nil
}

// Borrar quita un archivo de la biblioteca, lo saca de los comandos que lo usan y borra los archivos
// del disco.
func (a *Almacen) Borrar(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.puedeEscribir(); err != nil {
		return err
	}
	f, ok := a.buscar(id)
	if !ok {
		return errors.New("No encontré ese archivo en la biblioteca.")
	}
	nuevos := slices.DeleteFunc(slices.Clone(a.archivos), func(x Archivo) bool { return x.ID == f.ID })
	cmds := make([]Comando, 0, len(a.comandos))
	for _, c := range a.comandos {
		c.Imagenes = slices.DeleteFunc(clonarLista(c.Imagenes), func(x string) bool { return x == id })
		c.Gifs = slices.DeleteFunc(clonarLista(c.Gifs), func(x string) bool { return x == id })
		cmds = append(cmds, c)
	}
	if err := a.guardar(cmds, nuevos); err != nil {
		return err
	}
	a.archivos, a.comandos = nuevos, cmds
	a.borrarMedio(f)
	return nil
}

// buscar y contar piden que quien llama tenga el candado.
func (a *Almacen) buscar(id string) (Archivo, bool) {
	for _, f := range a.archivos {
		if f.ID == id {
			return f, true
		}
	}
	return Archivo{}, false
}

func (a *Almacen) contar(tipo string) int {
	n := 0
	for _, f := range a.archivos {
		if f.Tipo == tipo {
			n++
		}
	}
	return n
}

func (a *Almacen) cupo(tipo string) int {
	if tipo == TipoGif {
		return a.lim.MaxGifs
	}
	return a.lim.MaxImagenes
}

// rutaMostrar es el archivo original: la imagen, el GIF (o el MP4 si lo subieron así).
func (a *Almacen) rutaMostrar(f Archivo) string {
	if f.Tipo == TipoImagen {
		return a.ruta(dirImagenes, f.ID+"."+f.Formato)
	}
	return a.ruta(dirGifs, f.ID+"."+f.Formato)
}

// rutaEnvio es lo que se manda por WhatsApp: la imagen, o el MP4 del GIF.
func (a *Almacen) rutaEnvio(f Archivo) string {
	if f.Tipo == TipoImagen {
		return a.rutaMostrar(f)
	}
	return a.ruta(dirGifs, f.ID+".mp4")
}

// escribirMedio guarda el archivo. Para un GIF guarda el original y lo convierte a MP4 (un MP4 subido
// se guarda tal cual).
func (a *Almacen) escribirMedio(ctx context.Context, f Archivo, datos []byte) error {
	if f.Tipo == TipoImagen || f.Formato == "mp4" {
		return escribirAtomico(a.rutaMostrar(f), datos)
	}
	if a.convertir == nil {
		return errors.New("No se pueden subir GIF todavía: falta la conversión a video (ffmpeg). Podés subir el mismo animado como MP4 corto.")
	}
	if err := escribirAtomico(a.rutaMostrar(f), datos); err != nil {
		return err
	}
	tmp := a.ruta(dirGifs, f.ID+sufijoConversion)
	if err := a.convertir(ctx, a.rutaMostrar(f), tmp); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("No se pudo convertir «%s» a video: %v", f.Nombre, err)
	}
	info, err := os.Stat(tmp)
	if err != nil || info.Size() == 0 {
		_ = os.Remove(tmp)
		return fmt.Errorf("La conversión de «%s» no dio ningún resultado.", f.Nombre)
	}
	return os.Rename(tmp, a.rutaEnvio(f))
}

// borrarMedio quita los archivos de disco de un elemento (ignora los que no existen).
func (a *Almacen) borrarMedio(f Archivo) {
	for _, p := range []string{a.rutaMostrar(f), a.rutaEnvio(f), a.ruta(dirGifs, f.ID+sufijoConversion)} {
		_ = os.Remove(p)
	}
}

// detectarFormato mira las primeras bytes del archivo. Devuelve jpg, png, webp, gif, mp4 o "".
func detectarFormato(h []byte) string {
	switch {
	case len(h) >= 3 && h[0] == 0xFF && h[1] == 0xD8 && h[2] == 0xFF:
		return "jpg"
	case len(h) >= 8 && bytes.Equal(h[:8], []byte("\x89PNG\r\n\x1a\n")):
		return "png"
	case len(h) >= 12 && string(h[:4]) == "RIFF" && string(h[8:12]) == "WEBP":
		return "webp"
	case len(h) >= 6 && (string(h[:6]) == "GIF87a" || string(h[:6]) == "GIF89a"):
		return "gif"
	case len(h) >= 12 && string(h[4:8]) == "ftyp" && !marcaNoVideo(string(h[8:12])):
		return "mp4"
	}
	return ""
}

// marcaNoVideo reconoce los contenedores ISO que no son video (fotos HEIC/AVIF), para no aceptarlos
// como MP4.
func marcaNoVideo(marca string) bool {
	switch marca {
	case "heic", "heix", "hevc", "heim", "heis", "mif1", "msf1", "avif", "avis":
		return true
	}
	return false
}

func validarFormato(tipo, formato, etiqueta string) error {
	switch tipo {
	case TipoImagen:
		switch formato {
		case "jpg", "png", "webp":
			return nil
		case "gif":
			return fmt.Errorf("«%s» es un GIF: subilo a la biblioteca de GIF, no a la de imágenes.", etiqueta)
		}
		return fmt.Errorf("«%s» no es una imagen JPEG, PNG o WEBP. Puede ser otro tipo de archivo con la extensión cambiada.", etiqueta)
	case TipoGif:
		if formato == "gif" || formato == "mp4" {
			return nil
		}
		return fmt.Errorf("En la biblioteca de GIF solo se aceptan archivos GIF o MP4 corto. «%s» no es ninguno de los dos.", etiqueta)
	}
	return errors.New("Tipo de archivo desconocido.")
}

// dimensiones lee el ancho y el alto con image.DecodeConfig. WEBP y MP4 no se leen (la biblioteca
// estándar no decodifica WEBP): quedan en 0.
func dimensiones(formato string, datos []byte) (int, int) {
	if formato != "jpg" && formato != "png" && formato != "gif" {
		return 0, 0
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

func nombrePlural(tipo string) string {
	if tipo == TipoGif {
		return "GIF"
	}
	return "imágenes"
}

// etiquetaArchivo deja solo el nombre (sin carpetas ni caracteres de control) para mostrarlo.
func etiquetaArchivo(nombre string) string {
	n := strings.ReplaceAll(nombre, "\\", "/")
	if i := strings.LastIndex(n, "/"); i >= 0 {
		n = n[i+1:]
	}
	var b strings.Builder
	for _, r := range n {
		if !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	s := strings.TrimSpace(b.String())
	if utf8.RuneCountInString(s) > 80 {
		s = string([]rune(s)[:80])
	}
	if s == "" {
		s = "archivo"
	}
	return s
}

// RutaEnvio devuelve el archivo que se manda por WhatsApp: la imagen, o el MP4 de un GIF
// (convertido al subirlo, o el MP4 original). ok=false si no existe o no está listo.
func (a *Almacen) RutaEnvio(id string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, ok := a.buscar(id)
	if !ok {
		return "", false
	}
	p := a.rutaEnvio(f)
	if _, err := os.Stat(p); err != nil {
		return "", false
	}
	return p, true
}

// ErrorCarga devuelve el error de leer comandos.json o archivos.json (nil si todo está bien).
// Mientras haya error no se escribe nada.
func (a *Almacen) ErrorCarga() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.roto
}
