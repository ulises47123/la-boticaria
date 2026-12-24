package bot

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"laboticaria/nucleo/alarmas"
	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/propios"
)

// Con todo encendido y el límite de fábrica, los básicos entran enteros para el dueño y para cualquiera.
func TestAyudaDeFabricaMuestraLosBasicos(t *testing.T) {
	al, err := alarmas.Abrir(t.TempDir(), func() time.Time { return ahoraRec })
	if err != nil {
		t.Fatal(err)
	}
	b := Nuevo(Opciones{Enviador: &grabador{}, Config: Config{Responder: ResponderTodos},
		Reloj: func() time.Time { return ahoraRec }, IA: iaFalsa{nombre: "Soledad", activa: true},
		Notas: nuevasNotas(true), Recordatorios: servicioRec(t), Alarmas: al, Version: "1.5.1"})
	for _, admin := range []bool{true, false} {
		for _, grupo := range []bool{true, false} {
			d := b.DatosAyuda(admin, grupo)
			m := ayuda.Generar(ayuda.Predeterminada(), d)
			t.Logf("admin=%v grupo=%v: %d caracteres, recortado=%v, categorías %v\n%s",
				admin, grupo, utf8.RuneCountInString(m.Texto), m.Recortado, m.Categorias, m.Texto)
			for _, c := range []string{"/z [borrar]", "/zz", "/a\n", "/sa"} {
				if !strings.Contains(m.Texto, c) {
					t.Errorf("admin=%v grupo=%v: falta %q", admin, grupo, c)
				}
			}
			if strings.Contains(m.Texto, "/canal") != admin {
				t.Errorf("admin=%v: .canal mal mostrado", admin)
			}
		}
	}
}

// Un texto que no entra como pie: el banner va solo y el texto en otro mensaje.
func TestAyudaLargaConBannerVaEnDosMensajes(t *testing.T) {
	p := almacenPrueba(t, nil)
	img, err := p.Agregar(context.Background(), propios.TipoImagen, "banner.png", bytes.NewReader(pngDeAyuda(t)))
	if err != nil {
		t.Fatalf("subir imagen: %v", err)
	}
	ac := ayuda.Predeterminada()
	ac.Banner = ayuda.Banner{Tipo: "imagen", Archivo: img.ID}
	ac.Pie = strings.Repeat("palabra ", 120)
	d := nuevoDobleExt()
	b := botAyuda(t, d, Config{}, ac, p, nil, nil)
	correr(b, mensajeDeExt(otro, otro, "a9", texto("/ayuda")))
	lista := d.lista()
	if len(lista) != 2 || !strings.HasPrefix(lista[0], "imagen:") || strings.Contains(lista[0], "palabra") {
		t.Fatalf("primero el banner sin pie: %q", lista)
	}
	if texto, _ := textoEnviado(lista[1:]); !strings.Contains(texto, "palabra") {
		t.Fatalf("después el texto: %q", lista)
	}
}
