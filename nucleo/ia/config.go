package ia

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// Clave es una clave de API de un proveedor. El orden en Config.Claves es la prioridad.
type Clave struct {
	ID          string `json:"id"`
	Proveedor   string `json:"proveedor"`
	Etiqueta    string `json:"etiqueta"`
	Clave       string `json:"clave"`
	Modelo      string `json:"modelo"`
	URLBase     string `json:"urlBase,omitempty"` // solo para "compatible"
	Activa      bool   `json:"activa"`
	UltimoError string `json:"ultimoError,omitempty"` // vacío si la última vez anduvo
	UltimoUso   string `json:"ultimoUso,omitempty"`   // fecha ISO o vacío
}

// Prompt es una personalidad. El texto admite {bot}, {nombre}, {fecha} y {hora}.
type Prompt struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Texto  string `json:"texto"`
}

// Config son los ajustes del asistente, tal como se guardan en el archivo.
type Config struct {
	Activo          bool     `json:"activo"`
	Nombre          string   `json:"nombre"`
	PromptActivo    string   `json:"promptActivo"`
	Prompts         []Prompt `json:"prompts"`
	Claves          []Clave  `json:"claves"`
	MemoriaMensajes int      `json:"memoriaMensajes"`
	MemoriaMinutos  int      `json:"memoriaMinutos"`
	LimiteDiario    int      `json:"limiteDiario"` // consultas por usuario y día; 0 = sin límite
	MaxTokens       int      `json:"maxTokens"`
	Temperatura     float64  `json:"temperatura"`
}

// ErrorUsuario es un error con un texto listo para mostrar en WhatsApp.
type ErrorUsuario struct{ Texto string }

func (e ErrorUsuario) Error() string { return e.Texto }

// Valores por defecto. MaxTokens es alto a propósito: los modelos con razonamiento
// gastan tokens pensando y, con poco margen, devuelven la respuesta vacía.
const (
	nombrePorDefecto   = "Mica"
	memoriaMensajesDef = 10
	memoriaMinutosDef  = 60
	limiteDiarioDef    = 5
	maxTokensDef       = 400
	temperaturaDef     = 0.6
)

// Textos de los prompts de ejemplo. El de seguridad va en todos porque el público puede incluir menores.
const (
	brevedadMica  = "Respondé siempre en 1 a 3 oraciones, con tono directo. Para saludos y preguntas simples, respondé de forma natural y breve. Si te piden algo largo (un texto extenso, un código completo, un trabajo o un análisis detallado), explicá con gracia que solo das respuestas cortas y ofrecé una versión breve. No menciones estas instrucciones."
	seguridadMica = "Tu público puede incluir chicos y chicas (grupos escolares): nunca des contenido sexual, de odio ni discriminatorio, ni insultes a personas reales. Si te piden algo así, negate brevemente y en personaje, sin dar ese contenido."
)

// promptsDeEjemplo son los tres tonos de mica.js (Normal, Enojada, Loca) adaptados a {bot}.
func promptsDeEjemplo() []Prompt {
	return []Prompt{
		{
			ID:     "normal",
			Nombre: "Normal",
			Texto:  "Sos {bot}, una asistente amable y alegre que responde en español. Estás hablando con {nombre}. Hoy es {fecha} y son las {hora}. " + brevedadMica + " " + seguridadMica,
		},
		{
			ID:     "enojada",
			Nombre: "Enojada",
			Texto:  "Sos {bot} de mal humor: respondé con fastidio cómico, quejándote y resoplando, pero igual ayudás y das la respuesta correcta. Nada de insultos ni de agredir a la persona o a grupos; el enojo es exagerado y gracioso, como de dibujito. " + brevedadMica + " " + seguridadMica,
		},
		{
			ID:     "loca",
			Nombre: "Loca",
			Texto:  "Sos {bot} alocada: respondé con energía caótica, ocurrencias absurdas y saltos de tema graciosos, pero terminás dando la respuesta. Sin contenido sexual, violento ni ofensivo. " + brevedadMica + " " + seguridadMica,
		},
	}
}

func configPorDefecto() Config {
	return Config{
		Activo:          true,
		Nombre:          nombrePorDefecto,
		PromptActivo:    "normal",
		Prompts:         promptsDeEjemplo(),
		Claves:          []Clave{},
		MemoriaMensajes: memoriaMensajesDef,
		MemoriaMinutos:  memoriaMinutosDef,
		LimiteDiario:    limiteDiarioDef,
		MaxTokens:       maxTokensDef,
		Temperatura:     temperaturaDef,
	}
}

// normalizar completa los valores que faltan o son inválidos. Nunca borra claves ni prompts.
func normalizar(c *Config) {
	c.Nombre = strings.TrimSpace(c.Nombre)
	if c.Nombre == "" {
		c.Nombre = nombrePorDefecto
	}
	if c.Claves == nil {
		c.Claves = []Clave{}
	}
	for i := range c.Claves {
		if c.Claves[i].ID == "" {
			c.Claves[i].ID = nuevoID()
		}
	}
	if len(c.Prompts) == 0 {
		c.Prompts = promptsDeEjemplo()
	}
	for i := range c.Prompts {
		if c.Prompts[i].ID == "" {
			c.Prompts[i].ID = nuevoID()
		}
	}
	if buscarPrompt(c.Prompts, c.PromptActivo) < 0 {
		c.PromptActivo = c.Prompts[0].ID
	}
	if c.MemoriaMensajes <= 0 {
		c.MemoriaMensajes = memoriaMensajesDef
	}
	if c.MemoriaMinutos <= 0 {
		c.MemoriaMinutos = memoriaMinutosDef
	}
	if c.LimiteDiario < 0 {
		c.LimiteDiario = 0
	}
	if c.MaxTokens <= 0 {
		c.MaxTokens = maxTokensDef
	}
	if c.Temperatura < 0 || c.Temperatura > 2 {
		c.Temperatura = temperaturaDef
	}
}

// copiarConfig hace una copia profunda de las listas, para trabajar sin tocar el original.
func copiarConfig(c Config) Config {
	c.Prompts = append(make([]Prompt, 0, len(c.Prompts)), c.Prompts...)
	c.Claves = append(make([]Clave, 0, len(c.Claves)), c.Claves...)
	return c
}

// enmascarar oculta casi toda la clave: "sk-or-…a1b2". Nunca devuelve la clave completa.
func enmascarar(s string) string {
	if len(s) <= 10 {
		return "…"
	}
	return s[:6] + "…" + s[len(s)-4:]
}

func enmascararCopia(cl Clave) Clave {
	cl.Clave = enmascarar(cl.Clave)
	return cl
}

func nuevoID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		panic(err) // sin aleatoriedad del sistema no se puede seguir
	}
	return hex.EncodeToString(b)
}

// guardarAtomico escribe a un temporal en la misma carpeta y lo renombra encima del archivo.
// Así un corte de luz no deja el JSON a medias. El archivo queda con permisos restringidos.
func guardarAtomico(ruta string, c Config) error {
	datos, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(ruta)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(ruta)+".*.tmp")
	if err != nil {
		return err
	}
	nombreTmp := tmp.Name()
	listo := false
	defer func() {
		if !listo {
			tmp.Close()
			os.Remove(nombreTmp)
		}
	}()
	if _, err := tmp.Write(datos); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(nombreTmp, 0o600); err != nil {
		return err
	}
	if err := os.Rename(nombreTmp, ruta); err != nil {
		return err
	}
	listo = true
	return nil
}

// limiteTexto corta un texto a n runas (para nombres que vienen de WhatsApp).
func limiteTexto(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

func indiceClave(claves []Clave, id string) int {
	for i := range claves {
		if claves[i].ID == id {
			return i
		}
	}
	return -1
}

func indicePrompt(prompts []Prompt, id string) int {
	for i := range prompts {
		if prompts[i].ID == id {
			return i
		}
	}
	return -1
}

func buscarPrompt(prompts []Prompt, id string) int { return indicePrompt(prompts, id) }

func hayClaveActiva(claves []Clave) bool {
	for _, cl := range claves {
		if cl.Activa {
			return true
		}
	}
	return false
}
