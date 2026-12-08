package wa

import (
	"sync"
	"time"

	"go.mau.fi/whatsmeow/types/events"
)

// plazoListo: si WhatsApp no da una señal clara de que terminó de sincronizar, se da por listo
// este tiempo después de conectar.
const plazoListo = 20 * time.Second

// Fases de la conexión, tal como las ve el panel (/estado.fase).
const (
	FaseDesconectado    = "desconectado"
	FaseEsperandoQR     = "esperando_qr"
	FaseEsperandoCodigo = "esperando_codigo"
	FaseConectando      = "conectando"
	FaseSincronizando   = "sincronizando"
	FaseListo           = "listo"
)

// progresoIndeterminado es el valor de progreso cuando no se sabe cuánto falta.
const progresoIndeterminado = -1

// sincronizacion sigue la sincronización de la cuenta después de conectar, con los eventos de
// whatsmeow: Connected (empieza), OfflineSyncPreview (hay pendientes), HistorySync (trae progreso),
// OfflineSyncCompleted (listo). Si no llega ninguna señal clara, a los plazo de conectado queda listo.
// epoca cambia en cada conexión o corte: un temporizador de otra época no hace nada.
type sincronizacion struct {
	mu       sync.Mutex
	fase     string // "" (sin conexión de sesión), FaseConectando, FaseSincronizando o FaseListo
	progreso int
	epoca    int
	plazo    time.Duration
}

func nuevaSincronizacion(plazo time.Duration) *sincronizacion {
	return &sincronizacion{progreso: progresoIndeterminado, plazo: plazo}
}

// conectando: se pidió la conexión con la sesión guardada.
func (s *sincronizacion) conectando() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.epoca++
	s.fase, s.progreso = FaseConectando, progresoIndeterminado
}

// reiniciar: no hay conexión (falló, se cortó o se cerró la sesión).
func (s *sincronizacion) reiniciar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.epoca++
	s.fase, s.progreso = "", progresoIndeterminado
}

// conectado: WhatsApp aceptó la conexión; empieza la sincronización y corre el plazo de respaldo.
func (s *sincronizacion) conectado() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.epoca++
	s.sincronizarLocked()
}

// sincronizarLocked pasa a sincronizando y arma el plazo de respaldo para la época actual.
// Debe llamarse con mu tomado.
func (s *sincronizacion) sincronizarLocked() {
	s.fase, s.progreso = FaseSincronizando, progresoIndeterminado
	epoca := s.epoca
	time.AfterFunc(s.plazo, func() { s.vencer(epoca) })
}

// vencer es el plazo de respaldo: si la misma conexión sigue sincronizando, queda listo.
func (s *sincronizacion) vencer(epoca int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.epoca == epoca && s.fase == FaseSincronizando {
		s.fase, s.progreso = FaseListo, 100
	}
}

// listo: WhatsApp avisó que terminó de mandar lo pendiente.
func (s *sincronizacion) listo() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fase == "" {
		return
	}
	s.fase, s.progreso = FaseListo, 100
}

// pendientes: hay eventos que llegaron mientras no había conexión (OfflineSyncPreview con Total > 0).
func (s *sincronizacion) pendientes() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fase == "" || s.fase == FaseConectando {
		return
	}
	if s.fase == FaseListo {
		s.sincronizarLocked()
		return
	}
	s.fase, s.progreso = FaseSincronizando, progresoIndeterminado
}

// historia: el historial trae su progreso (0 a 100). Al llegar a 100 queda listo.
func (s *sincronizacion) historia(porcentaje int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fase == "" || s.fase == FaseConectando {
		return
	}
	if porcentaje >= 100 {
		s.fase, s.progreso = FaseListo, 100
		return
	}
	if porcentaje < 0 {
		porcentaje = 0
	}
	if s.fase == FaseListo {
		s.sincronizarLocked()
	}
	s.fase, s.progreso = FaseSincronizando, porcentaje
}

// evento aplica un evento de sincronización de whatsmeow. Devuelve false si no es de este grupo.
func (s *sincronizacion) evento(evt any) bool {
	switch e := evt.(type) {
	case *events.Connected:
		s.conectado()
	case *events.OfflineSyncPreview:
		if e.Total > 0 {
			s.pendientes()
		}
	case *events.OfflineSyncCompleted:
		s.listo()
	case *events.HistorySync:
		if e.Data != nil {
			s.historia(int(e.Data.GetProgress()))
		}
	case *events.Disconnected, *events.LoggedOut, *events.StreamReplaced:
		s.reiniciar()
	default:
		return false
	}
	return true
}

// estado devuelve la fase y el progreso (0-100, o -1 si es indeterminado).
func (s *sincronizacion) estado() (string, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fase, s.progreso
}
