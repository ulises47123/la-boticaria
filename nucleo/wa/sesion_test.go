package wa

import (
	"context"
	"errors"
	"os"
	"testing"

	"go.mau.fi/whatsmeow/proto/waAdv"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

// TestMain manda cualquier conexión a un puerto cerrado de la propia máquina: la prueba no sale a la red.
func TestMain(m *testing.M) {
	for _, v := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		os.Setenv(v, "http://127.0.0.1:1")
	}
	os.Unsetenv("NO_PROXY")
	os.Unsetenv("no_proxy")
	os.Exit(m.Run())
}

// vincularDePrueba guarda una cuenta inventada, como queda la base después de vincular.
func vincularDePrueba(t *testing.T, c *Cliente) {
	t.Helper()
	id := types.NewJID("5490000000000", types.DefaultUserServer)
	d := c.wm().Store
	d.ID = &id
	d.Account = &waAdv.ADVSignedDeviceIdentity{
		Details:             []byte{1},
		AccountSignature:    make([]byte, 64),
		AccountSignatureKey: make([]byte, 32),
		DeviceSignature:     make([]byte, 64),
	}
	if err := d.Save(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// Después de desvincular (Logout termina en Store.Delete) se tiene que poder vincular y conectar otra
// vez sin reiniciar el núcleo.
func TestVolverAVincularTrasDesvincular(t *testing.T) {
	intentos := map[string]func(*Cliente) error{
		"qr":       func(c *Cliente) error { return c.VincularConQR() },
		"codigo":   func(c *Cliente) error { _, err := c.VincularConCodigo("5490000000000"); return err },
		"conectar": func(c *Cliente) error { return c.Conectar() },
	}
	for nombre, intentar := range intentos {
		t.Run(nombre, func(t *testing.T) {
			ctx := context.Background()
			carpeta := t.TempDir()
			c, err := Abrir(ctx, carpeta)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { c.Cerrar() }()
			vincularDePrueba(t, c)
			if err := c.wm().Store.Delete(ctx); err != nil {
				t.Fatal(err)
			}

			if err := intentar(c); errors.Is(err, store.ErrDeviceDeleted) {
				t.Fatalf("sigue usando el dispositivo borrado: %v", err)
			} else {
				t.Log("sin red:", err)
			}
			if c.Vinculada() {
				t.Fatal("no debería quedar ninguna cuenta")
			}

			// Una cuenta nueva se guarda y se recupera al reiniciar.
			c.Desconectar()
			vincularDePrueba(t, c)
			c.Cerrar()
			c, err = Abrir(ctx, carpeta)
			if err != nil {
				t.Fatal(err)
			}
			if !c.Vinculada() {
				t.Fatal("la cuenta nueva no quedó guardada")
			}
		})
	}
}
