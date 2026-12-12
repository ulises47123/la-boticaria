package bot

import (
	"errors"
	"reflect"
	"testing"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/descargas"
)

// progresoInicio y progresoFinal son los mensajes de progreso de un /ins que sale bien.
var (
	progresoInicio = "texto:⬇️ *Descargando*…"
	progresoEnvio  = "editar:msg-1:📤 *Enviando…*"
	progresoListo  = "editar:msg-1:✅ *Listo*"
)

// fotoPrueba es una foto de prueba (los datos no importan: los dobles solo anotan el mimetype y el pie).
func fotoPrueba(comoSticker, animada bool) descargas.Foto {
	return descargas.Foto{Datos: []byte("foto"), Mimetype: "image/jpeg", Ancho: 800, Alto: 600, ComoSticker: comoSticker, Animada: animada}
}

// esperadosIns arma la secuencia completa de un /ins con los envíos de contenido dados.
func esperadosIns(contenido ...string) []string {
	out := []string{progresoInicio, progresoEnvio}
	out = append(out, contenido...)
	return append(out, progresoListo)
}

func TestInsFotoNormalVaComoImagenConPie(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{contenido: &descargas.Resultado{
		Titulo: "Mi post",
		Fotos:  []descargas.Foto{fotoPrueba(false, false)},
		Plan:   "gallery-dl",
	}}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "F1", texto("/ins https://www.instagram.com/p/x/"), true))
	verificarEventos(t, g, esperadosIns("imagen:image/jpeg:*Mi post*"))
	if !reflect.DeepEqual(bj.lista(), []string{"contenido:https://www.instagram.com/p/x/"}) {
		t.Errorf("llamadas al bajador: %q", bj.lista())
	}
}

func TestInsFotoComoStickerEstatico(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{contenido: &descargas.Resultado{Fotos: []descargas.Foto{fotoPrueba(true, false)}}}
	b := nuevoBotDescargas(g, &convFake{g: g}, bj, yo.String())
	correr(b, evento(yo, "F2", texto("/ins https://ejemplo.com/post"), true))
	verificarEventos(t, g, esperadosIns("conv:StickerDeImagen", "sticker:webp:false"))
}

func TestInsFotoAnimadaComoStickerAnimado(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{contenido: &descargas.Resultado{Fotos: []descargas.Foto{fotoPrueba(true, true)}}}
	b := nuevoBotDescargas(g, &convFake{g: g}, bj, yo.String())
	correr(b, evento(yo, "F3", texto("/ins https://ejemplo.com/gif"), true))
	verificarEventos(t, g, esperadosIns("conv:StickerAnimado:6", "sticker:webp:true"))
}

func TestInsSForzaStickerParaLasFotos(t *testing.T) {
	for _, modificador := range []string{"s", "sticker", "S"} {
		g := &grabador{ident: []types.JID{yo}}
		bj := &bajadorFalso{contenido: &descargas.Resultado{Fotos: []descargas.Foto{fotoPrueba(false, false)}}}
		b := nuevoBotDescargas(g, &convFake{g: g}, bj, yo.String())
		correr(b, evento(yo, "F4", texto("/ins "+modificador+" https://ejemplo.com/post"), true))
		verificarEventos(t, g, esperadosIns("conv:StickerDeImagen", "sticker:webp:false"))
		if !reflect.DeepEqual(bj.lista(), []string{"contenido:https://ejemplo.com/post"}) {
			t.Errorf("/ins %s: el enlace llegó como %q; want el enlace sin el modificador", modificador, bj.lista())
		}
	}
}

func TestInsSSinEnlacePideElEnlace(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "F5", texto("/ins s"), true))
	verificarEventos(t, g, []string{"texto:" + textoFaltaEnlace})
	if len(bj.lista()) != 0 {
		t.Errorf("no debía bajar nada sin enlace: %q", bj.lista())
	}
}

func TestInsConversionFallaVaComoFoto(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{contenido: &descargas.Resultado{Fotos: []descargas.Foto{fotoPrueba(true, false)}}}
	conv := &convFake{g: g, err: errors.New("ffmpeg falló")}
	b := nuevoBotDescargas(g, conv, bj, yo.String())
	correr(b, evento(yo, "F6", texto("/ins https://ejemplo.com/post"), true))
	verificarEventos(t, g, esperadosIns("conv:StickerDeImagen", "imagen:image/jpeg:"))
}

func TestInsSinConversorVaComoFoto(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{contenido: &descargas.Resultado{Fotos: []descargas.Foto{fotoPrueba(false, false)}}}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "F7", texto("/ins s https://ejemplo.com/post"), true))
	verificarEventos(t, g, esperadosIns("imagen:image/jpeg:"))
}

func TestInsStickerConPieVaComoTextoAparte(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{contenido: &descargas.Resultado{
		Titulo: "Mi post",
		Fotos:  []descargas.Foto{fotoPrueba(true, false)},
	}}
	b := nuevoBotDescargas(g, &convFake{g: g}, bj, yo.String())
	correr(b, evento(yo, "F8", texto("/ins https://ejemplo.com/post"), true))
	verificarEventos(t, g, esperadosIns("conv:StickerDeImagen", "sticker:webp:false", "texto:*Mi post*"))
}

func TestInsCarruselDiezConOmitidas(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	fotos := make([]descargas.Foto, descargas.FotosMaximas)
	for i := range fotos {
		fotos[i] = fotoPrueba(false, false)
	}
	bj := &bajadorFalso{contenido: &descargas.Resultado{Titulo: "Carrusel", Fotos: fotos, Omitidas: 3}}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "F9", texto("/ins https://ejemplo.com/carrusel"), true))

	var contenido []string
	for i := range fotos {
		pie := ""
		if i == 0 {
			pie = "*Carrusel*"
		}
		contenido = append(contenido, "imagen:image/jpeg:"+pie)
	}
	contenido = append(contenido, "texto:Mandé 10 de 13 fotos.")
	verificarEventos(t, g, esperadosIns(contenido...))
}

func TestInsErrorDeContenidoEsGenerico(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{errVideo: errors.New("gallery-dl se rompió con detalles internos")}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "F10", texto("/ins https://ejemplo.com/roto"), true))
	verificarEventos(t, g, []string{
		progresoInicio,
		"editar:msg-1:❌ *No se pudo bajar*",
		"texto:*No se pudo bajar.*",
	})
}

func TestInsErrorDeUsuarioSeMuestraTal(t *testing.T) {
	g := &grabador{ident: []types.JID{yo}}
	bj := &bajadorFalso{errVideo: descargas.ErrorUsuario{Texto: "Ese enlace es privado."}}
	b := nuevoBotDescargas(g, nil, bj, yo.String())
	correr(b, evento(yo, "F11", texto("/ins https://ejemplo.com/privado"), true))
	verificarEventos(t, g, []string{
		progresoInicio,
		"editar:msg-1:❌ *No se pudo bajar*",
		"texto:Ese enlace es privado.",
	})
}
