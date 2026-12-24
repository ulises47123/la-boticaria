package bot

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
)

type convUnir struct{ *convFake }

func (c convUnir) VideoDeImagenYAudio(context.Context, []byte, []byte) ([]byte, int, error) {
	c.g.reg("conv:VideoDeImagenYAudio")
	return []byte("mp4"), 3, c.err
}

func (c convUnir) VideoConPortada(context.Context, []byte, []byte) ([]byte, int, error) {
	c.g.reg("conv:VideoConPortada")
	return []byte("mp4"), 3, c.err
}

func audioMsg(nota bool) *waE2E.Message {
	return &waE2E.Message{AudioMessage: &waE2E.AudioMessage{PTT: &nota}}
}

func botUnir(t *testing.T, g *grabador, errConv error) *Bot {
	b := Nuevo(Opciones{Enviador: g, Conversor: convUnir{&convFake{g: g, err: errConv}},
		Config: Config{Responder: ResponderTodos}, DirJoin: t.TempDir(),
		Reloj: func() time.Time { return ahora }, UmbralReaccion: -1})
	return b
}

func pedir(b *Bot, id string, m *waE2E.Message) { correr(b, evento(grupo, id, m, false)) }

func guardadas(b *Bot) int {
	return len(piezasDe(b.joins.carpeta(evento(grupo, "x", texto(""), false))))
}

func TestInterpretarJoin(t *testing.T) {
	for entrada, quiero := range map[string]string{".z": "z", "/Z borrar": "z", ".zz": "zz", "!ZZ ": "zz", ". z": "", ".zzz": "", ".zeta": ""} {
		if cmd, _, _ := Interpretar(entrada); cmd != quiero {
			t.Errorf("%q = %q, quería %q", entrada, cmd, quiero)
		}
	}
}

func TestJoinImagenYAudioDaVideoYSeBorra(t *testing.T) {
	g := &grabador{}
	b := botUnir(t, g, nil)
	pedir(b, "1", imagen(".z"))
	pedir(b, "2", conCita(".z", "A", audioMsg(false)))
	pedir(b, "3", texto(".zz"))
	ev := strings.Join(g.lista(), "\n")
	if !strings.Contains(ev, "conv:VideoDeImagenYAudio") || !strings.Contains(ev, "Ya está todo") || strings.Contains(ev, "StickerConSonido") {
		t.Fatal(ev)
	}
	if _, err := os.Stat(b.joins.carpeta(evento(grupo, "x", texto(""), false))); !os.IsNotExist(err) {
		t.Fatal("la carpeta sigue")
	}
}

func TestJoinNotaDeVozCortaDaSticker(t *testing.T) {
	g := &grabador{}
	b := botUnir(t, g, nil)
	pedir(b, "1", conCita(".z", "A", audioMsg(true)))
	pedir(b, "2", imagen(".z"))
	pedir(b, "3", texto(".zz"))
	ev := strings.Join(g.lista(), "\n")
	if !strings.Contains(ev, "conv:StickerConSonido") || guardadas(b) != 0 {
		t.Fatal(ev)
	}
}

func TestJoinImagenDeMiniatura(t *testing.T) {
	g := &grabador{}
	b := botUnir(t, g, nil)
	pedir(b, "1", video(".z"))
	pedir(b, "2", imagen(".z"))
	pedir(b, "3", texto(".zz"))
	if ev := strings.Join(g.lista(), "\n"); !strings.Contains(ev, "conv:VideoConPortada") || guardadas(b) != 0 {
		t.Fatal(ev)
	}
}

func TestJoinReemplazaYRechazaElTercero(t *testing.T) {
	g := &grabador{}
	b := botUnir(t, g, nil)
	pedir(b, "1", imagen(".z"))
	pedir(b, "2", imagen(".z"))
	pedir(b, "3", conCita(".z", "A", audioMsg(false)))
	pedir(b, "4", conCita(".z", "B", audioMsg(true))) // la nota reemplaza al audio
	pedir(b, "5", video(".z"))
	if ev := strings.Join(g.lista(), "\n"); guardadas(b) != 2 || !strings.Contains(ev, textoJoinNoCombina) {
		t.Fatal(guardadas(b), ev)
	}
}

func TestJoinPorPersona(t *testing.T) {
	g := &grabador{}
	b := botUnir(t, g, nil)
	pedir(b, "1", imagen(".z"))
	correr(b, evento(grupo, "2", texto(".zz"), true)) // otra persona
	if ev := strings.Join(g.lista(), "\n"); !strings.Contains(ev, textoJoinVacio) || guardadas(b) != 1 {
		t.Fatal(ev)
	}
}

func TestJoinVenceYBorrar(t *testing.T) {
	g := &grabador{}
	b := botUnir(t, g, nil)
	pedir(b, "1", imagen(".z"))
	b.joins.limpiar(ahora.Add(vidaJoin - time.Second))
	if guardadas(b) != 1 {
		t.Fatal("se borró antes de tiempo")
	}
	b.joins.limpiar(ahora.Add(vidaJoin))
	if guardadas(b) != 0 {
		t.Fatal("no venció")
	}
	pedir(b, "2", imagen(".z"))
	pedir(b, "3", texto(".z borrar"))
	if guardadas(b) != 0 {
		t.Fatal("no se borró")
	}
}

func TestJoinIncompletoYFallaConservanLosArchivos(t *testing.T) {
	g := &grabador{}
	b := botUnir(t, g, errors.New("roto"))
	pedir(b, "1", imagen(".z"))
	pedir(b, "2", texto(".zz"))
	pedir(b, "3", conCita(".z", "A", audioMsg(false)))
	pedir(b, "4", texto(".zz"))
	if ev := strings.Join(g.lista(), "\n"); !strings.Contains(ev, textoJoinFalla) || guardadas(b) != 2 {
		t.Fatal(ev)
	}
}
