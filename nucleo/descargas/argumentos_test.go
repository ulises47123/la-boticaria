package descargas

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
	"strings"
	"testing"
)

// valorDe devuelve el valor que sigue a una opción en la lista de argumentos, y si estaba.
func valorDe(args []string, opcion string) (string, bool) {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == opcion {
			return args[i+1], true
		}
	}
	return "", false
}

func TestArgumentosBuscar(t *testing.T) {
	args := argumentosYtdlp(modoBuscar, "ytsearch8:cumbia", `C:\tmp\yt-1`, 30, 100, 0, `C:\ff\ffmpeg.exe`, "node")
	if v, _ := valorDe(args, "-f"); v != "ba" {
		t.Errorf("formato = %q, se esperaba ba", v)
	}
	if slices.Contains(args, "-S") {
		t.Errorf("la búsqueda no debe usar -S (es de video)")
	}
	if v, _ := valorDe(args, "--match-filter"); v != "duration<=?1800 & !is_live" {
		t.Errorf("match-filter = %q", v)
	}
	if v, _ := valorDe(args, "--max-filesize"); v != "100M" {
		t.Errorf("max-filesize = %q", v)
	}
	for _, f := range []string{"--no-playlist", "--newline", "--restrict-filenames"} {
		if !slices.Contains(args, f) {
			t.Errorf("falta %s", f)
		}
	}
	if v, _ := valorDe(args, "--max-downloads"); v != "1" {
		t.Errorf("max-downloads = %q", v)
	}
	if v, _ := valorDe(args, "--js-runtimes"); v != "node" {
		t.Errorf("js-runtimes = %q", v)
	}
	if v, _ := valorDe(args, "--encoding"); v != "utf-8" {
		t.Errorf("encoding = %q", v)
	}
	if v, _ := valorDe(args, "--ffmpeg-location"); v != `C:\ff\ffmpeg.exe` {
		t.Errorf("ffmpeg-location = %q", v)
	}
	impresion, _ := valorDe(args, "--print")
	if !strings.HasPrefix(impresion, "after_move:FIN ") || !strings.Contains(impresion, "%(artist,creator,uploader)s") {
		t.Errorf("--print sin artista: %q", impresion)
	}
	if n := len(args); args[n-2] != "--" || args[n-1] != "ytsearch8:cumbia" {
		t.Errorf("el objetivo debe ir al final tras --, quedó %v", args[n-2:])
	}
}

func TestArgumentosVideoYEnlace(t *testing.T) {
	for _, m := range []modo{modoVideo, modoEnlace} {
		args := argumentosYtdlp(m, "https://youtu.be/x", `/tmp/yt-2`, 10, 90, 64, "ffmpeg", "")
		formato, res := "bv*+ba/b", "res:480,vcodec:h264,acodec:aac,ext:mp4:m4a"
		if m == modoEnlace {
			formato, res = "bv*[filesize<64M]+ba/bv*+ba/b", "res:720,vcodec:h264,acodec:aac,ext:mp4:m4a"
		}
		if v, _ := valorDe(args, "-f"); v != formato {
			t.Errorf("modo %d: formato = %q, se esperaba %q", m, v, formato)
		}
		if v, _ := valorDe(args, "-S"); v != res {
			t.Errorf("modo %d: -S = %q, se esperaba %q", m, v, res)
		}
		if v, _ := valorDe(args, "--merge-output-format"); v != "mp4" {
			t.Errorf("modo %d: merge = %q", m, v)
		}
		if slices.Contains(args, "--js-runtimes") {
			t.Errorf("modo %d: sin JSRuntime no debe pasarse --js-runtimes", m)
		}
		impresion, _ := valorDe(args, "--print")
		if strings.Contains(impresion, "artist") {
			t.Errorf("modo %d: la impresión de video no lleva artista: %q", m, impresion)
		}
		if v, _ := valorDe(args, "--match-filter"); v != "duration<=?600 & !is_live" {
			t.Errorf("modo %d: match-filter = %q", m, v)
		}
	}
}

func TestArgsMp3ConCaratula(t *testing.T) {
	args := argsMp3("/t/a.m4a", "/t/c.jpg", "/t/audio.mp3", 96, "Titulo", "Artista")
	une := strings.Join(args, " ")
	for _, esperado := range []string{
		"-map 0:a -map 1:v", "-c:a libmp3lame", "-b:a 96k", "-id3v2_version 3", "-c:v mjpeg",
		"-metadata:s:v title=Album cover", "-metadata:s:v comment=Cover (front)", "-disposition:v attached_pic",
		"-metadata title=Titulo", "-metadata album=Titulo", "-metadata artist=Artista",
	} {
		if !strings.Contains(une, esperado) {
			t.Errorf("falta %q en %s", esperado, une)
		}
	}
	if args[len(args)-1] != "/t/audio.mp3" {
		t.Errorf("la salida debe ir al final")
	}
}

func TestArgsMp3SinCaratulaNiArtista(t *testing.T) {
	args := argsMp3("/t/a.m4a", "", "/t/audio.mp3", 128, "T", "")
	une := strings.Join(args, " ")
	if strings.Contains(une, "attached_pic") || strings.Contains(une, "-map 1:v") {
		t.Errorf("sin carátula no debe haber stream de imagen: %s", une)
	}
	if strings.Contains(une, "artist=") {
		t.Errorf("sin artista no debe haber etiqueta artist: %s", une)
	}
	if !strings.Contains(une, "-metadata title=T") {
		t.Errorf("falta el título: %s", une)
	}
}

func TestArgsCaratulaCuadrada(t *testing.T) {
	args := argsCaratula("/t/o", "/t/c.jpg")
	vf, _ := valorDe(args, "-vf")
	if !strings.HasPrefix(vf, `crop=min(iw\,ih):min(iw\,ih)`) || !strings.Contains(vf, `scale=min(720\,iw)`) {
		t.Errorf("filtro de carátula = %q", vf)
	}
}

func TestBitrateMp3(t *testing.T) {
	casos := map[int]int{60: 128, 720: 128, 721: 96, 1800: 96, 1801: 64, 3600: 64}
	for seg, quiero := range casos {
		if got := bitrateMp3(seg); got != quiero {
			t.Errorf("bitrateMp3(%d) = %d, se esperaba %d", seg, got, quiero)
		}
	}
}

func TestSaneaNombre(t *testing.T) {
	casos := map[string]string{
		`a/b:c*d?e"f<g>h|i`: "a b c d e f g h i",
		"linea\nnueva\tacá": "linea nueva acá",
		"   ":               "descarga",
		"Canción ñandú":     "Canción ñandú",
		`C:\dir\x.mp3`:      "C dir x.mp3",
	}
	for in, quiero := range casos {
		if got := saneaNombre(in); got != quiero {
			t.Errorf("saneaNombre(%q) = %q, se esperaba %q", in, got, quiero)
		}
	}
	largo := strings.Repeat("ñ", 100)
	if got := saneaNombre(largo); len([]rune(got)) != 80 {
		t.Errorf("el nombre debe tener 80 caracteres, tiene %d", len([]rune(got)))
	}
}

func TestDestino(t *testing.T) {
	casos := []struct {
		texto string
		m     modo
		want  string // "" = debe dar error
		err   string
	}{
		{"  cumbia  ", modoBuscar, "ytsearch8:cumbia", ""},
		{"https://www.youtube.com/watch?v=jNQXAC9IVRw", modoBuscar, "https://www.youtube.com/watch?v=jNQXAC9IVRw", ""},
		{"https://youtu.be/jNQXAC9IVRw extra", modoVideo, "https://youtu.be/jNQXAC9IVRw", ""},
		{"https://vimeo.com/1", modoBuscar, "", "Solo acepto enlaces de YouTube. Para otras páginas usá /ins."},
		{"https://www.instagram.com/reel/abc/", modoEnlace, "https://www.instagram.com/reel/abc/", ""},
		{"http://192.168.1.1/x", modoEnlace, "", "Ese enlace no es de una página de Internet."},
		{"http://localhost:8080", modoEnlace, "", "Ese enlace no es de una página de Internet."},
		{"https://[::1]/", modoEnlace, "", "Ese enlace no es de una página de Internet."},
		{"hola sin enlace", modoEnlace, "", "Con /ins tenés que pegar el enlace del video."},
		{"   ", modoEnlace, "", "Falta el enlace. Ejemplo: /ins https://www.instagram.com/reel/..."},
		{"", modoBuscar, "", "Falta el enlace o el nombre. Ejemplo: /youtube-m nombre de la canción"},
		{"https://", modoEnlace, "", "Ese enlace no es válido."},
	}
	for _, c := range casos {
		got, err := destino(c.texto, c.m)
		if c.err != "" {
			var eu ErrorUsuario
			if !errors.As(err, &eu) || eu.Texto != c.err {
				t.Errorf("destino(%q) error = %v, se esperaba %q", c.texto, err, c.err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("destino(%q) = %q, %v; se esperaba %q", c.texto, got, err, c.want)
		}
	}
	// la búsqueda se recorta a 120 caracteres
	largo := strings.Repeat("a", 300)
	got, _ := destino(largo, modoBuscar)
	if got != "ytsearch8:"+strings.Repeat("a", 120) {
		t.Errorf("búsqueda sin recortar a 120: largo %d", len(got))
	}
}

func TestEsDireccionLocal(t *testing.T) {
	locales := []string{"localhost", "mi.local", "router.lan", "nas.internal", "intranet", "::1", "[::1]",
		"fc00::1", "fd12::3", "fe80::1", "10.1.2.3", "127.0.0.1", "172.16.0.1", "172.31.9.9", "192.168.0.10",
		"169.254.3.3", "100.64.0.1", "0.0.0.0"}
	publicas := []string{"www.instagram.com", "8.8.8.8", "172.32.0.1", "172.15.0.1", "100.128.0.1", "2001:db8::1"}
	for _, h := range locales {
		if !esDireccionLocal(h) {
			t.Errorf("%s debería ser local", h)
		}
	}
	for _, h := range publicas {
		if esDireccionLocal(h) {
			t.Errorf("%s no debería ser local", h)
		}
	}
}

func TestParsearProgreso(t *testing.T) {
	casos := []struct {
		linea string
		pct   int
		ok    bool
	}{
		{"PROG  45.2%|10.00MiB|1.00MiB/s|00:05", 45, true},
		{"PROG 100.0%|10.00MiB|NA|NA", 100, true},
		{"PROG 150%|1|1|1", 100, true},
		{"PROG N/A%|NA|NA|NA", 0, false},
		{"PROG NA|NA|NA|NA", 0, false},
		{"[download]  5.0% of 10MiB", 0, false},
		{"PROG abc|1|1|1", 0, false},
	}
	for _, c := range casos {
		pct, ok := parsearProgreso(c.linea)
		if ok != c.ok || pct != c.pct {
			t.Errorf("parsearProgreso(%q) = %d, %v; se esperaba %d, %v", c.linea, pct, ok, c.pct, c.ok)
		}
	}
}

func TestParsearFin(t *testing.T) {
	// el título trae tabs: se lee desde el final
	f := parsearFin("FIN Mi\tcanción\tcon tab\tAutor\t215.4\thttps://i.ytimg.com/vi/x/hq.jpg\tC:\\tmp\\yt-1\\id.m4a", true)
	if f.titulo != "Mi\tcanción\tcon tab" || f.artista != "Autor" || f.segundos != 215 ||
		f.portada != "https://i.ytimg.com/vi/x/hq.jpg" || f.archivo != `C:\tmp\yt-1\id.m4a` {
		t.Errorf("parsearFin con artista = %+v", f)
	}
	g := parsearFin("FIN Video\tNA\tNA\t/tmp/x.mp4", false)
	if g.titulo != "Video" || g.segundos != 0 || g.portada != "" || g.archivo != "/tmp/x.mp4" {
		t.Errorf("parsearFin sin datos = %+v", g)
	}
	h := parsearFin("FIN Sin artista\tNA\t60\thttps://x/y.jpg\t/t/a.m4a", true)
	if h.artista != "" || h.segundos != 60 {
		t.Errorf("artista NA debe quedar vacío: %+v", h)
	}
}

func TestErrorDeYtdlp(t *testing.T) {
	casos := []struct {
		lineas []string
		m      modo
		msg    string
	}{
		{[]string{"ERROR: [youtube] x: Private video. Sign in if you've been granted access"}, modoEnlace,
			"La página no dejó bajarlo: el video es privado, pide iniciar sesión o bloqueó la descarga por ahora."},
		{[]string{"ERROR: Login required"}, modoEnlace,
			"La página no dejó bajarlo: el video es privado, pide iniciar sesión o bloqueó la descarga por ahora."},
		{[]string{"ERROR: Unsupported URL: https://x"}, modoEnlace, "No encontré ningún video en ese enlace."},
		{[]string{"ERROR: [download] file is larger than max-filesize (120MiB)"}, modoBuscar, "El archivo pesa más de 100 MB, no lo puedo mandar."},
		{[]string{"ERROR: Private video"}, modoVideo, "Ese video es privado o pide iniciar sesión."},
		// el mensaje largo se recorta a 200 caracteres: "algo raro " (10) + 190 x
		{[]string{"ERROR: algo raro " + strings.Repeat("x", 300)}, modoVideo, textoGenerico},
		{[]string{"sin errores"}, modoVideo, textoGenerico},
	}
	for _, c := range casos {
		err := errorDeYtdlp(c.lineas, c.m, 100)
		var eu ErrorUsuario
		if !errors.As(err, &eu) {
			t.Fatalf("no es ErrorUsuario: %v", err)
		}
		if eu.Texto != c.msg {
			t.Errorf("errorDeYtdlp(%q) = %q, se esperaba %q", c.lineas, eu.Texto, c.msg)
		}
	}
}

func TestParseInfoVideo(t *testing.T) {
	texto := `Input #0, mov,mp4
  Stream #0:0[0x1](und): Video: h264 (High) (avc1 / 0x31637661), yuv420p(tv, bt709), 640x360 [SAR 1:1 DAR 16:9], 30 fps
  Stream #0:1[0x2](und): Audio: aac (LC), 44100 Hz, stereo`
	info := parseInfoVideo(texto)
	if info.Codec != "h264" || info.PixFmt != "yuv420p" || info.Ancho != 640 || info.Alto != 360 {
		t.Errorf("parseInfoVideo = %+v", info)
	}
	hevc := parseInfoVideo("  Stream #0:0: Video: hevc (Main 10), yuv420p10le(tv), 1080x1920")
	if hevc.Codec != "hevc" || hevc.PixFmt != "yuv420p10le" {
		t.Errorf("hevc = %+v", hevc)
	}
	if vacio := parseInfoVideo("nada"); vacio.Codec != "" {
		t.Errorf("sin stream debe quedar vacío: %+v", vacio)
	}
}

// caja MP4 mínima: tamaño (4 bytes) + tipo (4 bytes) + relleno
func caja(tipo string, cuerpo int) []byte {
	b := make([]byte, 8+cuerpo)
	binary.BigEndian.PutUint32(b, uint32(8+cuerpo))
	copy(b[4:], tipo)
	return b
}

func TestMoovAlFrente(t *testing.T) {
	ftyp := caja("ftyp", 8)
	mdat := caja("mdat", 100)
	moov := caja("moov", 20)
	casos := []struct {
		nombre string
		datos  []byte
		quiero bool
	}{
		{"moov antes de mdat", bytes.Join([][]byte{ftyp, moov, mdat}, nil), true},
		{"moov al final", bytes.Join([][]byte{ftyp, mdat, moov}, nil), false},
		{"sin moov", bytes.Join([][]byte{ftyp, mdat}, nil), false},
		{"tamaño 64 bits con moov al frente", func() []byte {
			b := make([]byte, 16)
			binary.BigEndian.PutUint32(b, 1)
			copy(b[4:], "free")
			binary.BigEndian.PutUint64(b[8:], 16)
			return bytes.Join([][]byte{b, moov}, nil)
		}(), true},
		{"caja que se pasa del archivo", []byte{0, 0, 0, 200, 'f', 'r', 'e', 'e', 1, 2}, false},
		{"archivo vacío", nil, false},
	}
	for _, c := range casos {
		if got := moovAlFrente(bytes.NewReader(c.datos), int64(len(c.datos))); got != c.quiero {
			t.Errorf("%s: moovAlFrente = %v, se esperaba %v", c.nombre, got, c.quiero)
		}
	}
}

func TestLimitesPorDefectoYCompletado(t *testing.T) {
	def := LimitesPorDefecto()
	want := Limites{MinutosMusica: 30, MinutosVideo: 10, MinutosEnlace: 20, MegasAudioMax: 100, MegasVideoMax: 64, MegasDocumentoVideoMax: 100, MegasDocumentoDesde: 16}
	if def != want {
		t.Errorf("LimitesPorDefecto = %+v", def)
	}
	d := &Descargador{Limites: Limites{MinutosMusica: 60}}
	l := d.limites()
	if l.MinutosMusica != 60 || l.MinutosVideo != 10 || l.MegasDocumentoDesde != 16 {
		t.Errorf("completado = %+v", l)
	}
	if got := minutosMusica(Limites{MinutosMusica: 60}); got != 50 {
		t.Errorf("la música nunca pasa de 50 min: %d", got)
	}
	if got := minutosMusica(def); got != 30 {
		t.Errorf("minutosMusica por defecto = %d", got)
	}
}

func TestLimiteTextoYDestinoDeLimites(t *testing.T) {
	if got := limiteTexto(modoBuscar, 30); got != "Solo bajo música de hasta 30 minutos." {
		t.Errorf("limiteTexto música = %q", got)
	}
	if got := limiteTexto(modoEnlace, 20); got != "Solo bajo videos de hasta 20 minutos." {
		t.Errorf("limiteTexto video = %q", got)
	}
}

func TestValidarConfiguracion(t *testing.T) {
	d := &Descargador{FFmpeg: "x"}
	var eu ErrorUsuario
	if err := d.validar(); !errors.As(err, &eu) || eu.Texto != "yt-dlp no está configurado." {
		t.Errorf("validar sin yt-dlp = %v", err)
	}
	d = &Descargador{YtDlp: []string{"y"}}
	if err := d.validar(); !errors.As(err, &eu) || eu.Texto != "ffmpeg no está configurado." {
		t.Errorf("validar sin ffmpeg = %v", err)
	}
}
