package rag

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var reIDBase = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)

// clonarConfig devuelve una copia que no comparte slices ni mapas con c.
func clonarConfig(c Config) Config {
	out := c
	out.Bases = append([]BaseInfo(nil), c.Bases...)
	out.BasePorChat = make(map[string]BaseChat, len(c.BasePorChat))
	for k, v := range c.BasePorChat {
		out.BasePorChat[k] = v
	}
	return out
}

// normalizarConfig valida una configuración y devuelve la versión corregida (personal presente, modelo por
// defecto si hay clave, asignaciones solo a bases existentes). No toca c.
func normalizarConfig(c Config) (Config, error) {
	n := clonarConfig(c)
	if n.TopK == 0 {
		n.TopK = topKPorDefecto
	}
	if n.TopK < 1 || n.TopK > topKMaximo {
		return Config{}, errors.New("Los resultados por pregunta tienen que estar entre 1 y 20.")
	}
	n.ClaveEmbeddings = strings.TrimSpace(n.ClaveEmbeddings)
	n.ModeloEmbeddings = strings.TrimSpace(n.ModeloEmbeddings)
	if n.ClaveEmbeddings != "" && n.ModeloEmbeddings == "" {
		n.ModeloEmbeddings = modeloEmbeddingsNvidia
	}

	hayPersonal := false
	ids := map[string]bool{}
	nombres := map[string]bool{}
	bases := make([]BaseInfo, 0, len(n.Bases)+1)
	for _, bi := range n.Bases {
		if bi.ID == BasePersonal {
			hayPersonal = true
			if strings.TrimSpace(bi.Nombre) == "" {
				bi.Nombre = NombreBasePersonal
			}
		}
		if err := validarBase(bi.ID, bi.Nombre); err != nil {
			return Config{}, err
		}
		if ids[bi.ID] {
			return Config{}, errors.New("Hay dos bases con el mismo id.")
		}
		if nombres[strings.ToLower(bi.Nombre)] {
			return Config{}, errors.New("Hay dos bases con el mismo nombre.")
		}
		ids[bi.ID] = true
		nombres[strings.ToLower(bi.Nombre)] = true
		bases = append(bases, bi)
	}
	if !hayPersonal {
		bases = append([]BaseInfo{{ID: BasePersonal, Nombre: NombreBasePersonal}}, bases...)
	}
	if len(bases) > MaxBases {
		return Config{}, errors.New("Ya hay 20 bases, que es el máximo.")
	}
	n.Bases = bases

	asignados := make(map[string]BaseChat, len(n.BasePorChat))
	for chat, bc := range n.BasePorChat {
		if strings.TrimSpace(chat) == "" || bc.Base == "" {
			continue
		}
		if !ids[bc.Base] {
			return Config{}, errors.New("Un chat tiene asignada una base que no existe.")
		}
		if utf8.RuneCountInString(bc.Nombre) > maxNombreChat {
			bc.Nombre = string([]rune(bc.Nombre)[:maxNombreChat])
		}
		asignados[chat] = bc
	}
	n.BasePorChat = asignados
	return n, nil
}

// validarBase revisa el id y el nombre de una base.
func validarBase(id, nombre string) error {
	if !reIDBase.MatchString(id) {
		return errors.New("El id de la base no es válido.")
	}
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return errors.New("La base necesita un nombre.")
	}
	if utf8.RuneCountInString(nombre) > maxNombreBase {
		return errors.New("El nombre de la base es muy largo (máximo 40 caracteres).")
	}
	return nil
}

// nombreBaseLibre revisa un nombre nuevo para una base: válido y sin repetir otra base (sin distinguir
// mayúsculas). ignorarID es la base que se está renombrando.
func nombreBaseLibre(c Config, nombre, ignorarID string) (string, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return "", errors.New("La base necesita un nombre.")
	}
	if utf8.RuneCountInString(nombre) > maxNombreBase {
		return "", errors.New("El nombre de la base es muy largo (máximo 40 caracteres).")
	}
	for _, bi := range c.Bases {
		if bi.ID != ignorarID && strings.EqualFold(bi.Nombre, nombre) {
			return "", errors.New("Ya hay una base con ese nombre.")
		}
	}
	return nombre, nil
}

// buscarBase devuelve la base con ese id, o false.
func buscarBase(c Config, id string) (BaseInfo, bool) {
	for _, bi := range c.Bases {
		if bi.ID == id {
			return bi, true
		}
	}
	return BaseInfo{}, false
}

// resolverBase convierte "" en la base personal.
func resolverBase(id string) string {
	if id == "" {
		return BasePersonal
	}
	return id
}

// nuevoIDBase devuelve un id hexadecimal al azar de 12 caracteres.
func nuevoIDBase() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", errors.New("No pude generar un id para la base.")
	}
	return hex.EncodeToString(b), nil
}
