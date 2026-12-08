package bot

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.mau.fi/whatsmeow/types"
)

// Ajustes es lo que devuelve GET /ajustes.
type Ajustes struct {
	Responder        string          `json:"responder"`
	Permitidos       []string        `json:"permitidos"`
	Prefijos         []string        `json:"prefijos"`
	PaqueteNombre    string          `json:"paquete_nombre"`
	PaqueteAutor     string          `json:"paquete_autor"`
	Comandos         map[string]bool `json:"comandos"`
	ListaComandos    []Comando       `json:"lista_comandos"`
	Reacciones       Reacciones      `json:"reacciones"`
	Administradores  []string        `json:"administradores"`
	Pausado          bool            `json:"pausado"`
	JuegosActivos    bool            `json:"juegos_activos"`
	AvanzadasActivas bool            `json:"avanzadas_activas"`
}

// CambioAjustes es lo que acepta PUT /ajustes. Los campos ausentes no cambian.
// Comandos se mezcla con los valores actuales (solo cambian los ids que vienen).
type CambioAjustes struct {
	Responder        *string           `json:"responder"`
	Permitidos       *[]string         `json:"permitidos"`
	Prefijos         *[]string         `json:"prefijos"`
	PaqueteNombre    *string           `json:"paquete_nombre"`
	PaqueteAutor     *string           `json:"paquete_autor"`
	Comandos         map[string]bool   `json:"comandos"`
	Reacciones       *CambioReacciones `json:"reacciones"`
	Administradores  *[]string         `json:"administradores"`
	Pausado          *bool             `json:"pausado"`
	JuegosActivos    *bool             `json:"juegos_activos"`
	AvanzadasActivas *bool             `json:"avanzadas_activas"`
}

// CambioReacciones es el cambio parcial de reacciones: solo cambian los campos que vienen.
type CambioReacciones struct {
	Activas  *bool   `json:"activas"`
	Espera   *string `json:"espera"`
	Enviando *string `json:"enviando"`
	Listo    *string `json:"listo"`
	Error    *string `json:"error"`
}

// Límites de los textos que va al EXIF de los stickers, de los prefijos y de los emojis.
const (
	maxPaquete  = 100
	maxPrefijo  = 3
	maxPrefijos = 8
	maxEmoji    = 8
)

// Ajustes devuelve la configuración vigente.
func (b *Bot) Ajustes() Ajustes {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ajustesLocked()
}

func (b *Bot) ajustesLocked() Ajustes {
	comandos := make(map[string]bool, len(ListaComandos))
	for _, c := range ListaComandos {
		comandos[c.ID] = !hayApagado(b.cfg.Comandos, c.ID)
	}
	for _, i := range b.catalogoJuegos() {
		comandos[i.ID] = b.valorJuego(i.ID, i.PorDefecto)
	}
	return Ajustes{
		JuegosActivos:    b.cfg.JuegosActivos,
		AvanzadasActivas: b.cfg.AvanzadasActivas,
		Responder:        b.cfg.Responder,
		Permitidos:       append([]string{}, b.cfg.Permitidos...),
		Prefijos:         append([]string{}, b.cfg.Prefijos...),
		PaqueteNombre:    b.cfg.PaqueteNombre,
		PaqueteAutor:     b.cfg.PaqueteAutor,
		Comandos:         comandos,
		ListaComandos:    b.listaComandosLocked(),
		Reacciones:       b.cfg.Reacciones,
		Administradores:  append([]string{}, b.cfg.Administradores...),
		Pausado:          b.cfg.Pausado,
	}
}

// listaComandosLocked devuelve ListaComandos con el nombre del asistente (IA) y los ejemplos con el
// primer prefijo configurado. Debe llamarse con mu tomado.
func (b *Bot) listaComandosLocked() []Comando {
	nombre := "Mica"
	if b.ia != nil {
		if n := strings.TrimSpace(b.ia.Nombre()); n != "" {
			nombre = n
		}
	}
	prefijo := "/"
	if len(b.cfg.Prefijos) > 0 {
		prefijo = b.cfg.Prefijos[0]
	}
	out := make([]Comando, 0, len(ListaComandos))
	for _, c := range ListaComandos {
		if c.ID == comandoMica {
			c.Nombre = nombre + " (IA)"
			c.Ejemplo = "/" + strings.ToLower(nombre) + " ¿qué hora es?"
		}
		if strings.HasPrefix(c.Ejemplo, "/") {
			c.Ejemplo = prefijo + c.Ejemplo[1:]
		}
		out = append(out, c)
	}
	for _, i := range b.catalogoJuegos() {
		out = append(out, Comando{ID: i.ID, Nombre: i.Nombre, Descripcion: i.Descripcion, Ejemplo: i.Ejemplo,
			Categoria: i.Categoria, PorDefecto: i.PorDefecto})
	}
	return out
}

// hayApagado dice si el id figura como apagado en el mapa (ausente = encendido).
func hayApagado(m map[string]bool, id string) bool {
	v, ok := m[id]
	return ok && !v
}

// CambiarAjustes valida el cambio, lo aplica y lo guarda en config.json.
// Si algo no es válido, no cambia nada.
func (b *Bot) CambiarAjustes(c CambioAjustes) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	nueva := b.cfg
	nueva.Permitidos = append([]string(nil), b.cfg.Permitidos...)
	nueva.Prefijos = append([]string(nil), b.cfg.Prefijos...)
	nueva.Administradores = append([]string(nil), b.cfg.Administradores...)

	if c.Responder != nil {
		if !responderValido(*c.Responder) {
			return fmt.Errorf("responder debe ser %q, %q o %q", ResponderTodos, ResponderSoloYo, ResponderLista)
		}
		nueva.Responder = *c.Responder
	}
	if c.Permitidos != nil {
		lista, err := normalizarJIDs(*c.Permitidos)
		if err != nil {
			return err
		}
		nueva.Permitidos = lista
	}
	if c.Prefijos != nil {
		lista, err := validarPrefijos(*c.Prefijos)
		if err != nil {
			return err
		}
		nueva.Prefijos = lista
	}
	if c.PaqueteNombre != nil {
		if err := validarTexto("paquete_nombre", *c.PaqueteNombre); err != nil {
			return err
		}
		nueva.PaqueteNombre = strings.TrimSpace(*c.PaqueteNombre)
	}
	if c.PaqueteAutor != nil {
		if err := validarTexto("paquete_autor", *c.PaqueteAutor); err != nil {
			return err
		}
		nueva.PaqueteAutor = strings.TrimSpace(*c.PaqueteAutor)
	}
	if len(c.Comandos) > 0 {
		mapa := make(map[string]bool, len(b.cfg.Comandos)+len(c.Comandos))
		for id, v := range b.cfg.Comandos {
			mapa[id] = v
		}
		for id, v := range c.Comandos {
			if !idValido(id) {
				return fmt.Errorf("comando desconocido %q", id)
			}
			mapa[id] = v
		}
		nueva.Comandos = mapa
	}
	if c.Reacciones != nil {
		r, err := aplicarReacciones(b.cfg.Reacciones, *c.Reacciones)
		if err != nil {
			return err
		}
		nueva.Reacciones = r
	}
	if c.Administradores != nil {
		lista, err := normalizarAdministradores(*c.Administradores)
		if err != nil {
			return err
		}
		nueva.Administradores = lista
	}
	if c.Pausado != nil {
		nueva.Pausado = *c.Pausado
	}
	if c.JuegosActivos != nil {
		nueva.JuegosActivos = *c.JuegosActivos
	}
	if c.AvanzadasActivas != nil {
		nueva.AvanzadasActivas = *c.AvanzadasActivas
	}

	if err := b.guardarLocked(nueva); err != nil {
		return fmt.Errorf("no se pudo guardar la configuración: %w", err)
	}
	b.fijarPaqueteLocked()
	return nil
}

// aplicarReacciones mezcla el cambio parcial sobre las reacciones actuales y valida los emojis.
func aplicarReacciones(actual Reacciones, c CambioReacciones) (Reacciones, error) {
	r := actual
	if c.Activas != nil {
		r.Activas = *c.Activas
	}
	campos := []struct {
		nombre  string
		nuevo   *string
		destino *string
	}{
		{"espera", c.Espera, &r.Espera},
		{"enviando", c.Enviando, &r.Enviando},
		{"listo", c.Listo, &r.Listo},
		{"error", c.Error, &r.Error},
	}
	for _, f := range campos {
		if f.nuevo == nil {
			continue
		}
		v := strings.TrimSpace(*f.nuevo)
		if err := validarEmoji("reacciones."+f.nombre, v); err != nil {
			return actual, err
		}
		*f.destino = v
	}
	return r, nil
}

// validarEmoji: un emoji de hasta maxEmoji caracteres, sin espacios, letras ni dígitos.
func validarEmoji(campo, e string) error {
	if e == "" {
		return fmt.Errorf("%s: no puede estar vacío", campo)
	}
	if utf8.RuneCountInString(e) > maxEmoji {
		return fmt.Errorf("%s: como máximo %d caracteres", campo, maxEmoji)
	}
	for _, r := range e {
		if unicode.IsSpace(r) || unicode.IsControl(r) || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsNumber(r) {
			return fmt.Errorf("%s: tiene que ser un emoji", campo)
		}
	}
	return nil
}

// validarPrefijos: de 1 a maxPrefijos prefijos, cada uno de 1 a maxPrefijo caracteres, sin letras,
// dígitos, espacios ni "@". Los repetidos se quitan. Devuelve la lista limpia.
func validarPrefijos(prefijos []string) ([]string, error) {
	if len(prefijos) == 0 {
		return nil, errors.New("prefijos: hace falta al menos uno")
	}
	if len(prefijos) > maxPrefijos {
		return nil, fmt.Errorf("prefijos: como máximo %d", maxPrefijos)
	}
	var out []string
	vistos := map[string]bool{}
	for _, p := range prefijos {
		n := utf8.RuneCountInString(p)
		if n == 0 || n > maxPrefijo {
			return nil, fmt.Errorf("prefijo %q: debe tener entre 1 y %d caracteres", p, maxPrefijo)
		}
		for _, r := range p {
			switch {
			case unicode.IsSpace(r) || unicode.IsControl(r):
				return nil, fmt.Errorf("prefijo %q: no puede tener espacios", p)
			case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsNumber(r):
				return nil, fmt.Errorf("prefijo %q: no puede tener letras ni números", p)
			case r == '@':
				return nil, fmt.Errorf("prefijo %q: no puede tener @", p)
			}
		}
		if !vistos[p] {
			vistos[p] = true
			out = append(out, p)
		}
	}
	return out, nil
}

// normalizarAdministradores pasa los números (o JIDs) de los administradores a JID sin dispositivo.
// Acepta "5493..." o "+54 9 ..."; el espacio, el guion, el + y los paréntesis se ignoran.
func normalizarAdministradores(lista []string) ([]string, error) {
	var out []string
	vistos := map[string]bool{}
	for _, a := range lista {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		if !strings.Contains(a, "@") {
			a = strings.NewReplacer(" ", "", "-", "", "+", "", "(", "", ")", "").Replace(a)
			if !soloDigitos(a) {
				return nil, fmt.Errorf("administrador %q: tiene que ser un número de teléfono", a)
			}
			a += "@" + types.DefaultUserServer
		}
		jid, err := types.ParseJID(a)
		if err != nil || jid.User == "" || (jid.Server != types.DefaultUserServer && jid.Server != types.HiddenUserServer) {
			return nil, fmt.Errorf("administrador %q: número de teléfono inválido", a)
		}
		n := jid.ToNonAD().String()
		if !vistos[n] {
			vistos[n] = true
			out = append(out, n)
		}
	}
	return out, nil
}

// validarTexto limita el largo de un nombre de paquete o autor.
func validarTexto(campo, t string) error {
	if utf8.RuneCountInString(strings.TrimSpace(t)) > maxPaquete {
		return errors.New(campo + ": como máximo 100 caracteres")
	}
	return nil
}

// comandoEncendido dice si el comando (id de ListaComandos) está encendido.
func (b *Bot) comandoEncendido(id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !hayApagado(b.cfg.Comandos, id)
}

// paqueteFijable lo cumplen los conversores que guardan el nombre y autor del paquete
// (medios.Herramientas). Los dobles de test no lo cumplen y no hace falta.
type paqueteFijable interface {
	FijarPaquete(nombre, autor string)
}

// fijarPaquete pasa el nombre y autor del paquete al conversor (al arrancar).
func (b *Bot) fijarPaquete() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.fijarPaqueteLocked()
}

// fijarPaqueteLocked: debe llamarse con mu tomado.
func (b *Bot) fijarPaqueteLocked() {
	if p, ok := b.conv.(paqueteFijable); ok {
		p.FijarPaquete(b.cfg.PaqueteNombre, b.cfg.PaqueteAutor)
	}
}
