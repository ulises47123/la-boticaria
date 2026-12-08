package bot

import (
	"sync"
	"time"
)

// Entrada es una línea del registro: comando, resultado y duración.
// No guarda chats, textos ni contenido de mensajes ajenos. Detalle es el dato técnico de un error de
// descarga (salida de yt-dlp, gallery-dl o ffmpeg): nunca se manda al chat, solo queda aquí y en el log.
type Entrada struct {
	Hora       time.Time `json:"hora"`
	Comando    string    `json:"comando"`
	Resultado  string    `json:"resultado"`
	DuracionMs int64     `json:"duracion_ms"`
	Detalle    string    `json:"detalle,omitempty"`
}

// Registro es un log circular en memoria.
type Registro struct {
	mu       sync.Mutex
	entradas []Entrada
	max      int
}

// NuevoRegistro crea un registro que guarda hasta max entradas.
func NuevoRegistro(max int) *Registro {
	return &Registro{max: max}
}

// Agregar anota una entrada; si está lleno, descarta la más vieja.
func (r *Registro) Agregar(e Entrada) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entradas = append(r.entradas, e)
	if len(r.entradas) > r.max {
		r.entradas = append([]Entrada(nil), r.entradas[len(r.entradas)-r.max:]...)
	}
}

// Ultimas devuelve hasta n entradas, de la más vieja a la más nueva.
func (r *Registro) Ultimas(n int) []Entrada {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n <= 0 || n > len(r.entradas) {
		n = len(r.entradas)
	}
	out := make([]Entrada, n)
	copy(out, r.entradas[len(r.entradas)-n:])
	return out
}
