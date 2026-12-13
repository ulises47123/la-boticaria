package respaldo

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const nombreManifiesto = "manifiesto.json"

// Tamaños máximos de lo que se extrae del zip. Los JSON tienen 4 MB; las imágenes y GIF, un tope
// holgado: los cupos exactos de propios los revisa propios al preparar la importación.
const (
	maxJSON  = 4 << 20
	maxMedio = 8 << 20
)

// reNueva es la lista cerrada de entradas del formato 2. Cualquier otra (sesion.db, ../x, carpetas
// extra, rutas absolutas) rechaza el zip entero.
var reNueva = regexp.MustCompile(`^(manifiesto\.json|bot/config\.json|ia/ia\.json|ayuda/ayuda\.json|juegos/ajustes\.json|juegos/economia\.json|propios/comandos\.json|propios/archivos\.json|propios/imagenes/[0-9a-f]{32}\.(jpg|png|webp)|propios/gifs/[0-9a-f]{32}\.(gif|mp4)|rag/rag\.json|rag/fuentes\.json|rag/textos/[0-9a-f]+\.txt|recordatorios/recordatorios\.json)$`)

// reLegada es el formato 1: el zip viejo de comandos propios, con las entradas en la raíz.
var reLegada = regexp.MustCompile(`^(comandos\.json|archivos\.json|imagenes/[0-9a-f]{32}\.(jpg|png|webp)|gifs/[0-9a-f]{32}\.(gif|mp4))$`)

// archivosDeParte son los archivos que tiene que traer cada parte listada en el manifiesto.
var archivosDeParte = map[string][]string{
	ParteBot:           {"bot/config.json"},
	ParteIA:            {"ia/ia.json"},
	ParteAyuda:         {"ayuda/ayuda.json"},
	ParteJuegos:        {"juegos/ajustes.json"},
	ParteEconomia:      {"juegos/economia.json"},
	PartePropios:       {"propios/comandos.json", "propios/archivos.json"},
	ParteRAG:           {"rag/rag.json", "rag/fuentes.json"},
	ParteRecordatorios: {archivoRecordatorios},
}

// parteDe devuelve la parte a la que pertenece un archivo interno ("" para el manifiesto).
func parteDe(nombre string) string {
	switch {
	case strings.HasPrefix(nombre, "propios/"):
		return PartePropios
	case strings.HasPrefix(nombre, prefijoRAG):
		return ParteRAG
	case nombre == archivoRecordatorios:
		return ParteRecordatorios
	case nombre == "bot/config.json":
		return ParteBot
	case nombre == "ia/ia.json":
		return ParteIA
	case nombre == "ayuda/ayuda.json":
		return ParteAyuda
	case nombre == "juegos/ajustes.json":
		return ParteJuegos
	case nombre == "juegos/economia.json":
		return ParteEconomia
	}
	return ""
}

// respaldoLeido es un zip ya revisado: su manifiesto y sus archivos extraídos en dir, con los nombres
// internos (por ejemplo dir/bot/config.json y dir/propios/imagenes/...).
type respaldoLeido struct {
	man Manifiesto
	dir string
}

func (l *respaldoLeido) tiene(parte string) bool {
	return slices.Contains(l.man.Partes, parte)
}

func (l *respaldoLeido) leer(nombre string) ([]byte, error) {
	datos, err := os.ReadFile(filepath.Join(l.dir, filepath.FromSlash(nombre)))
	if err != nil {
		return nil, pedido("No pude leer «%s» del respaldo.", nombre)
	}
	return datos, nil
}

// leerRespaldo abre el zip y lo revisa por completo: nombres de la lista cerrada, sin repetidos ni
// enlaces, manifiesto con un formato que se conoce, partes conocidas y con sus archivos, y ningún archivo
// suelto fuera de sus partes. Extrae todo en dir. Cualquier problema es un *Error 400.
func leerRespaldo(ruta, dir string) (*respaldoLeido, error) {
	zr, err := zip.OpenReader(ruta)
	if err != nil {
		return nil, pedido("El archivo no es un respaldo de La boticaria (no se puede abrir como zip).")
	}
	defer zr.Close()

	legado := true
	tieneComandos := false
	for _, e := range zr.File {
		if e.Name == nombreManifiesto {
			legado = false
		}
		if e.Name == "comandos.json" {
			tieneComandos = true
		}
	}
	if legado && !tieneComandos {
		return nil, pedido("No parece un respaldo de La boticaria: falta manifiesto.json.")
	}

	// Primero se revisan todos los nombres; recién después se extrae algo.
	internos := make([]string, 0, len(zr.File))
	vistos := map[string]bool{}
	for _, e := range zr.File {
		interno := e.Name
		if legado {
			if !reLegada.MatchString(e.Name) {
				return nil, pedido("El respaldo trae un archivo que no corresponde («%s»). No se importó nada.", e.Name)
			}
			interno = "propios/" + e.Name
		} else if !reNueva.MatchString(e.Name) {
			return nil, pedido("El respaldo trae un archivo que no corresponde («%s»). No se importó nada.", e.Name)
		}
		if !e.Mode().IsRegular() {
			return nil, pedido("El respaldo trae un elemento que no es un archivo («%s»). No se importó nada.", e.Name)
		}
		if vistos[interno] {
			return nil, pedido("El respaldo repite el archivo «%s».", e.Name)
		}
		vistos[interno] = true
		internos = append(internos, interno)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	for i, e := range zr.File {
		max := int64(maxJSON)
		if strings.HasPrefix(internos[i], "propios/imagenes/") || strings.HasPrefix(internos[i], "propios/gifs/") {
			max = maxMedio
		}
		if err := extraer(e, filepath.Join(dir, filepath.FromSlash(internos[i])), max); err != nil {
			return nil, err
		}
	}

	man := Manifiesto{Formato: 1, Partes: []string{PartePropios}}
	if !legado {
		datos, err := os.ReadFile(filepath.Join(dir, nombreManifiesto))
		if err != nil {
			return nil, pedido("No pude leer manifiesto.json del respaldo.")
		}
		if err := json.Unmarshal(datos, &man); err != nil {
			return nil, pedido("El manifiesto del respaldo no se entiende (%v).", err)
		}
		if man.Formato > FormatoActual {
			return nil, pedido("Este respaldo es de una versión más nueva de la app. Actualizá La boticaria para importarlo.")
		}
		if man.Formato != FormatoActual {
			return nil, pedido("El formato del respaldo (%d) no se reconoce.", man.Formato)
		}
	}
	for _, p := range man.Partes {
		if !esParte(p) {
			return nil, pedido("El respaldo trae una parte que no conozco («%s»).", p)
		}
	}
	for _, interno := range internos {
		if interno == nombreManifiesto {
			continue
		}
		if !slices.Contains(man.Partes, parteDe(interno)) {
			return nil, pedido("El respaldo trae «%s», que no corresponde a ninguna de sus partes. No se importó nada.", interno)
		}
	}
	for _, p := range man.Partes {
		for _, f := range archivosDeParte[p] {
			if !vistos[f] {
				return nil, pedido("Al respaldo le falta «%s», que hace falta para «%s».", f, nombresPartes[p])
			}
		}
	}
	return &respaldoLeido{man: man, dir: dir}, nil
}

// extraer copia una entrada del zip a destino, con tope de tamaño (el zip puede mentir sobre su tamaño).
func extraer(e *zip.File, destino string, max int64) error {
	rc, err := e.Open()
	if err != nil {
		return pedido("No pude abrir «%s» del respaldo (¿está dañado?).", e.Name)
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
		return pedido("No pude leer «%s» del respaldo (¿está dañado?).", e.Name)
	}
	if n > max {
		return pedido("«%s» es demasiado grande para un respaldo.", e.Name)
	}
	return nil
}

// cantidad arma "1 administrador" o "3 administradores".
func cantidad(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}
