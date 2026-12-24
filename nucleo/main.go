// Núcleo de La Boticaria: servidor local que envuelve whatsmeow.
//
// Arranca un servidor HTTP solo en 127.0.0.1. Sin una sesión guardada no se conecta a
// WhatsApp hasta que alguien lo pide por HTTP (POST /vincular o /vincular-qr). Con una
// sesión guardada conecta solo al arrancar, salvo que se haya apagado con POST /desconectar.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"laboticaria/nucleo/alarmas"
	"laboticaria/nucleo/api"
	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/descargas"
	"laboticaria/nucleo/entorno"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/medios"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/rag"
	"laboticaria/nucleo/recordatorios"
	"laboticaria/nucleo/red"
	"laboticaria/nucleo/wa"
)

// versionApp es la versión del núcleo. compilar.ps1 la fija con -ldflags "-X main.versionApp=...".
var versionApp = "1.5.1"

// nombreApagado es el marcador (dentro de la carpeta de datos) de "apagado por el usuario".
const nombreApagado = "apagado"

// listaFlag es un flag que se puede repetir (-entorno CLAVE=valor -entorno OTRA=valor).
type listaFlag []string

func (l *listaFlag) String() string { return strings.Join(*l, " ") }

func (l *listaFlag) Set(v string) error {
	*l = append(*l, v)
	return nil
}

// partesComando separa un comando con varias partes por "|" (p. ej. en Android,
// "/ruta/libpython.so|/ruta/yt-dlp"). Descarta las partes vacías.
func partesComando(s string) []string {
	var partes []string
	for _, p := range strings.Split(s, "|") {
		if p = strings.TrimSpace(p); p != "" {
			partes = append(partes, p)
		}
	}
	return partes
}

// estadoPreparacion dice si el entorno Android se está preparando y si falló.
type estadoPreparacion struct {
	mu         sync.Mutex
	preparando bool
	fallo      string
}

func (e *estadoPreparacion) leer() (bool, string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.preparando, e.fallo
}

func (e *estadoPreparacion) fijar(preparando bool, fallo string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.preparando, e.fallo = preparando, fallo
}

// herramientas son los programas externos que usan las conversiones y las descargas.
type herramientas struct {
	ffmpeg    string   // ruta o vacío (vacío = buscar ffmpeg en el PATH)
	ytdlp     []string // comando base de yt-dlp (vacío = buscar yt-dlp en el PATH)
	gallerydl []string // comando base de gallery-dl (vacío = buscar gallery-dl en el PATH; si no hay, sin gallery-dl)
	js        string   // valor para --js-runtimes
	entorno   []string // CLAVE=valor
	temp      string   // carpeta temporal
	fuente    string   // .ttf para los stickers de texto
	cuentaX   string   // carpeta de la cuenta de X (cookies.txt); vacía = sin cuenta
	vencida   string   // <datos>/cuenta-x-vencida.json
}

// armar crea el conversor y las descargas. Sin ffmpeg no hay conversiones (conv nil); sin
// yt-dlp o sin ffmpeg no hay descargas (bajador nil). Devuelve interfaces nil de verdad.
func armar(h herramientas) (bot.Conversor, bot.Descargas) {
	var conv bot.Conversor
	var bajador bot.Descargas

	ruta := h.ffmpeg
	if ruta == "" {
		if p, err := exec.LookPath("ffmpeg"); err == nil {
			ruta = p
		}
	} else if _, err := os.Stat(ruta); err != nil {
		log.Printf("ffmpeg no encontrado en %s: las conversiones no están disponibles", ruta)
		ruta = ""
	}
	if ruta != "" {
		if h.temp != "" {
			if err := os.MkdirAll(h.temp, 0o755); err != nil {
				log.Printf("no se pudo crear la carpeta temporal %s: %v", h.temp, err)
			}
		}
		conv = &medios.Herramientas{FFmpeg: ruta, Temp: h.temp, Fuente: h.fuente, Entorno: h.entorno}
		log.Printf("conversiones con ffmpeg: %s", ruta)
	} else {
		log.Printf("sin ffmpeg en -ffmpeg ni en el PATH: las conversiones no están disponibles")
	}

	cmd := h.ytdlp
	if len(cmd) == 0 {
		if p, err := exec.LookPath("yt-dlp"); err == nil {
			cmd = []string{p}
		}
	}
	gdl := h.gallerydl
	if len(gdl) == 0 {
		if p, err := exec.LookPath("gallery-dl"); err == nil {
			gdl = []string{p}
		}
	}
	if len(cmd) > 0 && ruta != "" {
		bajador = &descargas.Descargador{
			GalleryDL:      gdl,
			YtDlp:          cmd,
			FFmpeg:         ruta,
			JSRuntime:      h.js,
			Entorno:        h.entorno,
			Temp:           h.temp,
			CuentaX:        h.cuentaX,
			VencidaArchivo: h.vencida,
			Tarjeta:        (&medios.Herramientas{Fuente: h.fuente}).TarjetaPublicacion,
		}
		log.Printf("descargas con yt-dlp: %s", strings.Join(cmd, " "))
		if len(gdl) > 0 {
			log.Printf("TikTok con gallery-dl: %s", strings.Join(gdl, " "))
		} else {
			log.Printf("sin gallery-dl: los enlaces de TikTok usan solo yt-dlp")
		}
	} else {
		log.Printf("sin yt-dlp o sin ffmpeg: las descargas no están disponibles")
	}
	return conv, bajador
}

func main() {
	var variables listaFlag
	datos := flag.String("datos", "datos", "carpeta donde van sesion.db y config.json")
	puerto := flag.Int("puerto", 8791, "puerto local (solo 127.0.0.1)")
	ffmpeg := flag.String("ffmpeg", "", "ruta al ejecutable de ffmpeg (conversiones de medios)")
	temp := flag.String("temp", "", "carpeta temporal para las conversiones (vacío = la del sistema; en Android, <android-base>/temp)")
	fuente := flag.String("fuente", "", "archivo .ttf para los stickers de texto")
	cuentaX := flag.String("cuenta-x", "", "carpeta de la cuenta de X (cookies.txt y usuario.txt, los escribe la app); vacío = sin cuenta")
	ytdlp := flag.String("ytdlp", "", "comando base de yt-dlp; varias partes separadas por | (vacío = buscar yt-dlp en el PATH)")
	galleryDL := flag.String("gallery-dl", "", "comando base de gallery-dl para TikTok; varias partes separadas por | (vacío = buscar gallery-dl en el PATH)")
	js := flag.String("js", "", "valor para --js-runtimes de yt-dlp, p. ej. node o quickjs:/ruta/libqjs.so")
	flag.Var(&variables, "entorno", "variable de entorno para yt-dlp, ffmpeg y las conversiones, CLAVE=valor (repetible)")
	androidNativas := flag.String("android-nativas", "", "carpeta de bibliotecas nativas de la app (modo Android: prepara python, ffmpeg y yt-dlp)")
	androidBase := flag.String("android-base", "", "carpeta donde se descomprimen python y ffmpeg (modo Android)")
	clave := flag.String("clave", "", "clave de acceso: si se pone, todas las rutas salvo /panel/ la piden (cabecera X-Clave o cookie)")
	versionFlag := flag.String("version-app", versionApp, "versión de la app que lanza el núcleo (se devuelve en /estado y /version)")
	flag.Parse()
	for _, v := range variables {
		if !strings.Contains(v, "=") {
			log.Fatalf("-entorno debe ser CLAVE=valor, no %q", v)
		}
	}
	modoAndroid := *androidNativas != ""

	// En Android hay que configurar el resolvedor DNS antes de cualquier conexión.
	red.Configurar()
	configurarZona()

	if err := os.MkdirAll(*datos, 0o755); err != nil {
		log.Fatalf("no se pudo crear la carpeta de datos: %v", err)
	}
	carpeta, err := filepath.Abs(*datos)
	if err != nil {
		log.Fatalf("ruta de datos inválida: %v", err)
	}
	if *cuentaX != "" {
		if abs, err := filepath.Abs(*cuentaX); err == nil {
			*cuentaX = abs
		}
	}
	if modoAndroid {
		if *androidBase == "" {
			*androidBase = filepath.Join(carpeta, "base")
		}
		if *temp == "" {
			*temp = filepath.Join(*androidBase, "temp")
		}
	}

	// Abrir el store no toca la red: solo abre sesion.db.
	cliente, err := wa.Abrir(context.Background(), carpeta)
	if err != nil {
		log.Fatalf("no se pudo abrir el store: %v", err)
	}
	defer cliente.Cerrar()

	// Configuración del bot. Sin config.json: en Android responde a todos; en PC, solo a uno mismo.
	rutaConfig := filepath.Join(carpeta, "config.json")
	porDefecto := bot.Config{Responder: bot.ResponderSoloYo, Reacciones: bot.ReaccionesPorDefecto()}
	if modoAndroid {
		porDefecto.Responder = bot.ResponderTodos
	}
	config, err := bot.CargarConfigPorDefecto(rutaConfig, porDefecto)
	if err != nil {
		log.Fatalf("no se pudo leer config.json: %v", err)
	}

	// Motor de IA (asistente /mica y panel): configuración en ia.json.
	motorIA, err := ia.Nuevo(filepath.Join(carpeta, "ia.json"))
	if err != nil {
		log.Fatalf("no se pudo iniciar la IA: %v", err)
	}

	// "Mis notas" (RAG): bases de notas en la carpeta rag. Si no se abre, las notas quedan apagadas y
	// la API responde 503; el resto de la app sigue igual.
	baseRAG, err := rag.Abrir(filepath.Join(carpeta, "rag"), motorIA)
	if err != nil {
		log.Printf("mis notas: %v", err)
		baseRAG = nil
	}
	var notasBot bot.Notas
	var notasAPI api.Notas
	if baseRAG != nil {
		notasBot = puenteBot{baseRAG}
		notasAPI = puenteAPI{baseRAG}
	}

	// Comandos propios y juegos. El GIF de los comandos propios usa el ffmpeg del bot, que se
	// pasa por miBot (asignado enseguida; la conversión solo ocurre al subir un GIF).
	var miBot *bot.Bot
	convertirGif := func(ctx context.Context, origen, destino string) error {
		return miBot.ConvertirGif(ctx, origen, destino)
	}
	almacenPropios, err := propios.Abrir(filepath.Join(carpeta, "propios"), convertirGif)
	if err != nil {
		// El almacén igual responde (con lo último leído); la API muestra el error en GET /propios.
		log.Printf("comandos propios: %v", err)
	}
	if almacenPropios != nil {
		almacenPropios.Reservar(append(bot.PalabrasReservadas(), motorIA.Nombre()))
	}
	motorJuegos, err := juegos.Abrir(filepath.Join(carpeta, "juegos"))
	if err != nil {
		log.Printf("juegos desactivados: %v", err)
		motorJuegos = nil
	}

	// Configuración de .ayuda (ayuda.json). Con el JSON roto, la ayuda usa los valores por defecto y el
	// error sale por GET /ayuda (error_carga); el motor arranca igual.
	almacenAyuda, err := ayuda.Abrir(filepath.Join(carpeta, "ayuda"))
	if err != nil {
		log.Printf("ayuda: %v", err)
	}

	// Recordatorios (.recordar): pendientes en recordatorios.json. Si no se abren, los comandos dicen que no
	// están disponibles y el resto de la app sigue igual. Al reconectar, se mandan los que vencieron mientras tanto.
	servicioRecordatorios, err := recordatorios.Abrir(carpeta, recordatorios.Opciones{Envio: puenteEnvioRecordatorios{cliente}})
	if err != nil {
		log.Printf("recordatorios: %v", err)
		servicioRecordatorios = nil
	}
	var recsBot bot.Recordatorios
	var recsAPI api.Recordatorios
	if servicioRecordatorios != nil {
		recsBot, recsAPI = servicioRecordatorios, servicioRecordatorios
	}
	// Alarmas (.alarma): pendientes en alarmas.json. El bot solo las anota; las hace sonar la app Android, que
	// mira ese archivo.
	var alarmasBot bot.Alarmas
	if servicioAlarmas, err := alarmas.Abrir(carpeta, nil); err != nil {
		log.Printf("alarmas: %v", err)
	} else {
		alarmasBot = servicioAlarmas
	}
	cliente.AlConectar(func() {
		if servicioRecordatorios != nil {
			servicioRecordatorios.AlConectar()
		}
	})

	// Sin herramientas al principio: en Android llegan cuando termina la preparación.
	miBot = bot.Nuevo(bot.Opciones{
		Enviador:      cliente,
		Config:        config,
		RutaConfig:    rutaConfig,
		IA:            motorIA,
		Notas:         notasBot,
		Juegos:        motorJuegos,
		Propios:       almacenPropios,
		Ayuda:         almacenAyuda,
		Recordatorios: recsBot,
		Alarmas:       alarmasBot,
		Version:       *versionFlag,
		DirJoin:       filepath.Join(carpeta, "join"),
	})
	cliente.AlRecibirMensaje(miBot.Manejar)
	cliente.AlCambiarGrupo(miBot.ManejarCambioGrupo)

	explicitas := herramientas{
		ffmpeg:    *ffmpeg,
		ytdlp:     partesComando(*ytdlp),
		gallerydl: partesComando(*galleryDL),
		js:        *js,
		entorno:   variables,
		temp:      *temp,
		fuente:    *fuente,
		cuentaX:   *cuentaX,
		vencida:   descargas.RutaVencida(carpeta),
	}
	estado := &estadoPreparacion{}
	if modoAndroid {
		// Antes de escuchar: la app ve "preparando" desde la primera petición.
		estado.fijar(true, "")
	} else {
		miBot.FijarHerramientas(armar(explicitas))
	}

	// Solo loopback: nadie fuera de esta máquina puede hablar con el núcleo.
	direccion := fmt.Sprintf("127.0.0.1:%d", *puerto)
	escucha, err := net.Listen("tcp", direccion)
	if err != nil {
		log.Fatalf("no se pudo escuchar en %s: %v", direccion, err)
	}

	servidor := &http.Server{
		Handler: api.NuevoServidor(cliente, miBot, api.Opciones{
			IA:             motorIA,
			Notas:          notasAPI,
			Propios:        almacenPropios,
			Juegos:         motorJuegos,
			Ayuda:          almacenAyuda,
			Recordatorios:  recsAPI,
			Carpeta:        carpeta,
			CarpetaCuentaX: *cuentaX,
			Clave:          *clave,
			VersionApp:     *versionFlag,
			VersionNucleo:  versionApp,
			ArchivoApagado: filepath.Join(carpeta, nombreApagado),
			Preparacion:    estado.leer,
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("núcleo escuchando en http://%s (datos: %s)", direccion, carpeta)
		if err := servidor.Serve(escucha); err != nil && err != http.ErrServerClosed {
			log.Fatalf("error del servidor: %v", err)
		}
	}()

	go func() {
		if modoAndroid {
			e, err := entorno.Preparar(*androidNativas, *androidBase)
			if err != nil {
				log.Printf("no se pudo preparar el entorno Android: %v", err)
				estado.fijar(false, err.Error())
				miBot.FijarHerramientas(armar(explicitas))
			} else {
				h := explicitas
				if h.ffmpeg == "" {
					h.ffmpeg = e.FFmpeg
				}
				if len(h.ytdlp) == 0 {
					h.ytdlp = e.YtDlp
				}
				if len(h.gallerydl) == 0 {
					h.gallerydl = e.GalleryDL
				}
				if h.js == "" {
					h.js = e.JSRuntime
				}
				// Primero las variables de la preparación y después las de -entorno: si se
				// repite una clave, gana la explícita.
				h.entorno = append(append([]string{}, e.Variables...), variables...)
				miBot.FijarHerramientas(armar(h))
				estado.fijar(false, "")
				log.Printf("entorno Android listo")
			}
		}
		autoconectar(cliente, carpeta)
	}()

	// Ctrl+C o SIGTERM: cierre ordenado.
	senal := make(chan os.Signal, 1)
	signal.Notify(senal, os.Interrupt, syscall.SIGTERM)
	<-senal

	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	cliente.Desconectar()
	if servicioRecordatorios != nil {
		servicioRecordatorios.Cerrar()
	}
	_ = servidor.Shutdown(ctx)
	log.Printf("núcleo detenido")
}

// autoconectar conecta con la sesión guardada, salvo que se haya apagado con /desconectar.
func autoconectar(cliente *wa.Cliente, carpeta string) {
	if !cliente.Vinculada() {
		log.Printf("sin sesión guardada: no se conecta hasta que se vincule")
		return
	}
	if _, err := os.Stat(filepath.Join(carpeta, nombreApagado)); err == nil {
		log.Printf("apagado por el usuario (%s): no se conecta solo", nombreApagado)
		return
	}
	if err := cliente.Conectar(); err != nil {
		log.Printf("no se pudo conectar solo con la sesión guardada: %v", err)
		return
	}
	log.Printf("conectado con la sesión guardada")
}
