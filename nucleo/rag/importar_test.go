package rag

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// docxMinimo arma un .docx válido con los párrafos dados.
func docxMinimo(t *testing.T, parrafos ...string) []byte {
	t.Helper()
	var cuerpo strings.Builder
	for _, p := range parrafos {
		fmt.Fprintf(&cuerpo, `<w:p><w:r><w:t>%s</w:t></w:r></w:p>`, p)
	}
	xml := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
		cuerpo.String() + `</w:body></w:document>`
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte(xml))
	zw.Close()
	return buf.Bytes()
}

// pdfMinimo arma un PDF de una página. Si texto es "", la página no tiene texto (como un escaneo).
func pdfMinimo(texto string) []byte {
	stream := ""
	if texto != "" {
		stream = fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", texto)
	}
	objetos := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	var offsets []int
	for i, o := range objetos {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objetos)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objetos)+1, xref)
	return buf.Bytes()
}

func TestImportarTxtLatin1(t *testing.T) {
	b := abrirTest(t, nil)
	// «Envío» en latin-1: la é y la í son un byte cada una, no UTF-8 válido.
	latin := []byte("Env\xedo de pedidos a domicilio")
	f, err := b.Importar(AlcancePersonal, "notas.txt", latin)
	if err != nil {
		t.Fatal(err)
	}
	if f.Formato != "txt" || f.Fragmentos != 1 {
		t.Fatalf("fuente: %+v", f)
	}
	if got := textoDeFuente(t, b, f.ID); !strings.Contains(got, "Envío de pedidos") {
		t.Fatalf("el texto no se decodificó como latin-1: %q", got)
	}
}

func TestImportarMarkdownSinSintaxis(t *testing.T) {
	b := abrirTest(t, nil)
	md := "# Garantía\n\n**Importante:** la garantía cubre *defectos de fábrica* por 12 meses. Ver [los términos](https://ejemplo.test/t)."
	f, err := b.Importar(AlcancePersonal, "garantia.md", []byte(md))
	if err != nil {
		t.Fatal(err)
	}
	// El título «# » se conserva en el texto guardado (el troceo lo usa para el título de cada fragmento).
	got := textoDeFuente(t, b, f.ID)
	if strings.ContainsAny(got, "*`") || strings.Contains(got, "](") {
		t.Fatalf("quedó sintaxis de Markdown: %q", got)
	}
	if !strings.Contains(got, "defectos de fábrica") || !strings.Contains(got, "los términos") {
		t.Fatalf("se perdió texto: %q", got)
	}
}

func TestImportarCsvYJson(t *testing.T) {
	b := abrirTest(t, nil)
	if _, err := b.Importar(AlcancePersonal, "precios.csv", []byte("producto,precio\nalfajor,9000\ntorta,35000")); err != nil {
		t.Fatalf("csv: %v", err)
	}
	if _, err := b.Importar(AlcancePersonal, "datos.json", []byte(`{"tema":"jardín"}`)); err != nil {
		t.Fatalf("json: %v", err)
	}
}

func TestImportarDocx(t *testing.T) {
	b := abrirTest(t, nil)
	f, err := b.Importar(AlcancePersonal, "apuntes.docx", docxMinimo(t, "Primer párrafo sobre el parcial.", "Segundo párrafo del TP &amp; anexos."))
	if err != nil {
		t.Fatal(err)
	}
	got := textoDeFuente(t, b, f.ID)
	if !strings.Contains(got, "Primer párrafo sobre el parcial.") || !strings.Contains(got, "TP & anexos.") {
		t.Fatalf("texto del docx: %q", got)
	}
	if _, err := b.Importar(AlcancePersonal, "roto.docx", []byte("no es un zip")); err == nil || !strings.Contains(err.Error(), "Word") {
		t.Fatalf("un docx inválido debe dar un error claro: %v", err)
	}
}

func TestImportarPdfConTexto(t *testing.T) {
	b := abrirTest(t, nil)
	f, err := b.Importar(AlcancePersonal, "tema.pdf", pdfMinimo("La garantia cubre doce meses"))
	if err != nil {
		t.Fatalf("PDF válido: %v", err)
	}
	if got := textoDeFuente(t, b, f.ID); !strings.Contains(got, "garantia") {
		t.Fatalf("texto del PDF: %q", got)
	}
}

func TestImportarPdfEscaneadoOInvalido(t *testing.T) {
	b := abrirTest(t, nil)
	_, err := b.Importar(AlcancePersonal, "escaneado.pdf", pdfMinimo(""))
	if err == nil || err.Error() != "Ese PDF no tiene texto (parece escaneado)." {
		t.Fatalf("PDF sin texto: %v", err)
	}
	_, err = b.Importar(AlcancePersonal, "roto.pdf", []byte("%PDF-1.4 esto no es un pdf"))
	if err == nil || err.Error() != msgPdfIlegible {
		t.Fatalf("PDF inválido: %v", err)
	}
}

func TestImportarErrores(t *testing.T) {
	b := abrirTest(t, nil)
	if _, err := b.Importar(AlcancePersonal, "a.exe", []byte("hola")); err == nil || !strings.HasPrefix(err.Error(), "Formato no soportado") {
		t.Fatalf("formato: %v", err)
	}
	if _, err := b.Importar(AlcancePersonal, "vacio.txt", nil); err == nil {
		t.Fatal("archivo vacío debe ser error")
	}
	grande := make([]byte, MaxBytes+1)
	for i := range grande {
		grande[i] = 'a'
	}
	if _, err := b.Importar(AlcancePersonal, "grande.txt", grande); err == nil || err.Error() != "El archivo pesa más de 10 MB." {
		t.Fatalf("tamaño: %v", err)
	}
	if _, err := b.Importar("no-existe", "a.txt", []byte("hola")); err == nil {
		t.Fatal("importar en una base inexistente debe ser error")
	}
	if _, err := b.Importar(AlcancePersonal, "espacios.txt", []byte("   \n\n  ")); err == nil {
		t.Fatal("un archivo sin texto debe ser error")
	}
}
