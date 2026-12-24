package bot

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"laboticaria/nucleo/juegos"
)

// Mismos patrones que el bot JS (index.js), sin lookahead porque RE2 no lo soporta:
// el separador que sigue al comando se consume y después se recorta igual que el JS.
// Las mayúsculas no importan (?i). %P% es el grupo de prefijos (ver compilarPatrones).
var (
	plReSticker      = `(?i)^%P%\s*(?:s|sti(?:c)?ker(?:s)?(?:[\s\-_]*[sm])?)(?:[\s*_.]|$)`
	plReStickerAudio = `(?i)^%P%\s*(?:sa|stikers?audio|sticker-?audio|con-?sonido)(?:[\s*_.]|$)`
	// .a: solo el sonido en MP3. Sin espacio tras el prefijo, para no tomar frases como ". a ver".
	plReAudio = `(?i)^%P%(?:a|mp3)(?:\s+[\s\S]*)?$`
	// .z junta archivos y .zz los une (ver join.go). Sin espacio tras el prefijo, como .a.
	plReJoin = `(?i)^%P%z(?:\s+([\s\S]*))?$`
	plReUnir = `(?i)^%P%zz\s*$`
	// Canal del grupo: .canal [enlace|off] (ver canal.go).
	plReCanal    = `(?i)^%P%\s*canal(?:\s+([\s\S]*))?$`
	plReImagen   = `(?i)^%P%\s*(?:imagen|toimg|toimage)(?:\s+([\s\S]*))?$`
	plReCircular = `(?i)^%P%\s*(?:circular|c[ií]rculo|ptv)(?:\s+([\s\S]*))?$`
	// Descargas: mismos alias que comandos.js (música, videos y enlaces).
	plReBuscar      = `(?i)^%P%\s*(?:buscar|play|musica|música)(?:\s+([\s\S]*))?$`
	plReYoutubeM    = `(?i)^%P%\s*(?:yt-m|youtube-m|ytm)(?:\s+([\s\S]*))?$`
	plReYoutube     = `(?i)^%P%\s*(?:yt|youtube)(?:\s+([\s\S]*))?$`
	plReAliasEnlace = `(?i)^%P%\s*(?:ins|insta|instagram|ig|tiktok|tt|descargar)(?:\s+([\s\S]*))?$`
	// Administración: /bot [on|off|estado] y los atajos /boton y /botoff.
	plReBot    = `(?i)^%P%\s*bot(?:\s+([\s\S]*))?$`
	plReBotOn  = `(?i)^%P%\s*boton$`
	plReBotOff = `(?i)^%P%\s*botoff$`
	// Ayuda: .ayuda [categoría], con sus alias.
	plReAyuda = `(?i)^%P%\s*(?:ayuda|help|menu|comandos)(?:\s+([\s\S]*))?$`
	// Mis notas: /nota <texto> (solo el dueño, con el RAG encendido; ver notas.go).
	plReNota = `(?i)^%P%\s*nota(?:\s+([\s\S]*))?$`
	// Recordatorios: .recordar (alias recordame, recordatorio), .recordatorios y .borrar <n> (ver recordatorios.go).
	plReRecordar      = `(?i)^%P%\s*(?:recordar|recordame|recordatorio)(?:\s+([\s\S]*))?$`
	plReRecordatorios = `(?i)^%P%\s*recordatorios\s*$`
	plReBorrar        = `(?i)^%P%\s*borrar(?:\s+([\s\S]*))?$`
	// Alarma que suena en el celular (ver alarmas.go): .alarma <cuándo>, .alarmas y .alarma borrar <n>.
	plReAlarmas = `(?i)^%P%\s*alarmas\s*$`
	plReAlarma  = `(?i)^%P%\s*alarma(?:\s+([\s\S]*))?$`
)

// patrones son las expresiones de los comandos para un juego de prefijos.
type patrones struct {
	sticker, stickerAudio, imagen, circular *regexp.Regexp
	buscar, youtubeM, youtube, enlace       *regexp.Regexp
	bot, botOn, botOff                      *regexp.Regexp
	audio, canal                            *regexp.Regexp
	join, unir                              *regexp.Regexp
	ayuda                                   *regexp.Regexp
	nota                                    *regexp.Regexp
	recordar, recordatorios, borrar         *regexp.Regexp
	alarma, alarmas                         *regexp.Regexp
}

// alternativas arma el grupo (?:a|b|...) con los prefijos escapados. Los más largos van primero,
// para que "!!" gane a "!" cuando los dos están configurados.
func alternativas(prefijos []string) string {
	ordenados := append([]string(nil), prefijos...)
	sort.SliceStable(ordenados, func(i, j int) bool { return len(ordenados[i]) > len(ordenados[j]) })
	alt := make([]string, 0, len(ordenados))
	for _, p := range ordenados {
		alt = append(alt, regexp.QuoteMeta(p))
	}
	return "(?:" + strings.Join(alt, "|") + ")"
}

// compilarPatrones arma las expresiones con los prefijos dados (vacío = por defecto).
func compilarPatrones(prefijos []string) *patrones {
	if len(prefijos) == 0 {
		prefijos = PrefijosPorDefecto
	}
	grupo := alternativas(prefijos)
	c := func(plantilla string) *regexp.Regexp {
		return regexp.MustCompile(strings.ReplaceAll(plantilla, "%P%", grupo))
	}
	return &patrones{
		sticker:       c(plReSticker),
		stickerAudio:  c(plReStickerAudio),
		imagen:        c(plReImagen),
		circular:      c(plReCircular),
		buscar:        c(plReBuscar),
		youtubeM:      c(plReYoutubeM),
		youtube:       c(plReYoutube),
		enlace:        c(plReAliasEnlace),
		bot:           c(plReBot),
		botOn:         c(plReBotOn),
		botOff:        c(plReBotOff),
		audio:         c(plReAudio),
		canal:         c(plReCanal),
		join:          c(plReJoin),
		unir:          c(plReUnir),
		ayuda:         c(plReAyuda),
		nota:          c(plReNota),
		recordar:      c(plReRecordar),
		recordatorios: c(plReRecordatorios),
		borrar:        c(plReBorrar),
		alarma:        c(plReAlarma),
		alarmas:       c(plReAlarmas),
	}
}

var patronesPorDefecto = compilarPatrones(nil)

// Interpretar reconoce un comando del texto con los prefijos por defecto (/, . y !).
// cmd es "s", "sa", "imagen", "circular", "buscar", "youtube", "youtube-m" o "enlace";
// resto es lo que escribió después del comando (sin los separadores iniciales).
func Interpretar(texto string) (cmd, resto string, ok bool) {
	return patronesPorDefecto.interpretar(texto)
}

// interpretar reconoce el comando con estos patrones.
func (p *patrones) interpretar(texto string) (cmd, resto string, ok bool) {
	texto = strings.TrimSpace(texto)
	if p.botOn.MatchString(texto) {
		return "bot", "on", true
	}
	if p.botOff.MatchString(texto) {
		return "bot", "off", true
	}
	if r := p.bot.FindStringSubmatch(texto); r != nil {
		return "bot", strings.TrimSpace(r[1]), true
	}
	if m := p.stickerAudio.FindString(texto); m != "" {
		return "sa", recortar(texto[len(m):]), true
	}
	if m := p.sticker.FindString(texto); m != "" {
		return "s", recortar(texto[len(m):]), true
	}
	if p.audio.MatchString(texto) {
		return "a", "", true
	}
	if p.unir.MatchString(texto) {
		return "zz", "", true
	}
	if r := p.join.FindStringSubmatch(texto); r != nil {
		return "z", strings.TrimSpace(r[1]), true
	}
	if r := p.canal.FindStringSubmatch(texto); r != nil {
		return "canal", strings.TrimSpace(r[1]), true
	}
	if r := p.imagen.FindStringSubmatch(texto); r != nil {
		return "imagen", r[1], true
	}
	if r := p.circular.FindStringSubmatch(texto); r != nil {
		return "circular", r[1], true
	}
	if r := p.buscar.FindStringSubmatch(texto); r != nil {
		return "buscar", strings.TrimSpace(r[1]), true
	}
	if r := p.youtubeM.FindStringSubmatch(texto); r != nil {
		return "youtube-m", strings.TrimSpace(r[1]), true
	}
	if r := p.youtube.FindStringSubmatch(texto); r != nil {
		return "youtube", strings.TrimSpace(r[1]), true
	}
	if r := p.enlace.FindStringSubmatch(texto); r != nil {
		return "enlace", strings.TrimSpace(r[1]), true
	}
	if r := p.ayuda.FindStringSubmatch(texto); r != nil {
		return "ayuda", strings.TrimSpace(r[1]), true
	}
	if r := p.nota.FindStringSubmatch(texto); r != nil {
		return "nota", strings.TrimSpace(r[1]), true
	}
	if p.recordatorios.MatchString(texto) {
		return "recordatorios", "", true
	}
	if r := p.recordar.FindStringSubmatch(texto); r != nil {
		return "recordar", strings.TrimSpace(r[1]), true
	}
	if r := p.borrar.FindStringSubmatch(texto); r != nil {
		return "borrar", strings.TrimSpace(r[1]), true
	}
	if p.alarmas.MatchString(texto) {
		return "alarma", "lista", true
	}
	if r := p.alarma.FindStringSubmatch(texto); r != nil {
		return "alarma", strings.TrimSpace(r[1]), true
	}
	return "", "", false
}

// Comando describe un comando para la app (lista_comandos de /ajustes).
type Comando struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Ejemplo     string `json:"ejemplo"`
	Categoria   string `json:"categoria"`
	PorDefecto  bool   `json:"por_defecto"`
}

// ListaComandos es la tabla única de comandos que conoce el bot, en el orden que se muestra.
var ListaComandos = []Comando{
	{ID: "sticker", Nombre: "Sticker", Descripcion: "Hace un sticker con una foto, un video o un texto. -b escribe en una hoja; -s parte una imagen en dos.", Ejemplo: "/s  (respondiendo a una foto o video)", Categoria: "basicos", PorDefecto: true},
	{ID: "sticker_sonido", Nombre: "Sticker con sonido", Descripcion: "Hace un sticker animado con el sonido del video.", Ejemplo: "/sa  (respondiendo a un video; -c en círculo, -l por el rectángulo dibujado)", Categoria: "basicos", PorDefecto: true},
	{ID: "audio", Nombre: "Solo el sonido", Descripcion: "Saca el sonido de un video y lo manda en MP3.", Ejemplo: ".a  (respondiendo a un video)", Categoria: "basicos", PorDefecto: true},
	{ID: "join", Nombre: "Juntar archivos", Descripcion: "Guarda archivos con .z y .zz los une: imagen y audio, o imagen de miniatura de un video.", Ejemplo: ".z  (con una foto) y después .zz", Categoria: "basicos", PorDefecto: true},
	{ID: "imagen", Nombre: "Sticker a imagen", Descripcion: "Pasa un sticker a imagen PNG.", Ejemplo: "/imagen  (respondiendo a un sticker)", Categoria: "basicos", PorDefecto: true},
	{ID: "circular", Nombre: "Video circular", Descripcion: "Convierte un video en circular, con un video o un enlace.", Ejemplo: "/circular https://...", Categoria: "basicos", PorDefecto: true},
	{ID: "buscar", Nombre: "Buscar música", Descripcion: "Busca una canción y la manda como audio.", Ejemplo: "/buscar nombre de la canción", Categoria: "basicos", PorDefecto: true},
	{ID: "youtube", Nombre: "Video de YouTube", Descripcion: "Baja un video de YouTube.", Ejemplo: "/youtube nombre o enlace", Categoria: "basicos", PorDefecto: true},
	{ID: "youtube-m", Nombre: "Música de YouTube", Descripcion: "Baja el audio de YouTube como mp3.", Ejemplo: "/youtube-m nombre o enlace", Categoria: "basicos", PorDefecto: true},
	{ID: "ins", Nombre: "Descargar enlace", Descripcion: "Baja el video o las fotos de Instagram, TikTok u otra página. Con s, las fotos van como sticker.", Ejemplo: "/ins https://...  (o /ins s https://...)", Categoria: "basicos", PorDefecto: true},
	{ID: "mica", Nombre: "Mica (IA)", Descripcion: "Responde una pregunta corta con inteligencia artificial.", Ejemplo: "/mica tu pregunta", Categoria: "basicos", PorDefecto: true},
	{ID: "ayuda", Nombre: "Ayuda", Descripcion: "Muestra la lista de comandos que responden ahora.", Ejemplo: "/ayuda  (o /ayuda juegos)", Categoria: "basicos", PorDefecto: true},
	{ID: "recordar", Nombre: "Recordar", Descripcion: "Guarda un recordatorio para este chat, a la hora que digas.", Ejemplo: ".recordar mañana 9:00 comprar pan", Categoria: "basicos", PorDefecto: true},
	{ID: "recordatorios", Nombre: "Recordatorios", Descripcion: "Muestra los recordatorios pendientes del chat.", Ejemplo: ".recordatorios", Categoria: "basicos", PorDefecto: true},
	{ID: "borrar", Nombre: "Borrar recordatorio", Descripcion: "Borra un recordatorio pendiente por su número (el de .recordatorios).", Ejemplo: ".borrar 2", Categoria: "basicos", PorDefecto: true},
	{ID: "alarma", Nombre: "Alarma", Descripcion: "Hace sonar el celular del bot como un despertador. Solo el dueño.", Ejemplo: ".alarma 7:00 levantarme", Categoria: "basicos", PorDefecto: true},
}

// idComando traduce el nombre interno del comando (cmd de Interpretar) al id de ListaComandos.
func idComando(cmd string) string {
	switch cmd {
	case "s":
		return "sticker"
	case "sa":
		return "sticker_sonido"
	case "enlace":
		return "ins"
	case "a":
		return "audio"
	case "z", "zz":
		return "join"
	}
	return cmd
}

// idValido dice si el id está en ListaComandos o es un comando de juegos (paquete juegos).
func idValido(id string) bool {
	for _, c := range ListaComandos {
		if c.ID == id {
			return true
		}
	}
	for _, i := range juegos.Lista() {
		if i.ID == id {
			return true
		}
	}
	return false
}

// recortar quita los espacios y los signos de formato (* _ .) del principio, como el JS.
func recortar(s string) string {
	return strings.TrimLeftFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || r == '*' || r == '_' || r == '.'
	})
}
