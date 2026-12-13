// Puentes entre el paquete rag ("Mis notas") y los paquetes que lo usan (bot y api). Cada paquete define
// sus propios tipos chicos, así no se importan entre sí; acá solo se convierten.
package main

import (
	"context"
	"io"
	"time"

	"laboticaria/nucleo/api"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/rag"
)

// puenteBot cumple bot.Notas.
type puenteBot struct{ b *rag.Base }

func (p puenteBot) Activo() bool { return p.b.Config().Activo }

func (p puenteBot) Contexto(ctx context.Context, personal bool, pregunta string, ahora time.Time) ([]bot.Hallazgo, error) {
	hs, err := p.b.Contexto(ctx, personal, pregunta, ahora)
	if err != nil {
		return nil, err
	}
	out := make([]bot.Hallazgo, 0, len(hs))
	for _, h := range hs {
		out = append(out, bot.Hallazgo{Fuente: h.Fuente, Texto: h.Texto, Personal: h.Tipo == rag.AlcancePersonal})
	}
	return out, nil
}

func (p puenteBot) AgregarNota(tipo, texto string) error {
	_, err := p.b.AgregarNota(tipo, texto)
	return err
}

// puenteAPI cumple api.Notas y respaldo.RAG (por eso también tiene Exportar e ImportarRespaldo).
type puenteAPI struct{ b *rag.Base }

func (p puenteAPI) Activo() bool { return p.b.Config().Activo }

func (p puenteAPI) Ajustar(activo bool) error {
	c := p.b.Config()
	c.Activo = activo
	return p.b.Ajustar(c)
}

func aFuenteAPI(f rag.Fuente) api.FuenteNotas {
	return api.FuenteNotas{ID: f.ID, Nombre: f.Nombre, Formato: f.Formato, Tipo: f.Tipo, Creado: f.Creado,
		Fragmentos: f.Fragmentos, Bytes: f.Bytes}
}

func (p puenteAPI) Fuentes() []api.FuenteNotas {
	var out []api.FuenteNotas
	for _, f := range p.b.Fuentes() {
		out = append(out, aFuenteAPI(f))
	}
	return out
}

func (p puenteAPI) Caracteres() int { return p.b.Caracteres() }

func (p puenteAPI) Importar(tipo, nombre string, datos []byte) (api.FuenteNotas, error) {
	f, err := p.b.Importar(tipo, nombre, datos)
	return aFuenteAPI(f), err
}

func (p puenteAPI) AgregarNota(tipo, texto string) (api.FuenteNotas, error) {
	f, err := p.b.AgregarNota(tipo, texto)
	return aFuenteAPI(f), err
}

func (p puenteAPI) CambiarTipo(id, tipo string) error { return p.b.CambiarTipo(id, tipo) }

func (p puenteAPI) Borrar(id string) error { return p.b.Borrar(id) }

func (p puenteAPI) Exportar(w io.Writer) error { return p.b.Exportar(w) }

func (p puenteAPI) ImportarRespaldo(archivos map[string][]byte) error {
	return p.b.ImportarRespaldo(archivos)
}
