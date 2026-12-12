package rag

import (
	"context"
	"encoding/binary"
	"errors"
	"log"
	"math"
	"sort"
	"strconv"
	"time"
)

// puntuado es un fragmento (por su posición en el índice) con su puntaje de fusión.
type puntuado struct {
	idx     int
	puntaje float64
}

// Buscar devuelve los fragmentos de una base que responden a la pregunta, como mucho TopK. baseID "" es la base
// personal. ahora fija la fecha de hoy para las fechas relativas («mañana», «el viernes»).
//
// Combina cuatro señales: BM25 sobre las raíces de las palabras, las fechas que nombra la pregunta y, si hay
// clave y modelo de embeddings, la similitud de significado. Las listas se funden con RRF (k = 60). Si ninguna
// señal es lo bastante fuerte, devuelve nada. Si los embeddings fallan, sigue con BM25 y fechas.
func (b *Base) Buscar(ctx context.Context, baseID, pregunta string, ahora time.Time) ([]Hallazgo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	base := resolverBase(baseID)
	b.mu.Lock()
	if _, ok := buscarBase(b.cfg, base); !ok {
		b.mu.Unlock()
		return nil, errors.New("No encontré esa base.")
	}
	cfg := clonarConfig(b.cfg)
	idx, err := b.indiceDe(base)
	b.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if len(idx.frags) == 0 {
		return nil, nil
	}

	consulta := tokens(pregunta)
	puntajes := idx.bm.puntajes(consulta)
	cobMax := 0.0
	for _, c := range idx.bm.cobertura(consulta) {
		if c > cobMax {
			cobMax = c
		}
	}
	bmMax := 0.0
	var listaBM []int
	for i, p := range puntajes {
		if p > 0 {
			listaBM = append(listaBM, i)
			if p > bmMax {
				bmMax = p
			}
		}
	}
	sort.SliceStable(listaBM, func(x, y int) bool { return puntajes[listaBM[x]] > puntajes[listaBM[y]] })
	listaBM = limitar(listaBM)

	var listaFecha []int
	if v, ok := leerVentana(pregunta, ahora); ok {
		claves := clavesDeDias(diasCubiertos(v))
		for i, f := range idx.frags {
			for _, k := range f.fechas {
				if claves[k] {
					listaFecha = append(listaFecha, i)
					break
				}
			}
		}
		listaFecha = limitar(listaFecha)
	}

	var cosenos []float64
	cosMax := 0.0
	if cfg.ClaveEmbeddings != "" && cfg.ModeloEmbeddings != "" && b.emb != nil {
		cosenos, cosMax = b.similitudes(ctx, idx, cfg.ClaveEmbeddings, cfg.ModeloEmbeddings, pregunta)
	}
	// Alcanza con una palabra con contenido en común (las vacías ya se quitaron): la IA recibe pocos fragmentos y
	// es la que decide si sirven; si no, responde que no lo encontró. Un umbral más alto dejaba sin respuesta
	// preguntas como «¿a qué hora era el dentista?», que comparten una sola palabra con la nota.
	textoFuerte := bmMax > 0 && (cobMax > 0 || bmMax >= umbralBM25)
	if !textoFuerte && len(listaFecha) == 0 && cosMax < umbralCoseno {
		return nil, nil
	}
	var listaCos []int
	for i, c := range cosenos {
		if c >= umbralCoseno {
			listaCos = append(listaCos, i)
		}
	}
	sort.SliceStable(listaCos, func(x, y int) bool { return cosenos[listaCos[x]] > cosenos[listaCos[y]] })
	listaCos = limitar(listaCos)

	ranking := fusionar([][]int{listaBM, listaFecha, listaCos})
	if len(ranking) > cfg.TopK {
		ranking = ranking[:cfg.TopK]
	}
	out := make([]Hallazgo, 0, len(ranking))
	for _, p := range ranking {
		f := idx.frags[p.idx]
		out = append(out, Hallazgo{
			FuenteID: strconv.FormatInt(f.fuente, 10),
			Fuente:   idx.nombres[f.fuente],
			Texto:    f.texto,
			Puntaje:  p.puntaje,
		})
	}
	return out, nil
}

// fusionar combina listas ordenadas de posiciones con RRF: cada aparición en la posición r (desde 1) suma
// 1/(60 + r). Empates: el que aparece antes en el índice.
func fusionar(listas [][]int) []puntuado {
	acum := map[int]float64{}
	for _, l := range listas {
		for r, i := range l {
			acum[i] += 1.0 / float64(rrfK+r+1)
		}
	}
	out := make([]puntuado, 0, len(acum))
	for i, p := range acum {
		out = append(out, puntuado{idx: i, puntaje: p})
	}
	sort.Slice(out, func(x, y int) bool {
		if out[x].puntaje != out[y].puntaje {
			return out[x].puntaje > out[y].puntaje
		}
		return out[x].idx < out[y].idx
	})
	return out
}

// limitar recorta una lista de candidatos a listaMaxima.
func limitar(l []int) []int {
	if len(l) > listaMaxima {
		return l[:listaMaxima]
	}
	return l
}

// similitudes calcula el coseno entre la pregunta y cada fragmento del índice, calculando antes los vectores
// que falten (lotes de 16, guardados por modelo). Devuelve un coseno por fragmento y el máximo. Si el
// embedder falla, lo registra sin datos personales y devuelve nada: la búsqueda sigue con BM25 y fechas.
func (b *Base) similitudes(ctx context.Context, idx *indiceRag, clave, modelo, pregunta string) ([]float64, float64) {
	b.mu.Lock()
	vecs, err := b.vectoresDe(idx, modelo)
	var faltan []int
	if err == nil {
		for i, f := range idx.frags {
			if _, ok := vecs[f.id]; !ok {
				faltan = append(faltan, i)
			}
		}
	}
	b.mu.Unlock()
	if err != nil {
		log.Printf("rag: no pude leer los vectores guardados: %v", err)
		return nil, 0
	}

	for ini := 0; ini < len(faltan); ini += loteEmbeddings {
		fin := ini + loteEmbeddings
		if fin > len(faltan) {
			fin = len(faltan)
		}
		lote := faltan[ini:fin]
		textos := make([]string, len(lote))
		for j, i := range lote {
			textos[j] = idx.frags[i].texto
		}
		vs, err := b.emb.Embeddings(ctx, clave, modelo, textos, false)
		if err == nil && len(vs) != len(lote) {
			err = errors.New("respuesta con otra cantidad de vectores")
		}
		if err != nil {
			logFalloEmbeddings(err)
			return nil, 0
		}
		b.mu.Lock()
		for j, i := range lote {
			if err := b.guardarVector(idx, idx.frags[i].id, modelo, vs[j]); err != nil {
				b.mu.Unlock()
				log.Printf("rag: no pude guardar los vectores: %v", err)
				return nil, 0
			}
		}
		b.mu.Unlock()
	}

	qv, err := b.emb.Embeddings(ctx, clave, modelo, []string{pregunta}, true)
	if err == nil && len(qv) != 1 {
		err = errors.New("respuesta con otra cantidad de vectores")
	}
	if err != nil {
		logFalloEmbeddings(err)
		return nil, 0
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	cosenos := make([]float64, len(idx.frags))
	cosMax := 0.0
	for i, f := range idx.frags {
		v, ok := idx.vectores[modelo][f.id]
		if !ok {
			continue
		}
		cosenos[i] = coseno(qv[0], v)
		if cosenos[i] > cosMax {
			cosMax = cosenos[i]
		}
	}
	return cosenos, cosMax
}

// vectoresDe devuelve los vectores de un modelo para los fragmentos de la base, cargándolos la primera vez.
// Quien llama tiene el candado.
func (b *Base) vectoresDe(idx *indiceRag, modelo string) (map[int64][]float32, error) {
	if m, ok := idx.vectores[modelo]; ok {
		return m, nil
	}
	conn, err := b.conexion()
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(`SELECT v.fragmento_id, v.v FROM vectores v
		JOIN fragmentos f ON f.id=v.fragmento_id JOIN fuentes u ON u.id=f.fuente_id
		WHERE v.modelo=? AND u.base_id=?`, modelo, idx.base)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[int64][]float32{}
	for rows.Next() {
		var id int64
		var blob []byte
		if err := rows.Scan(&id, &blob); err != nil {
			return nil, err
		}
		m[id] = bytesAVector(blob)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	idx.vectores[modelo] = m
	return m, nil
}

// guardarVector guarda el vector de un fragmento para un modelo y lo deja en la caché. Quien llama tiene el
// candado.
func (b *Base) guardarVector(idx *indiceRag, fragID int64, modelo string, v []float32) error {
	conn, err := b.conexion()
	if err != nil {
		return err
	}
	_, err = conn.Exec(`INSERT OR REPLACE INTO vectores(fragmento_id, modelo, v)
		SELECT ?, ?, ? WHERE EXISTS(SELECT 1 FROM fragmentos WHERE id=?)`, fragID, modelo, vectorABytes(v), fragID)
	if err != nil {
		return err
	}
	idx.vectores[modelo][fragID] = v
	return nil
}

// logFalloEmbeddings registra un fallo de embeddings sin escribir el contenido de la consulta ni de las notas.
func logFalloEmbeddings(err error) {
	motivo := "error de la API o de la red"
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		motivo = "tiempo agotado"
	case errors.Is(err, context.Canceled):
		motivo = "cancelado"
	}
	log.Printf("rag: embeddings no disponibles (%s); la búsqueda sigue con BM25 y fechas", motivo)
}

// coseno es la similitud coseno de dos vectores. Si no coinciden o son nulos, 0.
func coseno(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var p, na, nb float64
	for i := range a {
		p += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return p / (math.Sqrt(na) * math.Sqrt(nb))
}

// vectorABytes escribe un vector como float32 little-endian.
func vectorABytes(v []float32) []byte {
	out := make([]byte, 4*len(v))
	for i, x := range v {
		binary.LittleEndian.PutUint32(out[4*i:], math.Float32bits(x))
	}
	return out
}

// bytesAVector lee un vector guardado por vectorABytes.
func bytesAVector(b []byte) []float32 {
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v
}
