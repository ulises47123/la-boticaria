package bot

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// Modos de "responder": a qué chats contesta el bot.
const (
	// ResponderTodos: cualquier chat (y cualquier remitente). Es el de la app Android.
	ResponderTodos = "todos"
	// ResponderSoloYo: solo el chat con uno mismo, con mensajes enviados desde la cuenta.
	// Es el de la PC por defecto.
	ResponderSoloYo = "solo_yo"
	// ResponderLista: solo los chats de Permitidos.
	ResponderLista = "lista"
)

// Reacciones son los emojis que el bot pone al mensaje del pedido mientras lo atiende
// (ver reacciones.go). Activas = false apaga todas.
type Reacciones struct {
	Activas  bool   `json:"activas"`
	Espera   string `json:"espera"`
	Enviando string `json:"enviando"`
	Listo    string `json:"listo"`
	Error    string `json:"error"`
}

// ReaccionesPorDefecto son las reacciones de la versión 1.2.0.
func ReaccionesPorDefecto() Reacciones {
	return Reacciones{Activas: true, Espera: "⏳", Enviando: "📤", Listo: "✅", Error: "❌"}
}

// completarReacciones pone el emoji por defecto en los que vengan vacíos.
func completarReacciones(r *Reacciones) {
	d := ReaccionesPorDefecto()
	if r.Espera == "" {
		r.Espera = d.Espera
	}
	if r.Enviando == "" {
		r.Enviando = d.Enviando
	}
	if r.Listo == "" {
		r.Listo = d.Listo
	}
	if r.Error == "" {
		r.Error = d.Error
	}
}

// Config es lo que se guarda en <datos>\config.json.
type Config struct {
	// Responder es ResponderTodos, ResponderSoloYo o ResponderLista. Vacío = formato viejo:
	// "lista" si hay permitidos, "solo_yo" si no.
	Responder string `json:"responder,omitempty"`
	// Permitidos son los JIDs de los chats donde responde el bot (modo "lista").
	Permitidos []string `json:"permitidos"`
	// Prefijos son los caracteres que inician un comando. Vacío = "/", "." y "!".
	Prefijos []string `json:"prefijos,omitempty"`
	// PaqueteNombre y PaqueteAutor van en el EXIF de los stickers.
	PaqueteNombre string `json:"paquete_nombre,omitempty"`
	PaqueteAutor  string `json:"paquete_autor,omitempty"`
	// Comandos apagados o encendidos por id (ver ListaComandos). Ausente = encendido.
	Comandos map[string]bool `json:"comandos,omitempty"`
	// Reacciones: emojis de estado por pedido. Un archivo viejo sin el campo usa las de por defecto.
	Reacciones Reacciones `json:"reacciones"`
	// Administradores pueden usar /bot on y /bot off (además del dueño). Números o JIDs.
	Administradores []string `json:"administradores,omitempty"`
	// Pausado: el bot ignora todos los comandos salvo /bot on (lo cambia /bot o PUT /ajustes).
	Pausado bool `json:"pausado,omitempty"`
	// JuegosActivos apaga de golpe las categorías "juegos" y "economia" (interruptor maestro).
	JuegosActivos bool `json:"juegos_activos,omitempty"`
	// AvanzadasActivas: sin esto, ningún comando de la categoría "avanzadas" funciona.
	AvanzadasActivas bool `json:"avanzadas_activas,omitempty"`
	// Canales: canal de WhatsApp activado por grupo (ver canal.go).
	Canales map[string]CanalGrupo `json:"canales,omitempty"`
	// CuentaX: quién usa la cuenta de X, vxTwitter y contenido sensible en grupos (cuentax.go).
	CuentaX CuentaX `json:"cuenta_x"`
}

// PrefijosPorDefecto son los prefijos que usa el bot si la configuración no trae ninguno.
var PrefijosPorDefecto = []string{"/", ".", "!"}

// CargarConfig lee el archivo; si no existe, devuelve la configuración vacía.
func CargarConfig(ruta string) (Config, error) {
	return CargarConfigPorDefecto(ruta, Config{})
}

// CargarConfigPorDefecto lee el archivo; si no existe, devuelve porDefecto. Un archivo del
// formato viejo (sin "responder") se completa según tenga o no permitidos, y los campos nuevos
// (reacciones) quedan con su valor por defecto si el archivo no los trae.
func CargarConfigPorDefecto(ruta string, porDefecto Config) (Config, error) {
	datos, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		completarReacciones(&porDefecto.Reacciones)
		if porDefecto.CuentaX.Quien == "" {
			porDefecto.CuentaX = CuentaXPorDefecto()
		}
		return porDefecto, nil
	}
	if err != nil {
		return Config{}, err
	}
	return DecodificarConfig(datos)
}

// DecodificarConfig lee el JSON de un config.json (del disco o de un respaldo). Se decodifica sobre
// valores por defecto: los campos que el JSON no trae quedan con su valor por defecto. No valida a fondo;
// para eso está ValidarConfig.
func DecodificarConfig(datos []byte) (Config, error) {
	c := Config{Reacciones: ReaccionesPorDefecto(), CuentaX: CuentaXPorDefecto()}
	if err := json.Unmarshal(datos, &c); err != nil {
		return Config{}, err
	}
	if c.Responder == "" {
		c.Responder = responderPorMigracion(c.Permitidos)
	}
	return c, nil
}

// ValidarConfig revisa una configuración completa (la de un respaldo) con las mismas reglas que
// CambiarAjustes y devuelve la versión lista para guardar. No cambia nada.
func ValidarConfig(c Config) (Config, error) {
	out := c
	if out.Responder == "" {
		out.Responder = responderPorMigracion(out.Permitidos)
	}
	if !responderValido(out.Responder) {
		return Config{}, fmt.Errorf("responder debe ser %q, %q o %q", ResponderTodos, ResponderSoloYo, ResponderLista)
	}
	jids, err := normalizarJIDs(out.Permitidos)
	if err != nil {
		return Config{}, err
	}
	out.Permitidos = jids
	if len(out.Prefijos) == 0 {
		out.Prefijos = append([]string(nil), PrefijosPorDefecto...)
	} else {
		lista, err := validarPrefijos(out.Prefijos)
		if err != nil {
			return Config{}, err
		}
		out.Prefijos = lista
	}
	cuenta, err := validarCuentaX(out.CuentaX)
	if err != nil {
		return Config{}, err
	}
	out.CuentaX = cuenta
	if err := validarTexto("paquete_nombre", out.PaqueteNombre); err != nil {
		return Config{}, err
	}
	if err := validarTexto("paquete_autor", out.PaqueteAutor); err != nil {
		return Config{}, err
	}
	out.PaqueteNombre = strings.TrimSpace(out.PaqueteNombre)
	out.PaqueteAutor = strings.TrimSpace(out.PaqueteAutor)
	for id := range out.Comandos {
		if !idValido(id) {
			return Config{}, fmt.Errorf("comando desconocido %q", id)
		}
	}
	completarReacciones(&out.Reacciones)
	if err := validarEmojisReacciones(out.Reacciones); err != nil {
		return Config{}, err
	}
	admins, err := normalizarAdministradores(out.Administradores)
	if err != nil {
		return Config{}, err
	}
	out.Administradores = admins
	return out, nil
}

// responderPorMigracion elige el modo para una configuración del formato viejo.
func responderPorMigracion(permitidos []string) string {
	if len(permitidos) > 0 {
		return ResponderLista
	}
	return ResponderSoloYo
}

// Guardar escribe el archivo de forma atómica (temporal y renombrado).
func (c Config) Guardar(ruta string) error {
	datos, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}
