package rag

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// fuenteTexto es una fuente con el texto que se le manda a la IA (las notas ya sin el delimitador).
type fuenteTexto struct {
	Fuente
	num   int64
	texto string
	runas int
}

// Contexto devuelve las notas que la IA debe leer para una pregunta. personal dice si quien pregunta es el dueño
// en su chat «Yo»: solo entonces entran las fuentes personales; las públicas entran siempre. El filtro lo hace el
// código, no el prompt.
//
// Por tamaño, en caracteres: hasta 6.000 manda todo, sin buscar; hasta 20.000 busca y manda las 3 más relevantes
// (tope 2.400); más de 20.000, las 4 más relevantes (tope 3.000). Si la búsqueda no encuentra nada, manda los
// títulos y la nota más reciente. Devuelve vacío solo si no hay ninguna fuente aplicable.
func (b *Base) Contexto(ctx context.Context, personal bool, pregunta string, ahora time.Time) ([]Hallazgo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	fs, err := b.textos(func(f Fuente) bool { return personal || f.Tipo == AlcancePublica })
	if err != nil {
		b.mu.Unlock()
		return nil, err
	}
	if len(fs) == 0 {
		b.mu.Unlock()
		return nil, nil
	}
	total := 0
	for _, f := range fs {
		total += f.runas
	}
	if total <= limiteTodo {
		b.mu.Unlock()
		return todasLasNotas(fs), nil
	}
	idx, err := b.indiceDe()
	cfg := b.cfg
	b.mu.Unlock()
	if err != nil {
		return nil, err
	}

	permitidas := make(map[int64]bool, len(fs))
	for _, f := range fs {
		permitidas[f.num] = true
	}
	topK, tope := topMedio, topeMedio
	if total > limiteMedio {
		topK, tope = topGrande, topeGrande
	}
	hs := b.buscar(ctx, idx, permitidas, cfg, pregunta, ahora, topK)
	if len(hs) == 0 {
		return titulosYReciente(fs), nil
	}
	tipos := make(map[string]string, len(fs))
	for _, f := range fs {
		tipos[f.ID] = f.Tipo
	}
	for i := range hs {
		hs[i].Tipo = tipos[hs[i].FuenteID]
	}
	return ajustarAlTope(hs, tope), nil
}

// Caracteres devuelve el total de caracteres de todas las fuentes, como se mandan a la IA. Si no se puede leer
// alguna, devuelve 0 y lo registra.
func (b *Base) Caracteres() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	fs, err := b.textos(func(Fuente) bool { return true })
	if err != nil {
		return 0
	}
	total := 0
	for _, f := range fs {
		total += f.runas
	}
	return total
}

// textos lee las fuentes que cumplen el filtro, con su texto para la IA. Quien llama tiene el candado.
func (b *Base) textos(filtro func(Fuente) bool) ([]fuenteTexto, error) {
	conn, err := b.conexion()
	if err != nil {
		return nil, err
	}
	lista, err := listarFuentes(conn)
	if err != nil {
		return nil, err
	}
	var out []fuenteTexto
	for _, f := range lista {
		if !filtro(f) {
			continue
		}
		num, _ := strconv.ParseInt(f.ID, 10, 64)
		texto, err := b.leerTexto(num, f.Formato)
		if err != nil {
			return nil, fmt.Errorf("No pude leer «%s»: %v", f.Nombre, err)
		}
		out = append(out, fuenteTexto{Fuente: f, num: num, texto: texto, runas: utf8.RuneCountInString(texto)})
	}
	return out, nil
}

// leerTexto devuelve el texto guardado de una fuente. Las notas se separan con saltos de línea para la IA.
func (b *Base) leerTexto(id int64, formato string) (string, error) {
	datos, err := os.ReadFile(b.rutaTexto(id))
	if err != nil {
		return "", err
	}
	if formato != formatoNota {
		return string(datos), nil
	}
	return strings.Join(strings.Split(string(datos), separadorNotas), "\n"), nil
}

// todasLasNotas arma un hallazgo por fuente, con su texto completo.
func todasLasNotas(fs []fuenteTexto) []Hallazgo {
	out := make([]Hallazgo, 0, len(fs))
	for _, f := range fs {
		out = append(out, Hallazgo{FuenteID: f.ID, Fuente: f.Nombre, Tipo: f.Tipo, Texto: f.texto})
	}
	return out
}

// titulosYReciente es lo que se manda cuando la búsqueda no encuentra nada: los títulos de las fuentes (máximo
// 500 caracteres) y la nota más reciente cortada a 1.000. Así la IA nunca recibe cero. Los títulos son personales
// si alguna de las fuentes lo es.
func titulosYReciente(fs []fuenteTexto) []Hallazgo {
	nombres := make([]string, 0, len(fs))
	reciente := fs[0]
	tipoTitulos := AlcancePublica
	for _, f := range fs {
		nombres = append(nombres, "- "+f.Nombre)
		if f.Tipo == AlcancePersonal {
			tipoTitulos = AlcancePersonal
		}
		if !f.Creado.Before(reciente.Creado) {
			reciente = f
		}
	}
	titulos := recortarRunas(strings.Join(nombres, "\n"), topeTitulos)
	return []Hallazgo{
		{Fuente: NombreTitulos, Tipo: tipoTitulos, Texto: titulos},
		{FuenteID: reciente.ID, Fuente: reciente.Nombre, Tipo: reciente.Tipo, Texto: recortarRunas(reciente.texto, topeReciente)},
	}
}

// ajustarAlTope toma los hallazgos en orden mientras quepan en tope caracteres. Si el primero no entra entero, se
// corta; así nunca se devuelve vacío cuando hubo hallazgos.
func ajustarAlTope(hs []Hallazgo, tope int) []Hallazgo {
	out := []Hallazgo{}
	total := 0
	for _, h := range hs {
		n := utf8.RuneCountInString(h.Texto)
		if total+n <= tope {
			out = append(out, h)
			total += n
			continue
		}
		if len(out) == 0 {
			h.Texto = recortarRunas(h.Texto, tope)
			out = append(out, h)
		}
		break
	}
	return out
}

// recortarRunas corta un texto a n caracteres (no bytes).
func recortarRunas(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
