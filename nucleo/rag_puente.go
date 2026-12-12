// Puentes entre el paquete rag ("Mis notas") y los paquetes que lo usan (bot y api). Cada paquete define
// sus propios tipos chicos, así no se importan entre sí; acá solo se convierten.
package main

import (
	"context"
	"io"
	"sort"
	"time"

	"laboticaria/nucleo/api"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/rag"
)

// puenteBot cumple bot.Notas.
type puenteBot struct{ b *rag.Base }

func (p puenteBot) Activo() bool { return p.b.Config().Activo }

func (p puenteBot) BaseDeChat(chat string, esChatPropio bool) (string, bool) {
	return p.b.BaseDeChat(chat, esChatPropio)
}

func (p puenteBot) Buscar(ctx context.Context, base, pregunta string, ahora time.Time) ([]bot.Hallazgo, error) {
	hs, err := p.b.Buscar(ctx, base, pregunta, ahora)
	if err != nil {
		return nil, err
	}
	out := make([]bot.Hallazgo, 0, len(hs))
	for _, h := range hs {
		out = append(out, bot.Hallazgo{Fuente: h.Fuente, Texto: h.Texto})
	}
	return out, nil
}

func (p puenteBot) AgregarNota(base, texto string) error {
	_, err := p.b.AgregarNota(base, texto)
	return err
}

func (p puenteBot) Bases() []bot.BaseNotas {
	var out []bot.BaseNotas
	for _, b := range p.b.Config().Bases {
		out = append(out, bot.BaseNotas{ID: b.ID, Nombre: b.Nombre})
	}
	return out
}

func (p puenteBot) AsignarBase(chat, base, nombreChat string) error {
	return p.b.AsignarBase(chat, base, nombreChat)
}

// puenteAPI cumple api.Notas y respaldo.RAG (por eso también tiene Exportar e ImportarRespaldo).
type puenteAPI struct{ b *rag.Base }

func (p puenteAPI) Config() api.AjustesNotas {
	c := p.b.Config()
	return api.AjustesNotas{Activo: c.Activo, TopK: c.TopK, ClaveEmbeddings: c.ClaveEmbeddings, ModeloEmbeddings: c.ModeloEmbeddings}
}

func (p puenteAPI) Ajustar(a api.AjustesNotas) error {
	c := p.b.Config()
	c.Activo, c.TopK, c.ClaveEmbeddings, c.ModeloEmbeddings = a.Activo, a.TopK, a.ClaveEmbeddings, a.ModeloEmbeddings
	return p.b.Ajustar(c)
}

func (p puenteAPI) Bases() []api.BaseNotas {
	var out []api.BaseNotas
	for _, b := range p.b.Config().Bases {
		out = append(out, api.BaseNotas{ID: b.ID, Nombre: b.Nombre})
	}
	return out
}

func (p puenteAPI) ChatsConBase() []api.ChatBase {
	var out []api.ChatBase
	for chat, bc := range p.b.Config().BasePorChat {
		out = append(out, api.ChatBase{Chat: chat, Base: bc.Base, Nombre: bc.Nombre})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Chat < out[j].Chat })
	return out
}

func (p puenteAPI) CrearBase(nombre string) (api.BaseNotas, error) {
	b, err := p.b.CrearBase(nombre)
	return api.BaseNotas{ID: b.ID, Nombre: b.Nombre}, err
}

func (p puenteAPI) RenombrarBase(id, nombre string) error { return p.b.RenombrarBase(id, nombre) }
func (p puenteAPI) BorrarBase(id string) error            { return p.b.BorrarBase(id) }

func (p puenteAPI) AsignarBase(chat, base, nombreChat string) error {
	return p.b.AsignarBase(chat, base, nombreChat)
}

func aFuenteAPI(f rag.Fuente) api.FuenteNotas {
	return api.FuenteNotas{ID: f.ID, Nombre: f.Nombre, Tipo: f.Tipo, Base: f.Base, Creado: f.Creado,
		Fragmentos: f.Fragmentos, Bytes: f.Bytes}
}

func (p puenteAPI) Fuentes(base string) []api.FuenteNotas {
	var out []api.FuenteNotas
	for _, f := range p.b.Fuentes(base) {
		out = append(out, aFuenteAPI(f))
	}
	return out
}

func (p puenteAPI) Importar(base, nombre string, datos []byte) (api.FuenteNotas, error) {
	f, err := p.b.Importar(base, nombre, datos)
	return aFuenteAPI(f), err
}

func (p puenteAPI) AgregarNota(base, texto string) (api.FuenteNotas, error) {
	f, err := p.b.AgregarNota(base, texto)
	return aFuenteAPI(f), err
}

func (p puenteAPI) Borrar(id string) error { return p.b.Borrar(id) }

func (p puenteAPI) Buscar(ctx context.Context, base, pregunta string, ahora time.Time) ([]api.HallazgoNotas, error) {
	hs, err := p.b.Buscar(ctx, base, pregunta, ahora)
	if err != nil {
		return nil, err
	}
	out := make([]api.HallazgoNotas, 0, len(hs))
	for _, h := range hs {
		out = append(out, api.HallazgoNotas{FuenteID: h.FuenteID, Fuente: h.Fuente, Texto: h.Texto, Puntaje: h.Puntaje})
	}
	return out, nil
}

func (p puenteAPI) Exportar(w io.Writer) error { return p.b.Exportar(w) }

func (p puenteAPI) ImportarRespaldo(archivos map[string][]byte) error {
	return p.b.ImportarRespaldo(archivos)
}
