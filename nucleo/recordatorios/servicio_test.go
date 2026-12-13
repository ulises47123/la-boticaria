package recordatorios

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	chatPrivado = "5491100000001@s.whatsapp.net"
	chatGrupo   = "120363000000000001@g.us"
	creadorA    = "5491100000002@s.whatsapp.net"
	creadorB    = "5491100000003@s.whatsapp.net"
)

// enviado es un mensaje que el doble entregó.
type enviado struct {
	chat, texto string
	menciones   []string
}

// envioDoble simula WhatsApp: se puede cortar la conexión y fallar los envíos.
type envioDoble struct {
	mu        sync.Mutex
	conectado bool
	falla     error
	enviados  []enviado
	intentos  int
}

func (e *envioDoble) Conectado() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.conectado
}

func (e *envioDoble) Enviar(_ context.Context, chat, texto string, menciones []string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.intentos++
	if !e.conectado {
		return ErrSinConexion
	}
	if e.falla != nil {
		return e.falla
	}
	e.enviados = append(e.enviados, enviado{chat, texto, menciones})
	return nil
}

// relojFalso es el reloj del test: solo avanza cuando el test lo dice.
type relojFalso struct {
	mu sync.Mutex
	t  time.Time
}

func (r *relojFalso) ahora() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.t
}

func (r *relojFalso) avanzar(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.t = r.t.Add(d)
}

// entorno arma un servicio en una carpeta temporal, con reloj falso y envío doble conectado.
func entorno(t *testing.T) (*Servicio, *envioDoble, *relojFalso, string) {
	t.Helper()
	carpeta := t.TempDir()
	reloj := &relojFalso{t: ahoraTest}
	envio := &envioDoble{conectado: true}
	s, err := Abrir(carpeta, Opciones{Envio: envio, Ahora: reloj.ahora, Pausa: func(time.Duration) {}})
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	t.Cleanup(s.Cerrar)
	return s, envio, reloj, carpeta
}

func TestVenceYManda(t *testing.T) {
	s, envio, reloj, _ := entorno(t)
	if _, err := s.Crear(chatPrivado, creadorA, "Ana", "en 20 minutos comprar pan"); err != nil {
		t.Fatal(err)
	}
	reloj.avanzar(19 * time.Minute)
	s.Disparar()
	if len(envio.enviados) != 0 {
		t.Fatalf("no debía salir antes de la hora: %+v", envio.enviados)
	}
	reloj.avanzar(time.Minute)
	s.Disparar()
	if len(envio.enviados) != 1 || envio.enviados[0].texto != "Recordatorio: comprar pan." {
		t.Fatalf("envíos: %+v", envio.enviados)
	}
	if envio.enviados[0].chat != chatPrivado || len(envio.enviados[0].menciones) != 0 {
		t.Fatalf("en privado va al mismo chat sin menciones: %+v", envio.enviados[0])
	}
	if n := len(s.Todos()); n != 0 {
		t.Fatalf("enviado y quitado de pendientes, quedan %d", n)
	}
}

func TestDesconectadoEsperaYMandaAlReconectar(t *testing.T) {
	s, envio, reloj, _ := entorno(t)
	envio.conectado = false
	s.Crear(chatPrivado, creadorA, "Ana", "en 5 minutos pan")
	reloj.avanzar(6 * time.Minute)
	s.Disparar()
	if len(envio.enviados) != 0 || len(s.Todos()) != 1 {
		t.Fatalf("sin conexión no se manda ni se descarta: %d envíos, %d pendientes", len(envio.enviados), len(s.Todos()))
	}
	if envio.intentos != 0 {
		t.Fatalf("sin conexión no cuenta como intento: %d", envio.intentos)
	}
	reloj.avanzar(10 * time.Minute)
	envio.mu.Lock()
	envio.conectado = true
	envio.mu.Unlock()
	s.AlConectar()
	if len(envio.enviados) != 1 || envio.enviados[0].texto != "Recordatorio: pan. (atrasado, era para las 10:05)" {
		t.Fatalf("al reconectar debía salir con atraso: %+v", envio.enviados)
	}
}

func TestAtrasoHastaDoceHoras(t *testing.T) {
	s, envio, reloj, _ := entorno(t)
	s.Crear(chatPrivado, creadorA, "Ana", "en 20 minutos pan")
	reloj.avanzar(3 * time.Hour)
	s.Disparar()
	if len(envio.enviados) != 1 || envio.enviados[0].texto != "Recordatorio: pan. (atrasado, era para las 10:20)" {
		t.Fatalf("atraso de 3 h: %+v", envio.enviados)
	}
}

func TestMasDeDoceHorasSeDescarta(t *testing.T) {
	s, envio, reloj, _ := entorno(t)
	s.Crear(chatPrivado, creadorA, "Ana", "en 20 minutos pan")
	reloj.avanzar(13 * time.Hour)
	s.Disparar()
	if len(envio.enviados) != 0 || len(s.Todos()) != 0 {
		t.Fatalf("más de 12 h de atraso: se descarta sin mandar (%d envíos, %d pendientes)", len(envio.enviados), len(s.Todos()))
	}
}

func TestReintentosYDescarte(t *testing.T) {
	s, envio, reloj, _ := entorno(t)
	envio.falla = errors.New("servidor caído")
	s.Crear(chatPrivado, creadorA, "Ana", "en 1 minuto pan")
	reloj.avanzar(time.Minute)
	s.Disparar() // intento 1: falla, reintenta en 30 s
	reloj.avanzar(29 * time.Second)
	s.Disparar() // todavía no toca
	if envio.intentos != 1 {
		t.Fatalf("antes de 30 s no debía reintentar: %d intentos", envio.intentos)
	}
	reloj.avanzar(time.Second)
	s.Disparar() // intento 2: falla, reintenta en 2 min
	reloj.avanzar(2 * time.Minute)
	s.Disparar() // intento 3: falla, reintenta en 10 min
	reloj.avanzar(10 * time.Minute)
	s.Disparar() // intento 4: falla y ya no hay más reintentos
	if envio.intentos != 4 {
		t.Fatalf("intentos: %d, se esperaban 4", envio.intentos)
	}
	if n := len(s.Todos()); n != 0 {
		t.Fatalf("agotados los reintentos debía descartarse, quedan %d", n)
	}
}

func TestMencionSoloAlCreadorEnGrupos(t *testing.T) {
	s, envio, reloj, _ := entorno(t)
	s.Crear(chatGrupo, creadorA, "Ana", "en 1 minuto comprar pan")
	s.Crear(chatGrupo, creadorB, "Beto", "en 1 minuto avisar a @todos y @everyone")
	reloj.avanzar(time.Minute)
	s.Disparar()
	if len(envio.enviados) != 2 {
		t.Fatalf("envíos: %+v", envio.enviados)
	}
	a := envio.enviados[0]
	if a.texto != "Recordatorio para @5491100000002: comprar pan." || len(a.menciones) != 1 || a.menciones[0] != creadorA {
		t.Fatalf("mención del creador: %+v", a)
	}
	b := envio.enviados[1]
	if len(b.menciones) != 1 || b.menciones[0] != creadorB {
		t.Fatalf("@todos no es mención, solo el creador: %+v", b)
	}
	if !strings.Contains(b.texto, "@todos y @everyone") {
		t.Fatalf("@todos y @everyone deben ir como texto: %q", b.texto)
	}
}

func TestPermisosBorrar(t *testing.T) {
	s, _, _, _ := entorno(t)
	r, _ := s.Crear(chatGrupo, creadorA, "Ana", "mañana a las 9 pan")
	if _, err := s.Borrar(r.ID, creadorB, false); err == nil {
		t.Fatal("otro usuario no puede borrar el recordatorio de Ana")
	}
	if n := len(s.Todos()); n != 1 {
		t.Fatalf("no debía borrarse, quedan %d", n)
	}
	if _, err := s.Borrar(r.ID, creadorB, true); err != nil {
		t.Fatalf("el dueño sí puede borrar: %v", err)
	}
	r2, _ := s.Crear(chatGrupo, creadorA, "Ana", "mañana a las 9 pan")
	if _, err := s.Borrar(r2.ID, creadorA, false); err != nil {
		t.Fatalf("el creador puede borrar: %v", err)
	}
	if _, err := s.Borrar("no-existe", creadorA, true); err == nil {
		t.Fatal("un id que no existe debe dar error")
	}
}

func TestListarVeLosSuyosOElDueno(t *testing.T) {
	s, _, _, _ := entorno(t)
	s.Crear(chatGrupo, creadorA, "Ana", "mañana a las 9 pan")
	s.Crear(chatGrupo, creadorB, "Beto", "mañana a las 10 leche")
	if n := len(s.Listar(chatGrupo, creadorA, false)); n != 1 {
		t.Fatalf("Ana ve solo los suyos: %d", n)
	}
	if n := len(s.Listar(chatGrupo, "", true)); n != 2 {
		t.Fatalf("el dueño ve todos los del chat: %d", n)
	}
	if n := len(s.Listar(chatPrivado, creadorA, false)); n != 0 {
		t.Fatalf("otro chat no aparece: %d", n)
	}
}

func TestLimitesPorPersonaChatYTotal(t *testing.T) {
	s, _, _, _ := entorno(t)
	for i := 0; i < MaxPorPersona; i++ {
		if _, err := s.Crear(chatPrivado, creadorA, "Ana", "mañana a las 9 pan"); err != nil {
			t.Fatalf("recordatorio %d: %v", i, err)
		}
	}
	if _, err := s.Crear(chatGrupo, creadorA, "Ana", "mañana a las 9 pan"); err == nil || !strings.Contains(err.Error(), "10") {
		t.Fatalf("el undécimo de una persona debe rechazarse: %v", err)
	}

	s2, _, _, _ := entorno(t)
	for i := 0; i < MaxPorChat; i++ {
		creador := fmt.Sprintf("549110000%04d@s.whatsapp.net", i)
		if _, err := s2.Crear(chatGrupo, creador, "X", "mañana a las 9 pan"); err != nil {
			t.Fatalf("chat %d: %v", i, err)
		}
	}
	if _, err := s2.Crear(chatGrupo, "otro@s.whatsapp.net", "Z", "mañana a las 9 pan"); err == nil || !strings.Contains(err.Error(), "30") {
		t.Fatalf("el 31 del chat debe rechazarse: %v", err)
	}

	s3, _, _, _ := entorno(t)
	s3.mu.Lock()
	for i := 0; i < MaxTotal; i++ {
		s3.items = append(s3.items, Recordatorio{ID: fmt.Sprintf("id%d", i), Chat: fmt.Sprintf("%d@g.us", i%40),
			Creador: fmt.Sprintf("%d@s.whatsapp.net", i), Texto: "x", Vence: ahoraTest.Add(time.Hour)})
	}
	s3.mu.Unlock()
	if _, err := s3.Crear(chatPrivado, creadorB, "B", "mañana a las 9 pan"); err == nil || !strings.Contains(err.Error(), "300") {
		t.Fatalf("el 301 en total debe rechazarse: %v", err)
	}
}

func TestPersistenciaYRecarga(t *testing.T) {
	s, _, _, carpeta := entorno(t)
	r, err := s.Crear(chatPrivado, creadorA, "Ana", "mañana a las 9 comprar pan")
	if err != nil {
		t.Fatal(err)
	}
	s.Cerrar()

	envio := &envioDoble{conectado: true}
	s2, err := Abrir(carpeta, Opciones{Envio: envio, Ahora: func() time.Time { return ahoraTest }, Pausa: func(time.Duration) {}})
	if err != nil {
		t.Fatalf("recargar: %v", err)
	}
	defer s2.Cerrar()
	todos := s2.Todos()
	if len(todos) != 1 || todos[0].ID != r.ID || todos[0].Texto != "comprar pan" || !todos[0].Vence.Equal(r.Vence) {
		t.Fatalf("recarga: %+v", todos)
	}
	entradas, _ := os.ReadDir(carpeta)
	for _, e := range entradas {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("quedó un temporal: %s", e.Name())
		}
	}
	if _, err := os.Stat(filepath.Join(carpeta, nombreArchivo)); err != nil {
		t.Fatalf("falta recordatorios.json: %v", err)
	}
}

func TestArchivoRotoNoArranca(t *testing.T) {
	carpeta := t.TempDir()
	os.WriteFile(filepath.Join(carpeta, nombreArchivo), []byte("{no es json"), 0o644)
	if _, err := Abrir(carpeta, Opciones{}); err == nil {
		t.Fatal("un archivo roto debe dar error al abrir")
	}
}

func TestExportarYPonerJSON(t *testing.T) {
	s, _, _, _ := entorno(t)
	s.Crear(chatPrivado, creadorA, "Ana", "mañana a las 9 pan")
	datos, err := s.ExportarJSON()
	if err != nil {
		t.Fatal(err)
	}
	s2, _, _, _ := entorno(t)
	if err := s2.PonerJSON(datos); err != nil {
		t.Fatalf("PonerJSON: %v", err)
	}
	if n := len(s2.Todos()); n != 1 {
		t.Fatalf("tras PonerJSON hay %d", n)
	}
	if err := s2.PonerJSON([]byte(`{"version":1,"recordatorios":[{"id":"x","chat":"","creador":"a","texto":"t","vence":"2026-12-13T12:00:00Z"}]}`)); err == nil {
		t.Fatal("un recordatorio sin chat no es válido")
	}
	if n := len(s2.Todos()); n != 1 {
		t.Fatalf("un JSON inválido no cambia nada, quedan %d", n)
	}
}

func TestAvisoSinPuntoDoble(t *testing.T) {
	s := &Servicio{}
	ahora := time.Date(2026, 12, 12, 10, 0, 0, 0, time.Local)
	for entrada, quiero := range map[string]string{
		"comprar pan.":    "Recordatorio: comprar pan.",
		"comprar pan":     "Recordatorio: comprar pan.",
		"¡cumple de Ana!": "Recordatorio: ¡cumple de Ana!",
	} {
		got, _ := s.textoDe(Recordatorio{Chat: "1@s.whatsapp.net", Texto: entrada, Vence: ahora}, ahora)
		if got != quiero {
			t.Errorf("%q -> %q, quería %q", entrada, got, quiero)
		}
	}
}
