// Package alarmas guarda las alarmas pedidas con .alarma en <datos>/alarmas.json. El núcleo no las hace sonar:
// la app Android mira ese archivo, las programa en el reloj del sistema (AlarmManager) y suena aunque el motor
// esté apagado. Cambiar el formato del archivo obliga a cambiar Alarmas.java.
package alarmas

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"laboticaria/nucleo/recordatorios"
)

const (
	// Max es la cantidad de alarmas pendientes a la vez.
	Max           = 20
	nombreArchivo = "alarmas.json"
	// gracia es cuánto se conserva una alarma ya vencida, para que la app la haga sonar si llegó a leerla tarde.
	gracia = 5 * time.Minute
	// textoPorDefecto es el nombre de la alarma que se pide sin nombre.
	textoPorDefecto = "Alarma"
)

// Alarma es una alarma de una sola vez. VenceMs es el instante en milisegundos Unix (lo que usa Android).
type Alarma struct {
	ID      string `json:"id"`
	VenceMs int64  `json:"vence_ms"`
	Texto   string `json:"texto"`
}

// Vence es el instante en que suena.
func (a Alarma) Vence() time.Time { return time.UnixMilli(a.VenceMs) }

type archivo struct {
	Version int      `json:"version"`
	Alarmas []Alarma `json:"alarmas"`
}

// Servicio guarda las alarmas.
type Servicio struct {
	ruta  string
	ahora func() time.Time
	mu    sync.Mutex
	items []Alarma
}

// Abrir carga las alarmas de carpeta. ahora nil = reloj real.
func Abrir(carpeta string, ahora func() time.Time) (*Servicio, error) {
	if ahora == nil {
		ahora = time.Now
	}
	s := &Servicio{ruta: filepath.Join(carpeta, nombreArchivo), ahora: ahora}
	datos, err := os.ReadFile(s.ruta)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var a archivo
	if err := json.Unmarshal(datos, &a); err != nil {
		return nil, fmt.Errorf("%s: %w", nombreArchivo, err)
	}
	s.items = a.Alarmas
	return s, nil
}

// Crear entiende «7:00 levantarme», «mañana a las 6:30» o «en 20 minutos pizza» y guarda la alarma. Los errores
// de lectura y de límite son *recordatorios.Error con el texto para la persona.
func (s *Servicio) Crear(entrada string) (Alarma, error) {
	ahora := s.ahora()
	lectura, err := recordatorios.LeerAlarma(entrada, ahora)
	if errors.Is(err, recordatorios.ErrSinTexto) {
		lectura, err = recordatorios.LeerAlarma(entrada+" "+textoPorDefecto, ahora)
	}
	switch {
	case errors.Is(err, recordatorios.ErrSinCuando):
		return Alarma{}, &recordatorios.Error{Texto: "¿A qué hora? Ejemplo: .alarma 7:00 (también «mañana a las 6:30» o «en 20 minutos»)."}
	case errors.Is(err, recordatorios.ErrRepeticion):
		return Alarma{}, &recordatorios.Error{Texto: "Por ahora las alarmas suenan una sola vez."}
	case err != nil:
		return Alarma{}, err
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return Alarma{}, err
	}
	a := Alarma{ID: hex.EncodeToString(b[:]), VenceMs: lectura.Vence.UnixMilli(), Texto: lectura.Texto}

	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.pendientesLocked()) >= Max {
		return Alarma{}, &recordatorios.Error{Texto: fmt.Sprintf("Ya hay %d alarmas. Borrá alguna con .alarma borrar <número>.", Max)}
	}
	if err := s.guardarLocked(append(s.vigentesLocked(), a)); err != nil {
		return Alarma{}, err
	}
	return a, nil
}

// Listar devuelve las que todavía no sonaron, por hora.
func (s *Servicio) Listar() []Alarma {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.pendientesLocked()
	sort.SliceStable(out, func(i, j int) bool { return out[i].VenceMs < out[j].VenceMs })
	return out
}

// Borrar quita la alarma id.
func (s *Servicio) Borrar(id string) (Alarma, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	quedan := []Alarma{}
	var borrada *Alarma
	for _, a := range s.vigentesLocked() {
		if a.ID == id {
			a := a
			borrada = &a
			continue
		}
		quedan = append(quedan, a)
	}
	if borrada == nil {
		return Alarma{}, &recordatorios.Error{Texto: "No encontré esa alarma."}
	}
	if err := s.guardarLocked(quedan); err != nil {
		return Alarma{}, err
	}
	return *borrada, nil
}

// vigentesLocked son las que se conservan en el archivo: las pendientes y las que vencieron hace poco.
func (s *Servicio) vigentesLocked() []Alarma {
	desde := s.ahora().Add(-gracia)
	out := []Alarma{}
	for _, a := range s.items {
		if a.Vence().After(desde) {
			out = append(out, a)
		}
	}
	return out
}

func (s *Servicio) pendientesLocked() []Alarma {
	ahora := s.ahora()
	out := []Alarma{}
	for _, a := range s.items {
		if a.Vence().After(ahora) {
			out = append(out, a)
		}
	}
	return out
}

// guardarLocked escribe el archivo de una vez (temporal y renombrado): la app nunca lo lee a medias.
func (s *Servicio) guardarLocked(items []Alarma) error {
	datos, err := json.Marshal(archivo{Version: 1, Alarmas: items})
	if err != nil {
		return err
	}
	tmp := s.ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.ruta); err != nil {
		return err
	}
	s.items = items
	return nil
}
