package juegos

import (
	"strings"
	"testing"
)

const (
	admin    = "5491100000010@s.whatsapp.net"
	bot      = "5491100000099@s.whatsapp.net"
	intruso  = "5491100000050@s.whatsapp.net"
	dueno    = "5491100000100@s.whatsapp.net"
	adminDos = "5491100000011@s.whatsapp.net"
)

// grupoBase arma un contexto de grupo con el bot de admin y algunos miembros.
func grupoBase(quien string) Contexto {
	return Contexto{
		ChatID: grupo, UsuarioID: quien, Nombre: "Quien", EsGrupo: true,
		Participantes: []string{admin, adminDos, beto, intruso, bot},
		Admins:        []string{admin, adminDos, bot},
		Bot:           bot, BotEsAdmin: true, EsAdmin: true,
	}
}

func TestKillPermisos(t *testing.T) {
	m := abrirTemp(t)

	// quien no es admin
	ctx := grupoBase(beto)
	ctx.EsAdmin = false
	ctx.Objetivo = intruso
	r := correr(t, m, ctx, "kill")
	if r.Texto != "Solo los admins del grupo pueden usar .kill." || r.Accion != "" {
		t.Fatalf("no admin: %+v", r)
	}

	// el bot no es admin
	ctx = grupoBase(admin)
	ctx.BotEsAdmin = false
	ctx.Objetivo = intruso
	r = correr(t, m, ctx, "sacar")
	if r.Texto != "No puedo sacar a nadie: necesito ser admin del grupo." || r.Accion != "" {
		t.Fatalf("bot sin admin: %+v", r)
	}

	// sin objetivo
	ctx = grupoBase(admin)
	r = correr(t, m, ctx, "kill")
	if r.Texto != "Decime a quién: mencionalo con @, respondé a su mensaje o escribí su nombre o número." {
		t.Fatalf("sin objetivo: %q", r.Texto)
	}

	// fuera del grupo
	ctx = grupoBase(admin)
	ctx.Objetivo = "5491100000777@s.whatsapp.net"
	r = correr(t, m, ctx, "kill")
	if r.Texto != "Esa persona no está en el grupo." {
		t.Fatalf("fuera: %q", r.Texto)
	}

	// el bot no se saca a sí mismo
	ctx = grupoBase(admin)
	ctx.Objetivo = bot
	r = correr(t, m, ctx, "kill")
	if r.Texto != "No me puedo sacar a mí mismo." {
		t.Fatalf("bot: %q", r.Texto)
	}

	// otro admin no se puede sacar (sin nombre: mención)
	ctx = grupoBase(admin)
	ctx.Objetivo = adminDos
	r = correr(t, m, ctx, "kill")
	if r.Texto != "No puedo sacar a *@5491100000011* porque es admin." || len(r.Menciones) != 1 {
		t.Fatalf("admin: %+v", r)
	}
}

func TestKillAcciones(t *testing.T) {
	m := abrirTemp(t)
	ctx := grupoBase(admin)
	ctx.Objetivo = intruso
	ctx.NombreObjetivo = "Pepe"
	r := correr(t, m, ctx, "kill")
	if r.Accion != "expulsar" || r.Objetivo != intruso || r.Texto != "Listo, saqué a *Pepe* del grupo." {
		t.Fatalf("expulsar: %+v", r)
	}

	// el dueño del bot también puede, aunque no sea admin del grupo
	ctx = grupoBase(beto)
	ctx.EsAdmin = false
	ctx.EsDueno = true
	ctx.Objetivo = intruso
	r = correr(t, m, ctx, "kick")
	if r.Accion != "expulsar" {
		t.Fatalf("dueño: %+v", r)
	}

	// no se puede en privado
	ctx = grupoBase(admin)
	ctx.EsGrupo = false
	ctx.Objetivo = intruso
	r = correr(t, m, ctx, "kill")
	if r.Texto != "Esto solo funciona en grupos." || r.Accion != "" {
		t.Fatalf("privado: %+v", r)
	}
}

func TestAdmitirAcciones(t *testing.T) {
	m := abrirTemp(t)

	ctx := grupoBase(adminDos)
	ctx.EsAdmin = false
	r := correr(t, m, ctx, "admitir")
	if r.Texto != "Solo los admins del grupo pueden usar .admitir." || r.Accion != "" {
		t.Fatalf("no admin: %+v", r)
	}

	ctx = grupoBase(admin)
	ctx.BotEsAdmin = false
	r = correr(t, m, ctx, "aceptar")
	if r.Texto != "No puedo admitir a nadie: necesito ser admin del grupo." {
		t.Fatalf("bot sin admin: %q", r.Texto)
	}

	// sin número: todas las pendientes
	ctx = grupoBase(admin)
	r = correr(t, m, ctx, "add")
	if r.Accion != "admitir" || r.Objetivo != "" {
		t.Fatalf("todas: %+v", r)
	}

	// con número escrito con espacios y +
	r = correr(t, m, ctx, "agregar", "+54", "9", "2215", "555555")
	if r.Accion != "admitir" || r.Objetivo != "5492215555555" {
		t.Fatalf("número: %+v", r)
	}
}

func TestTextosAdmitirYAgregar(t *testing.T) {
	if got := TextoAdmision(1, nil); got != "Admití a 1 persona." {
		t.Errorf("TextoAdmision = %q", got)
	}
	if got := TextoAdmision(2, []string{"549 (código 403)"}); got != "Admití a 2 personas. No se pudo con: 549 (código 403)." {
		t.Errorf("TextoAdmision con fallos = %q", got)
	}
	if got := TextoAgregado("549", "200"); got != "Listo, agregué a 549 al grupo." {
		t.Errorf("TextoAgregado 200 = %q", got)
	}
	if got := TextoAgregado("549", "409"); got != "No pude agregar a 549 (código 409)." {
		t.Errorf("TextoAgregado 409 = %q", got)
	}
	if got := TextoSinPendientes(false); got != "No hay solicitudes de ingreso pendientes." {
		t.Errorf("TextoSinPendientes = %q", got)
	}
	if got := TextoExpulsionFallida("Pepe", ""); got != "No pude sacar a *Pepe* (código sin respuesta)." {
		t.Errorf("TextoExpulsionFallida = %q", got)
	}
}

func TestInteracciones(t *testing.T) {
	m := abrirTemp(t)
	m.PonerAzar(fijo(0))
	ctx := Contexto{ChatID: grupo, UsuarioID: ana, Nombre: "Ana", EsGrupo: true}
	ctx.Objetivo = beto
	r := correr(t, m, ctx, "abrazar")
	if r.Texto != "Ana abrazó a @5491100000002" || len(r.Menciones) != 1 || r.Menciones[0] != beto {
		t.Fatalf("abrazo: %+v", r)
	}
	// sin nadie mencionado: frase sola, sin menciones
	ctx.Objetivo = ""
	r = correr(t, m, ctx, "abrazar")
	if r.Texto != "Ana se abrazó a sí mismo" || len(r.Menciones) != 0 {
		t.Fatalf("solo: %+v", r)
	}
	// las interacciones también funcionan en privado
	ctx.EsGrupo = false
	ctx.Objetivo = beto
	if r = correr(t, m, ctx, "besar"); !strings.Contains(r.Texto, "le dio un beso a @") {
		t.Fatalf("privado: %q", r.Texto)
	}
	if b, c, ok := GifDeInteraccion("abrazar"); !ok || b != "anime hug gif" || c != "hug" {
		t.Errorf("GifDeInteraccion = %q %q %v", b, c, ok)
	}
}

func TestCatalogoYAlias(t *testing.T) {
	for _, i := range Lista() {
		if i.Categoria == "avanzadas" && i.PorDefecto {
			t.Errorf("%s es avanzada y no puede venir encendida", i.ID)
		}
	}
	// los alias no deben repetirse entre comandos
	vistos := map[string]string{}
	for _, i := range Lista() {
		for _, a := range append([]string{i.ID}, i.Alias...) {
			if prev, ok := vistos[a]; ok && prev != i.ID {
				t.Errorf("alias %q repetido en %s y %s", a, prev, i.ID)
			}
			vistos[a] = i.ID
		}
	}
	if id, _ := (&Motor{}).Resolver("kick"); id != "kill" {
		t.Errorf("kick -> %q", id)
	}
}
