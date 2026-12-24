package descargas

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestAyudaYtdlp no es una prueba: es un yt-dlp falso. Los demás tests lo lanzan como subproceso
// (os.Args[0] con -test.run) y DESCARGAS_AYUDA elige qué imprime.
func TestAyudaYtdlp(t *testing.T) {
	modoAyuda := os.Getenv("DESCARGAS_AYUDA")
	if modoAyuda == "" {
		t.Skip("solo se usa como yt-dlp falso")
	}
	switch modoAyuda {
	case "progreso":
		fmt.Println("[download] Destination: /tmp/x.m4a")
		fmt.Println("PROG  10.0%|10.00MiB|1.00MiB/s|00:05")
		fmt.Println("PROG  20.0%|10.00MiB|1.00MiB/s|00:04") // dentro del segundo: no se avisa
		fmt.Println("[ExtractAudio] Destination: /tmp/x.mp3")
		fmt.Println("FIN Titulo de prueba\tCanal\t19\thttps://i.ytimg.com/x.jpg\t/tmp/x.m4a")
		os.Exit(0)
	case "error":
		fmt.Fprintln(os.Stderr, "ERROR: boom de prueba")
		os.Exit(1)
	case "bloqueo":
		fmt.Fprintln(os.Stderr, "ERROR: [TikTok] 7714494734051446049: Unable to download webpage: HTTP Error 403: Forbidden (caused by <HTTPError 403: Forbidden>)")
		os.Exit(1)
	case "borrado":
		fmt.Fprintln(os.Stderr, "ERROR: [TikTok] 1: Video not available, status code 10204")
		os.Exit(1)
	case "solo-con-cookies": // anda solo con --cookies; el video sale de DESCARGAS_VIDEO
		if !slices.Contains(os.Args, "--cookies") {
			fmt.Fprintln(os.Stderr, "ERROR: [TikTok] 1: This post requires login")
			os.Exit(1)
		}
		fallthrough
	case "archivo":
		fmt.Println("FIN Prueba\t1\tNA\t" + os.Getenv("DESCARGAS_VIDEO"))
		os.Exit(0)
	case "varios": // una publicación con tres videos: el tercero no se puede bajar
		for range 2 {
			fmt.Println("FIN Prueba\t1\tNA\t" + os.Getenv("DESCARGAS_VIDEO"))
			fmt.Println("TOTAL 3")
		}
		fmt.Fprintln(os.Stderr, "ERROR: [twitter] 3: no se pudo")
		os.Exit(1)
	case "dormir":
		fmt.Println("PROG   1.0%|10.00MiB|1.00MiB/s|00:50")
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
}

// descargadorFalso apunta yt-dlp al propio binario de prueba, en el modo pedido.
func descargadorFalso(t *testing.T, modo string) *Descargador {
	t.Helper()
	return &Descargador{
		YtDlp:   []string{os.Args[0], "-test.run=^TestAyudaYtdlp$", "--"},
		FFmpeg:  "ffmpeg-falso",
		Temp:    t.TempDir(),
		Entorno: []string{"DESCARGAS_AYUDA=" + modo},
	}
}

func TestLectorProgresoConvertirYFin(t *testing.T) {
	base := time.Unix(1000, 0)
	reloj := base
	var llamadas []string
	em := &emisor{
		avance: func(e Etapa, p int) { llamadas = append(llamadas, fmt.Sprintf("%s:%d", e, p)) },
		ahora:  func() time.Time { return reloj },
	}
	l := &lector{em: em}
	lineas := []struct {
		en    time.Duration
		linea string
	}{
		{0, "PROG  10.0%|1|1|1"},
		{500 * time.Millisecond, "PROG  20.0%|1|1|1"}, // dentro de 1 s: no se avisa
		{time.Second, "PROG  30.0%|1|1|1"},            // a 1 s: sí
		{1200 * time.Millisecond, "[Merger] Merging"}, // post-proceso: convirtiendo, una sola vez
		{1300 * time.Millisecond, "[ExtractAudio] x"}, //
		{1400 * time.Millisecond, "ERROR: algo"},      // se guarda como error
		{1500 * time.Millisecond, "FIN Titulo\tNA\t1\tNA\t/t/a.m4a"},
	}
	for _, x := range lineas {
		reloj = base.Add(x.en)
		l.procesar(x.linea)
	}
	quiero := "descargando:10,descargando:30,convirtiendo:0"
	if got := strings.Join(llamadas, ","); got != quiero {
		t.Errorf("llamadas = %s, se esperaba %s", got, quiero)
	}
	if !strings.HasPrefix(l.fin, "FIN Titulo") {
		t.Errorf("fin = %q", l.fin)
	}
	if len(l.errores) != 1 {
		t.Errorf("errores = %v", l.errores)
	}
}

func TestEmisorNoSeCaeConAvanceQueFalla(t *testing.T) {
	em := &emisor{avance: func(Etapa, int) { panic("fallo de la persona") }, ahora: time.Now}
	em.etapa(EtapaBuscando, 0)
	em.progreso(50)
	var nil0 *emisor
	nil0.etapa(EtapaListo, 100) // emisor nil: no hace nada
}

func TestEjecutarBorraLaCarpetaTemporal(t *testing.T) {
	d := &Descargador{Temp: t.TempDir()}
	var dirUsado string
	err := d.ejecutar(context.Background(), nil, func(ctx context.Context, dir string, em *emisor) error {
		dirUsado = dir
		return os.WriteFile(filepath.Join(dir, "x.bin"), []byte("datos"), 0o644)
	})
	if err != nil {
		t.Fatalf("ejecutar: %v", err)
	}
	if dirUsado == "" {
		t.Fatal("la tarea no recibió carpeta")
	}
	if _, err := os.Stat(dirUsado); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("la carpeta temporal sigue existiendo: %v", err)
	}
}

func TestEjecutarConContextoCancelado(t *testing.T) {
	d := &Descargador{Temp: t.TempDir()}
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	corrio := false
	err := d.ejecutar(ctx, nil, func(context.Context, string, *emisor) error { corrio = true; return nil })
	var eu ErrorUsuario
	if !errors.As(err, &eu) || eu.Texto != "Descarga cancelada." {
		t.Errorf("error = %v", err)
	}
	if corrio {
		t.Errorf("la tarea no debía correr con el contexto cancelado")
	}
}

func TestCorrerYtdlpLeeSalidaYFin(t *testing.T) {
	d := descargadorFalso(t, "progreso")
	var llamadas []string
	em := &emisor{avance: func(e Etapa, p int) { llamadas = append(llamadas, fmt.Sprintf("%s:%d", e, p)) }, ahora: time.Now}
	res, err := d.correrYtdlp(context.Background(), nil, em)
	if err != nil {
		t.Fatalf("correrYtdlp: %v", err)
	}
	if res.codigo != 0 {
		t.Errorf("código = %d", res.codigo)
	}
	if !strings.HasPrefix(res.fin, "FIN Titulo de prueba") {
		t.Errorf("fin = %q", res.fin)
	}
	if got := strings.Join(llamadas, ","); got != "descargando:10,convirtiendo:0" {
		t.Errorf("llamadas = %s", got)
	}
}

func TestCorrerYtdlpCodigoDeErrorYStderr(t *testing.T) {
	d := descargadorFalso(t, "error")
	res, err := d.correrYtdlp(context.Background(), nil, &emisor{ahora: time.Now})
	if err != nil {
		t.Fatalf("correrYtdlp: %v", err)
	}
	if res.codigo != 1 || !hayError(res.errores) {
		t.Errorf("resultado = %+v", res)
	}
}

func TestCancelarMataElProcesoYDevuelveCancelada(t *testing.T) {
	d := descargadorFalso(t, "dormir")
	ctx, cancelar := context.WithCancel(context.Background())
	time.AfterFunc(300*time.Millisecond, cancelar)
	inicio := time.Now()
	err := d.ejecutar(ctx, nil, func(ctx context.Context, dir string, em *emisor) error {
		_, err := d.correrYtdlp(ctx, nil, em)
		return err
	})
	var eu ErrorUsuario
	if !errors.As(err, &eu) || eu.Texto != "Descarga cancelada." {
		t.Errorf("error = %v", err)
	}
	if tardo := time.Since(inicio); tardo > 10*time.Second {
		t.Errorf("la cancelación tardó %v: el proceso no se mató", tardo)
	}
}

func TestPrepararProcesoPasaEntorno(t *testing.T) {
	d := &Descargador{Entorno: []string{"DESCARGAS_PRUEBA_X=1"}}
	cmd := exec.Command(os.Args[0])
	prepararProceso(cmd, d.Entorno)
	encontrado := false
	for _, v := range cmd.Env {
		if v == "DESCARGAS_PRUEBA_X=1" {
			encontrado = true
		}
	}
	if !encontrado {
		t.Errorf("el entorno extra no llegó al proceso")
	}
}
