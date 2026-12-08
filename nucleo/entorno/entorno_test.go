package entorno

import (
	"archive/zip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// zipDePrueba arma un ZIP con: un archivo normal, un ejecutable, un enlace simbólico y
// (si malicioso es true) una entrada que intenta salir de la carpeta.
func zipDePrueba(t *testing.T, ruta string, malicioso bool) {
	t.Helper()
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := zip.NewWriter(f)

	escribir := func(nombre string, modo os.FileMode, contenido string) {
		h := &zip.FileHeader{Name: nombre, Method: zip.Deflate}
		h.SetMode(modo)
		dst, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dst.Write([]byte(contenido)); err != nil {
			t.Fatal(err)
		}
	}
	escribir("usr/", os.ModeDir|0o755, "")
	escribir("usr/lib/", os.ModeDir|0o755, "")
	escribir("usr/lib/normal.txt", 0o644, "hola")
	escribir("usr/bin/ejecutable", 0o755, "#!/bin/sh\necho hi\n")
	escribir("usr/lib/enlace.so", os.ModeSymlink|0o777, "normal.txt")
	if malicioso {
		escribir("../fuera.txt", 0o644, "no debía existir")
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestExtraerZipBasico(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "paquete.zip")
	zipDePrueba(t, zipPath, false)
	dest := filepath.Join(tmp, "destino")

	if err := extraerZip(zipPath, dest); err != nil {
		t.Fatalf("extraerZip: %v", err)
	}
	datos, err := os.ReadFile(filepath.Join(dest, "usr", "lib", "normal.txt"))
	if err != nil || string(datos) != "hola" {
		t.Fatalf("archivo normal: %q, %v", datos, err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dest, "usr", "bin", "ejecutable"))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&0o100 == 0 {
			t.Errorf("el ejecutable perdió el bit de ejecución: %v", info.Mode())
		}
	}
	enlace := filepath.Join(dest, "usr", "lib", "enlace.so")
	destino, err := os.Readlink(enlace)
	if err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("os.Symlink no disponible en esta cuenta de Windows (privilegios): %v", err)
		}
		t.Fatalf("enlace: %v", err)
	}
	if destino != "normal.txt" {
		t.Errorf("destino del enlace = %q; quiero normal.txt", destino)
	}
	if datos, err := os.ReadFile(enlace); err != nil || string(datos) != "hola" {
		t.Errorf("leer por el enlace: %q, %v", datos, err)
	}
}

func TestZipSlipRechazado(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "malo.zip")
	zipDePrueba(t, zipPath, true)
	dest := filepath.Join(tmp, "destino")

	err := extraerZip(zipPath, dest)
	if err == nil || !strings.Contains(err.Error(), "zip slip") {
		t.Fatalf("extraerZip sin error de zip slip: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "fuera.txt")); !os.IsNotExist(err) {
		t.Errorf("el archivo malicioso se escribió fuera de la carpeta: %v", err)
	}
}

func TestEnlaceQueEscapaRechazado(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "enlace-malo.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	h := &zip.FileHeader{Name: "usr/x", Method: zip.Deflate}
	h.SetMode(os.ModeSymlink | 0o777)
	dst, _ := w.CreateHeader(h)
	dst.Write([]byte("../../../etc/passwd"))
	w.Close()
	f.Close()

	if err := extraerZip(zipPath, filepath.Join(tmp, "destino")); err == nil {
		t.Fatal("se aceptó un enlace que sale de la carpeta")
	}
}

func TestMarcaEvitaReextraer(t *testing.T) {
	tmp := t.TempDir()
	nativas := filepath.Join(tmp, "nativas")
	base := filepath.Join(tmp, "base")
	armarNativas(t, nativas)
	saltarSinEnlaces(t)

	if _, err := Preparar(nativas, base); err != nil {
		t.Fatalf("primera preparación: %v", err)
	}
	centinela := filepath.Join(base, "python", "usr", "centinela.txt")
	if err := os.WriteFile(centinela, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Preparar(nativas, base); err != nil {
		t.Fatalf("segunda preparación: %v", err)
	}
	if _, err := os.Stat(centinela); err != nil {
		t.Errorf("la segunda preparación volvió a extraer (el centinela desapareció): %v", err)
	}

	// Si cambia el ZIP (tamaño), sí se vuelve a extraer.
	zipPath := filepath.Join(nativas, zipPython)
	zipDePrueba(t, zipPath, false)
	if _, err := Preparar(nativas, base); err != nil {
		t.Fatalf("tercera preparación: %v", err)
	}
	if _, err := os.Stat(centinela); !os.IsNotExist(err) {
		t.Errorf("con un ZIP distinto debía volver a extraer; el centinela sigue ahí: %v", err)
	}
}

func TestPrepararDevuelveRutas(t *testing.T) {
	tmp := t.TempDir()
	nativas := filepath.Join(tmp, "nativas")
	base := filepath.Join(tmp, "base")
	armarNativas(t, nativas)
	saltarSinEnlaces(t)

	e, err := Preparar(nativas, base)
	if err != nil {
		t.Fatal(err)
	}
	if e.FFmpeg != filepath.Join(nativas, "libffmpeg.so") {
		t.Errorf("FFmpeg = %q", e.FFmpeg)
	}
	if len(e.YtDlp) != 2 || e.YtDlp[0] != filepath.Join(nativas, "libpython.so") || e.YtDlp[1] != filepath.Join(nativas, "libytdlp.so") {
		t.Errorf("YtDlp = %v", e.YtDlp)
	}
	if e.JSRuntime != "quickjs:"+filepath.Join(nativas, "libqjs.so") {
		t.Errorf("JSRuntime = %q", e.JSRuntime)
	}
	if len(e.GalleryDL) != 0 {
		t.Errorf("sin libgallerydl.so no debe haber GalleryDL: %v", e.GalleryDL)
	}
	buscar := func(clave string) string {
		for _, v := range e.Variables {
			if strings.HasPrefix(v, clave+"=") {
				return strings.TrimPrefix(v, clave+"=")
			}
		}
		return "(falta)"
	}
	pyUsr := filepath.Join(base, "python", "usr")
	if buscar("PYTHONHOME") != pyUsr || buscar("HOME") != pyUsr {
		t.Errorf("PYTHONHOME/HOME = %q/%q", buscar("PYTHONHOME"), buscar("HOME"))
	}
	if buscar("SSL_CERT_FILE") != filepath.Join(pyUsr, "etc", "tls", "cert.pem") {
		t.Errorf("SSL_CERT_FILE = %q", buscar("SSL_CERT_FILE"))
	}
	if !strings.Contains(buscar("LD_LIBRARY_PATH"), filepath.Join(base, "ffmpeg", "usr", "lib")) {
		t.Errorf("LD_LIBRARY_PATH = %q", buscar("LD_LIBRARY_PATH"))
	}
	if buscar("TMPDIR") == "(falta)" {
		t.Error("falta TMPDIR")
	}
	if !strings.HasSuffix(buscar("PATH"), nativas) {
		t.Errorf("PATH no termina en la carpeta de nativas: %q", buscar("PATH"))
	}
}

// TestPrepararConGalleryDL: con libgallerydl.so en las nativas, GalleryDL usa el Python embebido con -m
// gallery_dl y PYTHONPATH apunta al archivo (un zip con nombre .so).
func TestPrepararConGalleryDL(t *testing.T) {
	tmp := t.TempDir()
	nativas := filepath.Join(tmp, "nativas")
	base := filepath.Join(tmp, "base")
	armarNativas(t, nativas)
	saltarSinEnlaces(t)
	gallery := filepath.Join(nativas, "libgallerydl.so")
	zipDePrueba(t, gallery, false)

	e, err := Preparar(nativas, base)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(nativas, "libpython.so"), "-m", "gallery_dl"}
	if strings.Join(e.GalleryDL, "|") != strings.Join(want, "|") {
		t.Errorf("GalleryDL = %v; quiero %v", e.GalleryDL, want)
	}
	encontrada := false
	for _, v := range e.Variables {
		if v == "PYTHONPATH="+gallery {
			encontrada = true
		}
	}
	if !encontrada {
		t.Errorf("falta PYTHONPATH=%s en Variables", gallery)
	}
	// yt-dlp no cambia con el paquete de gallery-dl
	if len(e.YtDlp) != 2 || e.YtDlp[0] != filepath.Join(nativas, "libpython.so") {
		t.Errorf("YtDlp = %v", e.YtDlp)
	}
}

func TestPrepararFaltaBiblioteca(t *testing.T) {
	tmp := t.TempDir()
	nativas := filepath.Join(tmp, "nativas")
	armarNativas(t, nativas)
	if err := os.Remove(filepath.Join(nativas, "libqjs.so")); err != nil {
		t.Fatal(err)
	}
	if _, err := Preparar(nativas, filepath.Join(tmp, "base")); err == nil {
		t.Fatal("Preparar no avisó de una biblioteca que falta")
	}
}

// armarNativas crea una carpeta de bibliotecas nativas con archivos de mentira y dos ZIP de prueba.
func armarNativas(t *testing.T, nativas string) {
	t.Helper()
	if err := os.MkdirAll(nativas, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"libpython.so", "libytdlp.so", "libffmpeg.so", "libqjs.so"} {
		if err := os.WriteFile(filepath.Join(nativas, f), []byte("ejecutable"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	zipDePrueba(t, filepath.Join(nativas, "libpython.zip.so"), false)
	zipDePrueba(t, filepath.Join(nativas, "libffmpeg.zip.so"), false)
}

// saltarSinEnlaces salta la prueba si el sistema no deja crear enlaces simbólicos
// (en Windows requiere privilegios o el modo de desarrollador).
func saltarSinEnlaces(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.Symlink("destino", filepath.Join(dir, "enlace")); err != nil {
		t.Skipf("os.Symlink no disponible aquí (sin privilegios): %v", err)
	}
}
