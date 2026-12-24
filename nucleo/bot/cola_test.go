package bot

import (
	"context"
	"strings"
	"testing"
	"time"
)

// convLento tarda lo indicado en cada video circular (respeta la cancelación).
type convLento struct {
	*convFake
	tardanzas chan time.Duration
}

func (c *convLento) Circular(ctx context.Context, v []byte) ([]byte, int, error) {
	select {
	case <-time.After(<-c.tardanzas):
		return c.convFake.Circular(ctx, v)
	case <-ctx.Done():
		c.g.reg("cancelada")
		return nil, 0, ctx.Err()
	}
}

func botLento(g *grabador, tardanzas ...time.Duration) *Bot {
	ch := make(chan time.Duration, len(tardanzas))
	for _, d := range tardanzas {
		ch <- d
	}
	b := nuevoBot(g, &convLento{convFake: &convFake{g: g}, tardanzas: ch}, grupo.String())
	b.cfg.Responder = ResponderLista
	b.umbral = -1
	b.etapas = []time.Duration{20 * time.Millisecond, 80 * time.Millisecond, 100 * time.Millisecond, 200 * time.Millisecond}
	return b
}

func contar(ev []string, parte string) (n int) {
	for _, s := range ev {
		if strings.Contains(s, parte) {
			n++
		}
	}
	return n
}

func TestEtapasPorDefecto(t *testing.T) {
	var total time.Duration
	for _, d := range etapasPorDefecto {
		total += d
	}
	if total != 4*time.Minute+50*time.Second {
		t.Fatalf("total %v", total)
	}
}

func TestConversionEnUltimaEtapaTermina(t *testing.T) {
	g := &grabador{}
	b := botLento(g, 300*time.Millisecond)
	correr(b, evento(grupo, "V1", video("/circular"), false))
	if ev := g.lista(); contar(ev, "circular") != 1 || contar(ev, "cancelada") != 0 {
		t.Fatalf("%v", ev)
	}
}

func TestConversionColgadaSeCancelaYSigueLaFila(t *testing.T) {
	g := &grabador{}
	b := botLento(g, time.Hour, time.Millisecond)
	b.Manejar(evento(grupo, "V1", video("/circular"), false))
	time.Sleep(10 * time.Millisecond)
	b.Manejar(evento(grupo, "V2", video("/circular"), false))
	b.Esperar()
	ev := g.lista()
	if contar(ev, "cancelada") != 1 || contar(ev, "demoró mucho") != 1 || contar(ev, "conv:Circular") != 1 {
		t.Fatalf("%v", ev)
	}
}

// Dos videos de 250 ms con un tope de 400 ms: el segundo espera su turno y ese tiempo no cuenta.
func TestLaEsperaEnLaFilaNoCuenta(t *testing.T) {
	g := &grabador{}
	b := botLento(g, 250*time.Millisecond, 250*time.Millisecond)
	b.Manejar(evento(grupo, "V1", video("/circular"), false))
	b.Manejar(evento(grupo, "V2", video("/circular"), false))
	b.Esperar()
	if ev := g.lista(); contar(ev, "conv:Circular") != 2 || contar(ev, "demoró mucho") != 0 {
		t.Fatalf("%v", ev)
	}
}
