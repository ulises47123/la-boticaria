package rag

import (
	"reflect"
	"testing"
)

func TestTokensSinTildesConservaLaEnie(t *testing.T) {
	if !reflect.DeepEqual(tokens("ENVÍOS"), tokens("envios")) {
		t.Fatalf("las tildes y mayúsculas deben dar lo mismo: %v vs %v", tokens("ENVÍOS"), tokens("envios"))
	}
	if reflect.DeepEqual(tokens("año"), tokens("ano")) {
		t.Fatalf("la ñ debe distinguir «año» de «ano»: %v", tokens("año"))
	}
}

func TestTokensDescartaStopwordsYCortas(t *testing.T) {
	if !reflect.DeepEqual(tokens("de la casa"), tokens("casa")) {
		t.Fatalf("«de la» son stopwords: %v", tokens("de la casa"))
	}
	if got := tokens("hola, a y o de"); len(got) != 0 {
		t.Fatalf("solo stopwords o palabras de una letra no dan tokens: %v", got)
	}
	if got := tokens("a"); len(got) != 0 {
		t.Fatalf("una letra no es token: %v", got)
	}
}

func TestTokensUsaRaizEspanola(t *testing.T) {
	if !reflect.DeepEqual(tokens("pagos"), tokens("pagar")) {
		// Snowball no iguala todo, pero el plural y el singular sí.
		if !reflect.DeepEqual(tokens("pagos"), tokens("pago")) {
			t.Fatalf("plural y singular deben dar la misma raíz: %v %v", tokens("pagos"), tokens("pago"))
		}
	}
	if !reflect.DeepEqual(tokens("horarios"), tokens("horario")) {
		t.Fatalf("horarios y horario deben coincidir: %v %v", tokens("horarios"), tokens("horario"))
	}
}

func TestBM25OrdenaPorRelevancia(t *testing.T) {
	docs := [][]string{
		tokens("Aceptamos pagos con tarjeta de crédito"),
		tokens("Envíos a todo el país"),
		tokens("Pago en efectivo en sucursal"),
	}
	p := nuevoBM25(docs).puntajes(tokens("pagar con tarjeta"))
	if !(p[0] > p[2] && p[2] > 0 && p[1] == 0) {
		t.Fatalf("orden esperado doc0 > doc2 > 0 = doc1, puntajes %v", p)
	}
}

func TestBM25VacioNoFalla(t *testing.T) {
	m := nuevoBM25(nil)
	if p := m.puntajes(tokens("algo")); len(p) != 0 {
		t.Fatalf("índice vacío: %v", p)
	}
}
