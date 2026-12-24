package bot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/wa"
)

// dobleVarios suma a dobleExt los envíos de video y documento con mención.
type dobleVarios struct{ *dobleExt }

func (d *dobleVarios) EnviarVideoMencion(_ context.Context, _ types.JID, _ []byte, _, _, _ int, _ []byte, pie string, menciones []string, _ *wa.Cita) error {
	d.reg("video:" + pie + "|" + strings.Join(menciones, ","))
	return nil
}

func (d *dobleVarios) EnviarDocumentoMencion(_ context.Context, _ types.JID, _ []byte, _, _, pie string, menciones []string, _ *wa.Cita) error {
	d.reg("documento:" + pie + "|" + strings.Join(menciones, ","))
	return nil
}

// bajadorVarios da un resultado o un error por enlace, y convierte archivos.
type bajadorVarios struct {
	bajadorFalso
	porEnlace map[string]*descargas.Resultado
	archivos  []string
}

func (f *bajadorVarios) Contenido(_ context.Context, url string, _ descargas.Avance) (*descargas.Resultado, error) {
	f.anotar(url)
	if r := f.porEnlace[url]; r != nil {
		return r, nil
	}
	return nil, descargas.ErrorUsuario{Texto: "Ese video es privado.", Detalle: "privado"}
}

func (f *bajadorVarios) Archivo(_ context.Context, datos []byte, titulo string, _ descargas.Avance) (*descargas.Video, error) {
	f.archivos = append(f.archivos, titulo+":"+string(datos))
	return &descargas.Video{Titulo: titulo, Segundos: 5, MP4: []byte("mp4"), Ancho: 640, Alto: 360}, nil
}

func videoDe(titulo string) *descargas.Resultado {
	return &descargas.Resultado{Titulo: titulo, Video: &descargas.Video{Titulo: titulo, Segundos: 75, MP4: []byte("mp4")}}
}

// sinProgreso quita las ediciones del mensaje de progreso.
func sinProgreso(eventos []string) []string {
	var out []string
	for _, e := range eventos {
		if !strings.HasPrefix(e, "editar:") {
			out = append(out, e)
		}
	}
	return out
}

func nuevoBotVarios(bj Descargas) (*Bot, *grabador) {
	g := &grabador{ident: []types.JID{yo}}
	b := nuevoBotDescargas(g, nil, bj, grupo.String())
	b.envio = &dobleVarios{&dobleExt{grabador: g}}
	b.salida = &salidaCanal{Enviador: b.envio, b: b, lotes: map[string]*lote{}} // los resultados salen por el mismo doble
	return b, g
}

func TestInsVariosEnlaces(t *testing.T) {
	bj := &bajadorVarios{porEnlace: map[string]*descargas.Resultado{
		"https://a.com/1": videoDe("Receta fácil #cocina #viral con todos los pasos"),
		"https://c.com/3": videoDe("Otro"),
	}}
	b, g := nuevoBotVarios(bj)
	correr(b, evento(grupo, "V1", texto("/ins https://a.com/1 https://b.com/2\nhttps://c.com/3 https://a.com/1"), false))
	if quiero := []string{"https://a.com/1", "https://b.com/2", "https://c.com/3"}; !reflect.DeepEqual(bj.lista(), quiero) {
		t.Errorf("bajó %q; quiero %q", bj.lista(), quiero)
	}
	id := otro.String()
	quiero := []string{
		"texto:⬇️ *Descargando*…",
		"video:@" + otro.User + "\n*Receta fácil*\n_Duración 1:15_|" + id,
		"video:@" + otro.User + "\n*Otro*\n_Duración 1:15_|" + id,
		"texto:*No pude mandar 1 de 3 enlaces:*\n\nhttps://b.com/2\nEse video es privado.",
	}
	if got := sinProgreso(g.lista()); !reflect.DeepEqual(got, quiero) {
		t.Errorf("envíos:\n got  %q\n want %q", got, quiero)
	}
	if sobras, _ := filepath.Glob(filepath.Join(os.TempDir(), "boticaria-join-*")); len(sobras) > 0 {
		t.Errorf("quedaron archivos join sin borrar: %q", sobras)
	}
}

func TestInsVariosFotosYTope(t *testing.T) {
	bj := &bajadorVarios{porEnlace: map[string]*descargas.Resultado{}}
	var enlaces []string
	for i := range maxEnlacesJoin + 2 {
		u := fmt.Sprintf("https://a.com/%d", i)
		enlaces = append(enlaces, u)
		bj.porEnlace[u] = &descargas.Resultado{Titulo: "Fotos", Fotos: []descargas.Foto{fotoPrueba(false, false)}}
	}
	b, g := nuevoBotVarios(bj)
	correr(b, evento(grupo, "V2", texto("/ins "+strings.Join(enlaces, " ")), false))
	if n := len(bj.lista()); n != maxEnlacesJoin {
		t.Errorf("bajó %d enlaces; el tope es %d", n, maxEnlacesJoin)
	}
	got := sinProgreso(g.lista())
	if got[1] != "mencion:@"+otro.User+"\n*Fotos*|"+otro.String() || got[2] != "imagen:image/jpeg:" {
		t.Errorf("primera foto: %q", got[1:3])
	}
	if ultimo := got[len(got)-1]; !strings.Contains(ultimo, "quedaron 2 sin bajar") {
		t.Errorf("falta el aviso del tope: %q", ultimo)
	}
}

func TestInsVariosTodosFallan(t *testing.T) {
	b, g := nuevoBotVarios(&bajadorVarios{})
	correr(b, evento(grupo, "V3", texto("/ins https://a.com/1 https://b.com/2"), false))
	got := g.lista()
	if !strings.HasPrefix(got[len(got)-1], "texto:*No pude mandar 2 de 2 enlaces:*") || got[len(got)-2] != "editar:msg-1:"+textoNoSeBajo {
		t.Errorf("envíos: %q", got)
	}
}

func TestJoinNombreYContenido(t *testing.T) {
	enlaces := []string{"https://a.com/1", "https://b.com/2?x=1"}
	ruta, err := escribirJoin(t.TempDir(), otro.String(), enlaces)
	if err != nil {
		t.Fatal(err)
	}
	if quiero := "join-" + otro.User + ".txt"; filepath.Base(ruta) != quiero {
		t.Errorf("nombre %q; quiero %q", filepath.Base(ruta), quiero)
	}
	if got, err := leerJoin(ruta); err != nil || !reflect.DeepEqual(got, enlaces) {
		t.Errorf("leerJoin = %q, %v", got, err)
	}
}

func TestEnlacesDe(t *testing.T) {
	got := enlacesDe("mirá https://a.com/1,https://b.com/2; https://c.com/v?u=https://d.com/3.")
	if quiero := []string{"https://a.com/1", "https://b.com/2", "https://c.com/v?u=https://d.com/3"}; !reflect.DeepEqual(got, quiero) {
		t.Errorf("enlacesDe = %q; quiero %q", got, quiero)
	}
}

func TestTituloCorto(t *testing.T) {
	for in, quiero := range map[string]string{
		"Un título":                    "Un título",
		"#solo #etiquetas":             "Video",
		"":                             "Video",
		"El tema C# en vivo":           "El tema C# en vivo",
		"Hola #a":                      "Hola",
		strings.Repeat("palabra ", 12): "palabra palabra palabra palabra palabra palabra palabra…",
	} {
		if got := tituloCorto(in); got != quiero {
			t.Errorf("tituloCorto(%q) = %q; quiero %q", in, got, quiero)
		}
	}
}

func documento(nombre, mime string, peso uint64) *waE2E.Message {
	return &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{FileName: ptrStr(nombre), Mimetype: ptrStr(mime), FileLength: &peso}}
}

func TestInsConvierteArchivoCitado(t *testing.T) {
	bj := &bajadorVarios{}
	b, g := nuevoBotVarios(bj)
	correr(b, evento(grupo, "C1", conCita("/ins", "ORIG", documento("viaje.mkv", "application/octet-stream", 1000)), false))
	if !reflect.DeepEqual(bj.archivos, []string{"viaje:datos"}) {
		t.Errorf("convirtió %q", bj.archivos)
	}
	got := sinProgreso(g.lista())
	if got[len(got)-1] != "video:5:640x360:mini=false:*viaje*\n_Duración 0:05_" {
		t.Errorf("envíos: %q", got)
	}
}

func TestInsArchivoQueNoSirve(t *testing.T) {
	casos := map[string]struct {
		m     *waE2E.Message
		aviso string
	}{
		"pdf":    {conCita("/ins", "O", documento("a.pdf", "application/pdf", 10)), textoConvertirNo},
		"foto":   {imagen("/ins"), textoConvertirNo},
		"pesado": {conCita("/ins", "O", documento("a.mkv", "video/x-matroska", maxBytesConvertir+1)), textoConvertirPesado},
		"nada":   {texto("/ins"), textoFaltaEnlace},
	}
	for nombre, c := range casos {
		bj := &bajadorVarios{}
		b, g := nuevoBotVarios(bj)
		correr(b, evento(grupo, "N-"+nombre, c.m, false))
		if got := g.lista(); !reflect.DeepEqual(got, []string{"texto:" + c.aviso}) || len(bj.archivos) > 0 {
			t.Errorf("%s: envíos %q", nombre, got)
		}
	}
}

func TestInsDescargaDeWhatsAppFalla(t *testing.T) {
	b, g := nuevoBotVarios(&bajadorVarios{})
	g.errDescarga = errors.New("sin red")
	correr(b, evento(grupo, "C2", conCita("/ins", "O", documento("a.mp4", "video/mp4", 10)), false))
	if got := g.lista(); got[len(got)-1] != "texto:"+textoNoBajoDetalle {
		t.Errorf("envíos: %q", got)
	}
}

// TestInsPublicacionMixta: todos los videos, después las fotos y el aviso de lo que quedó afuera, con un
// enlace y con varios.
func TestInsPublicacionMixta(t *testing.T) {
	mixta := videoDe("Viaje")
	mixta.MasVideos = []*descargas.Video{{Titulo: "Viaje", Segundos: 9, MP4: []byte("dos")}}
	mixta.VideosOmitidos = 1
	mixta.Fotos = []descargas.Foto{fotoPrueba(false, false)}
	bj := &bajadorVarios{porEnlace: map[string]*descargas.Resultado{"https://a.com/1": mixta, "https://b.com/2": videoDe("Otro")}}
	for _, c := range []struct {
		pedido string
		videos int
	}{{"/ins https://a.com/1", 2}, {"/ins https://a.com/1 https://b.com/2", 3}} {
		b, g := nuevoBotVarios(bj)
		correr(b, evento(grupo, "M"+c.pedido, texto(c.pedido), false))
		todo := g.lista()
		videos, foto, aviso := 0, -1, -1
		for i, ev := range todo {
			switch {
			case strings.HasPrefix(ev, "video:"):
				videos++
			case ev == "imagen:image/jpeg:":
				foto = i
			case strings.Contains(ev, "Mandé 2 de 3 videos."):
				aviso = i
			}
		}
		if videos != c.videos || foto < 0 || aviso < foto {
			t.Errorf("%s: %d videos, foto %d, aviso %d en %q", c.pedido, videos, foto, aviso, todo)
		}
	}
}

// Con canal, lo que se publica no lleva el número de quien pidió; al chat llega con la mención.
func TestInsVariosEnCanalSinNumero(t *testing.T) {
	for pie, want := range map[string]string{"@549119\n*Título*": "*Título*", "*Título*": "*Título*", "": ""} {
		if got := pieSinMencion(pie); got != want {
			t.Fatalf("pieSinMencion(%q) = %q, quería %q", pie, got, want)
		}
	}
}
