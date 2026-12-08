package ayuda

import (
	"strings"
	"testing"
	"time"
	"unicode"
)

var zonaPrueba = time.FixedZone("ART", -3*3600)

func comandosPrueba() []Comando {
	return []Comando{
		{Nombre: "s", Alias: []string{"sticker"}, Descripcion: "Convierte una imagen o video en sticker.", Categoria: "basicos"},
		{Nombre: "sa", Descripcion: "Sticker animado a partir de un video o GIF.", Categoria: "basicos"},
		{Nombre: "imagen", Descripcion: "Busca una imagen y la manda.", Categoria: "basicos", Uso: "<texto>"},
		{Nombre: "circular", Descripcion: "Convierte un video en círculo.", Categoria: "basicos"},
		{Nombre: "buscar", Alias: []string{"play"}, Descripcion: "Busca un video o canción y lo manda.", Categoria: "basicos"},
		{Nombre: "youtube", Descripcion: "Descarga un video de YouTube.", Categoria: "basicos", Uso: "<enlace>"},
		{Nombre: "youtube-m", Descripcion: "Descarga solo el audio de YouTube.", Categoria: "basicos", Uso: "<enlace>"},
		{Nombre: "ins", Alias: []string{"tiktok", "ig"}, Descripcion: "Baja un video de Instagram o TikTok.", Categoria: "basicos", Uso: "<enlace>"},
		{Nombre: "mica", Descripcion: "Comando de ejemplo.", Categoria: "basicos"},
		{Nombre: "ayuda", Descripcion: "Muestra esta ayuda.", Categoria: "basicos"},
		{Nombre: "bot on", Descripcion: "Enciende el bot en este grupo.", Categoria: "basicos"},
		{Nombre: "bot off", Descripcion: "Apaga el bot en este grupo.", Categoria: "basicos"},
		{Nombre: "crimen", Alias: []string{"crime"}, Descripcion: "Ganar monedas cometiendo un crimen. Si te agarran, pagás multa.", Categoria: "juegos"},
		{Nombre: "caraocruz", Alias: []string{"coinflip", "flip", "cf"}, Descripcion: "Apostar monedas a cara o cruz.", Categoria: "juegos"},
		{Nombre: "ruleta", Alias: []string{"roulette", "rt"}, Descripcion: "Apostar en la ruleta. Rojo y negro pagan el doble; verde o un número, 36 veces.", Categoria: "juegos"},
		{Nombre: "matar", Descripcion: "Eliminar a alguien en una batalla ficticia.", Categoria: "juegos"},
		{Nombre: "abrazar", Descripcion: "Darle un abrazo a alguien.", Categoria: "juegos"},
		{Nombre: "saldo", Alias: []string{"balance", "bal", "coins", "monedas"}, Descripcion: "Ver cuántas monedas tenés, o las de otra persona.", Categoria: "economia"},
		{Nombre: "diario", Alias: []string{"daily"}, Descripcion: "Reclamar tu recompensa de cada día.", Categoria: "economia"},
		{Nombre: "trabajar", Alias: []string{"work", "chambear"}, Descripcion: "Ganar monedas trabajando.", Categoria: "economia"},
		{Nombre: "pagar", Alias: []string{"pay", "dar", "givecoins"}, Descripcion: "Regalarle monedas a alguien.", Categoria: "economia"},
		{Nombre: "admitir", Alias: []string{"aceptar", "add", "agregar"}, Descripcion: "Acepta las solicitudes para entrar, o agrega un número.", Categoria: "grupo"},
		{Nombre: "robar", Alias: []string{"rob", "steal"}, Descripcion: "Intentar robarle a alguien las monedas que tiene encima.", Categoria: "avanzadas"},
		{Nombre: "kill", Alias: []string{"sacar", "expulsar", "kick"}, Descripcion: "Saca a la persona del grupo (el bot tiene que ser admin).", Categoria: "avanzadas"},
		{Nombre: "hola", Descripcion: "Saludo personalizado del grupo.", Categoria: "propios"},
	}
}

func datosPrueba() Datos {
	return Datos{
		NombreBot:      "La Boticaria",
		Version:        "1.2",
		Estado:         "en línea",
		EncendidoDesde: time.Date(2026, 12, 7, 19, 40, 0, 0, zonaPrueba),
		Ahora:          time.Date(2026, 12, 7, 22, 52, 0, 0, zonaPrueba),
		Prefijo:        ".",
		Comandos:       comandosPrueba(),
	}
}

func lineasDe(texto string) []string {
	if texto == "" {
		return nil
	}
	return strings.Split(texto, "\n")
}

// reglasDePantalla comprueba las reglas obligatorias sobre un texto ya generado.
func reglasDePantalla(t *testing.T, nombre string, m Mensaje, anchoMax int) {
	t.Helper()
	ls := lineasDe(m.Texto)
	// Solo comando, título e información tienen ancho fijo; descripciones, saludo, pie y enlace no.
	if m.LineaMasLarga > anchoMax {
		t.Errorf("%s: LineaMasLarga = %d, pasa de %d", nombre, m.LineaMasLarga, anchoMax)
	}
	for i, l := range ls {
		if strings.HasPrefix(l, " ") && i > 0 && ls[i-1] == "" {
			t.Errorf("%s: línea %d empieza con espacio tras una línea en blanco: %q", nombre, i, l)
		}
		if strings.TrimSpace(l) != l && strings.HasSuffix(l, " ") {
			t.Errorf("%s: línea %d termina en espacio: %q", nombre, i, l)
		}
		if l == "" && i+1 < len(ls) && ls[i+1] == "" {
			t.Errorf("%s: dos líneas en blanco seguidas en la línea %d", nombre, i)
		}
		if l != "" {
			primera := []rune(l)[0]
			if !(unicode.IsLetter(primera) || unicode.IsDigit(primera) || primera == '*' || primera == '`' || primera == ' ' || primera == '.' || primera == '¿' || primera == '·' || primera == '_' || primera == '>') {
				t.Errorf("%s: línea %d empieza con símbolo %q: %q", nombre, i, string(primera), l)
			}
		}
	}
	if strings.HasPrefix(m.Texto, "\n") || strings.HasSuffix(m.Texto, "\n") {
		t.Errorf("%s: el texto empieza o termina con salto de línea", nombre)
	}
}

func TestMensajeGeneralPorDefecto(t *testing.T) {
	m := Generar(Predeterminada(), datosPrueba())
	reglasDePantalla(t, "general", m, anchoPantalla)
	ls := lineasDe(m.Texto)
	if ls[len(ls)-1] != "https://ulises47123.github.io/la-boticaria-web/" {
		t.Errorf("el enlace no está al final: %q", ls[len(ls)-1])
	}
	if !strings.Contains(m.Texto, "Tiempo encendido: 3 h 12 min") {
		t.Errorf("falta el tiempo encendido calculado:\n%s", m.Texto)
	}
	if !strings.Contains(m.Texto, "Versión: 1.2") {
		t.Errorf("falta la versión:\n%s", m.Texto)
	}
	if strings.Contains(m.Texto, "Bot: La Boticaria") {
		t.Errorf("por defecto no debe repetirse el nombre del bot (el título ya lo trae):\n%s", m.Texto)
	}
	if !strings.Contains(m.Texto, ".s · .sticker") {
		t.Errorf("alias uno mal mostrado:\n%s", m.Texto)
	}
	if m.Banner.Tipo != "ninguno" || m.Recortado || !contains(m.Categorias, "basicos") {
		t.Errorf("mensaje general: banner=%v recortado=%v cats=%v", m.Banner, m.Recortado, m.Categorias)
	}
	if !strings.Contains(m.Texto, "Guía y descargas:") {
		t.Error("falta el texto del enlace")
	}
}

func TestComandoAlInicioDeLinea(t *testing.T) {
	variantes := []Configuracion{}
	for _, dist := range []string{"amplia", "compacta"} {
		for _, fmtc := range []string{"normal", "monoespaciado"} {
			for _, al := range []string{"ninguno", "uno", "todos"} {
				c := Predeterminada()
				c.Distribucion, c.ComandosFormato, c.Alias = dist, fmtc, al
				variantes = append(variantes, c)
			}
		}
	}
	for i, c := range variantes {
		m := Generar(c, datosPrueba())
		for _, cmd := range comandosPrueba() {
			if contains(m.Categorias, cmd.Categoria) && !empiezaComando(m.Texto, cmd.Nombre) {
				t.Errorf("variante %d: ninguna línea empieza con .%s", i, cmd.Nombre)
			}
		}
	}
}

// empiezaComando dice si alguna línea empieza con el comando (con o sin acento grave).
func empiezaComando(texto, nombre string) bool {
	for _, l := range lineasDe(texto) {
		if strings.HasPrefix(l, "."+nombre) || strings.HasPrefix(l, "`."+nombre+"`") {
			return true
		}
	}
	return false
}

func contains(lista []string, s string) bool {
	for _, x := range lista {
		if x == s {
			return true
		}
	}
	return false
}

func TestMonoespaciadoSoloElComando(t *testing.T) {
	c := Predeterminada()
	c.ComandosFormato = "monoespaciado"
	c.Alias = "ninguno"
	m := Generar(c, datosPrueba())
	if !strings.Contains(m.Texto, "\n`.s`") && !strings.HasPrefix(m.Texto, "`.s`") {
		t.Errorf("monoespaciado no envuelve el comando:\n%s", m.Texto)
	}
	if strings.Contains(m.Texto, "`Convierte") || strings.Contains(m.Texto, "`.s` ") {
		t.Errorf("monoespaciado envolvió más que el comando:\n%s", m.Texto)
	}
}

func TestDistribucionCompacta(t *testing.T) {
	c := Predeterminada()
	c.Distribucion = "compacta"
	m := Generar(c, datosPrueba())
	reglasDePantalla(t, "compacta", m, anchoPantalla)
	if !strings.Contains(m.Texto, ".sa — _Sticker animado") {
		t.Errorf("compacta sin «comando — descripción» en una línea:\n%s", m.Texto)
	}
}

func TestAliasNingunoYTodos(t *testing.T) {
	c := Predeterminada()
	c.Alias = "ninguno"
	if m := Generar(c, datosPrueba()); strings.Contains(m.Texto, "· .") {
		t.Error("con alias ninguno no deben mostrarse alias")
	}
	c.Alias = "todos"
	m := Generar(c, datosPrueba())
	if !strings.Contains(m.Texto, ".ins <enlace> · .tiktok · .ig") {
		t.Errorf("con alias todos faltan alias:\n%s", m.Texto)
	}
}

func TestEnlaceActivoYDesactivado(t *testing.T) {
	c := Predeterminada()
	c.Enlace.Activo = false
	m := Generar(c, datosPrueba())
	if strings.Contains(m.Texto, "Guía") || strings.Contains(m.Texto, "http") {
		t.Errorf("con enlace apagado no debe aparecer nada del enlace:\n%s", m.Texto)
	}
	c.Enlace.Activo = true
	c.Enlace.Texto = ""
	c.Enlace.URL = "https://ejemplo.org/guia-muy-larga-para-probar-la-url-sin-cortarla"
	m = Generar(c, datosPrueba())
	ls := lineasDe(m.Texto)
	if ls[len(ls)-1] != c.Enlace.URL {
		t.Errorf("URL no está en su propia línea al final: %q", ls[len(ls)-1])
	}
}

func TestVistaGeneralConLimiteYDerivacion(t *testing.T) {
	c := Predeterminada()
	c.LimiteCaracteres = 300
	c.Mostrar.Nombre = true
	m := Generar(c, datosPrueba())
	if n := len([]rune(m.Texto)); n > 300 {
		t.Errorf("el texto mide %d caracteres, el límite es 300", n)
	}
	if !strings.Contains(m.Texto, ".ayuda basicos — 12 comandos") {
		t.Errorf("faltan las líneas de categorías que no entraron:\n%s", m.Texto)
	}
	reglasDePantalla(t, "limite 300", m, anchoPantalla)
	if !m.Recortado && contains(m.Categorias, "juegos") {
		t.Error("juegos no debería entrar completa con límite 300")
	}
}

func TestCategoriaEspecifica(t *testing.T) {
	d := datosPrueba()
	d.Categoria = "juegos"
	m := Generar(Predeterminada(), d)
	if len(m.Categorias) != 1 || m.Categorias[0] != "juegos" {
		t.Errorf("categorías = %v", m.Categorias)
	}
	if strings.Contains(m.Texto, ".s ") || strings.Contains(m.Texto, ".saldo") {
		t.Errorf("la categoría juegos no debe mostrar otros comandos:\n%s", m.Texto)
	}
	if !strings.Contains(m.Texto, ".crimen") || !strings.Contains(m.Texto, ".ruleta") {
		t.Errorf("faltan comandos de juegos:\n%s", m.Texto)
	}
	reglasDePantalla(t, "juegos", m, anchoPantalla)
	if m.Recortado {
		t.Error("juegos entra completa, no debe estar recortada")
	}
}

func TestCategoriaDesconocidaOVaciaVaGeneral(t *testing.T) {
	d := datosPrueba()
	general := Generar(Predeterminada(), datosPrueba())
	d.Categoria = "magia"
	m := Generar(Predeterminada(), d)
	if m.Texto != general.Texto {
		t.Errorf("categoría desconocida debe dar la general:\n%s", m.Texto)
	}
	d.Categoria = "grupo"
	d.Comandos = []Comando{{Nombre: "s", Categoria: "basicos"}}
	m = Generar(Predeterminada(), d)
	if contains(m.Categorias, "grupo") || len(m.Categorias) != 1 {
		t.Errorf("una categoría sin comandos no debe aparecer: %v", m.Categorias)
	}
}

func TestRecortePorComandoEntero(t *testing.T) {
	d := datosPrueba()
	var cmds []Comando
	for i := 0; i < 40; i++ {
		cmds = append(cmds, Comando{Nombre: "juego" + strings.Repeat("x", i%3) + string(rune('a'+i%26)), Descripcion: "Un juego con una descripción un poco más larga para ocupar espacio.", Categoria: "juegos"})
	}
	d.Comandos = cmds
	d.Categoria = "juegos"
	c := Predeterminada()
	c.LimiteCaracteres = 300
	m := Generar(c, d)
	if !m.Recortado {
		t.Fatal("con 40 comandos y límite 300 debe marcar Recortado")
	}
	if n := len([]rune(m.Texto)); n > 300 {
		t.Errorf("pasó el límite: %d", n)
	}
	mostrados := 0
	for _, l := range lineasDe(m.Texto) {
		if strings.HasPrefix(l, ".juego") {
			mostrados++
		}
	}
	if mostrados == 0 || mostrados >= 40 {
		t.Errorf("se mostraron %d comandos", mostrados)
	}
	reglasDePantalla(t, "recorte", m, anchoPantalla)
}

func TestTiempoEncendido(t *testing.T) {
	casos := []struct {
		dur  time.Duration
		want string
	}{
		{0, "recién encendido"},
		{-5 * time.Minute, "recién encendido"},
		{59 * time.Second, "recién encendido"},
		{45 * time.Minute, "45 min"},
		{3*time.Hour + 12*time.Minute, "3 h 12 min"},
		{time.Hour, "1 h 0 min"},
		{52 * time.Hour, "2 d 4 h"},
	}
	for _, c := range casos {
		if got := formatoTiempo(c.dur); got != c.want {
			t.Errorf("formatoTiempo(%v) = %q, quiero %q", c.dur, got, c.want)
		}
	}
}

func TestEncendidoDesdeYMostrarOpcional(t *testing.T) {
	c := Predeterminada()
	c.Mostrar.EncendidoDesde = true
	c.Mostrar.Estado = true
	c.Mostrar.CantidadComandos = true
	m := Generar(c, datosPrueba())
	for _, s := range []string{"Encendido desde: 07/12 19:40", "Estado: en línea", "Comandos: 25"} {
		if !strings.Contains(m.Texto, s) {
			t.Errorf("falta %q en:\n%s", s, m.Texto)
		}
	}
}

func TestComodines(t *testing.T) {
	c := Predeterminada()
	c.Titulo = "{bot} v{version} {prefijo} {estado} {encendido} {tiempo} {comandos}"
	c.Estilos.Titulo = "normal"
	c.Saludo = "Hola, uso {prefijo}ayuda."
	c.Pie = "Encendido {encendido}"
	m := Generar(c, datosPrueba())
	// El título se parte en líneas de 34: se comprueba que cada dato aparezca.
	plano := strings.Join(strings.Fields(strings.ReplaceAll(m.Texto, "*", " ")), " ")
	if !strings.HasPrefix(plano, "La Boticaria v1.2 . en línea 07/12 19:40 3 h 12 min 25") {
		t.Errorf("título con comodines:\n%s", m.Texto)
	}
	if !strings.Contains(m.Texto, "Hola, uso .ayuda.") || !strings.Contains(m.Texto, "Encendido 07/12 19:40") {
		t.Errorf("saludo o pie sin comodines:\n%s", m.Texto)
	}
}

func TestBannerYActivo(t *testing.T) {
	c := Predeterminada()
	c.Banner = Banner{Tipo: "gif", Archivo: "fa12"}
	m := Generar(c, datosPrueba())
	if m.Banner.Tipo != "gif" || m.Banner.Archivo != "fa12" {
		t.Errorf("banner = %+v", m.Banner)
	}
	c.Activo = false
	m = Generar(c, datosPrueba())
	if m.Texto != "" {
		t.Error("con activo false el texto debe estar vacío")
	}
}

func TestOrdenOcultasYAlias(t *testing.T) {
	c := Predeterminada()
	c.CategoriasOrden = []string{"juegos"}
	c.CategoriasOcultas = []string{"avanzadas"}
	m := Generar(c, datosPrueba())
	if len(m.Categorias) == 0 || m.Categorias[0] != "juegos" {
		t.Errorf("el orden configurado no se respeta: %v", m.Categorias)
	}
	if contains(m.Categorias, "avanzadas") || strings.Contains(m.Texto, ".robar") {
		t.Error("una categoría oculta no debe aparecer")
	}
}

func TestEstilosNoTocanComandosNiURL(t *testing.T) {
	d := datosPrueba()
	d.Comandos = []Comando{
		{Nombre: "dl", Descripcion: "Baja de https://ejemplo.org/ab y pide a @{1} usar .s hoy", Categoria: "basicos"},
	}
	c := Predeterminada()
	c.Estilos.Descripciones = "sans_negrita"
	c.Alias = "ninguno"
	m := Generar(c, d)
	for _, s := range []string{"https://ejemplo.org/ab", "@{1}", ".s "} {
		if !strings.Contains(m.Texto, s) {
			t.Errorf("se estilizó o cambió %q:\n%s", s, m.Texto)
		}
	}
	if !strings.Contains(m.Texto, "𝗵𝗼𝘆") {
		t.Errorf("la descripción debía estilizarse:\n%s", m.Texto)
	}
}

func TestNEnAcentosCombinar(t *testing.T) {
	d := datosPrueba()
	d.Comandos = []Comando{{Nombre: "ano", Descripcion: "Año nuevo", Categoria: "basicos"}}
	c := Predeterminada()
	c.Estilos.Descripciones = "cursiva"
	c.Estilos.Acentos = "dejar"
	if m := Generar(c, d); strings.Contains(m.Texto, "̃") {
		t.Errorf("con dejar la ñ no debe llevar marca combinante:\n%s", m.Texto)
	}
	c.Estilos.Acentos = "combinar"
	m := Generar(c, d)
	if !strings.Contains(m.Texto, Estilizar("n", "cursiva")+"\u0303") {
		t.Errorf("con combinar la ñ debe quedar como base estilizada + marca:\n%s", m.Texto)
	}
}

func TestSinComandosNoRompe(t *testing.T) {
	m := Generar(Predeterminada(), Datos{NombreBot: "X", Version: "1"})
	if !strings.Contains(m.Texto, Estilizar("Ayuda de X", "sans_negrita")) || len(m.Categorias) != 0 {
		t.Errorf("sin comandos: %q %v", m.Texto, m.Categorias)
	}
	reglasDePantalla(t, "vacio", m, anchoPantalla)
}

func TestReglasEnVariasConfiguraciones(t *testing.T) {
	estilos := []string{"normal", "versalitas", "sans_negrita", "cursiva", "doble_trazo", "circulado", "script"}
	for _, dist := range []string{"amplia", "compacta"} {
		for _, est := range estilos {
			for _, lim := range []int{300, 1000, 4000} {
				for _, fm := range []string{"normal", "monoespaciado"} {
					c := Predeterminada()
					c.Distribucion, c.LimiteCaracteres, c.ComandosFormato = dist, lim, fm
					c.Estilos.Titulo, c.Estilos.Categorias, c.Estilos.Descripciones = est, est, est
					c.Saludo = "Saludo de prueba con varias palabras para que se parta en líneas cortas."
					c.Pie = "Pie con https://ejemplo.org/una/ruta/muy/larga/que/no/se/puede/partir y texto."
					nombre := dist + "/" + est + "/" + strings.Repeat("x", lim/300)
					m := Generar(c, datosPrueba())
					reglasDePantalla(t, nombre, m, anchoPantalla)
					if !m.Recortado && len([]rune(m.Texto)) > lim {
						t.Errorf("%s: %d caracteres pasa el límite %d", nombre, len([]rune(m.Texto)), lim)
					}
					for _, cmd := range datosPrueba().Comandos {
						if contains(m.Categorias, cmd.Categoria) && !empiezaComando(m.Texto, cmd.Nombre) {
							t.Errorf("%s: falta el comando %s", nombre, cmd.Nombre)
						}
					}
				}
			}
		}
	}
}

func TestPartirNoCortaPalabrasNiComandos(t *testing.T) {
	palabras := []string{"Esto", "es", "una", "prueba", "con", ".youtube-m-un-comando-muy-largo-que-no-se-parte", "https://ejemplo.org/x/y/z/w/v/u/t/s/r", "final"}
	lineas := partir(palabras, "", "  ", "", ".")
	for _, l := range lineas {
		if utf8Len(l) > anchoPantalla && !strings.Contains(l, "://") && !strings.Contains(l, ".youtube") {
			t.Errorf("línea demasiado larga: %q", l)
		}
	}
	juntas := strings.Join(strings.Fields(strings.Join(lineas, " ")), " ")
	if !strings.Contains(juntas, "ejemplo.org/x/y/z/w/v/u/t/s/r") || !strings.Contains(juntas, ".youtube-m-un-comando-muy-largo-que-no-se-parte") {
		t.Errorf("se perdió una palabra: %q", juntas)
	}
}

func TestTituloMezcladoSeMuestraSinEstilo(t *testing.T) {
	g := &generador{c: Predeterminada(), prefijo: "."}
	g.c.Estilos.Categorias = "versalitas"
	casos := []struct {
		texto, acentos string
		want           []string
	}{
		{"Básicos", "dejar", []string{"Básicos"}},          // acento sin convertir con letras convertidas: todo plano
		{"Hola qx", "dejar", []string{"Hola", "qx"}},       // q/x en versalitas con letras convertidas: todo plano
		{"qx", "dejar", []string{"qx"}},                    // nada convertido: no hay mezcla
		{"Hola", "dejar", []string{"ʜᴏʟᴀ"}},                // sin mezcla: estilizado
		{"Ver .ayuda", "dejar", []string{"ᴠᴇʀ", ".ayuda"}}, // el comando protegido no cuenta como mezcla
	}
	for _, c := range casos {
		g.c.Estilos.Acentos = c.acentos
		got := g.estilizarTitulo(c.texto, "versalitas")
		if strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("estilizarTitulo(%q, %s) = %q, quiero %q", c.texto, c.acentos, got, c.want)
		}
	}
	g.c.Estilos.Acentos = "combinar"
	if got := strings.Join(g.estilizarTitulo("Básicos", "versalitas"), " "); !strings.Contains(got, "ʙ") || strings.Contains(got, "Básicos") {
		t.Errorf("con combinar el título debe estilizarse siempre: %q", got)
	}
}

func TestVersionSeMuestraTalCual(t *testing.T) {
	c := Predeterminada()
	c.Mostrar.Version = true
	m := Generar(c, Datos{NombreBot: "X", Version: "1.2.0-beta.3", Comandos: []Comando{{Nombre: "s", Categoria: "basicos"}}})
	if !strings.Contains(m.Texto, "Versión: 1.2.0-beta.3") {
		t.Errorf("la versión se recortó o cambió:\n%s", m.Texto)
	}
}
