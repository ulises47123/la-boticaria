package medios

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"math"
	"os"
	"slices"
)

// Recortes de /sa: -c (círculo), -l (por dentro del rectángulo dibujado en el video) y -f (sin fondo).
type Recorte struct {
	Circulo    bool
	Rectangulo bool
	SinFondo   bool
}

// textoSinRectangulo se le muestra al usuario cuando -l no encuentra el dibujo: no se corta a ciegas.
const textoSinRectangulo = "*No encontré un rectángulo dibujado en el video.*\n" +
	"Dibujalo con un color liso que resalte, cerrado, y que quede en el mismo lugar de principio a fin."

const (
	ladoBusqueda  = 640  // el rectángulo se busca con el video achicado a este lado como mucho
	toleranciaFij = 40   // cuánto puede cambiar un canal entre fotogramas y seguir siendo "quieto"
	radioUnion    = 4    // cortes del trazo de hasta 2*radioUnion píxeles se unen
	radioMancha   = 11   // una zona de color más ancha que 2*radioMancha no es una línea
	bandaLado     = 0.10 // cuánto se puede desviar de la recta un trazo hecho a mano
	coberturaLado = 0.70 // parte de cada lado que tiene que estar dibujada (un círculo llega a 0.6)
	ladoMinimo    = 0.15 // el rectángulo ocupa al menos esta parte del ancho y del alto
)

// rectangulo es una zona en píxeles: [x0,x1) x [y0,y1).
type rectangulo struct{ x0, y0, x1, y1 int }

// buscarRectangulo mira un fotograma del inicio, del medio y del final de los primeros `segundos`
// y devuelve el filtro crop=... que deja solo el interior del rectángulo dibujado.
func (h *Herramientas) buscarRectangulo(ctx context.Context, t *trabajo, info infoMedio, segundos float64) (string, error) {
	if info.ancho == 0 || info.alto == 0 {
		return "", usuario(textoSinRectangulo)
	}
	escala := math.Min(1, float64(ladoBusqueda)/float64(max(info.ancho, info.alto)))
	ancho := max(2, int(math.Round(float64(info.ancho)*escala)))
	alto := max(2, int(math.Round(float64(info.alto)*escala)))
	if info.segundos > 0 {
		segundos = math.Min(segundos, info.segundos)
	}
	var cuadros [][]byte
	for _, parte := range []float64{0.05, 0.5, 0.92} {
		crudo, stderr, err := h.correr(ctx, "-v", "error", "-ss", fmtSeg(segundos*parte), "-i", t.entrada,
			"-an", "-frames:v", "1", "-vf", "scale="+itoa(ancho)+":"+itoa(alto), "-pix_fmt", "rgb24",
			"-f", "rawvideo", "-")
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", fallo("ffmpeg no pudo sacar un fotograma", err, stderr)
		}
		if len(crudo) >= ancho*alto*3 {
			cuadros = append(cuadros, crudo[:ancho*alto*3])
		}
	}
	if len(cuadros) < 2 {
		return "", usuario(textoSinRectangulo)
	}
	r, ok := rectanguloDibujado(cuadros, ancho, alto)
	if !ok {
		return "", usuario(textoSinRectangulo)
	}
	return filtroRecorte(r, ancho, alto), nil
}

const (
	coloresProbados = 48 // los colores quietos más repetidos que se prueban como color del dibujo
	toleranciaColor = 45 // cuánto puede alejarse cada canal del color del trazo (compresión del video)
)

// coloresQuietos devuelve los colores más repetidos entre los píxeles que no se mueven, del más
// repetido al menos. El trazo es de un color liso, así que está entre ellos sea cual sea.
func coloresQuietos(cuadro []byte, quieto []bool, minimo int) [][3]int {
	type grupo struct{ n, r, g, b int }
	var grupos [512]grupo
	for p, q := range quieto {
		if !q {
			continue
		}
		r, g, b := int(cuadro[p*3]), int(cuadro[p*3+1]), int(cuadro[p*3+2])
		c := &grupos[r>>5<<6|g>>5<<3|b>>5]
		c.n, c.r, c.g, c.b = c.n+1, c.r+r, c.g+g, c.b+b
	}
	orden := grupos[:]
	slices.SortStableFunc(orden, func(a, b grupo) int { return b.n - a.n })
	var colores [][3]int
	for _, c := range orden[:coloresProbados] {
		if c.n < minimo {
			break
		}
		colores = append(colores, [3]int{c.r / c.n, c.g / c.n, c.b / c.n})
	}
	return colores
}

// parecido dice si el píxel es del color dado.
func parecido(pixel []byte, color [3]int) bool {
	for canal, v := range color {
		if d := int(pixel[canal]) - v; d > toleranciaColor || d < -toleranciaColor {
			return false
		}
	}
	return true
}

// rectanguloDibujado busca en los fotogramas (rgb24) un contorno rectangular de un solo color que no
// se mueva, y devuelve su interior. Si hay varios, el más grande.
func rectanguloDibujado(cuadros [][]byte, ancho, alto int) (rectangulo, bool) {
	n := ancho * alto
	quieto := make([]bool, n)
	for p := range quieto {
		quieto[p] = true
		for canal := 0; canal < 3; canal++ {
			lo, hi := byte(255), byte(0)
			for _, c := range cuadros {
				lo, hi = min(lo, c[p*3+canal]), max(hi, c[p*3+canal])
			}
			if int(hi)-int(lo) > toleranciaFij {
				quieto[p] = false
				break
			}
		}
	}
	medio := cuadros[len(cuadros)/2]
	var mejor rectangulo
	area := 0
	mascara := make([]bool, n)
	// menos píxeles que la mitad del perímetro del rectángulo más chico no forman un dibujo
	minimo := int(ladoMinimo * float64(ancho+alto))
	for _, c := range coloresQuietos(medio, quieto, minimo) {
		for p := range mascara {
			mascara[p] = quieto[p] && parecido(medio[p*3:p*3+3], c)
		}
		quitarManchas(mascara, ancho, alto)
		for _, trazo := range trazos(mascara, ancho, alto) {
			r, a, ok := interiorDe(trazo, ancho, alto)
			if ok && a > area {
				mejor, area = r, a
			}
		}
	}
	return mejor, area > 0
}

// quitarManchas saca de la máscara las zonas más anchas que una línea (un fondo o un objeto del
// mismo color que el dibujo), para que no se peguen con el trazo.
func quitarManchas(mascara []bool, ancho, alto int) {
	// suma[y][x] = píxeles marcados arriba y a la izquierda de (x, y)
	suma := make([]int32, (ancho+1)*(alto+1))
	for y := 0; y < alto; y++ {
		var fila int32
		for x := 0; x < ancho; x++ {
			if mascara[y*ancho+x] {
				fila++
			}
			suma[(y+1)*(ancho+1)+x+1] = suma[y*(ancho+1)+x+1] + fila
		}
	}
	const r = radioMancha
	const lleno = (2*r + 1) * (2*r + 1)
	var centros []int
	for y := r; y < alto-r; y++ {
		for x := r; x < ancho-r; x++ {
			a, b := (y-r)*(ancho+1), (y+r+1)*(ancho+1)
			if suma[b+x+r+1]-suma[b+x-r]-suma[a+x+r+1]+suma[a+x-r] == lleno {
				centros = append(centros, y*ancho+x)
			}
		}
	}
	for _, p := range centros {
		x, y := p%ancho, p/ancho
		for yy := y - r; yy <= y+r; yy++ {
			clear(mascara[yy*ancho+x-r : yy*ancho+x+r+1])
		}
	}
}

// trazos separa los píxeles marcados en grupos conectados (uniendo cortes chicos).
func trazos(mascara []bool, ancho, alto int) [][]image.Point {
	gorda := make([]bool, len(mascara))
	for p, m := range mascara {
		if !m {
			continue
		}
		x, y := p%ancho, p/ancho
		for yy := max(0, y-radioUnion); yy <= min(alto-1, y+radioUnion); yy++ {
			for xx := max(0, x-radioUnion); xx <= min(ancho-1, x+radioUnion); xx++ {
				gorda[yy*ancho+xx] = true
			}
		}
	}
	var grupos [][]image.Point
	var pila []int
	for inicio := range gorda {
		if !gorda[inicio] {
			continue
		}
		gorda[inicio] = false
		pila = append(pila[:0], inicio)
		var grupo []image.Point
		for len(pila) > 0 {
			p := pila[len(pila)-1]
			pila = pila[:len(pila)-1]
			x, y := p%ancho, p/ancho
			if mascara[p] {
				grupo = append(grupo, image.Pt(x, y))
			}
			for _, v := range [4][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
				if v[0] >= 0 && v[0] < ancho && v[1] >= 0 && v[1] < alto && gorda[v[1]*ancho+v[0]] {
					gorda[v[1]*ancho+v[0]] = false
					pila = append(pila, v[1]*ancho+v[0])
				}
			}
		}
		if len(grupo) > 0 {
			grupos = append(grupos, grupo)
		}
	}
	return grupos
}

// interiorDe comprueba que el trazo sea un contorno rectangular y devuelve el rectángulo recto que
// queda justo por dentro de la línea, y el área que encierra el dibujo.
func interiorDe(trazo []image.Point, ancho, alto int) (rectangulo, int, bool) {
	var no rectangulo
	x0, y0, x1, y1 := ancho, alto, 0, 0
	for _, p := range trazo {
		x0, y0, x1, y1 = min(x0, p.X), min(y0, p.Y), max(x1, p.X), max(y1, p.Y)
	}
	w, h := x1-x0+1, y1-y0+1
	if float64(w) < ladoMinimo*float64(ancho) || float64(h) < ladoMinimo*float64(alto) {
		return no, 0, false
	}
	bx, by := max(4, int(bandaLado*float64(w))), max(4, int(bandaLado*float64(h)))

	// para cada lado, el píxel más metido hacia adentro (dentro de la banda) de cada columna o fila
	nada := -1
	lados := [4][]int{make([]int, w), make([]int, w), make([]int, h), make([]int, h)}
	for _, l := range lados {
		for i := range l {
			l[i] = nada
		}
	}
	esquinas := [4]bool{}
	adentro := 0
	for _, p := range trazo {
		x, y := p.X-x0, p.Y-y0
		arriba, abajo, izq, der := y < by, y >= h-by, x < bx, x >= w-bx
		// profundidad desde cada lado
		for k, m := range [4]struct {
			en    bool
			i, pr int
		}{{arriba, x, y}, {abajo, x, h - 1 - y}, {izq, y, x}, {der, y, w - 1 - x}} {
			if m.en {
				lados[k][m.i] = max(lados[k][m.i], m.pr)
			}
		}
		if (arriba || abajo) && (izq || der) {
			k := 0
			if abajo {
				k += 2
			}
			if der {
				k++
			}
			esquinas[k] = true
		}
		if x >= 2*bx && x < w-2*bx && y >= 2*by && y < h-2*by {
			adentro++
		}
	}
	// hueco: ni un bloque lleno ni algo con mucho dibujo en el medio
	if len(trazo)*100 > w*h*45 || adentro*100 > len(trazo)*12 {
		return no, 0, false
	}
	hay := 0
	for _, e := range esquinas {
		if e {
			hay++
		}
	}
	if hay < 3 {
		return no, 0, false
	}
	var borde [4]int
	for k, l := range lados {
		var v []int
		// las puntas se saltean: ahí entra el lado vecino
		salto := len(l) * 12 / 100
		for _, pr := range l[salto : len(l)-salto] {
			if pr != nada {
				v = append(v, pr)
			}
		}
		if float64(len(v)) < coberturaLado*float64(len(l)-2*salto) {
			return no, 0, false
		}
		slices.Sort(v)
		borde[k] = v[(len(v)-1)*95/100] + 3 // 1 para salir de la línea y 2 de margen por la compresión
	}
	r := rectangulo{x0 + borde[2], y0 + borde[0], x1 + 1 - borde[3], y1 + 1 - borde[1]}
	rw, rh := r.x1-r.x0, r.y1-r.y0
	if rw < 16 || rh < 16 {
		return no, 0, false
	}
	// casi cuadrado: se deja cuadrado
	if d := rw - rh; d > 0 && d*10 <= rw {
		r.x0, r.x1 = r.x0+d/2, r.x0+d/2+rh
	} else if d < 0 && -d*10 <= rh {
		r.y0, r.y1 = r.y0-d/2, r.y0-d/2+rw
	}
	return r, w * h, true
}

// filtroRecorte pasa un rectángulo medido sobre ancho x alto a un crop relativo al video original.
func filtroRecorte(r rectangulo, ancho, alto int) string {
	a, b := float64(ancho), float64(alto)
	return "crop=iw*" + fmtSeg(float64(r.x1-r.x0)/a) + ":ih*" + fmtSeg(float64(r.y1-r.y0)/b) +
		":iw*" + fmtSeg(float64(r.x0)/a) + ":ih*" + fmtSeg(float64(r.y0)/b)
}

// mascaraDeCirculo devuelve lado x lado grises: 255 dentro del círculo, 0 afuera, borde suavizado.
func mascaraDeCirculo(lado int) []byte {
	m := make([]byte, lado*lado)
	radio := float64(lado) / 2
	for y := 0; y < lado; y++ {
		for x := 0; x < lado; x++ {
			d := math.Hypot(float64(x)+0.5-radio, float64(y)+0.5-radio)
			m[y*lado+x] = uint8(255 * math.Max(0, math.Min(1, radio-d+0.5)))
		}
	}
	return m
}

// mascaraCircular arma un PNG gris de lado x lado: blanco dentro del círculo, negro afuera, con el
// borde suavizado.
func (t *trabajo) mascaraCircular(lado int) (string, error) {
	ruta := t.ruta("circulo-" + itoa(lado) + ".png")
	img := &image.Gray{Pix: mascaraDeCirculo(lado), Stride: lado, Rect: image.Rect(0, 0, lado, lado)}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	return ruta, os.WriteFile(ruta, buf.Bytes(), 0o600)
}
