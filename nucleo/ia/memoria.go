package ia

import (
	"sync"
	"time"
)

// mensaje es un turno del chat en formato OpenAI.
type mensaje struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// usuario es la memoria temporal de una persona (solo RAM). Los campos se guardan con Motor.mu,
// salvo turno, que serializa las consultas de un mismo usuario.
type usuario struct {
	turno    sync.Mutex // una consulta a la vez por usuario
	historia []mensaje
	ultimo   time.Time // última actividad
	gen      int       // sube al olvidar; una consulta en vuelo no guarda si cambió
	enUso    int       // consultas que tienen una referencia a este usuario
}

// conteoDia son las consultas de hoy de un usuario.
type conteoDia struct {
	dia string
	n   int
}

func diaDe(t time.Time) string { return t.In(time.Local).Format("2006-01-02") }

// tomarUsuario devuelve (creándolo si hace falta) el estado de un usuario y marca que está en uso.
// Requiere m.mu.
func (m *Motor) tomarUsuario(id string) *usuario {
	u := m.usuarios[id]
	if u == nil {
		u = &usuario{}
		m.usuarios[id] = u
	}
	u.enUso++
	return u
}

// soltarUsuario quita la marca de uso que puso tomarUsuario.
func (m *Motor) soltarUsuario(u *usuario) {
	m.mu.Lock()
	u.enUso--
	m.mu.Unlock()
}

// barrerMemoria borra la memoria de quien lleva mucho sin hablar y los conteos de días viejos.
// No toca el cupo de hoy de nadie: olvidar la charla no da consultas gratis. Requiere m.mu.
func (m *Motor) barrerMemoria(ahora time.Time) {
	ttl := time.Duration(m.cfg.MemoriaMinutos) * time.Minute
	for id, u := range m.usuarios {
		if u.enUso == 0 && ahora.Sub(u.ultimo) > ttl {
			delete(m.usuarios, id)
		}
	}
	hoy := diaDe(ahora)
	for id, cd := range m.diario {
		if cd.dia != hoy {
			delete(m.diario, id)
		}
	}
}

// recortar deja solo los últimos max mensajes (los más recientes).
func recortar(h []mensaje, max int) []mensaje {
	if len(h) <= max {
		return h
	}
	return append([]mensaje(nil), h[len(h)-max:]...)
}

// claveMemoriaNotas es la clave de la memoria de charla con notas de un usuario en un chat. Lleva un separador
// que no puede aparecer en un JID, así no choca con la memoria general de nadie.
func claveMemoriaNotas(usuarioID, chatID string) string {
	return prefijoMemoriaNotas(usuarioID) + chatID
}

func prefijoMemoriaNotas(usuarioID string) string { return usuarioID + "\x00notas\x00" }
