package descargas

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	intervaloProgreso = time.Second // como mucho una llamada de progreso por segundo
	maximoErroresLog  = 50          // yt-dlp: solo se guardan las últimas líneas de error
	maximoLinea       = 4 << 20
)

// emisor llama al Avance de la persona. Un fallo dentro de Avance no corta la descarga.
type emisor struct {
	avance Avance
	ahora  func() time.Time
	ultimo time.Time
}

func (e *emisor) llamar(etapa Etapa, porcentaje int) {
	if e == nil || e.avance == nil {
		return
	}
	defer func() { _ = recover() }()
	e.avance(etapa, porcentaje)
}

// etapa avisa un cambio de paso (buscando, convirtiendo, listo). No se limita: ocurren pocas veces.
func (e *emisor) etapa(etapa Etapa, porcentaje int) {
	e.llamar(etapa, porcentaje)
}

// progreso avisa el porcentaje de descarga, como mucho una vez por segundo.
func (e *emisor) progreso(porcentaje int) {
	ahora := e.ahora()
	if !e.ultimo.IsZero() && ahora.Sub(e.ultimo) < intervaloProgreso {
		return
	}
	e.ultimo = ahora
	e.llamar(EtapaDescargando, porcentaje)
}

// lector interpreta cada línea que imprime yt-dlp por stdout.
type lector struct {
	em           *emisor
	fin          string   // la primera línea FIN
	fines        []string // todas: una por video bajado
	total        int      // videos que tiene la publicación (línea TOTAL); 0 = sin dato
	convirtiendo bool
	errores      []string
}

func (l *lector) procesar(linea string) {
	if strings.Contains(linea, "ERROR") {
		l.errores = append(l.errores, linea)
	}
	if strings.HasPrefix(linea, "FIN ") {
		if l.fin == "" {
			l.fin = linea
		}
		l.fines = append(l.fines, linea)
		return
	}
	if n, ok := strings.CutPrefix(linea, "TOTAL "); ok {
		l.total, _ = strconv.Atoi(strings.TrimSpace(n))
		return
	}
	// post-proceso (convertir, unir, incrustar): ya bajó todo, se avisa una sola vez
	if !l.convirtiendo && rePostproceso.MatchString(linea) {
		l.convirtiendo = true
		l.em.etapa(EtapaConvirtiendo, 0)
		return
	}
	if porcentaje, ok := parsearProgreso(linea); ok {
		l.em.progreso(porcentaje)
	}
}

// resultadoYtdlp es lo que quedó de una corrida de yt-dlp.
type resultadoYtdlp struct {
	codigo     int
	fin        string
	fines      []string
	total      int
	errores    []string
	reintentar bool // yt-dlp dio un error que pide probar otro intento; el proceso se cortó a propósito
}

// correrYtdlp ejecuta yt-dlp, lee su salida en vivo y espera a que termine.
// Si el contexto se cancela, mata el proceso y sus hijos y devuelve el error del contexto.
func (d *Descargador) correrYtdlp(ctx context.Context, args []string, em *emisor) (resultadoYtdlp, error) {
	argv := append(append([]string{}, d.YtDlp[1:]...), args...)
	// pctx se cancela también cuando stderr trae un error de los que piden otro intento (esErrorReintentable):
	// así el primer 403 corta el intento en vez de esperar a que yt-dlp recorra toda la búsqueda.
	pctx, cortar := context.WithCancel(ctx)
	defer cortar()
	cmd := exec.CommandContext(pctx, d.YtDlp[0], argv...)
	prepararProceso(cmd, d.Entorno)

	salida, err := cmd.StdoutPipe()
	if err != nil {
		return resultadoYtdlp{}, ErrorUsuario{Texto: "No pude ejecutar yt-dlp."}
	}
	errPipe, err := cmd.StderrPipe()
	if err != nil {
		return resultadoYtdlp{}, ErrorUsuario{Texto: "No pude ejecutar yt-dlp."}
	}
	if err := cmd.Start(); err != nil {
		return resultadoYtdlp{}, tecnico("yt-dlp: "+err.Error(), "No pude ejecutar yt-dlp.")
	}

	// stderr se lee en paralelo para que yt-dlp nunca se trabe con el pipe lleno
	var stderr []string
	reintentar := false // lo escribe solo esta goroutine; se lee después de <-hecho
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		sc := bufio.NewScanner(errPipe)
		sc.Buffer(make([]byte, 64*1024), maximoLinea)
		for sc.Scan() {
			linea := sc.Text()
			stderr = append(stderr, linea)
			if !reintentar && esErrorReintentable(linea) {
				reintentar = true
				cortar()
			}
		}
		_, _ = io.Copy(io.Discard, errPipe)
	}()

	lec := &lector{em: em}
	sc := bufio.NewScanner(salida)
	sc.Buffer(make([]byte, 64*1024), maximoLinea)
	for sc.Scan() {
		lec.procesar(sc.Text())
	}
	_, _ = io.Copy(io.Discard, salida)
	<-hecho

	errEsp := cmd.Wait()
	if ctx.Err() != nil {
		return resultadoYtdlp{}, ctx.Err()
	}
	codigo := 0
	if errEsp != nil {
		codigo = -1
		var salidaErr *exec.ExitError
		if errors.As(errEsp, &salidaErr) {
			codigo = salidaErr.ExitCode()
		}
	}
	errores := append(lec.errores, stderr...)
	if len(errores) > maximoErroresLog {
		errores = errores[len(errores)-maximoErroresLog:]
	}
	return resultadoYtdlp{codigo: codigo, fin: lec.fin, fines: lec.fines, total: lec.total, errores: errores, reintentar: reintentar}, nil
}

// correrFfmpeg convierte con ffmpeg y espera. Si falla, explica con la última línea que imprimió.
func (d *Descargador) correrFfmpeg(ctx context.Context, args []string) error {
	completos := append([]string{"-hide_banner", "-loglevel", "error", "-y"}, args...)
	cmd := exec.CommandContext(ctx, d.FFmpeg, completos...)
	prepararProceso(cmd, d.Entorno)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if stderr.Len() == 0 {
			return ErrorUsuario{Texto: "No pude ejecutar ffmpeg."}
		}
		return tecnico("ffmpeg: "+motivoFfmpeg(stderr.String()), "No pude convertir el archivo.")
	}
	return nil
}

// probar pide a ffmpeg los datos del archivo sin convertir nada. ffmpeg sale con error a propósito (no hay salida).
func (d *Descargador) probar(ctx context.Context, archivo string) (infoVideo, error) {
	cmd := exec.CommandContext(ctx, d.FFmpeg, "-hide_banner", "-i", archivo)
	prepararProceso(cmd, d.Entorno)
	var texto bytes.Buffer
	cmd.Stderr = &texto
	_ = cmd.Run()
	if ctx.Err() != nil {
		return infoVideo{}, ctx.Err()
	}
	return parseInfoVideo(texto.String()), nil
}

// prepararProceso pone el entorno, la ventana oculta y la cancelación con hijos incluidos.
func prepararProceso(cmd *exec.Cmd, entorno []string) {
	cmd.Env = append(os.Environ(), entorno...)
	cmd.WaitDelay = 10 * time.Second
	configurarArbol(cmd)
}
