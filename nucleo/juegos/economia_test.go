package juegos

import (
	"strings"
	"testing"
	"time"
)

const (
	grupo = "120363000000000001@g.us"
	ana   = "5491100000001@s.whatsapp.net"
	beto  = "5491100000002@s.whatsapp.net"
)

var inicio = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

// fijo devuelve una fuente de azar que siempre da v.
func fijo(v float64) func() float64 { return func() float64 { return v } }

// casilla devuelve un azar que hace caer la ruleta en la casilla k (0 a 36).
func casilla(k int) float64 { return (float64(k) + 0.5) / 37 }

func abrirTemp(t *testing.T) *Motor {
	t.Helper()
	m, err := Abrir(t.TempDir())
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	return m
}

func ctxEn(quien string, ahora time.Time) Contexto {
	return Contexto{ChatID: grupo, UsuarioID: quien, Nombre: "Ana", EsGrupo: true, Ahora: ahora}
}

func correr(t *testing.T, m *Motor, ctx Contexto, id string, args ...string) Respuesta {
	t.Helper()
	r, err := m.Ejecutar(ctx, id, args)
	if err != nil {
		t.Fatalf("Ejecutar(%s %v): %v", id, args, err)
	}
	return r
}

func esperarTexto(t *testing.T, r Respuesta, want string) {
	t.Helper()
	if r.Texto != want {
		t.Fatalf("texto distinto\n got: %q\nwant: %q", r.Texto, want)
	}
}

// saldoDe devuelve mano y banco sin tocar el candado (los tests son de un solo hilo).
func saldoDe(m *Motor, grupoID, id string) (int64, int64) {
	c := m.cuenta(grupoID, id)
	return c.Mano, c.Banco
}

func TestTiempoYPlata(t *testing.T) {
	casos := map[int64]string{9000: "9 s", 61000: "1 min 1 s", 3600000: "1 h 0 min", 7260000: "2 h 1 min", 1: "1 s"}
	for ms, want := range casos {
		if got := tiempo(ms); got != want {
			t.Errorf("tiempo(%d) = %q, want %q", ms, got, want)
		}
	}
	if got := plata(1500); got != "1.500" {
		t.Errorf("plata(1500) = %q", got)
	}
	if got := plata(1234567); got != "1.234.567" {
		t.Errorf("plata(1234567) = %q", got)
	}
	if got := plata(999); got != "999" {
		t.Errorf("plata(999) = %q", got)
	}
}

func TestCantidadDe(t *testing.T) {
	casos := []struct {
		in    string
		total int64
		n     int64
		ok    bool
	}{
		{"500", 0, 500, true}, {"1.500", 0, 1500, true}, {"2k", 0, 2000, true}, {"1,5k", 0, 1500, true},
		{"todo", 77, 77, true}, {"1m", 0, 1000000, true}, {"cara", 0, 0, false}, {"", 0, 0, false}, {"-5", 0, 0, false},
	}
	for _, c := range casos {
		n, ok := cantidadDe(c.in, c.total)
		if n != c.n || ok != c.ok {
			t.Errorf("cantidadDe(%q) = %d,%v; want %d,%v", c.in, n, ok, c.n, c.ok)
		}
	}
}

func TestPrivadoNoFunciona(t *testing.T) {
	m := abrirTemp(t)
	ctx := ctxEn(ana, inicio)
	ctx.EsGrupo = false
	r := correr(t, m, ctx, "diario")
	esperarTexto(t, r, "» ⊹ `Economía` ⊹\n> Los comandos de economía y la ruleta solo funcionan en grupos.")
	if _, ok := m.cuentas[ctx.ChatID]; ok {
		t.Error("un chat privado no debe crear cuentas")
	}
}

func TestDiarioEsperaYPremio(t *testing.T) {
	m := abrirTemp(t)
	r := correr(t, m, ctxEn(ana, inicio), "diario")
	esperarTexto(t, r, "» ⊹ `Recompensa diaria` ⊹\n> Recibiste *500* monedas.\n> En mano: *500* monedas")

	r = correr(t, m, ctxEn(ana, inicio.Add(2*time.Hour)), "diario")
	esperarTexto(t, r, "» ⊹ `Recompensa diaria` ⊹\n> Ya la reclamaste. Volvé en *22 h 0 min*.")

	correr(t, m, ctxEn(ana, inicio.Add(24*time.Hour)), "diario")
	if mano, _ := saldoDe(m, grupo, ana); mano != 1000 {
		t.Errorf("mano = %d, want 1000 tras dos días", mano)
	}
}

func TestTrabajarAzarFijo(t *testing.T) {
	m := abrirTemp(t)
	m.PonerAzar(fijo(0)) // pago mínimo (60) y primer trabajo
	r := correr(t, m, ctxEn(ana, inicio), "trabajar")
	esperarTexto(t, r, "» ⊹ `Trabajo` ⊹\n> Repartiste pizzas toda la tarde y ganaste *60* monedas.\n> En mano: *60* monedas")

	r = correr(t, m, ctxEn(ana, inicio.Add(10*time.Minute)), "work")
	esperarTexto(t, r, "» ⊹ `Trabajo` ⊹\n> Estás cansado. Podés volver a trabajar en *20 min 0 s*.")
}

func TestCrimenGanaYPierdeSinNegativos(t *testing.T) {
	m := abrirTemp(t)
	m.PonerAzar(fijo(0)) // acierto y botín mínimo (200)
	r := correr(t, m, ctxEn(ana, inicio), "crimen")
	esperarTexto(t, r, "» ⊹ `Crimen` ⊹\n> Vendiste entradas truchas para un recital y te llevaste *200* monedas.\n> En mano: *200* monedas")

	m.PonerAzar(fijo(0.99)) // falla (99 %); la multa (298) es mayor que lo que tiene: queda en 0
	r = correr(t, m, ctxEn(ana, inicio.Add(time.Hour)), "crimen")
	esperarTexto(t, r, "» ⊹ `Crimen` ⊹\n> Tu cómplice te delató.\n> Pagaste *200* monedas de multa.\n> En mano: *0* monedas")
	if mano, _ := saldoDe(m, grupo, ana); mano != 0 {
		t.Fatalf("mano = %d, no puede ser negativa ni quedar en otro valor", mano)
	}

	r = correr(t, m, ctxEn(ana, inicio.Add(70*time.Minute)), "crimen")
	esperarTexto(t, r, "» ⊹ `Crimen` ⊹\n> La policía te está buscando. Esperá *50 min 0 s*.")
	r = correr(t, m, ctxEn(ana, inicio.Add(2*time.Hour)), "crimen")
	esperarTexto(t, r, "» ⊹ `Crimen` ⊹\n> Tu cómplice te delató.\n> No tenías nada encima, así que te soltaron.\n> En mano: *0* monedas")
}

func TestCaraOCruz(t *testing.T) {
	m := abrirTemp(t)
	correr(t, m, ctxEn(ana, inicio), "diario") // 500 monedas
	m.PonerAzar(fijo(0))                       // sale cara
	r := correr(t, m, ctxEn(ana, inicio), "cf", "100", "cara")
	esperarTexto(t, r, "» ⊹ `Cara o cruz` ⊹\n> Elegiste *cara* y salió *cara*.\n> Ganaste *100* monedas.\n> En mano: *600* monedas")

	m.PonerAzar(fijo(0.9)) // sale cruz; elige cara: pierde
	r = correr(t, m, ctxEn(ana, inicio), "flip", "todo", "cara")
	esperarTexto(t, r, "» ⊹ `Cara o cruz` ⊹\n> Elegiste *cara* y salió *cruz*.\n> Perdiste *600* monedas.\n> En mano: *0* monedas")

	r = correr(t, m, ctxEn(ana, inicio), "caraocruz", "5", "cara")
	esperarTexto(t, r, "» ⊹ `Cara o cruz` ⊹\n> No te alcanza. En mano: *0* monedas.")

	r = correr(t, m, ctxEn(ana, inicio), "caraocruz")
	esperarTexto(t, r, "» ⊹ `Cara o cruz` ⊹\n> Decime cuánto apostás. Ejemplo: `/caraocruz 100 cara`")
}

func TestRuletaPagos(t *testing.T) {
	m := abrirTemp(t)
	correr(t, m, ctxEn(ana, inicio), "diario") // 500

	m.PonerAzar(fijo(casilla(1))) // 1 es rojo: gana el doble de lo apostado
	r := correr(t, m, ctxEn(ana, inicio), "ruleta", "rojo", "100")
	esperarTexto(t, r, "» ⊹ `Ruleta` ⊹\n> Apostaste *100* al *rojo*.\n> La bola cayó en el *1* rojo.\n> Ganaste *100* monedas.\n> En mano: *600* monedas")

	m.PonerAzar(fijo(casilla(17))) // número exacto: 35 veces
	r = correr(t, m, ctxEn(ana, inicio), "rt", "17", "100")
	esperarTexto(t, r, "» ⊹ `Ruleta` ⊹\n> Apostaste *100* al *17*.\n> La bola cayó en el *17* negro.\n> Ganaste *3.500* monedas.\n> En mano: *4.100* monedas")

	m.PonerAzar(fijo(casilla(0))) // verde gana 35 veces
	r = correr(t, m, ctxEn(ana, inicio), "ruleta", "verde", "100")
	if !strings.Contains(r.Texto, "Ganaste *3.500* monedas.") {
		t.Fatalf("verde debería pagar 35 veces: %q", r.Texto)
	}

	m.PonerAzar(fijo(casilla(1))) // 1 es rojo: apostar a negro pierde
	r = correr(t, m, ctxEn(ana, inicio), "ruleta", "negro", "100")
	if !strings.Contains(r.Texto, "La bola cayó en el *1* rojo.\n> Perdiste *100* monedas.") {
		t.Fatalf("negro debería perder: %q", r.Texto)
	}
}

func TestRuletaValidacion(t *testing.T) {
	m := abrirTemp(t)
	correr(t, m, ctxEn(ana, inicio), "diario")
	ejemplo := "> Ejemplo: `/ruleta rojo 100` o `/ruleta 17 100`"
	r := correr(t, m, ctxEn(ana, inicio), "ruleta", "40", "100")
	esperarTexto(t, r, "» ⊹ `Ruleta` ⊹\n> Elegí rojo, negro, verde o un número del 0 al 36, y cuánto apostás.\n"+ejemplo)
	r = correr(t, m, ctxEn(ana, inicio), "ruleta", "rojo")
	esperarTexto(t, r, "» ⊹ `Ruleta` ⊹\n> Falta cuánto apostás.\n"+ejemplo)
	r = correr(t, m, ctxEn(ana, inicio), "ruleta", "rojo", "9999")
	esperarTexto(t, r, "» ⊹ `Ruleta` ⊹\n> No te alcanza. En mano: *500* monedas.")
}

func TestBancoDepositarRetirar(t *testing.T) {
	m := abrirTemp(t)
	correr(t, m, ctxEn(ana, inicio), "diario")
	r := correr(t, m, ctxEn(ana, inicio), "dep", "todo")
	esperarTexto(t, r, "» ⊹ `Banco` ⊹\n> Depositaste *500* monedas.\n> En mano: *0* monedas\n> En el banco: *500*")
	r = correr(t, m, ctxEn(ana, inicio), "retirar", "600")
	esperarTexto(t, r, "» ⊹ `Banco` ⊹\n> No tenés esa cantidad en el banco. En el banco: *500*.")
	r = correr(t, m, ctxEn(ana, inicio), "with", "200")
	esperarTexto(t, r, "» ⊹ `Banco` ⊹\n> Retiraste *200* monedas.\n> En mano: *200* monedas\n> En el banco: *300*")
	r = correr(t, m, ctxEn(ana, inicio), "depositar")
	esperarTexto(t, r, "» ⊹ `Banco` ⊹\n> Decime cuánto. Ejemplo: `/depositar 500` o `/depositar todo`")
	if mano, banco := saldoDe(m, grupo, ana); mano != 200 || banco != 300 {
		t.Fatalf("saldos = %d/%d, want 200/300", mano, banco)
	}
}

func TestPagar(t *testing.T) {
	m := abrirTemp(t)
	correr(t, m, ctxEn(ana, inicio), "diario")
	r := correr(t, m, ctxEn(ana, inicio), "pay", "100")
	esperarTexto(t, r, "» ⊹ `Pagar` ⊹\n> Mencioná a quién. Ejemplo: `/pagar @persona 100`")

	ctx := ctxEn(ana, inicio)
	ctx.Objetivo = beto
	r = correr(t, m, ctx, "pagar", "@5491100000002", "100")
	esperarTexto(t, r, "» ⊹ `Pagar` ⊹\n> Le diste *100* monedas a @5491100000002.\n> En mano: *400* monedas")
	if len(r.Menciones) != 1 || r.Menciones[0] != beto {
		t.Errorf("menciones = %v, want [%s]", r.Menciones, beto)
	}
	if mano, _ := saldoDe(m, grupo, beto); mano != 100 {
		t.Errorf("beto = %d, want 100", mano)
	}

	ctx.Objetivo = ana
	r = correr(t, m, ctx, "pagar", "10")
	esperarTexto(t, r, "» ⊹ `Pagar` ⊹\n> No podés pagarte a vos mismo.")

	ctx.Objetivo = beto
	r = correr(t, m, ctx, "pagar", "9999")
	esperarTexto(t, r, "» ⊹ `Pagar` ⊹\n> No tenés esa cantidad en mano. En mano: *400* monedas.")
}

func TestRobar(t *testing.T) {
	m := abrirTemp(t)
	m.cuenta(grupo, beto).Mano = 1000
	ctx := ctxEn(ana, inicio)
	ctx.Objetivo = beto

	m.PonerAzar(fijo(0)) // acierto; parte mínima 10%
	r := correr(t, m, ctx, "robar")
	esperarTexto(t, r, "» ⊹ `Robo` ⊹\n> Le robaste *100* monedas a @5491100000002.\n> En mano: *100* monedas")
	if mano, _ := saldoDe(m, grupo, beto); mano != 900 {
		t.Fatalf("víctima = %d, want 900", mano)
	}

	r = correr(t, m, ctx, "robar")
	esperarTexto(t, r, "» ⊹ `Robo` ⊹\n> Todavía te vigilan. Esperá *2 h 0 min*.")

	// falla (90 %): la multa sería 233, pero solo tiene 100 y paga eso
	m.PonerAzar(fijo(0.9))
	ctx2 := ctxEn(ana, inicio.Add(2*time.Hour))
	ctx2.Objetivo = beto
	r = correr(t, m, ctx2, "robar")
	esperarTexto(t, r, "» ⊹ `Robo` ⊹\n> @5491100000002 te descubrió.\n> Le tuviste que pagar *100* monedas.\n> En mano: *0* monedas")
	if mano, _ := saldoDe(m, grupo, beto); mano != 1000 {
		t.Fatalf("víctima = %d, want 1000 tras la multa", mano)
	}

	m.cuenta(grupo, "5491100000003@s.whatsapp.net").Mano = 0
	ctx3 := ctxEn(ana, inicio.Add(4*time.Hour))
	ctx3.Objetivo = "5491100000003@s.whatsapp.net"
	r = correr(t, m, ctx3, "robar")
	esperarTexto(t, r, "» ⊹ `Robo` ⊹\n> @5491100000003 no tiene monedas encima. Lo que está en el banco no se puede robar.")
}

func TestTopPaginas(t *testing.T) {
	m := abrirTemp(t)
	m.PonerAzar(fijo(0))
	ctx := ctxEn(beto, inicio)
	if r := correr(t, m, ctx, "top"); r.Texto != "» ⊹ `Ranking` ⊹\n> Todavía nadie tiene monedas. Empezá con `/diario`" {
		t.Fatalf("ranking vacío: %q", r.Texto)
	}
	for i := 0; i < 12; i++ {
		id := "5491100001" + strings.Repeat("0", 2) + string(rune('a'+i)) + "@s.whatsapp.net"
		m.cuenta(grupo, id).Mano = int64(1000 - i*10)
	}
	m.cuenta(grupo, beto).Banco = 5000
	r := correr(t, m, ctxEn(beto, inicio), "eboard")
	if !strings.Contains(r.Texto, "> 1. @5491100000002 · *5.000*") {
		t.Errorf("primer puesto mal: %q", r.Texto)
	}
	if !strings.Contains(r.Texto, "> _Página 1 de 2 · Tu puesto: 1_") {
		t.Errorf("página mal: %q", r.Texto)
	}
	r = correr(t, m, ctxEn(beto, inicio), "top", "99")
	if !strings.Contains(r.Texto, "Página 2 de 2") {
		t.Errorf("página fuera de rango debe caer en la última: %q", r.Texto)
	}
}

func TestInfoYSaldo(t *testing.T) {
	m := abrirTemp(t)
	correr(t, m, ctxEn(ana, inicio), "diario")
	r := correr(t, m, ctxEn(ana, inicio.Add(time.Minute)), "economía")
	esperarTexto(t, r, "» ⊹ `Tu economía` ⊹\n> Monedas de @5491100000001\n> En mano: *500*\n> En el banco: *0*\n"+
		"> Diario: en 23 h 59 min\n> Trabajar: *disponible*\n> Crimen: *disponible*\n> Robar: *disponible*")
	if r.Foto != ana {
		t.Errorf("Foto = %q, want %q", r.Foto, ana)
	}

	ctx := ctxEn(beto, inicio)
	ctx.Objetivo = ana
	r = correr(t, m, ctx, "balance")
	if !strings.Contains(r.Texto, "Monedas de @5491100000001") || !strings.Contains(r.Texto, "Total: *500*") {
		t.Errorf("saldo ajeno: %q", r.Texto)
	}
	if got := m.Saldo(ana); got != 500 {
		t.Errorf("Saldo(ana) = %d, want 500", got)
	}
}

func TestResolverYDesconocido(t *testing.T) {
	m := abrirTemp(t)
	casos := map[string]string{"/bal": "saldo", "Economía": "economia", "cf": "caraocruz", "sacar": "kill",
		"aceptar": "admitir", "/rt": "ruleta", "saldo": "saldo", "d": "depositar", "matar": "matar"}
	for palabra, want := range casos {
		if id, ok := m.Resolver(palabra); !ok || id != want {
			t.Errorf("Resolver(%q) = %q,%v; want %q", palabra, id, ok, want)
		}
	}
	if _, ok := m.Resolver("nada"); ok {
		t.Error("Resolver(nada) debería fallar")
	}
	if _, err := m.Ejecutar(ctxEn(ana, inicio), "nada", nil); err != ErrDesconocido {
		t.Errorf("err = %v, want ErrDesconocido", err)
	}
	// un alias también sirve en Ejecutar
	correr(t, m, ctxEn(ana, inicio), "daily")
	if got := m.Saldo(ana); got != 500 {
		t.Errorf("alias daily no funcionó: saldo %d", got)
	}
}
