package rag

import (
	"reflect"
	"testing"
	"time"
)

func dia(anio int, mes time.Month, d int) time.Time {
	return time.Date(anio, mes, d, 0, 0, 0, 0, ahoraFijo.Location())
}

func TestLeerVentanaDiasRelativos(t *testing.T) {
	casos := []struct {
		texto string
		want  time.Time
	}{
		{"qué hago hoy", dia(2026, 11, 18)},
		{"nos vemos mañana", dia(2026, 11, 19)},
		{"y pasado mañana?", dia(2026, 11, 20)},
		{"el sábado", dia(2026, 11, 21)},
		{"el miércoles", dia(2026, 11, 18)},
		{"el miércoles que viene", dia(2026, 11, 25)},
		{"el 25", dia(2026, 11, 25)},
		{"el 5", dia(2026, 12, 5)},
		{"el 14 de febrero", dia(2027, 2, 14)},
		{"14/2", dia(2027, 2, 14)},
		{"el 3 de noviembre", dia(2027, 11, 3)},
		{"el 25 de noviembre", dia(2026, 11, 25)},
	}
	for _, c := range casos {
		v, ok := leerVentana(c.texto, ahoraFijo)
		if !ok {
			t.Errorf("%q: no leyó ninguna fecha", c.texto)
			continue
		}
		if !v.ini.Equal(c.want) {
			t.Errorf("%q: día %s, se esperaba %s", c.texto, v.ini.Format("2006-01-02"), c.want.Format("2006-01-02"))
		}
	}
}

func TestLeerVentanaMananaNoEsLoMismoQueALaManana(t *testing.T) {
	manana, ok := leerVentana("nos vemos mañana", ahoraFijo)
	if !ok || manana.parte || !manana.ini.Equal(dia(2026, 11, 19)) {
		t.Fatalf("«mañana» es el día entero de mañana: %+v", manana)
	}
	parte, ok := leerVentana("podés a la mañana?", ahoraFijo)
	if !ok || !parte.parte || !parte.ini.Equal(dia(2026, 11, 18).Add(6*time.Hour)) {
		t.Fatalf("«a la mañana» es la mañana de hoy, de 06:00 a 12:00: %+v", parte)
	}
	ambas, ok := leerVentana("mañana a la mañana", ahoraFijo)
	if !ok || !ambas.ini.Equal(dia(2026, 11, 19).Add(6*time.Hour)) {
		t.Fatalf("«mañana a la mañana» es mañana por la mañana: %+v", ambas)
	}
}

func TestLeerVentanaFinde(t *testing.T) {
	v, ok := leerVentana("que hacés el finde?", ahoraFijo)
	if !ok || !v.ini.Equal(dia(2026, 11, 21)) || !v.fin.Equal(dia(2026, 11, 23)) {
		t.Fatalf("el finde es sábado y domingo: %+v", v)
	}
}

func TestLeerVentanaHoraYParte(t *testing.T) {
	v, ok := leerVentana("te veo el jueves a las 18", ahoraFijo)
	if !ok || !v.ini.Equal(dia(2026, 11, 19).Add(18*time.Hour)) || !v.fin.Equal(dia(2026, 11, 19).Add(20*time.Hour)) {
		t.Fatalf("jueves a las 18: %+v", v)
	}
	n, ok := leerVentana("el sábado a la noche", ahoraFijo)
	if !ok || !n.ini.Equal(dia(2026, 11, 21).Add(20*time.Hour)) {
		t.Fatalf("sábado a la noche: %+v", n)
	}
}

func TestLeerVentanaFechaPasadaVaAlProximoAnio(t *testing.T) {
	v, ok := leerVentana("el 3 de octubre", ahoraFijo)
	if !ok || !v.ini.Equal(dia(2027, 10, 3)) {
		t.Fatalf("3 de octubre ya pasó: debe ser 2027, %+v", v)
	}
}

func TestLeerVentanaSinFecha(t *testing.T) {
	for _, s := range []string{"hola como estas", "buenas tardes", "te escribo más tarde", "jaja dale", "capital de Francia"} {
		if v, ok := leerVentana(s, ahoraFijo); ok {
			t.Errorf("%q no nombra ningún momento, se leyó %+v", s, v)
		}
	}
}

func TestDiasCubiertosYClaves(t *testing.T) {
	v, _ := leerVentana("el finde", ahoraFijo)
	claves := clavesDeDias(diasCubiertos(v))
	for _, k := range []string{"11-21", "11-22", "2026-11-21", "2026-11-22"} {
		if !claves[k] {
			t.Errorf("falta la clave %s en %v", k, claves)
		}
	}
	if claves["11-23"] {
		t.Errorf("el domingo 23 no es parte del finde de la consulta")
	}
}

func TestFechasDeTexto(t *testing.T) {
	got := fechasDe("Parcial el 14/02/2027, entrega 3 de marzo y reunión el 2027-04-05.")
	want := []string{"02-14", "2027-02-14", "03-03", "04-05", "2027-04-05"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fechas: %v, se esperaba %v", got, want)
	}
	if got := fechasDe("lunes 3 clase"); len(got) != 0 {
		t.Fatalf("«lunes 3» no tiene mes: %v", got)
	}
}
