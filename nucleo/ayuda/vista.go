package ayuda

import (
	"bytes"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// lineasVisibles es cuántas líneas se ven antes del "Leer más" simulado.
const lineasVisibles = 25

const cssVista = `
html{-webkit-text-size-adjust:100%}
body{margin:0;background:#0b141a;color:#e9edef;font-family:system-ui,-apple-system,"Segoe UI",Roboto,Helvetica,Arial,sans-serif}
.chat{min-height:100vh;box-sizing:border-box;padding:12px 8px;background:#0b141a}
.burbuja{box-sizing:border-box;max-width:min(80%,264px);background:#202c33;border-radius:8px 8px 8px 0;padding:6px 8px 4px 9px;font-size:16px;line-height:1.35;overflow-wrap:anywhere;word-wrap:break-word;position:relative}
.texto{white-space:pre-wrap;overflow-wrap:anywhere}
.l{display:block;min-height:1.35em}
.media{margin-bottom:6px}
.media img,.media video{display:block;width:100%;height:auto;border-radius:6px}
.sin-media{background:#111b21;color:#8696a0;padding:28px 10px;text-align:center;border-radius:6px;font-size:14px;white-space:normal}
.cita{border-left:4px solid #06cf9c;background:rgba(134,150,160,.12);padding:1px 8px;border-radius:4px}
.codigo{font-family:ui-monospace,Consolas,"Courier New",monospace;font-size:14px;background:rgba(0,0,0,.25);padding:6px 8px;border-radius:6px;white-space:pre-wrap;margin:2px 0;display:block}
code{font-family:ui-monospace,Consolas,"Courier New",monospace;font-size:.92em;background:rgba(0,0,0,.25);padding:0 3px;border-radius:3px}
a{color:#53bdeb;word-break:break-all}
details.mas>summary{color:#53bdeb;cursor:pointer;margin:4px 0;list-style:none}
details.mas>summary::-webkit-details-marker{display:none}
.hora{text-align:right;font-size:11px;color:#8696a0;margin-top:2px}
html.claro body{background:#efeae2;color:#111b21}
html.claro .chat{background:#efeae2}
html.claro .burbuja{background:#ffffff;color:#111b21}
html.claro .sin-media{background:#f0f2f5;color:#667781}
html.claro .cita{background:rgba(0,0,0,.05)}
html.claro .codigo,html.claro code{background:rgba(0,0,0,.07)}
html.claro a{color:#027eb5}
html.claro details.mas>summary{color:#027eb5}
html.claro .hora{color:#667781}
`

// jsVista es el JS mínimo de la página: ?tema=claro pone la clase "claro" en <html>, y al desplegar
// "Leer más" se oculta el botón (si no, queda en medio del texto).
const jsVista = `
(function(){
 if(new URLSearchParams(location.search).get('tema')==='claro'){document.documentElement.classList.add('claro');}
 var ds=document.querySelectorAll('details.mas');
 for(var i=0;i<ds.length;i++){
  ds[i].addEventListener('toggle',function(){
   if(this.open){var s=this.querySelector('summary');if(s){s.style.display='none';}}
  });
 }
})();`

var (
	reCodigoLinea = regexp.MustCompile("`([^`]+)`")
	reURL         = regexp.MustCompile(`https?://[^\s]*[^\s*_~.,;:!?)\]]`)
	reNegrita     = regexp.MustCompile(`\*([^*]+)\*`)
	reCursiva     = regexp.MustCompile(`_([^_]+)_`)
	reTachado     = regexp.MustCompile(`~([^~]+)~`)
	rePlaceholder = regexp.MustCompile("\x00(\\d+)\x00")
)

// VistaPrevia devuelve una página HTML autónoma (sin recursos externos) que imita un chat de WhatsApp
// en tema oscuro con el mensaje m. bannerURL es la dirección de la imagen, el GIF o el MP4 del banner
// (si está vacía y hay banner, se muestra un recuadro). Escapa todo el HTML del texto.
func VistaPrevia(m Mensaje, bannerURL string) []byte {
	var b bytes.Buffer
	cabeceraHTML(&b, "Vista previa de .ayuda", cssVista)
	b.WriteString("<div class=\"chat\">\n")
	burbuja(&b, m, bannerURL, lineasVisibles)
	b.WriteString("</div>\n<script>")
	b.WriteString(jsVista)
	b.WriteString("</script>\n</body>\n</html>\n")
	return b.Bytes()
}

// cabeceraHTML escribe el inicio de una página: codificación, viewport de celular, título y estilos.
func cabeceraHTML(b *bytes.Buffer, titulo, css string) {
	b.WriteString("<!DOCTYPE html>\n<html lang=\"es\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("<title>" + html.EscapeString(titulo) + "</title>\n<style>")
	b.WriteString(css)
	b.WriteString("</style>\n</head>\n<body>\n")
}

// burbuja escribe una burbuja con el mensaje. visibles es cuántas líneas se ven antes del "Leer más";
// con -1 se despliega todo.
func burbuja(b *bytes.Buffer, m Mensaje, bannerURL string, visibles int) {
	b.WriteString("<div class=\"burbuja\">\n")
	if m.Banner.Tipo != "" && m.Banner.Tipo != "ninguno" {
		b.WriteString(mediaVista(m.Banner, bannerURL))
	}
	lineas := itemsVista(m.Texto, m.continua)
	var vis, resto []string
	cuenta, cortado := 0, false
	for _, it := range lineas {
		// "Leer más" nunca corta antes de una línea de continuación (una descripción va con su comando).
		if !cortado && visibles >= 0 && cuenta >= visibles && !it.continua {
			cortado = true
		}
		if cortado {
			resto = append(resto, it.html)
		} else {
			vis = append(vis, it.html)
		}
		cuenta += it.lineas
	}
	if len(vis) > 0 || len(resto) == 0 {
		b.WriteString("<div class=\"texto\">" + strings.Join(vis, "") + "</div>\n")
	}
	if len(resto) > 0 {
		b.WriteString("<details class=\"mas\"><summary>Leer más</summary>\n<div class=\"texto\">")
		b.WriteString(strings.Join(resto, ""))
		b.WriteString("</div></details>\n")
	}
	b.WriteString("<div class=\"hora\">" + time.Now().Format("15:04") + "</div>\n")
	b.WriteString("</div>\n")
}

// Burbuja es una burbuja de PaginaPrueba. Etiqueta va en texto normal encima de la burbuja.
type Burbuja struct {
	Etiqueta  string
	M         Mensaje
	BannerURL string
}

// Seccion es un bloque de PaginaPrueba: un rótulo grande y una nota fuera de las burbujas.
// Datos = true escribe (con JS) el navegador y el ancho de pantalla bajo la nota.
type Seccion struct {
	Rotulo   string
	Nota     string
	Datos    bool
	Burbujas []Burbuja
}

// cssPrueba agrega a cssVista lo de la página de prueba: los bloques se ven completos (sin altura de
// chat), con rótulos fuera de la burbuja.
const cssPrueba = `
.chat{min-height:0;padding:4px 8px 10px}
.sec{padding-top:6px;border-top:2px solid #2a3942;margin-top:10px}
.rotulo{font-size:22px;line-height:1.25;color:#e9edef;margin:14px 8px 6px;font-weight:700}
.nota{font-size:15px;line-height:1.4;color:#8696a0;margin:4px 8px 8px}
.etiqueta{font-size:15px;color:#8696a0;margin:10px 8px 2px}
`

// jsDatos escribe en #datos el navegador y el ancho de pantalla (sin recursos externos).
const jsDatos = `
(function(){
 var d=document.getElementById('datos');if(!d){return;}
 var ua=navigator.userAgent||'';
 var so=ua.match(/\(([^)]*)\)/);var ch=ua.match(/Chrome\/([\d.]+)/);
 d.textContent='Navegador: '+(so?so[1]:'desconocido')+(ch?' · Chrome '+ch[1]:'')+
  ' · Pantalla: '+screen.width+' px (ventana '+window.innerWidth+' px, densidad '+window.devicePixelRatio+')';
})();`

// PaginaPrueba devuelve una sola página HTML autónoma para probar cómo se ve la ayuda en un celular:
// los mismos estilos y el mismo conversor de formato que VistaPrevia, con todo el texto desplegado.
// No usa recursos externos: el banner va como data: URI en bannerURL de cada burbuja.
func PaginaPrueba(titulo string, secciones []Seccion) []byte {
	var b bytes.Buffer
	cabeceraHTML(&b, titulo, cssVista+cssPrueba)
	for _, s := range secciones {
		b.WriteString("<section class=\"sec\">\n<h2 class=\"rotulo\">" + html.EscapeString(s.Rotulo) + "</h2>\n")
		if s.Nota != "" {
			b.WriteString("<p class=\"nota\">" + html.EscapeString(s.Nota) + "</p>\n")
		}
		if s.Datos {
			b.WriteString("<div class=\"nota\" id=\"datos\"></div>\n")
		}
		for _, bu := range s.Burbujas {
			if bu.Etiqueta != "" {
				b.WriteString("<div class=\"etiqueta\">" + html.EscapeString(bu.Etiqueta) + "</div>\n")
			}
			b.WriteString("<div class=\"chat\">\n")
			burbuja(&b, bu.M, bu.BannerURL, -1)
			b.WriteString("</div>\n")
		}
		b.WriteString("</section>\n")
	}
	b.WriteString("<script>" + jsVista + jsDatos + "</script>\n</body>\n</html>\n")
	return b.Bytes()
}

func mediaVista(banner Banner, url string) string {
	etiqueta := "Imagen"
	if banner.Tipo == "gif" {
		etiqueta = "GIF"
	}
	if url == "" {
		return "<div class=\"media\"><div class=\"sin-media\">" + html.EscapeString(etiqueta+" de banner: "+banner.Archivo) + "</div></div>\n"
	}
	u := html.EscapeString(url)
	ruta := strings.ToLower(strings.SplitN(url, "?", 2)[0])
	// Un GIF de la biblioteca se sirve como MP4 (/propios/archivos/{id}): va en <video> aunque la URL no lo diga.
	if strings.HasSuffix(ruta, ".mp4") || (banner.Tipo == "gif" && !strings.HasSuffix(ruta, ".gif")) {
		return "<div class=\"media\"><video src=\"" + u + "\" autoplay loop muted playsinline></video></div>\n"
	}
	return "<div class=\"media\"><img src=\"" + u + "\" alt=\"" + html.EscapeString(etiqueta) + "\"></div>\n"
}

// itemVista es una línea o un bloque de código ya en HTML, con cuántas líneas de texto ocupa.
type itemVista struct {
	html     string
	lineas   int
	continua bool
}

// itemsVista convierte el texto del mensaje (formato de WhatsApp) en bloques HTML, uno por línea,
// salvo los bloques ``` que van juntos.
func itemsVista(texto string, continua []bool) []itemVista {
	var out []itemVista
	var codigo []string
	enCodigo := false
	for i, l := range strings.Split(texto, "\n") {
		cont := i < len(continua) && continua[i]
		if strings.Count(l, "```")%2 == 1 {
			// La línea con ``` puede traer texto antes (cierre) o después (apertura) de la marca.
			resto := strings.Replace(l, "```", "", 1)
			if enCodigo {
				if resto != "" {
					codigo = append(codigo, resto)
				}
				out = append(out, itemVista{
					html:   "<div class=\"codigo\">" + html.EscapeString(strings.Join(codigo, "\n")) + "</div>",
					lineas: max(len(codigo), 1),
				})
				codigo, enCodigo = nil, false
			} else {
				enCodigo = true
				codigo = nil
				if resto != "" {
					codigo = append(codigo, resto)
				}
			}
			continue
		}
		if enCodigo {
			codigo = append(codigo, l)
			continue
		}
		out = append(out, itemVista{html: linea(l), lineas: 1, continua: cont})
	}
	if enCodigo {
		out = append(out, itemVista{
			html:   "<div class=\"codigo\">" + html.EscapeString(strings.Join(codigo, "\n")) + "</div>",
			lineas: len(codigo),
		})
	}
	return out
}

// linea da el HTML de una línea de texto: cita ("> "), o formato en línea.
func linea(l string) string {
	if strings.HasPrefix(l, "> ") {
		return "<div class=\"l cita\">" + enLinea(l[2:]) + "</div>"
	}
	if l == "" {
		return "<div class=\"l\">&nbsp;</div>"
	}
	return "<div class=\"l\">" + enLinea(l) + "</div>"
}

// enLinea aplica el formato de WhatsApp a una línea, escapando el HTML. El orden importa: primero
// el código y los enlaces (se protegen con marcadores) y después negrita, cursiva y tachado.
func enLinea(s string) string {
	s = html.EscapeString(s)
	var guardados []string
	guardar := func(h string) string {
		guardados = append(guardados, h)
		return "\x00" + strconv.Itoa(len(guardados)-1) + "\x00"
	}
	s = reCodigoLinea.ReplaceAllStringFunc(s, func(m string) string {
		return guardar("<code>" + m[1:len(m)-1] + "</code>")
	})
	s = reURL.ReplaceAllStringFunc(s, func(u string) string {
		return guardar("<a href=\"" + u + "\">" + u + "</a>")
	})
	s = reNegrita.ReplaceAllString(s, "<b>$1</b>")
	s = reCursiva.ReplaceAllString(s, "<i>$1</i>")
	s = reTachado.ReplaceAllString(s, "<s>$1</s>")
	return rePlaceholder.ReplaceAllStringFunc(s, func(m string) string {
		i, _ := strconv.Atoi(m[1 : len(m)-1])
		return guardados[i]
	})
}
