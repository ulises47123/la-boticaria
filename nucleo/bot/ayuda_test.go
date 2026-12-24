package bot

import (
	"bytes"
	"context"
	"image"
	"image/color/palette"
	"image/gif"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/propios"
)

// iaFalsa es el asistente de /mica para las pruebas (responde sin red).
type iaFalsa struct {
	nombre string
	activa bool
}

func (f iaFalsa) Responder(context.Context, string, string, string, string) (string, error) {
	return "respuesta de prueba", nil
}
func (f iaFalsa) ResponderConHerramientas(context.Context, string, string, string, string, []ia.Nota, []string) (ia.Respuesta, error) {
	return ia.Respuesta{Texto: "respuesta de prueba"}, nil
}
func (f iaFalsa) Activo() bool                                   { return f.activa }
func (f iaFalsa) Nombre() string                                 { return f.nombre }
func (f iaFalsa) Prompts() []ia.Prompt                           { return nil }
func (f iaFalsa) PromptActivo() string                           { return "" }
func (f iaFalsa) PromptDeChat(string) (string, bool)             { return "", false }
func (f iaFalsa) AsignarPromptChat(string, string, string) error { return nil }

// pngDeAyuda y gifDeAyuda son archivos válidos para subir a la biblioteca de propios.
func pngDeAyuda(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func gifDeAyuda(t *testing.T) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 3, 3), palette.Plan9)
	var b bytes.Buffer
	if err := gif.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// botAyuda arma un bot con dobles, la configuración de ayuda dada (guardada en una carpeta nueva) y los
// comandos propios, juegos e IA que se pasen (pueden ser nil).
func botAyuda(t *testing.T, d *dobleExt, cfg Config, ac ayuda.Configuracion, p *propios.Almacen, j *juegos.Motor, ia Asistente) *Bot {
	t.Helper()
	if cfg.Responder == "" {
		cfg.Responder = ResponderTodos
	}
	almacen, err := ayuda.Abrir(t.TempDir())
	if err != nil {
		t.Fatalf("ayuda.Abrir: %v", err)
	}
	if err := almacen.Guardar(ac); err != nil {
		t.Fatalf("ayuda.Guardar: %v", err)
	}
	return Nuevo(Opciones{
		Enviador:         d,
		Config:           cfg,
		Reloj:            func() time.Time { return ahora },
		Propios:          p,
		Juegos:           j,
		IA:               ia,
		Ayuda:            almacen,
		Version:          "1.2.0",
		UmbralReaccion:   -1,
		IntervaloEdicion: -1,
	})
}

// textoEnviado devuelve el último texto (o pie de texto con menciones) que el bot mandó.
func textoEnviado(lista []string) (string, bool) {
	for i := len(lista) - 1; i >= 0; i-- {
		l := lista[i]
		if strings.HasPrefix(l, "mencion:") {
			t := strings.TrimPrefix(l, "mencion:")
			if j := strings.LastIndex(t, "|"); j >= 0 {
				t = t[:j]
			}
			return t, true
		}
		if strings.HasPrefix(l, "texto:") {
			return strings.TrimPrefix(l, "texto:"), true
		}
	}
	return "", false
}

// textosDeComando saca de la ayuda los textos que el usuario debe escribir: cada línea de comando
// (con el prefijo) y cada alias separado por " · ". Quita el uso (<enlace>) y la descripción de categoría.
func textosDeComando(texto, prefijo string) []string {
	var out []string
	for _, linea := range strings.Split(texto, "\n") {
		l := strings.TrimSpace(linea)
		if !strings.HasPrefix(strings.Trim(l, "`"), prefijo) {
			continue
		}
		for _, parte := range strings.Split(l, " · ") {
			parte = strings.Trim(strings.TrimSpace(parte), "`")
			if i := strings.Index(parte, " <"); i >= 0 {
				parte = parte[:i]
			}
			if i := strings.Index(parte, " —"); i >= 0 {
				parte = parte[:i]
			}
			out = append(out, strings.TrimSpace(parte))
		}
	}
	return out
}

// registroDe cuenta las entradas del registro de un comando (por nombre) y devuelve la última.
func registroDe(b *Bot, comando string) []Entrada {
	var out []Entrada
	for _, e := range b.Registro().Ultimas(0) {
		if e.Comando == comando {
			out = append(out, e)
		}
	}
	return out
}

func TestAyudaSinBannerUnSoloTexto(t *testing.T) {
	d := nuevoDobleExt()
	b := botAyuda(t, d, Config{}, ayuda.Predeterminada(), nil, nil, nil)
	correr(b, mensajeDeExt(otro, otro, "a1", texto("/ayuda")))
	lista := d.lista()
	if registroContiene(lista, "mencion:") != 1 || registroContiene(lista, "imagen:") != 0 || registroContiene(lista, "gif:") != 0 {
		t.Fatalf("sin banner debe ir un solo mensaje de texto: %v", lista)
	}
	texto, _ := textoEnviado(lista)
	if !strings.Contains(texto, ayuda.Estilizar("Ayuda de La Boticaria", "sans_negrita")) {
		t.Errorf("falta el título: %q", texto)
	}
	if r := registroDe(b, "ayuda"); len(r) != 1 || r[0].Resultado != "ok" || r[0].Detalle != "" {
		t.Errorf("registro de /ayuda = %+v", r)
	}
}

func TestAyudaConImagenEnUnSoloMensaje(t *testing.T) {
	p := almacenPrueba(t, nil)
	img, err := p.Agregar(context.Background(), propios.TipoImagen, "banner.png", bytes.NewReader(pngDeAyuda(t)))
	if err != nil {
		t.Fatalf("subir imagen: %v", err)
	}
	ac := ayuda.Predeterminada()
	ac.Banner = ayuda.Banner{Tipo: "imagen", Archivo: img.ID}
	ac.LimiteCaracteres = 900 // entra como pie
	d := nuevoDobleExt()
	b := botAyuda(t, d, Config{}, ac, p, nil, nil)
	correr(b, mensajeDeExt(otro, otro, "a2", texto("/ayuda")))
	lista := d.lista()
	if len(lista) != 1 || registroContiene(lista, "imagen:") != 1 {
		t.Fatalf("con imagen debe ir una sola imagen con pie: %v", lista)
	}
	if !strings.Contains(lista[0], "image/png") || !strings.Contains(lista[0], "Versión: 1.2.0") {
		t.Errorf("la imagen no lleva el texto de ayuda como pie: %q", lista[0])
	}
	if r := registroDe(b, "ayuda"); len(r) != 1 || r[0].Resultado != "ok" || r[0].Detalle != "" {
		t.Errorf("registro = %+v", r)
	}
}

func TestAyudaConGifEnUnSoloMensaje(t *testing.T) {
	p := almacenPrueba(t, func(_ context.Context, _, destino string) error {
		return os.WriteFile(destino, []byte("MP4DEAYUDA"), 0o644)
	})
	g, err := p.Agregar(context.Background(), propios.TipoGif, "anim.gif", bytes.NewReader(gifDeAyuda(t)))
	if err != nil {
		t.Fatalf("subir GIF: %v", err)
	}
	ac := ayuda.Predeterminada()
	ac.Banner = ayuda.Banner{Tipo: "gif", Archivo: g.ID}
	ac.LimiteCaracteres = 900 // entra como pie
	d := nuevoDobleExt()
	b := botAyuda(t, d, Config{}, ac, p, nil, nil)
	correr(b, mensajeDeExt(otro, otro, "a3", texto("/ayuda")))
	lista := d.lista()
	if len(lista) != 1 || registroContiene(lista, "gif:") != 1 {
		t.Fatalf("con GIF debe ir un solo GIF con pie: %v", lista)
	}
	if !strings.Contains(lista[0], "MP4DEAYUDA") || !strings.Contains(lista[0], "Versión: 1.2.0") {
		t.Errorf("el GIF no es el MP4 con el texto de ayuda: %q", lista[0])
	}
}

func TestAyudaBannerBorradoSoloTexto(t *testing.T) {
	ac := ayuda.Predeterminada()
	ac.Banner = ayuda.Banner{Tipo: "imagen", Archivo: "fantasma"}
	d := nuevoDobleExt()
	b := botAyuda(t, d, Config{}, ac, almacenPrueba(t, nil), nil, nil)
	correr(b, mensajeDeExt(otro, otro, "a4", texto("/ayuda")))
	lista := d.lista()
	if len(lista) != 1 || registroContiene(lista, "mencion:") != 1 {
		t.Fatalf("con el banner borrado debe ir solo el texto: %v", lista)
	}
	r := registroDe(b, "ayuda")
	if len(r) != 1 || r[0].Resultado != "ok" || !strings.Contains(r[0].Detalle, "fantasma") {
		t.Errorf("el registro debe anotar el banner que faltó: %+v", r)
	}
}

func TestAyudaApagadaPausaYChatNoPermitido(t *testing.T) {
	ac := ayuda.Predeterminada()
	ac.Activo = false
	d := nuevoDobleExt()
	apagada := botAyuda(t, d, Config{}, ac, nil, nil, nil)
	correr(apagada, mensajeDeExt(otro, otro, "b1", texto("/ayuda")))
	if len(d.lista()) != 0 || len(registroDe(apagada, "ayuda")) != 0 {
		t.Fatalf("con la ayuda apagada respondió: %v", d.lista())
	}

	d = nuevoDobleExt()
	pausada := botAyuda(t, d, Config{Pausado: true}, ayuda.Predeterminada(), nil, nil, nil)
	correr(pausada, mensajeDeExt(otro, otro, "b2", texto("/ayuda")))
	if len(d.lista()) != 0 {
		t.Fatalf("con el bot en pausa respondió: %v", d.lista())
	}

	d = nuevoDobleExt()
	lista := botAyuda(t, d, Config{Responder: ResponderLista, Permitidos: []string{grupo.String()}}, ayuda.Predeterminada(), nil, nil, nil)
	correr(lista, mensajeDeExt(otro, otro, "b3", texto("/ayuda")))
	if len(d.lista()) != 0 {
		t.Fatalf("un chat no permitido recibió la ayuda: %v", d.lista())
	}
}

func TestAyudaCategoriaYNombreVisible(t *testing.T) {
	d := nuevoDobleExt()
	d.info = &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{{JID: otro}, {JID: yo, IsAdmin: true}}}
	cfg := Config{Comandos: map[string]bool{"saldo": true, "crimen": true}}
	apagados := botAyuda(t, d, Config{JuegosActivos: false, Comandos: cfg.Comandos}, ayuda.Predeterminada(), nil, juegosPrueba(t), nil)
	correr(apagados, mensajeDeExt(grupo, otro, "c1", texto("/ayuda juegos")))
	salida, _ := textoEnviado(d.lista())
	if strings.Contains(salida, "Juegos") || !strings.Contains(salida, "Básicos") {
		t.Fatalf("con juegos apagados, /ayuda juegos debe dar la vista general: %q", salida)
	}

	d = nuevoDobleExt()
	d.info = &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{{JID: otro}, {JID: yo, IsAdmin: true}}}
	encendidos := botAyuda(t, d, Config{JuegosActivos: true, Comandos: cfg.Comandos}, ayuda.Predeterminada(), nil, juegosPrueba(t), nil)
	correr(encendidos, mensajeDeExt(grupo, otro, "c2", texto("/ayuda juegos")))
	salida, _ = textoEnviado(d.lista())
	if !strings.Contains(salida, "*Juegos*") || !strings.Contains(salida, "/crimen") || strings.Contains(salida, "/saldo") {
		t.Errorf("/ayuda juegos debe mostrar solo Juegos: %q", salida)
	}

	correr(encendidos, mensajeDeExt(grupo, otro, "c3", texto("/ayuda Economía")))
	salida, _ = textoEnviado(d.lista())
	if strings.Contains(salida, "*Juegos*") || !strings.Contains(salida, "/saldo") {
		t.Errorf("/ayuda Economía (con acento) debe mostrar la categoría Economía: %q", salida)
	}
}

func TestAyudaAdminYBotOnOff(t *testing.T) {
	d := nuevoDobleExt()
	// límite amplio: acá se prueba quién ve cada comando, no el recorte
	ac := ayuda.Predeterminada()
	ac.LimiteCaracteres = 4000
	b := botAyuda(t, d, Config{}, ac, nil, nil, nil)
	correr(b, mensajeDeExt(otro, otro, "d1", texto("/ayuda")))
	if t1, _ := textoEnviado(d.lista()); strings.Contains(t1, "/bot off") {
		t.Fatalf("a quien no es admin no se le muestra /bot off: %q", t1)
	} else if strings.Contains(t1, "/canal") || !strings.Contains(t1, "/z [borrar]") || !strings.Contains(t1, "/zz") {
		t.Fatalf("lista de quien no es admin (con .z y .zz, sin .canal): %q", t1)
	}
	correr(b, mensajeDeExt(otro, otro, "d2", texto("/bot off")))
	if b.Pausado() || len(registroDe(b, "bot")) != 0 {
		t.Fatal("/bot off de quien no es admin no debe hacer nada")
	}

	correr(b, evento(otro, "d3", texto("/ayuda"), true))
	if t2, _ := textoEnviado(d.lista()); !strings.Contains(t2, "/bot off") || !strings.Contains(t2, "/bot on") {
		t.Errorf("el dueño debe ver /bot on y /bot off: %q", t2)
	} else if !strings.Contains(t2, "/canal") {
		t.Errorf("el dueño debe ver .canal: %q", t2)
	}
	correr(b, evento(otro, "d4", texto("/bot off"), true))
	if !b.Pausado() {
		t.Fatal("el dueño no pudo pausar el bot")
	}
	antes := len(d.lista())
	correr(b, evento(otro, "d5", texto("/ayuda"), true))
	if len(d.lista()) != antes {
		t.Error("con el bot en pausa, /ayuda no debe responder")
	}
	correr(b, evento(otro, "d6", texto("/bot on"), true))
	if b.Pausado() {
		t.Error("/bot on no encendió el bot")
	}
}

func TestAyudaSinIANoListaMica(t *testing.T) {
	d := nuevoDobleExt()
	b := botAyuda(t, d, Config{}, ayuda.Predeterminada(), nil, nil, iaFalsa{nombre: "Ulises", activa: false})
	for _, c := range b.ComandosAyuda(true, true) {
		if c.Nombre == "ulises" || c.Nombre == "mica" {
			t.Fatalf("con la IA apagada no debe listarse %q", c.Nombre)
		}
	}
	b = botAyuda(t, d, Config{}, ayuda.Predeterminada(), nil, nil, iaFalsa{nombre: "Ulises", activa: true})
	var hay bool
	for _, c := range b.ComandosAyuda(false, false) {
		if c.Nombre == "ulises" && c.Descripcion == "Pregúntale algo a Ulises. También puede: anotar, buscar música, hacer stickers y bajar links si se lo pedís." && len(c.Alias) == 1 && c.Alias[0] == "mica" {
			hay = true
		}
	}
	if !hay {
		t.Error("con la IA encendida, debe listarse el nombre del asistente con su descripción")
	}
}

// TestAyudaListaSoloLoQueResponde es la prueba obligatoria: cada comando que aparece en el texto de .ayuda
// (con sus alias) pasa por el despachador y produce respuesta; los comandos apagados no aparecen y no
// responden; los de solo administradores solo aparecen para el dueño.
func TestAyudaListaSoloLoQueResponde(t *testing.T) {
	d := nuevoDobleExt()
	d.info = &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{{JID: otro}, {JID: yo, IsAdmin: true}}}
	cfg := Config{JuegosActivos: true, AvanzadasActivas: true, Reacciones: ReaccionesPorDefecto(),
		Comandos: map[string]bool{"sticker": false, "saldo": false}}
	for _, i := range juegos.Lista() {
		if i.ID != "saldo" {
			cfg.Comandos[i.ID] = true
		}
	}
	p := almacenPrueba(t, nil)
	if _, err := p.Guardar(propios.Comando{Nombre: "Hola", Disparos: []string{"hola"}, Textos: []string{"Hola {nombre}!"}, ConPrefijo: true, Activo: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Guardar(propios.Comando{Nombre: "Gracias", Disparos: []string{"gracias"}, Textos: []string{"De nada"}, Activo: true}); err != nil {
		t.Fatal(err)
	}
	ac := ayuda.Predeterminada()
	ac.Alias = "todos"
	ac.LimiteCaracteres = 4000
	b := botAyuda(t, d, cfg, ac, p, juegosPrueba(t), iaFalsa{nombre: "Ulises", activa: true})

	// El dueño pide la ayuda en el grupo.
	correr(b, evento(grupo, "e0", texto("/ayuda"), true))
	ayudaDueno, ok := textoEnviado(d.lista())
	if !ok {
		t.Fatal("el dueño no recibió la ayuda")
	}
	textos := textosDeComando(ayudaDueno, "/")
	if len(textos) < 30 {
		t.Fatalf("la lista tiene muy pocos comandos (%d): %q", len(textos), ayudaDueno)
	}
	for _, c := range []string{"/s", "/sticker", "/saldo", "/bot off", "/botoff", "/ulises", "/mica", "/hola", "/help"} {
		if c == "/s" || c == "/sticker" || c == "/saldo" {
			for _, l := range textos {
				if l == c {
					t.Errorf("el comando apagado %s aparece en la ayuda", c)
				}
			}
			continue
		}
		if !contieneTexto(textos, c) {
			t.Errorf("falta %s en la ayuda del dueño", c)
		}
	}
	if strings.Contains(ayudaDueno, "/gracias") {
		t.Error("un comando propio sin prefijo no debe listarse")
	}

	for i, cmd := range textos {
		if strings.HasPrefix(cmd, "/bot") {
			continue // /bot off pausa el bot: se prueba aparte
		}
		antesReg, antesMsg := len(b.Registro().Ultimas(0)), len(d.lista())
		correr(b, evento(grupo, "x"+string(rune('a'+i%26))+cmd, texto(cmd), true))
		if len(b.Registro().Ultimas(0)) == antesReg && len(d.lista()) == antesMsg {
			t.Errorf("%q aparece en la ayuda pero no responde", cmd)
		}
	}

	// Lo apagado no responde (ni aparece, arriba).
	antes := len(b.Registro().Ultimas(0))
	correr(b, evento(grupo, "s1", texto("/saldo"), true), evento(grupo, "s2", texto("/s"), true))
	if len(b.Registro().Ultimas(0)) != antes {
		t.Error("un comando apagado respondió")
	}

	// Otro miembro del grupo: no ve /bot ni los de administradores, y /bot off no hace nada.
	correr(b, mensajeDeExt(grupo, otro, "m1", texto("/ayuda")))
	ayudaMiembro, _ := textoEnviado(d.lista())
	if strings.Contains(ayudaMiembro, "/bot off") || strings.Contains(ayudaMiembro, "/kill") || strings.Contains(ayudaMiembro, "/admitir") {
		t.Errorf("un miembro no admin ve comandos de administrador: %q", ayudaMiembro)
	}
	if !strings.Contains(ayudaMiembro, "/ulises") {
		t.Error("un miembro debe ver los comandos de uso general")
	}
	correr(b, mensajeDeExt(grupo, otro, "m2", texto("/bot off")))
	if b.Pausado() {
		t.Fatal("/bot off de un miembro pausó el bot")
	}

	// El dueño pausa y /bot on lo vuelve a encender.
	correr(b, evento(grupo, "p1", texto("/bot off"), true))
	antes = len(d.lista())
	correr(b, evento(grupo, "p2", texto("/ayuda"), true))
	if len(d.lista()) != antes {
		t.Error("con el bot en pausa no debe responder /ayuda")
	}
	correr(b, evento(grupo, "p3", texto("/bot on"), true))
	if b.Pausado() {
		t.Error("/bot on no encendió el bot")
	}
}

func contieneTexto(lista []string, buscado string) bool {
	for _, l := range lista {
		if l == buscado {
			return true
		}
	}
	return false
}

// Con otros prefijos, .ayuda responde a cada uno y la lista muestra el primero configurado.
func TestAyudaConOtrosPrefijos(t *testing.T) {
	d := nuevoDobleExt()
	b := botAyuda(t, d, Config{Prefijos: []string{"#", "¿"}}, ayuda.Predeterminada(), nil, nil, nil)
	correr(b, mensajeDeExt(otro, otro, "pf1", texto("#ayuda")), mensajeDeExt(otro, otro, "pf2", texto("¿help")))
	if registroContiene(d.lista(), "mencion:") != 2 {
		t.Fatalf("con los prefijos # y ¿ debe responder dos veces: %v", d.lista())
	}
	if t1, _ := textoEnviado(d.lista()); !strings.Contains(t1, "#ayuda") || strings.Contains(t1, "/s ") {
		t.Errorf("la lista debe usar el primer prefijo (#): %q", t1)
	}
}
