package rag

import (
	"errors"
	"strings"
)

// normalizarConfig valida una configuración y devuelve la versión corregida (modelo por defecto si hay clave).
func normalizarConfig(c Config) (Config, error) {
	n := c
	n.ClaveEmbeddings = strings.TrimSpace(n.ClaveEmbeddings)
	n.ModeloEmbeddings = strings.TrimSpace(n.ModeloEmbeddings)
	if n.ClaveEmbeddings != "" && n.ModeloEmbeddings == "" {
		n.ModeloEmbeddings = modeloEmbeddingsNvidia
	}
	return n, nil
}

// validarAlcance devuelve el tipo de una fuente ("" es personal). Cualquier otro valor es un error.
func validarAlcance(t string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "", AlcancePersonal:
		return AlcancePersonal, nil
	case AlcancePublica:
		return AlcancePublica, nil
	}
	return "", errors.New("El tipo tiene que ser personal o publica.")
}
