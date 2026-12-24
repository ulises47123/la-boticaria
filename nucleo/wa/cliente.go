// Package wa envuelve el cliente de whatsmeow: store SQLite, conexión,
// vinculación (por código o por QR), envíos, descargas y manejo de eventos.
package wa

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite" // driver SQLite sin cgo, registrado como "sqlite"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// Estado del cliente visto desde fuera.
type Estado string

const (
	Desconectado    Estado = "desconectado"
	EsperandoQR     Estado = "esperando_qr"
	EsperandoCodigo Estado = "esperando_codigo"
	Conectado       Estado = "conectado"
)

// Nombre de plataforma que se muestra en el teléfono al vincular por código.
const nombrePlataforma = "Chrome (Linux)"

// Cliente agrupa el store y el cliente de whatsmeow.
// No usa mutex global: whatsmeow ya es seguro para concurrencia, y no queremos que
// /estado se bloquee mientras una conexión espera la red. Los campos del QR
// tienen su propio mutex, con secciones cortas.
type Cliente struct {
	store           *sqlstore.Container
	logger          waLog.Logger
	actual          atomic.Pointer[whatsmeow.Client] // usar wm(); cambia al desvincular
	renovarMu       sync.Mutex
	codigoPendiente atomic.Bool // true tras pedir un código, hasta que se vincule

	qrMu           sync.Mutex
	qrActivo       bool
	qrCodigo       string
	qrRenovaciones int

	// alMensaje se fija antes de conectar (AlRecibirMensaje) y no cambia después.
	alMensaje func(*events.Message)

	// alCambiarGrupo recibe los cambios de participantes de un grupo (entran o salen). Opcional.
	alCambiarGrupo func(*events.GroupInfo)

	// alConectar se llama (en su propia goroutine) cada vez que la conexión queda lista. Opcional.
	alConectar func()

	// enviados recuerda los ids de los mensajes que manda este número (anti-bucle del bot).
	enviados enviados

	// sincro sigue la fase de la conexión y la sincronización (barra de carga del panel).
	sincro *sincronizacion
}

// Abrir abre (o crea) carpeta/sesion.db y prepara el cliente. No se conecta a la red.
func Abrir(ctx context.Context, carpeta string) (*Cliente, error) {
	ruta := filepath.ToSlash(filepath.Join(carpeta, "sesion.db"))
	// foreign_keys es obligatorio: sqlstore lo comprueba al migrar.
	dsn := "file:" + ruta + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"

	logger := waLog.Stdout("WA", "INFO", false)
	contenedor, err := sqlstore.New(ctx, "sqlite", dsn, logger)
	if err != nil {
		return nil, fmt.Errorf("sqlstore: %w", err)
	}

	dispositivo, err := contenedor.GetFirstDevice(ctx)
	if err != nil {
		_ = contenedor.Close()
		return nil, fmt.Errorf("dispositivo: %w", err)
	}

	c := &Cliente{
		store:  contenedor,
		logger: logger,
		sincro: nuevaSincronizacion(plazoListo),
	}
	c.usarDispositivo(dispositivo)
	return c, nil
}

// wm devuelve el cliente de whatsmeow en uso.
func (c *Cliente) wm() *whatsmeow.Client {
	return c.actual.Load()
}

// usarDispositivo crea un cliente de whatsmeow para ese dispositivo y lo deja en uso.
func (c *Cliente) usarDispositivo(dispositivo *store.Device) {
	wm := whatsmeow.NewClient(dispositivo, c.logger)
	wm.EnableAutoReconnect = true
	wm.AddEventHandler(c.manejarEvento)
	c.actual.Store(wm)
}

// renovarSiBorrado reemplaza el cliente si su dispositivo ya se borró. Pasa al desvincular (desde el
// panel o desde el teléfono): whatsmeow no deja volver a conectar con un dispositivo borrado, así que
// sin esto habría que reiniciar el motor para vincular de nuevo.
func (c *Cliente) renovarSiBorrado() {
	c.renovarMu.Lock()
	defer c.renovarMu.Unlock()
	anterior := c.wm()
	if !anterior.Store.Deleted {
		return
	}
	anterior.Disconnect()
	anterior.RemoveEventHandlers()
	c.codigoPendiente.Store(false)
	c.usarDispositivo(c.store.NewDevice())
}

// AlRecibirMensaje fija la función que recibe cada mensaje entrante.
// Llamar antes de Conectar: whatsmeow ejecuta el manejador desde sus propias goroutines.
func (c *Cliente) AlRecibirMensaje(f func(*events.Message)) {
	c.alMensaje = f
}

// Conectar abre la conexión con WhatsApp usando la sesión guardada (si existe).
func (c *Cliente) Conectar() error {
	c.renovarSiBorrado()
	if c.wm().IsConnected() {
		return nil
	}
	c.sincro.conectando()
	// El contexto de ConnectContext es la vida de la conexión: no puede cancelarse al volver.
	if err := c.wm().ConnectContext(context.Background()); err != nil {
		c.sincro.reiniciar()
		return err
	}
	return nil
}

// Fase dice en qué punto está el núcleo con WhatsApp: esperando_qr, esperando_codigo, conectando,
// sincronizando, listo o desconectado. ("preparando" lo sabe el servidor, no este paquete.)
func (c *Cliente) Fase() string {
	switch c.Estado() {
	case EsperandoQR:
		return FaseEsperandoQR
	case EsperandoCodigo:
		return FaseEsperandoCodigo
	case Conectado:
		if fase, _ := c.sincro.estado(); fase != "" {
			return fase
		}
		return FaseConectando
	}
	if fase, _ := c.sincro.estado(); fase == FaseConectando {
		return FaseConectando
	}
	return FaseDesconectado
}

// Progreso devuelve el avance de la sincronización (0 a 100) o -1 si no se sabe cuánto falta.
// Listo es 100; conectando, sin conexión o esperando vinculación son -1.
func (c *Cliente) Progreso() int {
	switch c.Fase() {
	case FaseSincronizando:
		_, p := c.sincro.estado()
		return p
	case FaseListo:
		return 100
	}
	return progresoIndeterminado
}

// VincularConCodigo conecta si hace falta y pide a WhatsApp un código de 8 caracteres
// para escribir en el teléfono (Dispositivos vinculados > Vincular con número).
func (c *Cliente) VincularConCodigo(telefono string) (string, error) {
	c.renovarSiBorrado()
	if c.wm().IsLoggedIn() {
		return "", errors.New("ya hay una cuenta vinculada")
	}
	if c.enQR() {
		return "", errors.New("hay un vínculo por QR en curso")
	}
	if !c.wm().IsConnected() {
		// Mismo motivo que en Conectar: el contexto de conexión no puede cancelarse al volver.
		if err := c.wm().ConnectContext(context.Background()); err != nil {
			return "", fmt.Errorf("conectar: %w", err)
		}
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancelar()
	// showPushNotification=true: el teléfono muestra aviso para confirmar.
	codigo, err := c.wm().PairPhone(ctx, telefono, true, whatsmeow.PairClientChrome, nombrePlataforma)
	if err != nil {
		return "", fmt.Errorf("pedir código: %w", err)
	}
	c.codigoPendiente.Store(true)
	return codigo, nil
}

// Estado devuelve desconectado, esperando_qr, esperando_codigo o conectado.
func (c *Cliente) Estado() Estado {
	switch {
	case c.wm().IsLoggedIn():
		return Conectado
	case c.enQR():
		return EsperandoQR
	case c.codigoPendiente.Load() && c.wm().IsConnected():
		return EsperandoCodigo
	default:
		return Desconectado
	}
}

// Desconectar corta la conexión (la sesión queda guardada en sesion.db).
func (c *Cliente) Desconectar() {
	c.wm().Disconnect()
	c.codigoPendiente.Store(false)
	c.finQR()
	c.sincro.reiniciar()
}

// MiJID devuelve el número propio (sin dispositivo). Vacío si no hay cuenta vinculada.
func (c *Cliente) MiJID() types.JID {
	if c.wm().Store.ID == nil {
		return types.EmptyJID
	}
	return c.wm().Store.ID.ToNonAD()
}

// Identidades devuelve las formas en que WhatsApp puede nombrar la cuenta propia
// (número @s.whatsapp.net y, si se conoce, identificador @lid).
func (c *Cliente) Identidades() []types.JID {
	var ids []types.JID
	if c.wm().Store.ID != nil {
		ids = append(ids, c.wm().Store.ID.ToNonAD())
	}
	if c.wm().Store.LID.User != "" {
		ids = append(ids, c.wm().Store.LID.ToNonAD())
	}
	return ids
}

// Cerrar libera la base de datos. Llamar al salir.
func (c *Cliente) Cerrar() {
	c.Desconectar()
	_ = c.store.Close()
}

// manejarEvento recibe todos los eventos de whatsmeow.
func (c *Cliente) manejarEvento(evt any) {
	c.sincro.evento(evt)
	switch e := evt.(type) {
	case *events.Message:
		// Solo se anota que llegó un mensaje; no se registra el texto.
		fmt.Printf("[WA] mensaje entrante id=%s\n", e.Info.ID)
		if c.alMensaje != nil {
			c.alMensaje(e)
		}
	case *events.GroupInfo:
		if c.alCambiarGrupo != nil {
			c.alCambiarGrupo(e)
		}
	case *events.Connected:
		fmt.Println("[WA] conectado")
		if c.alConectar != nil {
			go c.alConectar()
		}
	case *events.Disconnected:
		fmt.Println("[WA] desconectado")
	case *events.StreamReplaced:
		fmt.Println("[WA] la sesión fue reemplazada por otra conexión (stream replaced)")
	case *events.ConnectFailure:
		fmt.Printf("[WA] WhatsApp rechazó la conexión: razón %d (%s)\n", e.Reason, e.Message)
	case *events.PairSuccess:
		c.codigoPendiente.Store(false)
		fmt.Println("[WA] vinculación exitosa")
	case *events.LoggedOut:
		fmt.Printf("[WA] sesión cerrada (conexión inicial: %v, razón %d)\n", e.OnConnect, e.Reason)
	}
}
