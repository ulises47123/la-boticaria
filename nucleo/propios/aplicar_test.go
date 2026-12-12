package propios

import (
	"archive/zip"
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// extraerZipPrueba descomprime un zip en una carpeta (sin validar: el zip sale de Exportar).
func extraerZipPrueba(t *testing.T, datos []byte, destino string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range zr.File {
		ruta := filepath.Join(destino, filepath.FromSlash(e.Name))
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			t.Fatal(err)
		}
		rc, err := e.Open()
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(ruta)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(f, rc); err != nil {
			t.Fatal(err)
		}
		f.Close()
		rc.Close()
	}
}

// estadoBiblioteca resume comandos y archivos para comparar antes y después de aplicar.
func estadoBiblioteca(a *Almacen) (int, int) {
	return len(a.Comandos()), len(a.Archivos(""))
}

func TestAplicarYDeshacerDejaLaBibliotecaComoEstaba(t *testing.T) {
	imagen := func() []byte {
		img := image.NewRGBA(image.Rect(0, 0, 8, 8))
		img.Set(1, 1, color.RGBA{255, 0, 0, 255})
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}()

	origen, err := Abrir(filepath.Join(t.TempDir(), "propios"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := origen.Agregar(context.Background(), TipoImagen, "foto.png", bytes.NewReader(imagen)); err != nil {
		t.Fatal(err)
	}
	var zipBuf bytes.Buffer
	if err := origen.Exportar(&zipBuf); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(t.TempDir(), "stage")
	extraerZipPrueba(t, zipBuf.Bytes(), stage)

	destino, err := Abrir(filepath.Join(t.TempDir(), "propios"), nil)
	if err != nil {
		t.Fatal(err)
	}
	cmdsAntes, archAntes := estadoBiblioteca(destino)
	im, err := Preparar(stage)
	if err != nil {
		t.Fatal(err)
	}
	if im.Archivos != 1 {
		t.Fatalf("archivos preparados = %d; quería 1", im.Archivos)
	}
	deshacer, err := destino.Aplicar(im)
	if err != nil {
		t.Fatal(err)
	}
	if _, arch := estadoBiblioteca(destino); arch != 1 {
		t.Fatalf("después de aplicar hay %d archivos; quería 1", arch)
	}
	if err := deshacer(); err != nil {
		t.Fatal(err)
	}
	if cmds, arch := estadoBiblioteca(destino); cmds != cmdsAntes || arch != archAntes {
		t.Errorf("después de deshacer hay %d comandos y %d archivos; quería %d y %d", cmds, arch, cmdsAntes, archAntes)
	}
	im.Descartar()
	if restos, _ := filepath.Glob(filepath.Join(destino.carpeta, "previo-*")); len(restos) != 0 {
		t.Errorf("quedó la copia de lo anterior: %v", restos)
	}
}
