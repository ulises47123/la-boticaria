package medios

import (
	"context"
	"fmt"
	"strconv"
)

// Constantes de la detección de barras negras (las de sticker.js del escritorio).
const (
	rejilla     = 256  // el video se mira achicado a 256x256: alcanza para ubicar las barras
	oscuro      = 40   // brillo (0 a 255) por debajo del cual un punto cuenta como negro
	lineaNegra  = 0.97 // una fila o columna es barra si casi todos sus puntos son siempre negros
	saltoMaximo = 5    // un corte finito de hasta 5 líneas no parte el video en dos
)

// barrasNegras busca las barras negras de los primeros `segundos` del video y devuelve el filtro
// crop=... que las quita, o "" si no hay nada que recortar. Mira 2 cuadros por segundo y se queda
// con lo más claro que estuvo cada punto: un punto es de barra solo si estuvo negro en todos los
// cuadros, así una escena oscura no se confunde con una barra.
func (h *Herramientas) barrasNegras(ctx context.Context, t *trabajo, segundos float64) (string, error) {
	crudo, _, err := h.correr(ctx, "-v", "error", "-i", t.entrada, "-t", fmtSeg(segundos), "-an",
		"-vf", fmt.Sprintf("fps=2,scale=%d:%d:flags=area,format=gray", rejilla, rejilla),
		"-f", "rawvideo", "-")
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", nil // si no se puede leer el video, no hay barras que buscar
	}
	const n = rejilla
	cuadros := len(crudo) / (n * n)
	if cuadros == 0 {
		return "", nil
	}
	maximo := make([]byte, n*n)
	for c := 0; c < cuadros; c++ {
		base := c * n * n
		for i := 0; i < n*n; i++ {
			if crudo[base+i] > maximo[i] {
				maximo[i] = crudo[base+i]
			}
		}
	}
	return recorteDe(maximo), nil
}

// tramoSinBarra devuelve el tramo [desde, hasta] de las líneas (filas o columnas) que no son barra.
// ok es false si todas son barra.
func tramoSinBarra(n int, parteNegra func(i int) float64) (tramo [2]int, ok bool) {
	var tramos [][2]int
	for i := 0; i < n; i++ {
		if parteNegra(i) >= lineaNegra {
			continue
		}
		if k := len(tramos) - 1; k >= 0 && i-tramos[k][1] <= saltoMaximo {
			tramos[k][1] = i // un corte finito no parte el video en dos
		} else {
			tramos = append(tramos, [2]int{i, i})
		}
	}
	if len(tramos) == 0 {
		return tramo, false
	}
	largo := func(t [2]int) int { return t[1] - t[0] + 1 }
	principal := 0
	for _, t := range tramos {
		principal = max(principal, largo(t))
	}
	// un tramo chico separado por negro es un texto o marca de agua dentro de la barra: se va.
	// uno grande es parte del video (por ejemplo dos videos apilados): se conserva todo lo que abarcan.
	primero, ultimo, hay := 0, 0, false
	for _, t := range tramos {
		if float64(largo(t)) < float64(principal)*0.4 {
			continue
		}
		if !hay {
			primero = t[0]
			hay = true
		}
		ultimo = t[1]
	}
	return [2]int{primero, ultimo}, true
}

// filasSinBarra devuelve las filas de la imagen en gris que no son barra negra.
func filasSinBarra(gris []byte) ([2]int, bool) {
	return tramoSinBarra(rejilla, func(y int) float64 {
		n := 0
		for x := 0; x < rejilla; x++ {
			if gris[y*rejilla+x] < oscuro {
				n++
			}
		}
		return float64(n) / rejilla
	})
}

// recorteDe arma el filtro crop=... para una imagen en gris, o "" si no hay barras que quitar.
func recorteDe(gris []byte) string {
	const n = rejilla
	filas, ok := filasSinBarra(gris)
	if !ok {
		return ""
	}
	columnas, ok := tramoSinBarra(n, func(x int) float64 {
		c := 0
		for y := filas[0]; y <= filas[1]; y++ {
			if gris[y*n+x] < oscuro {
				c++
			}
		}
		return float64(c) / float64(filas[1]-filas[0]+1)
	})
	if !ok {
		return ""
	}
	// donde se recorta, una línea más adentro: que no quede un filo negro en el borde
	y0, y1 := filas[0], filas[1]
	x0, x1 := columnas[0], columnas[1]
	if y0 > 0 {
		y0++
	}
	if y1 < n-1 {
		y1--
	}
	if x0 > 0 {
		x0++
	}
	if x1 < n-1 {
		x1--
	}
	ancho := float64(x1-x0+1) / n
	alto := float64(y1-y0+1) / n
	if ancho < 0.15 || alto < 0.15 {
		return "" // quedaría una tira: mejor no tocar
	}
	if ancho*alto > 0.97 {
		return "" // no hay barras
	}
	return fmt.Sprintf("crop=iw*%.4f:ih*%.4f:iw*%.4f:ih*%.4f", ancho, alto,
		float64(x0)/n, float64(y0)/n)
}

// fmtSeg formatea segundos para pasárselos a ffmpeg (sin notación científica ni ceros de sobra).
func fmtSeg(s float64) string { return strconv.FormatFloat(s, 'f', -1, 64) }
