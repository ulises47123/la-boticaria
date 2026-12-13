// Package api expone el núcleo por HTTP/JSON en 127.0.0.1.
//
// Seguridad: solo acepta Host 127.0.0.1 o localhost; si se configuró una clave (-clave),
// todas las rutas salvo GET /panel/* la piden en la cabecera X-Clave o en la cookie clave.
// No envía cabeceras CORS.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/skip2/go-qrcode"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/panel"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/respaldo"
	"laboticaria/nucleo/wa"
)

// Tope de líneas que devuelve /registro.
const maxRegistro = 500

// entradaRegistro es una línea de /registro: la entrada del bot más la hora corta local (HH:MM:SS).
type entradaRegistro struct {
	bot.Entrada
	HoraCorta string `json:"hora_corta"`
}

// Opciones configura el servidor.
type Opciones struct {
	// Clave de acceso. Vacía = sin autenticación (modo PC).
	Clave string
	// VersionApp se devuelve en /estado.version y /version (la versión de la app que lo lanza).
	VersionApp string
	// VersionNucleo se devuelve como "nucleo" en /version (versión del núcleo, = main.versionApp).
	VersionNucleo string
	// ArchivoApagado es el marcador de "apagado" (lo crea POST /desconectar y lo borra
	// POST /conectar, /vincular y /vincular-qr). Vacío = no se usa.
	ArchivoApagado string
	// Preparacion dice si el entorno Android todavía se está preparando y, si falló, por qué.
	// Puede ser nil (en ese caso nunca está preparando).
	Preparacion func() (preparando bool, errorTexto string)
	// IA es el motor del asistente (comandos y rutas /ia). Nil = las rutas /ia responden 503.
	IA *ia.Motor
	// Comandos propios y juegos (paquetes propios y juegos). Nil = las rutas de esa función responden 503.
	Propios *propios.Almacen
	Juegos  *juegos.Motor
	// Ayuda es la configuración de .ayuda (ayuda.json). Nil = las rutas /ayuda responden 503.
	Ayuda *ayuda.Almacen
	// Notas es "Mis notas" (RAG). Nil = las rutas /rag responden 503.
	Notas Notas
	// Recordatorios son los pendientes (.recordar). Nil = las rutas /recordatorios responden 503 y el respaldo no los incluye.
	Recordatorios Recordatorios
	// Carpeta es la carpeta de datos (la de config.json y los paquetes). El respaldo guarda ahí sus
	// temporales, así que tiene que estar en el mismo disco que la biblioteca de propios.
	Carpeta string
	// CarpetaCuentaX es la carpeta de la cuenta de X (cookies.txt, usuario.txt). Vacía = sin cuenta.
	CarpetaCuentaX string
}

// servidor agrupa lo que necesitan los manejadores.
type servidor struct {
	cliente       *wa.Cliente
	bot           *bot.Bot
	opc           Opciones
	clave         string
	mux           *http.ServeMux
	ia            *ia.Motor
	propios       *propios.Almacen
	juegos        *juegos.Motor
	ayuda         *ayuda.Almacen
	notas         Notas
	recordatorios Recordatorios
	respaldo      *respaldo.Servicio
}

// NuevoServidor devuelve el manejador HTTP con los endpoints del núcleo.
func NuevoServidor(cliente *wa.Cliente, b *bot.Bot, opc Opciones) http.Handler {
	s := &servidor{cliente: cliente, bot: b, opc: opc, clave: opc.Clave, mux: http.NewServeMux(), ia: opc.IA, propios: opc.Propios, juegos: opc.Juegos, ayuda: opc.Ayuda, notas: opc.Notas, recordatorios: opc.Recordatorios}
	s.respaldo = s.construirRespaldo()
	s.rutas()
	return s
}

// ServeHTTP aplica las reglas comunes (Host, clave) y despacha a la ruta.
func (s *servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !hostPermitido(r.Host) {
		escribirError(w, http.StatusForbidden, "host no permitido: el núcleo solo atiende en 127.0.0.1")
		return
	}
	if !esPanel(r) && !s.autorizado(r) {
		escribirError(w, http.StatusUnauthorized, "clave incorrecta o ausente")
		return
	}
	_, patron := s.mux.Handler(r)
	if patron == "" {
		if s.metodoAlterno(r) {
			escribirError(w, http.StatusMethodNotAllowed, "método no permitido para esta ruta")
		} else {
			escribirError(w, http.StatusNotFound, "no existe esta ruta")
		}
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *servidor) rutas() {
	mux := s.mux
	s.rutasIA()
	s.rutasPropios()
	s.rutasJuegos()
	s.rutasAyuda()
	s.rutasRespaldo()
	s.rutasRAG()
	s.rutasCuentaX()

	// GET /: redirige al panel.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/panel/", http.StatusFound)
	})

	// GET /panel/ y /panel/*: el panel web (archivos embebidos). Con ?clave=... válida pone la
	// cookie que usa el panel para llamar a la API.
	panelWeb := panel.Manejador()
	mux.HandleFunc("GET /panel/", func(w http.ResponseWriter, r *http.Request) {
		if s.clave != "" {
			if dada := r.URL.Query().Get("clave"); dada != "" && s.claveCoincide(dada) {
				http.SetCookie(w, &http.Cookie{
					Name:     cookieClave,
					Value:    dada,
					Path:     "/",
					HttpOnly: true,
					SameSite: http.SameSiteStrictMode,
				})
			}
		}
		panelWeb.ServeHTTP(w, r)
	})

	// GET /estado
	mux.HandleFunc("GET /estado", func(w http.ResponseWriter, r *http.Request) {
		preparando, errTexto := s.preparacion()
		fase, progreso := s.cliente.Fase(), s.cliente.Progreso()
		if preparando {
			fase, progreso = "preparando", -1
		}
		datos := map[string]any{
			"estado":          s.cliente.Estado(),
			"renovaciones_qr": s.cliente.RenovacionesQR(),
			"cuenta":          s.cliente.Cuenta(),
			"version":         s.opc.VersionApp,
			"preparando":      preparando,
			"fase":            fase,
			"progreso":        progreso,
			"pausado":         s.bot.Pausado(),
		}
		if errTexto != "" {
			datos["error_preparacion"] = errTexto
		}
		escribirJSON(w, http.StatusOK, datos)
	})

	// POST /conectar: reconecta con la sesión guardada (no vincula nada nuevo).
	mux.HandleFunc("POST /conectar", func(w http.ResponseWriter, r *http.Request) {
		s.quitarApagado()
		if err := s.cliente.Conectar(); err != nil {
			escribirError(w, http.StatusBadGateway, "no se pudo conectar con WhatsApp: "+err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"estado": s.cliente.Estado()})
	})

	// POST /desconectar: corta la conexión; la sesión queda guardada y el núcleo no vuelve a
	// conectarse solo al reiniciar.
	mux.HandleFunc("POST /desconectar", func(w http.ResponseWriter, r *http.Request) {
		s.marcarApagado()
		s.cliente.Desconectar()
		escribirJSON(w, http.StatusOK, map[string]any{"estado": s.cliente.Estado()})
	})

	// POST /cerrar-sesion: desvincula la cuenta en WhatsApp y borra la sesión local.
	mux.HandleFunc("POST /cerrar-sesion", func(w http.ResponseWriter, r *http.Request) {
		if err := s.cliente.CerrarSesion(); err != nil {
			escribirError(w, http.StatusBadGateway, err.Error())
			return
		}
		s.marcarApagado()
		escribirJSON(w, http.StatusOK, map[string]any{"estado": s.cliente.Estado(), "cuenta": ""})
	})

	// POST /vincular  body: {"telefono": "5492..."} -> {"codigo": "ABCD1234"}
	mux.HandleFunc("POST /vincular", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Telefono string `json:"telefono"`
		}
		if !leerJSON(w, r, 1<<10, &pedido) {
			return
		}
		s.quitarApagado()
		codigo, err := s.cliente.VincularConCodigo(strings.TrimSpace(pedido.Telefono))
		if err != nil {
			escribirError(w, http.StatusBadGateway, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"codigo": codigo})
	})

	// POST /vincular-qr: inicia la vinculación por QR; el código se lee con /qr.png o /qr.txt.
	mux.HandleFunc("POST /vincular-qr", func(w http.ResponseWriter, r *http.Request) {
		s.quitarApagado()
		if err := s.cliente.VincularConQR(); err != nil {
			escribirError(w, http.StatusBadGateway, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"estado": s.cliente.Estado()})
	})

	// GET /qr.png: el QR vigente como imagen PNG de 512 px.
	mux.HandleFunc("GET /qr.png", func(w http.ResponseWriter, r *http.Request) {
		texto, ok := s.cliente.QR()
		if !ok {
			escribirError(w, http.StatusNotFound, "no hay QR vigente")
			return
		}
		png, err := qrcode.Encode(texto, qrcode.Medium, 512)
		if err != nil {
			escribirError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(png)
	})

	// GET /qr.txt: el texto del QR vigente.
	mux.HandleFunc("GET /qr.txt", func(w http.ResponseWriter, r *http.Request) {
		texto, ok := s.cliente.QR()
		if !ok {
			escribirError(w, http.StatusNotFound, "no hay QR vigente")
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(texto))
	})

	// GET /permitidos -> {"jids": [...]}  (compatibilidad; ver /ajustes)
	mux.HandleFunc("GET /permitidos", func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, map[string]any{"jids": s.bot.Permitidos()})
	})

	// POST /permitidos  body: {"jids": ["...@s.whatsapp.net"]} -> se guarda en config.json
	mux.HandleFunc("POST /permitidos", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Jids []string `json:"jids"`
		}
		if !leerJSON(w, r, 16<<10, &pedido) {
			return
		}
		if err := s.bot.FijarPermitidos(pedido.Jids); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, map[string]any{"jids": s.bot.Permitidos()})
	})

	// GET /ajustes: responder, permitidos, prefijos, paquete, comandos y lista_comandos.
	mux.HandleFunc("GET /ajustes", func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, s.bot.Ajustes())
	})

	// PUT /ajustes: cambia los campos que vengan (ver bot.CambioAjustes) y los guarda.
	mux.HandleFunc("PUT /ajustes", func(w http.ResponseWriter, r *http.Request) {
		var cambio bot.CambioAjustes
		if !leerJSON(w, r, 64<<10, &cambio) {
			return
		}
		if err := s.bot.CambiarAjustes(cambio); err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, s.bot.Ajustes())
	})

	// GET /registro?n=100 -> últimos comandos (comando, resultado, duración; sin contenido)
	mux.HandleFunc("GET /registro", func(w http.ResponseWriter, r *http.Request) {
		n := 100
		if texto := r.URL.Query().Get("n"); texto != "" {
			v, err := strconv.Atoi(texto)
			if err != nil || v < 1 {
				escribirError(w, http.StatusBadRequest, "n debe ser un número positivo")
				return
			}
			n = v
		}
		if n > maxRegistro {
			n = maxRegistro
		}
		entradas := s.bot.Registro().Ultimas(n)
		salida := make([]entradaRegistro, 0, len(entradas))
		for _, e := range entradas {
			salida = append(salida, entradaRegistro{Entrada: e, HoraCorta: e.Hora.Local().Format("15:04:05")})
		}
		escribirJSON(w, http.StatusOK, map[string]any{"entradas": salida})
	})

	// GET /version
	// Recordatorios: rutas /recordatorios (ver api/recordatorios.go).
	s.rutasRecordatorios()

	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, map[string]any{
			"nucleo":    s.opc.VersionNucleo,
			"app":       s.opc.VersionApp,
			"whatsmeow": versionDependencia("go.mau.fi/whatsmeow"),
			"go":        runtime.Version(),
			"os":        runtime.GOOS,
			"arch":      runtime.GOARCH,
		})
	})
}

// preparacion devuelve el estado de la preparación del entorno (si la hay).
func (s *servidor) preparacion() (bool, string) {
	if s.opc.Preparacion == nil {
		return false, ""
	}
	return s.opc.Preparacion()
}

// marcarApagado crea el marcador de apagado (si hay archivo configurado).
func (s *servidor) marcarApagado() {
	if s.opc.ArchivoApagado == "" {
		return
	}
	if f, err := os.Create(s.opc.ArchivoApagado); err == nil {
		_ = f.Close()
	}
}

// quitarApagado borra el marcador de apagado.
func (s *servidor) quitarApagado() {
	if s.opc.ArchivoApagado == "" {
		return
	}
	_ = os.Remove(s.opc.ArchivoApagado)
}

// leerJSON decodifica el cuerpo con un tope de tamaño. Si falla, responde 400 y devuelve false.
func leerJSON(w http.ResponseWriter, r *http.Request, tope int64, destino any) bool {
	cuerpo := http.MaxBytesReader(w, r.Body, tope)
	if err := json.NewDecoder(cuerpo).Decode(destino); err != nil {
		if errors.Is(err, io.EOF) {
			escribirError(w, http.StatusBadRequest, "falta el cuerpo JSON")
			return false
		}
		escribirError(w, http.StatusBadRequest, "JSON inválido")
		return false
	}
	return true
}

// versionDependencia busca la versión de un módulo en el build info.
func versionDependencia(modulo string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "desconocida"
	}
	for _, dep := range info.Deps {
		if dep.Path == modulo {
			return dep.Version
		}
	}
	return "desconocida"
}
