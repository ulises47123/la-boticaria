package rag

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestAbrirSinArchivosEncendidoYSinBaseDeDatos(t *testing.T) {
	carpeta := filepath.Join(t.TempDir(), "rag")
	b, err := Abrir(carpeta, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c := b.Config(); !c.Activo {
		t.Fatalf("Mis notas tiene que venir encendido por defecto: %+v", c)
	}
	if _, err := os.Stat(filepath.Join(carpeta, "rag.db")); !os.IsNotExist(err) {
		t.Fatalf("Abrir sin rag.db no debe crear la base (err %v)", err)
	}
}

func TestAjustarPersisteElApagado(t *testing.T) {
	carpeta := filepath.Join(t.TempDir(), "rag")
	b, _ := Abrir(carpeta, nil)
	if err := b.Ajustar(Config{Activo: false}); err != nil {
		t.Fatal(err)
	}
	b2, err := Abrir(carpeta, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b2.Config().Activo {
		t.Fatal("el apagado guardado tiene que respetarse al reabrir")
	}
}

func TestEmbeddingsPonenElModeloPorDefecto(t *testing.T) {
	b := abrirTest(t, nil)
	if err := b.Ajustar(Config{Activo: true, ClaveEmbeddings: "nvidia-1"}); err != nil {
		t.Fatal(err)
	}
	if c := b.Config(); c.ModeloEmbeddings != modeloEmbeddingsNvidia {
		t.Fatalf("modelo por defecto: %q", c.ModeloEmbeddings)
	}
}

func TestRagJsonRotoNoSePisa(t *testing.T) {
	carpeta := filepath.Join(t.TempDir(), "rag")
	os.MkdirAll(carpeta, 0o755)
	ruta := filepath.Join(carpeta, "rag.json")
	os.WriteFile(ruta, []byte("{no es json"), 0o644)
	b, err := Abrir(carpeta, nil)
	if err == nil {
		t.Fatal("un rag.json roto tiene que avisar")
	}
	if err := b.Ajustar(Config{Activo: false}); err == nil {
		t.Fatal("con rag.json roto no se guarda nada")
	}
	if datos, _ := os.ReadFile(ruta); string(datos) != "{no es json" {
		t.Fatalf("rag.json se modificó: %q", datos)
	}
}

func TestBorrarFuenteLaQuita(t *testing.T) {
	b := abrirTest(t, nil)
	f, err := b.Importar(AlcancePersonal, "apuntes.txt", []byte("Las llaves del depósito están en el cajón azul."))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Borrar(f.ID); err != nil {
		t.Fatal(err)
	}
	if n := len(b.Fuentes()); n != 0 {
		t.Fatalf("quedaron %d fuentes tras borrar", n)
	}
	if err := b.Borrar(f.ID); err == nil {
		t.Fatal("borrar una fuente que no existe tiene que fallar")
	}
}

func TestCambiarTipoValidaYGuarda(t *testing.T) {
	b := abrirTest(t, nil)
	f, err := b.AgregarNota(AlcancePersonal, "El código del portón es 4471.")
	if err != nil {
		t.Fatal(err)
	}
	if err := b.CambiarTipo(f.ID, "secreto"); err == nil {
		t.Fatal("un tipo que no existe tiene que fallar")
	}
	if err := b.CambiarTipo(f.ID, AlcancePublica); err != nil {
		t.Fatal(err)
	}
	if got := b.Fuentes()[0].Tipo; got != AlcancePublica {
		t.Fatalf("tipo después de cambiar: %q", got)
	}
	if err := b.CambiarTipo("999", AlcancePersonal); err == nil {
		t.Fatal("cambiar una fuente que no existe tiene que fallar")
	}
}

func TestNotasPersonalesYPublicasVanEnFuentesSeparadas(t *testing.T) {
	b := abrirTest(t, nil)
	if _, err := b.AgregarNota(AlcancePersonal, "Pagar la luz el viernes."); err != nil {
		t.Fatal(err)
	}
	if _, err := b.AgregarNota(AlcancePublica, "Abrimos de 9 a 13."); err != nil {
		t.Fatal(err)
	}
	if _, err := b.AgregarNota(AlcancePersonal, "Llamar al plomero."); err != nil {
		t.Fatal(err)
	}
	fs := b.Fuentes()
	if len(fs) != 2 {
		t.Fatalf("se esperaban 2 fuentes de notas, hay %d: %+v", len(fs), fs)
	}
	if fs[0].Nombre != NombreNotas || fs[0].Tipo != AlcancePersonal || fs[0].Fragmentos != 2 {
		t.Fatalf("fuente personal: %+v", fs[0])
	}
	if fs[1].Nombre != NombreNotasPublicas || fs[1].Tipo != AlcancePublica {
		t.Fatalf("fuente pública: %+v", fs[1])
	}
}

func TestTopeDeFuentes(t *testing.T) {
	if testing.Short() {
		t.Skip("muchas escrituras")
	}
	b := abrirTest(t, nil)
	for i := 0; i < MaxFuentes; i++ {
		if _, err := b.Importar(AlcancePersonal, fmt.Sprintf("n%d.txt", i), []byte("texto")); err != nil {
			t.Fatalf("fuente %d: %v", i, err)
		}
	}
	if _, err := b.Importar(AlcancePersonal, "de más.txt", []byte("texto")); err == nil {
		t.Fatal("la fuente 201 tiene que rechazarse")
	}
}

// TestMigracionDeLaVersionConBases abre una rag.db y un rag.json como los de la versión con bases: las fuentes
// siguen, quedan como personales, conservan su formato y los textos se leen igual.
func TestMigracionDeLaVersionConBases(t *testing.T) {
	carpeta := filepath.Join(t.TempDir(), "rag")
	os.MkdirAll(filepath.Join(carpeta, "textos"), 0o755)
	os.WriteFile(filepath.Join(carpeta, "rag.json"), []byte(`{
  "activo": true, "top_k": 4,
  "bases": [{"id":"personal","nombre":"Personal"},{"id":"futbol","nombre":"Fútbol"}],
  "base_por_chat": {"grupo@g.us": {"base":"futbol","nombre":"Equipo"}}
}`), 0o644)
	os.WriteFile(filepath.Join(carpeta, "textos", "1.txt"), []byte("La garantía de la heladera es de 12 meses."), 0o644)
	os.WriteFile(filepath.Join(carpeta, "textos", "2.txt"), []byte("El partido es el sábado en la cancha."), 0o644)
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(carpeta, "rag.db")))
	if err != nil {
		t.Fatal(err)
	}
	viejo := `
CREATE TABLE fuentes(id INTEGER PRIMARY KEY AUTOINCREMENT, base_id TEXT NOT NULL, nombre TEXT NOT NULL, tipo TEXT NOT NULL, creado INTEGER NOT NULL, bytes INTEGER NOT NULL);
CREATE INDEX ix_fuentes_base ON fuentes(base_id);
CREATE TABLE fragmentos(id INTEGER PRIMARY KEY AUTOINCREMENT, fuente_id INTEGER NOT NULL, orden INTEGER NOT NULL, texto TEXT NOT NULL, fechas TEXT NOT NULL);
CREATE TABLE vectores(fragmento_id INTEGER NOT NULL, modelo TEXT NOT NULL, v BLOB NOT NULL, PRIMARY KEY(fragmento_id, modelo));
INSERT INTO fuentes(id, base_id, nombre, tipo, creado, bytes) VALUES (1, 'personal', 'garantia.txt', 'txt', 1700000000000, 40), (2, 'futbol', 'Notas de WhatsApp', 'nota', 1700000000000, 40);
INSERT INTO fragmentos(fuente_id, orden, texto, fechas) VALUES (1, 0, 'La garantía de la heladera es de 12 meses.', ''), (2, 0, 'El partido es el sábado en la cancha.', '');`
	if _, err := db.Exec(viejo); err != nil {
		t.Fatal(err)
	}
	db.Close()

	b, err := Abrir(carpeta, nil)
	if err != nil {
		t.Fatalf("Abrir con la versión vieja: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	fs := b.Fuentes()
	if len(fs) != 2 {
		t.Fatalf("la migración tiene que conservar las 2 fuentes: %+v", fs)
	}
	if fs[0].ID != "1" || fs[0].Tipo != AlcancePersonal || fs[0].Formato != "txt" || fs[0].Fragmentos != 1 {
		t.Fatalf("fuente migrada 1: %+v", fs[0])
	}
	if fs[1].Tipo != AlcancePersonal || fs[1].Formato != formatoNota {
		t.Fatalf("fuente migrada 2: %+v", fs[1])
	}
	hs, err := b.Contexto(t.Context(), true, "garantía de la heladera", ahoraFijo)
	if err != nil || len(hs) != 2 {
		t.Fatalf("Contexto tras migrar: %v, %+v", err, hs)
	}
	// Reabrir no vuelve a tocar nada.
	b.Cerrar()
	b2, err := Abrir(carpeta, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b2.Cerrar() })
	if n := len(b2.Fuentes()); n != 2 {
		t.Fatalf("al reabrir quedaron %d fuentes", n)
	}
}

func TestConcurrenciaContextoYAgregar(t *testing.T) {
	b := abrirTest(t, nil)
	llenar(t, b, AlcancePublica, 5)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			_, _ = b.AgregarNota(AlcancePublica, fmt.Sprintf("Nota concurrente %d sobre la tienda.", i))
		}(i)
		go func() {
			defer wg.Done()
			_, _ = b.Contexto(t.Context(), false, "tienda", time.Now())
		}()
	}
	wg.Wait()
}
