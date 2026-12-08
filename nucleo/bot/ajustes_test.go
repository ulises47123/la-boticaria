package bot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// Con "todos" responde en cualquier chat, de cualquier persona.
func TestModoTodosResponde(t *testing.T) {
	casos := map[string]*events.Message{
		"de otra persona":            evento(otro, "T1", texto("/s hola"), false),
		"en un grupo":                evento(grupo, "T2", texto("/s hola"), false),
		"mensaje propio a otro chat": evento(otro, "T3", texto("/s hola"), true),
	}
	for nombre, e := range casos {
		t.Run(nombre, func(t *testing.T) {
			g := &grabador{ident: []types.JID{yo, yoLID}}
			b := Nuevo(Opciones{
				Enviador:  g,
				Conversor: &convFake{g: g},
				Config:    Config{Responder: ResponderTodos},
				Reloj:     func() time.Time { return ahora },
			})
			correr(b, e)
			if len(g.lista()) == 0 {
				t.Fatal("en modo todos debía responder")
			}
		})
	}
}

// Con "lista" solo responde en los chats de Permitidos; "solo_yo" solo en el chat propio.
func TestModosListaYSoloYo(t *testing.T) {
	// lista: el chat permitido responde aunque lo escriba otra persona
	g := &grabador{ident: []types.JID{yo, yoLID}}
	b := Nuevo(Opciones{
		Enviador:  g,
		Conversor: &convFake{g: g},
		Config:    Config{Responder: ResponderLista, Permitidos: []string{grupo.String()}},
		Reloj:     func() time.Time { return ahora },
	})
	correr(b, evento(otro, "L1", texto("/s hola"), false))
	if len(g.lista()) != 0 {
		t.Fatalf("lista: un chat fuera de la lista no debía responder: %v", g.lista())
	}
	correr(b, evento(grupo, "L2", texto("/s hola"), false))
	if len(g.lista()) == 0 {
		t.Fatal("lista: el chat de la lista debía responder")
	}

	// solo_yo: un chat de la lista no sirve si no es el chat propio
	g2 := &grabador{ident: []types.JID{yo, yoLID}}
	b2 := Nuevo(Opciones{
		Enviador:  g2,
		Conversor: &convFake{g: g2},
		Config:    Config{Responder: ResponderSoloYo, Permitidos: []string{grupo.String()}},
		Reloj:     func() time.Time { return ahora },
	})
	correr(b2, evento(grupo, "S1", texto("/s hola"), false))
	if len(g2.lista()) != 0 {
		t.Fatalf("solo_yo: no debía responder en un grupo: %v", g2.lista())
	}
	correr(b2, evento(yo, "S2", texto("/s hola"), true))
	if len(g2.lista()) == 0 {
		t.Fatal("solo_yo: debía responder en el chat consigo mismo")
	}
}

// Un comando apagado se ignora en silencio: sin respuesta, sin registro; los demás siguen.
func TestComandoApagadoSeIgnora(t *testing.T) {
	g := &grabador{ident: []types.JID{yo, yoLID}}
	b := Nuevo(Opciones{
		Enviador:  g,
		Conversor: &convFake{g: g},
		Config:    Config{Responder: ResponderTodos, Comandos: map[string]bool{"sticker": false}},
		Reloj:     func() time.Time { return ahora },
	})
	correr(b, evento(otro, "C1", texto("/s hola"), false))
	if len(g.lista()) != 0 {
		t.Fatalf("/s apagado no debía hacer nada: %v", g.lista())
	}
	if n := len(b.Registro().Ultimas(10)); n != 0 {
		t.Fatalf("/s apagado no debía anotarse en el registro: %d", n)
	}
	correr(b, evento(otro, "C2", texto("/imagen"), false))
	if len(g.lista()) == 0 {
		t.Fatal("/imagen encendido debía responder (con el aviso de uso)")
	}
	ajustes := b.Ajustes()
	if ajustes.Comandos["sticker"] || !ajustes.Comandos["imagen"] {
		t.Fatalf("Ajustes.Comandos = %v", ajustes.Comandos)
	}
}

// Los prefijos configurados reemplazan a los de por defecto.
func TestPrefijosPersonalizados(t *testing.T) {
	g := &grabador{ident: []types.JID{yo, yoLID}}
	b := Nuevo(Opciones{
		Enviador:  g,
		Conversor: &convFake{g: g},
		Config:    Config{Responder: ResponderTodos, Prefijos: []string{"#"}},
		Reloj:     func() time.Time { return ahora },
	})
	correr(b, evento(otro, "P1", texto("/s hola"), false))
	if len(g.lista()) != 0 {
		t.Fatalf("con prefijo # no debía reconocer /s: %v", g.lista())
	}
	correr(b, evento(otro, "P2", texto("#s hola"), false))
	if len(g.lista()) == 0 {
		t.Fatal("con prefijo # debía reconocer #s")
	}
}

// Cambiar ajustes valida, guarda en config.json y pasa el paquete al conversor.
func TestCambiarAjustesGuardaYValida(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "config.json")
	g := &grabador{ident: []types.JID{yo, yoLID}}
	conv := &paqueteConv{convFake: convFake{g: g}}
	b := Nuevo(Opciones{Enviador: g, Conversor: conv, RutaConfig: ruta, Config: Config{Responder: ResponderSoloYo}})

	if err := b.CambiarAjustes(CambioAjustes{Responder: ptrStr("todos")}); err != nil {
		t.Fatalf("responder=todos: %v", err)
	}
	if err := b.CambiarAjustes(CambioAjustes{Responder: ptrStr("cualquiera")}); err == nil {
		t.Fatal("un modo inventado no debía aceptarse")
	}
	if err := b.CambiarAjustes(CambioAjustes{Prefijos: &[]string{"demasiado largo"}}); err == nil {
		t.Fatal("un prefijo largo no debía aceptarse")
	}
	if err := b.CambiarAjustes(CambioAjustes{Comandos: map[string]bool{"nada": true}}); err == nil {
		t.Fatal("un comando desconocido no debía aceptarse")
	}
	if err := b.CambiarAjustes(CambioAjustes{PaqueteNombre: ptrStr("Mi pack"), PaqueteAutor: ptrStr("Yo")}); err != nil {
		t.Fatalf("paquete: %v", err)
	}
	if conv.nombre != "Mi pack" || conv.autor != "Yo" {
		t.Fatalf("el conversor recibió %q/%q", conv.nombre, conv.autor)
	}
	if a := b.Ajustes(); a.Responder != "todos" || a.PaqueteNombre != "Mi pack" {
		t.Fatalf("ajustes tras cambiar: %+v", a)
	}

	c, err := CargarConfig(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if c.Responder != "todos" || c.PaqueteAutor != "Yo" {
		t.Fatalf("guardado: %+v", c)
	}
	// Los rechazados no cambiaron nada en disco ni en memoria.
	if _, err := os.Stat(ruta + ".tmp"); err == nil {
		t.Fatal("quedó un archivo temporal")
	}
}

// FijarPermitidos (el /permitidos de antes) guarda la configuración completa.
func TestFijarPermitidosNoPierdeAjustes(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "config.json")
	g := &grabador{ident: []types.JID{yo, yoLID}}
	b := Nuevo(Opciones{Enviador: g, RutaConfig: ruta, Config: Config{Responder: ResponderTodos, PaqueteNombre: "Pack"}})
	if err := b.FijarPermitidos([]string{grupo.String()}); err != nil {
		t.Fatal(err)
	}
	c, err := CargarConfig(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if c.Responder != "todos" || c.PaqueteNombre != "Pack" || len(c.Permitidos) != 1 {
		t.Fatalf("se perdieron ajustes: %+v", c)
	}
}

// Un config.json del formato viejo (solo "permitidos") pasa a "lista" o "solo_yo".
func TestMigracionFormatoViejo(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "config.json")
	if err := os.WriteFile(ruta, []byte(`{"permitidos":["120363000000000@g.us"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := CargarConfig(ruta)
	if err != nil || c.Responder != ResponderLista {
		t.Fatalf("con permitidos: %+v, %v", c, err)
	}
	if err := os.WriteFile(ruta, []byte(`{"permitidos":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err = CargarConfig(ruta)
	if err != nil || c.Responder != ResponderSoloYo {
		t.Fatalf("sin permitidos: %+v, %v", c, err)
	}
	// sin archivo, el valor por defecto que pida quien llama
	c, err = CargarConfigPorDefecto(filepath.Join(dir, "no-existe.json"), Config{Responder: ResponderTodos})
	if err != nil || c.Responder != ResponderTodos {
		t.Fatalf("sin archivo: %+v, %v", c, err)
	}
}

// paqueteConv es un conversor de prueba que recuerda el paquete fijado.
type paqueteConv struct {
	convFake
	nombre, autor string
}

func (p *paqueteConv) FijarPaquete(nombre, autor string) {
	p.nombre, p.autor = nombre, autor
}
