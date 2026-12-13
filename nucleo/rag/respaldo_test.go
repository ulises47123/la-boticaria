package rag

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

// zipAMapa lee un zip y devuelve sus archivos por nombre.
func zipAMapa(t *testing.T, datos []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		d, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = d
	}
	return out
}

func TestExportarEImportarIdaYVueltaConTipos(t *testing.T) {
	origen := abrirTest(t, nil)
	origen.AgregarNota(AlcancePersonal, "La garantía de la heladera es de 12 meses.")
	origen.AgregarNota(AlcancePublica, "Abrimos de 9 a 13.")
	if _, err := origen.Importar(AlcancePublica, "partidos.txt", []byte("El partido es el sábado en la cancha de Aguilares.")); err != nil {
		t.Fatal(err)
	}
	if err := origen.Ajustar(Config{Activo: false}); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := origen.Exportar(&buf); err != nil {
		t.Fatal(err)
	}
	archivos := zipAMapa(t, buf.Bytes())
	for _, n := range []string{"rag.json", "fuentes.json"} {
		if _, ok := archivos[n]; !ok {
			t.Fatalf("falta %s en el respaldo", n)
		}
	}
	// Dos fuentes de notas (personal y pública) más el TXT público: tres textos.
	textos := 0
	for n := range archivos {
		if strings.HasPrefix(n, "textos/") {
			textos++
		}
	}
	if textos != 3 {
		t.Fatalf("se esperaban 3 textos, hay %d", textos)
	}

	destino := abrirTest(t, nil)
	if err := destino.ImportarRespaldo(archivos); err != nil {
		t.Fatalf("ImportarRespaldo: %v", err)
	}
	if destino.Config().Activo {
		t.Fatal("el apagado del respaldo tiene que volver")
	}
	fs := destino.Fuentes()
	if len(fs) != 3 {
		t.Fatalf("fuentes tras importar: %+v", fs)
	}
	tipos := map[string]int{}
	for _, f := range fs {
		tipos[f.Tipo]++
	}
	if tipos[AlcancePersonal] != 1 || tipos[AlcancePublica] != 2 {
		t.Fatalf("los tipos no se conservaron: %+v", fs)
	}
	hs, _ := destino.Contexto(context.Background(), false, "garantía", ahoraFijo)
	if strings.Contains(textosDe(hs), "12 meses") {
		t.Fatalf("la personal no tiene que salir fuera de «Yo» tras importar: %+v", hs)
	}
}

// Un respaldo de la versión con bases (fuentes.json sin formato, tipo = formato, con base) queda todo como personal.
func TestImportarRespaldoViejoQuedaPersonal(t *testing.T) {
	b := abrirTest(t, nil)
	archivos := map[string][]byte{
		"rag.json": []byte(`{"activo": true, "top_k": 4, "bases": [{"id":"personal","nombre":"Personal"}], "base_por_chat": {}}`),
		"fuentes.json": []byte(`{"version": 1, "fuentes": [
			{"id": "1", "base": "personal", "nombre": "garantia.txt", "tipo": "txt", "creado": "2026-11-01T10:00:00Z", "bytes": 40},
			{"id": "2", "base": "futbol", "nombre": "Notas de WhatsApp", "tipo": "nota", "creado": "2026-11-02T10:00:00Z", "bytes": 30}]}`),
		"textos/1.txt": []byte("La garantía de la heladera es de 12 meses."),
		"textos/2.txt": []byte("El partido es el sábado en la cancha."),
	}
	if err := b.ImportarRespaldo(archivos); err != nil {
		t.Fatalf("respaldo viejo: %v", err)
	}
	fs := b.Fuentes()
	if len(fs) != 2 {
		t.Fatalf("fuentes: %+v", fs)
	}
	if fs[0].Formato != "txt" || fs[0].Tipo != AlcancePersonal || fs[1].Formato != formatoNota || fs[1].Tipo != AlcancePersonal {
		t.Fatalf("el respaldo viejo tiene que quedar como personal: %+v", fs)
	}
}

func TestImportarRespaldoBasuraNoCambiaNada(t *testing.T) {
	b := abrirTest(t, nil)
	b.AgregarNota(AlcancePublica, "Nota que tiene que seguir.")
	antes := len(b.Fuentes())

	malos := []map[string][]byte{
		{"rag.json": []byte(`{}`)},
		{"rag.json": []byte(`{}`), "fuentes.json": []byte(`{"version": 9, "fuentes": []}`)},
		{"rag.json": []byte(`{}`), "fuentes.json": []byte(`{"version": 2, "fuentes": [{"id":"1","nombre":"x","formato":"txt","tipo":"secreto","creado":"","bytes":1}]}`), "textos/1.txt": []byte("x")},
		{"rag.json": []byte(`{}`), "fuentes.json": []byte(`{"version": 2, "fuentes": [{"id":"1","nombre":"x","formato":"txt","tipo":"publica","creado":"","bytes":1}]}`)},
	}
	for i, m := range malos {
		if err := b.ImportarRespaldo(m); err == nil {
			t.Fatalf("respaldo %d tenía que fallar", i)
		}
	}
	if n := len(b.Fuentes()); n != antes {
		t.Fatalf("un respaldo malo cambió las fuentes: %d -> %d", antes, n)
	}
}
