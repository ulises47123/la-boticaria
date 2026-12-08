// Comando vistaprevia: escribe en una carpeta varias páginas HTML de ejemplo de la ayuda de .ayuda
// (para ver cómo queda en un celular sin WhatsApp), más un banner PNG, un GIF animado y un index.html.
//
// Uso: go run ./ayuda/cmd/vistaprevia -destino <carpeta>
package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"laboticaria/nucleo/ayuda"
)

var zona = time.FixedZone("ART", -3*3600)

type pagina struct {
	archivo, titulo, descripcion string
	cfg                          func(c *ayuda.Configuracion)
	datos                        func(d *ayuda.Datos)
	banner                       ayuda.Banner
	bannerURL                    string
}

func main() {
	destino := flag.String("destino", ".", "carpeta donde se escriben las páginas")
	pagina := flag.String("pagina", "", "si se da, ruta de un HTML autónomo con todas las pruebas (para mandar a un celular)")
	flag.Parse()
	if err := os.MkdirAll(*destino, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := escribirBanner(filepath.Join(*destino, "banner.png")); err != nil {
		log.Fatal(err)
	}
	if err := escribirGif(filepath.Join(*destino, "banner.gif")); err != nil {
		log.Fatal(err)
	}

	lista := paginasDemo()
	for _, p := range lista {
		d := datosDemo()
		if p.datos != nil {
			p.datos(&d)
		}
		c := ayuda.Predeterminada()
		if p.cfg != nil {
			p.cfg(&c)
		}
		c.Banner = p.banner
		m := ayuda.Generar(c, d)
		pag := ayuda.VistaPrevia(m, p.bannerURL)
		if err := os.WriteFile(filepath.Join(*destino, p.archivo), pag, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s (%d caracteres, recortado=%v, categorías=%v)\n", p.archivo, len([]rune(m.Texto)), m.Recortado, m.Categorias)
	}
	if err := os.WriteFile(filepath.Join(*destino, "index.html"), indice(lista), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("index.html")
	if *pagina != "" {
		if err := paginaUnica(*destino, *pagina); err != nil {
			log.Fatal(err)
		}
		fmt.Println(*pagina)
	}
}

func paginasDemo() []pagina {
	var out []pagina
	out = append(out, pagina{archivo: "04-descripciones-cita.html", titulo: "Descripciones como cita", descripcion: "Cada descripción va como cita (línea con \"> \").",
		cfg: func(c *ayuda.Configuracion) { c.DescripcionesFormato = "cita" }})
	out = append(out,
		pagina{archivo: "01-sin-banner-amplia.html", titulo: "Sin banner, distribución amplia", descripcion: "Valores por defecto."},
		pagina{archivo: "02-imagen-compacta.html", titulo: "Con imagen, distribución compacta", descripcion: "Banner PNG y líneas compactas.",
			banner: ayuda.Banner{Tipo: "imagen", Archivo: "demo-img"}, bannerURL: "banner.png",
			cfg: func(c *ayuda.Configuracion) { c.Distribucion = "compacta" }},
		pagina{archivo: "03-gif-monoespaciado.html", titulo: "Con GIF y comandos en monoespaciado", descripcion: "Banner GIF animado; solo el comando va entre acentos graves.",
			banner: ayuda.Banner{Tipo: "gif", Archivo: "demo-gif"}, bannerURL: "banner.gif",
			cfg: func(c *ayuda.Configuracion) { c.ComandosFormato = "monoespaciado" }},
	)
	for _, id := range []string{"normal", "versalitas", "sans_negrita", "cursiva", "doble_trazo", "circulado"} {
		id := id
		out = append(out, pagina{
			archivo: "05-titulo-" + id + ".html", titulo: "Título en estilo " + id, descripcion: "Solo cambia el estilo del título.",
			cfg: func(c *ayuda.Configuracion) { c.Estilos.Titulo = id },
		})
	}
	out = append(out,
		pagina{archivo: "06-vista-general-muchos.html", titulo: "Vista general con muchos comandos", descripcion: "Categorías que no entran pasan a una línea cada una.",
			datos: func(d *ayuda.Datos) { d.Comandos = append(d.Comandos, comandosExtra()...) }},
		pagina{archivo: "07-categoria-juegos.html", titulo: "Una categoría (juegos)", descripcion: "Solo la categoría pedida, completa.",
			datos: func(d *ayuda.Datos) { d.Categoria = "juegos" }},
		pagina{archivo: "08-acentos-combinar.html", titulo: "Acentos y ñ combinados", descripcion: "La letra base se estiliza y la marca queda detrás.",
			datos: func(d *ayuda.Datos) {
				d.Comandos = append(d.Comandos, ayuda.Comando{Nombre: "año", Descripcion: "Muestra el año en curso, con ñ y tildes: canción, qué, ¿cómo?", Categoria: "propios"})
			},
			cfg: func(c *ayuda.Configuracion) {
				c.Estilos.Acentos = "combinar"
				c.Estilos.Descripciones = "cursiva"
			}},
		pagina{archivo: "09-acentos-dejar-texto-largo.html", titulo: "Acentos dejados, saludo y pie largos", descripcion: "Enlace apagado y texto del usuario partido en líneas.",
			cfg: func(c *ayuda.Configuracion) {
				c.Estilos.Descripciones = "doble_trazo"
				c.Saludo = "Hola a todos, esta es la ayuda del bot. Escribí los comandos tal como aparecen, con el prefijo al principio."
				c.Pie = "Si algo no funciona, avisá al administrador del grupo con el comando de siempre. Gracias por usar La Boticaria."
				c.Enlace.Activo = false
			}},
	)
	return out
}

func datosDemo() ayuda.Datos {
	return ayuda.Datos{
		NombreBot:      "La Boticaria",
		Version:        "1.2",
		Estado:         "en línea",
		EncendidoDesde: time.Date(2026, 12, 7, 19, 40, 0, 0, zona),
		Ahora:          time.Date(2026, 12, 7, 22, 52, 0, 0, zona),
		Prefijo:        ".",
		Comandos:       comandosDemo(),
	}
}

func comandosDemo() []ayuda.Comando {
	return []ayuda.Comando{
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
		{Nombre: "saldo", Alias: []string{"balance", "bal", "coins", "monedas"}, Descripcion: "Ver cuántas monedas tenés, o las de otra persona.", Categoria: "economia", Uso: "<@persona>"},
		{Nombre: "diario", Alias: []string{"daily"}, Descripcion: "Reclamar tu recompensa de cada día.", Categoria: "economia"},
		{Nombre: "trabajar", Alias: []string{"work", "chambear"}, Descripcion: "Ganar monedas trabajando.", Categoria: "economia"},
		{Nombre: "pagar", Alias: []string{"pay", "dar", "givecoins"}, Descripcion: "Regalarle monedas a alguien.", Categoria: "economia", Uso: "<@persona> <monto>"},
		{Nombre: "crimen", Alias: []string{"crime"}, Descripcion: "Ganar monedas cometiendo un crimen. Si te agarran, pagás multa.", Categoria: "juegos"},
		{Nombre: "caraocruz", Alias: []string{"coinflip", "flip", "cf"}, Descripcion: "Apostar monedas a cara o cruz.", Categoria: "juegos"},
		{Nombre: "ruleta", Alias: []string{"roulette", "rt"}, Descripcion: "Apostar en la ruleta. Rojo y negro pagan el doble; verde o un número, 36 veces.", Categoria: "juegos"},
		{Nombre: "abrazar", Descripcion: "Darle un abrazo a alguien.", Categoria: "juegos"},
		{Nombre: "admitir", Alias: []string{"aceptar", "add", "agregar"}, Descripcion: "Acepta las solicitudes para entrar, o agrega un número.", Categoria: "grupo"},
		{Nombre: "kill", Alias: []string{"sacar", "expulsar", "kick"}, Descripcion: "Saca a la persona del grupo (el bot tiene que ser admin).", Categoria: "avanzadas"},
		{Nombre: "hola", Descripcion: "Saludo personalizado del grupo.", Categoria: "propios"},
	}
}

// comandosExtra suma comandos para la vista general con muchos comandos.
func comandosExtra() []ayuda.Comando {
	var out []ayuda.Comando
	for _, n := range []string{"besar", "golpear", "saludar", "acariciar", "huir", "felicitar", "matar", "depositar", "retirar", "ranking", "economia", "robar"} {
		cat := "juegos"
		switch n {
		case "depositar", "retirar", "ranking", "economia":
			cat = "economia"
		case "robar":
			cat = "avanzadas"
		}
		out = append(out, ayuda.Comando{Nombre: n, Descripcion: "Acción de ejemplo del comando " + n + " con una descripción corta.", Categoria: cat, Uso: "<@persona>"})
	}
	for i := 1; i <= 8; i++ {
		out = append(out, ayuda.Comando{Nombre: fmt.Sprintf("propio%d", i), Descripcion: "Comando propio número " + fmt.Sprint(i) + ".", Categoria: "propios"})
	}
	return out
}

func indice(paginas []pagina) []byte {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"es\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("<title>Vistas previas de .ayuda</title>\n")
	b.WriteString("<style>body{font-family:system-ui,sans-serif;background:#111b21;color:#e9edef;margin:0;padding:16px}a{color:#53bdeb}li{margin:8px 0}small{color:#8696a0;display:block}</style>\n")
	b.WriteString("</head>\n<body>\n<h1>Vistas previas de .ayuda</h1>\n<ol>\n")
	for _, p := range paginas {
		fmt.Fprintf(&b, "<li><a href=\"%s\">%s</a><small>%s</small></li>\n",
			html.EscapeString(p.archivo), html.EscapeString(p.titulo), html.EscapeString(p.descripcion))
	}
	b.WriteString("</ol>\n</body>\n</html>\n")
	return []byte(b.String())
}

// escribirBanner hace un PNG de 800x400 con degradado y formas simples.
func escribirBanner(ruta string) error {
	img := image.NewRGBA(image.Rect(0, 0, 800, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 800; x++ {
			r := uint8(20 + x*60/800)
			g := uint8(40 + y*80/400)
			b := uint8(90 + (x+y)*60/1200)
			img.Set(x, y, color.RGBA{r, g, b, 255})
		}
	}
	for y := 120; y < 280; y++ {
		for x := 300; x < 500; x++ {
			dx, dy := x-400, y-200
			if dx*dx+dy*dy < 80*80 {
				img.Set(x, y, color.RGBA{245, 200, 80, 255})
			}
		}
	}
	f, err := os.Create(ruta)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// escribirGif hace un GIF animado de 160x90 con un cuadrado que se mueve.
func escribirGif(ruta string) error {
	var anim gif.GIF
	for f := 0; f < 8; f++ {
		img := image.NewPaletted(image.Rect(0, 0, 160, 90), palette.Plan9)
		for y := 0; y < 90; y++ {
			for x := 0; x < 160; x++ {
				img.SetColorIndex(x, y, 1)
			}
		}
		x0 := 10 + f*16
		for y := 30; y < 60; y++ {
			for x := x0; x < x0+30 && x < 160; x++ {
				img.SetColorIndex(x, y, 5)
			}
		}
		anim.Image = append(anim.Image, img)
		anim.Delay = append(anim.Delay, 12)
	}
	out, err := os.Create(ruta)
	if err != nil {
		return err
	}
	defer out.Close()
	return gif.EncodeAll(out, &anim)
}

// paginaUnica escribe en ruta una sola página HTML autónoma para probar en un celular: el banner de
// destino/banner.png va incrustado como data: URI. Se usa la misma configuración de demostración.
func paginaUnica(destino, ruta string) error {
	png, err := os.ReadFile(filepath.Join(destino, "banner.png"))
	if err != nil {
		return err
	}
	banner := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	datos := datosDemo()

	general := ayuda.Generar(ayuda.Predeterminada(), datos)
	c := ayuda.Predeterminada()
	c.Distribucion = "compacta"
	c.Banner = ayuda.Banner{Tipo: "imagen", Archivo: "demo-img"}
	conBanner := ayuda.Generar(c, datos)

	secciones := []ayuda.Seccion{
		{Rotulo: "0. Instrucciones y datos del celular",
			Nota:  "Abrí este archivo, sacá captura de cada parte y mandámela. Fijate si alguna letra se ve como cuadradito o signo raro.",
			Datos: true},
		{Rotulo: "1. Mensaje por defecto (distribución amplia)", Burbujas: []ayuda.Burbuja{{M: general}}},
		{Rotulo: "2. Con banner de imagen y distribución compacta", Burbujas: []ayuda.Burbuja{{M: conBanner, BannerURL: banner}}},
		{Rotulo: "3. Tipos de letra",
			Nota: "Una burbuja por estilo. Línea 1: título. Línea 2: Juegos. Línea 3: Economía con acentos en modo dejar. Línea 4: Economía con acentos en modo combinar."},
	}
	for _, e := range ayuda.Estilos() {
		texto := strings.Join([]string{
			ayuda.Estilizar("Ayuda de La Boticaria", e.ID),
			ayuda.Estilizar("Juegos", e.ID),
			ayuda.EstilizarAcentos("Economía", e.ID, "dejar"),
			ayuda.EstilizarAcentos("Economía", e.ID, "combinar"),
		}, "\n")
		secciones[3].Burbujas = append(secciones[3].Burbujas, ayuda.Burbuja{Etiqueta: e.Nombre + " (" + e.ID + ")", M: ayuda.Mensaje{Texto: texto}})
	}
	formato := "*Negrita* y _cursiva_ y ~tachado~\n" +
		"`código en línea`\n" +
		"```\nbloque de código\n  con sangría\n```\n" +
		"> Cita de ejemplo\n" +
		"Enlace: https://ulises47123.github.io/la-boticaria-web/"
	secciones = append(secciones, ayuda.Seccion{
		Rotulo:   "4. Formato de WhatsApp",
		Nota:     "Negrita, cursiva, tachado, código en línea, bloque de código y cita.",
		Burbujas: []ayuda.Burbuja{{M: ayuda.Mensaje{Texto: formato}}},
	})
	return os.WriteFile(ruta, ayuda.PaginaPrueba("Prueba de .ayuda - La Boticaria", secciones), 0o644)
}
