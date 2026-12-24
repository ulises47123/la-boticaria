package propios

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---------- ayudas ----------

// mp4Prueba es un MP4 mínimo: lo que devuelve la conversión falsa.
var mp4Prueba = []byte("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom")

func convertirPrueba(ctx context.Context, origen, destino string) error {
	return os.WriteFile(destino, mp4Prueba, 0o644)
}

type reloj struct{ t time.Time }

func (r *reloj) Now() time.Time { return r.t }

// nuevo abre un Almacen en una carpeta temporal, con un reloj que solo avanza a mano.
func nuevo(t *testing.T) (*Almacen, string, *reloj) {
	t.Helper()
	dir := t.TempDir()
	a, err := Abrir(dir, convertirPrueba)
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	rl := &reloj{t: time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)}
	a.ahora = rl.Now
	return a, dir, rl
}

var chatN int

// chat devuelve un chat nuevo, para que la antirrepetición de una prueba no moleste a otra.
func chat() string {
	chatN++
	return fmt.Sprintf("chat-%d", chatN)
}

func pngPrueba(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func jpegPrueba(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func gifPrueba(t *testing.T) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 3, 3), palette.Plan9)
	img.SetColorIndex(1, 1, 5)
	var b bytes.Buffer
	if err := gif.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// webpPrueba es un encabezado WEBP mínimo: basta para reconocerlo (no se decodifica).
func webpPrueba() []byte {
	return append([]byte("RIFF\x1a\x00\x00\x00WEBPVP8 "), make([]byte, 16)...)
}

func agregar(t *testing.T, a *Almacen, tipo, nombre string, datos []byte) Archivo {
	t.Helper()
	f, err := a.Agregar(context.Background(), tipo, nombre, bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("Agregar(%s, %s): %v", tipo, nombre, err)
	}
	return f
}

func guardar(t *testing.T, a *Almacen, c Comando) Comando {
	t.Helper()
	n, err := a.Guardar(c)
	if err != nil {
		t.Fatalf("Guardar(%q): %v", c.Nombre, err)
	}
	return n
}

// ---------- pruebas ----------

func TestPlano(t *testing.T) {
	casos := map[string]string{
		"¡Hóla, Juan!":     "hola juan",
		"  Buenos   DÍAS ": "buenos dias",
		"@Nico":            "nico",
		"año":              "ano",
	}
	for in, want := range casos {
		if got := plano(in); got != want {
			t.Errorf("plano(%q) = %q, quiero %q", in, got, want)
		}
	}
}

func TestEjemplosAlCrear(t *testing.T) {
	a, _, _ := nuevo(t)
	cmds := a.Comandos()
	if len(cmds) != 3 {
		t.Fatalf("hay %d comandos de ejemplo, quiero 3", len(cmds))
	}
	for _, c := range cmds {
		if c.Activo {
			t.Errorf("el ejemplo %q quedó activo", c.Nombre)
		}
		if len(c.Imagenes) != 0 || len(c.Gifs) != 0 {
			t.Errorf("el ejemplo %q tiene medios", c.Nombre)
		}
	}
	if len(a.Palabras()) != 0 {
		t.Errorf("con los ejemplos desactivados no debería haber palabras: %v", a.Palabras())
	}
}

func TestTiposReales(t *testing.T) {
	a, _, _ := nuevo(t)
	for _, caso := range []struct {
		nombre string
		datos  []byte
	}{
		{"foto.jpg", jpegPrueba(t)},
		{"foto.png", pngPrueba(t, 3, 2)},
		{"foto.webp", webpPrueba()},
	} {
		f := agregar(t, a, TipoImagen, caso.nombre, caso.datos)
		if f.Tipo != TipoImagen {
			t.Errorf("%s: tipo %q", caso.nombre, f.Tipo)
		}
	}
	if f := agregar(t, a, TipoImagen, "p.png", pngPrueba(t, 3, 2)); f.Ancho != 3 || f.Alto != 2 || f.Formato != "png" {
		t.Errorf("dimensiones de png: %+v", f)
	}

	if _, err := a.Agregar(context.Background(), TipoImagen, "anim.gif", bytes.NewReader(gifPrueba(t))); err == nil || !strings.Contains(err.Error(), "biblioteca de GIF") {
		t.Errorf("un GIF en la biblioteca de imágenes debería rechazarse con un mensaje claro: %v", err)
	}
	falso := append([]byte("MZ\x90\x00\x03\x00\x00\x00"), make([]byte, 64)...)
	if _, err := a.Agregar(context.Background(), TipoImagen, "virus.jpg", bytes.NewReader(falso)); err == nil {
		t.Error("un .exe renombrado a .jpg debe rechazarse")
	}
	if _, err := a.Agregar(context.Background(), TipoImagen, "vacio.jpg", bytes.NewReader(nil)); err == nil {
		t.Error("un archivo vacío debe rechazarse")
	}
	if _, err := a.Agregar(context.Background(), TipoImagen, "roto.jpg", bytes.NewReader([]byte("\xFF\xD8\xFF roto"))); err == nil {
		t.Error("un JPEG dañado debe rechazarse")
	}
}

func TestBibliotecaDeGif(t *testing.T) {
	a, _, _ := nuevo(t)
	g := agregar(t, a, TipoGif, "matar.gif", gifPrueba(t))
	ruta, ok := a.Ruta(g.ID)
	if !ok || !strings.HasSuffix(ruta, ".gif") {
		t.Errorf("Ruta de un GIF para el panel = %q, %v", ruta, ok)
	}
	if _, err := os.Stat(a.rutaEnvio(g)); err != nil {
		t.Errorf("falta el MP4 del GIF: %v", err)
	}
	m := agregar(t, a, TipoGif, "corto.mp4", mp4Prueba)
	if m.Formato != "mp4" {
		t.Errorf("un MP4 corto debe guardarse como mp4, no %q", m.Formato)
	}
	if _, err := a.Agregar(context.Background(), TipoGif, "foto.jpg", bytes.NewReader(jpegPrueba(t))); err == nil {
		t.Error("una imagen no puede entrar a la biblioteca de GIF")
	}
}

func TestGifSinConversion(t *testing.T) {
	a, _, _ := nuevo(t)
	a.convertir = nil
	if _, err := a.Agregar(context.Background(), TipoGif, "x.gif", bytes.NewReader(gifPrueba(t))); err == nil || !strings.Contains(err.Error(), "ffmpeg") {
		t.Errorf("sin conversión, el error debe explicar por qué: %v", err)
	}
	agregar(t, a, TipoGif, "ok.mp4", mp4Prueba) // un MP4 no necesita conversión
}

func TestConversionFallida(t *testing.T) {
	a, dir, _ := nuevo(t)
	a.convertir = func(ctx context.Context, origen, destino string) error {
		_ = os.WriteFile(destino, []byte("a medias"), 0o644)
		return fmt.Errorf("ffmpeg murió")
	}
	if _, err := a.Agregar(context.Background(), TipoGif, "x.gif", bytes.NewReader(gifPrueba(t))); err == nil {
		t.Fatal("si la conversión falla, Agregar debe devolver error")
	}
	ents, _ := os.ReadDir(filepath.Join(dir, dirGifs))
	if len(ents) != 0 {
		t.Errorf("no deberían quedar archivos tras una conversión fallida: %d", len(ents))
	}
	if len(a.Archivos("")) != 0 {
		t.Error("el GIF fallido no debe aparecer en la biblioteca")
	}
}

func TestCupoDeImagenes(t *testing.T) {
	a, _, _ := nuevo(t)
	ids := []string{}
	for i := 0; i < 200; i++ {
		ids = append(ids, agregar(t, a, TipoImagen, fmt.Sprintf("i%d.png", i), pngPrueba(t, 1, 1)).ID)
	}
	if _, err := a.Agregar(context.Background(), TipoImagen, "de mas.png", bytes.NewReader(pngPrueba(t, 1, 1))); err == nil || !strings.Contains(err.Error(), "200") {
		t.Errorf("la imagen 201 debe rechazarse avisando el máximo: %v", err)
	}
	if n := len(a.Archivos(TipoImagen)); n != 200 {
		t.Errorf("hay %d imágenes, quiero 200", n)
	}
	// Un solo comando puede llevar toda la biblioteca.
	c := guardar(t, a, Comando{Nombre: "todas", Disparos: []string{"todas"}, Imagenes: ids, Activo: true})
	if len(c.Imagenes) != 200 {
		t.Errorf("el comando quedó con %d imágenes, quiero 200", len(c.Imagenes))
	}
	c.Imagenes = append(c.Imagenes, "0123456789abcdef0123456789abcdef")
	if _, err := a.Guardar(c); err == nil || !strings.Contains(err.Error(), "hasta 200 imágenes") {
		t.Errorf("201 imágenes en un comando deben rechazarse avisando el máximo: %v", err)
	}
}

func TestTamanoMaximo(t *testing.T) {
	a, _, _ := nuevo(t)
	grande := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 5<<20)...)
	if _, err := a.Agregar(context.Background(), TipoImagen, "enorme.png", bytes.NewReader(grande)); err == nil {
		t.Error("una imagen de más de 5 MB debe rechazarse")
	}
}

func TestNombreOriginalSaneado(t *testing.T) {
	a, dir, _ := nuevo(t)
	f := agregar(t, a, TipoImagen, `..\..\evil/../../x.png`, pngPrueba(t, 1, 1))
	if f.Nombre != "x.png" {
		t.Errorf("etiqueta = %q", f.Nombre)
	}
	ents, _ := os.ReadDir(filepath.Join(dir, dirImagenes))
	if len(ents) != 1 || ents[0].Name() != f.ID+".png" {
		t.Errorf("el archivo en disco debe llamarse por su ID, hay %v", ents)
	}
}

func TestBorradoLimpiaReferencias(t *testing.T) {
	a, _, _ := nuevo(t)
	f := agregar(t, a, TipoImagen, "hola.png", pngPrueba(t, 2, 2))
	c := guardar(t, a, Comando{Nombre: "Hola", Tipo: TipoRespuesta, Disparos: []string{"hola"}, Textos: []string{"¡Hola!"}, Imagenes: []string{f.ID}, Activo: true})
	if err := a.Borrar(f.ID); err != nil {
		t.Fatal(err)
	}
	for _, x := range a.Comandos() {
		if x.ID == c.ID && len(x.Imagenes) != 0 {
			t.Errorf("el comando todavía apunta a la imagen borrada: %v", x.Imagenes)
		}
	}
	if _, ok := a.Ruta(f.ID); ok {
		t.Error("la imagen borrada sigue en la biblioteca")
	}
}

func TestDisparos(t *testing.T) {
	a, _, rl := nuevo(t)
	guardar(t, a, Comando{Nombre: "Hola", Tipo: TipoRespuesta, Disparos: []string{"hola"}, Textos: []string{"¡Hola {nombre}!"}, Activo: true})
	guardar(t, a, Comando{Nombre: "Matar", Tipo: TipoAccion, Disparos: []string{"matar"}, ConPrefijo: true, Textos: []string{"{nombre} mató"}, Activo: true})

	disparan := func(texto string, prefijo bool) bool {
		rl.t = rl.t.Add(time.Minute) // sin antirrepetición
		_, ok := a.Resolver(Pedido{Texto: texto, ConPrefijo: prefijo, ChatID: chat(), UsuarioID: "1@s", Nombre: "A", EsGrupo: true})
		return ok
	}
	for _, caso := range []struct {
		texto string
		want  bool
	}{
		{"hola", true},
		{"Hola", true},
		{"hóla!", true},
		{"hola a todos", true},
		{"/hola", true},
		{"holaa", false},
		{"ahora hola", false},
		{"buenas hola", false},
		{"matar", false}, // con prefijo: sin "/" no dispara
		{"/matar", true}, // con prefijo
		{"/MATAR @x", true},
	} {
		if got := disparan(caso.texto, false); got != caso.want {
			t.Errorf("Resolver(%q) = %v, quiero %v", caso.texto, got, caso.want)
		}
	}
	largo := "hola " + strings.Repeat("x", 60)
	if disparan(largo, false) {
		t.Error("un mensaje de más de 60 caracteres no debe disparar sin prefijo")
	}
	if !disparan("/"+largo, false) {
		t.Error("con prefijo, un mensaje largo sí debe disparar")
	}
}

func TestChoquesYReservados(t *testing.T) {
	a, _, _ := nuevo(t)
	guardar(t, a, Comando{Nombre: "Uno", Tipo: TipoRespuesta, Disparos: []string{"hola"}, Textos: []string{"a"}, Activo: true})
	if _, err := a.Guardar(Comando{Nombre: "Dos", Tipo: TipoRespuesta, Disparos: []string{"¡HÓLA!"}, Textos: []string{"b"}, Activo: true}); err == nil {
		t.Error("dos comandos activos con el mismo disparo deben chocar")
	}
	guardar(t, a, Comando{Nombre: "Dos", Tipo: TipoRespuesta, Disparos: []string{"hola"}, Textos: []string{"b"}, Activo: false})

	a.Reservar([]string{"ayuda", "/menu"})
	if _, err := a.Guardar(Comando{Nombre: "Ayuda", Tipo: TipoRespuesta, Disparos: []string{"Ayuda"}, Textos: []string{"c"}, Activo: true}); err == nil {
		t.Error("un disparo reservado debe rechazarse")
	}
	if _, err := a.Guardar(Comando{Nombre: "Menu", Tipo: TipoRespuesta, Disparos: []string{"menu"}, Textos: []string{"d"}, Activo: true}); err == nil {
		t.Error("«/menu» reservado también reserva «menu» (sin barra)")
	}
	guardar(t, a, Comando{Nombre: "Otro", Tipo: TipoRespuesta, Disparos: []string{"chau"}, Textos: []string{"d"}, Activo: true})
	if got := a.Palabras(); strings.Join(got, ",") != "chau,hola" {
		t.Errorf("Palabras() = %v", got)
	}
}

func TestPlantillasYMenciones(t *testing.T) {
	a, _, _ := nuevo(t)
	g := agregar(t, a, TipoGif, "mata.gif", gifPrueba(t))
	guardar(t, a, Comando{
		Nombre: "Matar", Tipo: TipoAccion, Disparos: []string{"matar"}, PideObjetivo: true,
		Textos:           []string{"{nombre} mató a {objetivo} en {grupo}"},
		TextoSinObjetivo: "{nombre} se golpeó solo",
		Gifs:             []string{g.ID}, Activo: true,
	})
	r, ok := a.Resolver(Pedido{Texto: "/matar", UsuarioID: "111@s", Nombre: "Z", Objetivo: "222@s", NombreObjetivo: "Nico",
		Grupo: "Amigos", Bot: "Mica", ChatID: chat(), EsGrupo: true})
	if !ok {
		t.Fatal("debería responder")
	}
	if want := "@{1} mató a @{2} en Amigos"; r.Texto != want {
		t.Errorf("Texto = %q, quiero %q", r.Texto, want)
	}
	if strings.Join(r.Menciones, ",") != "111@s,222@s" {
		t.Errorf("Menciones = %v", r.Menciones)
	}
	if r.Tipo != RespuestaGif || !strings.HasSuffix(r.Ruta, ".mp4") {
		t.Errorf("la acción debe mandar el MP4 del GIF: %+v", r)
	}
}

func TestAccionSinObjetivo(t *testing.T) {
	a, _, _ := nuevo(t)
	g := agregar(t, a, TipoGif, "mata.gif", gifPrueba(t))
	guardar(t, a, Comando{
		Nombre: "Matar", Tipo: TipoAccion, Disparos: []string{"matar"}, PideObjetivo: true,
		Textos: []string{"{nombre} mató a {objetivo}"}, TextoSinObjetivo: "{nombre} se golpeó solo",
		Gifs: []string{g.ID}, Activo: true,
	})
	r, ok := a.Resolver(Pedido{Texto: "matar", UsuarioID: "111@s", Nombre: "Z", ChatID: chat(), EsGrupo: true})
	if !ok {
		t.Fatal("debería responder con el texto de sin objetivo")
	}
	if r.Texto != "@{1} se golpeó solo" || r.Tipo != RespuestaTexto || r.Ruta != "" {
		t.Errorf("respuesta sin objetivo = %+v", r)
	}
}

func TestTopeDe500Caracteres(t *testing.T) {
	s := strings.Repeat("a", 499) + "@{1}"
	if got := recortar(s); got != strings.Repeat("a", 499) {
		t.Errorf("recortar dejó %d caracteres o una mención partida", len([]rune(got)))
	}
}

func TestAntirrepeticion(t *testing.T) {
	a, _, rl := nuevo(t)
	guardar(t, a, Comando{Nombre: "Hola", Tipo: TipoRespuesta, Disparos: []string{"hola"}, Textos: []string{"¡Hola!"}, EsperaSegundos: 5, Activo: true})
	c := "grupo-1"
	p := Pedido{Texto: "hola", ChatID: c, EsGrupo: true}
	if _, ok := a.Resolver(p); !ok {
		t.Fatal("la primera vez debe responder")
	}
	if _, ok := a.Resolver(p); ok {
		t.Error("dentro de la espera no debe repetir en el mismo chat")
	}
	if _, ok := a.Resolver(Pedido{Texto: "hola", ChatID: "grupo-2", EsGrupo: true}); !ok {
		t.Error("otro chat sí debe recibir la respuesta")
	}
	rl.t = rl.t.Add(6 * time.Second)
	if _, ok := a.Resolver(p); !ok {
		t.Error("pasada la espera debe volver a responder")
	}
}

func TestBienvenidaConTope(t *testing.T) {
	a, _, rl := nuevo(t)
	guardar(t, a, Comando{Nombre: "Bienvenida", Tipo: TipoRespuesta, AlEntrar: true, Textos: []string{"Bienvenido {nombre} a {grupo}"}, Activo: true})
	entra := func(grupo string) (Respuesta, bool) {
		return a.Resolver(Pedido{Evento: EventoEntrar, UsuarioID: "9@s", Nombre: "Nuevo", Grupo: "G", ChatID: grupo, EsGrupo: true})
	}
	r, ok := entra("g1")
	if !ok || r.Texto != "Bienvenido @{1} a G" {
		t.Fatalf("bienvenida = %+v, %v", r, ok)
	}
	if _, ok := entra("g1"); ok {
		t.Error("dos bienvenidas en el mismo grupo dentro de 10 s no deben pasar")
	}
	if _, ok := entra("g2"); !ok {
		t.Error("otro grupo sí debe tener su bienvenida")
	}
	rl.t = rl.t.Add(10 * time.Second)
	if _, ok := entra("g1"); !ok {
		t.Error("pasados 10 s, el grupo 1 debe poder dar otra bienvenida")
	}
	if _, ok := a.Resolver(Pedido{Evento: EventoSalir, ChatID: "g1", EsGrupo: true}); ok {
		t.Error("sin comando de salida no debe responder")
	}
}

func TestElegirAlAzarRepartido(t *testing.T) {
	a, _, _ := nuevo(t)
	guardar(t, a, Comando{Nombre: "Tres", Tipo: TipoRespuesta, Disparos: []string{"tres"}, Textos: []string{"uno", "dos", "tres"}, Activo: true})
	cuenta := map[string]int{}
	for i := 0; i < 300; i++ {
		r, ok := a.Resolver(Pedido{Texto: "tres", ChatID: chat(), EsGrupo: true})
		if !ok {
			t.Fatal("no respondió")
		}
		cuenta[r.Texto]++
	}
	for _, txt := range []string{"uno", "dos", "tres"} {
		if cuenta[txt] < 50 {
			t.Errorf("reparto poco parejo: %v", cuenta)
			break
		}
	}
}

func TestValidacionDeComandos(t *testing.T) {
	a, _, _ := nuevo(t)
	casos := map[string]Comando{
		"sin nombre":              {Tipo: TipoRespuesta, Disparos: []string{"a"}, Textos: []string{"x"}},
		"tipo raro":               {Nombre: "n", Tipo: "magia", Disparos: []string{"a"}, Textos: []string{"x"}},
		"sin disparos":            {Nombre: "n", Tipo: TipoRespuesta, Textos: []string{"x"}},
		"disparo de 4":            {Nombre: "n", Tipo: TipoRespuesta, Disparos: []string{"uno dos tres cuatro"}, Textos: []string{"x"}},
		"placeholder falso":       {Nombre: "n", Tipo: TipoRespuesta, Disparos: []string{"a"}, Textos: []string{"hola {perro}"}},
		"accion sin frase":        {Nombre: "n", Tipo: TipoAccion, Disparos: []string{"a"}, Gifs: []string{}},
		"respuesta vacia":         {Nombre: "n", Tipo: TipoRespuesta, Disparos: []string{"a"}},
		"espera negativa":         {Nombre: "n", Tipo: TipoRespuesta, Disparos: []string{"a"}, Textos: []string{"x"}, EsperaSegundos: -1},
		"pide objetivo sin texto": {Nombre: "n", Tipo: TipoAccion, Disparos: []string{"a"}, Textos: []string{"x"}, PideObjetivo: true},
	}
	for nombre, c := range casos {
		if _, err := a.Guardar(c); err == nil {
			t.Errorf("%s: debería rechazarse", nombre)
		}
	}
	n := guardar(t, a, Comando{Nombre: "Ok", Tipo: TipoRespuesta, Disparos: []string{"a"}, Textos: []string{"x"}})
	if n.EsperaSegundos != 5 || n.ID == "" || n.Activo {
		t.Errorf("valores por defecto: %+v", n)
	}
}

func TestBorrarComando(t *testing.T) {
	a, _, _ := nuevo(t)
	c := guardar(t, a, Comando{Nombre: "Tmp", Tipo: TipoRespuesta, Disparos: []string{"tmp"}, Textos: []string{"x"}})
	if err := a.BorrarComando(c.ID); err != nil {
		t.Fatal(err)
	}
	if err := a.BorrarComando(c.ID); err == nil {
		t.Error("borrar dos veces debe avisar")
	}
}

func TestGuardadoAtomicoYRecarga(t *testing.T) {
	a, dir, _ := nuevo(t)
	guardar(t, a, Comando{Nombre: "Tmp", Tipo: TipoRespuesta, Disparos: []string{"tmp"}, Textos: []string{"x"}})
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("quedó un temporal: %s", e.Name())
		}
	}
	manual := `{
  "version": 1,
  "comandos": [
    {"id": "manual", "nombre": "Manual", "tipo": "respuesta", "disparos": ["manual"], "textos": ["hecho a mano"], "activo": true}
  ]
}`
	if err := os.WriteFile(filepath.Join(dir, archivoComandos), []byte(manual), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.Recargar(); err != nil {
		t.Fatalf("Recargar: %v", err)
	}
	if got := a.Palabras(); strings.Join(got, ",") != "manual" {
		t.Errorf("después de recargar, Palabras() = %v", got)
	}
	r, ok := a.Resolver(Pedido{Texto: "manual", ChatID: chat(), EsGrupo: true})
	if !ok || r.Texto != "hecho a mano" {
		t.Errorf("el comando editado a mano no responde: %+v", r)
	}
}

func TestJSONRoto(t *testing.T) {
	a, dir, _ := nuevo(t)
	guardar(t, a, Comando{Nombre: "Bueno", Tipo: TipoRespuesta, Disparos: []string{"bueno"}, Textos: []string{"x"}, Activo: true})
	ruta := filepath.Join(dir, archivoComandos)
	roto := []byte(`{"comandos": [ {"nombre": `)
	if err := os.WriteFile(ruta, roto, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.Recargar(); err == nil {
		t.Fatal("Recargar con JSON roto debe devolver error")
	}
	if _, err := a.Guardar(Comando{Nombre: "Otro", Tipo: TipoRespuesta, Disparos: []string{"otro"}, Textos: []string{"y"}}); err == nil {
		t.Error("con JSON roto no se debe guardar nada")
	}
	if got, _ := os.ReadFile(ruta); string(got) != string(roto) {
		t.Error("el archivo roto fue modificado")
	}
	if _, ok := a.Resolver(Pedido{Texto: "bueno", ChatID: chat(), EsGrupo: true}); !ok {
		t.Error("el almacén debería seguir respondiendo con lo último bueno")
	}
	if err := os.WriteFile(ruta, []byte(`{"version":1,"comandos":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.Recargar(); err != nil {
		t.Fatalf("tras corregir el archivo, Recargar debe andar: %v", err)
	}
	if _, err := a.Guardar(Comando{Nombre: "Otro", Tipo: TipoRespuesta, Disparos: []string{"otro"}, Textos: []string{"y"}}); err != nil {
		t.Errorf("después de recargar debería poder guardar: %v", err)
	}
}

func TestAbrirConJSONRoto(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, archivoComandos), []byte("no es json"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := Abrir(dir, nil)
	if err == nil {
		t.Fatal("Abrir con JSON roto debe informar el error")
	}
	if a == nil {
		t.Fatal("el almacén igual debe devolverse para no tumbar el bot")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, archivoComandos)); string(got) != "no es json" {
		t.Error("Abrir no debe pisar el archivo roto")
	}
}

func TestExportarEImportar(t *testing.T) {
	a1, _, _ := nuevo(t)
	img := agregar(t, a1, TipoImagen, "hola.png", pngPrueba(t, 5, 4))
	gif := agregar(t, a1, TipoGif, "mata.gif", gifPrueba(t))
	c := guardar(t, a1, Comando{Nombre: "Hola", Tipo: TipoRespuesta, Disparos: []string{"hola"}, Textos: []string{"¡Hola!"}, Imagenes: []string{img.ID}, Activo: true})
	g := guardar(t, a1, Comando{Nombre: "Matar", Tipo: TipoAccion, Disparos: []string{"matar"}, PideObjetivo: true, Textos: []string{"{nombre} mató a {objetivo}"}, TextoSinObjetivo: "Nadie", Gifs: []string{gif.ID}, Activo: true})

	var buf bytes.Buffer
	if err := a1.Exportar(&buf); err != nil {
		t.Fatalf("Exportar: %v", err)
	}

	a2, _, _ := nuevo(t)
	if err := a2.Importar(bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatalf("Importar: %v", err)
	}
	cmds := a2.Comandos()
	if len(cmds) != len(a1.Comandos()) {
		t.Fatalf("después de importar hay %d comandos, quiero %d", len(cmds), len(a1.Comandos()))
	}
	encontrado := map[string]bool{}
	for _, x := range cmds {
		encontrado[x.ID] = true
	}
	if !encontrado[c.ID] || !encontrado[g.ID] {
		t.Errorf("los IDs de los comandos no se conservaron: %v", encontrado)
	}
	arch := a2.Archivos("")
	if len(arch) != 2 {
		t.Fatalf("biblioteca importada: %d archivos", len(arch))
	}
	if ruta, ok := a2.Ruta(img.ID); !ok {
		t.Error("la imagen importada no está")
	} else if _, err := os.Stat(ruta); err != nil {
		t.Errorf("la imagen importada no está en disco: %v", err)
	}
	if r, ok := a2.Resolver(Pedido{Texto: "matar", UsuarioID: "1@s", Objetivo: "2@s", ChatID: chat(), EsGrupo: true}); !ok || r.Tipo != RespuestaGif {
		t.Errorf("el GIF importado no responde: %+v %v", r, ok)
	}
}

func TestImportarRespetaCupos(t *testing.T) {
	a1, _, _ := nuevo(t)
	agregar(t, a1, TipoImagen, "a.png", pngPrueba(t, 1, 1))
	agregar(t, a1, TipoImagen, "b.png", pngPrueba(t, 2, 2))
	var buf bytes.Buffer
	if err := a1.Exportar(&buf); err != nil {
		t.Fatal(err)
	}
	a2, _, _ := nuevo(t)
	a2.lim.MaxImagenes = 1
	if err := a2.Importar(bytes.NewReader(buf.Bytes())); err == nil {
		t.Error("una exportación con más imágenes que el cupo debe rechazarse")
	}
}

// zipCon arma un zip con las entradas dadas (nombre -> contenido).
func zipCon(t *testing.T, entradas map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for nombre, contenido := range entradas {
		w, err := zw.Create(nombre)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(contenido)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestZipMalicioso(t *testing.T) {
	const jsonVacio = `{"version":1,"comandos":[]}`
	casos := map[string]map[string]string{
		"zip slip": {
			"comandos.json": jsonVacio,
			"archivos.json": jsonVacio,
			"../evil.json":  "x",
		},
		"ruta absoluta": {"/etc/passwd": "x", "comandos.json": jsonVacio},
		"carpeta extra": {"imagenes/../../x.jpg": "x", "comandos.json": jsonVacio, "archivos.json": jsonVacio},
		"archivo extra": {"comandos.json": jsonVacio, "archivos.json": jsonVacio, "otra.txt": "x"},
		"falta el JSON": {"archivos.json": jsonVacio},
		"exe como jpg": {
			"comandos.json": jsonVacio,
			"archivos.json": `{"version":1,"archivos":[{"id":"0123456789abcdef0123456789abcdef","nombre":"x","tipo":"imagen","formato":"jpg","subido":"2026-01-01T00:00:00Z"}]}`,
			"imagenes/0123456789abcdef0123456789abcdef.jpg": "MZ\x90\x00 no soy una foto",
		},
	}
	for nombre, entradas := range casos {
		a, dir, _ := nuevo(t)
		if err := a.Importar(bytes.NewReader(zipCon(t, entradas))); err == nil {
			t.Errorf("%s: debió rechazarse", nombre)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "evil.json")); err == nil {
			t.Errorf("%s: se escribió fuera de la carpeta", nombre)
		}
	}
	a, _, _ := nuevo(t)
	if err := a.Importar(strings.NewReader("esto no es un zip")); err == nil {
		t.Error("algo que no es zip debe rechazarse")
	}
}

func TestConcurrencia(t *testing.T) {
	a, _, _ := nuevo(t)
	base := guardar(t, a, Comando{Nombre: "Base", Tipo: TipoRespuesta, Disparos: []string{"hola"}, Textos: []string{"¡Hola!"}, Activo: true})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				a.Resolver(Pedido{Texto: "hola", ChatID: fmt.Sprintf("c%d-%d", i, j), EsGrupo: true})
				a.Comandos()
				a.Archivos("")
				a.Palabras()
				if j%5 == 0 {
					_, _ = a.Guardar(Comando{ID: base.ID, Nombre: "Base", Tipo: TipoRespuesta, Disparos: []string{"hola"}, Textos: []string{fmt.Sprintf("¡Hola %d!", j)}, Activo: true})
				}
			}
		}(i)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			_, _ = a.Agregar(context.Background(), TipoImagen, "c.png", bytes.NewReader(pngPrueba(t, 1, 1)))
		}
	}()
	wg.Wait()
	if n := len(a.Archivos(TipoImagen)); n != 5 {
		t.Errorf("hay %d imágenes tras 5 subidas", n)
	}
}
