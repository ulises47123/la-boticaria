package ia

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"
	"unicode"
)

const (
	maxRespuesta   = 600 // caracteres (runas) que se devuelven a WhatsApp
	msgFallaGral   = "%s no pudo responder en este momento. Probá de nuevo más tarde."
	msgSinClaves   = "Todavía no hay ninguna clave de IA cargada. Agregá una desde el panel."
	nombreGenerico = "amigo"
)

var (
	reBloqueThink   = regexp.MustCompile(`(?is)<think>.*?</think>`)
	reCierreThink   = regexp.MustCompile(`(?i)</think>`)
	reAperturaThink = regexp.MustCompile(`(?i)<think>`)
)

// Responder contesta a un usuario. usuarioID (el número) solo sirve como clave interna: nunca se envía
// al proveedor. nombreUsuario es el nombre que le ponen en WhatsApp.
func (m *Motor) Responder(ctx context.Context, usuarioID, nombreUsuario, texto string) (string, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return "", ErrorUsuario{Texto: "Escribí tu pregunta después del comando."}
	}

	m.mu.Lock()
	if !m.cfg.Activo {
		m.mu.Unlock()
		return "", ErrorUsuario{Texto: fmt.Sprintf("%s está apagada por ahora.", m.cfg.Nombre)}
	}
	if !hayClaveActiva(m.cfg.Claves) {
		m.mu.Unlock()
		return "", ErrorUsuario{Texto: msgSinClaves}
	}
	u := m.tomarUsuario(usuarioID)
	m.mu.Unlock()
	defer m.soltarUsuario(u)

	u.turno.Lock() // las consultas de un mismo usuario se atienden de a una
	defer u.turno.Unlock()

	m.mu.Lock()
	c := copiarConfig(m.cfg)
	ahora := m.ahora()
	m.barrerMemoria(ahora)
	dia := diaDe(ahora)
	cd := m.diario[usuarioID]
	if cd == nil || cd.dia != dia {
		cd = &conteoDia{dia: dia}
		m.diario[usuarioID] = cd
	}
	if c.LimiteDiario > 0 && cd.n >= c.LimiteDiario {
		m.mu.Unlock()
		return "", ErrorUsuario{Texto: fmt.Sprintf("Has alcanzado tus %d consultas de hoy con %s.\nSe renuevan mañana a las 00:00.", c.LimiteDiario, c.Nombre)}
	}
	cd.n++ // se reserva; si todas las claves fallan, se devuelve
	if ahora.Sub(u.ultimo) > time.Duration(c.MemoriaMinutos)*time.Minute {
		u.historia = nil // se olvidó por tiempo
	}
	u.ultimo = ahora
	historia := append([]mensaje(nil), u.historia...)
	gen := u.gen
	m.mu.Unlock()

	mensajes := make([]mensaje, 0, len(historia)+2)
	mensajes = append(mensajes, mensaje{Role: "system", Content: renderPrompt(textoPrompt(c), c.Nombre, nombreUsuario, ahora)})
	mensajes = append(mensajes, historia...)
	mensajes = append(mensajes, mensaje{Role: "user", Content: texto})

	for _, cl := range c.Claves {
		if !cl.Activa || m.enPausa(cl.ID) {
			continue
		}
		respuesta, err := m.llamarProveedor(ctx, cl, mensajes, c.MaxTokens, c.Temperatura)
		if err == nil {
			m.mu.Lock()
			m.registrarExitoLocked(cl.ID, ahora)
			if u.gen == gen {
				u.historia = recortar(append(u.historia,
					mensaje{Role: "user", Content: texto},
					mensaje{Role: "assistant", Content: respuesta}), m.cfg.MemoriaMensajes)
			}
			m.mu.Unlock()
			return respuesta, nil
		}
		log.Printf("[ia] clave %s: %v", cl.ID, err) // el error nunca lleva la clave
		m.mu.Lock()
		m.registrarFalloLocked(cl.ID, err, m.ahora())
		m.mu.Unlock()
		if ctx.Err() != nil {
			break
		}
	}

	m.mu.Lock()
	if cd.dia == dia && cd.n > 0 {
		cd.n--
	}
	m.mu.Unlock()
	return "", ErrorUsuario{Texto: fmt.Sprintf(msgFallaGral, c.Nombre)}
}

// enPausa dice si la clave está pausada por un 429 todavía.
func (m *Motor) enPausa(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	hasta, ok := m.pausas[id]
	return ok && m.ahora().Before(hasta)
}

// registrarExitoLocked anota que la clave anduvo. Requiere m.mu.
func (m *Motor) registrarExitoLocked(id string, ahora time.Time) {
	if i := indiceClave(m.cfg.Claves, id); i >= 0 {
		m.cfg.Claves[i].UltimoError = ""
		m.cfg.Claves[i].UltimoUso = ahora.Format(time.RFC3339)
	}
	delete(m.pausas, id)
	m.guardarLocked()
}

// registrarFalloLocked anota el motivo del fallo y, si fue un 429, pausa la clave sin borrarla. Requiere m.mu.
func (m *Motor) registrarFalloLocked(id string, err error, ahora time.Time) {
	if i := indiceClave(m.cfg.Claves, id); i >= 0 {
		m.cfg.Claves[i].UltimoError = err.Error()
	}
	var f *fallo
	if errors.As(err, &f) && f.pausa > 0 {
		m.pausas[id] = ahora.Add(f.pausa)
	}
	m.guardarLocked()
}

// textoPrompt devuelve el texto del prompt activo (o uno de respaldo si no se encuentra).
func textoPrompt(c Config) string {
	if i := buscarPrompt(c.Prompts, c.PromptActivo); i >= 0 {
		return c.Prompts[i].Texto
	}
	return "Sos {bot}, una asistente amable."
}

// renderPrompt reemplaza {bot}, {nombre}, {fecha} y {hora}. Si el prompt no menciona {nombre},
// agrega una línea para que el modelo sepa cómo llamar a la persona.
func renderPrompt(texto, bot, nombreUsuario string, ahora time.Time) string {
	nombre := nombreParaPrompt(nombreUsuario)
	local := ahora.In(time.Local)
	r := strings.NewReplacer(
		"{bot}", bot,
		"{nombre}", nombre,
		"{fecha}", local.Format("02/01/2006"),
		"{hora}", local.Format("15:04"),
	)
	out := r.Replace(texto)
	if !strings.Contains(texto, "{nombre}") {
		out += "\nEstás hablando con " + nombre + ". Llamalo por ese nombre, nunca por su número."
	}
	return out
}

// nombreParaPrompt limpia el nombre de WhatsApp. Si parece un número de teléfono o está vacío, usa "amigo".
func nombreParaPrompt(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	digitos, letras := 0, 0
	for _, r := range s {
		switch {
		case unicode.IsDigit(r):
			digitos++
		case unicode.IsLetter(r):
			letras++
		}
	}
	if s == "" || (digitos >= 7 && letras == 0) {
		return nombreGenerico
	}
	return limiteTexto(s, 40)
}

// limpiarRespuesta descarta el razonamiento (<think>…</think>, o lo que haya sin abrir o sin cerrar)
// y recorta el texto a maxRespuesta caracteres, cortando en el último punto si se puede.
func limpiarRespuesta(texto string) string {
	t := reBloqueThink.ReplaceAllString(texto, "")
	if cierres := reCierreThink.FindAllStringIndex(t, -1); len(cierres) > 0 {
		t = t[cierres[len(cierres)-1][1]:] // había razonamiento sin abrir: me quedo con lo que sigue
	}
	if apertura := reAperturaThink.FindStringIndex(t); apertura != nil {
		t = t[:apertura[0]] // razonamiento sin cerrar: descarto desde ahí
	}
	t = strings.TrimSpace(t)
	r := []rune(t)
	if len(r) > maxRespuesta {
		corte := r[:maxRespuesta]
		fin := -1
		for i := len(corte) - 1; i > 0; i-- {
			if strings.ContainsRune(".!?\n", corte[i]) {
				fin = i
				break
			}
		}
		if fin > 0 {
			t = string(corte[:fin+1])
		} else {
			t = strings.TrimSpace(string(corte)) + "…"
		}
	}
	return strings.TrimSpace(t)
}
