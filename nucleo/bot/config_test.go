package bot

import (
	"os"
	"path/filepath"
	"testing"
)

// Un config.json del formato viejo (sin reacciones, administradores ni pausado) carga con valores por defecto.
func TestConfigViejaCargaConDefectos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(ruta, []byte(`{"permitidos":["5491100000001@s.whatsapp.net"],"paquete_nombre":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := CargarConfigPorDefecto(ruta, Config{Responder: ResponderSoloYo})
	if err != nil {
		t.Fatal(err)
	}
	if c.Responder != ResponderLista {
		t.Errorf("responder = %q; quiero lista por la migración", c.Responder)
	}
	if !c.Reacciones.Activas || c.Reacciones.Espera != "⏳" || c.Reacciones.Listo != "✅" {
		t.Errorf("reacciones = %+v; quiero las de por defecto", c.Reacciones)
	}
	if c.Pausado || len(c.Administradores) != 0 {
		t.Errorf("pausado/administradores = %v/%q; quiero apagado y sin administradores", c.Pausado, c.Administradores)
	}
}

// Un archivo que trae reacciones parciales: lo que falta queda por defecto; activas false se respeta.
func TestConfigReaccionesParciales(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(ruta, []byte(`{"responder":"todos","reacciones":{"activas":false,"espera":"⌛"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := CargarConfigPorDefecto(ruta, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Reacciones.Activas || c.Reacciones.Espera != "⌛" || c.Reacciones.Enviando != "📤" {
		t.Errorf("reacciones = %+v", c.Reacciones)
	}
}

// Sin archivo, el valor por defecto que se pasa (main) se usa tal cual.
func TestConfigSinArchivoUsaPorDefecto(t *testing.T) {
	c, err := CargarConfigPorDefecto(filepath.Join(t.TempDir(), "no.json"), Config{Responder: ResponderTodos, Reacciones: ReaccionesPorDefecto()})
	if err != nil {
		t.Fatal(err)
	}
	if !c.Reacciones.Activas || c.Responder != ResponderTodos {
		t.Errorf("config = %+v", c)
	}
}

// Los administradores y los prefijos de un archivo se validan al cargar: un prefijo malo vuelve a los por defecto.
func TestConfigInvalidaSeCorrige(t *testing.T) {
	cfg := Config{Responder: ResponderTodos, Prefijos: []string{"abc"}, Administradores: []string{"x"}}
	n, err := normalizarConfig(cfg)
	if err == nil {
		t.Fatal("debía avisar del error")
	}
	if len(n.Prefijos) != 3 || len(n.Administradores) != 0 {
		t.Fatalf("normalizado = %+v", n)
	}
}
