package descargas

import (
	"context"
	"errors"
	"image"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestBitrateObjetivo(t *testing.T) {
	// 60 MB en bits: 503 316 480
	casos := []struct {
		segundos float64
		kbps     int
		lado     int
	}{
		{100, 4905, 0},   // entra sin escalar
		{620, 683, 480},  // 811 kbps menos audio: baja a 480p
		{1000, 375, 360}, // 503 kbps menos audio: baja a 360p
		{100000, 100, 360},
	}
	for _, c := range casos {
		kbps, lado := bitrateObjetivo(c.segundos, 60)
		if kbps != c.kbps || lado != c.lado {
			t.Errorf("bitrateObjetivo(%v s, 60 MB) = %d kbps, %dp; se esperaba %d kbps, %dp", c.segundos, kbps, lado, c.kbps, c.lado)
		}
	}
}

func TestDimensionesParaLadoMenor(t *testing.T) {
	casos := []struct {
		ancho, alto, lado int
		w, h              int
	}{
		{720, 1280, 480, 480, 854}, // vertical: el lado menor (el ancho) pasa a 480
		{1280, 720, 360, 640, 360}, // horizontal: el alto pasa a 360
		{320, 240, 480, 320, 240},  // no agranda
		{721, 1281, 480, 480, 852}, // medidas impares quedan pares
		{720, 1280, 0, 720, 1280},  // sin escala
	}
	for _, c := range casos {
		w, h := dimensionesParaLadoMenor(c.ancho, c.alto, c.lado)
		if w != c.w || h != c.h {
			t.Errorf("dimensionesParaLadoMenor(%d, %d, %d) = %dx%d, se esperaba %dx%d", c.ancho, c.alto, c.lado, w, h, c.w, c.h)
		}
	}
}

func TestArgsComprimirTasaYFiltro(t *testing.T) {
	une := strings.Join(argsComprimir("in.mp4", "out.mp4", 1000, 480, 720, 1280), " ")
	for _, esperado := range []string{
		"-vf scale=480:854", "-b:v 1000k", "-maxrate 1500k", "-bufsize 2000k",
		"-profile:v main", "-pix_fmt yuv420p", "-c:a aac -b:a 128k", "-movflags +faststart",
	} {
		if !strings.Contains(une, esperado) {
			t.Errorf("falta %q en %s", esperado, une)
		}
	}
}

// doblePlan arma un plan que devuelve lo que se le pide y anota que corrió.
func doblePlan(nombre string, corrio *[]string, err error, r *Resultado) plan {
	return plan{nombre: nombre, correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
		*corrio = append(*corrio, nombre)
		if err != nil {
			return nil, err
		}
		return r, nil
	}}
}

func TestCadenaOrdenYSeCortaAlExito(t *testing.T) {
	var corrio []string
	d := &Descargador{}
	planes := []plan{
		doblePlan("a", &corrio, errors.New("falla común"), nil),
		doblePlan("b", &corrio, ErrorUsuario{Texto: "No encontré ningún video en ese enlace."}, nil),
		doblePlan("c", &corrio, nil, &Resultado{Titulo: "ok"}),
		doblePlan("d", &corrio, nil, &Resultado{Titulo: "no debe correr"}),
	}
	r, err := d.cadena(context.Background(), t.TempDir(), nil, planes, nil)
	if err != nil {
		t.Fatalf("cadena: %v", err)
	}
	if !slices.Equal(corrio, []string{"a", "b", "c"}) {
		t.Errorf("orden = %v, se esperaba [a b c]", corrio)
	}
	if r.Plan != "c" || r.Titulo != "ok" {
		t.Errorf("resultado = plan %q, título %q", r.Plan, r.Titulo)
	}
}

func TestCadenaErrorDefinitivoCorta(t *testing.T) {
	var corrio []string
	d := &Descargador{}
	planes := []plan{
		doblePlan("a", &corrio, errors.New("falla común"), nil),
		doblePlan("b", &corrio, errDefinitivo{ErrorUsuario{Texto: "Solo bajo videos de hasta 20 minutos."}}, nil),
		doblePlan("c", &corrio, nil, &Resultado{}),
	}
	_, err := d.cadena(context.Background(), t.TempDir(), nil, planes, nil)
	if !slices.Equal(corrio, []string{"a", "b"}) {
		t.Errorf("orden = %v: el definitivo no cortó", corrio)
	}
	var eu ErrorUsuario
	if !errors.As(err, &eu) || eu.Texto != "Solo bajo videos de hasta 20 minutos." {
		t.Errorf("error = %v", err)
	}
}

func TestCadenaCancelacionCorta(t *testing.T) {
	var corrio []string
	d := &Descargador{}
	ctx, cancelar := context.WithCancel(context.Background())
	planes := []plan{
		{nombre: "a", correr: func(ctx context.Context, dir string, em *emisor) (*Resultado, error) {
			corrio = append(corrio, "a")
			cancelar()
			return nil, errors.New("falla")
		}},
		doblePlan("b", &corrio, nil, &Resultado{}),
	}
	if _, err := d.cadena(ctx, t.TempDir(), nil, planes, nil); err == nil {
		t.Fatal("cancelado debe fallar")
	}
	if !slices.Equal(corrio, []string{"a"}) {
		t.Errorf("orden = %v: la cancelación no cortó", corrio)
	}
}

func TestCadenaTodosFallanDaElMasEspecifico(t *testing.T) {
	var corrio []string
	d := &Descargador{}
	planes := []plan{
		doblePlan("a", &corrio, ErrorUsuario{Texto: textoGenerico}, nil),
		doblePlan("b", &corrio, ErrorUsuario{Texto: textoBloqueoTikTok, Detalle: "403"}, nil),
		doblePlan("c", &corrio, ErrorUsuario{Texto: textoGenerico}, nil),
	}
	_, err := d.cadena(context.Background(), t.TempDir(), nil, planes, nil)
	var eu ErrorUsuario
	if !errors.As(err, &eu) || eu.Texto != textoBloqueoTikTok || eu.Detalle != "403" {
		t.Errorf("error = %+v: debía quedar el específico con su detalle", eu)
	}
}

func TestEsDefinitivo(t *testing.T) {
	if !esDefinitivo(errDefinitivo{errors.New("x")}) {
		t.Error("errDefinitivo debe ser definitivo")
	}
	if !esDefinitivo(context.Canceled) {
		t.Error("la cancelación debe ser definitiva")
	}
	if esDefinitivo(ErrorUsuario{Texto: "x"}) || esDefinitivo(errors.New("x")) {
		t.Error("un error común no es definitivo")
	}
}

func TestPlanesParaOrden(t *testing.T) {
	lim := LimitesPorDefecto()
	nombres := func(ps []plan) []string {
		var n []string
		for _, p := range ps {
			n = append(n, p.nombre)
		}
		return n
	}
	// sin gallery-dl, una página común: yt-dlp, vista previa
	d := &Descargador{}
	res := enlaceResuelto{url: "https://x.invalid/a"}
	if got := nombres(d.planesPara(res, lim)); !slices.Equal(got, []string{"yt-dlp", "vista previa"}) {
		t.Errorf("planes = %v", got)
	}
	// TikTok: yt-dlp, gallery-dl y los dos con sesión (corren solo si la hay); el directo va antes si ya es archivo; imgurl al final
	d.GalleryDL = []string{"gdl"}
	res = enlaceResuelto{url: "https://vt.tiktok.com/x/", imgurl: "https://img.invalid/a.jpg", tipo: "video/mp4"}
	want := []string{"directo", "yt-dlp", "gallery-dl", "yt-dlp con sesión", "gallery-dl con sesión", "directo"}
	if got := nombres(d.planesPara(res, lim)); !slices.Equal(got, want) {
		t.Errorf("planes TikTok = %v, se esperaba %v", got, want)
	}
}

func TestPlanDirectoImagenConHTTP(t *testing.T) {
	permitirLocales(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/foto.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(pngDe(t, image.NewNRGBA(image.Rect(0, 0, 3, 3))))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	d := &Descargador{}
	r, err := d.planDirecto(srv.URL+"/foto.png", LimitesPorDefecto()).correr(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatalf("directo: %v", err)
	}
	if len(r.Fotos) != 1 || r.Video != nil {
		t.Errorf("resultado = %d fotos", len(r.Fotos))
	}
}

func TestTerminarResultadoLimpiaPieYNombre(t *testing.T) {
	r := &Resultado{Titulo: "2.9K reactions · 172 shares | EVERYBODY WANTS TO RULE THE WORLD 🌎 - Tears For Fears #80s | Choty",
		Video: &Video{Titulo: "viejo"}}
	terminarResultado(r, "https://www.facebook.com/share/v/1")
	if r.Titulo != "EVERYBODY WANTS TO RULE THE WORLD 🌎 - Tears For Fears #80s | Choty" {
		t.Errorf("titulo = %q", r.Titulo)
	}
	if r.Video.Titulo != r.Titulo || !strings.HasSuffix(r.Video.NombreArchivo, ".mp4") {
		t.Errorf("video = %q / %q", r.Video.Titulo, r.Video.NombreArchivo)
	}
	vacio := &Resultado{Titulo: "3 reactions"}
	terminarResultado(vacio, "https://www.facebook.com/x")
	if vacio.Titulo != "facebook.com" {
		t.Errorf("sin título debe usar el sitio: %q", vacio.Titulo)
	}
	if got := tituloPorDefecto("https://vt.tiktok.com/x"); got != "TikTok" {
		t.Errorf("tituloPorDefecto TikTok = %q", got)
	}
}
