package medios

// /sa -f: saca un fondo de un solo color y recorta al ras del objeto. El fondo se decide mirando la
// orilla de tres fotogramas; la caja, mirando TODOS los fotogramas a baja resolución (así el objeto
// no se corta aunque se mueva); y el video sin fondo queda en un intermedio sin pérdida con
// transparencia, que después se codifica como cualquier /sa.

import (
	"bufio"
	"context"
	"io"
	"math"
	"os"
	"os/exec"
	"strings"
)

const (
	textoSinFondo = "No encontré un fondo de un solo color en el video. Probá sin -f."
	textoSinNada  = "Después de sacar el fondo no quedó casi nada del video. Probá sin -f."
)

const (
	ladoAnalisis  = 320   // el fondo y la caja se miden con el video achicado a 320x320 (deformado)
	ladoRecortado = 512   // lienzo del intermedio sin fondo
	bandaOrilla   = 6     // ancho de la orilla que se mira, en píxeles de análisis (~2 %)
	apoyoOrilla   = 0.60  // parte de la orilla que tiene que ser del color del fondo en cada fotograma
	saturado      = 60    // diferencia entre canales a partir de la cual el fondo es "de color"
	dominante     = 40    // cuánto le saca el canal verde o azul a los otros para ser pantalla verde/azul
	manchaBusca   = 12    // grupos más chicos (píxeles de análisis) no agrandan la caja
	manchaSalida  = 48    // grupos más chicos en el resultado son ruido
	minimoObjeto  = 0.003 // si en ningún fotograma queda al menos esta parte, no hay objeto
	margenCaja    = 0.03  // margen alrededor del objeto, relativo a la caja
)

// fondoLiso es el color de fondo encontrado y cómo se lo reconoce.
type fondoLiso struct {
	r, g, b   int
	cromatico bool    // con color: manda el tono y se toleran sombras y degradados
	pantalla  int     // 1 = verde, 2 = azul: se saca en todos lados y se limpia el derrame; 0 = solo desde la orilla
	cerca     float32 // hasta esta distancia es fondo seguro
	lejos     float32 // tolerancia máxima (entre fotogramas y en el borde suavizado)
}

func nuevoFondo(r, g, b int) fondoLiso {
	f := fondoLiso{r: r, g: g, b: b, cerca: 28, lejos: 44}
	if max(r, g, b)-min(r, g, b) < saturado {
		return f
	}
	f.cromatico = true
	cb, cr := croma(r, g, b)
	// nunca tanto como para llevarse los grises (distancia al gris = saturación del fondo)
	f.lejos = float32(math.Min(60, 0.7*math.Hypot(float64(cb), float64(cr))))
	f.cerca = 0.65 * f.lejos
	switch {
	case g-max(r, b) >= dominante:
		f.pantalla = 1
	case b-max(r, g) >= dominante:
		f.pantalla = 2
	}
	return f
}

func croma(r, g, b int) (cb, cr float32) {
	return -0.1687*float32(r) - 0.3313*float32(g) + 0.5*float32(b), 0.5*float32(r) - 0.4187*float32(g) - 0.0813*float32(b)
}

// distancia del color de un píxel al del fondo, en la escala de cerca y lejos.
func (f *fondoLiso) distancia(r, g, b byte) float32 {
	dr, dg, db := int(r)-f.r, int(g)-f.g, int(b)-f.b
	if !f.cromatico {
		return float32(max(abs(dr), abs(dg), abs(db)))
	}
	cb, cr := croma(dr, dg, db)
	// el brillo pesa poco: recién una diferencia de 100 llega a la tolerancia máxima
	brillo := float32(0.299*float32(dr)+0.587*float32(dg)+0.114*float32(db)) * f.lejos / 100
	return max(float32(math.Sqrt(float64(cb*cb+cr*cr))), brillo, -brillo)
}

// colorDeOrilla devuelve el color que domina la orilla de un fotograma rgb24, y si alcanza para ser
// un fondo: la mayoría de la orilla y la mayor parte de al menos tres de sus lados (el cuarto puede
// estar tapado, como una persona cortada abajo).
func colorDeOrilla(c []byte, ancho, alto int) (fondoLiso, bool) {
	var pix [4][]int // arriba, abajo, izquierda, derecha
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			lado := -1
			switch {
			case y < bandaOrilla:
				lado = 0
			case y >= alto-bandaOrilla:
				lado = 1
			case x < bandaOrilla:
				lado = 2
			case x >= ancho-bandaOrilla:
				lado = 3
			}
			if lado >= 0 {
				pix[lado] = append(pix[lado], (y*ancho+x)*3)
			}
		}
	}
	var cuenta [4096]int
	var suma [4096][3]int
	mejor := 0
	for _, lado := range pix {
		for _, p := range lado {
			k := int(c[p]>>4)<<8 | int(c[p+1]>>4)<<4 | int(c[p+2]>>4)
			cuenta[k]++
			for i := 0; i < 3; i++ {
				suma[k][i] += int(c[p+i])
			}
			if cuenta[k] > cuenta[mejor] {
				mejor = k
			}
		}
	}
	n := max(1, cuenta[mejor])
	f := nuevoFondo(suma[mejor][0]/n, suma[mejor][1]/n, suma[mejor][2]/n)
	// se afina el color con todo lo parecido (el ruido y los degradados caen en varios casilleros)
	var partes [4]float64
	total, iguales := 0, 0
	for vuelta := 0; vuelta < 3; vuelta++ {
		var s [3]int
		total, iguales = 0, 0
		for i, lado := range pix {
			m := 0
			for _, p := range lado {
				if f.distancia(c[p], c[p+1], c[p+2]) <= f.lejos {
					m++
					s[0], s[1], s[2] = s[0]+int(c[p]), s[1]+int(c[p+1]), s[2]+int(c[p+2])
				}
			}
			partes[i] = float64(m) / float64(max(1, len(lado)))
			total, iguales = total+len(lado), iguales+m
		}
		if iguales == 0 {
			return f, false
		}
		f = nuevoFondo(s[0]/iguales, s[1]/iguales, s[2]/iguales)
	}
	lados := 0
	for _, p := range partes {
		if p >= 0.5 {
			lados++
		}
	}
	return f, float64(iguales) >= apoyoOrilla*float64(total) && lados >= 3
}

// fondoComun decide si los fotogramas tienen el mismo fondo liso y devuelve su color.
func fondoComun(cuadros [][]byte, ancho, alto int) (fondoLiso, bool) {
	var vistos []fondoLiso
	var r, g, b int
	for _, c := range cuadros {
		f, ok := colorDeOrilla(c, ancho, alto)
		if !ok {
			return f, false
		}
		for _, o := range vistos {
			if o.distancia(byte(f.r), byte(f.g), byte(f.b)) > o.lejos {
				return f, false
			}
		}
		vistos = append(vistos, f)
		r, g, b = r+f.r, g+f.g, b+f.b
	}
	n := len(vistos)
	if n == 0 {
		return fondoLiso{}, false
	}
	return nuevoFondo(r/n, g/n, b/n), true
}

// llave saca el fondo de fotogramas de un mismo tamaño, reusando sus buffers.
type llave struct {
	f           fondoLiso
	ancho, alto int
	dist        []float32
	capa        []uint8 // 1 = fondo; 2..5 = a 1..4 píxeles del fondo; 0 = lejos del fondo
	visto       []bool
	pila, cola  []int32
}

func nuevaLlave(f fondoLiso, ancho, alto int) *llave {
	n := ancho * alto
	return &llave{f: f, ancho: ancho, alto: alto, dist: make([]float32, n), capa: make([]uint8, n), visto: make([]bool, n)}
}

// vecinos llama a fn con los 4 vecinos de p.
func (k *llave) vecinos(p int32, fn func(int32)) {
	x, y := int(p)%k.ancho, int(p)/k.ancho
	if x > 0 {
		fn(p - 1)
	}
	if x < k.ancho-1 {
		fn(p + 1)
	}
	if y > 0 {
		fn(p - int32(k.ancho))
	}
	if y < k.alto-1 {
		fn(p + int32(k.ancho))
	}
}

// marcarFondo llena capa con 1 donde el fotograma rgb24 es fondo: en pantalla verde o azul, todo lo
// de ese color; en los demás colores, solo lo conectado con la orilla (no se agujerean ojos ni ropa).
func (k *llave) marcarFondo(c []byte) {
	clear(k.capa)
	for p := range k.dist {
		k.dist[p] = k.f.distancia(c[p*3], c[p*3+1], c[p*3+2])
		if k.f.pantalla != 0 && k.dist[p] < k.f.cerca {
			k.capa[p] = 1
		}
	}
	if k.f.pantalla != 0 {
		return
	}
	k.pila = k.pila[:0]
	sembrar := func(p int32) {
		if k.capa[p] == 0 && k.dist[p] < k.f.cerca {
			k.capa[p] = 1
			k.pila = append(k.pila, p)
		}
	}
	for x := 0; x < k.ancho; x++ {
		sembrar(int32(x))
		sembrar(int32((k.alto-1)*k.ancho + x))
	}
	for y := 0; y < k.alto; y++ {
		sembrar(int32(y * k.ancho))
		sembrar(int32(y*k.ancho + k.ancho - 1))
	}
	for len(k.pila) > 0 {
		p := k.pila[len(k.pila)-1]
		k.pila = k.pila[:len(k.pila)-1]
		k.vecinos(p, sembrar)
	}
}

// grupos recorre los grupos conectados de píxeles con dentro(p) y llama a fn con cada uno.
func (k *llave) grupos(dentro func(int32) bool, fn func([]int32)) {
	clear(k.visto)
	for inicio := range k.visto {
		if k.visto[inicio] || !dentro(int32(inicio)) {
			continue
		}
		k.visto[inicio] = true
		k.cola = append(k.cola[:0], int32(inicio))
		for i := 0; i < len(k.cola); i++ {
			k.vecinos(k.cola[i], func(v int32) {
				if !k.visto[v] && dentro(v) {
					k.visto[v] = true
					k.cola = append(k.cola, v)
				}
			})
		}
		fn(k.cola)
	}
}

// recortar pasa un fotograma rgb24 a rgba sin el fondo, con el borde suavizado y sin el derrame.
func (k *llave) recortar(c, rgba []byte) {
	k.marcarFondo(c)
	// capas alrededor del fondo, para tocar solo el borde del objeto
	frente := k.pila[:0]
	for p, v := range k.capa {
		if v == 1 {
			frente = append(frente, int32(p))
		}
	}
	for nivel, desde := uint8(2), 0; nivel <= 5; nivel++ {
		hasta := len(frente)
		for _, p := range frente[desde:hasta] {
			k.vecinos(p, func(v int32) {
				if k.capa[v] == 0 {
					k.capa[v] = nivel
					frente = append(frente, v)
				}
			})
		}
		desde = hasta
	}
	k.pila = frente[:0]
	color := [3]int{k.f.r, k.f.g, k.f.b}
	techo := 1.6 * k.f.lejos
	for p, capa := range k.capa {
		o := rgba[p*4 : p*4+4]
		o[0], o[1], o[2], o[3] = c[p*3], c[p*3+1], c[p*3+2], 255
		switch {
		case capa == 1:
			o[3] = 0
			continue
		case capa == 0:
			continue
		}
		if capa <= 3 { // borde: la mezcla con el fondo queda semitransparente y se le quita ese color
			if a := (k.dist[p] - k.f.cerca) / (techo - k.f.cerca); a < 1 {
				a = max(a, 0)
				o[3] = uint8(255 * a)
				for i := 0; i < 3; i++ {
					limpio := float32(color[i]) + float32(int(o[i])-color[i])/max(a, 0.35)
					o[i] = uint8(max(0, min(255, limpio)))
				}
			}
		}
		if canal := k.f.pantalla; canal != 0 { // derrame del verde o del azul, solo cerca del borde
			o[canal] = min(o[canal], max(o[0], o[3-canal]))
		}
	}
	k.grupos(func(p int32) bool { return rgba[p*4+3] != 0 }, func(g []int32) {
		if len(g) < manchaSalida {
			for _, p := range g {
				rgba[p*4+3] = 0
			}
		}
	})
}

// sangrar deja negro lo transparente, salvo los píxeles pegados al objeto, que toman su color: así al
// achicar o al comprimir no aparece un filo oscuro ni del color del fondo.
func (k *llave) sangrar(rgba []byte) {
	for p := range k.visto {
		k.visto[p] = rgba[p*4+3] != 0
		if !k.visto[p] {
			rgba[p*4], rgba[p*4+1], rgba[p*4+2] = 0, 0, 0
		}
	}
	frente := k.pila[:0]
	for p, v := range k.visto {
		if v {
			frente = append(frente, int32(p))
		}
	}
	for vuelta, desde := 0, 0; vuelta < 3; vuelta++ {
		hasta := len(frente)
		for _, p := range frente[desde:hasta] {
			k.vecinos(p, func(v int32) {
				if !k.visto[v] {
					k.visto[v] = true
					copy(rgba[v*4:v*4+3], rgba[p*4:p*4+3])
					frente = append(frente, v)
				}
			})
		}
		desde = hasta
	}
	k.pila = frente[:0]
}

// cajaObjeto junta, fotograma por fotograma, la zona [x0,x1) x [y0,y1) que ocupa el objeto y la mayor
// parte de la imagen que llegó a ocupar.
func (k *llave) cajaObjeto(c []byte, caja *rectangulo, mayor *float64) {
	k.marcarFondo(c)
	total := 0
	k.grupos(func(p int32) bool { return k.capa[p] == 0 }, func(g []int32) {
		if len(g) < manchaBusca {
			return
		}
		total += len(g)
		for _, p := range g {
			x, y := int(p)%k.ancho, int(p)/k.ancho
			caja.x0, caja.y0, caja.x1, caja.y1 = min(caja.x0, x), min(caja.y0, y), max(caja.x1, x+1), max(caja.y1, y+1)
		}
	})
	*mayor = math.Max(*mayor, float64(total)/float64(len(k.capa)))
}

// soloBandas dice si el recorte de barras negras saca bandas enteras (arriba y abajo, o a los lados).
// Si recorta en las dos direcciones no son barras: es el fondo negro alrededor del objeto.
func soloBandas(recorte string) bool {
	return strings.HasPrefix(recorte, "crop=iw*1.0000:") || strings.Contains(recorte, ":ih*1.0000:")
}

// medirFondo busca el fondo liso y la caja del objeto en los primeros `segundos`, con el filtro
// `previo` ya aplicado. ok es false si no hay un fondo de un solo color.
func (h *Herramientas) medirFondo(ctx context.Context, t *trabajo, previo string, fps int, segundos float64) (
	f fondoLiso, caja rectangulo, mayor float64, ok bool, err error) {
	const n = ladoAnalisis
	t.n++
	salida := t.ruta("analisis-" + itoa(t.n) + ".rgb")
	defer os.Remove(salida)
	_, stderr, err := h.correr(ctx, "-v", "error", "-y", "-i", t.entrada, "-t", fmtSeg(segundos), "-an",
		"-vf", unirFiltros(previo, "fps="+itoa(fps), "scale="+itoa(n)+":"+itoa(n)+":flags=area", "format=rgb24"),
		"-f", "rawvideo", salida)
	if err != nil {
		if ctx.Err() != nil {
			return f, caja, 0, false, ctx.Err()
		}
		return f, caja, 0, false, fallo("ffmpeg no pudo leer el video para sacar el fondo", err, stderr)
	}
	archivo, err := os.Open(salida)
	if err != nil {
		return f, caja, 0, false, err
	}
	defer archivo.Close()
	info, err := archivo.Stat()
	if err != nil {
		return f, caja, 0, false, err
	}
	const peso = n * n * 3
	cuadros := info.Size() / peso
	if cuadros == 0 {
		return f, caja, 0, false, usuario(textoSinFondo)
	}
	var muestras [][]byte
	for _, i := range []int64{0, cuadros / 2, cuadros - 1} {
		c := make([]byte, peso)
		if _, err := archivo.ReadAt(c, i*peso); err != nil {
			return f, caja, 0, false, err
		}
		muestras = append(muestras, c)
	}
	if f, ok = fondoComun(muestras, n, n); !ok {
		return f, caja, 0, false, nil
	}
	k := nuevaLlave(f, n, n)
	caja = rectangulo{n, n, 0, 0}
	lector := bufio.NewReaderSize(archivo, 1<<20)
	c := make([]byte, peso)
	for i := int64(0); i < cuadros; i++ {
		if ctx.Err() != nil {
			return f, caja, 0, false, ctx.Err()
		}
		if _, err := io.ReadFull(lector, c); err != nil {
			return f, caja, 0, false, err
		}
		k.cajaObjeto(c, &caja, &mayor)
	}
	return f, caja, mayor, true, nil
}

func unirFiltros(filtros ...string) string {
	var hay []string
	for _, f := range filtros {
		if f != "" {
			hay = append(hay, f)
		}
	}
	return strings.Join(hay, ",")
}

// sinFondo arma el video intermedio de /sa -f (512x512 con transparencia) y devuelve un trabajo que
// lo tiene como entrada. `recorte` es el rectángulo de -l o las barras negras; con circulo, además,
// queda dentro de un círculo.
func (h *Herramientas) sinFondo(ctx context.Context, t *trabajo, orig infoMedio, segundos float64,
	recorte string, conRectangulo, circulo bool) (*trabajo, error) {
	fps := max(1, min(fpsMaxSticker, orig.fps))
	// unas barras negras de verdad no son el fondo: primero se prueba sin ellas (salvo que adentro
	// también sea negro, que entonces el fondo es el negro de toda la imagen)
	previos := []string{recorte}
	if !conRectangulo && recorte != "" {
		previos = []string{""}
		if soloBandas(recorte) {
			previos = []string{recorte, ""}
		}
	}
	var (
		f      fondoLiso
		caja   rectangulo
		mayor  float64
		ok     bool
		previo string
		err    error
	)
	for i, p := range previos {
		previo = p
		if f, caja, mayor, ok, err = h.medirFondo(ctx, t, p, fps, segundos); err != nil {
			return nil, err
		}
		negro := max(f.r, f.g, f.b) < oscuro
		if ok && (i == len(previos)-1 || !negro) {
			break
		}
	}
	if !ok {
		return nil, usuario(textoSinFondo)
	}
	if mayor < minimoObjeto || caja.x1 <= caja.x0 || caja.y1 <= caja.y0 {
		return nil, usuario(textoSinNada)
	}
	// margen: cubre el suavizado y lo que el achicado del análisis no llega a ver
	mx := max(3, int(margenCaja*float64(caja.x1-caja.x0)))
	my := max(3, int(margenCaja*float64(caja.y1-caja.y0)))
	caja = rectangulo{max(0, caja.x0-mx), max(0, caja.y0-my), min(ladoAnalisis, caja.x1+mx), min(ladoAnalisis, caja.y1+my)}
	const l = ladoRecortado
	hex := []byte("0x000000")
	for i, v := range []int{f.r, f.g, f.b} {
		hex[2+2*i], hex[3+2*i] = "0123456789abcdef"[v>>4], "0123456789abcdef"[v&15]
	}
	filtro := unirFiltros(previo, "fps="+itoa(fps), filtroRecorte(caja, ladoAnalisis, ladoAnalisis),
		"scale="+itoa(l)+":"+itoa(l)+":force_original_aspect_ratio=decrease:flags=lanczos", "format=rgb24",
		"pad="+itoa(l)+":"+itoa(l)+":(ow-iw)/2:(oh-ih)/2:color="+string(hex))
	var mascara []byte
	if circulo {
		mascara = mascaraDeCirculo(l)
	}
	t.n++
	salida := t.ruta("sinfondo-" + itoa(t.n) + ".mkv")
	if err := h.quitarFondo(ctx, t.entrada, salida, filtro, fps, segundos, nuevaLlave(f, l, l), mascara); err != nil {
		return nil, err
	}
	return &trabajo{dir: t.dir, entrada: salida, n: t.n, sinMezcla: true}, nil
}

// quitarFondo pasa el video por dos ffmpeg unidos por tuberías, sacando el fondo de cada fotograma, y
// lo guarda con transparencia y sin pérdida (FFV1).
func (h *Herramientas) quitarFondo(ctx context.Context, entrada, salida, filtro string, fps int, segundos float64,
	k *llave, mascara []byte) error {
	ctx, cancelar := context.WithCancel(ctx)
	defer cancelar()
	tam := itoa(k.ancho) + "x" + itoa(k.alto)
	orden := func(args ...string) (*exec.Cmd, *strings.Builder) {
		cmd := exec.CommandContext(ctx, h.ejecutable(), args...)
		cmd.Env = append(os.Environ(), h.Entorno...)
		ocultarVentana(cmd)
		errores := &strings.Builder{}
		cmd.Stderr = errores
		return cmd, errores
	}
	lee, erroresLee := orden("-v", "error", "-i", entrada, "-t", fmtSeg(segundos), "-an", "-vf", filtro,
		"-pix_fmt", "rgb24", "-f", "rawvideo", "-")
	escribe, erroresEscribe := orden("-v", "error", "-y", "-f", "rawvideo", "-pix_fmt", "rgba", "-s", tam,
		"-r", itoa(fps), "-i", "-", "-c:v", "ffv1", "-level", "3", "-slices", "4", "-threads", "4",
		"-pix_fmt", "bgra", salida)
	cuadros, err := lee.StdoutPipe()
	if err != nil {
		return err
	}
	destino, err := escribe.StdinPipe()
	if err != nil {
		return err
	}
	if err := lee.Start(); err != nil {
		return err
	}
	if err := escribe.Start(); err != nil {
		cancelar()
		lee.Wait()
		return err
	}
	c, rgba := make([]byte, k.ancho*k.alto*3), make([]byte, k.ancho*k.alto*4)
	var errTubo error
	for {
		if _, err := io.ReadFull(cuadros, c); err != nil {
			break // fin del video (si ffmpeg falló, lo dice Wait)
		}
		k.recortar(c, rgba)
		for p, m := range mascara {
			if m < 255 {
				rgba[p*4+3] = uint8(int(rgba[p*4+3]) * int(m) / 255)
			}
		}
		k.sangrar(rgba)
		if _, errTubo = destino.Write(rgba); errTubo != nil {
			cancelar()
			break
		}
	}
	destino.Close()
	errEscribe := escribe.Wait()
	errLee := lee.Wait()
	switch {
	case errTubo != nil && errEscribe != nil:
		return fallo("ffmpeg no pudo guardar el video sin fondo", errEscribe, erroresEscribe.String())
	case errLee != nil:
		return fallo("ffmpeg no pudo leer el video para sacar el fondo", errLee, erroresLee.String())
	case errEscribe != nil:
		return fallo("ffmpeg no pudo guardar el video sin fondo", errEscribe, erroresEscribe.String())
	}
	return errTubo
}

// sinRastro marca cada cuadro del webp animado como "reemplazar" en vez de "mezclar con el anterior"
// (bit 1 de las banderas del ANMF). Los cuadros son del lienzo entero, y con transparencia la mezcla
// dejaría a la vista las posiciones anteriores del objeto.
func sinRastro(webp []byte) ([]byte, error) {
	fr, err := leerFragmentos(webp)
	if err != nil {
		return nil, err
	}
	for i, f := range fr {
		if f.id == "ANMF" && len(f.datos) >= 16 {
			d := append([]byte(nil), f.datos...)
			d[15] |= 0x02
			fr[i].datos = d
		}
	}
	return armarWebp(fr), nil
}

func abs(v int) int { return max(v, -v) }
