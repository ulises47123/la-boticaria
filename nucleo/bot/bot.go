// Package bot interpreta los comandos de WhatsApp (/s, /sa, /imagen, /circular)
// y arma las respuestas. No conoce whatsmeow más que por las interfaces Enviador
// y Conversor, así que se prueba con dobles y sin red.
package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/medios"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/wa"
)

const (
	// Un mensaje más viejo que esto se ignora (sincronización o historial).
	antiguedadMaxima = 60 * time.Second
	// Plazos de descarga del archivo que mandó el usuario.
	tiempoDescarga      = 60 * time.Second
	tiempoDescargaVideo = 120 * time.Second
	// Plazo de envío de cada respuesta (el de conversión está en cola.go).
	tiempoEnvio = 120 * time.Second
	// Segundos del sticker animado (/s con video o GIF).
	segundosAnimado = 6
	// Conversiones de imágenes en paralelo (los videos van de a uno).
	maxImagenesParalelas = 3
	entradasRegistro     = 500
)

// Enviador es lo que el bot necesita de WhatsApp. wa.Cliente lo implementa.
type Enviador interface {
	Identidades() []types.JID
	Descargar(ctx context.Context, m *waE2E.Message) ([]byte, error)
	// EnviarTexto devuelve el id del mensaje, para poder editarlo con EditarTexto.
	EnviarTexto(ctx context.Context, chat types.JID, texto string, cita *wa.Cita) (string, error)
	EditarTexto(ctx context.Context, chat types.JID, idMensaje, texto string) error
	EnviarSticker(ctx context.Context, chat types.JID, webp []byte, animado bool, cita *wa.Cita) error
	EnviarStickerConSonido(ctx context.Context, chat types.JID, webp []byte, animado bool, ogg []byte, segundos int, cita *wa.Cita) error
	EnviarAudioPTT(ctx context.Context, chat types.JID, ogg []byte, segundos int, cita *wa.Cita) error
	EnviarAudio(ctx context.Context, chat types.JID, datos []byte, mimetype string, segundos int, cita *wa.Cita) error
	EnviarDocumento(ctx context.Context, chat types.JID, datos []byte, mimetype, nombreArchivo, pie string, cita *wa.Cita) error
	EnviarImagen(ctx context.Context, chat types.JID, datos []byte, mimetype, pie string, cita *wa.Cita) error
	EnviarVideo(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, pie string, cita *wa.Cita) error
	EnviarCircular(ctx context.Context, chat types.JID, mp4 []byte, segundos, ancho, alto int, miniatura []byte, cita *wa.Cita) error
}

// Conversor son las conversiones de medios (paquete medios). Puede ser nil:
// entonces los comandos que convierten responden que no están disponibles.
type Conversor interface {
	StickerDeImagen(ctx context.Context, imagen []byte) ([]byte, error)
	StickerDeTexto(ctx context.Context, texto string) ([]byte, error)
	StickerHoja(ctx context.Context, texto string) ([][]byte, error)
	StickerPartido(ctx context.Context, imagen []byte) ([][]byte, error)
	StickerAnimado(ctx context.Context, video []byte, segundos int) ([]byte, error)
	StickerConSonidoRecortado(ctx context.Context, video []byte, r medios.Recorte) (webp []byte, ogg []byte, err error)
	Circular(ctx context.Context, video []byte) (mp4 []byte, segundos int, err error)
	StickerAImagen(ctx context.Context, webp []byte) (png []byte, animado bool, err error)
	Miniatura(ctx context.Context, video []byte) (jpeg []byte, ancho, alto int, err error)
	Dimensiones(ctx context.Context, medio []byte) (ancho, alto int, segundos float64, err error)
}

// Textos fijos (los mismos del JS).
const (
	textoSinMedio = "*Falta la foto, el video o el texto*\n" +
		"Mandá el comando junto con la imagen, o respondiendo a una que ya esté en el chat:\n/s\n" +
		"O escribí al lado lo que querés que diga el sticker:\n/s tu texto"
	textoSinAudio = "*/sa necesita un video con sonido*\n" +
		"Mandá el comando junto con un video que tenga audio, o respondiendo a uno."
	textoSoloVideoSonido = "/sa solo saca el audio de un video."
	textoFaltaVideo      = "*Falta el video*\n" +
		"Mandá /circular junto con un video, respondiendo a uno, o con un enlace:\n/circular https://..."
	textoImagenSinSticker = "*Respondé a un sticker*\n" +
		"Mantené apretado el sticker, tocá «Responder» y escribí /imagen."
	textoSinConversor    = "Las conversiones no están disponibles en esta versión."
	textoDescargaLenta   = "WhatsApp tardó demasiado en entregar el archivo. Probá mandarlo de nuevo."
	textoSinStickerFalla = "*No pude hacer el sticker.*"
	textoImagenFalla     = "*No pude convertir el sticker a imagen.*"
	textoCircularFalla   = "*No pude hacer el video circular.*"
	textoSinSonido       = "_Tu WhatsApp no mostró el sonido; te mando el sticker y el audio aparte._"
	textoPrimerCuadro    = "_Es el primer cuadro: una imagen no se puede mover._"
)

var reEnlace = regexp.MustCompile(`https?://\S+`)

// Opciones para crear el bot.
type Opciones struct {
	Enviador   Enviador
	Conversor  Conversor // opcional
	Config     Config
	RutaConfig string           // archivo donde se guarda la configuración; "" = no guardar
	Reloj      func() time.Time // opcional; por defecto time.Now (los tests lo cambian)
	// Descargas (yt-dlp + ffmpeg). Opcional: nil deja los comandos de descarga sin funcionar
	// ("Las descargas no están disponibles en esta versión.").
	Descargas Descargas
	// IntervaloEdicion es el mínimo entre ediciones del mensaje de progreso. 0 = 3 s;
	// negativo = sin espera (para tests).
	IntervaloEdicion time.Duration
	// IA es el asistente (/mica). Opcional: nil deja el comando sin efecto.
	IA Asistente
	// Notas es el RAG "Mis notas" (/nota, bases por chat). Opcional: nil apaga las notas.
	Notas Notas
	// Recordatorios (.recordar, .recordatorios, .borrar y la herramienta de la IA). Opcional: nil apaga la función.
	Recordatorios Recordatorios
	// Alarmas (.alarma): las hace sonar la app Android. Opcional: nil apaga la función.
	Alarmas Alarmas
	// UmbralReaccion es cuánto tarda un pedido antes de poner ⏳. 0 = 1,5 s; negativo = sin reacción
	// de espera (los tests lo usan).
	UmbralReaccion time.Duration
	// Juegos y economía (paquete juegos) y comandos propios (paquete propios). Opcionales: nil apaga la
	// función. Los dos paquetes los abre main.go.
	Juegos  *juegos.Motor
	Propios *propios.Almacen
	// Ayuda es la configuración de .ayuda (ayuda.json). Opcional: nil usa los valores por defecto.
	Ayuda *ayuda.Almacen
	// Version es la versión de la app que se muestra en .ayuda (versionApp).
	Version string
	// DirJoin es donde .z guarda los archivos sin confirmar. "" = una carpeta temporal.
	DirJoin string
}

// Bot procesa los mensajes entrantes.
type Bot struct {
	envio         Enviador
	salida        Enviador // resultados de los pedidos: pasa por el canal del grupo (canal.go)
	dormir        func(time.Duration)
	dado          func(lados int) int
	conv          Conversor
	bajador       Descargas     // nil si no hay yt-dlp/ffmpeg
	ia            Asistente     // nil si no hay motor de IA
	notas         Notas         // nil si no hay "Mis notas"
	recordatorios Recordatorios // nil si no hay recordatorios
	alarmas       Alarmas       // nil si no hay alarmas
	pedidos       *pedidos
	intervalo     time.Duration
	umbral        time.Duration // ver Opciones.UmbralReaccion (ya con el valor por defecto)
	reloj         func() time.Time
	arranque      time.Time
	// clienteEnlaces baja las imágenes de los enlaces de /s y /sa (sin acceso a redes locales).
	clienteEnlaces *http.Client

	// juegos y propios: nil = no disponibles. grupos guarda la info de grupo (60 s).
	juegos  *juegos.Motor
	propios *propios.Almacen
	grupos  cacheGrupos
	// ayuda es la configuración de .ayuda (nil = valores por defecto); version se muestra en ella.
	ayuda   *ayuda.Almacen
	version string

	joins      joins // archivos de .z sin confirmar (ver join.go)
	registro   *Registro
	dup        *antiDup
	colaVideo  chan struct{}
	colaImagen chan struct{}
	etapas     []time.Duration // espera de cada conversión (ver cola.go)
	trabajos   sync.WaitGroup

	// mu protege cfg y pat (ajustes que cambian desde la API).
	mu            sync.Mutex
	gifsRecientes []string  // GIF de nekos.best usados hace poco (ver gif.go)
	cfg           Config    // configuración normalizada (Permitidos sin dispositivo)
	pat           *patrones // expresiones de comandos para cfg.Prefijos
	rutaConfig    string
}

// Nuevo crea el bot. Los mensajes anteriores a este momento se ignoran.
func Nuevo(o Opciones) *Bot {
	reloj := o.Reloj
	if reloj == nil {
		reloj = time.Now
	}
	cfg, err := normalizarConfig(o.Config)
	if err != nil {
		log.Printf("[bot] configuración inválida: %v", err)
	}
	intervalo := o.IntervaloEdicion
	if intervalo == 0 {
		intervalo = intervaloEdicion
	}
	umbral := o.UmbralReaccion
	if umbral == 0 {
		umbral = umbralReaccion
	}
	b := &Bot{
		envio:          o.Enviador,
		conv:           o.Conversor,
		bajador:        o.Descargas,
		ia:             o.IA,
		notas:          o.Notas,
		recordatorios:  o.Recordatorios,
		alarmas:        o.Alarmas,
		pedidos:        nuevosPedidos(),
		intervalo:      intervalo,
		umbral:         umbral,
		clienteEnlaces: nuevoClienteEnlaces(false),
		reloj:          reloj,
		arranque:       reloj(),
		registro:       NuevoRegistro(entradasRegistro),
		dup:            nuevoAntiDup(),
		colaVideo:      make(chan struct{}, 1),
		colaImagen:     make(chan struct{}, maxImagenesParalelas),
		etapas:         etapasPorDefecto,
		cfg:            cfg,
		pat:            compilarPatrones(cfg.Prefijos),
		rutaConfig:     o.RutaConfig,
		juegos:         o.Juegos,
		propios:        o.Propios,
		ayuda:          o.Ayuda,
		version:        o.Version,
	}
	b.joins.raiz = o.DirJoin
	if b.joins.raiz == "" {
		b.joins.raiz = filepath.Join(os.TempDir(), "laboticaria-join")
	}
	b.revisarJoins()
	b.salida = &salidaCanal{Enviador: o.Enviador, b: b, lotes: map[string]*lote{},
		tope: topeCanal, directos: map[string]time.Time{}}
	b.dormir, b.dado = time.Sleep, tirarDado
	b.fijarPaquete()
	return b
}

// Manejar recibe un mensaje de WhatsApp. Decide aquí si se admite (chat permitido,
// no anterior al arranque, no viejo) y procesa el comando en segundo plano.
// Nunca responde ni marca nada en un chat que no esté permitido.
func (b *Bot) Manejar(e *events.Message) {
	if e == nil || e.RawMessage == nil {
		return
	}
	if !b.admitir(e) {
		return
	}
	b.trabajos.Add(1)
	go func() {
		defer b.trabajos.Done()
		b.ejecutar(e)
	}()
}

// Esperar bloquea hasta que terminen los comandos en curso (sobre todo para tests y apagado).
func (b *Bot) Esperar() {
	b.trabajos.Wait()
}

// Registro devuelve el log de comandos (sin contenido de mensajes).
func (b *Bot) Registro() *Registro {
	return b.registro
}

// Permitidos devuelve la lista de chats permitidos.
func (b *Bot) Permitidos() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, len(b.cfg.Permitidos))
	copy(out, b.cfg.Permitidos)
	return out
}

// FijarPermitidos reemplaza la lista de chats permitidos y guarda la configuración completa
// en RutaConfig. No cambia el modo "responder".
func (b *Bot) FijarPermitidos(jids []string) error {
	lista, err := normalizarJIDs(jids)
	if err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	nueva := b.cfg
	nueva.Permitidos = lista
	return b.guardarLocked(nueva)
}

// ConfigCompleta devuelve una copia de toda la configuración (la que se guarda en config.json).
func (b *Bot) ConfigCompleta() Config {
	b.mu.Lock()
	defer b.mu.Unlock()
	c := b.cfg
	c.Permitidos = append([]string{}, b.cfg.Permitidos...)
	c.Prefijos = append([]string{}, b.cfg.Prefijos...)
	c.Administradores = append([]string{}, b.cfg.Administradores...)
	if b.cfg.Comandos != nil {
		c.Comandos = make(map[string]bool, len(b.cfg.Comandos))
		for id, v := range b.cfg.Comandos {
			c.Comandos[id] = v
		}
	}
	return c
}

// ReemplazarConfig reemplaza toda la configuración (incluido "pausado") por c, después de validarla con
// ValidarConfig, y la guarda en RutaConfig. Si algo no es válido o no se puede guardar, no cambia nada.
func (b *Bot) ReemplazarConfig(c Config) error {
	nueva, err := ValidarConfig(c)
	if err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.guardarLocked(nueva); err != nil {
		return fmt.Errorf("no se pudo guardar la configuración: %w", err)
	}
	b.fijarPaqueteLocked()
	return nil
}

// guardarLocked aplica la configuración y la escribe en RutaConfig. Debe llamarse con mu tomado.
func (b *Bot) guardarLocked(nueva Config) error {
	if b.rutaConfig != "" {
		if err := nueva.Guardar(b.rutaConfig); err != nil {
			return err
		}
	}
	b.cfg = nueva
	b.pat = compilarPatrones(nueva.Prefijos)
	return nil
}

// normalizarConfig valida y completa la configuración: JIDs sin dispositivo, modo "responder"
// válido, prefijos por defecto y mapa de comandos sin ids desconocidos.
func normalizarConfig(c Config) (Config, error) {
	var errs []error
	lista, err := normalizarJIDs(c.Permitidos)
	if err != nil {
		errs = append(errs, err)
	}
	c.Permitidos = lista
	if c.CuentaX.Quien == "" {
		// sin ajustes de cuenta de X (config viejo o vacío): valores por defecto completos
		c.CuentaX = CuentaXPorDefecto()
	}
	if c.Responder == "" {
		c.Responder = responderPorMigracion(lista)
	}
	if !responderValido(c.Responder) {
		errs = append(errs, fmt.Errorf("modo de responder desconocido %q", c.Responder))
		c.Responder = responderPorMigracion(lista)
	}
	if len(c.Prefijos) == 0 {
		c.Prefijos = append([]string(nil), PrefijosPorDefecto...)
	} else if lista, err := validarPrefijos(c.Prefijos); err != nil {
		errs = append(errs, err)
		c.Prefijos = append([]string(nil), PrefijosPorDefecto...)
	} else {
		c.Prefijos = lista
	}
	if c.Comandos != nil {
		limpio := map[string]bool{}
		for id, v := range c.Comandos {
			if idValido(id) {
				limpio[id] = v
			}
		}
		c.Comandos = limpio
	}
	completarReacciones(&c.Reacciones)
	if err := validarEmojisReacciones(c.Reacciones); err != nil {
		errs = append(errs, err)
		activas := c.Reacciones.Activas
		c.Reacciones = ReaccionesPorDefecto()
		c.Reacciones.Activas = activas
	}
	admins, err := normalizarAdministradores(c.Administradores)
	if err != nil {
		errs = append(errs, err)
		admins = nil
	}
	c.Administradores = admins
	if len(errs) > 0 {
		return c, errs[0]
	}
	return c, nil
}

// validarEmojisReacciones comprueba los cuatro emojis de reacciones (ya completados).
func validarEmojisReacciones(r Reacciones) error {
	for campo, v := range map[string]string{"espera": r.Espera, "enviando": r.Enviando, "listo": r.Listo, "error": r.Error} {
		if err := validarEmoji("reacciones."+campo, v); err != nil {
			return err
		}
	}
	return nil
}

func responderValido(r string) bool {
	return r == ResponderTodos || r == ResponderSoloYo || r == ResponderLista
}

// normalizarJIDs valida cada JID, quita el dispositivo y elimina repetidos.
func normalizarJIDs(jids []string) ([]string, error) {
	var lista []string
	vistos := map[string]bool{}
	for _, j := range jids {
		j = strings.TrimSpace(j)
		if j == "" {
			continue
		}
		// Un número suelto (solo dígitos) es un chat individual.
		if soloDigitos(j) {
			j += "@" + types.DefaultUserServer
		}
		jid, err := types.ParseJID(j)
		if err != nil {
			return nil, fmt.Errorf("JID inválido %q: %w", j, err)
		}
		if !strings.Contains(j, "@") || jid.User == "" || jid.Server == "" {
			return nil, fmt.Errorf("JID inválido %q: debe ser del tipo numero@servidor", j)
		}
		n := jid.ToNonAD().String()
		if !vistos[n] {
			vistos[n] = true
			lista = append(lista, n)
		}
	}
	return lista, nil
}

// soloDigitos dice si el texto es un número de teléfono sin formato (solo dígitos).
func soloDigitos(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// admitir aplica la regla de seguridad: arranque, antigüedad y chat permitido.
func (b *Bot) admitir(e *events.Message) bool {
	info := e.Info
	if info.Timestamp.Before(b.arranque) {
		return false
	}
	if b.reloj().Sub(info.Timestamp) > antiguedadMaxima {
		return false
	}
	return b.chatPermitido(info)
}

// chatPermitido según el modo "responder":
//   - todos: cualquier chat y remitente.
//   - lista: solo los chats de Permitidos.
//   - solo_yo (por defecto): solo el chat consigo mismo, para mensajes enviados desde la cuenta.
func (b *Bot) chatPermitido(info types.MessageInfo) bool {
	b.mu.Lock()
	modo := b.cfg.Responder
	lista := append([]string(nil), b.cfg.Permitidos...)
	b.mu.Unlock()

	chat := info.Chat.ToNonAD().String()
	switch modo {
	case ResponderTodos:
		return true
	case ResponderLista:
		for _, p := range lista {
			if p == chat {
				return true
			}
		}
		return false
	}
	if !info.IsFromMe || info.IsGroup {
		return false
	}
	for _, yo := range b.envio.Identidades() {
		if yo.User != "" && chat == yo.ToNonAD().String() {
			return true
		}
	}
	return false
}

// ejecutar interpreta el comando y lo despacha. Anota el resultado en el registro.
func (b *Bot) ejecutar(e *events.Message) {
	contenido := events.UnwrapMessage(e.RawMessage)
	b.mu.Lock()
	pat := b.pat
	prefijos := append([]string(nil), b.cfg.Prefijos...)
	b.mu.Unlock()
	texto := textoDe(contenido)
	cmd, resto, ok := pat.interpretar(texto)
	if !ok && b.ia != nil {
		if pregunta, esMica := interpretarMica(texto, b.ia.Nombre(), prefijos); esMica {
			// Con la IA apagada, /mica se ignora en silencio (ni respuesta ni registro).
			if !b.iaActiva() {
				return
			}
			cmd, resto, ok = comandoMica, pregunta, true
		}
	}
	if !ok {
		// Orden de despacho: comandos fijos, después juegos y por último comandos propios.
		b.ejecutarExtras(e, contenido, texto, prefijos)
		return
	}
	// /bot lo usan la cuenta vinculada y los administradores; con el bot en pausa, todo lo demás se
	// ignora en silencio (ni respuesta ni registro), como un comando apagado.
	if cmd == "bot" {
		if !b.puedeAdministrar(e) {
			return
		}
	} else if cmd == "canal" {
		// .canal: solo dueño y administradores; para el resto, silencio.
		if b.Pausado() || !b.puedeAdministrar(e) {
			return
		}
	} else if cmd == "nota" {
		// /nota: silencio total salvo para el dueño con "Mis notas" encendido.
		if b.Pausado() || !b.puedeNota(e) {
			return
		}
	} else {
		if b.Pausado() || !b.comandoEncendido(idComando(cmd)) {
			return
		}
		// .ayuda apagada en ayuda.json: silencio, como un comando apagado.
		if cmd == "ayuda" && !b.ayudaActiva() {
			return
		}
	}
	inicio := time.Now()
	// .ayuda reacciona solo con ✅ (sin ⏳): es una respuesta rápida.
	rx := b.iniciarReaccionCon(e, cmd != "ayuda")
	res, detalle := b.despachar(e, contenido, cmd, resto, rx)
	rx.terminar(res == "ok")
	dur := time.Since(inicio)
	b.registro.Agregar(Entrada{Hora: inicio, Comando: cmd, Resultado: res, DuracionMs: dur.Milliseconds(), Detalle: detalle})
	log.Printf("[bot] /%s -> %s en %.1f s", cmd, res, dur.Seconds())
}

// despachar ejecuta el comando ya reconocido. Devuelve el resultado para el registro y el detalle
// técnico de un error de descarga (vacío si no hubo).
func (b *Bot) despachar(e *events.Message, contenido *waE2E.Message, cmd, resto string, rx *reaccion) (string, string) {
	switch cmd {
	case "s":
		return b.comandoSticker(e, contenido, resto, false, rx), ""
	case "sa":
		return b.comandoSticker(e, contenido, resto, true, rx), ""
	case "z":
		return b.comandoJoin(e, contenido, resto), ""
	case "zz":
		return b.comandoUnir(e, rx), ""
	case "a":
		return b.comandoAudio(e, contenido), ""
	case "canal":
		return b.comandoCanal(e, resto), ""
	case "imagen":
		return b.comandoImagen(e, contenido), ""
	case "circular":
		if enlace := reEnlace.FindString(resto); enlace != "" {
			return b.comandoCircularEnlace(e, enlace, rx)
		}
		return b.comandoCircular(e, contenido, resto), ""
	case "buscar", "youtube-m", "youtube", "enlace":
		return b.comandoDescarga(e, cmd, resto, rx)
	case comandoMica:
		return b.comandoMica(e, resto, rx), ""
	case "bot":
		return b.comandoBot(e, resto), ""
	case "ayuda":
		return b.comandoAyuda(e, resto, rx)
	case "nota":
		return b.comandoNota(e, resto), ""
	case "recordar":
		return b.comandoRecordar(e, resto), ""
	case "recordatorios":
		return b.comandoRecordatorios(e), ""
	case "borrar":
		return b.comandoBorrar(e, resto), ""
	case "alarma":
		return b.comandoAlarma(e, resto), ""
	}
	return "", ""
}

// comandoSticker implementa /s (conSonido=false) y /sa (conSonido=true).
// Devuelve el resultado para el registro: ok, uso, duplicado, error_usuario o error.
func (b *Bot) comandoSticker(e *events.Message, contenido *waE2E.Message, resto string, conSonido bool, rx *reaccion) string {
	var recorte medios.Recorte
	if conSonido {
		var mala string
		if recorte, mala = banderasSa(resto); mala != "" {
			b.responder(e, "*La bandera "+mala+" no existe en /sa.*\n"+textoBanderasSa)
			return "uso"
		}
	}
	if !conSonido {
		switch bandera, letras := banderaDeS(resto); bandera {
		case "b":
			return b.stickerHoja(e, contenido, letras)
		case "s":
			return b.stickerPartido(e, contenido)
		}
	}
	medio, hay := buscarMedio(contenido, e.Info.ID)
	if !hay {
		// Con un enlace (en el propio mensaje o en el citado) se baja de ahí.
		if enlace := enlaceDeSticker(resto, contenido); enlace != "" {
			return b.comandoStickerEnlace(e, enlace, conSonido, recorte, rx)
		}
		if conSonido {
			b.responder(e, textoSinAudio)
			return "uso"
		}
		// sin foto ni video: el sticker se hace con el texto del comando o del mensaje citado
		letras := resto
		if letras == "" {
			letras = textoDe(citadoDe(contenido))
		}
		if letras == "" {
			b.responder(e, textoSinMedio)
			return "uso"
		}
		return b.stickerDeTexto(e, letras)
	}
	if conSonido && medio.Tipo != "video" {
		b.responder(e, textoSoloVideoSonido)
		return "uso"
	}

	cmd := "s"
	if conSonido {
		cmd = "sa"
	}
	clave := cmd + claveRecorte(recorte) + "|" + e.Info.Chat.String() + "|" + medio.ID
	if !b.dup.Tomar(clave, b.reloj()) {
		log.Printf("[bot] /%s duplicado ignorado (ya se hizo o se está haciendo)", cmd)
		return "duplicado"
	}
	defer b.dup.Terminar(clave, b.reloj())

	conv, err := b.conversor()
	if err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	datos, err := b.bajar(medio, tiempoDescarga)
	if err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}

	animado := medio.Tipo == "video"
	res, err := convertir(b, medio.Tipo, func(ctx context.Context) (r resultadoSticker, err error) {
		switch {
		case conSonido:
			r.webp, r.ogg, err = conv.StickerConSonidoRecortado(ctx, datos, recorte)
		case animado:
			r.webp, err = conv.StickerAnimado(ctx, datos, segundosAnimado)
		default:
			r.webp, err = conv.StickerDeImagen(ctx, datos)
		}
		return r, err
	})
	if err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	webp, ogg := res.webp, res.ogg
	ctx := context.Background()

	if conSonido {
		return b.enviarConSonido(ctx, e, conv, webp, ogg)
	}
	if err := b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarSticker(ctx, e.Info.Chat, webp, animado, citaDe(e))
	}); err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	return "ok"
}

// resultadoSticker es lo que devuelve la conversión de /s o /sa.
type resultadoSticker struct{ webp, ogg []byte }

// enviarConSonido manda el sticker con su audio. Si WhatsApp no lo admite, manda
// el sticker y el audio por separado, con un aviso (como el JS).
func (b *Bot) enviarConSonido(ctx context.Context, e *events.Message, conv Conversor, webp, ogg []byte) string {
	sinSonido, err := b.enviarStickerSonido(ctx, e.Info.Chat, citaDe(e), conv, webp, ogg)
	if err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	if sinSonido {
		b.responder(e, textoSinSonido)
	}
	return "ok"
}

// enviarStickerSonido manda el sticker con sonido. Si WhatsApp no lo admite, manda el sticker y el
// audio por separado y devuelve sinSonido = true (el llamador avisa). Error = no se pudo mandar nada útil.
func (b *Bot) enviarStickerSonido(ctx context.Context, chat types.JID, cita *wa.Cita, conv Conversor, webp, ogg []byte) (sinSonido bool, err error) {
	seg := 0
	if _, _, s, err := conv.Dimensiones(ctx, ogg); err == nil {
		seg = int(math.Round(s))
	}
	err = b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarStickerConSonido(ctx, chat, webp, true, ogg, seg, cita)
	})
	if err == nil {
		return false, nil
	}
	log.Printf("[bot] sticker con sonido no admitido: %v", err)
	if err := b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarSticker(ctx, chat, webp, true, cita)
	}); err != nil {
		return false, err
	}
	if err := b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarAudioPTT(ctx, chat, ogg, seg, cita)
	}); err != nil {
		return false, err
	}
	return true, nil
}

// stickerDeTexto implementa /s con solo texto.
func (b *Bot) stickerDeTexto(e *events.Message, letras string) string {
	conv, err := b.conversor()
	if err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	webp, err := convertir(b, "imagen", func(ctx context.Context) ([]byte, error) {
		return conv.StickerDeTexto(ctx, letras)
	})
	ctx := context.Background()
	if err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	if err := b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarSticker(ctx, e.Info.Chat, webp, false, citaDe(e))
	}); err != nil {
		return b.fallo(e, textoSinStickerFalla, err)
	}
	return "ok"
}

// comandoImagen implementa /imagen: el sticker citado pasa a imagen PNG.
func (b *Bot) comandoImagen(e *events.Message, contenido *waE2E.Message) string {
	medio, hay := buscarMedio(contenido, e.Info.ID)
	if !hay || medio.Contenido.GetStickerMessage() == nil {
		b.responder(e, textoImagenSinSticker)
		return "uso"
	}
	clave := "imagen|" + e.Info.Chat.String() + "|" + medio.ID
	if !b.dup.Tomar(clave, b.reloj()) {
		return "duplicado"
	}
	defer b.dup.Terminar(clave, b.reloj())

	conv, err := b.conversor()
	if err != nil {
		return b.fallo(e, textoImagenFalla, err)
	}
	datos, err := b.bajar(medio, tiempoDescarga)
	if err != nil {
		return b.fallo(e, textoImagenFalla, err)
	}
	type vuelta struct {
		png     []byte
		animado bool
	}
	res, err := convertir(b, "imagen", func(ctx context.Context) (v vuelta, err error) {
		v.png, v.animado, err = conv.StickerAImagen(ctx, datos)
		return v, err
	})
	if err != nil {
		return b.fallo(e, textoImagenFalla, err)
	}
	png, animado := res.png, res.animado
	ctx := context.Background()
	pie := ""
	if animado {
		pie = textoPrimerCuadro
	}
	if err := b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarImagen(ctx, e.Info.Chat, png, "image/png", pie, citaDe(e))
	}); err != nil {
		return b.fallo(e, textoImagenFalla, err)
	}
	return "ok"
}

// comandoCircular implementa /circular con un video propio o citado.
// Los enlaces todavía no se descargan.
func (b *Bot) comandoCircular(e *events.Message, contenido *waE2E.Message, resto string) string {
	medio, hay := buscarMedio(contenido, e.Info.ID)
	if !hay || medio.Tipo != "video" {
		b.responder(e, textoFaltaVideo)
		return "uso"
	}
	clave := "circular|" + e.Info.Chat.String() + "|" + medio.ID
	if !b.dup.Tomar(clave, b.reloj()) {
		return "duplicado"
	}
	defer b.dup.Terminar(clave, b.reloj())

	conv, err := b.conversor()
	if err != nil {
		return b.fallo(e, textoCircularFalla, err)
	}
	datos, err := b.bajar(medio, tiempoDescargaVideo)
	if err != nil {
		return b.fallo(e, textoCircularFalla, err)
	}
	res, err := convertir(b, "video", func(ctx context.Context) (c circular, err error) {
		if c.mp4, c.seg, err = conv.Circular(ctx, datos); err != nil {
			return c, err
		}
		if c.miniatura, _, _, err = conv.Miniatura(ctx, c.mp4); err != nil {
			return c, err
		}
		c.ancho, c.alto, _, err = conv.Dimensiones(ctx, c.mp4)
		return c, err
	})
	if err != nil {
		return b.fallo(e, textoCircularFalla, err)
	}
	mp4, seg, ancho, alto, miniatura := res.mp4, res.seg, res.ancho, res.alto, res.miniatura
	ctx := context.Background()
	if err := b.enviar(ctx, func(ctx context.Context) error {
		return b.salida.EnviarCircular(ctx, e.Info.Chat, mp4, seg, ancho, alto, miniatura, citaDe(e))
	}); err != nil {
		return b.fallo(e, textoCircularFalla, err)
	}
	return "ok"
}

// circular es un video circular ya convertido, listo para mandar.
type circular struct {
	mp4, miniatura   []byte
	seg, ancho, alto int
}

// conversor devuelve el conversor o un error si no está configurado.
func (b *Bot) conversor() (Conversor, error) {
	c := b.conversorActual()
	if c == nil {
		return nil, ErrorUsuario{Texto: textoSinConversor}
	}
	return c, nil
}

// conversorActual devuelve el conversor vigente (puede ser nil).
func (b *Bot) conversorActual() Conversor {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.conv
}

// descargas devuelve las descargas vigentes (puede ser nil).
func (b *Bot) descargas() Descargas {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.bajador
}

// FijarHerramientas pone el conversor y las descargas. En Android llegan cuando termina
// la preparación del entorno, después de arrancar el servidor. Cualquiera puede ser nil.
func (b *Bot) FijarHerramientas(conv Conversor, bajador Descargas) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.conv = conv
	b.bajador = bajador
	b.fijarPaqueteLocked()
}

// cola espera turno para convertir: los videos de a uno, las imágenes hasta tres a la vez.
// Devuelve la función que libera el turno.
func (b *Bot) cola(tipo string) func() {
	c := b.colaImagen
	if tipo == "video" {
		c = b.colaVideo
	}
	c <- struct{}{}
	return func() { <-c }
}

// bajar descarga el archivo del medio con un límite de tiempo.
func (b *Bot) bajar(medio Medio, plazo time.Duration) ([]byte, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), plazo)
	defer cancelar()
	datos, err := b.envio.Descargar(ctx, medio.Contenido)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, ErrorUsuario{Texto: textoDescargaLenta}
		}
		return nil, err
	}
	return datos, nil
}

// enviar ejecuta un envío con su propio límite de tiempo.
func (b *Bot) enviar(ctx context.Context, f func(context.Context) error) error {
	ctx, cancelar := context.WithTimeout(ctx, tiempoEnvio)
	defer cancelar()
	return f(ctx)
}

// fallo responde el error al usuario: el texto propio si lo trae, o el genérico.
// El detalle queda en el log. Devuelve el resultado para el registro.
func (b *Bot) fallo(e *events.Message, generico string, err error) string {
	if texto, ok := textoUsuario(err); ok {
		b.responder(e, texto)
		return "error_usuario"
	}
	log.Printf("[bot] %s %v", generico, err)
	b.responder(e, generico)
	return "error"
}

// responder manda un texto citando el mensaje original.
func (b *Bot) responder(e *events.Message, texto string) {
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvio)
	defer cancelar()
	if _, err := b.envio.EnviarTexto(ctx, e.Info.Chat, texto, citaDe(e)); err != nil {
		log.Printf("[bot] no pude responder: %v", err)
	}
}

// citaDe arma la cita del mensaje que se está procesando.
func citaDe(e *events.Message) *wa.Cita {
	cita := &wa.Cita{ID: e.Info.ID, Mensaje: e.RawMessage}
	if e.Info.Sender.User != "" {
		cita.Participante = e.Info.Sender.ToNonAD().String()
	}
	return cita
}
