package ayuda

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// ErrConfiguracion envuelve todos los errores de Validar y Guardar.
var ErrConfiguracion = errors.New("configuración de ayuda inválida")

const archivoConfig = "ayuda.json"

// Banner es el banner del mensaje. Archivo es el id de un archivo de la biblioteca de propios; este
// paquete solo guarda el id, no abre el archivo.
type Banner struct {
	Tipo    string `json:"tipo"`
	Archivo string `json:"archivo"`
}

// Mostrar dice qué datos dinámicos aparecen en el bloque de información.
type Mostrar struct {
	Nombre           bool `json:"nombre"`
	Version          bool `json:"version"`
	Estado           bool `json:"estado"`
	EncendidoDesde   bool `json:"encendido_desde"`
	TiempoEncendido  bool `json:"tiempo_encendido"`
	CantidadComandos bool `json:"cantidad_comandos"`
}

// EstilosConf es el estilo (id de estilos.json) de cada parte del mensaje, y cómo tratar los acentos.
type EstilosConf struct {
	Titulo        string `json:"titulo"`
	Categorias    string `json:"categorias"`
	Descripciones string `json:"descripciones"`
	Informacion   string `json:"informacion"`
	Pie           string `json:"pie"`
	Acentos       string `json:"acentos"`
}

// Enlace es la línea de guía que va al final del mensaje.
type Enlace struct {
	Activo bool   `json:"activo"`
	URL    string `json:"url"`
	Texto  string `json:"texto"`
}

// Configuracion es lo que se guarda en ayuda.json. Usar Predeterminada() como punto de partida.
type Configuracion struct {
	Activo               bool        `json:"activo"`
	Banner               Banner      `json:"banner"`
	Titulo               string      `json:"titulo"`
	Saludo               string      `json:"saludo"`
	Pie                  string      `json:"pie"`
	Mostrar              Mostrar     `json:"mostrar"`
	Estilos              EstilosConf `json:"estilos"`
	ComandosFormato      string      `json:"comandos_formato"`
	Distribucion         string      `json:"distribucion"`
	DescripcionMax       int         `json:"descripcion_max"`
	DescripcionesFormato string      `json:"descripciones_formato"`
	Alias                string      `json:"alias"`
	CategoriasOrden      []string    `json:"categorias_orden"`
	CategoriasOcultas    []string    `json:"categorias_ocultas"`
	Enlace               Enlace      `json:"enlace"`
	LimiteCaracteres     int         `json:"limite_caracteres"`
	// Version del archivo: sirve para pasar una sola vez los valores de fábrica viejos a los nuevos.
	Version int `json:"version_config"`
}

// versionConfig 2: el límite de fábrica pasó de 1000 a 2000.
const versionConfig = 2

// migrarLimite pasa a 2000 un 1000 guardado cuando ese era el valor de fábrica. Desde la versión 2,
// un 1000 lo eligió el usuario y se respeta. Devuelve si el archivo era de una versión anterior.
func migrarLimite(c *Configuracion) bool {
	if c.Version >= versionConfig {
		return false
	}
	if c.LimiteCaracteres == 1000 {
		c.LimiteCaracteres = 2000
	}
	c.Version = versionConfig
	return true
}

// Predeterminada devuelve la configuración de fábrica.
func Predeterminada() Configuracion {
	return Configuracion{
		Activo:  true,
		Banner:  Banner{Tipo: "ninguno"},
		Titulo:  "Ayuda de {bot}",
		Mostrar: Mostrar{Version: true, TiempoEncendido: true},
		Estilos: EstilosConf{
			Titulo: "sans_negrita", Categorias: "normal", Descripciones: "normal",
			Informacion: "normal", Pie: "normal", Acentos: "dejar",
		},
		ComandosFormato:      "normal",
		Distribucion:         "amplia",
		DescripcionMax:       descDefecto,
		DescripcionesFormato: "cursiva",
		Alias:                "uno",
		CategoriasOrden:      []string{},
		CategoriasOcultas:    []string{},
		Enlace: Enlace{
			Activo: true,
			URL:    "https://ulises47123.github.io/la-boticaria-web/",
			Texto:  "Guía y descargas:",
		},
		LimiteCaracteres: 2000,
		Version:          versionConfig,
	}
}

// Almacen guarda la configuración en <dir>/ayuda.json. Escritura atómica y candado. Si el archivo
// está roto, Abrir devuelve los valores por defecto junto con el error y no se guarda nada hasta
// corregirlo y llamar a Recargar: así no se pisa lo que el usuario editó a mano.
type Almacen struct {
	ruta string
	mu   sync.Mutex
	cfg  Configuracion
	roto error
}

// Abrir prepara la carpeta y lee ayuda.json. Si no existe, lo crea con los valores por defecto.
func Abrir(dir string) (*Almacen, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("ayuda: no pude crear %s: %v", dir, err)
	}
	a := &Almacen{ruta: filepath.Join(dir, archivoConfig), cfg: Predeterminada()}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a, a.leer()
}

// Config devuelve una copia de la configuración actual.
func (a *Almacen) Config() Configuracion {
	a.mu.Lock()
	defer a.mu.Unlock()
	return clonar(a.cfg)
}

// Decodificar lee un ayuda.json ajeno (por ejemplo, de un respaldo): completa lo que el JSON no trae con
// los valores por defecto, migra los estilos retirados y valida. No guarda nada.
func Decodificar(datos []byte) (Configuracion, error) {
	c := Predeterminada()
	c.Version = 0 // un archivo sin versión es de antes
	if err := json.Unmarshal(datos, &c); err != nil {
		return Configuracion{}, fmt.Errorf("no es un JSON válido (%v)", err)
	}
	migrarEstilos(&c)
	migrarLimite(&c)
	if err := Validar(c); err != nil {
		return Configuracion{}, err
	}
	return c, nil
}

// Guardar valida y escribe la configuración. Si algo no es válido, devuelve el error (wrap de
// ErrConfiguracion) y no cambia nada.
func (a *Almacen) Guardar(c Configuracion) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.roto != nil {
		return fmt.Errorf("ayuda: no se guarda nada mientras ayuda.json tenga un error (%v). Corregilo y llamá a Recargar.", a.roto)
	}
	if err := Validar(c); err != nil {
		return err
	}
	c.Version = versionConfig
	if err := escribirConfig(a.ruta, c); err != nil {
		return err
	}
	a.cfg = clonar(c)
	return nil
}

// ErrorCarga devuelve el error con el que se abrió ayuda.json (JSON roto, valores inválidos); nil si está bien.
func (a *Almacen) ErrorCarga() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.roto
}

// Recargar vuelve a leer ayuda.json (por ejemplo, después de editarlo a mano).
func (a *Almacen) Recargar() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.leer()
}

func (a *Almacen) leer() error {
	datos, err := os.ReadFile(a.ruta)
	if errors.Is(err, fs.ErrNotExist) {
		a.roto = nil
		a.cfg = Predeterminada()
		return escribirConfig(a.ruta, a.cfg)
	}
	if err != nil {
		a.roto = fmt.Errorf("no pude leer %s: %v", archivoConfig, err)
		return a.roto
	}
	c := Predeterminada()
	c.Version = 0
	if err := json.Unmarshal(datos, &c); err != nil {
		a.roto = fmt.Errorf("%s tiene un error de JSON (%v)", archivoConfig, err)
		return fmt.Errorf("ayuda: %v; se usan los valores por defecto", a.roto)
	}
	migrarEstilos(&c)
	viejo := migrarLimite(&c)
	if err := Validar(c); err != nil {
		a.roto = fmt.Errorf("%s no es válido: %w", archivoConfig, err)
		return fmt.Errorf("ayuda: %w; se usan los valores por defecto", a.roto)
	}
	a.roto = nil
	a.cfg = c
	if viejo {
		// deja la marca; si no se puede escribir, se reintenta en la próxima apertura
		if err := escribirConfig(a.ruta, c); err != nil {
			log.Printf("[ayuda] %v", err)
		}
	}
	return nil
}

func escribirConfig(ruta string, c Configuracion) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(c); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(ruta), archivoConfig+".*.tmp")
	if err != nil {
		return fmt.Errorf("ayuda: no pude guardar %s: %v", archivoConfig, err)
	}
	nombre := tmp.Name()
	_, err = tmp.Write(buf.Bytes())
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
		return fmt.Errorf("ayuda: no pude guardar %s: %v", archivoConfig, err)
	}
	return nil
}

const (
	descDefecto = 70
	descMinimo  = 30
	descMaximo  = 160
)

// migrarEstilo convierte los ids retirados (script) en "normal", para que una configuración guardada
// con ese estilo no dé error.
func migrarEstilo(id string) string {
	if id == "script" {
		return "normal"
	}
	return id
}

func migrarEstilos(c *Configuracion) {
	c.Estilos.Titulo = migrarEstilo(c.Estilos.Titulo)
	c.Estilos.Categorias = migrarEstilo(c.Estilos.Categorias)
	c.Estilos.Descripciones = migrarEstilo(c.Estilos.Descripciones)
	c.Estilos.Informacion = migrarEstilo(c.Estilos.Informacion)
	c.Estilos.Pie = migrarEstilo(c.Estilos.Pie)
}

var (
	reComodin         = regexp.MustCompile(`\{[^{}]*\}`)
	reIDArchivoBanner = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,80}$`)
	comodinesValidos  = []string{"{bot}", "{version}", "{prefijo}", "{estado}", "{encendido}", "{tiempo}", "{comandos}"}
)

// Validar revisa todos los campos. Devuelve un error con todos los problemas, o nil.
func Validar(c Configuracion) error {
	var errs []string
	mal := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }

	if !slices.Contains([]string{"ninguno", "imagen", "gif"}, c.Banner.Tipo) {
		mal("banner.tipo %q no es ninguno, imagen o gif", c.Banner.Tipo)
	}
	if c.Banner.Archivo != "" && !reIDArchivoBanner.MatchString(c.Banner.Archivo) {
		mal("banner.archivo tiene caracteres no válidos")
	}
	if c.Banner.Tipo != "ninguno" && c.Banner.Archivo == "" {
		mal("banner.archivo es obligatorio cuando banner.tipo es %s", c.Banner.Tipo)
	}
	if strings.TrimSpace(c.Titulo) == "" {
		mal("titulo no puede estar vacío")
	}
	if utf8.RuneCountInString(c.Titulo) > 200 {
		mal("titulo pasa de 200 caracteres")
	}
	if utf8.RuneCountInString(c.Saludo) > 1000 {
		mal("saludo pasa de 1000 caracteres")
	}
	if utf8.RuneCountInString(c.Pie) > 1000 {
		mal("pie pasa de 1000 caracteres")
	}
	for campo, texto := range map[string]string{"titulo": c.Titulo, "saludo": c.Saludo, "pie": c.Pie} {
		for _, k := range reComodin.FindAllString(texto, -1) {
			if !slices.Contains(comodinesValidos, k) {
				mal("%s usa el comodín desconocido %s", campo, k)
			}
		}
	}
	est := []struct{ nombre, valor string }{
		{"estilos.titulo", c.Estilos.Titulo}, {"estilos.categorias", c.Estilos.Categorias},
		{"estilos.descripciones", c.Estilos.Descripciones}, {"estilos.informacion", c.Estilos.Informacion},
		{"estilos.pie", c.Estilos.Pie},
	}
	for _, e := range est {
		if !estiloValido(e.valor) {
			mal("%s: estilo desconocido %q", e.nombre, e.valor)
		}
	}
	if c.Estilos.Acentos != "dejar" && c.Estilos.Acentos != "combinar" {
		mal("estilos.acentos debe ser dejar o combinar")
	}
	if !slices.Contains([]string{"normal", "monoespaciado"}, c.ComandosFormato) {
		mal("comandos_formato debe ser normal o monoespaciado")
	}
	if !slices.Contains([]string{"amplia", "compacta"}, c.Distribucion) {
		mal("distribucion debe ser amplia o compacta")
	}
	if c.DescripcionMax < descMinimo || c.DescripcionMax > descMaximo {
		mal("descripcion_max debe estar entre %d y %d (es %d)", descMinimo, descMaximo, c.DescripcionMax)
	}
	if !slices.Contains([]string{"cursiva", "normal", "cita"}, c.DescripcionesFormato) {
		mal("descripciones_formato debe ser cursiva, normal o cita")
	}
	if !slices.Contains([]string{"ninguno", "uno", "todos"}, c.Alias) {
		mal("alias debe ser ninguno, uno o todos")
	}
	validarCategorias("categorias_orden", c.CategoriasOrden, &errs)
	validarCategorias("categorias_ocultas", c.CategoriasOcultas, &errs)
	if c.Enlace.Activo && !urlValida(c.Enlace.URL) {
		mal("enlace.url debe ser una dirección http o https sin espacios")
	}
	if utf8.RuneCountInString(c.Enlace.Texto) > 100 {
		mal("enlace.texto pasa de 100 caracteres")
	}
	if c.LimiteCaracteres < 300 || c.LimiteCaracteres > 4000 {
		mal("limite_caracteres debe estar entre 300 y 4000 (es %d)", c.LimiteCaracteres)
	}
	if len(errs) > 0 {
		return fmt.Errorf("%w: %s", ErrConfiguracion, strings.Join(errs, "; "))
	}
	return nil
}

func validarCategorias(campo string, ids []string, errs *[]string) {
	vistos := map[string]bool{}
	for _, id := range ids {
		switch {
		case !esCategoria(id):
			*errs = append(*errs, fmt.Sprintf("%s: categoría desconocida %q", campo, id))
		case vistos[id]:
			*errs = append(*errs, fmt.Sprintf("%s: la categoría %q aparece dos veces", campo, id))
		}
		vistos[id] = true
	}
}

func urlValida(u string) bool {
	if strings.ContainsAny(u, " \t\n") || len(u) > 300 {
		return false
	}
	return strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://")
}

// normalizar arregla en silencio lo que no es válido (usa el valor por defecto) para que Generar
// nunca falle con una configuración a medias. Guardar no lo usa: ahí se rechaza.
func normalizar(c Configuracion) Configuracion {
	d := Predeterminada()
	c = clonar(c)
	migrarEstilos(&c)
	if c.DescripcionMax == 0 {
		c.DescripcionMax = descDefecto
	}
	c.DescripcionMax = min(max(c.DescripcionMax, descMinimo), descMaximo)
	if !slices.Contains([]string{"cursiva", "normal", "cita"}, c.DescripcionesFormato) {
		c.DescripcionesFormato = d.DescripcionesFormato
	}
	if strings.TrimSpace(c.Titulo) == "" {
		c.Titulo = d.Titulo
	}
	if !slices.Contains([]string{"ninguno", "imagen", "gif"}, c.Banner.Tipo) || c.Banner.Archivo == "" || !reIDArchivoBanner.MatchString(c.Banner.Archivo) {
		c.Banner = Banner{Tipo: "ninguno"}
	}
	campos := []struct {
		valor   *string
		defecto string
	}{
		{&c.Estilos.Titulo, d.Estilos.Titulo}, {&c.Estilos.Categorias, d.Estilos.Categorias},
		{&c.Estilos.Descripciones, d.Estilos.Descripciones}, {&c.Estilos.Informacion, d.Estilos.Informacion},
		{&c.Estilos.Pie, d.Estilos.Pie},
	}
	for _, f := range campos {
		if !estiloValido(*f.valor) {
			*f.valor = f.defecto
		}
	}
	if c.Estilos.Acentos != "combinar" {
		c.Estilos.Acentos = "dejar"
	}
	if !slices.Contains([]string{"normal", "monoespaciado"}, c.ComandosFormato) {
		c.ComandosFormato = d.ComandosFormato
	}
	if !slices.Contains([]string{"amplia", "compacta"}, c.Distribucion) {
		c.Distribucion = d.Distribucion
	}
	if !slices.Contains([]string{"ninguno", "uno", "todos"}, c.Alias) {
		c.Alias = d.Alias
	}
	c.CategoriasOrden = filtrarCategorias(c.CategoriasOrden)
	c.CategoriasOcultas = filtrarCategorias(c.CategoriasOcultas)
	if c.Enlace.Activo && !urlValida(c.Enlace.URL) {
		c.Enlace.Activo = false
	}
	switch {
	case c.LimiteCaracteres == 0:
		c.LimiteCaracteres = d.LimiteCaracteres
	case c.LimiteCaracteres < 300:
		c.LimiteCaracteres = 300
	case c.LimiteCaracteres > 4000:
		c.LimiteCaracteres = 4000
	}
	return c
}

func filtrarCategorias(ids []string) []string {
	out := []string{}
	for _, id := range ids {
		if esCategoria(id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func clonar(c Configuracion) Configuracion {
	c.CategoriasOrden = append([]string{}, c.CategoriasOrden...)
	c.CategoriasOcultas = append([]string{}, c.CategoriasOcultas...)
	return c
}
