package ayuda

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	// anchoPantalla es el ancho máximo (en caracteres) de las líneas de título, información y comando,
	// pensado para una burbuja de celular. Las descripciones no se parten: WhatsApp las acomoda solo.
	anchoPantalla = 34
	// anchoComando es hasta dónde se agregan alias a la línea del comando. En el celular la burbuja
	// admite unos 30 caracteres por línea; un alias que pasa de ahí se omite.
	anchoComando = 30
)

// Comando es un comando visible en la ayuda. Quien llama pasa solo los encendidos.
type Comando struct {
	Nombre      string   // sin prefijo, p. ej. "s" o "bot on"
	Alias       []string // sin prefijo
	Descripcion string
	Categoria   string // "basicos", "juegos", "economia", "grupo", "avanzadas" o "propios"
	Uso         string // opcional, p. ej. "<enlace>"
}

// Datos son los datos dinámicos del mensaje.
type Datos struct {
	NombreBot      string
	Version        string
	Estado         string
	EncendidoDesde time.Time
	Ahora          time.Time // si es cero se usa time.Now()
	Prefijo        string    // p. ej. "."; vacío = "."
	Comandos       []Comando
	Categoria      string // argumento de ".ayuda juegos"; vacío = vista general
}

// Banner dice qué medio va con el texto (tipo "ninguno", "imagen" o "gif").
// Mensaje es un único mensaje: si hay banner, Texto es el pie de esa imagen o GIF.
// Mensaje.Texto vacío = no responder.
//
// LineaMasLarga es el ancho en caracteres de la línea más larga de comando, título e información.
// No cuenta descripciones, saludo, pie, enlace ni URL (esas líneas las acomoda WhatsApp).
type Mensaje struct {
	Texto         string
	Banner        Banner
	Recortado     bool
	Categorias    []string // categorías que aparecen completas, en orden
	LineaMasLarga int

	// continua[i] es true si la línea i sigue a la anterior dentro del mismo bloque (descripción,
	// línea de comando partida, título partido). La vista previa no corta "Leer más" antes de ella.
	continua []bool
}

// lin es una línea lógica del mensaje.
type lin struct {
	t        string
	continua bool // ver Mensaje.continua
	ancho    int  // para LineaMasLarga; 0 = no se mide
}

var ordenCategorias = []string{"basicos", "juegos", "economia", "grupo", "avanzadas", "propios"}

var nombresCategorias = map[string]string{
	"basicos":   "Básicos",
	"juegos":    "Juegos",
	"economia":  "Economía",
	"grupo":     "Grupo",
	"avanzadas": "Avanzadas",
	"propios":   "Comandos de este bot",
}

// Categorias devuelve los ids de categoría en el orden por defecto.
func Categorias() []string { return slices.Clone(ordenCategorias) }

// NombreCategoria devuelve el nombre visible de una categoría, o "" si no existe.
func NombreCategoria(id string) string { return nombresCategorias[id] }

func esCategoria(id string) bool {
	_, ok := nombresCategorias[id]
	return ok
}

// IDCategoria convierte lo que escribe el usuario en el id de categoría: el id ("juegos") o el nombre
// visible con o sin acentos ("Economía", "economia", "Comandos de este bot"). "" si no existe.
func IDCategoria(texto string) string {
	n := normalizarNombre(texto)
	for _, id := range ordenCategorias {
		if n == id || n == normalizarNombre(nombresCategorias[id]) {
			return id
		}
	}
	return ""
}

// normalizarNombre pasa a minúsculas, quita los acentos (los de acentuadas) y junta los espacios.
func normalizarNombre(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if ap, ok := acentuadas[r]; ok {
			r = ap[0]
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

type generador struct {
	c       Configuracion
	d       Datos
	prefijo string
	ahora   time.Time
	grupos  map[string][]Comando
	comodin *strings.Replacer
}

// Generar arma el mensaje de .ayuda. cfg debe venir de Predeterminada() o de Almacen.Config();
// los valores que no son válidos se reemplazan por los de fábrica sin fallar. Si cfg.Activo es
// false, devuelve Texto vacío.
func Generar(cfg Configuracion, d Datos) Mensaje {
	c := normalizar(cfg)
	if !c.Activo {
		return Mensaje{Banner: Banner{Tipo: "ninguno"}, Categorias: []string{}}
	}
	g := &generador{c: c, d: d, prefijo: ".", ahora: d.Ahora}
	if d.Prefijo != "" {
		g.prefijo = d.Prefijo
	}
	if g.ahora.IsZero() {
		g.ahora = time.Now()
	}
	g.grupos = agrupar(d.Comandos)
	g.comodin = strings.NewReplacer(
		"{bot}", d.NombreBot,
		"{version}", d.Version,
		"{prefijo}", g.prefijo,
		"{estado}", d.Estado,
		"{encendido}", g.encendidoTexto(),
		"{tiempo}", g.tiempoTexto(),
		"{comandos}", strconv.Itoa(g.total()),
	)

	banner := Banner{Tipo: "ninguno"}
	if c.Banner.Tipo != "ninguno" {
		banner = c.Banner
	}
	orden := g.orden()
	cat := IDCategoria(d.Categoria)
	var ls []lin
	var recortado bool
	cats := []string{}
	if cat != "" && slices.Contains(orden, cat) {
		ls, recortado = g.especifica(cat)
		cats = []string{cat}
	} else {
		ls, recortado, cats = g.general(orden)
	}
	m := mensaje(ls, recortado, cats)
	m.Banner = banner
	return m
}

// mensaje une las líneas lógicas en el texto y calcula LineaMasLarga.
func mensaje(ls []lin, recortado bool, cats []string) Mensaje {
	ts := make([]string, len(ls))
	cont := make([]bool, len(ls))
	ancho := 0
	for i, l := range ls {
		ts[i], cont[i] = l.t, l.continua
		ancho = max(ancho, l.ancho)
	}
	return Mensaje{Texto: strings.Join(ts, "\n"), Recortado: recortado, Categorias: cats, LineaMasLarga: ancho, continua: cont}
}

// unir devuelve el texto de las líneas, separadas por salto de línea.
func unir(ls []lin) string {
	ts := make([]string, len(ls))
	for i, l := range ls {
		ts[i] = l.t
	}
	return strings.Join(ts, "\n")
}

func agrupar(cmds []Comando) map[string][]Comando {
	out := map[string][]Comando{}
	for _, c := range cmds {
		c.Nombre = strings.TrimSpace(c.Nombre)
		if c.Nombre == "" || !esCategoria(c.Categoria) {
			continue
		}
		out[c.Categoria] = append(out[c.Categoria], c)
	}
	return out
}

func (g *generador) total() int {
	n := 0
	for _, cs := range g.grupos {
		n += len(cs)
	}
	return n
}

// orden devuelve las categorías visibles con comandos: primero categorias_orden, luego el orden por
// defecto (que empieza por basicos). Las ocultas no aparecen.
func (g *generador) orden() []string {
	var out []string
	for _, id := range append(slices.Clone(g.c.CategoriasOrden), ordenCategorias...) {
		if slices.Contains(out, id) || slices.Contains(g.c.CategoriasOcultas, id) || len(g.grupos[id]) == 0 {
			continue
		}
		out = append(out, id)
	}
	return out
}

// general arma la vista general: las categorías que quepan completas y, para el resto, una línea
// con el comando de ayuda de cada una.
func (g *generador) general(orden []string) ([]lin, bool, []string) {
	lim := g.c.LimiteCaracteres
	recortado := false
	ensamblar := func(conFijos bool, incl, resto []string) []lin {
		bs := [][]lin{g.bloqueTitulo()}
		if conFijos {
			bs = append(bs, g.textoLibre(g.c.Saludo, "normal"), g.bloqueInfo())
		}
		for _, id := range incl {
			bs = append(bs, g.bloqueCategoria(id))
		}
		bs = append(bs, g.bloqueOtras(resto))
		if conFijos {
			bs = append(bs, g.textoLibre(g.c.Pie, g.c.Estilos.Pie))
		}
		bs = append(bs, g.bloqueEnlace())
		return componer(bs...)
	}
	conFijos := true
	if utf8Len(unir(ensamblar(true, nil, orden))) > lim {
		// Ni siquiera entra el título con las categorías de ayuda: se quitan saludo, información y pie.
		conFijos = false
		recortado = true
	}
	var incl []string
	for _, id := range orden {
		cand := append(slices.Clone(incl), id)
		if utf8Len(unir(ensamblar(conFijos, cand, sinEstas(orden, cand)))) <= lim {
			incl = cand
		}
	}
	return ensamblar(conFijos, incl, sinEstas(orden, incl)), recortado, incl
}

// especifica arma una sola categoría completa. Si no entra en el límite, corta por comando entero.
func (g *generador) especifica(id string) ([]lin, bool) {
	lim := g.c.LimiteCaracteres
	titulo := g.bloqueTitulo()
	pie := g.textoLibre(g.c.Pie, g.c.Estilos.Pie)
	enlace := g.bloqueEnlace()
	cabecera := g.encabezadoCategoria(id)
	var lineas [][]lin
	for _, c := range g.grupos[id] {
		lineas = append(lineas, g.lineasComando(c))
	}
	armar := func(k int, conPie bool) []lin {
		bloque := slices.Clone(cabecera)
		for _, l := range lineas[:k] {
			bloque = append(bloque, l...)
		}
		if conPie {
			return componer(titulo, bloque, pie, enlace)
		}
		return componer(titulo, bloque, enlace)
	}
	conPie, recortado := true, false
	if utf8Len(unir(armar(0, true))) > lim {
		conPie, recortado = false, true
	}
	k := 0
	for k < len(lineas) && utf8Len(unir(armar(k+1, conPie))) <= lim {
		k++
	}
	if k < len(lineas) {
		recortado = true
	}
	return armar(k, conPie), recortado
}

func (g *generador) bloqueTitulo() []lin {
	return envolver(partir(g.estilizarTitulo(g.comodin.Replace(g.c.Titulo), g.c.Estilos.Titulo), "*", "*", "*", g.prefijo), true)
}

// estilizarTitulo estiliza un título de todo o nada: si después de estilizar queda alguna letra sin
// convertir (acentos con "dejar", o q y x en versalitas) mezclada con letras convertidas, el título
// entero se muestra sin estilo Unicode (así no queda "ʙáꜱɪᴄᴏꜱ"). Las palabras protegidas (comandos,
// URL, menciones) no cuentan.
func (g *generador) estilizarTitulo(texto, est string) []string {
	palabras := estilizarPalabras(texto, est, g.c.Estilos.Acentos, g.prefijo)
	originales := strings.Fields(texto)
	if len(originales) != len(palabras) {
		return palabras
	}
	var sinConvertir, convertidas bool
	for i, o := range originales {
		if protegida(o, g.prefijo) {
			continue
		}
		for _, r := range palabras[i] {
			switch {
			case esCombinante(r):
			case esLetraAscii(r), acentuada(r):
				sinConvertir = true
			case unicode.IsLetter(r):
				convertidas = true
			}
		}
	}
	if sinConvertir && convertidas {
		return originales
	}
	return palabras
}

// textoLibre es un texto del usuario (saludo, pie): cada línea del texto queda como una línea lógica
// (WhatsApp la acomoda al ancho de la pantalla) y las líneas en blanco repetidas se colapsan.
// est = "normal" no estiliza. No se mide para LineaMasLarga.
func (g *generador) textoLibre(texto, est string) []lin {
	if strings.TrimSpace(texto) == "" {
		return nil
	}
	var out []lin
	for _, p := range strings.Split(g.comodin.Replace(texto), "\n") {
		palabras := estilizarPalabras(p, est, g.c.Estilos.Acentos, g.prefijo)
		if len(palabras) == 0 {
			if len(out) > 0 && out[len(out)-1].t != "" {
				out = append(out, lin{})
			}
			continue
		}
		out = append(out, lin{t: strings.Join(palabras, " ")})
	}
	for len(out) > 0 && out[len(out)-1].t == "" {
		out = out[:len(out)-1]
	}
	return out
}

// bloqueInfo son los datos dinámicos del bot, según la sección mostrar.
func (g *generador) bloqueInfo() []lin {
	m, d := g.c.Mostrar, g.d
	type dato struct{ etiqueta, valor string }
	var datos []dato
	if m.Nombre && d.NombreBot != "" {
		datos = append(datos, dato{"Bot", d.NombreBot})
	}
	if m.Version && d.Version != "" {
		datos = append(datos, dato{"Versión", d.Version})
	}
	if m.Estado && d.Estado != "" {
		datos = append(datos, dato{"Estado", d.Estado})
	}
	if m.EncendidoDesde && !d.EncendidoDesde.IsZero() {
		datos = append(datos, dato{"Encendido desde", g.encendidoTexto()})
	}
	if m.TiempoEncendido && !d.EncendidoDesde.IsZero() {
		datos = append(datos, dato{"Tiempo encendido", g.tiempoTexto()})
	}
	if m.CantidadComandos {
		datos = append(datos, dato{"Comandos", strconv.Itoa(g.total())})
	}
	var out []lin
	for _, x := range datos {
		palabras := estilizarPalabras(x.etiqueta+":", g.c.Estilos.Informacion, g.c.Estilos.Acentos, g.prefijo)
		palabras = append(palabras, strings.Fields(x.valor)...)
		out = append(out, envolver(partir(palabras, "", "  ", "", g.prefijo), true)...)
	}
	return out
}

func (g *generador) encendidoTexto() string {
	if g.d.EncendidoDesde.IsZero() {
		return ""
	}
	return g.d.EncendidoDesde.Format("02/01 15:04")
}

func (g *generador) tiempoTexto() string {
	if g.d.EncendidoDesde.IsZero() {
		return ""
	}
	return formatoTiempo(g.ahora.Sub(g.d.EncendidoDesde))
}

// formatoTiempo: "recién encendido" (menos de un minuto), "45 min", "3 h 12 min" o "2 d 4 h".
func formatoTiempo(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	min := int(d / time.Minute)
	switch {
	case min == 0:
		return "recién encendido"
	case min < 60:
		return fmt.Sprintf("%d min", min)
	case min < 24*60:
		return fmt.Sprintf("%d h %d min", min/60, min%60)
	default:
		return fmt.Sprintf("%d d %d h", min/(24*60), (min%(24*60))/60)
	}
}

func (g *generador) encabezadoCategoria(id string) []lin {
	return envolver(partir(g.estilizarTitulo(NombreCategoria(id), g.c.Estilos.Categorias), "*", "*", "*", g.prefijo), true)
}

func (g *generador) bloqueCategoria(id string) []lin {
	out := g.encabezadoCategoria(id)
	for _, c := range g.grupos[id] {
		out = append(out, g.lineasComando(c)...)
	}
	return out
}

// lineasComando arma un comando. La primera línea empieza exactamente con prefijo+nombre (o con
// `prefijo+nombre` en monoespaciado). Con distribucion "amplia", la descripción va en la línea
// siguiente, entera (sin sangría ni saltos); con "compacta", va después de " — " en la misma línea.
func (g *generador) lineasComando(c Comando) []lin {
	marca := func(s string) string {
		if g.c.ComandosFormato == "monoespaciado" {
			return "`" + s + "`"
		}
		return s
	}
	partes := []string{marca(g.prefijo + c.Nombre)}
	partes = append(partes, strings.Fields(c.Uso)...)
	cmd := strings.Join(partes, " ")
	for _, a := range g.aliasMostrados(c) {
		cand := cmd + " · " + marca(g.prefijo+a)
		if utf8Len(cand) > anchoComando {
			break
		}
		cmd = cand
	}
	ls := envolver(partir(strings.Fields(cmd), "", "", "", g.prefijo), true)
	desc := g.descripcion(c.Descripcion)
	if desc == "" {
		return ls
	}
	if g.c.Distribucion == "compacta" {
		ultima := &ls[len(ls)-1]
		ultima.t += " — " + desc
		return ls
	}
	return append(ls, lin{t: desc, continua: true})
}

// descripcion devuelve la descripción lista para mostrar, en una sola línea: se colapsan los espacios,
// se recorta a descripcion_max caracteres en límite de palabra (con "…") y se aplica el formato.
// El formato va después del recorte: "cursiva" (_así_, sin "_" ni "*" dentro), "normal" o "cita"
// ("> "). Si estilos.descripciones es un estilo Unicode, se aplica ese estilo y no la cursiva.
func (g *generador) descripcion(texto string) string {
	t := strings.Join(strings.Fields(texto), " ")
	if t == "" {
		return ""
	}
	t = recortarDescripcion(t, g.c.DescripcionMax)
	formato := g.c.DescripcionesFormato
	if est := g.c.Estilos.Descripciones; est != "normal" {
		t = strings.Join(estilizarPalabras(t, est, g.c.Estilos.Acentos, g.prefijo), " ")
	} else if formato == "cursiva" {
		t = strings.Join(strings.Fields(strings.NewReplacer("_", "", "*", "").Replace(t)), " ")
		if t == "" {
			return ""
		}
		t = "_" + t + "_"
	}
	if formato == "cita" {
		t = "> " + t
	}
	return t
}

// recortarDescripcion deja la descripción en hasta max caracteres visibles. Corta en el último límite
// de palabra que cabe y agrega "…". Una sola palabra más larga que max se corta a la fuerza.
func recortarDescripcion(t string, max int) string {
	if utf8Len(t) <= max {
		return t
	}
	palabras := strings.Fields(t)
	acc := ""
	for _, w := range palabras {
		cand := w
		if acc != "" {
			cand = acc + " " + w
		}
		if utf8Len(cand)+1 > max {
			break
		}
		acc = cand
	}
	if acc == "" {
		return cortarVisible(palabras[0], max-1) + "…"
	}
	return acc + "…"
}

// cortarVisible devuelve los primeros n caracteres visibles de s (las marcas combinantes van con su letra).
func cortarVisible(s string, n int) string {
	var b strings.Builder
	k := 0
	for _, r := range s {
		if !esCombinante(r) {
			if k == n {
				break
			}
			k++
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (g *generador) aliasMostrados(c Comando) []string {
	var al []string
	for _, a := range c.Alias {
		a = strings.TrimSpace(a)
		if a != "" && a != c.Nombre && !slices.Contains(al, a) {
			al = append(al, a)
		}
	}
	switch {
	case g.c.Alias == "ninguno":
		return nil
	case g.c.Alias == "uno" && len(al) > 1:
		return al[:1]
	}
	return al
}

// bloqueOtras son las categorías que no entraron: una línea por categoría con su comando de ayuda.
func (g *generador) bloqueOtras(ids []string) []lin {
	if len(ids) == 0 {
		return nil
	}
	out := envolver(partir(g.estilizarTitulo("Más categorías", g.c.Estilos.Categorias), "*", "*", "*", g.prefijo), true)
	for _, id := range ids {
		n := len(g.grupos[id])
		cuenta := "1 comando"
		if n != 1 {
			cuenta = strconv.Itoa(n) + " comandos"
		}
		out = append(out, envolver(partir([]string{g.prefijo + "ayuda", id, "—", cuenta}, "", "", "", g.prefijo), true)...)
	}
	return out
}

func (g *generador) bloqueEnlace() []lin {
	e := g.c.Enlace
	if !e.Activo || e.URL == "" {
		return nil
	}
	var out []lin
	if t := strings.Join(strings.Fields(e.Texto), " "); t != "" {
		out = append(out, lin{t: t})
	}
	return append(out, lin{t: e.URL})
}

// partir acomoda las palabras en líneas de hasta anchoPantalla caracteres (sin contar marcas
// combinantes). pre1 va delante de la primera línea, pre2 de las siguientes, suf al final de cada
// una. Las palabras no se parten; solo se recortan las que no son URL, comando ni mención y aun así
// no caben.
func partir(palabras []string, pre1, pre2, suf, prefijo string) []string {
	var out []string
	pre, linea, hay := pre1, "", false
	for _, w := range palabras {
		if w == "" {
			continue
		}
		disp := anchoPantalla - utf8Len(pre) - utf8Len(suf)
		w = acortar(w, disp, prefijo)
		if !hay {
			linea, hay = w, true
			continue
		}
		if utf8Len(linea)+1+utf8Len(w) <= disp {
			linea += " " + w
			continue
		}
		out = append(out, pre+linea+suf)
		pre, linea = pre2, w
	}
	if hay {
		out = append(out, pre+linea+suf)
	}
	return out
}

// envolver convierte líneas de texto en líneas lógicas: las que siguen a la primera son continuación.
// medir dice si cuentan para LineaMasLarga.
func envolver(ss []string, medir bool) []lin {
	out := make([]lin, len(ss))
	for i, s := range ss {
		out[i] = lin{t: s, continua: i > 0}
		if medir {
			out[i].ancho = utf8Len(s)
		}
	}
	return out
}

// acortar recorta con "…" una palabra larga que no es URL, comando ni mención.
func acortar(w string, max int, prefijo string) string {
	if protegida(w, prefijo) || utf8Len(w) <= max || max < 3 {
		return w
	}
	var b strings.Builder
	n := 0
	for _, r := range w {
		if esCombinante(r) {
			b.WriteRune(r)
			continue
		}
		if n == max-1 {
			break
		}
		b.WriteRune(r)
		n++
	}
	return b.String() + "…"
}

// utf8Len cuenta caracteres sin las marcas combinantes (lo que se ve en pantalla).
func utf8Len(s string) int {
	n := 0
	for _, r := range s {
		if !esCombinante(r) {
			n++
		}
	}
	return n
}

// componer une bloques con una línea en blanco entre ellos. Los bloques vacíos se saltan.
func componer(bloques ...[]lin) []lin {
	var lineas []lin
	for _, b := range bloques {
		if len(b) == 0 {
			continue
		}
		if len(lineas) > 0 {
			lineas = append(lineas, lin{})
		}
		lineas = append(lineas, b...)
	}
	return lineas
}

func sinEstas(orden, quitar []string) []string {
	var out []string
	for _, id := range orden {
		if !slices.Contains(quitar, id) {
			out = append(out, id)
		}
	}
	return out
}
