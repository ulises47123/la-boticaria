package bot

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"

	"laboticaria/nucleo/medios"
)

func TestLeerTramo(t *testing.T) {
	bien := map[string]medios.Tramo{
		"0:40": {Desde: 40}, "00:40": {Desde: 40}, "12:05": {Desde: 725}, "1:02:03": {Desde: 3723},
		"0 : 40": {Desde: 40}, "0: 40": {Desde: 40}, "0:00": {}, "75:00": {Desde: 4500},
		"0:40 1:10": {Desde: 40, Hasta: 70}, "0:40-1:10": {Desde: 40, Hasta: 70}, "0:40 - 1:10": {Desde: 40, Hasta: 70},
		"0:40–1:10": {Desde: 40, Hasta: 70}, "0:40 — 1:10": {Desde: 40, Hasta: 70},
		"0:40 a 1:10": {Desde: 40, Hasta: 70}, "0:40 hasta 1:10": {Desde: 40, Hasta: 70},
		"0 : 40 1 : 10": {Desde: 40, Hasta: 70}, "0:40  1:02:03": {Desde: 40, Hasta: 3723},
		"0 : 40 : 05": {Desde: 2405},
	}
	for entrada, quiero := range bien {
		quiero.Fijo = true
		if got, problema := leerTramo(entrada); problema != "" || got != quiero {
			t.Errorf("%q = %+v %q, quería %+v", entrada, got, problema, quiero)
		}
	}
	for _, mal := range []string{"0:75", "1:60:00", "hola", "40", "0:4", "0:40 1", "0:40 1:75", "0:40 1:10 2:00", "0:40 y 1:10", "-0:40"} {
		if _, problema := leerTramo(mal); problema != textoTramoFormato {
			t.Errorf("%q: %q", mal, problema)
		}
	}
	for _, mal := range []string{"1:10 0:40", "0:40 0:40"} {
		if _, problema := leerTramo(mal); problema != textoTramoOrden {
			t.Errorf("%q: %q", mal, problema)
		}
	}
}

// convDura es convUnir con audios de la duración dada.
type convDura struct {
	convUnir
	segundos float64
}

func (c convDura) Dimensiones(context.Context, []byte) (int, int, float64, error) {
	return 0, 0, c.segundos, nil
}

func botTramo(t *testing.T, segundos float64) (*Bot, *grabador) {
	g := &grabador{}
	b := Nuevo(Opciones{Enviador: g, Conversor: convDura{convUnir{&convFake{g: g}}, segundos},
		Config: Config{Responder: ResponderTodos}, DirJoin: t.TempDir(),
		Reloj: func() time.Time { return ahora }, UmbralReaccion: -1})
	return b, g
}

func carpetaDe(b *Bot) string { return b.joins.carpeta(evento(grupo, "x", texto(""), false)) }

func audioCon(comando string, nota bool) *waE2E.Message { return conCita(comando, "A", audioMsg(nota)) }

// revisar manda el mensaje y mira la respuesta y el tramo que quedó guardado.
func revisar(t *testing.T, b *Bot, g *grabador, m *waE2E.Message, tramo medios.Tramo, piezas int, quiero ...string) {
	t.Helper()
	antes := len(g.lista())
	pedir(b, "p", m)
	ev := strings.Join(g.lista()[antes:], "\n")
	for _, q := range quiero {
		if !strings.Contains(ev, q) {
			t.Errorf("falta %q en: %s", q, ev)
		}
	}
	if got := tramoGuardado(carpetaDe(b)); got != tramo {
		t.Errorf("tramo %+v, quería %+v (%s)", got, tramo, ev)
	}
	if n := guardadas(b); n != piezas {
		t.Errorf("%d piezas, quería %d (%s)", n, piezas, ev)
	}
}

func fijo(desde, hasta float64) medios.Tramo {
	return medios.Tramo{Desde: desde, Hasta: hasta, Fijo: true}
}

func TestJoinConTramo(t *testing.T) {
	b, g := botTramo(t, 100)
	nada := medios.Tramo{}
	revisar(t, b, g, audioCon(".z 0:40", false), fijo(40, 0), 1, "Guardé el audio desde 0:40. Ahora mandá .z con la imagen.")
	// otro audio sin tiempo borra el anterior
	revisar(t, b, g, audioCon(".z", false), nada, 1, "Guardé el audio. Ahora")
	revisar(t, b, g, texto(".z 1:10"), fijo(70, 0), 1, "desde 1:10.")
	revisar(t, b, g, texto(".z 0:50 1:20"), fijo(50, 80), 1, "desde 0:50 hasta 1:20.")
	revisar(t, b, g, texto(".z 0:50"), fijo(50, 0), 1, "desde 0:50.")
	revisar(t, b, g, conCita(".z 0:00", "B", texto("respuesta del bot")), fijo(0, 0), 1, "desde 0:00.")
	// lo que no sirve se avisa y no cambia lo guardado
	revisar(t, b, g, texto(".z 1:40"), fijo(0, 0), 1, "El audio dura 1:40")
	revisar(t, b, g, texto(".z 1:00 0:30"), fijo(0, 0), 1, textoTramoOrden)
	revisar(t, b, g, texto(".z 0:75"), fijo(0, 0), 1, textoTramoFormato)
	revisar(t, b, g, texto(".z hola"), fijo(0, 0), 1, textoTramoFormato)
	revisar(t, b, g, texto(".z 1:00 5:00"), fijo(60, 0), 1, "desde 1:00.", "dura 1:40, así que va hasta el final")
	// la imagen guarda la pieza, avisa y no toca el tramo del audio
	revisar(t, b, g, imagen(".z 0:10"), fijo(60, 0), 2, "Ya está todo", "solo para audios")
	pedir(b, "z", texto(".zz"))
	if ev := respuestas(g); !strings.Contains(ev, "tramo:60-0") {
		t.Error(ev)
	}
	if _, err := os.Stat(carpetaDe(b)); !os.IsNotExist(err) {
		t.Error("la carpeta sigue")
	}
}

func TestJoinTramoMaloConAudioNuevo(t *testing.T) {
	b, g := botTramo(t, 100)
	nada := medios.Tramo{}
	revisar(t, b, g, imagen(".z"), nada, 1)
	for _, c := range []struct{ comando, aviso string }{
		{".z 2:00", "El audio dura 1:40"}, {".z 0:75", textoTramoFormato}, {".z hola", textoTramoFormato},
		{".z 0:30 0:20", textoTramoOrden},
	} {
		revisar(t, b, g, audioCon(".z 0:10", false), fijo(10, 0), 2, "Ya está todo")
		revisar(t, b, g, audioCon(c.comando, false), nada, 2, c.aviso, "Guardé el audio sin recortar. Ya está todo")
	}
}

func TestJoinTramoSinAudio(t *testing.T) {
	b, g := botTramo(t, 100)
	nada := medios.Tramo{}
	revisar(t, b, g, texto(".z 0:40"), nada, 0, textoTramoSinAudio)
	revisar(t, b, g, texto(".z hola"), nada, 0, textoTramoFormato)
	revisar(t, b, g, video(".z 0:40"), nada, 1, "Guardé el video", "solo para audios")
	revisar(t, b, g, texto(".z 0:40"), nada, 1, textoTramoSinAudio)
}

func TestJoinTramoSeVaConElJoin(t *testing.T) {
	b, g := botTramo(t, 100)
	for _, borrar := range []func(){
		func() { pedir(b, "b", texto(".z borrar")) },
		func() { b.joins.limpiar(ahora.Add(vidaJoin)) },
	} {
		revisar(t, b, g, audioCon(".z 0:40", true), fijo(40, 0), 1, "Guardé la nota de voz desde 0:40.")
		borrar()
		if tramoDe(b) != (medios.Tramo{}) || guardadas(b) != 0 {
			t.Fatal("no se borró")
		}
	}
}

// La nota corta sale como sticker según lo que queda después del recorte.
func TestJoinNotaLargaRecortadaEsSticker(t *testing.T) {
	for _, c := range []struct {
		comando string
		sticker bool
	}{{".z", false}, {".z 0:30", false}, {".z 1:00", true}, {".z 0:10 0:50", true}, {".z 0:10 0:51", false}} {
		b, g := botTramo(t, 100)
		pedir(b, "1", imagen(".z"))
		pedir(b, "2", audioCon(c.comando, true))
		pedir(b, "3", texto(".zz"))
		if ev := respuestas(g); strings.Contains(ev, "conv:StickerConSonido") != c.sticker {
			t.Errorf("%s: %s", c.comando, ev)
		}
	}
}

func respuestas(g *grabador) string { return strings.Join(g.lista(), "\n") }

func tramoDe(b *Bot) medios.Tramo { return tramoGuardado(carpetaDe(b)) }
