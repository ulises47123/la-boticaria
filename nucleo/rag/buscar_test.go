package rag

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestBuscarBM25EncuentraElFragmentoCorrecto(t *testing.T) {
	b := abrirTest(t, nil)
	rellenos(t, b, "", 6)
	if _, err := b.AgregarNota("", "Nuestro horario de atención es de lunes a viernes de 9 a 18 horas."); err != nil {
		t.Fatal(err)
	}
	h, err := b.Buscar(context.Background(), "", "¿cuál es el horario de atención?", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) == 0 || !strings.Contains(h[0].Texto, "horario") {
		t.Fatalf("debería encontrar el horario: %+v", h)
	}
	if h[0].Fuente != NombreNotas || h[0].FuenteID == "" {
		t.Fatalf("la fuente del hallazgo no está bien: %+v", h[0])
	}
}

func TestBuscarPreguntaSinRelacionNoDaHallazgos(t *testing.T) {
	b := abrirTest(t, nil)
	rellenos(t, b, "", 6)
	h, err := b.Buscar(context.Background(), "", "¿cuál es la capital de Francia?", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 0 {
		t.Fatalf("una pregunta sin relación no debe tener hallazgos: %+v", h)
	}
}

func TestBuscarPorFechaSinPalabrasEnComun(t *testing.T) {
	b := abrirTest(t, nil)
	rellenos(t, b, "", 6)
	if _, err := b.AgregarNota("", "Turno en la peluquería 19/11 a las 17."); err != nil {
		t.Fatal(err)
	}
	h, err := b.Buscar(context.Background(), "", "¿qué hago mañana?", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) == 0 || !strings.Contains(h[0].Texto, "peluquería") {
		t.Fatalf("«mañana» debe traer lo anotado para el 19/11: %+v", h)
	}
}

func TestBuscarRespetaTopK(t *testing.T) {
	b := abrirTest(t, nil)
	// «zapatilla» está en 3 de 11 fragmentos: con menos, la idf no llega al umbral.
	for i := 0; i < 3; i++ {
		if _, err := b.AgregarNota("", "Zapatilla número "+strings.Repeat("x", i+1)+" talle 40."); err != nil {
			t.Fatal(err)
		}
	}
	rellenos(t, b, "", 8)
	if err := b.Ajustar(Config{Activo: true, TopK: 2}); err != nil {
		t.Fatal(err)
	}
	h, err := b.Buscar(context.Background(), "", "zapatilla", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 2 {
		t.Fatalf("TopK 2 debe devolver 2 hallazgos, hay %d", len(h))
	}
}

func TestBuscarAislaLasBases(t *testing.T) {
	b := abrirTest(t, nil)
	futbol, err := b.CrearBase("Fútbol")
	if err != nil {
		t.Fatal(err)
	}
	rellenos(t, b, "", 5)
	rellenos(t, b, futbol.ID, 5)
	if _, err := b.AgregarNota("", "La garantía de la heladera es de 12 meses."); err != nil {
		t.Fatal(err)
	}
	if _, err := b.AgregarNota(futbol.ID, "El partido es el sábado a las 18 en la cancha de Aguilares."); err != nil {
		t.Fatal(err)
	}

	// Cada base encuentra lo suyo...
	h, err := b.Buscar(context.Background(), "", "garantía de la heladera", ahoraFijo)
	if err != nil || len(h) == 0 || !strings.Contains(h[0].Texto, "heladera") {
		t.Fatalf("Personal debe encontrar la garantía: %+v, %v", h, err)
	}
	h, err = b.Buscar(context.Background(), futbol.ID, "partido en la cancha", ahoraFijo)
	if err != nil || len(h) == 0 || !strings.Contains(h[0].Texto, "Aguilares") {
		t.Fatalf("Fútbol debe encontrar el partido: %+v, %v", h, err)
	}
	// ...y nunca trae lo de la otra.
	h, err = b.Buscar(context.Background(), futbol.ID, "garantía de la heladera", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range h {
		if strings.Contains(x.Texto, "heladera") {
			t.Fatalf("la base Fútbol devolvió un fragmento de Personal: %+v", x)
		}
	}
	h, err = b.Buscar(context.Background(), "", "partido en la cancha", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range h {
		if strings.Contains(x.Texto, "Aguilares") {
			t.Fatalf("la base Personal devolvió un fragmento de Fútbol: %+v", x)
		}
	}
	if _, err := b.Buscar(context.Background(), "no-existe", "algo", ahoraFijo); err == nil {
		t.Fatal("buscar en una base que no existe debe fallar")
	}
}

func TestBuscarConEmbeddingsGuardaYReutilizaVectores(t *testing.T) {
	emb := &embFalso{}
	b := abrirTest(t, emb)
	if err := b.Ajustar(Config{Activo: true, ClaveEmbeddings: "nvidia"}); err != nil {
		t.Fatal(err)
	}
	rellenos(t, b, "", 5)
	if _, err := b.AgregarNota("", "Se devuelve el dinero si el producto falla."); err != nil {
		t.Fatal(err)
	}

	h, err := b.Buscar(context.Background(), "", "¿me reintegran la plata?", ahoraFijo)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) == 0 || !strings.Contains(h[0].Texto, "dinero") {
		t.Fatalf("con embeddings debe encontrar la nota por significado: %+v", h)
	}
	pasajes, consultas := emb.contadores()
	if pasajes != 6 || consultas != 1 {
		t.Fatalf("primera búsqueda: %d pasajes y %d consultas, se esperaba 6 y 1", pasajes, consultas)
	}
	if _, err := b.Buscar(context.Background(), "", "¿me reintegran la plata?", ahoraFijo); err != nil {
		t.Fatal(err)
	}
	pasajes, consultas = emb.contadores()
	if pasajes != 6 || consultas != 2 {
		t.Fatalf("segunda búsqueda debe reusar los vectores: %d pasajes, %d consultas", pasajes, consultas)
	}
	if emb.modelos[0] != modeloEmbeddingsNvidia {
		t.Fatalf("sin modelo configurado debe usar el de NVIDIA por defecto, usó %q", emb.modelos[0])
	}
}

func TestBuscarSiLosEmbeddingsFallanSigueConBM25(t *testing.T) {
	emb := &embFalso{falla: true}
	b := abrirTest(t, emb)
	if err := b.Ajustar(Config{Activo: true, ClaveEmbeddings: "nvidia", ModeloEmbeddings: "m1"}); err != nil {
		t.Fatal(err)
	}
	rellenos(t, b, "", 5)
	if _, err := b.AgregarNota("", "La garantía cubre defectos de fábrica por 12 meses."); err != nil {
		t.Fatal(err)
	}
	h, err := b.Buscar(context.Background(), "", "¿qué cubre la garantía?", ahoraFijo)
	if err != nil {
		t.Fatalf("un fallo de embeddings no debe ser error de búsqueda: %v", err)
	}
	if len(h) == 0 || !strings.Contains(h[0].Texto, "garantía") {
		t.Fatalf("con embeddings caídos debe seguir funcionando BM25: %+v", h)
	}
}

func TestFusionRRF(t *testing.T) {
	got := fusionar([][]int{{3, 1}, {1, 2}})
	var orden []int
	for _, p := range got {
		orden = append(orden, p.idx)
	}
	// 1 aparece en primer y segundo lugar; 3 en primero de una lista; 2 en segundo de la otra.
	if len(orden) != 3 || orden[0] != 1 || orden[1] != 3 || orden[2] != 2 {
		t.Fatalf("orden RRF %v, se esperaba [1 3 2]", orden)
	}
}

func TestBuscarVacioNoFalla(t *testing.T) {
	b := abrirTest(t, nil)
	h, err := b.Buscar(context.Background(), "", "hola", ahoraFijo)
	if err != nil || len(h) != 0 {
		t.Fatalf("base vacía: %v, %v", h, err)
	}
}

func TestBaseChicaRespondePorCobertura(t *testing.T) {
	b := abrirTest(t, nil)
	if _, err := b.AgregarNota("", "La clave del wifi de la casa es girasol2027"); err != nil {
		t.Fatal(err)
	}
	h, err := b.Buscar(context.Background(), "", "cuál es la clave del wifi?", time.Date(2027, 1, 10, 12, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 1 {
		t.Fatalf("con una sola nota que coincide tenía que encontrarla, salió %d", len(h))
	}
	h, _ = b.Buscar(context.Background(), "", "receta de empanadas salteñas", time.Date(2027, 1, 10, 12, 0, 0, 0, time.Local))
	if len(h) != 0 {
		t.Fatalf("una pregunta sin relación no tenía que traer nada, salió %d", len(h))
	}
}

func TestUnaPalabraEnComunAlcanza(t *testing.T) {
	b := abrirTest(t, nil)
	if _, err := b.AgregarNota("", "El turno con el dentista es el viernes 18 a las 10 en la clinica San Roque"); err != nil {
		t.Fatal(err)
	}
	h, err := b.Buscar(context.Background(), "", "a que hora era el dentista?", time.Date(2027, 1, 10, 12, 0, 0, 0, time.Local))
	if err != nil || len(h) != 1 {
		t.Fatalf("tenía que encontrar la nota del dentista: %v %d", err, len(h))
	}
}
