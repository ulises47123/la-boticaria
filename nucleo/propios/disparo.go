package propios

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	largoMensajeSinPrefijo = 60 // mensajes más largos no disparan los comandos sin prefijo
	esperaBienvenida       = 10 * time.Second
)

var reMencionParcial = regexp.MustCompile(`@(\{\d*)?$`)

// referencias son los valores con los que se rellenan las plantillas.
type referencias struct {
	nombre, objetivo, grupo, bot string
	hayObjetivo                  bool
	menciones                    []string
}

func armarReferencias(p Pedido) referencias {
	r := referencias{grupo: p.Grupo, bot: p.Bot, nombre: p.Nombre, menciones: []string{}}
	if p.UsuarioID != "" {
		r.menciones = append(r.menciones, p.UsuarioID)
		r.nombre = "@{1}"
	}
	if p.Objetivo != "" {
		r.menciones = append(r.menciones, p.Objetivo)
		r.objetivo = "@{" + strconv.Itoa(len(r.menciones)) + "}"
		r.hayObjetivo = true
	} else if p.NombreObjetivo != "" {
		r.objetivo = p.NombreObjetivo
		r.hayObjetivo = true
	}
	return r
}

func (r referencias) expandir(t string) string {
	return reMarcas.ReplaceAllStringFunc(t, func(m string) string {
		switch m {
		case "{nombre}":
			return r.nombre
		case "{objetivo}":
			return r.objetivo
		case "{grupo}":
			return r.grupo
		case "{bot}":
			return r.bot
		}
		return m
	})
}

// Resolver elige, para este pedido, el comando que responde (o ninguno). Elige al azar entre las
// variantes, aplica la antirrepetición por chat y comando y resuelve las plantillas.
// Devuelve false si no hay nada que mandar.
func (a *Almacen) Resolver(p Pedido) (Respuesta, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := a.ahora()
	if p.Evento != "" {
		return a.resolverEvento(p, ahora)
	}
	texto := strings.TrimSpace(p.Texto)
	prefijo := p.ConPrefijo
	if strings.HasPrefix(texto, "/") {
		prefijo = true
		texto = strings.TrimSpace(texto[1:])
	}
	norm := plano(texto)
	if norm == "" {
		return Respuesta{}, false
	}
	largo := utf8.RuneCountInString(strings.TrimSpace(p.Texto))
	palabra := plano(p.Palabra)

	// Gana el disparo más largo que encaje (así "buenos días" le gana a "buenos").
	var elegido *Comando
	mejor := 0
	for i := range a.comandos {
		c := &a.comandos[i]
		if !c.Activo || (c.ConPrefijo && !prefijo) || (!c.ConPrefijo && !prefijo && largo > largoMensajeSinPrefijo) {
			continue
		}
		if c.SoloGrupos && !p.EsGrupo {
			continue
		}
		for _, d := range c.Disparos {
			k := plano(d)
			if k == "" || a.reservados[k] || (palabra != "" && k != palabra) {
				continue
			}
			if empiezaCon(norm, k) && len(k) > mejor {
				elegido, mejor = c, len(k)
			}
		}
	}
	if elegido == nil {
		return Respuesta{}, false
	}
	return a.responder(elegido, p, ahora)
}

// empiezaCon dice si el texto normalizado es la palabra o empieza con ella seguida de espacio.
func empiezaCon(texto, disparo string) bool {
	return texto == disparo || strings.HasPrefix(texto, disparo+" ")
}

// resolverEvento: una bienvenida o una despedida. Hay como mucho una por grupo cada 10 segundos.
func (a *Almacen) resolverEvento(p Pedido, ahora time.Time) (Respuesta, bool) {
	if !p.EsGrupo {
		return Respuesta{}, false
	}
	if ult, ok := a.eventos[p.ChatID]; ok && ahora.Sub(ult) < esperaBienvenida {
		return Respuesta{}, false
	}
	var cands []*Comando
	for i := range a.comandos {
		c := &a.comandos[i]
		if !c.Activo {
			continue
		}
		if (p.Evento == EventoEntrar && c.AlEntrar) || (p.Evento == EventoSalir && c.AlSalir) {
			cands = append(cands, c)
		}
	}
	if len(cands) == 0 {
		return Respuesta{}, false
	}
	r, ok := a.responder(cands[a.azar(len(cands))], p, ahora)
	if !ok {
		return Respuesta{}, false
	}
	a.eventos[p.ChatID] = ahora
	a.podar(ahora)
	return r, true
}

// responder aplica la antirrepetición y arma la respuesta de un comando ya elegido.
func (a *Almacen) responder(c *Comando, p Pedido, ahora time.Time) (Respuesta, bool) {
	clave := p.ChatID + "|" + c.ID
	espera := time.Duration(c.EsperaSegundos) * time.Second
	if ult, ok := a.usadas[clave]; ok && ahora.Sub(ult) < espera {
		return Respuesta{}, false
	}
	r, ok := a.armar(c, p)
	if !ok {
		return Respuesta{}, false
	}
	a.usadas[clave] = ahora
	a.podar(ahora)
	return r, true
}

// armar arma el texto y el archivo de un comando. Las plantillas que piden un objetivo que no hay
// se descartan; si no queda ninguna, se usa TextoSinObjetivo.
func (a *Almacen) armar(c *Comando, p Pedido) (Respuesta, bool) {
	ref := armarReferencias(p)
	sinObjetivo := c.PideObjetivo && !ref.hayObjetivo

	var texto string
	if sinObjetivo {
		texto = ref.expandir(c.TextoSinObjetivo)
	} else {
		var posibles []string
		for _, t := range c.Textos {
			if strings.Contains(t, "{objetivo}") && !ref.hayObjetivo {
				continue
			}
			posibles = append(posibles, t)
		}
		switch {
		case len(posibles) > 0:
			texto = ref.expandir(posibles[a.azar(len(posibles))])
		case c.TextoSinObjetivo != "":
			texto = ref.expandir(c.TextoSinObjetivo)
		}
	}

	ruta, tipo := "", RespuestaTexto
	if !sinObjetivo {
		ruta, tipo = a.elegirMedio(c)
	}
	if texto == "" && ruta == "" {
		return Respuesta{}, false
	}
	return Respuesta{
		Texto:     recortar(texto),
		Menciones: ref.menciones,
		Ruta:      ruta,
		Tipo:      tipo,
	}, true
}

// elegirMedio saca al azar una imagen o un GIF del comando. Las acciones prefieren el GIF; las
// respuestas, la imagen. Devuelve la ruta para mandar y el tipo, o "" si no hay nada.
func (a *Almacen) elegirMedio(c *Comando) (string, string) {
	orden := []struct {
		ids  []string
		tipo string
	}{{c.Imagenes, TipoImagen}, {c.Gifs, TipoGif}}
	if c.Tipo == TipoAccion {
		orden[0], orden[1] = orden[1], orden[0]
	}
	for _, g := range orden {
		var validos []Archivo
		for _, id := range g.ids {
			if f, ok := a.buscar(id); ok && f.Tipo == g.tipo {
				validos = append(validos, f)
			}
		}
		if len(validos) == 0 {
			continue
		}
		f := validos[a.azar(len(validos))]
		if f.Tipo == TipoGif {
			return a.rutaEnvio(f), RespuestaGif
		}
		return a.rutaEnvio(f), RespuestaImagen
	}
	return "", ""
}

// recortar deja el texto en máximo 500 caracteres sin partir una mención por la mitad.
func recortar(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= maxTextoRunes {
		return s
	}
	s = strings.TrimSpace(string([]rune(s)[:maxTextoRunes]))
	return reMencionParcial.ReplaceAllString(s, "")
}

// podar tira las antirrepeticiones viejas (más de una hora; la espera máxima es menor) para que el
// mapa no crezca sin límite.
func (a *Almacen) podar(ahora time.Time) {
	if len(a.usadas) > 5000 {
		for k, t := range a.usadas {
			if ahora.Sub(t) > time.Hour {
				delete(a.usadas, k)
			}
		}
	}
	if len(a.eventos) > 5000 {
		for k, t := range a.eventos {
			if ahora.Sub(t) > time.Hour {
				delete(a.eventos, k)
			}
		}
	}
}

// GifDeAccion busca un comando de tipo "accion" activo cuyo disparo sea disparo (sin distinguir
// mayúsculas ni tildes) y devuelve, al azar, la ruta del MP4 de uno de sus GIF. ok=false si no hay
// ningún comando o no tiene GIF listo. Lo usa el bot para las interacciones con GIF.
func (a *Almacen) GifDeAccion(disparo string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	k := plano(disparo)
	if k == "" {
		return "", false
	}
	var rutas []string
	for i := range a.comandos {
		c := &a.comandos[i]
		if !c.Activo || c.Tipo != TipoAccion {
			continue
		}
		encaja := false
		for _, d := range c.Disparos {
			if plano(d) == k {
				encaja = true
				break
			}
		}
		if !encaja {
			continue
		}
		for _, id := range c.Gifs {
			if f, ok := a.buscar(id); ok {
				if p := a.rutaEnvio(f); fileExiste(p) {
					rutas = append(rutas, p)
				}
			}
		}
		if len(rutas) > 0 {
			break
		}
	}
	if len(rutas) == 0 {
		return "", false
	}
	return rutas[a.azar(len(rutas))], true
}

func fileExiste(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
