package recordatorios

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// ahoraTest es sábado 12/12/2026 a las 10:00, en la zona de Jujuy (UTC-3).
var ahoraTest = time.Date(2026, 12, 12, 10, 0, 0, 0, time.FixedZone("ART", -3*3600))

func fecha(anio int, mes time.Month, dia, h, m int) time.Time {
	return time.Date(anio, mes, dia, h, m, 0, 0, ahoraTest.Location())
}

func TestLeerFormatos(t *testing.T) {
	casos := []struct {
		entrada string
		vence   time.Time
		texto   string
	}{
		{"en 20 minutos comprar pan", ahoraTest.Add(20 * time.Minute), "comprar pan"},
		{"en 1 hora llamar a mamá", ahoraTest.Add(time.Hour), "llamar a mamá"},
		{"en 2 horas llamar", ahoraTest.Add(2 * time.Hour), "llamar"},
		{"en media hora revisar el horno", ahoraTest.Add(30 * time.Minute), "revisar el horno"},
		{"en un rato sacar la ropa", ahoraTest.Add(30 * time.Minute), "sacar la ropa"},
		{"hoy a las 18 comprar pan", fecha(2026, 12, 12, 18, 0), "comprar pan"},
		{"mañana a las 9 comprar pan", fecha(2026, 12, 13, 9, 0), "comprar pan"},
		{"pasado mañana a las 9:30 pagar la luz", fecha(2026, 12, 14, 9, 30), "pagar la luz"},
		{"mañana 9:00 comprar pan", fecha(2026, 12, 13, 9, 0), "comprar pan"},
		{"mañana a las 9 de la mañana comprar pan", fecha(2026, 12, 13, 9, 0), "comprar pan"},
		{"el viernes a las 10 que tengo dentista", fecha(2026, 12, 18, 10, 0), "tengo dentista"},
		{"el viernes que viene a las 10 dentista", fecha(2026, 12, 18, 10, 0), "dentista"},
		{"el sábado a las 11 pan", fecha(2026, 12, 12, 11, 0), "pan"},
		{"el sábado a las 9 pan", fecha(2026, 12, 19, 9, 0), "pan"},
		{"el 18 a las 9 comprar pan", fecha(2026, 12, 18, 9, 0), "comprar pan"},
		{"el 3 a las 9 pan", fecha(2027, 1, 3, 9, 0), "pan"},
		{"18/12 a las 9 comprar pan", fecha(2026, 12, 18, 9, 0), "comprar pan"},
		{"14/2 a las 9 comprar pan", fecha(2027, 2, 14, 9, 0), "comprar pan"},
		{"el 14 de febrero a las 9 pan", fecha(2027, 2, 14, 9, 0), "pan"},
		{"mañana a la tarde comprar pan", fecha(2026, 12, 13, 18, 0), "comprar pan"},
		{"mañana a la mañana pan", fecha(2026, 12, 13, 9, 0), "pan"},
		{"hoy a la noche comprar", fecha(2026, 12, 12, 21, 0), "comprar"},
		{"a las 9 de la noche ir al cine", fecha(2026, 12, 12, 21, 0), "ir al cine"},
		{"9 de la mañana ir al médico", fecha(2026, 12, 13, 9, 0), "ir al médico"},
		{"a las 3 llamar", fecha(2026, 12, 12, 15, 0), "llamar"},
		{"21hs cenar", fecha(2026, 12, 12, 21, 0), "cenar"},
		{"a las 9 y cuarto ir", fecha(2026, 12, 13, 9, 15), "ir"},
		{"a las 9 y media ir", fecha(2026, 12, 13, 9, 30), "ir"},
		{"9.30 de la noche cenar", fecha(2026, 12, 12, 21, 30), "cenar"},
		{"recordame el viernes a las 10 que tengo dentista", fecha(2026, 12, 18, 10, 0), "tengo dentista"},
		{"acordame de comprar pan mañana a las 8", fecha(2026, 12, 13, 8, 0), "comprar pan"},
		{"mañana a las 9 de que hay que pagar", fecha(2026, 12, 13, 9, 0), "hay que pagar"},
	}
	for _, c := range casos {
		got, err := Leer(c.entrada, ahoraTest)
		if err != nil {
			t.Errorf("%q: error %v", c.entrada, err)
			continue
		}
		if !got.Vence.Equal(c.vence) {
			t.Errorf("%q: vence %s, se esperaba %s", c.entrada, got.Vence, c.vence)
		}
		if got.Texto != c.texto {
			t.Errorf("%q: texto %q, se esperaba %q", c.entrada, got.Texto, c.texto)
		}
	}
}

func TestLeerErrores(t *testing.T) {
	casos := []struct {
		entrada string
		err     *Error
	}{
		{"comprar pan", ErrSinCuando},
		{"hoy comprar pan", ErrSinCuando},
		{"mañana comprar pan", ErrSinCuando},
		{"el viernes dentista", ErrSinCuando},
		{"a las 9", ErrSinTexto},
		{"mañana a las 9", ErrSinTexto},
		{"todos los días a las 9 tomar agua", ErrRepeticion},
		{"cada semana pagar el alquiler a las 9", ErrRepeticion},
		{"diariamente a las 9 tomar agua", ErrRepeticion},
		{"hoy a las 8 pan", ErrHoraPasada},
		{"el 3 de octubre de 2028 a las 9 pan", ErrMuyLejos},
		{"mañana a las 9 " + strings.Repeat("x", 301), ErrTextoLargo},
	}
	for _, c := range casos {
		_, err := Leer(c.entrada, ahoraTest)
		if !errors.Is(err, c.err) {
			t.Errorf("%q: error %v, se esperaba %v", c.entrada, err, c.err)
		}
	}
}

func TestLeerTextoLargoJusto(t *testing.T) {
	if _, err := Leer("mañana a las 9 "+strings.Repeat("x", 300), ahoraTest); err != nil {
		t.Fatalf("300 caracteres deberían entrar: %v", err)
	}
}

func TestCuandoTexto(t *testing.T) {
	if got := CuandoTexto(fecha(2026, 12, 18, 10, 0), ahoraTest); got != "el viernes 18/12 a las 10:00" {
		t.Errorf("CuandoTexto: %q", got)
	}
	if got := CuandoTexto(fecha(2027, 1, 3, 9, 5), ahoraTest); got != "el domingo 03/01/2027 a las 9:05" {
		t.Errorf("CuandoTexto con año: %q", got)
	}
}
