package ayuda

import (
	"strings"
	"testing"
)

func TestEstilosCargados(t *testing.T) {
	ids := []string{"normal", "versalitas", "sans_negrita", "cursiva", "doble_trazo", "circulado"}
	lista := Estilos()
	if len(lista) != len(ids) {
		t.Fatalf("hay %d estilos, quiero %d", len(lista), len(ids))
	}
	for i, id := range ids {
		if lista[i].ID != id {
			t.Errorf("estilo %d = %q, quiero %q", i, lista[i].ID, id)
		}
		if lista[i].Muestra == "" || lista[i].Nombre == "" || lista[i].Riesgo == "" {
			t.Errorf("estilo %q sin muestra, nombre o riesgo", id)
		}
	}
	if lista[0].Muestra != "Ayuda" {
		t.Errorf("la muestra de normal = %q", lista[0].Muestra)
	}
}

func TestEstilizarTabla(t *testing.T) {
	casos := []struct{ entrada, estilo, quiero string }{
		{"Ayuda", "sans_negrita", "𝗔𝘆𝘂𝗱𝗮"},
		{"2026", "sans_negrita", "𝟮𝟬𝟮𝟲"},
		{"2026", "normal", "2026"},
		{"2026", "versalitas", "2026"},
		{"qx", "versalitas", "qx"},
		{"QX", "versalitas", "QX"},
		{"¿Hola? ¡sí!", "sans_negrita", "¿𝗛𝗼𝗹𝗮? ¡𝘀í!"},
		{"Ayuda", "id_que_no_existe", "Ayuda"},
		{"", "sans_negrita", ""},
		{"  ... ", "cursiva", "  ... "},
	}
	for _, c := range casos {
		if got := Estilizar(c.entrada, c.estilo); got != c.quiero {
			t.Errorf("Estilizar(%q, %q) = %q, quiero %q", c.entrada, c.estilo, got, c.quiero)
		}
	}
}

func TestEstilizarNoTocaEmojisNiSignos(t *testing.T) {
	got := Estilizar("🙂 ok!", "doble_trazo")
	if !strings.HasPrefix(got, "🙂 ") || !strings.HasSuffix(got, "!") {
		t.Errorf("emoji o signos cambiados: %q", got)
	}
}

func TestAcentosDejarYCombinar(t *testing.T) {
	u := Estilizar("u", "sans_negrita")
	if got := Estilizar("ú", "sans_negrita"); got != "ú" {
		t.Errorf("dejar: ú = %q, quiero sin tocar", got)
	}
	if got := EstilizarAcentos("ú", "sans_negrita", "combinar"); got != u+"́" {
		t.Errorf("combinar: ú = %q, quiero %q", got, u+"́")
	}
	if got := Estilizar("ú", "sans_negrita"); got != "ú" {
		t.Errorf("dejar con NFD: %q debe quedar igual", got)
	}
	n := Estilizar("n", "cursiva")
	if got := EstilizarAcentos("Ñ", "cursiva", "combinar"); got != Estilizar("N", "cursiva")+"̃" {
		t.Errorf("combinar: Ñ = %q", got)
	}
	if got := EstilizarAcentos("ñ", "cursiva", "combinar"); got != n+"̃" {
		t.Errorf("combinar con NFD: %q, quiero %q", got, n+"̃")
	}
	if got := EstilizarAcentos("ñ", "cursiva", "dejar"); got != "ñ" {
		t.Errorf("dejar: ñ = %q", got)
	}
}

func TestEstilizarRespetaLongitudDeCadenas(t *testing.T) {
	for _, e := range listaEstilos {
		if len(e.mayus) != 26 || len(e.minus) != 26 {
			t.Errorf("%s: cadenas de longitud incorrecta", e.id)
		}
	}
}
