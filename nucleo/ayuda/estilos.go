package ayuda

import (
	_ "embed"
	"encoding/json"
	"strings"
	"unicode"
)

// estilos.json son los 7 estilos Unicode verificados (ver investigacion/ayuda). Se incluye en el
// paquete con go:embed para que no dependa de ninguna carpeta del disco.
//
//go:embed estilos.json
var estilosJSON []byte

type estilo struct {
	id, nombre, uso, riesgo string
	mayus, minus            []rune
	digitos                 []rune
	excepciones             map[rune]string
}

type estiloJSON struct {
	ID          string            `json:"id"`
	Nombre      string            `json:"nombre"`
	UsoSugerido string            `json:"uso_sugerido"`
	Riesgo      string            `json:"riesgo"`
	Mayus       string            `json:"mayus"`
	Minus       string            `json:"minus"`
	Digitos     string            `json:"digitos"`
	Excepciones map[string]string `json:"excepciones"`
}

var (
	listaEstilos []estilo
	porIDEstilo  = map[string]*estilo{}
)

func init() {
	var crudos []estiloJSON
	if err := json.Unmarshal(estilosJSON, &crudos); err != nil {
		panic("ayuda: estilos.json no se puede leer: " + err.Error())
	}
	for _, c := range crudos {
		e := estilo{
			id: c.ID, nombre: c.Nombre, uso: c.UsoSugerido, riesgo: c.Riesgo,
			mayus: []rune(c.Mayus), minus: []rune(c.Minus), digitos: []rune(c.Digitos),
			excepciones: map[rune]string{},
		}
		if len(e.mayus) != 26 || len(e.minus) != 26 || (len(e.digitos) != 0 && len(e.digitos) != 10) {
			panic("ayuda: estilo " + c.ID + " con cantidad de caracteres incorrecta")
		}
		for k, v := range c.Excepciones {
			if r := []rune(k); len(r) == 1 {
				e.excepciones[r[0]] = v
			}
		}
		listaEstilos = append(listaEstilos, e)
	}
	for i := range listaEstilos {
		porIDEstilo[listaEstilos[i].id] = &listaEstilos[i]
	}
}

// acentuadas: letra precompuesta -> (letra base, marca combinante). Solo latinas comunes en español.
var acentuadas = func() map[rune][2]rune {
	m := map[rune][2]rune{}
	add := func(marca rune, bases, letras string) {
		br, lr := []rune(bases), []rune(letras)
		for i := range lr {
			m[lr[i]] = [2]rune{br[i], marca}
		}
	}
	add(0x301, "aeiouAEIOU", "áéíóúÁÉÍÓÚ")
	add(0x300, "aeiouAEIOU", "àèìòùÀÈÌÒÙ")
	add(0x302, "aeiouAEIOU", "âêîôûÂÊÎÔÛ")
	add(0x308, "aeiouAEIOU", "äëïöüÄËÏÖÜ")
	add(0x303, "nN", "ñÑ")
	add(0x327, "cC", "çÇ")
	return m
}()

// EstiloInfo describe un estilo para el panel.
type EstiloInfo struct {
	ID          string
	Nombre      string
	UsoSugerido string
	Riesgo      string
	Muestra     string // "Ayuda" escrito con el estilo
}

// Estilos devuelve los 7 estilos en su orden, con una muestra de cada uno.
func Estilos() []EstiloInfo {
	out := make([]EstiloInfo, 0, len(listaEstilos))
	for _, e := range listaEstilos {
		out = append(out, EstiloInfo{
			ID: e.id, Nombre: e.nombre, UsoSugerido: e.uso, Riesgo: e.riesgo,
			Muestra: Estilizar("Ayuda", e.id),
		})
	}
	return out
}

// limiteCirculado: el estilo circulado ocupa casi el doble de ancho; un texto con más letras que esto
// se muestra sin estilo (todo o nada).
const limiteCirculado = 12

// superaLimite dice si el estilo no se aplica al texto por ser demasiado largo.
func superaLimite(texto, idEstilo string) bool {
	if idEstilo != "circulado" {
		return false
	}
	n := 0
	for _, r := range texto {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n > limiteCirculado
}

// estiloValido dice si el id existe en estilos.json.
func estiloValido(id string) bool {
	_, ok := porIDEstilo[id]
	return ok
}

// Estilizar convierte letra a letra el texto al estilo indicado, con acentos = "dejar" (las letras
// acentuadas y la ñ no se tocan). Lo que el estilo no cubre queda igual. Un id desconocido devuelve
// el texto sin cambios.
func Estilizar(texto, idEstilo string) string {
	return EstilizarAcentos(texto, idEstilo, "dejar")
}

// EstilizarAcentos es Estilizar con la opción de acentos: "dejar" (por defecto en cualquier otro
// valor) o "combinar" (la letra base se estiliza y la marca combinante queda detrás).
func EstilizarAcentos(texto, idEstilo, acentos string) string {
	e, ok := porIDEstilo[idEstilo]
	if !ok || superaLimite(texto, idEstilo) {
		return texto
	}
	rs := []rune(texto)
	var b strings.Builder
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		j := i + 1
		for j < len(rs) && esCombinante(rs[j]) {
			j++
		}
		marcas := rs[i+1 : j]
		base, marcaPre, precompuesta := r, rune(0), false
		if ap, ok := acentuadas[r]; ok {
			base, marcaPre, precompuesta = ap[0], ap[1], true
		}
		if len(marcas) > 0 || precompuesta {
			if acentos == "combinar" && esLetraAscii(base) {
				s, _ := e.letra(base)
				b.WriteString(s)
				if precompuesta {
					b.WriteRune(marcaPre)
				}
				for _, m := range marcas {
					b.WriteRune(m)
				}
			} else {
				b.WriteString(string(rs[i:j]))
			}
			i = j - 1
			continue
		}
		if s, ok := e.letra(r); ok {
			b.WriteString(s)
		} else if r >= '0' && r <= '9' && len(e.digitos) == 10 {
			b.WriteRune(e.digitos[r-'0'])
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// letra devuelve la versión estilizada de una letra ASCII (o de un símbolo excepcional).
func (e *estilo) letra(r rune) (string, bool) {
	if s, ok := e.excepciones[r]; ok {
		return s, true
	}
	switch {
	case r >= 'a' && r <= 'z':
		return string(e.minus[r-'a']), true
	case r >= 'A' && r <= 'Z':
		return string(e.mayus[r-'A']), true
	}
	return "", false
}

func esCombinante(r rune) bool { return r >= 0x300 && r <= 0x36F }

// acentuada dice si r es una letra precompuesta de acentuadas (se deja sin convertir con "dejar").
func acentuada(r rune) bool {
	_, ok := acentuadas[r]
	return ok
}

func esLetraAscii(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }

// estilizarPalabras parte el texto en palabras y estiliza cada una, salvo las que no se tocan:
// URLs, menciones (@...) y comandos (empiezan con el prefijo, o con `prefijo).
func estilizarPalabras(texto, idEstilo, acentos, prefijo string) []string {
	palabras := strings.Fields(texto)
	if idEstilo == "normal" {
		return palabras
	}
	var sinProteger []string
	for _, w := range palabras {
		if !protegida(w, prefijo) {
			sinProteger = append(sinProteger, w)
		}
	}
	if superaLimite(strings.Join(sinProteger, " "), idEstilo) {
		return palabras
	}
	for i, w := range palabras {
		if !protegida(w, prefijo) {
			palabras[i] = EstilizarAcentos(w, idEstilo, acentos)
		}
	}
	return palabras
}

// protegida dice si una palabra nunca se estiliza ni se parte: URL, mención o comando.
func protegida(w, prefijo string) bool {
	if strings.Contains(w, "://") || strings.HasPrefix(w, "@") {
		return true
	}
	if prefijo != "" && (strings.HasPrefix(w, prefijo) || strings.HasPrefix(w, "`"+prefijo)) {
		return true
	}
	return strings.HasPrefix(w, "`") || strings.HasPrefix(w, "· ")
}
