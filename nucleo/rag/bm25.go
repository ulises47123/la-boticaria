package rag

import "math"

const (
	bm25K1 = 1.4
	bm25B  = 0.75
)

// bm25 es un índice invertido en memoria. Se reconstruye cuando cambian las fuentes de su base.
type bm25 struct {
	n        int
	largos   []int
	promedio float64
	postings map[string][]posting
}

type posting struct {
	doc int
	tf  int
}

// nuevoBM25 indexa los documentos (cada uno ya tokenizado).
func nuevoBM25(docs [][]string) *bm25 {
	m := &bm25{n: len(docs), largos: make([]int, len(docs)), postings: map[string][]posting{}}
	total := 0
	for i, d := range docs {
		m.largos[i] = len(d)
		total += len(d)
		conteo := map[string]int{}
		for _, t := range d {
			conteo[t]++
		}
		for t, f := range conteo {
			m.postings[t] = append(m.postings[t], posting{doc: i, tf: f})
		}
	}
	m.promedio = 1
	if len(docs) > 0 && total > 0 {
		m.promedio = float64(total) / float64(len(docs))
	}
	return m
}

// puntajes devuelve el puntaje BM25 de cada documento para la consulta (términos sin repetir).
func (m *bm25) puntajes(consulta []string) []float64 {
	out := make([]float64, m.n)
	vistos := map[string]bool{}
	for _, t := range consulta {
		if vistos[t] {
			continue
		}
		vistos[t] = true
		ps := m.postings[t]
		if len(ps) == 0 {
			continue
		}
		nt := float64(len(ps))
		idf := math.Log(1 + (float64(m.n)-nt+0.5)/(nt+0.5))
		for _, p := range ps {
			f := float64(p.tf)
			norma := bm25K1 * (1 - bm25B + bm25B*float64(m.largos[p.doc])/m.promedio)
			out[p.doc] += idf * f * (bm25K1 + 1) / (f + norma)
		}
	}
	return out
}

// cobertura devuelve, para cada documento, qué parte de los términos distintos de la consulta contiene (0 a 1).
// Sirve de umbral en bases chicas, donde el IDF es bajo y el puntaje BM25 absoluto casi nunca llega a umbralBM25
// aunque la nota sea justo la que se busca.
func (m *bm25) cobertura(consulta []string) []float64 {
	out := make([]float64, m.n)
	vistos := map[string]bool{}
	for _, t := range consulta {
		if vistos[t] {
			continue
		}
		vistos[t] = true
		for _, p := range m.postings[t] {
			out[p.doc]++
		}
	}
	if len(vistos) == 0 {
		return out
	}
	for i := range out {
		out[i] /= float64(len(vistos))
	}
	return out
}
