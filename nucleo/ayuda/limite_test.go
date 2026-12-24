package ayuda

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLimiteViejoPasaADosMilUnaSolaVez(t *testing.T) {
	for _, c := range []struct {
		archivo string
		quiero  int
	}{
		{`{"limite_caracteres": 1000}`, 2000}, // el valor de fábrica viejo
		{`{"limite_caracteres": 1500}`, 1500},
		{`{"limite_caracteres": 300}`, 300},
		{`{}`, 2000},
		{`{"limite_caracteres": 1000, "version_config": 2}`, 1000}, // elegido después
	} {
		dir := t.TempDir()
		ruta := filepath.Join(dir, "ayuda.json")
		os.WriteFile(ruta, []byte(c.archivo), 0o644)
		a, err := Abrir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Config().LimiteCaracteres; got != c.quiero {
			t.Errorf("%s: %d, quería %d", c.archivo, got, c.quiero)
		}
		// al reabrir no cambia
		if b, err := Abrir(dir); err != nil || b.Config().LimiteCaracteres != c.quiero {
			t.Errorf("%s reabierto: %v", c.archivo, err)
		}
		// el respaldo pasa por Decodificar
		if d, err := Decodificar([]byte(c.archivo)); err != nil || d.LimiteCaracteres != c.quiero {
			t.Errorf("%s importado: %d %v", c.archivo, d.LimiteCaracteres, err)
		}
		// quien elige 1000 a mano lo conserva
		cfg := a.Config()
		cfg.LimiteCaracteres, cfg.Version = 1000, 0
		if err := a.Guardar(cfg); err != nil {
			t.Fatal(err)
		}
		if b, err := Abrir(dir); err != nil || b.Config().LimiteCaracteres != 1000 {
			t.Errorf("%s: el 1000 elegido no se conservó", c.archivo)
		}
	}
}
