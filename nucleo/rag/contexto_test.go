package rag

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"
)

// textosDe junta los textos de los hallazgos.
func textosDe(hs []Hallazgo) string {
	var sb strings.Builder
	for _, h := range hs {
		sb.WriteString(h.Texto)
		sb.WriteString("\n")
	}
	return sb.String()
}

func caracteresDe(hs []Hallazgo) int {
	n := 0
	for _, h := range hs {
		n += utf8.RuneCountInString(h.Texto)
	}
	return n
}

// Dueño en «Yo» (personal=true) ve las personales y las públicas; en otro chat, solo las públicas.
func TestFiltroPorTipo(t *testing.T) {
	b := abrirTest(t, nil)
	b.AgregarNota(AlcancePersonal, "El código del portón es 4471.")
	b.AgregarNota(AlcancePublica, "El horario de la tienda es de 9 a 13.")

	yo, _ := b.Contexto(context.Background(), true, "¿cuál es el código del portón?", ahoraFijo)
	if !strings.Contains(textosDe(yo), "4471") || !strings.Contains(textosDe(yo), "tienda") {
		t.Fatalf("el dueño en «Yo» tiene que ver las dos: %+v", yo)
	}
	otro, _ := b.Contexto(context.Background(), false, "¿cuál es el código del portón?", ahoraFijo)
	if strings.Contains(textosDe(otro), "4471") {
		t.Fatalf("una fuente personal no puede salir fuera de «Yo»: %+v", otro)
	}
	if !strings.Contains(textosDe(otro), "tienda") {
		t.Fatalf("la pública tiene que salir en cualquier chat: %+v", otro)
	}
}

func TestSinFuentesAplicablesDaVacio(t *testing.T) {
	b := abrirTest(t, nil)
	b.AgregarNota(AlcancePersonal, "Solo para mí: la clave del wifi.")
	hs, err := b.Contexto(context.Background(), false, "clave del wifi", ahoraFijo)
	if err != nil || len(hs) != 0 {
		t.Fatalf("sin fuentes aplicables tiene que dar vacío: %v, %+v", err, hs)
	}
	if hs, _ := abrirTest(t, nil).Contexto(context.Background(), true, "lo que sea", ahoraFijo); len(hs) != 0 {
		t.Fatalf("sin ninguna fuente tiene que dar vacío: %+v", hs)
	}
}

// Hasta 6.000 caracteres se manda todo, aunque la pregunta no comparta palabras con las notas.
func TestHastaSeisMilMandaTodoSinBuscar(t *testing.T) {
	b := abrirTest(t, nil)
	b.AgregarNota(AlcancePublica, "El horario de la tienda es de 9 a 13.")
	b.AgregarNota(AlcancePublica, "Los envíos salen los martes.")
	hs, err := b.Contexto(context.Background(), false, "¿cuánto cuesta el colectivo a Tucumán?", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	// Las dos notas públicas están en la misma fuente: un hallazgo con el texto de las dos.
	if len(hs) != 1 {
		t.Fatalf("con poco texto se tiene que mandar todo: %+v", hs)
	}
	if !strings.Contains(textosDe(hs), "martes") {
		t.Fatalf("el texto completo tiene que llegar: %+v", hs)
	}
}

// Más de 6.000 caracteres: se busca, y lo que se manda respeta el tope de 2.400.
func TestMasDeSeisMilBusca(t *testing.T) {
	b := abrirTest(t, nil)
	grande(t, b, AlcancePersonal, "relleno.txt", 7000)
	b.AgregarNota(AlcancePersonal, "La garantía de la heladera es de 12 meses.")
	hs, err := b.Contexto(context.Background(), true, "¿cuál es la garantía de la heladera?", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(textosDe(hs), "12 meses") {
		t.Fatalf("la búsqueda tiene que encontrar la garantía: %+v", hs)
	}
	if n := caracteresDe(hs); n > topeMedio {
		t.Fatalf("pasó el tope de %d caracteres: %d", topeMedio, n)
	}
	if n := caracteresDe(hs); n >= 7000 {
		t.Fatalf("no tiene que mandar todo el relleno: %d", n)
	}
}

// Sin hallazgos (y más de 6.000 caracteres): los títulos y la nota más reciente cortada a 1.000.
func TestSinHallazgosMandaTitulosYReciente(t *testing.T) {
	b := abrirTest(t, nil)
	grande(t, b, AlcancePublica, "relleno.txt", 7000)
	b.AgregarNota(AlcancePublica, "Los envíos salen los martes por la mañana.")
	hs, err := b.Contexto(context.Background(), false, "¿cuánto cuesta el colectivo a Tucumán?", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 2 || hs[0].Fuente != NombreTitulos {
		t.Fatalf("sin hallazgos tiene que mandar títulos y reciente: %+v", hs)
	}
	if !strings.Contains(hs[0].Texto, "relleno.txt") || utf8.RuneCountInString(hs[0].Texto) > topeTitulos {
		t.Fatalf("títulos: %q", hs[0].Texto)
	}
	if hs[1].Fuente != NombreNotasPublicas || utf8.RuneCountInString(hs[1].Texto) > topeReciente {
		t.Fatalf("la nota más reciente tiene que ser la última y cortarse: %+v", hs[1])
	}
}

// Más de 20.000 caracteres: cuatro fragmentos como mucho y tope de 3.000.
func TestMasDeVeinteMilTopeDeTres(t *testing.T) {
	b := abrirTest(t, nil)
	grande(t, b, AlcancePublica, "enorme.txt", 21000)
	hs, err := b.Contexto(context.Background(), false, "¿hay algo sobre la heladera?", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) == 0 {
		t.Fatal("tiene que haber algo, aunque sea títulos")
	}
	if n := caracteresDe(hs); n > topeGrande {
		t.Fatalf("pasó el tope de %d: %d", topeGrande, n)
	}
}

// Cambiar el tipo de una fuente cambia quién la ve.
func TestCambiarTipoAfectaLasBusquedas(t *testing.T) {
	b := abrirTest(t, nil)
	f, _ := b.AgregarNota(AlcancePersonal, "El código del portón es 4471.")
	if hs, _ := b.Contexto(context.Background(), false, "portón", ahoraFijo); len(hs) != 0 {
		t.Fatalf("personal no sale fuera de «Yo»: %+v", hs)
	}
	if err := b.CambiarTipo(f.ID, AlcancePublica); err != nil {
		t.Fatal(err)
	}
	if hs, _ := b.Contexto(context.Background(), false, "portón", ahoraFijo); !strings.Contains(textosDe(hs), "4471") {
		t.Fatalf("publica tiene que salir en cualquier chat: %+v", hs)
	}
}

// Las notas se mandan separadas por línea, sin el delimitador interno.
func TestNotasSeMandanSinDelimitador(t *testing.T) {
	b := abrirTest(t, nil)
	b.AgregarNota(AlcancePublica, "Primera nota.")
	b.AgregarNota(AlcancePublica, "Segunda nota.")
	hs, _ := b.Contexto(context.Background(), false, "nota", ahoraFijo)
	if len(hs) != 1 || strings.ContainsRune(hs[0].Texto, '\u001e') || !strings.Contains(hs[0].Texto, "Primera nota.\nSegunda nota.") {
		t.Fatalf("texto de las notas: %+v", hs)
	}
}

// Con embeddings, la nota personal no se manda al proveedor cuando pregunta alguien que no es el dueño en «Yo».
func TestEmbeddingsNoMandanLaPersonalFuera(t *testing.T) {
	emb := &embFalso{}
	b := abrirTest(t, emb)
	if err := b.Ajustar(Config{Activo: true, ClaveEmbeddings: "nvidia-1"}); err != nil {
		t.Fatal(err)
	}
	b.AgregarNota(AlcancePersonal, "Guardé el dinero secreto en el cajón.")
	grande(t, b, AlcancePublica, "relleno.txt", 7000)
	if _, err := b.Contexto(context.Background(), false, "¿dónde está el dinero?", ahoraFijo); err != nil {
		t.Fatal(err)
	}
	for _, s := range emb.enviados() {
		if strings.Contains(s, "secreto") {
			t.Fatalf("la nota personal salió hacia los embeddings: %q", s)
		}
	}
	if len(emb.enviados()) == 0 {
		t.Fatal("tendrían que haberse embebido los fragmentos públicos")
	}
}
