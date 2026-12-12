package rag

import (
	"fmt"
	"strings"
	"testing"
)

func palabrasNumeradas(prefijo string, n int) string {
	ws := make([]string, n)
	for i := range ws {
		ws[i] = fmt.Sprintf("%s%d", prefijo, i+1)
	}
	return strings.Join(ws, " ")
}

func TestTrocearAcumulaParrafosHastaLasPalabrasMinimas(t *testing.T) {
	texto := palabrasNumeradas("a", 50) + "\n\n" + palabrasNumeradas("b", 50) + "\n\n" + palabrasNumeradas("c", 50)
	got := trocear(texto)
	if len(got) != 1 {
		t.Fatalf("150 palabras en tres párrafos deben quedar en un fragmento, hay %d", len(got))
	}
	if !strings.Contains(got[0], "a50") || !strings.Contains(got[0], "c1 ") {
		t.Fatalf("el fragmento no tiene los tres párrafos: %q", got[0])
	}

	dos := palabrasNumeradas("a", 150) + "\n\n" + palabrasNumeradas("b", 150)
	if got := trocear(dos); len(got) != 2 {
		t.Fatalf("dos párrafos de 150 palabras deben ser dos fragmentos, hay %d", len(got))
	}
}

func TestTrocearParrafoLargoConSolapamiento(t *testing.T) {
	got := trocear(palabrasNumeradas("w", 400))
	if len(got) != 3 {
		t.Fatalf("400 palabras deben dar 3 bloques (160, 160 y 140), hay %d", len(got))
	}
	for i, g := range got {
		if n := len(strings.Fields(g)); n > 160 {
			t.Fatalf("bloque %d con %d palabras, máximo 160", i, n)
		}
	}
	// El segundo bloque empieza en la palabra 131: las palabras 131 a 160 están en los dos bloques.
	if !strings.HasPrefix(got[1], "w131 ") || !strings.Contains(got[0], "w160") || !strings.Contains(got[1], "w160 ") {
		t.Fatalf("no hay solapamiento de 30 palabras entre bloques: %q / %q", got[0][:20], got[1][:20])
	}
}

func TestTrocearRenglonesConFechaLlevanElTituloDeSuSeccion(t *testing.T) {
	texto := "# Calendario\n\nPrimer parcial de redes.\n\n" +
		"14/02 Entrega del TP de ética\nlunes 3 Clase práctica\n\n" +
		"Planificación general sin fecha."
	want := []string{
		"Calendario\nPrimer parcial de redes.",
		"Calendario: 14/02 Entrega del TP de ética",
		"Calendario: lunes 3 Clase práctica",
		"Planificación general sin fecha.",
	}
	got := trocear(texto)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("fragmentos:\n%q\nse esperaba:\n%q", got, want)
	}
}

func TestEsRenglonFecha(t *testing.T) {
	si := []string{"14/02 entrega", "14 de febrero: parcial", "lunes 3 clase", "2027-02-14 examen", "- 14/02 turno", "Miércoles 9 práctica"}
	no := []string{"Lunes a viernes atendemos", "Parcial del 14/02", "hola", "14 personas vinieron"}
	for _, s := range si {
		if !esRenglonFecha(s) {
			t.Errorf("%q debería ser renglón con fecha", s)
		}
	}
	for _, s := range no {
		if esRenglonFecha(s) {
			t.Errorf("%q no debería ser renglón con fecha", s)
		}
	}
}
