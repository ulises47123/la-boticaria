package rag

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kljensen/snowball/spanish"
	"golang.org/x/text/unicode/norm"
)

// stopwords son las palabras vacías de Soledad: artículos, preposiciones, saludos y verbos muy comunes.
var stopwords = map[string]bool{
	"de": true, "la": true, "el": true, "en": true, "y": true, "a": true, "los": true, "las": true, "un": true,
	"una": true, "que": true, "es": true, "por": true, "con": true, "para": true, "se": true, "del": true,
	"al": true, "lo": true, "como": true, "mas": true, "pero": true, "sus": true, "le": true, "ya": true,
	"o": true, "este": true, "si": true, "porque": true, "esta": true, "entre": true, "cuando": true,
	"muy": true, "sin": true, "sobre": true, "me": true, "mi": true, "te": true, "tu": true, "yo": true,
	"hola": true, "buenas": true, "buen": true, "dia": true, "dias": true, "tarde": true, "noche": true,
	"gracias": true, "favor": true, "quiero": true, "puedo": true, "puede": true, "hay": true, "son": true,
	"ser": true, "tengo": true,
}

// plano pasa s a minúsculas, quita los acentos y colapsa los espacios. Si conservarEnie es true, la «ñ»
// se mantiene; si no, se vuelve «n».
func plano(s string, conservarEnie bool) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r == 'ñ' && conservarEnie {
			b.WriteRune(r)
			continue
		}
		for _, d := range norm.NFD.String(string(r)) {
			if !unicode.Is(unicode.Mn, d) {
				b.WriteRune(d)
			}
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// tokens separa un texto en raíces: minúsculas, sin tildes (la «ñ» se conserva), solo letras y dígitos,
// sin palabras de menos de 2 caracteres ni stopwords, y con la raíz española de snowball.
func tokens(texto string) []string {
	var out []string
	campos := strings.FieldsFunc(plano(texto, true), func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == 'ñ')
	})
	for _, t := range campos {
		if utf8.RuneCountInString(t) < 2 || stopwords[t] {
			continue
		}
		out = append(out, spanish.Stem(t, false))
	}
	return out
}
