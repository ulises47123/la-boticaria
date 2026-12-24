package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"unicode/utf16"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/wa"
)

// fijoAyuda es un comando fijo tal como lo escribe el usuario: nombre, alias y descripción real (lo que
// hace hoy). Los ids son los de ListaComandos (los que se apagan en /ajustes).
type fijoAyuda struct {
	id, nombre, descripcion string
	alias                   []string
	uso                     string
}

// fijosAyuda son los comandos fijos que aparecen en .ayuda. Los alias son los que reconoce pat.interpretar.
var fijosAyuda = []fijoAyuda{
	{id: "sticker", nombre: "s", alias: []string{"sticker"}, descripcion: "Hace un sticker con una foto, un video o un texto. -b texto: en una hoja de carpeta. -s: parte una imagen rectangular en dos."},
	{id: "sticker_sonido", nombre: "sa", alias: []string{"con-sonido"}, descripcion: "Sticker animado con sonido. -c círculo, -l rectángulo dibujado, -f sin fondo."},
	{id: "audio", nombre: "a", descripcion: "Saca el audio en MP3."},
	{id: "join", nombre: "z", uso: "[borrar]", descripcion: "Guarda para juntar. Audio: .z 0:40 1:10 usa ese tramo."},
	{id: "join", nombre: "zz", descripcion: "Junta lo de .z: imagen con audio, nota de voz o video."},
	{id: "imagen", nombre: "imagen", alias: []string{"toimg"}, descripcion: "Pasa un sticker a imagen PNG (respondiendo a un sticker)."},
	{id: "circular", nombre: "circular", alias: []string{"ptv"}, descripcion: "Convierte un video en circular: uno tuyo, uno citado o de un enlace."},
	{id: "buscar", nombre: "buscar", alias: []string{"play"}, descripcion: "Busca una canción y la manda como audio."},
	{id: "youtube", nombre: "youtube", alias: []string{"yt"}, descripcion: "Baja un video de YouTube, por nombre o enlace."},
	{id: "youtube-m", nombre: "youtube-m", alias: []string{"ytm"}, descripcion: "Baja el audio de YouTube como mp3."},
	{id: "ins", nombre: "ins", alias: []string{"tiktok", "ig"}, descripcion: "Baja el video o las fotos de Instagram, TikTok u otra página. Con s, las fotos van como sticker. Acepta varios enlaces juntos y, respondiendo a un video, lo convierte."},
	{id: "ayuda", nombre: "ayuda", alias: []string{"help", "menu", "comandos"}, descripcion: "Muestra esta lista. Con el nombre de una categoría, solo esa."},
}

// ComandosAyuda arma la lista de comandos que de verdad responden ahora: los fijos encendidos, la IA si
// está encendida, /bot on y /bot off (solo si admin), los juegos encendidos (según sus interruptores
// maestros y por comando) y los comandos propios activos con prefijo. Con enGrupo=false no aparecen los
// que solo funcionan en grupos; con admin=false, los que son solo de administradores.
func (b *Bot) ComandosAyuda(admin, enGrupo bool) []ayuda.Comando {
	out := []ayuda.Comando{}
	for _, f := range fijosAyuda {
		if b.comandoEncendido(f.id) {
			out = append(out, ayuda.Comando{Nombre: f.nombre, Alias: f.alias, Uso: f.uso, Descripcion: f.descripcion, Categoria: "basicos"})
		}
	}
	if b.comandoEncendido(comandoMica) && b.iaActiva() {
		nombre := strings.TrimSpace(b.ia.Nombre())
		var alias []string
		if strings.ToLower(nombre) != comandoMica {
			alias = []string{comandoMica}
		}
		out = append(out, ayuda.Comando{Nombre: strings.ToLower(nombre), Alias: alias,
			Descripcion: "Pregúntale algo a " + nombre + ". También puede: anotar, buscar música, hacer stickers y bajar links si se lo pedís.", Categoria: "basicos"})
	}
	if admin {
		out = append(out,
			ayuda.Comando{Nombre: "bot on", Alias: []string{"boton"}, Descripcion: "Enciende el bot: vuelve a responder.", Categoria: "basicos"},
			ayuda.Comando{Nombre: "bot off", Alias: []string{"botoff"}, Descripcion: "Apaga el bot: no responde a nadie hasta que lo prendas.", Categoria: "basicos"})
	}
	if admin {
		out = append(out, ayuda.Comando{Nombre: "canal", Uso: "[enlace|off]",
			Descripcion: "Publica lo de este chat en un canal (solo admins).", Categoria: "basicos"})
	}
	if admin && b.notasActivas() {
		out = append(out, ayuda.Comando{Nombre: "nota", Descripcion: "Guarda una nota en Mis notas (solo vos). Con «publica», la puede consultar cualquiera.", Uso: "[publica] <texto>", Categoria: "avanzadas"})
	}
	if admin && b.recordatoriosActivos() {
		if b.comandoEncendido("recordar") {
			out = append(out, ayuda.Comando{Nombre: "recordar", Alias: []string{"recordame", "recordatorio"},
				Descripcion: "Guarda un recordatorio en este chat, a la hora que digas.", Uso: "<cuándo> <qué>", Categoria: "basicos"})
		}
		if b.comandoEncendido("recordatorios") {
			out = append(out, ayuda.Comando{Nombre: "recordatorios",
				Descripcion: "Muestra los recordatorios pendientes del chat.", Categoria: "basicos"})
		}
		if b.comandoEncendido("borrar") {
			out = append(out, ayuda.Comando{Nombre: "borrar", Descripcion: "Borra un recordatorio por su número (el de .recordatorios).",
				Uso: "<número>", Categoria: "basicos"})
		}
	}
	if admin && b.alarmas != nil && b.comandoEncendido("alarma") {
		out = append(out, ayuda.Comando{Nombre: "alarma", Alias: []string{"alarmas"},
			Descripcion: "Hace sonar el celular del bot como un despertador (solo el dueño). «borrar <n>» la quita.",
			Uso:         "<cuándo> [nombre]", Categoria: "basicos"})
	}
	if b.juegos != nil {
		for _, info := range juegos.Lista() {
			if (info.SoloGrupos && !enGrupo) || (info.SoloAdmins && !admin) || !b.juegoEncendido(info) {
				continue
			}
			out = append(out, ayuda.Comando{Nombre: info.ID, Alias: info.Alias, Descripcion: info.Descripcion, Categoria: info.Categoria})
		}
	}
	if b.propios != nil {
		for _, c := range b.propios.Comandos() {
			if !c.Activo || !c.ConPrefijo || c.AlEntrar || c.AlSalir || (c.SoloGrupos && !enGrupo) {
				continue
			}
			var disparos []string
			for _, d := range c.Disparos {
				if d = strings.TrimSpace(d); d != "" {
					disparos = append(disparos, d)
				}
			}
			if len(disparos) == 0 {
				continue
			}
			out = append(out, ayuda.Comando{Nombre: disparos[0], Alias: disparos[1:], Descripcion: c.Nombre, Categoria: "propios"})
		}
	}
	return out
}

// DatosAyuda arma los datos dinámicos del mensaje de .ayuda (y de la vista previa de la API).
func (b *Bot) DatosAyuda(admin, enGrupo bool) ayuda.Datos {
	b.mu.Lock()
	prefijo, pausado := "/", b.cfg.Pausado
	if len(b.cfg.Prefijos) > 0 {
		prefijo = b.cfg.Prefijos[0]
	}
	b.mu.Unlock()
	estado := "Activo"
	if pausado {
		estado = "En pausa"
	}
	return ayuda.Datos{
		NombreBot:      b.nombreBot(),
		Version:        b.version,
		Estado:         estado,
		EncendidoDesde: b.arranque,
		Ahora:          b.reloj(),
		Prefijo:        prefijo,
		Comandos:       b.ComandosAyuda(admin, enGrupo),
	}
}

// ayudaActiva dice si .ayuda responde (con la configuración en ayuda.json). Apagada = silencio.
func (b *Bot) ayudaActiva() bool {
	return b.ayuda == nil || b.ayuda.Config().Activo
}

// comandoAyuda atiende .ayuda [categoría] en un solo mensaje (con el banner si lo hay). Devuelve el
// resultado y el detalle para el registro.
func (b *Bot) comandoAyuda(e *events.Message, categoria string, rx *reaccion) (string, string) {
	cfg := ayuda.Predeterminada()
	if b.ayuda != nil {
		cfg = b.ayuda.Config()
	}
	d := b.DatosAyuda(b.puedeAdministrar(e), e.Info.IsGroup)
	d.Categoria = categoria
	m := ayuda.Generar(cfg, d)
	if m.Texto == "" {
		return "apagado", ""
	}
	return b.enviarAyuda(e, m)
}

// pieMaximo es lo más largo (en unidades UTF-16, como cuenta WhatsApp) que se manda como pie del banner.
const pieMaximo = 1000

// enviarAyuda manda la ayuda. Con banner, lo manda como imagen o GIF de la biblioteca con el texto como
// pie (o aparte, si pasa de pieMaximo). Si el banner no se puede mandar (el archivo ya no está o WhatsApp lo rechaza), manda solo el texto
// y lo anota en el detalle del registro.
func (b *Bot) enviarAyuda(e *events.Message, m ayuda.Mensaje) (string, string) {
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
	defer cancelar()
	chat, cita := e.Info.Chat, citaDe(e)
	detalle := ""
	if m.Banner.Tipo == "imagen" || m.Banner.Tipo == "gif" {
		banner := m
		// un texto largo no entra como pie: el banner va solo y el texto, después
		aparte := len(utf16.Encode([]rune(m.Texto))) > pieMaximo
		if aparte {
			banner.Texto = ""
		}
		err := b.enviarBannerAyuda(ctx, chat, cita, banner)
		if err == nil && !aparte {
			return "ok", ""
		}
		if err != nil {
			detalle = "banner no enviado, va solo el texto: " + err.Error()
			log.Printf("[bot] ayuda: %s", detalle)
		}
	}
	if err := b.enviarTextoMencion(ctx, chat, cita, m.Texto, nil); err != nil {
		log.Printf("[bot] no pude mandar la ayuda: %v", err)
		return "error", err.Error()
	}
	return "ok", detalle
}

// enviarBannerAyuda manda el banner de la biblioteca con el texto como pie. Usa los mismos envíos que los
// comandos propios (imagen con pie, con la conversión WEBP a PNG; GIF como video con GifPlayback).
func (b *Bot) enviarBannerAyuda(ctx context.Context, chat types.JID, cita *wa.Cita, m ayuda.Mensaje) error {
	ruta, err := b.rutaBannerAyuda(m.Banner)
	if err != nil {
		return err
	}
	if m.Banner.Tipo == "gif" {
		datos, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		return b.enviarGifDatos(ctx, chat, cita, datos, m.Texto, nil)
	}
	datos, mime, err := b.imagenPropia(ctx, ruta)
	if err != nil {
		return err
	}
	med, ok := b.envio.(enviadorMedios)
	if !ok {
		return errSinFuncion
	}
	return med.EnviarImagenMencion(ctx, chat, datos, mime, m.Texto, nil, cita)
}

// rutaBannerAyuda busca el archivo del banner en la biblioteca de propios (del tipo que corresponde).
func (b *Bot) rutaBannerAyuda(banner ayuda.Banner) (string, error) {
	if b.propios == nil {
		return "", errors.New("la biblioteca de comandos propios no está disponible")
	}
	tipo := propios.TipoImagen
	if banner.Tipo == "gif" {
		tipo = propios.TipoGif
	}
	for _, f := range b.propios.Archivos(tipo) {
		if f.ID == banner.Archivo {
			ruta, ok := b.propios.RutaEnvio(f.ID)
			if !ok {
				return "", fmt.Errorf("el archivo %s todavía no está listo", f.ID)
			}
			return ruta, nil
		}
	}
	return "", fmt.Errorf("el archivo %s ya no está en la biblioteca", banner.Archivo)
}
