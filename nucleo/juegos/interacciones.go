package juegos

// Interacciones de diversión: "{autor} abrazó a {objetivo}". El motor elige la frase; el GIF lo busca
// el bot con GifDeInteraccion (categoría de nekos.best o búsqueda). Frases de config.js de la
// boticaria JS. El escritorio no las tiene; quedan apagadas por defecto.

import "strings"

type interaccion struct {
	busqueda, categoria string
	frases, solo        []string // con {objetivo}, y las de cuando no se menciona a nadie
}

var interacciones = map[string]interaccion{
	"matar": {"anime kill gif", "shoot",
		[]string{"{autor} eliminó a {objetivo} en una batalla ficticia", "{autor} derrotó a {objetivo} sin piedad"},
		[]string{"{autor} se tropezó solo y quedó fuera de combate"}},
	"abrazar": {"anime hug gif", "hug",
		[]string{"{autor} abrazó a {objetivo}", "{autor} le dio un abrazo enorme a {objetivo}"},
		[]string{"{autor} se abrazó a sí mismo"}},
	"besar": {"anime kiss cheek gif", "peck",
		[]string{"{autor} le dio un beso a {objetivo}"},
		[]string{"{autor} le tiró un beso al aire"}},
	"golpear": {"anime punch gif", "punch",
		[]string{"{autor} golpeó a {objetivo}", "{autor} le dio una piña a {objetivo}"},
		[]string{"{autor} le pegó al aire"}},
	"saludar": {"anime wave hello gif", "wave",
		[]string{"{autor} saludó a {objetivo}"},
		[]string{"{autor} saludó a todos"}},
	"acariciar": {"anime head pat gif", "pat",
		[]string{"{autor} acarició a {objetivo}"},
		[]string{"{autor} se acarició la cabeza"}},
	"huir": {"anime running away gif", "run",
		[]string{"{autor} salió corriendo de {objetivo}"},
		[]string{"{autor} salió corriendo"}},
	"felicitar": {"anime congratulations clap gif", "clap",
		[]string{"{autor} felicitó a {objetivo}", "¡{autor} aplaude a {objetivo}!"},
		[]string{"{autor} se felicitó a sí mismo"}},
}

func esInteraccion(id string) bool {
	_, ok := interacciones[id]
	return ok
}

// GifDeInteraccion devuelve la búsqueda y la categoría de reserva con las que el bot busca el GIF
// de una interacción. ok=false si el ID no es una interacción.
func GifDeInteraccion(id string) (busqueda, categoria string, ok bool) {
	i, ok := interacciones[id]
	return i.busqueda, i.categoria, ok
}

// ejecutarInteraccion arma la frase. Toma el candado porque usa la fuente de azar del motor.
func (m *Motor) ejecutarInteraccion(ctx Contexto, id string) Respuesta {
	i := interacciones[id]
	m.mu.Lock()
	defer m.mu.Unlock()
	frases := i.solo
	var menciones []string
	objetivo := ""
	if ctx.Objetivo != "" {
		frases = i.frases
		objetivo = arroba(ctx.Objetivo)
		menciones = []string{ctx.Objetivo}
	}
	autor := plano(ctx.Nombre)
	if autor == "" {
		autor = "Alguien"
	}
	frase := frases[int(m.azar()*float64(len(frases)))]
	texto := strings.NewReplacer("{autor}", autor, "{objetivo}", objetivo).Replace(frase)
	return Respuesta{Texto: texto, Menciones: menciones}
}
