package propios

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxNombreRunes     = 60
	maxDisparoRunes    = 30
	maxPalabrasDisparo = 3
	maxDisparos        = 20
	maxTextos          = 20
	maxTextoRunes      = 500
	maxImagenesComando = 200
	maxGifsComando     = 50
	maxEsperaSegundos  = 3600
)

var (
	reMarcas        = regexp.MustCompile(`\{(\w+)\}`)
	reIDArchivo     = regexp.MustCompile(`^[0-9a-f]{32}$`)
	reemplazoAcento = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	marcasValidas   = map[string]bool{"nombre": true, "objetivo": true, "grupo": true, "bot": true}
)

// plano deja un texto listo para comparar: minúsculas, sin tildes, signos cambiados por espacios y
// espacios simples. "¡Hóla, Juan!" -> "hola juan".
func plano(s string) string {
	s = reemplazoAcento.Replace(strings.ToLower(s))
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// marcaDesconocida devuelve el primer {nombre} de la plantilla que no existe, o "".
func marcaDesconocida(t string) string {
	for _, m := range reMarcas.FindAllStringSubmatch(t, -1) {
		if !marcasValidas[m[1]] {
			return m[1]
		}
	}
	return ""
}

func revisarTexto(t string) error {
	if utf8.RuneCountInString(t) > maxTextoRunes {
		return fmt.Errorf("Un texto no puede tener más de %d caracteres.", maxTextoRunes)
	}
	if m := marcaDesconocida(t); m != "" {
		return fmt.Errorf("No conozco {%s}. Usá {nombre}, {objetivo}, {grupo} o {bot}.", m)
	}
	return nil
}

// normalizarComando limpia y valida un comando sin mirar la biblioteca ni los otros comandos.
// Devuelve una copia con los valores por defecto puestos.
func normalizarComando(c Comando) (Comando, error) {
	n := c
	n.ID = strings.TrimSpace(c.ID)
	n.Nombre = strings.TrimSpace(c.Nombre)
	if n.Nombre == "" {
		return Comando{}, errors.New("Ponele un nombre al comando, para reconocerlo en el panel.")
	}
	if utf8.RuneCountInString(n.Nombre) > maxNombreRunes {
		return Comando{}, fmt.Errorf("El nombre no puede tener más de %d caracteres.", maxNombreRunes)
	}
	n.Tipo = strings.TrimSpace(c.Tipo)
	if n.Tipo == "" {
		n.Tipo = TipoRespuesta
	}
	if n.Tipo != TipoRespuesta && n.Tipo != TipoAccion {
		return Comando{}, errors.New(`El tipo tiene que ser "respuesta" o "accion".`)
	}
	disparos, err := limpiarDisparos(c.Disparos)
	if err != nil {
		return Comando{}, err
	}
	if len(disparos) == 0 && !c.AlEntrar && !c.AlSalir {
		return Comando{}, errors.New("Poné al menos una palabra que dispare el comando, o marcalo como bienvenida o despedida.")
	}
	textos, err := limpiarTextos(c.Textos)
	if err != nil {
		return Comando{}, err
	}
	imagenes, err := limpiarRefs(c.Imagenes, maxImagenesComando, "imágenes")
	if err != nil {
		return Comando{}, err
	}
	gifs, err := limpiarRefs(c.Gifs, maxGifsComando, "GIF")
	if err != nil {
		return Comando{}, err
	}
	n.Disparos, n.Textos, n.Imagenes, n.Gifs = disparos, textos, imagenes, gifs

	n.TextoSinObjetivo = strings.TrimSpace(c.TextoSinObjetivo)
	if n.TextoSinObjetivo != "" {
		if err := revisarTexto(n.TextoSinObjetivo); err != nil {
			return Comando{}, err
		}
		if strings.Contains(n.TextoSinObjetivo, "{objetivo}") {
			return Comando{}, errors.New("El texto para cuando no hay objetivo no puede usar {objetivo}.")
		}
	}
	if c.PideObjetivo && n.TextoSinObjetivo == "" {
		return Comando{}, errors.New("Si el comando pide objetivo, escribí qué responde cuando nadie es mencionado.")
	}
	if n.Tipo == TipoAccion && len(textos) == 0 {
		return Comando{}, errors.New("Una acción necesita al menos una frase.")
	}
	if n.Tipo == TipoRespuesta && len(textos) == 0 && len(imagenes) == 0 && len(gifs) == 0 {
		return Comando{}, errors.New("Una respuesta necesita un texto o una imagen.")
	}
	switch {
	case c.EsperaSegundos < 0 || c.EsperaSegundos > maxEsperaSegundos:
		return Comando{}, fmt.Errorf("La espera tiene que estar entre 0 y %d segundos (0 usa el valor por defecto, %d).", maxEsperaSegundos, esperaPorDefecto)
	case c.EsperaSegundos == 0:
		n.EsperaSegundos = esperaPorDefecto
	}
	return n, nil
}

func limpiarDisparos(in []string) ([]string, error) {
	out := []string{}
	for _, d := range in {
		s := strings.Join(strings.Fields(strings.ToLower(d)), " ")
		if s == "" {
			continue
		}
		if utf8.RuneCountInString(s) > maxDisparoRunes {
			return nil, fmt.Errorf("La palabra «%s» es demasiado larga (máximo %d caracteres).", s, maxDisparoRunes)
		}
		k := plano(s)
		if k == "" {
			return nil, fmt.Errorf("«%s» no tiene letras ni números.", s)
		}
		if len(strings.Fields(k)) > maxPalabrasDisparo {
			return nil, fmt.Errorf("«%s» tiene más de %d palabras.", s, maxPalabrasDisparo)
		}
		if slices.ContainsFunc(out, func(x string) bool { return plano(x) == k }) {
			continue
		}
		out = append(out, s)
		if len(out) > maxDisparos {
			return nil, fmt.Errorf("Un comando puede tener hasta %d palabras para disparar.", maxDisparos)
		}
	}
	return out, nil
}

func limpiarTextos(in []string) ([]string, error) {
	out := []string{}
	for _, t := range in {
		t = strings.TrimSpace(strings.ReplaceAll(t, "\r", ""))
		if t == "" {
			continue
		}
		if err := revisarTexto(t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if len(out) > maxTextos {
		return nil, fmt.Errorf("Un comando puede tener hasta %d textos.", maxTextos)
	}
	return out, nil
}

func limpiarRefs(in []string, max int, nombre string) ([]string, error) {
	out := []string{}
	for _, id := range in {
		id = strings.TrimSpace(id)
		if id == "" || slices.Contains(out, id) {
			continue
		}
		out = append(out, id)
	}
	if len(out) > max {
		return nil, fmt.Errorf("Un comando puede usar hasta %d %s.", max, nombre)
	}
	return out, nil
}

// chequearChoques mira si los disparos activos de n chocan con los de otros comandos activos (de
// distinto ID) o con los reservados del bot. Si n no está activo, no hay nada que chequear.
// reservados puede ser nil.
func chequearChoques(lista []Comando, n Comando, reservados map[string]bool) error {
	if !n.Activo {
		return nil
	}
	mios := map[string]string{}
	for _, d := range n.Disparos {
		k := plano(d)
		if reservados[k] {
			return fmt.Errorf("«%s» es una palabra fija del bot; elegí otra.", d)
		}
		mios[k] = d
	}
	for _, o := range lista {
		if o.ID == n.ID || !o.Activo {
			continue
		}
		for _, d := range o.Disparos {
			if _, ok := mios[plano(d)]; ok {
				return fmt.Errorf("«%s» ya lo usa el comando «%s».", d, o.Nombre)
			}
		}
	}
	return nil
}

func formatoValido(f Archivo) bool {
	switch f.Tipo {
	case TipoImagen:
		return f.Formato == "jpg" || f.Formato == "png" || f.Formato == "webp"
	case TipoGif:
		return f.Formato == "gif" || f.Formato == "mp4"
	}
	return false
}

func tiposPorID(arch []Archivo) map[string]string {
	m := make(map[string]string, len(arch))
	for _, f := range arch {
		m[f.ID] = f.Tipo
	}
	return m
}

// verificarRefs exige que las imágenes y GIF del comando existan en la biblioteca (al guardar).
func verificarRefs(c Comando, tipos map[string]string) error {
	for _, id := range c.Imagenes {
		if tipos[id] != TipoImagen {
			return errors.New("Una de las imágenes ya no está en la biblioteca. Sacala del comando.")
		}
	}
	for _, id := range c.Gifs {
		if tipos[id] != TipoGif {
			return errors.New("Uno de los GIF ya no está en la biblioteca. Sacalo del comando.")
		}
	}
	return nil
}

// filtrarRefs quita las referencias a archivos que no están (al cargar, sin quejarse).
func filtrarRefs(c Comando, tipos map[string]string) Comando {
	c.Imagenes = slices.DeleteFunc(slices.Clone(c.Imagenes), func(id string) bool { return tipos[id] != TipoImagen })
	c.Gifs = slices.DeleteFunc(slices.Clone(c.Gifs), func(id string) bool { return tipos[id] != TipoGif })
	return c
}
