package wa

import (
	"context"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/types/events"
)

func fasePrueba(t *testing.T, s *sincronizacion, fase string, progreso int) {
	t.Helper()
	f, p := s.estado()
	if f != fase || p != progreso {
		t.Fatalf("fase=%q progreso=%d; quiero %q %d", f, p, fase, progreso)
	}
}

// Connected empieza la sincronización; el historial da su progreso; OfflineSyncCompleted deja listo.
func TestSincronizacionSigueLosEventos(t *testing.T) {
	s := nuevaSincronizacion(time.Hour)
	s.conectando()
	fasePrueba(t, s, FaseConectando, -1)
	s.evento(&events.Connected{})
	fasePrueba(t, s, FaseSincronizando, -1)
	s.evento(&events.HistorySync{Data: &waHistorySync.HistorySync{Progress: new(uint32(40))}})
	fasePrueba(t, s, FaseSincronizando, 40)
	s.evento(&events.OfflineSyncPreview{Total: 12})
	fasePrueba(t, s, FaseSincronizando, -1)
	s.evento(&events.OfflineSyncCompleted{Count: 12})
	fasePrueba(t, s, FaseListo, 100)
	s.evento(&events.Disconnected{})
	fasePrueba(t, s, "", -1)
}

// Un historial que llega al 100 % deja listo sin esperar.
func TestHistorialAl100EsListo(t *testing.T) {
	s := nuevaSincronizacion(time.Hour)
	s.evento(&events.Connected{})
	s.evento(&events.HistorySync{Data: &waHistorySync.HistorySync{Progress: new(uint32(100))}})
	fasePrueba(t, s, FaseListo, 100)
}

// Sin señal clara, a los plazo de conectado queda listo.
func TestSincronizacionPlazoDeRespaldo(t *testing.T) {
	s := nuevaSincronizacion(30 * time.Millisecond)
	s.evento(&events.Connected{})
	limite := time.Now().Add(3 * time.Second)
	for time.Now().Before(limite) {
		if f, _ := s.estado(); f == FaseListo {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	fasePrueba(t, s, FaseListo, 100)
}

// Un temporizador de una conexión anterior no toca la actual.
func TestSincronizacionOtraEpocaNoCambia(t *testing.T) {
	s := nuevaSincronizacion(time.Hour)
	s.conectado()
	s.vencer(s.epoca - 1)
	fasePrueba(t, s, FaseSincronizando, -1)
	s.vencer(s.epoca)
	fasePrueba(t, s, FaseListo, 100)
}

// Sin cuenta conectada, la fase la da el estado de la conexión (desconectado, conectando).
func TestFaseDeClienteSinConexion(t *testing.T) {
	c, err := Abrir(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cerrar()
	if c.Fase() != FaseDesconectado || c.Progreso() != -1 {
		t.Fatalf("sin conexión: fase=%q progreso=%d", c.Fase(), c.Progreso())
	}
	c.sincro.conectando()
	if c.Fase() != FaseConectando || c.Progreso() != -1 {
		t.Fatalf("conectando: fase=%q progreso=%d", c.Fase(), c.Progreso())
	}
	c.sincro.reiniciar()
	if c.Fase() != FaseDesconectado {
		t.Fatalf("tras cortar: fase=%q", c.Fase())
	}
}
