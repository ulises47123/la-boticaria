// Motor de IA: configuración, claves, prompts y memoria. Las consultas están en responder.go
// y la comunicación HTTP con los proveedores en cliente.go.
package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const tiempoIntento = 45 * time.Second // tiempo máximo por intento a un proveedor

var errNoExiste = errors.New("No encontré esa clave.")

// Motor guarda la configuración en disco y atiende las consultas.
// Todo lo que cambia (cfg, pausas, usuarios, diario) se toca con mu tomado.
type Motor struct {
	mu       sync.Mutex
	ruta     string
	cfg      Config
	pausas   map[string]time.Time  // claves en pausa por 429 (solo RAM)
	usuarios map[string]*usuario   // memoria temporal por usuario (solo RAM)
	diario   map[string]*conteoDia // consultas de hoy por usuario (solo RAM)
	ahora    func() time.Time      // reloj; los tests lo cambian
	timeout  time.Duration         // tiempo máximo por intento
	cliente  *http.Client
}

// Nuevo carga la configuración de rutaConfig. Si el archivo no existe, lo crea con valores por defecto.
func Nuevo(rutaConfig string) (*Motor, error) {
	m := &Motor{
		ruta:     rutaConfig,
		pausas:   map[string]time.Time{},
		usuarios: map[string]*usuario{},
		diario:   map[string]*conteoDia{},
		ahora:    time.Now,
		timeout:  tiempoIntento,
		cliente:  &http.Client{},
	}
	datos, err := os.ReadFile(rutaConfig)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		m.cfg = configPorDefecto()
		normalizar(&m.cfg)
		if err := guardarAtomico(rutaConfig, m.cfg); err != nil {
			return nil, fmt.Errorf("no pude crear la configuración de IA: %w", err)
		}
	case err != nil:
		return nil, fmt.Errorf("no pude leer la configuración de IA: %w", err)
	default:
		if err := json.Unmarshal(datos, &m.cfg); err != nil {
			return nil, fmt.Errorf("la configuración de IA (%s) está rota: %w", rutaConfig, err)
		}
		normalizar(&m.cfg)
	}
	return m, nil
}

// Config devuelve una copia de la configuración con las claves enmascaradas.
func (m *Motor) Config() Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := copiarConfig(m.cfg)
	for i := range c.Claves {
		c.Claves[i].Clave = enmascarar(c.Claves[i].Clave)
	}
	return c
}

// cambiarLocked aplica fn a una copia, la guarda y recién entonces la adopta.
// Si el guardado falla, la configuración en memoria queda como estaba. Requiere m.mu.
func (m *Motor) cambiarLocked(fn func(c *Config) error) error {
	nueva := copiarConfig(m.cfg)
	if err := fn(&nueva); err != nil {
		return err
	}
	normalizar(&nueva)
	if err := guardarAtomico(m.ruta, nueva); err != nil {
		return fmt.Errorf("no pude guardar la configuración de IA: %w", err)
	}
	m.cfg = nueva
	return nil
}

// guardarLocked guarda la configuración actual (por ejemplo, después de un error de clave). Requiere m.mu.
func (m *Motor) guardarLocked() error {
	if err := guardarAtomico(m.ruta, m.cfg); err != nil {
		// el error no lleva claves: solo la ruta y el motivo del sistema
		fmt.Fprintf(os.Stderr, "[ia] no pude guardar la configuración: %v\n", err)
		return err
	}
	return nil
}

// Ajustar cambia ajustes generales y guarda. No permite tocar Claves ni Prompts.
func (m *Motor) Ajustar(fn func(c *Config)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cambiarLocked(func(c *Config) error {
		claves, prompts := c.Claves, c.Prompts
		fn(c)
		c.Claves, c.Prompts = claves, prompts
		return nil
	})
}

// AgregarClave guarda una clave nueva al final de la lista (la prioridad más baja).
// Si el formato no parece del proveedor, no la rechaza: deja el aviso en UltimoError.
// Devuelve la clave con el valor enmascarado.
func (m *Motor) AgregarClave(proveedor, etiqueta, clave, modelo, urlBase string) (Clave, error) {
	p, ok := buscarProveedor(proveedor)
	if !ok {
		return Clave{}, fmt.Errorf("no conozco el proveedor %q", proveedor)
	}
	cl := Clave{ID: nuevoID(), Proveedor: p.ID, Activa: true}
	cl.Etiqueta = strings.TrimSpace(etiqueta)
	if cl.Etiqueta == "" {
		cl.Etiqueta = p.Nombre
	}
	cl.Clave = limpiarClave(clave)
	if cl.Clave == "" {
		return Clave{}, errors.New("Falta la clave.")
	}
	modeloElegido, err := modeloFinal(p, modelo)
	if err != nil {
		return Clave{}, err
	}
	cl.Modelo = modeloElegido
	if p.ID == "compatible" {
		u, err := normalizarURLBase(urlBase)
		if err != nil {
			return Clave{}, err
		}
		cl.URLBase = u
	}
	cl.UltimoError = avisoPrefijo(p, cl.Clave)

	m.mu.Lock()
	defer m.mu.Unlock()
	err = m.cambiarLocked(func(c *Config) error {
		c.Claves = append(c.Claves, cl)
		return nil
	})
	if err != nil {
		return Clave{}, err
	}
	return enmascararCopia(cl), nil
}

// EditarClave cambia los campos que no son nil. Devuelve la clave con el valor enmascarado.
func (m *Motor) EditarClave(id string, etiqueta, clave, modelo, urlBase *string, activa *bool) (Clave, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var editada Clave
	err := m.cambiarLocked(func(c *Config) error {
		i := indiceClave(c.Claves, id)
		if i < 0 {
			return errNoExiste
		}
		cl := c.Claves[i]
		p, _ := buscarProveedor(cl.Proveedor)
		if etiqueta != nil {
			cl.Etiqueta = strings.TrimSpace(*etiqueta)
			if cl.Etiqueta == "" {
				cl.Etiqueta = p.Nombre
			}
		}
		if clave != nil {
			k := limpiarClave(*clave)
			if k == "" {
				return errors.New("La clave no puede quedar vacía.")
			}
			cl.Clave = k
			cl.UltimoError = avisoPrefijo(p, k)
		}
		if modelo != nil {
			mm, err := modeloFinal(p, *modelo)
			if err != nil {
				return err
			}
			cl.Modelo = mm
		}
		if urlBase != nil && p.ID == "compatible" {
			u, err := normalizarURLBase(*urlBase)
			if err != nil {
				return err
			}
			cl.URLBase = u
		}
		if activa != nil {
			cl.Activa = *activa
		}
		c.Claves[i] = cl
		editada = cl
		return nil
	})
	if err != nil {
		return Clave{}, err
	}
	delete(m.pausas, id) // al editarla, se le da otra oportunidad
	return enmascararCopia(editada), nil
}

// BorrarClave quita una clave de la lista.
func (m *Motor) BorrarClave(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	err := m.cambiarLocked(func(c *Config) error {
		i := indiceClave(c.Claves, id)
		if i < 0 {
			return errNoExiste
		}
		c.Claves = append(c.Claves[:i], c.Claves[i+1:]...)
		return nil
	})
	if err == nil {
		delete(m.pausas, id)
	}
	return err
}

// MoverClave cambia la prioridad de una clave. posicion es 0-based; si es mayor que la
// cantidad de claves, la clave queda al final. Un valor negativo es error.
func (m *Motor) MoverClave(id string, posicion int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cambiarLocked(func(c *Config) error {
		i := indiceClave(c.Claves, id)
		if i < 0 {
			return errNoExiste
		}
		if posicion < 0 {
			return errors.New("La posición no puede ser negativa.")
		}
		if posicion >= len(c.Claves) {
			posicion = len(c.Claves) - 1
		}
		cl := c.Claves[i]
		resto := append(c.Claves[:i:i], c.Claves[i+1:]...)
		nueva := make([]Clave, 0, len(c.Claves))
		nueva = append(nueva, resto[:posicion]...)
		nueva = append(nueva, cl)
		nueva = append(nueva, resto[posicion:]...)
		c.Claves = nueva
		return nil
	})
}

// GuardarPrompt crea un prompt (ID vacío) o actualiza uno existente. Devuelve el prompt guardado.
func (m *Motor) GuardarPrompt(p Prompt) (Prompt, error) {
	p.Nombre = strings.TrimSpace(p.Nombre)
	p.Texto = strings.TrimSpace(p.Texto)
	if p.Nombre == "" {
		return Prompt{}, errors.New("Ponele un nombre al prompt.")
	}
	if p.Texto == "" {
		return Prompt{}, errors.New("El prompt no puede estar vacío.")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	err := m.cambiarLocked(func(c *Config) error {
		if p.ID == "" {
			p.ID = nuevoID()
			c.Prompts = append(c.Prompts, p)
			return nil
		}
		i := indicePrompt(c.Prompts, p.ID)
		if i < 0 {
			return errors.New("No encontré ese prompt.")
		}
		c.Prompts[i] = p
		return nil
	})
	if err != nil {
		return Prompt{}, err
	}
	return p, nil
}

// BorrarPrompt quita un prompt. No deja borrar el último, ni el que está en uso
// (primero hay que activar otro con Ajustar).
func (m *Motor) BorrarPrompt(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cambiarLocked(func(c *Config) error {
		i := indicePrompt(c.Prompts, id)
		if i < 0 {
			return errors.New("No encontré ese prompt.")
		}
		if len(c.Prompts) == 1 {
			return errors.New("No podés borrar el último prompt.")
		}
		if id == c.PromptActivo {
			return errors.New("Ese prompt está en uso. Activá otro antes de borrarlo.")
		}
		c.Prompts = append(c.Prompts[:i], c.Prompts[i+1:]...)
		return nil
	})
}

// Olvidar borra la memoria de conversación de ese usuario. No toca su cupo del día.
func (m *Motor) Olvidar(usuarioID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.usuarios[usuarioID]; ok {
		u.historia = nil
		u.gen++ // una consulta en vuelo no debe volver a guardar lo que se olvidó
	}
}

// ProbarClave hace una consulta mínima real y actualiza UltimoError. Devuelve los milisegundos que tardó.
func (m *Motor) ProbarClave(ctx context.Context, id string) (int, error) {
	cl, err := m.claveCopia(id)
	if err != nil {
		return 0, err
	}
	inicio := time.Now()
	status, datos, cab, err := m.pedir(ctx, cl, http.MethodPost, "/chat/completions", map[string]any{
		"model":      cl.Modelo,
		"messages":   []mensaje{{Role: "user", Content: "Respondé solo: ok"}},
		"max_tokens": 16,
	})
	ms := int(time.Since(inicio).Milliseconds())
	if err == nil {
		err = validarProbe(status, datos, cab, m)
	}
	motivo := ""
	if err != nil {
		motivo = err.Error()
	}
	m.mu.Lock()
	if i := indiceClave(m.cfg.Claves, id); i >= 0 {
		m.cfg.Claves[i].UltimoError = motivo
		if err == nil {
			m.cfg.Claves[i].UltimoUso = m.ahora().Format(time.RFC3339) // la prueba también cuenta como uso
		}
		m.guardarLocked()
	}
	m.mu.Unlock()
	return ms, err
}

// claveCopia devuelve una copia de la clave (con el valor real) para usarla sin el lock.
func (m *Motor) claveCopia(id string) (Clave, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := indiceClave(m.cfg.Claves, id)
	if i < 0 {
		return Clave{}, errNoExiste
	}
	return m.cfg.Claves[i], nil
}

// Activo dice si el asistente está encendido (el bot ignora el comando si no lo está).
func (m *Motor) Activo() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg.Activo
}

// Nombre devuelve el nombre del asistente (Mica por defecto). El comando /<nombre> también lo acepta.
func (m *Motor) Nombre() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg.Nombre
}
