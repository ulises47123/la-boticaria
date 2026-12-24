package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/wa"
)

// Varios enlaces en un mismo /ins: se guardan en un archivo join-<id de quien pidió>.txt y se mandan de a uno,
// cada video en su mensaje, con @quienpidió primero y solo el título corto y la duración.

const (
	maxEnlacesJoin  = 10 // enlaces por mensaje; los demás se avisan y no se bajan
	largoTituloJoin = 60 // caracteres del título corto
)

var (
	// reEnlacesPegados separa enlaces escritos con coma o punto y coma y sin espacio entre ellos.
	reEnlacesPegados = regexp.MustCompile(`[,;|]+(https?://)`)
	reNoArchivo      = regexp.MustCompile(`[^0-9A-Za-z_-]`)
)

// enviadorVideoMencion manda videos y documentos con menciones en el pie. *wa.Cliente lo implementa.
type enviadorVideoMencion interface {
	EnviarVideoMencion(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, pie string, menciones []string, cita *wa.Cita) error
	EnviarDocumentoMencion(ctx context.Context, chat types.JID, datos []byte, mimetype, nombreArchivo, pie string, menciones []string, cita *wa.Cita) error
}

var (
	_ enviadorVideoMencion = (*wa.Cliente)(nil)
	_ enviadorVideoMencion = (*salidaCanal)(nil)
)

// pieSinMencion saca la línea de @quienpidió: el canal lo ve cualquiera y no tiene que llevar el número.
func pieSinMencion(pie string) string {
	if strings.HasPrefix(pie, "@") {
		_, resto, _ := strings.Cut(pie, "\n")
		return resto
	}
	return pie
}

func (s *salidaCanal) EnviarVideoMencion(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, pie string, menciones []string, cita *wa.Cita) error {
	p := wa.Publicacion{Tipo: "video", Datos: mp4, Segundos: segundos, Ancho: ancho, Alto: alto, Miniatura: miniatura, Pie: pieSinMencion(pie)}
	return s.pasar(ctx, chat, cita, []wa.Publicacion{p}, func(ctx context.Context, c *wa.Cita) error {
		if m, ok := s.Enviador.(enviadorVideoMencion); ok {
			return m.EnviarVideoMencion(ctx, chat, mp4, segundos, ancho, alto, miniatura, pie, menciones, c)
		}
		return s.Enviador.EnviarVideo(ctx, chat, mp4, segundos, ancho, alto, miniatura, pie, c)
	})
}

func (s *salidaCanal) EnviarDocumentoMencion(ctx context.Context, chat types.JID, datos []byte, mimetype, nombreArchivo, pie string, menciones []string, cita *wa.Cita) error {
	p := wa.Publicacion{Tipo: "documento", Datos: datos, Mimetype: mimetype, Nombre: nombreArchivo, Pie: pieSinMencion(pie)}
	return s.pasar(ctx, chat, cita, []wa.Publicacion{p}, func(ctx context.Context, c *wa.Cita) error {
		if m, ok := s.Enviador.(enviadorVideoMencion); ok {
			return m.EnviarDocumentoMencion(ctx, chat, datos, mimetype, nombreArchivo, pie, menciones, c)
		}
		return s.Enviador.EnviarDocumento(ctx, chat, datos, mimetype, nombreArchivo, pie, c)
	})
}

// enlacesDe devuelve los enlaces del texto en orden, sin repetidos y sin la puntuación que los sigue.
func enlacesDe(texto string) []string {
	var out []string
	vistos := map[string]bool{}
	for _, u := range reEnlace.FindAllString(reEnlacesPegados.ReplaceAllString(texto, " $1"), -1) {
		u = strings.TrimRight(u, `.,;|>"'`)
		if !vistos[u] {
			vistos[u] = true
			out = append(out, u)
		}
	}
	return out
}

// escribirJoin guarda los enlaces, uno por línea, en dir/join-<id>.txt y devuelve la ruta.
func escribirJoin(dir, usuario string, enlaces []string) (string, error) {
	ruta := filepath.Join(dir, "join-"+reNoArchivo.ReplaceAllString(numeroDeJID(usuario), "")+".txt")
	return ruta, os.WriteFile(ruta, []byte(strings.Join(enlaces, "\n")+"\n"), 0o600)
}

// leerJoin devuelve los enlaces de un archivo join.
func leerJoin(ruta string) ([]string, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	return enlacesDe(string(datos)), nil
}

// tituloCorto deja el título sin la descripción: en TikTok e Instagram el título trae todo el texto de la
// publicación. Corta en el primer hashtag y a largoTituloJoin caracteres, sin partir palabras.
func tituloCorto(titulo string) string {
	t := strings.Join(strings.Fields(titulo), " ")
	if i := strings.Index(" "+t, " #"); i >= 0 {
		t = strings.TrimSpace(t[:max(i-1, 0)])
	}
	if t == "" {
		return "Video"
	}
	r := []rune(t)
	if len(r) <= largoTituloJoin {
		return t
	}
	corto := string(r[:largoTituloJoin])
	if i := strings.LastIndexByte(corto, ' '); i > 0 {
		corto = corto[:i]
	}
	return strings.TrimRight(corto, " .,;:-") + "…"
}

// comandoVariosEnlaces atiende /ins con dos o más enlaces. Si uno falla, sigue con los demás y al final avisa
// cuáles no salieron. Es un solo pedido para los límites por usuario.
func (b *Bot) comandoVariosEnlaces(e *events.Message, enlaces []string, forzar bool, rx *reaccion) (string, string) {
	sobran := max(0, len(enlaces)-maxEnlacesJoin)
	enlaces = enlaces[:len(enlaces)-sobran]
	var detalles []string
	res, detalle := b.pedido(e, "join", strings.Join(enlaces, " "), textoDescargando(0), rx, func(ctx context.Context, p *progreso) error {
		dir, err := os.MkdirTemp("", "boticaria-join-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		ruta, err := escribirJoin(dir, usuarioDe(e), enlaces)
		if err != nil {
			return err
		}
		lista, err := leerJoin(ruta)
		if err != nil {
			return err
		}
		var fallas []string
		for i, enlace := range lista {
			if err := b.unoDeVarios(ctx, e, p, enlace, i+1, len(lista), forzar); err != nil {
				motivo, ok := textoUsuario(err)
				if !ok {
					motivo = "No se pudo bajar."
				}
				detalle := err.Error()
				var de descargas.ErrorUsuario
				if errors.As(err, &de) && de.Detalle != "" {
					detalle = de.Detalle
				}
				log.Printf("[bot] /ins varios: falló el enlace %d de %d: %s", i+1, len(lista), detalle)
				detalles = append(detalles, fmt.Sprintf("enlace %d: %s", i+1, detalle))
				fallas = append(fallas, enlace+"\n"+motivo)
			}
		}
		if len(fallas) > 0 {
			aviso := fmt.Sprintf("*No pude mandar %d de %d enlaces:*\n\n%s", len(fallas), len(lista), strings.Join(fallas, "\n\n"))
			if len(fallas) == len(lista) {
				return descargas.ErrorUsuario{Texto: aviso, Detalle: strings.Join(detalles, "; ")}
			}
			b.responder(e, aviso)
		}
		return nil
	})
	if sobran > 0 && (res == "ok" || res == "error_usuario") {
		b.responder(e, fmt.Sprintf("Bajo hasta %d enlaces por mensaje: quedaron %d sin bajar.", maxEnlacesJoin, sobran))
	}
	if detalle == "" {
		detalle = strings.Join(detalles, "; ")
	}
	return res, detalle
}

// unoDeVarios baja un enlace y lo manda con @quienpidió primero.
func (b *Bot) unoDeVarios(ctx context.Context, e *events.Message, p *progreso, enlace string, n, total int, forzar bool) error {
	cuenta := fmt.Sprintf(" (%d de %d)", n, total)
	p.actualizar(textoDescargando(0) + cuenta)
	r, err := b.bajarContenido(ctx, e, enlace, func(etapa descargas.Etapa, porcentaje int) {
		switch etapa {
		case descargas.EtapaDescargando:
			p.actualizar(textoDescargando(porcentaje) + cuenta)
		case descargas.EtapaConvirtiendo:
			p.actualizar(textoConvirtiendo + cuenta)
		}
	})
	if err != nil {
		return err
	}
	quien := usuarioDe(e)
	menciones := []string{quien}
	arroba := "@" + numeroDeJID(quien)
	titulo := "*" + tituloCorto(r.Titulo) + "*"
	if videos := r.Videos(); len(videos) > 0 {
		p.actualizar(textoEnviando)
		for _, v := range videos {
			pie := arroba + "\n" + titulo + "\n_Duración " + duracionTexto(v.Segundos) + "_"
			if err := b.enviar(ctx, func(ctx context.Context) error { return b.enviarVideoMencion(ctx, e, v, pie, menciones) }); err != nil {
				return err
			}
		}
		return b.enviarFotos(ctx, e, p, r, forzar, false)
	}
	// fotos: la mención va en un texto antes, porque pueden salir como sticker, que no lleva pie
	texto := arroba + "\n" + titulo
	if m, ok := b.envio.(enviadorMedios); ok {
		_, err = m.EnviarTextoMencion(ctx, e.Info.Chat, texto, menciones, citaDe(e))
	} else {
		_, err = b.envio.EnviarTexto(ctx, e.Info.Chat, texto, citaDe(e))
	}
	if err != nil {
		return err
	}
	return b.enviarFotos(ctx, e, p, r, forzar, false)
}

// enviarVideoMencion manda el video (o el documento) con el pie dado y la mención real.
func (b *Bot) enviarVideoMencion(ctx context.Context, e *events.Message, v *descargas.Video, pie string, menciones []string) error {
	chat, cita := e.Info.Chat, citaDe(e)
	m, ok := b.salida.(enviadorVideoMencion)
	if v.ComoDocumento {
		if ok {
			return m.EnviarDocumentoMencion(ctx, chat, v.MP4, "video/mp4", v.NombreArchivo, pie, menciones, cita)
		}
		return b.salida.EnviarDocumento(ctx, chat, v.MP4, "video/mp4", v.NombreArchivo, pie, cita)
	}
	miniatura := b.miniatura(ctx, v.MP4)
	if ok {
		return m.EnviarVideoMencion(ctx, chat, v.MP4, v.Segundos, v.Ancho, v.Alto, miniatura, pie, menciones, cita)
	}
	return b.salida.EnviarVideo(ctx, chat, v.MP4, v.Segundos, v.Ancho, v.Alto, miniatura, pie, cita)
}
