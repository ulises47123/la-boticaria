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

func TestExportarEImportarIdaYVuelta(t *testing.T) {
	origen := abrirTest(t, nil)
	futbol, _ := origen.CrearBase("Fútbol")
	rellenos(t, origen, "", 5)
	rellenos(t, origen, futbol.ID, 5)
	if _, err := origen.AgregarNota("", "La garantía de la heladera es de 12 meses."); err != nil {
		t.Fatal(err)
	}
	if _, err := origen.Importar(futbol.ID, "partidos.txt", []byte("El partido es el sábado a las 18 en la cancha de Aguilares.")); err != nil {
		t.Fatal(err)
	}
	if err := origen.AsignarBase("grupo@g.us", futbol.ID, "Equipo"); err != nil {
		t.Fatal(err)
	}
	if err := origen.Ajustar(Config{Activo: true, TopK: 3}); err != nil {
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
	// Una fuente de notas por base más el TXT importado en Fútbol: tres textos, además de rag.json y fuentes.json.
	if len(archivos) != 5 {
		t.Fatalf("el respaldo debe tener rag.json, fuentes.json y un texto por fuente: %d archivos", len(archivos))
	}

	destino := abrirTest(t, nil)
	if err := destino.ImportarRespaldo(archivos); err != nil {
		t.Fatalf("importar: %v", err)
	}
	if n := len(destino.Fuentes("")); n != 3 {
		t.Fatalf("fuentes importadas: %d, se esperaban 3", n)
	}
	c := destino.Config()
	if !c.Activo || c.TopK != 3 || len(c.Bases) != 2 {
		t.Fatalf("configuración importada: %+v", c)
	}
	if bc := c.BasePorChat["grupo@g.us"]; bc.Nombre != "Equipo" {
		t.Fatalf("asignaciones importadas: %+v", c.BasePorChat)
	}
	h, err := destino.Buscar(context.Background(), futbol.ID, "partido cancha", ahoraFijo)
	if err != nil || len(h) == 0 || !strings.Contains(h[0].Texto, "Aguilares") {
		t.Fatalf("tras importar debe reindexarse y encontrar: %+v, %v", h, err)
	}
	h, _ = destino.Buscar(context.Background(), "", "garantía heladera", ahoraFijo)
	if len(h) == 0 || !strings.Contains(h[0].Texto, "heladera") {
		t.Fatalf("la base personal también debe volver: %+v", h)
	}
}

func TestImportarRespaldoBasuraNoCambiaNada(t *testing.T) {
	b := abrirTest(t, nil)
	if _, err := b.AgregarNota("", "Mi cumple es el 20 de agosto."); err != nil {
		t.Fatal(err)
	}
	rellenos(t, b, "", 5)
	antes := len(b.Fuentes(""))
	cfgAntes := b.Config()

	casos := []map[string][]byte{
		{"fuentes.json": []byte("basura{")},
		{"rag.json": []byte("{roto"), "fuentes.json": []byte(`{"version":1,"fuentes":[]}`)},
		{"fuentes.json": []byte(`{"version":1,"fuentes":[{"id":"1","nombre":"x","tipo":"txt","base":"no-existe"}]}`), "textos/1.txt": []byte("hola")},
		{"fuentes.json": []byte(`{"version":1,"fuentes":[{"id":"1","nombre":"x","tipo":"txt"}]}`)},
		{"otra.json": []byte("{}")},
	}
	for i, caso := range casos {
		if err := b.ImportarRespaldo(caso); err == nil {
			t.Fatalf("caso %d: el respaldo basura debe dar error", i)
		}
		if n := len(b.Fuentes("")); n != antes {
			t.Fatalf("caso %d: cambiaron las fuentes (%d, antes %d)", i, n, antes)
		}
		if c := b.Config(); len(c.Bases) != len(cfgAntes.Bases) || c.Activo != cfgAntes.Activo {
			t.Fatalf("caso %d: cambió la configuración: %+v", i, c)
		}
	}
	h, _ := b.Buscar(context.Background(), "", "cumple agosto", ahoraFijo)
	if len(h) == 0 {
		t.Fatal("tras los fallos la búsqueda debe seguir igual")
	}
}
