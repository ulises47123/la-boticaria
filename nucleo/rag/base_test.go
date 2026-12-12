package rag

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestAbrirEsPerezosoYNoCreaLaBase(t *testing.T) {
	carpeta := filepath.Join(t.TempDir(), "rag")
	b, err := Abrir(carpeta, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = b.Config()
	if _, err := os.Stat(filepath.Join(carpeta, "rag.db")); !os.IsNotExist(err) {
		t.Fatalf("Abrir y Config no deben abrir ni crear rag.db (err %v)", err)
	}
	if c := b.Config(); c.Activo || c.TopK != 4 || len(c.Bases) != 1 || c.Bases[0].ID != BasePersonal {
		t.Fatalf("configuración por defecto: %+v", c)
	}
}

func TestAjustarValidaYPersiste(t *testing.T) {
	carpeta := filepath.Join(t.TempDir(), "rag")
	b, _ := Abrir(carpeta, nil)
	if err := b.Ajustar(Config{Activo: true, TopK: 21}); err == nil {
		t.Fatal("TopK 21 debe ser inválido")
	}
	if err := b.Ajustar(Config{Activo: true, TopK: 3, ClaveEmbeddings: "nvidia"}); err != nil {
		t.Fatal(err)
	}
	b2, err := Abrir(carpeta, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := b2.Config()
	if !c.Activo || c.TopK != 3 || c.ModeloEmbeddings != modeloEmbeddingsNvidia {
		t.Fatalf("la configuración no se guardó bien: %+v", c)
	}
}

func TestAbrirConRagJsonRotoNoEscribeNada(t *testing.T) {
	carpeta := t.TempDir()
	if err := os.WriteFile(filepath.Join(carpeta, "rag.json"), []byte("{no es json"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := Abrir(carpeta, nil)
	if err == nil {
		t.Fatal("rag.json roto debe devolver error")
	}
	if c := b.Config(); c.Activo {
		t.Fatal("con rag.json roto el RAG queda apagado")
	}
	if err := b.Ajustar(Config{Activo: true}); err == nil {
		t.Fatal("con rag.json roto no se debe escribir la configuración")
	}
	datos, _ := os.ReadFile(filepath.Join(carpeta, "rag.json"))
	if string(datos) != "{no es json" {
		t.Fatalf("rag.json roto fue modificado: %q", datos)
	}
}

func TestAgregarNotaAcumulaEnLaFuenteDeLaBase(t *testing.T) {
	b := abrirTest(t, nil)
	f1, err := b.AgregarNota("", "Mi cumple es el 20 de agosto.")
	if err != nil {
		t.Fatal(err)
	}
	f2, err := b.AgregarNota("", "La clave del wifi es casa123.")
	if err != nil {
		t.Fatal(err)
	}
	if f1.ID != f2.ID {
		t.Fatalf("las notas deben acumularse en la misma fuente: %s y %s", f1.ID, f2.ID)
	}
	fs := b.Fuentes("")
	if len(fs) != 1 || fs[0].Fragmentos != 2 || fs[0].Nombre != NombreNotas || fs[0].Base != BasePersonal {
		t.Fatalf("fuentes: %+v", fs)
	}
	if _, err := b.AgregarNota("", "   "); err == nil {
		t.Fatal("una nota vacía debe ser error")
	}
	if _, err := b.AgregarNota("", strings.Repeat("a ", 6000)); err == nil {
		t.Fatal("una nota de más de 5000 caracteres debe ser error")
	}
}

func TestBorrarFuenteReindexa(t *testing.T) {
	b := abrirTest(t, nil)
	rellenos(t, b, "", 5)
	f, err := b.Importar("", "garantia.txt", []byte("La garantía cubre defectos de fábrica por doce meses."))
	if err != nil {
		t.Fatal(err)
	}
	h, _ := b.Buscar(context.Background(), "", "garantía defectos", ahoraFijo)
	if len(h) == 0 {
		t.Fatal("antes de borrar debe encontrarse")
	}
	if err := b.Borrar(f.ID); err != nil {
		t.Fatal(err)
	}
	h, _ = b.Buscar(context.Background(), "", "garantía defectos", ahoraFijo)
	if len(h) != 0 {
		t.Fatalf("después de borrar no debe encontrarse: %+v", h)
	}
	if err := b.Borrar(f.ID); err == nil {
		t.Fatal("borrar dos veces debe ser error")
	}
	if _, err := os.Stat(b.rutaTexto(mustID(f.ID))); !os.IsNotExist(err) {
		t.Fatal("el texto de la fuente borrada debe quitarse")
	}
}

func TestTopeDeFuentes(t *testing.T) {
	b := abrirTest(t, nil)
	for i := 0; i < MaxFuentes; i++ {
		if _, err := b.Importar("", "n"+strings.Repeat("x", i%3)+".txt", []byte("Texto número "+strings.Repeat("y", i%5))); err != nil {
			t.Fatalf("archivo %d: %v", i, err)
		}
	}
	_, err := b.Importar("", "extra.txt", []byte("Otro texto"))
	if err == nil || !strings.Contains(err.Error(), "200 fuentes") {
		t.Fatalf("la fuente 201 debe rechazarse: %v", err)
	}
}

func TestTopeDeFragmentos(t *testing.T) {
	b := abrirTest(t, nil)
	// Cada párrafo de 120 palabras es un fragmento: 20001 de ellos superan el tope sin tocar la base.
	parrafo := strings.TrimSpace(strings.Repeat("x ", 120))
	texto := strings.Repeat(parrafo+"\n\n", MaxFragmentos+1)
	_, err := b.Importar("", "enorme.txt", []byte(texto))
	if err == nil || !strings.Contains(err.Error(), "20.000 fragmentos") {
		t.Fatalf("el tope de fragmentos debe rechazar el archivo: %v", err)
	}
	if len(b.Fuentes("")) != 0 {
		t.Fatal("un archivo rechazado no debe quedar guardado")
	}
}

func TestBasesCrearRenombrarBorrar(t *testing.T) {
	b := abrirTest(t, nil)
	futbol, err := b.CrearBase("Fútbol")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.CrearBase("fútbol"); err == nil {
		t.Fatal("los nombres de base no se pueden repetir (sin distinguir mayúsculas)")
	}
	if err := b.RenombrarBase(futbol.ID, "Fútbol 2027"); err != nil {
		t.Fatal(err)
	}
	if err := b.RenombrarBase(BasePersonal, "Yo"); err != nil {
		t.Fatalf("la personal se puede renombrar: %v", err)
	}
	if err := b.BorrarBase(BasePersonal); err == nil {
		t.Fatal("la base personal no se puede borrar")
	}

	if _, err := b.AgregarNota(futbol.ID, "Partido el sábado a las 18."); err != nil {
		t.Fatal(err)
	}
	if err := b.AsignarBase("grupo@g.us", futbol.ID, "Equipo"); err != nil {
		t.Fatal(err)
	}
	if err := b.BorrarBase(futbol.ID); err != nil {
		t.Fatal(err)
	}
	if n := len(b.Fuentes(futbol.ID)); n != 0 {
		t.Fatalf("al borrar una base se borran sus fuentes, quedan %d", n)
	}
	if _, ok := b.Config().BasePorChat["grupo@g.us"]; ok {
		t.Fatal("al borrar una base se quitan las asignaciones a ella")
	}
	if err := b.BorrarBase(futbol.ID); err == nil {
		t.Fatal("borrar una base inexistente es error")
	}
}

func TestAsignarYBaseDeChat(t *testing.T) {
	b := abrirTest(t, nil)
	negocio, _ := b.CrearBase("Negocio")
	if base, ok := b.BaseDeChat("otro@s.whatsapp.net", false); ok || base != "" {
		t.Fatalf("un chat sin base no tiene base: %q %v", base, ok)
	}
	if base, ok := b.BaseDeChat("yo@s.whatsapp.net", true); !ok || base != BasePersonal {
		t.Fatalf("el chat propio usa personal por defecto: %q %v", base, ok)
	}
	if err := b.AsignarBase("grupo@g.us", negocio.ID, "Clientes"); err != nil {
		t.Fatal(err)
	}
	if base, ok := b.BaseDeChat("grupo@g.us", false); !ok || base != negocio.ID {
		t.Fatalf("el grupo debe usar Negocio: %q %v", base, ok)
	}
	if bc := b.Config().BasePorChat["grupo@g.us"]; bc.Nombre != "Clientes" || bc.Base != negocio.ID {
		t.Fatalf("asignación guardada: %+v", bc)
	}
	if err := b.AsignarBase("yo@s.whatsapp.net", "no-existe", ""); err == nil {
		t.Fatal("asignar una base que no existe es error")
	}
	if err := b.AsignarBase("grupo@g.us", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.BaseDeChat("grupo@g.us", false); ok {
		t.Fatal("con base vacía se quita la asignación")
	}
	if base, ok := b.BaseDeChat("yo@s.whatsapp.net", true); !ok || base != BasePersonal {
		t.Fatal("«Yo» sigue usando personal aunque no tenga asignación")
	}
}

func TestTopeDeBases(t *testing.T) {
	b := abrirTest(t, nil)
	for i := 1; i < MaxBases; i++ {
		if _, err := b.CrearBase("Base " + strings.Repeat("a", i)); err != nil {
			t.Fatalf("base %d: %v", i, err)
		}
	}
	if _, err := b.CrearBase("Una más"); err == nil {
		t.Fatal("la base 21 debe rechazarse")
	}
}

func TestConcurrenciaBuscarEImportar(t *testing.T) {
	b := abrirTest(t, nil)
	rellenos(t, b, "", 5)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				if _, err := b.Buscar(context.Background(), "", "jardín geranios", ahoraFijo); err != nil {
					t.Error(err)
				}
			}
		}()
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				if _, err := b.AgregarNota("", "Nota concurrente "+strings.Repeat("z", i+j)); err != nil {
					t.Error(err)
				}
			}
		}(i)
	}
	wg.Wait()
}
