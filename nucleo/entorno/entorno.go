// Package entorno prepara el entorno de ejecución del núcleo dentro de la app Android.
//
// En Android los binarios de youtubedl-android (python, ffmpeg, quickjs y yt-dlp) vienen
// empaquetados como bibliotecas nativas (lib/arm64-v8a/lib*.so). Los árboles de python y
// ffmpeg (usr/lib, usr/bin...) viajan dentro de dos archivos ZIP disfrazados de .so
// (libpython.zip.so y libffmpeg.zip.so) que contienen enlaces simbólicos. Preparar los
// descomprime en la carpeta de datos de la app, recreando los enlaces, y devuelve las rutas
// y variables de entorno que necesitan yt-dlp y ffmpeg.
//
// La receta sigue a YoutubeDL.kt y FFmpeg.kt de youtubedl-android 0.18.1 (ver terceros/env.sh).
package entorno

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Nombres de los archivos dentro de la carpeta de bibliotecas nativas.
const (
	archivoPython    = "libpython.so"
	archivoYtDlp     = "libytdlp.so"
	archivoFFmpeg    = "libffmpeg.so"
	archivoQuickJS   = "libqjs.so"
	archivoGalleryDL = "libgallerydl.so" // zip con el paquete gallery_dl y sus dependencias (opcional)
	zipPython        = "libpython.zip.so"
	zipFFmpeg        = "libffmpeg.zip.so"
	archivoMarca     = ".marca"
	prefijoTemporal  = "extraccion-"
	subcarpetaPython = "python"
	subcarpetaFFmpeg = "ffmpeg"
	subcarpetaTmp    = "tmp"
)

// Entorno es lo que el núcleo necesita para lanzar yt-dlp y ffmpeg.
type Entorno struct {
	FFmpeg    string   // ejecutable de ffmpeg (libffmpeg.so)
	YtDlp     []string // comando base de yt-dlp: {libpython.so, libytdlp.so}
	GalleryDL []string // comando base de gallery-dl: {libpython.so, "-m", "gallery_dl"}; vacío si no está el paquete
	JSRuntime string   // valor para --js-runtimes: "quickjs:<nativas>/libqjs.so"
	Variables []string // variables "CLAVE=valor" para yt-dlp, ffmpeg y las conversiones
}

// Preparar descomprime los árboles de python y ffmpeg dentro de base y devuelve el entorno.
// nativas es la carpeta de bibliotecas nativas de la app (solo lectura, ejecutable).
// Si el ZIP no cambió desde la última vez (tamaño y fecha), no vuelve a descomprimir.
func Preparar(nativas, base string) (*Entorno, error) {
	if nativas == "" || base == "" {
		return nil, errors.New("faltan las carpetas de bibliotecas nativas o de base")
	}
	absNativas, err := filepath.Abs(nativas)
	if err != nil {
		return nil, err
	}
	absBase, err := filepath.Abs(base)
	if err != nil {
		return nil, err
	}
	for _, f := range []string{archivoPython, archivoYtDlp, archivoFFmpeg, archivoQuickJS, zipPython, zipFFmpeg} {
		if _, err := os.Stat(filepath.Join(absNativas, f)); err != nil {
			return nil, fmt.Errorf("falta %s en las bibliotecas nativas: %w", f, err)
		}
	}
	if err := os.MkdirAll(absBase, 0o755); err != nil {
		return nil, fmt.Errorf("no se pudo crear la carpeta base: %w", err)
	}
	// Restos de extracciones cortadas (carpetas temporales que nunca se renombraron).
	limpiarTemporales(absBase)

	pythonDir := filepath.Join(absBase, subcarpetaPython)
	ffmpegDir := filepath.Join(absBase, subcarpetaFFmpeg)
	tmpDir := filepath.Join(absBase, subcarpetaTmp)
	if err := asegurarArbol(filepath.Join(absNativas, zipPython), pythonDir); err != nil {
		return nil, fmt.Errorf("python: %w", err)
	}
	if err := asegurarArbol(filepath.Join(absNativas, zipFFmpeg), ffmpegDir); err != nil {
		return nil, fmt.Errorf("ffmpeg: %w", err)
	}
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return nil, fmt.Errorf("no se pudo crear la carpeta temporal: %w", err)
	}

	pythonUsr := filepath.Join(pythonDir, "usr")
	ffmpegUsr := filepath.Join(ffmpegDir, "usr")
	path := os.Getenv("PATH")
	if path != "" {
		path += ":"
	}
	python := filepath.Join(absNativas, archivoPython)
	e := &Entorno{
		FFmpeg:    filepath.Join(absNativas, archivoFFmpeg),
		YtDlp:     []string{python, filepath.Join(absNativas, archivoYtDlp)},
		JSRuntime: "quickjs:" + filepath.Join(absNativas, archivoQuickJS),
		Variables: []string{
			"LD_LIBRARY_PATH=" + filepath.Join(pythonUsr, "lib") + ":" + filepath.Join(ffmpegUsr, "lib"),
			"SSL_CERT_FILE=" + filepath.Join(pythonUsr, "etc", "tls", "cert.pem"),
			"PYTHONHOME=" + pythonUsr,
			"HOME=" + pythonUsr,
			"TMPDIR=" + tmpDir,
			"PATH=" + path + absNativas,
		},
	}
	// gallery-dl: el paquete va como un ZIP con nombre .so (Python importa desde un zip aunque no termine en .zip,
	// igual que con PYTHONPATH en el escritorio). Sin el archivo, la descarga de TikTok usa solo yt-dlp.
	if gallery := filepath.Join(absNativas, archivoGalleryDL); existe(gallery) {
		e.GalleryDL = []string{python, "-m", "gallery_dl"}
		e.Variables = append(e.Variables, "PYTHONPATH="+gallery)
	}
	return e, nil
}

// existe dice si la ruta es un archivo que se puede leer.
func existe(ruta string) bool {
	info, err := os.Stat(ruta)
	return err == nil && !info.IsDir()
}

// asegurarArbol descomprime zipPath en dest si hace falta (marca distinta o inexistente).
func asegurarArbol(zipPath, dest string) error {
	info, err := os.Stat(zipPath)
	if err != nil {
		return err
	}
	marca := fmt.Sprintf("%d:%d", info.Size(), info.ModTime().UnixNano())
	if leido, err := os.ReadFile(filepath.Join(dest, archivoMarca)); err == nil && string(leido) == marca {
		return nil
	}
	return reemplazarArbol(zipPath, dest, marca)
}

// reemplazarArbol extrae el ZIP en una carpeta temporal junto a dest y, al terminar, la
// renombra a dest. Así un corte a la mitad nunca deja dest a medio extraer: la marca no
// existe y la próxima vez se vuelve a extraer.
func reemplazarArbol(zipPath, dest, marca string) error {
	padre := filepath.Dir(dest)
	tmp, err := os.MkdirTemp(padre, prefijoTemporal+filepath.Base(dest)+"-")
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(tmp)
		}
	}()
	if err := extraerZip(zipPath, tmp); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, archivoMarca), []byte(marca), 0o644); err != nil {
		return err
	}
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	ok = true
	return nil
}

// limpiarTemporales borra las carpetas de extracciones que no llegaron a renombrarse.
func limpiarTemporales(base string) {
	entradas, err := os.ReadDir(base)
	if err != nil {
		return
	}
	for _, e := range entradas {
		if e.IsDir() && strings.HasPrefix(e.Name(), prefijoTemporal) {
			_ = os.RemoveAll(filepath.Join(base, e.Name()))
		}
	}
}

// extraerZip descomprime un ZIP en dest. Crea enlaces simbólicos reales para las entradas
// con modo symlink (el contenido de la entrada es el destino), conserva el bit de ejecución
// y rechaza cualquier ruta que salga de dest (zip slip).
func extraerZip(zipPath, dest string) error {
	lector, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("abrir %s: %w", filepath.Base(zipPath), err)
	}
	defer lector.Close()

	raiz, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(raiz, 0o755); err != nil {
		return err
	}
	for _, f := range lector.File {
		destino, err := rutaSegura(raiz, f.Name)
		if err != nil {
			return err
		}
		modo := f.Mode()
		switch {
		case modo.IsDir():
			if err := os.MkdirAll(destino, 0o755); err != nil {
				return err
			}
		case modo&fs.ModeSymlink != 0:
			if err := crearEnlace(f, raiz, destino); err != nil {
				return err
			}
		case modo.IsRegular():
			if err := escribirArchivo(f, destino); err != nil {
				return err
			}
		default:
			// dispositivos, tuberías y similares no se extraen
		}
	}
	return nil
}

// rutaSegura resuelve el nombre de una entrada dentro de raiz y rechaza las que escapan.
func rutaSegura(raiz, nombre string) (string, error) {
	if nombre == "" {
		return "", errors.New("entrada sin nombre en el ZIP")
	}
	local := filepath.FromSlash(strings.TrimSuffix(nombre, "/"))
	if !filepath.IsLocal(local) {
		return "", fmt.Errorf("entrada fuera de la carpeta (zip slip): %q", nombre)
	}
	destino := filepath.Join(raiz, local)
	if !dentroDe(raiz, destino) {
		return "", fmt.Errorf("entrada fuera de la carpeta (zip slip): %q", nombre)
	}
	return destino, nil
}

// dentroDe dice si ruta está dentro de raiz (o es la misma raíz).
func dentroDe(raiz, ruta string) bool {
	rel, err := filepath.Rel(raiz, ruta)
	if err != nil {
		return false
	}
	return rel == "." || filepath.IsLocal(rel)
}

// crearEnlace crea un enlace simbólico. El destino del enlace es el contenido de la entrada
// y debe ser relativo y quedarse dentro de raiz.
func crearEnlace(f *zip.File, raiz, destino string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	objetivo, err := io.ReadAll(io.LimitReader(rc, 4096))
	rc.Close()
	if err != nil {
		return err
	}
	apunta := string(objetivo)
	if apunta == "" || filepath.IsAbs(apunta) || strings.HasPrefix(apunta, "/") || filepath.VolumeName(apunta) != "" {
		return fmt.Errorf("enlace %q con destino no relativo: %q", f.Name, apunta)
	}
	resuelto := filepath.Join(filepath.Dir(destino), filepath.FromSlash(apunta))
	if !dentroDe(raiz, resuelto) {
		return fmt.Errorf("enlace %q fuera de la carpeta (zip slip): %q", f.Name, apunta)
	}
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return err
	}
	_ = os.Remove(destino)
	return os.Symlink(filepath.FromSlash(apunta), destino)
}

// escribirArchivo copia una entrada normal. Conserva el bit de ejecución (propietario).
func escribirArchivo(f *zip.File, destino string) error {
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	perm := fs.FileMode(0o644)
	if f.Mode()&0o111 != 0 {
		perm = 0o755
	}
	salida, err := os.OpenFile(destino, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(salida, rc); err != nil {
		salida.Close()
		return err
	}
	if err := salida.Close(); err != nil {
		return err
	}
	// Si el archivo ya existía, OpenFile no cambia el modo: se fija explícitamente.
	return os.Chmod(destino, perm)
}
