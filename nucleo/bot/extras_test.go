package bot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/wa"
)

var tercero = types.NewJID("5491100000003", types.DefaultUserServer)

// dobleExt suma a grabador las funciones de medios, grupos y envíos propios que usan los comandos
// propios y de juegos. Todo queda en el mismo registro que el grabador.
type dobleExt struct {
	*grabador
	info       *types.GroupInfo
	pendientes []types.GroupParticipantRequest
	codigoExp  string
	errGrupo   error
	enviados   map[string]bool
}

func (d *dobleExt) EnviarTextoMencion(_ context.Context, _ types.JID, texto string, menciones []string, _ *wa.Cita) (string, error) {
	d.reg("mencion:" + texto + "|" + strings.Join(menciones, ","))
	return "m-id", nil
}

func (d *dobleExt) EnviarImagenMencion(_ context.Context, _ types.JID, _ []byte, mimetype, pie string, menciones []string, _ *wa.Cita) error {
	d.reg("imagen:" + pie + "|" + mimetype + "|" + strings.Join(menciones, ","))
	return nil
}

func (d *dobleExt) EnviarGif(_ context.Context, _ types.JID, mp4 []byte, _, _, _ int, _ []byte, pie string, menciones []string, _ *wa.Cita) error {
	d.reg("gif:" + pie + "|" + strings.Join(menciones, ",") + "|" + string(mp4))
	return nil
}

func (d *dobleExt) InfoGrupo(context.Context, types.JID) (*types.GroupInfo, error) {
	if d.info == nil {
		return nil, errors.New("sin grupo")
	}
	return d.info, nil
}

func (d *dobleExt) Expulsar(_ context.Context, _, usuario types.JID) (string, error) {
	d.reg("expulsar:" + usuario.User)
	return d.codigoExp, nil
}

func (d *dobleExt) CambiarAdmin(_ context.Context, _, usuario types.JID, admin bool) (string, error) {
	d.reg(fmt.Sprintf("admin:%s:%v", usuario.User, admin))
	return d.codigoExp, nil
}

func (d *dobleExt) CerrarGrupo(_ context.Context, _ types.JID, cerrado bool) error {
	d.reg(fmt.Sprintf("cerrado:%v", cerrado))
	return d.errGrupo
}

func (d *dobleExt) EliminarMensaje(_ context.Context, _, autor types.JID, id string) error {
	d.reg("eliminar:" + autor.User + ":" + id)
	return d.errGrupo
}

func (d *dobleExt) SolicitudesIngreso(context.Context, types.JID) ([]types.GroupParticipantRequest, error) {
	return d.pendientes, nil
}

func (d *dobleExt) AprobarIngreso(_ context.Context, _ types.JID, usuarios []types.JID) (map[string]string, error) {
	out := map[string]string{}
	for _, u := range usuarios {
		d.reg("aprobar:" + u.User)
		out[u.User] = "200"
	}
	return out, nil
}

func (d *dobleExt) AgregarParticipante(_ context.Context, _, usuario types.JID) (string, error) {
	d.reg("agregar:" + usuario.User)
	return "200", nil
}

func (d *dobleExt) FotoPerfil(context.Context, types.JID) ([]byte, error) {
	return nil, errors.New("sin foto en la prueba")
}

func (d *dobleExt) EsEnviado(id string) bool { return d.enviados[id] }

func nuevoDobleExt() *dobleExt {
	return &dobleExt{grabador: &grabador{ident: []types.JID{yo}}, enviados: map[string]bool{}}
}

// conMencion arma un mensaje de texto que menciona a los JID dados.
func conMencion(t string, jids ...types.JID) *waE2E.Message {
	var l []string
	for _, j := range jids {
		l = append(l, j.String())
	}
	return &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: ptrStr(t), ContextInfo: &waE2E.ContextInfo{MentionedJID: l},
	}}
}

// mensajeDe arma el mensaje de un remitente (con nombre) en un chat.
func mensajeDeExt(chat, remitente types.JID, id string, m *waE2E.Message) *events.Message {
	e := evento(chat, id, m, false)
	e.Info.Sender = remitente
	e.Info.PushName = "Ana"
	return e
}

// registroContiene dice si alguna línea del registro empieza con el prefijo dado.
func registroContiene(lista []string, prefijo string) int {
	n := 0
	for _, l := range lista {
		if strings.HasPrefix(l, prefijo) {
			n++
		}
	}
	return n
}

// almacenPrueba abre comandos propios en una carpeta temporal, con el ffmpeg falso dado.
func almacenPrueba(t *testing.T, conv func(ctx context.Context, origen, destino string) error) *propios.Almacen {
	t.Helper()
	a, err := propios.Abrir(t.TempDir(), conv)
	if err != nil {
		t.Fatalf("propios.Abrir: %v", err)
	}
	return a
}

func botExt(t *testing.T, d *dobleExt, cfg Config, p *propios.Almacen, j *juegos.Motor) *Bot {
	t.Helper()
	if cfg.Responder == "" {
		cfg.Responder = ResponderTodos
	}
	return Nuevo(Opciones{
		Enviador:         d,
		Config:           cfg,
		Reloj:            func() time.Time { return ahora },
		Propios:          p,
		Juegos:           j,
		UmbralReaccion:   -1,
		IntervaloEdicion: -1,
	})
}

func juegosPrueba(t *testing.T) *juegos.Motor {
	t.Helper()
	m, err := juegos.Abrir(t.TempDir())
	if err != nil {
		t.Fatalf("juegos.Abrir: %v", err)
	}
	return m
}

func TestPropiosTextoSinPrefijoConMencion(t *testing.T) {
	d := nuevoDobleExt()
	a := almacenPrueba(t, nil)
	if _, err := a.Guardar(propios.Comando{Nombre: "Saludo", Disparos: []string{"hola"}, Textos: []string{"Hola {nombre}!"}, Activo: true}); err != nil {
		t.Fatal(err)
	}
	b := botExt(t, d, Config{}, a, nil)
	correr(b, mensajeDeExt(otro, otro, "p1", texto("hola")))
	if n := registroContiene(d.lista(), "mencion:Hola @"+otro.User+"!|"+otro.String()); n != 1 {
		t.Fatalf("esperaba una respuesta con mención, registro: %v", d.lista())
	}
}

func TestPropiosImagenYGifConMencionObjetivo(t *testing.T) {
	d := nuevoDobleExt()
	conv := func(_ context.Context, _, destino string) error { return os.WriteFile(destino, []byte("MP4"), 0o600) }
	a := almacenPrueba(t, conv)
	ctx := context.Background()

	var png1 bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(1, 1, color.RGBA{255, 0, 0, 255})
	if err := png.Encode(&png1, img); err != nil {
		t.Fatal(err)
	}
	imagenArch, err := a.Agregar(ctx, propios.TipoImagen, "foto.png", &png1)
	if err != nil {
		t.Fatal(err)
	}
	var gifBuf bytes.Buffer
	if err := gif.Encode(&gifBuf, image.NewPaletted(image.Rect(0, 0, 4, 4), color.Palette{color.Black, color.White}), nil); err != nil {
		t.Fatal(err)
	}
	gifArch, err := a.Agregar(ctx, propios.TipoGif, "abrazo.gif", &gifBuf)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Guardar(propios.Comando{Nombre: "Foto", Disparos: []string{"foto"}, Imagenes: []string{imagenArch.ID}, Textos: []string{"pie de foto"}, Activo: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Guardar(propios.Comando{Nombre: "Abrazar", Tipo: propios.TipoAccion, Disparos: []string{"abrazar"},
		Gifs: []string{gifArch.ID}, Textos: []string{"{nombre} abraza a {objetivo}"}, PideObjetivo: true,
		TextoSinObjetivo: "abraza al aire", Activo: true}); err != nil {
		t.Fatal(err)
	}
	b := botExt(t, d, Config{}, a, nil)
	correr(b,
		mensajeDeExt(otro, otro, "p2", texto("/foto")),
		mensajeDeExt(otro, otro, "p3", conMencion("abrazar a alguien", tercero)),
	)
	reg := d.lista()
	if registroContiene(reg, "imagen:pie de foto|image/png|") != 1 {
		t.Errorf("falta la imagen con pie: %v", reg)
	}
	var gifs []string
	for _, l := range reg {
		if strings.HasPrefix(l, "gif:") {
			gifs = append(gifs, l)
		}
	}
	if len(gifs) != 1 || !strings.Contains(gifs[0], tercero.String()) || !strings.HasSuffix(gifs[0], "MP4") {
		t.Errorf("GIF con mención al objetivo: %v", gifs)
	}
}

func TestBienvenidaAlEntrarConNombreDeGrupo(t *testing.T) {
	d := nuevoDobleExt()
	d.info = &types.GroupInfo{JID: grupo, Name: "Grupo Prueba"}
	a := almacenPrueba(t, nil)
	if _, err := a.Guardar(propios.Comando{Nombre: "Bienvenida", AlEntrar: true, Textos: []string{"Bienvenido a {grupo}"}, Activo: true}); err != nil {
		t.Fatal(err)
	}
	b := botExt(t, d, Config{}, a, nil)
	b.ManejarCambioGrupo(&events.GroupInfo{JID: grupo, Join: []types.JID{tercero}})
	b.Esperar()
	if n := registroContiene(d.lista(), "mencion:Bienvenido a Grupo Prueba|"+tercero.String()); n != 1 {
		t.Fatalf("falta la bienvenida: %v", d.lista())
	}
}

func TestPropiosAntirrepeticionYAntiBucle(t *testing.T) {
	d := nuevoDobleExt()
	a := almacenPrueba(t, nil)
	if _, err := a.Guardar(propios.Comando{Nombre: "Saludo", Disparos: []string{"hola"}, Textos: []string{"Hola"}, Activo: true}); err != nil {
		t.Fatal(err)
	}
	b := botExt(t, d, Config{}, a, nil)
	correr(b, mensajeDeExt(otro, otro, "p4", texto("hola")), mensajeDeExt(otro, otro, "p5", texto("hola")))
	if n := registroContiene(d.lista(), "mencion:Hola"); n != 1 {
		t.Errorf("antirrepetición: %d respuestas, quería 1: %v", n, d.lista())
	}
	// un mensaje que el propio bot mandó no dispara comandos propios
	d.enviados["propio-1"] = true
	before := len(d.lista())
	correr(b, mensajeDeExt(otro, otro, "propio-1", texto("hola")))
	if len(d.lista()) != before {
		t.Errorf("respondió a un mensaje propio del bot: %v", d.lista())
	}
}

func TestPausaYChatNoPermitidoNoEnvian(t *testing.T) {
	d := nuevoDobleExt()
	a := almacenPrueba(t, nil)
	if _, err := a.Guardar(propios.Comando{Nombre: "Saludo", Disparos: []string{"hola"}, Textos: []string{"Hola"}, Activo: true}); err != nil {
		t.Fatal(err)
	}
	pausado := botExt(t, d, Config{Pausado: true}, a, nil)
	correr(pausado, mensajeDeExt(otro, otro, "q1", texto("hola")))
	if len(d.lista()) != 0 {
		t.Fatalf("con pausa respondió: %v", d.lista())
	}
	lista := botExt(t, d, Config{Responder: ResponderLista, Permitidos: []string{grupo.String()}}, a, nil)
	correr(lista, mensajeDeExt(otro, otro, "q2", texto("hola")))
	if len(d.lista()) != 0 {
		t.Fatalf("chat no permitido respondió: %v", d.lista())
	}
}

func TestReservadoNoLoPisaUnComandoPropio(t *testing.T) {
	a := almacenPrueba(t, nil)
	a.Reservar(PalabrasReservadas())
	if _, err := a.Guardar(propios.Comando{Nombre: "Choque", Disparos: []string{"s"}, Textos: []string{"x"}, Activo: true}); err == nil {
		t.Fatal("un disparo fijo ('s') no debería aceptarse en un comando propio")
	}
	if _, err := a.Guardar(propios.Comando{Nombre: "Choque2", Disparos: []string{"saldo"}, Textos: []string{"x"}, Activo: true}); err == nil {
		t.Fatal("un alias de juegos ('saldo') no debería aceptarse en un comando propio")
	}
}

func TestJuegoDiarioConRelojFijoYApagado(t *testing.T) {
	d := nuevoDobleExt()
	m := juegosPrueba(t)
	b := botExt(t, d, Config{JuegosActivos: true, Comandos: map[string]bool{"diario": true}, Reacciones: ReaccionesPorDefecto()}, nil, m)
	d.info = &types.GroupInfo{JID: grupo, Name: "G"}
	correr(b, mensajeDeExt(grupo, otro, "d1", texto("/diario")))
	primero := m.Saldo(otro.ToNonAD().String())
	if primero <= 0 {
		t.Fatalf("el diario no dio monedas (saldo %d); registro: %v", primero, d.lista())
	}
	correr(b, mensajeDeExt(grupo, otro, "d2", texto("/diario")))
	if m.Saldo(otro.ToNonAD().String()) != primero {
		t.Error("el diario se cobró dos veces en el mismo instante")
	}

	apagado := botExt(t, nuevoDobleExt(), Config{}, nil, juegosPrueba(t))
	dd := apagado.envio.(*dobleExt)
	dd.info = &types.GroupInfo{JID: grupo, Name: "G"}
	correr(apagado, mensajeDeExt(grupo, otro, "d3", texto("/diario")))
	if len(dd.lista()) != 0 {
		t.Errorf("con juegos_activos apagado respondió: %v", dd.lista())
	}
}

func TestExpulsarSoloAdminConBotAdmin(t *testing.T) {
	d := nuevoDobleExt()
	d.codigoExp = "200"
	d.info = &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{
		{JID: otro, IsAdmin: true}, {JID: tercero}, {JID: yo, IsAdmin: true},
	}}
	m := juegosPrueba(t)
	b := botExt(t, d, Config{AvanzadasActivas: true, JuegosActivos: true, Comandos: map[string]bool{"kill": true}}, nil, m)

	// no admin: no saca a nadie, pero responde que no puede
	correr(b, mensajeDeExt(grupo, tercero, "k0", conMencion("/kick @x", otro)))
	if registroContiene(d.lista(), "expulsar:") != 0 || registroContiene(d.lista(), "mencion:Solo los admins") != 1 {
		t.Fatalf("un no admin pudo expulsar o no respondió: %v", d.lista())
	}
	// admin: saca a tercero
	correr(b, mensajeDeExt(grupo, otro, "k1", conMencion(".kick", tercero)))
	if registroContiene(d.lista(), "expulsar:"+tercero.User) != 1 {
		t.Fatalf("el admin no expulsó: %v", d.lista())
	}
}

func TestExpulsarSinBotAdminNoSaca(t *testing.T) {
	d := nuevoDobleExt()
	d.codigoExp = "200"
	d.info = &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{
		{JID: otro, IsAdmin: true}, {JID: tercero},
	}}
	b := botExt(t, d, Config{AvanzadasActivas: true, JuegosActivos: true, Comandos: map[string]bool{"kill": true}}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "k2", conMencion(".kick", tercero)))
	if registroContiene(d.lista(), "expulsar:") != 0 || registroContiene(d.lista(), "mencion:No puedo sacar") != 1 {
		t.Fatalf("sin ser admin el bot expulsó o no avisó: %v", d.lista())
	}
}

func TestAvanzadasApagadasPorDefecto(t *testing.T) {
	d := nuevoDobleExt()
	d.codigoExp = "200"
	d.info = &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{
		{JID: otro, IsAdmin: true}, {JID: tercero}, {JID: yo, IsAdmin: true},
	}}
	b := botExt(t, d, Config{JuegosActivos: true, Comandos: map[string]bool{"kill": true}}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "k3", conMencion(".kick", tercero)))
	if registroContiene(d.lista(), "expulsar:") != 0 || len(d.lista()) != 0 {
		t.Fatalf("sin avanzadas_activas expulsó o respondió: %v", d.lista())
	}
}

func TestAdmitirAprobaPendientes(t *testing.T) {
	d := nuevoDobleExt()
	d.info = &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{
		{JID: otro, IsAdmin: true}, {JID: yo, IsAdmin: true},
	}}
	d.pendientes = []types.GroupParticipantRequest{{JID: tercero}}
	b := botExt(t, d, Config{}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "a1", texto(".admitir")))
	if registroContiene(d.lista(), "aprobar:"+tercero.User) != 1 {
		t.Fatalf("no aprobó: %v", d.lista())
	}
	if registroContiene(d.lista(), "texto:Admití a 1 persona.") != 1 {
		t.Errorf("falta el texto de admisión: %v", d.lista())
	}
}

func TestAdmitirConNombreNoAprueba(t *testing.T) {
	d := nuevoDobleExt()
	d.info = &types.GroupInfo{JID: grupo, Name: "G", Participants: []types.GroupParticipant{
		{JID: otro, IsAdmin: true}, {JID: yo, IsAdmin: true},
	}}
	d.pendientes = []types.GroupParticipantRequest{{JID: tercero}}
	b := botExt(t, d, Config{}, nil, juegosPrueba(t))
	correr(b, mensajeDeExt(grupo, otro, "a2", texto(".admitir Juan")))
	if registroContiene(d.lista(), "aprobar:") != 0 {
		t.Fatalf("un nombre no debe aprobar a nadie: %v", d.lista())
	}
	if registroContiene(d.lista(), "texto:No encontré una solicitud pendiente") != 1 {
		t.Errorf("falta el aviso de nombre no encontrado: %v", d.lista())
	}
}

func TestPalabrasReservadasIncluyenFijosYJuegos(t *testing.T) {
	r := strings.Join(PalabrasReservadas(), " ")
	for _, w := range []string{"s", "sa", "imagen", "bot", "saldo", "balance", "kill", "kick", "admitir", "mica"} {
		if !strings.Contains(" "+r+" ", " "+w+" ") {
			t.Errorf("falta %q en las palabras reservadas", w)
		}
	}
	// las interacciones con GIF quedan libres para los comandos propios de tipo accion
	if strings.Contains(" "+r+" ", " abrazar ") {
		t.Error("abrazar no debería estar reservada: es el disparo de un comando de tipo accion")
	}
}
