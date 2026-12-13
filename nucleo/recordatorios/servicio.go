// Package recordatorios guarda los recordatorios pendientes de La boticaria y los manda a su hora por WhatsApp.
// El almacén es un JSON atómico en la carpeta de datos; el planificador tiene un solo time.Timer apuntado al
// próximo vencimiento (sin sondeo). No importa whatsmeow: el envío entra por la interfaz Enviador.
package recordatorios

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Límites del contrato: por persona, por chat y en total.
const (
	MaxPorPersona = 10
	MaxPorChat    = 30
	MaxTotal      = 300
)

// Tiempos del planificador.
const (
	// pausaEnvios separa dos envíos de los vencidos de una misma tanda.
	pausaEnvios = 2 * time.Second
	// tolerancia es cuánto puede salir tarde un aviso sin que se diga «atrasado».
	tolerancia = 2 * time.Minute
	// maxAtraso: un recordatorio que sale después de esto se descarta.
	maxAtraso = 12 * time.Hour
	// plazoEnvio es el límite de cada envío.
	plazoEnvio    = 60 * time.Second
	nombreArchivo = "recordatorios.json"
)

// reintentos son las esperas entre los intentos fallidos (30 s, 2 min, 10 min). Después se descarta.
var reintentos = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute}

// ErrSinConexion dice que WhatsApp no está conectado. No cuenta como intento: el aviso espera la reconexión.
var ErrSinConexion = errors.New("sin conexión con WhatsApp")

// Enviador es lo que el planificador necesita de WhatsApp. menciones son los JID a mencionar (en el texto va
// «@numero»).
type Enviador interface {
	Conectado() bool
	Enviar(ctx context.Context, chat, texto string, menciones []string) error
}

// Recordatorio es un aviso pendiente. Vence y Creado van en UTC; Chat y Creador son JID sin dispositivo.
type Recordatorio struct {
	ID            string    `json:"id"`
	Chat          string    `json:"chat"`
	Creador       string    `json:"creador"`
	NombreCreador string    `json:"nombre_creador"`
	Texto         string    `json:"texto"`
	Vence         time.Time `json:"vence"`
	Creado        time.Time `json:"creado"`
	Intentos      int       `json:"intentos"`
	// ReintentarEn es el próximo intento tras un fallo de envío (cero = en Vence).
	ReintentarEn time.Time `json:"reintentar_en,omitzero"`
}

// siguiente es el momento en que el aviso tiene que salir.
func (r Recordatorio) siguiente() time.Time {
	if !r.ReintentarEn.IsZero() {
		return r.ReintentarEn
	}
	return r.Vence
}

// Opciones configura el servicio. Ahora y Pausa son inyectables para los tests (nil = reloj real y time.Sleep).
type Opciones struct {
	Envio Enviador
	Ahora func() time.Time
	Pausa func(d time.Duration)
}

// Servicio guarda los recordatorios y los manda a su hora.
type Servicio struct {
	ruta    string
	envio   Enviador
	ahora   func() time.Time
	pausa   func(d time.Duration)
	mu      sync.Mutex
	items   []Recordatorio
	timer   *time.Timer
	envMu   sync.Mutex // una tanda de envíos a la vez
	cerrado bool
}

// archivo es el JSON de recordatorios.json.
type archivo struct {
	Version       int            `json:"version"`
	Recordatorios []Recordatorio `json:"recordatorios"`
}

// Abrir carga los recordatorios de carpeta (recordatorios.json) y rearma el planificador. Si el archivo está
// roto, devuelve el error y no arranca.
func Abrir(carpeta string, o Opciones) (*Servicio, error) {
	s := &Servicio{ruta: filepath.Join(carpeta, nombreArchivo), envio: o.Envio, ahora: o.Ahora, pausa: o.Pausa}
	if s.ahora == nil {
		s.ahora = time.Now
	}
	if s.pausa == nil {
		s.pausa = time.Sleep
	}
	datos, err := os.ReadFile(s.ruta)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err == nil {
		items, err := ValidarJSON(datos)
		if err != nil {
			return nil, fmt.Errorf("recordatorios.json: %w", err)
		}
		s.items = items
	}
	s.mu.Lock()
	s.rearmarLocked()
	s.mu.Unlock()
	return s, nil
}

// Cerrar detiene el planificador. Los recordatorios siguen guardados.
func (s *Servicio) Cerrar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cerrado = true
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
}

// Crear entiende entrada («mañana a las 9 comprar pan»), revisa los límites y guarda el recordatorio. Los
// errores de lectura y de límites son *Error con el texto para la persona.
func (s *Servicio) Crear(chat, creador, nombreCreador, entrada string) (Recordatorio, error) {
	ahora := s.ahora()
	lectura, err := Leer(entrada, ahora)
	if err != nil {
		return Recordatorio{}, err
	}
	id, err := nuevoID()
	if err != nil {
		return Recordatorio{}, &Error{"No pude guardar el recordatorio."}
	}
	r := Recordatorio{ID: id, Chat: chat, Creador: creador, NombreCreador: nombreCreador, Texto: lectura.Texto,
		Vence: lectura.Vence.UTC(), Creado: ahora.UTC()}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.revisarLimitesLocked(chat, creador); err != nil {
		return Recordatorio{}, err
	}
	nuevos := append(append([]Recordatorio(nil), s.items...), r)
	if err := guardarArchivo(s.ruta, nuevos); err != nil {
		log.Printf("[recordatorios] no se pudo guardar: %v", err)
		return Recordatorio{}, &Error{"No pude guardar el recordatorio."}
	}
	s.items = nuevos
	s.rearmarLocked()
	return r, nil
}

// revisarLimitesLocked devuelve el mensaje del límite que se pasaría, si alguno. Debe llamarse con mu tomado.
func (s *Servicio) revisarLimitesLocked(chat, creador string) error {
	var deCreador, deChat int
	for _, r := range s.items {
		if r.Creador == creador {
			deCreador++
		}
		if r.Chat == chat {
			deChat++
		}
	}
	switch {
	case deCreador >= MaxPorPersona:
		return &Error{fmt.Sprintf("Ya tenés %d recordatorios pendientes. Borrá alguno con .borrar <número>.", MaxPorPersona)}
	case deChat >= MaxPorChat:
		return &Error{fmt.Sprintf("Este chat ya tiene %d recordatorios pendientes.", MaxPorChat)}
	case len(s.items) >= MaxTotal:
		return &Error{fmt.Sprintf("Ya hay %d recordatorios pendientes en el celular.", MaxTotal)}
	}
	return nil
}

// Listar devuelve los pendientes del chat que puede ver quien pregunta, por hora de vencimiento. El dueño ve
// todos los del chat; los demás, solo los suyos.
func (s *Servicio) Listar(chat, quien string, dueno bool) []Recordatorio {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Recordatorio{}
	for _, r := range s.items {
		if r.Chat != chat || (!dueno && r.Creador != quien) {
			continue
		}
		out = append(out, r)
	}
	ordenar(out)
	return out
}

// Todos devuelve todos los pendientes, por hora de vencimiento (lo usa la API y el panel).
func (s *Servicio) Todos() []Recordatorio {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]Recordatorio{}, s.items...)
	ordenar(out)
	return out
}

func ordenar(lista []Recordatorio) {
	sort.SliceStable(lista, func(i, j int) bool {
		if lista[i].Vence.Equal(lista[j].Vence) {
			return lista[i].Creado.Before(lista[j].Creado)
		}
		return lista[i].Vence.Before(lista[j].Vence)
	})
}

// Borrar quita el recordatorio id. Solo lo puede hacer su creador o el dueño (dueno = true).
func (s *Servicio) Borrar(id, quien string, dueno bool) (Recordatorio, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, r := range s.items {
		if r.ID != id {
			continue
		}
		if !dueno && r.Creador != quien {
			return Recordatorio{}, &Error{"Solo el creador o el dueño puede borrar ese recordatorio."}
		}
		nuevos := append(append([]Recordatorio(nil), s.items[:i]...), s.items[i+1:]...)
		if err := guardarArchivo(s.ruta, nuevos); err != nil {
			log.Printf("[recordatorios] no se pudo guardar: %v", err)
			return Recordatorio{}, &Error{"No pude borrar el recordatorio."}
		}
		s.items = nuevos
		s.rearmarLocked()
		return r, nil
	}
	return Recordatorio{}, &Error{"No encontré ese recordatorio."}
}

// rearmarLocked apunta el único timer al próximo vencimiento. Si ya venció y WhatsApp está conectado, dispara
// enseguida; si no está conectado, no arma nada: el envío espera AlConectar. Debe llamarse con mu tomado.
func (s *Servicio) rearmarLocked() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.cerrado || len(s.items) == 0 {
		return
	}
	prox := s.items[0].siguiente()
	for _, r := range s.items[1:] {
		if t := r.siguiente(); t.Before(prox) {
			prox = t
		}
	}
	espera := prox.Sub(s.ahora())
	if espera <= 0 {
		espera = 0
		if s.envio == nil || !s.envio.Conectado() {
			return
		}
	}
	s.timer = time.AfterFunc(espera, s.Disparar)
}

// AlConectar se llama cuando WhatsApp vuelve a estar conectado: manda lo que venció mientras tanto.
func (s *Servicio) AlConectar() {
	s.Disparar()
}

// Disparar manda los recordatorios vencidos. Corre una tanda a la vez; si WhatsApp se corta, deja lo que
// falta para la próxima conexión.
func (s *Servicio) Disparar() {
	s.envMu.Lock()
	defer s.envMu.Unlock()
	s.mu.Lock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.mu.Unlock()

	for {
		r, ok := s.siguienteVencido()
		if !ok {
			break
		}
		if !s.procesar(r) {
			break
		}
	}
	s.mu.Lock()
	s.rearmarLocked()
	s.mu.Unlock()
}

// siguienteVencido devuelve el pendiente que más tiempo lleva vencido, si hay alguno.
func (s *Servicio) siguienteVencido() (Recordatorio, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ahora := s.ahora()
	var mejor *Recordatorio
	for i := range s.items {
		r := &s.items[i]
		if r.siguiente().After(ahora) {
			continue
		}
		if mejor == nil || r.siguiente().Before(mejor.siguiente()) {
			mejor = r
		}
	}
	if mejor == nil {
		return Recordatorio{}, false
	}
	return *mejor, true
}

// procesar intenta mandar un vencido. Devuelve false si WhatsApp no está conectado (hay que parar la tanda).
func (s *Servicio) procesar(r Recordatorio) bool {
	ahora := s.ahora()
	if ahora.Sub(r.Vence) > maxAtraso {
		log.Printf("[recordatorios] descartado: venció hace más de 12 h")
		s.quitar(r.ID)
		return true
	}
	if s.envio == nil || !s.envio.Conectado() {
		return false
	}
	texto, menciones := s.textoDe(r, ahora)
	ctx, cancelar := context.WithTimeout(context.Background(), plazoEnvio)
	err := s.envio.Enviar(ctx, r.Chat, texto, menciones)
	cancelar()
	switch {
	case err == nil:
		s.quitar(r.ID)
		s.pausa(pausaEnvios)
	case errors.Is(err, ErrSinConexion):
		return false
	default:
		log.Printf("[recordatorios] no se pudo enviar: %v", err)
		s.fallo(r.ID, ahora)
	}
	return true
}

// textoDe arma el aviso: «Recordatorio: <texto>.», con la mención real del creador en grupos y el atraso si
// salió más de dos minutos tarde.
func (s *Servicio) textoDe(r Recordatorio, ahora time.Time) (string, []string) {
	var menciones []string
	cuerpo := strings.TrimRight(r.Texto, ".!?") + puntoFinal(r.Texto)
	texto := "Recordatorio: " + cuerpo
	if strings.HasSuffix(r.Chat, "@g.us") && r.Creador != "" {
		numero := strings.SplitN(r.Creador, "@", 2)[0]
		texto = "Recordatorio para @" + numero + ": " + cuerpo
		menciones = []string{r.Creador}
	}
	if ahora.Sub(r.Vence) > tolerancia {
		texto += " (atrasado, era para las " + Horario(r.Vence.Local()) + ")"
	}
	return texto, menciones
}

// puntoFinal conserva el signo con el que terminaba el texto (¡...! o ¿...?) o agrega un punto.
func puntoFinal(t string) string {
	if strings.HasSuffix(t, "!") || strings.HasSuffix(t, "?") {
		return t[len(t)-1:]
	}
	return "."
}

// quitar saca un recordatorio ya enviado o descartado.
func (s *Servicio) quitar(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	nuevos := make([]Recordatorio, 0, len(s.items))
	for _, r := range s.items {
		if r.ID != id {
			nuevos = append(nuevos, r)
		}
	}
	s.guardarSiCambio(nuevos)
}

// fallo anota un intento fallido: reintenta según reintentos y, agotados, descarta.
func (s *Servicio) fallo(id string, ahora time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	nuevos := make([]Recordatorio, 0, len(s.items))
	for _, r := range s.items {
		if r.ID != id {
			nuevos = append(nuevos, r)
			continue
		}
		r.Intentos++
		if r.Intentos > len(reintentos) {
			log.Printf("[recordatorios] descartado tras %d intentos", r.Intentos-1)
			continue
		}
		r.ReintentarEn = ahora.Add(reintentos[r.Intentos-1])
		nuevos = append(nuevos, r)
	}
	s.guardarSiCambio(nuevos)
}

// guardarSiCambio guarda la lista nueva y la deja en memoria; si no se puede guardar, sigue en memoria.
// Debe llamarse con mu tomado.
func (s *Servicio) guardarSiCambio(nuevos []Recordatorio) {
	if err := guardarArchivo(s.ruta, nuevos); err != nil {
		log.Printf("[recordatorios] no se pudo guardar: %v", err)
	}
	s.items = nuevos
	s.rearmarLocked()
}

// ExportarJSON devuelve recordatorios.json (lo usa el respaldo).
func (s *Servicio) ExportarJSON() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return codificar(s.items)
}

// PonerJSON reemplaza los pendientes por los de datos (un recordatorios.json del respaldo), si son válidos.
func (s *Servicio) PonerJSON(datos []byte) error {
	items, err := ValidarJSON(datos)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := guardarArchivo(s.ruta, items); err != nil {
		return err
	}
	s.items = items
	s.rearmarLocked()
	return nil
}

// ValidarJSON lee un recordatorios.json y revisa cada recordatorio (id, chat, texto y hora). No toca nada.
func ValidarJSON(datos []byte) ([]Recordatorio, error) {
	var a archivo
	if err := json.Unmarshal(datos, &a); err != nil {
		return nil, fmt.Errorf("el JSON no se entiende (%v)", err)
	}
	vistos := map[string]bool{}
	for _, r := range a.Recordatorios {
		switch {
		case r.ID == "" || vistos[r.ID]:
			return nil, errors.New("hay un recordatorio sin id o repetido")
		case r.Chat == "" || r.Creador == "":
			return nil, errors.New("hay un recordatorio sin chat o sin creador")
		case strings.TrimSpace(r.Texto) == "" || len([]rune(r.Texto)) > MaxTexto:
			return nil, errors.New("hay un recordatorio con texto vacío o demasiado largo")
		case r.Vence.IsZero():
			return nil, errors.New("hay un recordatorio sin hora")
		}
		vistos[r.ID] = true
	}
	if a.Recordatorios == nil {
		a.Recordatorios = []Recordatorio{}
	}
	return a.Recordatorios, nil
}

// codificar pasa la lista a recordatorios.json con sangría.
func codificar(items []Recordatorio) ([]byte, error) {
	if items == nil {
		items = []Recordatorio{}
	}
	return json.MarshalIndent(archivo{Version: 1, Recordatorios: items}, "", "  ")
}

// guardarArchivo escribe la lista en un temporal de la misma carpeta y lo renombra encima (atómico).
func guardarArchivo(ruta string, items []Recordatorio) error {
	datos, err := codificar(items)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(ruta), filepath.Base(ruta)+"-*.tmp")
	if err != nil {
		return err
	}
	nombre := tmp.Name()
	_, err = tmp.Write(datos)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(nombre, ruta)
	}
	if err != nil {
		_ = os.Remove(nombre)
	}
	return err
}

// nuevoID devuelve un identificador aleatorio de 16 caracteres hexadecimales.
func nuevoID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
