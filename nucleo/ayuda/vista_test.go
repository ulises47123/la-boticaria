package ayuda

import (
	"strings"
	"testing"
)

func TestVistaEscapaComandoPeligroso(t *testing.T) {
	d := datosPrueba()
	d.Comandos = append(d.Comandos, Comando{Nombre: "<script>alert(1)</script>", Descripcion: "<img src=x onerror=alert(2)>", Categoria: "propios"})
	d.Categoria = "propios"
	m := Generar(Predeterminada(), d)
	p := string(VistaPrevia(m, "banner.png"))
	if strings.Contains(p, "<script>alert") || strings.Contains(p, "<img src=x") {
		t.Error("el HTML del comando no se escapó")
	}
	if !strings.Contains(p, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Error("falta el comando escapado en la página")
	}
}

func TestVistaCabeceraYViewport(t *testing.T) {
	p := string(VistaPrevia(Mensaje{Texto: "hola"}, ""))
	for _, s := range []string{`<meta name="viewport" content="width=device-width, initial-scale=1">`, "<!DOCTYPE html>", "white-space:pre-wrap", "overflow-wrap:anywhere", "font-size:16px"} {
		if !strings.Contains(p, s) {
			t.Errorf("falta %q", s)
		}
	}
}

func TestVistaFormatoWhatsApp(t *testing.T) {
	texto := "*negrita* _cursiva_ ~tachado~ `codigo`\n> cita\nhttps://a.b/c?x=1&y=2 ok"
	p := string(VistaPrevia(Mensaje{Texto: texto}, ""))
	casos := []string{
		"<b>negrita</b>", "<i>cursiva</i>", "<s>tachado</s>", "<code>codigo</code>",
		`<div class="l cita">cita</div>`, `<a href="https://a.b/c?x=1&amp;y=2">https://a.b/c?x=1&amp;y=2</a>`,
	}
	for _, s := range casos {
		if !strings.Contains(p, s) {
			t.Errorf("falta %s en la vista", s)
		}
	}
}

func TestVistaBloqueDeCodigo(t *testing.T) {
	p := string(VistaPrevia(Mensaje{Texto: "antes\n```\nx <y>\n```\ndespués"}, ""))
	if !strings.Contains(p, `<div class="codigo">x &lt;y&gt;</div>`) {
		t.Errorf("bloque de código mal armado:\n%s", p)
	}
}

func TestVistaBannerGifMp4ImagenYSinMedia(t *testing.T) {
	m := Mensaje{Texto: "pie", Banner: Banner{Tipo: "gif", Archivo: "a1"}}
	if p := string(VistaPrevia(m, "demo.mp4")); !strings.Contains(p, "<video") || !strings.Contains(p, "autoplay loop muted playsinline") {
		t.Error("un .mp4 debe ir en <video>")
	}
	if p := string(VistaPrevia(m, "demo.gif")); !strings.Contains(p, `<img src="demo.gif"`) {
		t.Error("un GIF debe ir en <img>")
	}
	m.Banner.Tipo = "imagen"
	if p := string(VistaPrevia(m, "")); !strings.Contains(p, "sin-media") {
		t.Error("sin URL debe mostrarse el recuadro")
	}
}

func TestVistaLeerMasCon25Lineas(t *testing.T) {
	var ls []string
	for i := 0; i < 30; i++ {
		ls = append(ls, "línea")
	}
	p := string(VistaPrevia(Mensaje{Texto: strings.Join(ls, "\n")}, ""))
	if !strings.Contains(p, "<details") || !strings.Contains(p, "Leer más") {
		t.Error("con 30 líneas debe haber corte Leer más")
	}
	corta := string(VistaPrevia(Mensaje{Texto: "dos\nlíneas"}, ""))
	if strings.Contains(corta, "<details") {
		t.Error("con pocas líneas no debe haber corte")
	}
}

func TestVistaJSOcultaLeerMasYTemaClaro(t *testing.T) {
	m := Mensaje{Texto: strings.Repeat("una línea de texto\n", 40)}
	h := string(VistaPrevia(m, ""))
	for _, quiero := range []string{"classList.add('claro')", "s.style.display='none'", "html.claro .burbuja", "<details class=\"mas\">"} {
		if !strings.Contains(h, quiero) {
			t.Errorf("falta %q en la vista previa", quiero)
		}
	}
	if strings.Contains(h, "<script src") || strings.Contains(h, "<link ") {
		t.Error("la página no debe cargar recursos externos")
	}
}
