package bot

import (
	"errors"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// grupoAdmin arma un grupo donde otro es admin, tercero no, y el bot es admin según botAdmin.
func grupoAdmin(botAdmin bool) *types.GroupInfo {
	return &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{
		{JID: otro, IsAdmin: true}, {JID: tercero}, {JID: yo, IsAdmin: botAdmin},
	}}
}

func citando(t string, autor types.JID, id string) *waE2E.Message {
	return &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: ptrStr(t), ContextInfo: &waE2E.ContextInfo{StanzaID: ptrStr(id), Participant: ptrStr(autor.String())},
	}}
}

func TestAdministracionAccionesDeAdmin(t *testing.T) {
	casos := []struct {
		nombre string
		m      *waE2E.Message
		accion string
		aviso  string
	}{
		{"cerrar", texto(".cerrar"), "cerrado:true", "🔒 Grupo cerrado"},
		{"abrir", texto(".abrir"), "cerrado:false", "🔓 Grupo abierto"},
		{"promover", conMencion(".promover @x", tercero), "admin:" + tercero.User + ":true", "Listo, @" + tercero.User + " ahora es admin."},
		{"eliminar", citando(".del", tercero, "MSG1"), "eliminar:" + tercero.User + ":MSG1", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			// un admin puede
			d := nuevoDobleExt()
			d.codigoExp = "200"
			d.info = grupoAdmin(true)
			b := botExt(t, d, Config{}, nil, juegosPrueba(t))
			correr(b, mensajeDeExt(grupo, otro, "x1", c.m))
			if registroContiene(d.lista(), c.accion) != 1 {
				t.Fatalf("falta la acción %q: %v", c.accion, d.lista())
			}
			if c.aviso != "" && registroContiene(d.lista(), "mencion:"+c.aviso) != 1 {
				t.Errorf("falta el aviso %q: %v", c.aviso, d.lista())
			}

			// un miembro común no
			d = nuevoDobleExt()
			d.info = grupoAdmin(true)
			b = botExt(t, d, Config{}, nil, juegosPrueba(t))
			correr(b, mensajeDeExt(grupo, tercero, "x2", c.m))
			if registroContiene(d.lista(), c.accion) != 0 || registroContiene(d.lista(), "mencion:Solo los admins") != 1 {
				t.Errorf("un miembro común pudo usarlo o no se le avisó: %v", d.lista())
			}

			// sin que el bot sea admin tampoco
			d = nuevoDobleExt()
			d.info = grupoAdmin(false)
			b = botExt(t, d, Config{}, nil, juegosPrueba(t))
			correr(b, mensajeDeExt(grupo, otro, "x3", c.m))
			if registroContiene(d.lista(), c.accion) != 0 || !strings.Contains(strings.Join(d.lista(), " "), "necesito ser admin") {
				t.Errorf("actuó sin que el bot sea admin o no avisó: %v", d.lista())
			}
		})
	}
}

// Quitar el admin vale enseguida: no se decide con la info vieja del grupo (caché de 60 s).
func TestDegradarOlvidaLaInfoDelGrupo(t *testing.T) {
	d := nuevoDobleExt()
	d.codigoExp = "200"
	d.info = grupoAdmin(true)
	d.info.Participants[1].IsAdmin = true
	b := botExt(t, d, Config{}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "d1", conMencion(".degradar @x", tercero)))
	if registroContiene(d.lista(), "admin:"+tercero.User+":false") != 1 {
		t.Fatalf("no quitó el admin: %v", d.lista())
	}
	d.info = grupoAdmin(true)
	correr(b, mensajeDeExt(grupo, tercero, "d2", texto(".cerrar")))
	if registroContiene(d.lista(), "cerrado:") != 0 {
		t.Fatalf("quien ya no es admin cerró el grupo: %v", d.lista())
	}
}

// Lo mismo cuando el cambio de admin lo hace otra persona desde WhatsApp.
func TestCambioDeAdminPorFueraOlvidaLaInfo(t *testing.T) {
	d := nuevoDobleExt()
	d.info = grupoAdmin(true)
	b := botExt(t, d, Config{}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "f1", texto(".cerrar")))
	info := grupoAdmin(true)
	info.Participants[0].IsAdmin = false
	d.info = info
	b.ManejarCambioGrupo(&events.GroupInfo{JID: grupo, Demote: []types.JID{otro}})
	correr(b, mensajeDeExt(grupo, otro, "f2", texto(".abrir")))
	if registroContiene(d.lista(), "cerrado:true") != 1 || registroContiene(d.lista(), "cerrado:false") != 0 {
		t.Fatalf("usó la info vieja: %v", d.lista())
	}
}

func TestDegradarNoTocaAlBotNiPorLID(t *testing.T) {
	lid := types.NewJID("987654321", types.HiddenUserServer)
	d := nuevoDobleExt()
	d.codigoExp = "200"
	d.ident = []types.JID{yo, lid}
	d.info = &types.GroupInfo{JID: grupo, Participants: []types.GroupParticipant{
		{JID: otro, IsAdmin: true}, {JID: lid, PhoneNumber: yo, IsAdmin: true},
	}}
	b := botExt(t, d, Config{AvanzadasActivas: true, Comandos: map[string]bool{"kill": true}}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "l1", conMencion(".degradar @bot", lid)),
		mensajeDeExt(grupo, otro, "l2", conMencion(".kill @bot", lid)))
	if registroContiene(d.lista(), "admin:") != 0 || registroContiene(d.lista(), "expulsar:") != 0 {
		t.Fatalf("el bot se quitó el admin o se sacó: %v", d.lista())
	}
	if registroContiene(d.lista(), "mencion:No puedo cambiar mi propio admin.") != 1 {
		t.Errorf("falta el aviso: %v", d.lista())
	}
}

func TestTodosMencionaSinSerAdminYConservaRenglones(t *testing.T) {
	d := nuevoDobleExt()
	d.info = grupoAdmin(false)
	b := botExt(t, d, Config{}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "t1", texto(".todos Mañana reunión\nA las 9")))
	quiere := "mencion:📣 *Aviso para todos*\n\nMañana reunión\nA las 9|" + strings.Join([]string{otro.String(), tercero.String(), yo.String()}, ",")
	if registroContiene(d.lista(), quiere) != 1 {
		t.Fatalf("aviso distinto: %q", d.lista())
	}
	correr(b, mensajeDeExt(grupo, tercero, "t2", texto(".todos spam")))
	if registroContiene(d.lista(), "mencion:📣") != 1 {
		t.Fatalf("un miembro común mencionó a todos: %q", d.lista())
	}
}

func TestEliminarSinCitaYMensajeDelBot(t *testing.T) {
	d := nuevoDobleExt()
	d.info = grupoAdmin(false)
	b := botExt(t, d, Config{}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "e1", texto(".eliminar")))
	if registroContiene(d.lista(), "eliminar:") != 0 || registroContiene(d.lista(), "texto:Respondé con .eliminar") != 1 {
		t.Fatalf("sin cita: %v", d.lista())
	}
	// los mensajes del propio bot se borran aunque no sea admin
	correr(b, mensajeDeExt(grupo, otro, "e2", citando(".eliminar", yo, "MIO")))
	if registroContiene(d.lista(), "eliminar:"+yo.User+":MIO") != 1 {
		t.Fatalf("no borró su propio mensaje: %v", d.lista())
	}
}

func TestAdministracionFallaDeWhatsApp(t *testing.T) {
	d := nuevoDobleExt()
	d.errGrupo = errors.New("sin permiso")
	d.codigoExp = "403"
	d.info = grupoAdmin(true)
	b := botExt(t, d, Config{}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "w1", texto(".cerrar")),
		mensajeDeExt(grupo, otro, "w2", conMencion(".promover", tercero)))
	l := strings.Join(d.lista(), " ")
	if strings.Contains(l, "Grupo cerrado") || strings.Contains(l, "ahora es admin") {
		t.Fatalf("avisó éxito cuando falló: %v", d.lista())
	}
	if !strings.Contains(l, "no me dejó hacer ese cambio") || !strings.Contains(l, "código 403") {
		t.Errorf("faltan los avisos de error: %v", d.lista())
	}
}
