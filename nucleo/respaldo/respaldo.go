// Package respaldo arma y lee el zip de respaldo de toda la configuración de La boticaria
// (CONTRATO-1.3.md): bot, IA, .ayuda, juegos, economía y comandos propios. No sabe de HTTP: lo usa
// api/respaldo.go. Los módulos entran por interfaces chicas, así se prueban con los tipos reales.
package respaldo

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/propios"
)

// FormatoActual es el formato del manifiesto que escribe Exportar.
const FormatoActual = 2

// TamanoMaximoZip es lo máximo que puede pesar un respaldo al importarlo.
const TamanoMaximoZip = 200 << 20

// Ids de las partes, en el orden en que se aplican (y se deshacen al revés).
const (
	ParteBot           = "bot"
	ParteIA            = "ia"
	ParteAyuda         = "ayuda"
	ParteJuegos        = "juegos"
	ParteEconomia      = "economia"
	PartePropios       = "propios"
	ParteRAG           = "rag"
	ParteRecordatorios = "recordatorios"
)

var ordenPartes = []string{ParteBot, ParteIA, ParteAyuda, ParteJuegos, ParteEconomia, PartePropios, ParteRAG, ParteRecordatorios}

var nombresPartes = map[string]string{
	ParteBot:           "Ajustes del bot",
	ParteIA:            "Asistente de IA",
	ParteAyuda:         "Mensaje de .ayuda",
	ParteJuegos:        "Ajustes de juegos",
	ParteEconomia:      "Saldos de la economía",
	PartePropios:       "Comandos propios",
	ParteRAG:           "Mis notas",
	ParteRecordatorios: "Recordatorios pendientes",
}

// Bot es lo que el respaldo necesita del bot (lo cumple *bot.Bot).
type Bot interface {
	ConfigCompleta() bot.Config
	ReemplazarConfig(c bot.Config) error
}

// IA es lo que el respaldo necesita del asistente (lo cumple *ia.Motor).
type IA interface {
	ConfigCompleta() ia.Config
	ReemplazarConfig(c ia.Config, conservarClaves bool) error
}

// Ayuda es lo que el respaldo necesita de .ayuda (lo cumple *ayuda.Almacen).
type Ayuda interface {
	Config() ayuda.Configuracion
	Guardar(c ayuda.Configuracion) error
	ErrorCarga() error
}

// Juegos es lo que el respaldo necesita del motor de juegos (lo cumple *juegos.Motor).
type Juegos interface {
	AjustesJSON() ([]byte, error)
	PonerAjustesJSON(datos []byte) error
	EconomiaJSON() ([]byte, error)
	PonerEconomiaJSON(datos []byte) error
}

// Propios es lo que el respaldo necesita de los comandos propios (lo cumple *propios.Almacen).
type Propios interface {
	EscribirEnZip(zw *zip.Writer, prefijo string) error
	Aplicar(im *propios.Importacion) (func() error, error)
}

// Recordatorios es lo que el respaldo necesita de los recordatorios pendientes (lo cumple *recordatorios.Servicio).
type Recordatorios interface {
	ExportarJSON() ([]byte, error)
	PonerJSON(datos []byte) error
}

// Opciones son los módulos y la carpeta de datos. Un módulo nil no se exporta y pedirlo al importar da 409.
type Opciones struct {
	// Carpeta es la carpeta de datos: los archivos temporales del respaldo van ahí (mismo disco que la
	// biblioteca de propios, para poder mover los archivos sin copiarlos).
	Carpeta string
	// Version es la versión de la app que se escribe en el manifiesto.
	Version string
	Bot     Bot
	IA      IA
	Ayuda   Ayuda
	Juegos  Juegos
	Propios Propios
	RAG     RAG
	// Recordatorios puede ser nil: entonces la parte no se exporta y pedirla al importar da 409.
	Recordatorios Recordatorios
}

// Servicio exporta, analiza e importa respaldos.
type Servicio struct {
	carpeta       string
	version       string
	bot           Bot
	ia            IA
	ayuda         Ayuda
	juegos        Juegos
	propios       Propios
	rag           RAG
	recordatorios Recordatorios

	importando sync.Mutex // una importación a la vez
}

// Nuevo crea el servicio con los módulos dados.
func Nuevo(o Opciones) *Servicio {
	return &Servicio{carpeta: o.Carpeta, version: o.Version, bot: o.Bot, ia: o.IA, ayuda: o.Ayuda,
		juegos: o.Juegos, propios: o.Propios, rag: o.RAG, recordatorios: o.Recordatorios}
}

// Error es un fallo con el código HTTP que le corresponde: 400 (el respaldo o el pedido no sirven),
// 409 (conflicto: otra importación o un módulo que no está en este celular) o 500 (no se pudo aplicar
// y se deshizo lo aplicado).
type Error struct {
	Estado int
	Texto  string
}

func (e *Error) Error() string { return e.Texto }

func pedido(formato string, a ...any) error {
	return &Error{Estado: 400, Texto: fmt.Sprintf(formato, a...)}
}

func conflicto(formato string, a ...any) error {
	return &Error{Estado: 409, Texto: fmt.Sprintf(formato, a...)}
}

// Manifiesto es manifiesto.json. Partes lista lo que trae el zip; IAConClaves dice si ia.json trae claves.
type Manifiesto struct {
	Formato     int      `json:"formato"`
	App         string   `json:"app"`
	Creado      string   `json:"creado"`
	Partes      []string `json:"partes"`
	IAConClaves bool     `json:"ia_con_claves"`
}

// Exportar escribe el respaldo en destino. claves dice si la IA incluye sus claves; economia, si incluye
// los saldos de la economía (solo si el motor de juegos existe); conRecordatorios, si incluye los pendientes.
func (s *Servicio) Exportar(destino io.Writer, claves, economia, conRAG, conRecordatorios bool) error {
	man := Manifiesto{Formato: FormatoActual, App: s.version, Creado: time.Now().Format(time.RFC3339), Partes: []string{}}
	type archivo struct {
		nombre string
		datos  []byte
	}
	var jsons []archivo
	agregarJSON := func(nombre string, v any) error {
		d, err := aJSON(v)
		if err != nil {
			return err
		}
		jsons = append(jsons, archivo{nombre, d})
		return nil
	}

	if s.bot != nil {
		if err := agregarJSON("bot/config.json", s.bot.ConfigCompleta()); err != nil {
			return err
		}
		man.Partes = append(man.Partes, ParteBot)
	}
	if s.ia != nil {
		c := s.ia.ConfigCompleta()
		if !claves {
			c.Claves = []ia.Clave{}
		}
		man.IAConClaves = claves
		if err := agregarJSON("ia/ia.json", c); err != nil {
			return err
		}
		man.Partes = append(man.Partes, ParteIA)
	}
	if s.ayuda != nil {
		if err := agregarJSON("ayuda/ayuda.json", s.ayuda.Config()); err != nil {
			return err
		}
		man.Partes = append(man.Partes, ParteAyuda)
	}
	if s.juegos != nil {
		aj, err := s.juegos.AjustesJSON()
		if err != nil {
			return fmt.Errorf("ajustes de juegos: %w", err)
		}
		jsons = append(jsons, archivo{"juegos/ajustes.json", aj})
		man.Partes = append(man.Partes, ParteJuegos)
		if economia {
			ec, err := s.juegos.EconomiaJSON()
			if err != nil {
				return fmt.Errorf("economía: %w", err)
			}
			jsons = append(jsons, archivo{"juegos/economia.json", ec})
			man.Partes = append(man.Partes, ParteEconomia)
		}
	}
	if s.propios != nil {
		man.Partes = append(man.Partes, PartePropios)
	}
	var archivosRAG map[string][]byte
	if conRAG && s.rag != nil {
		var err error
		if archivosRAG, err = s.exportarRAG(); err != nil {
			return err
		}
		man.Partes = append(man.Partes, ParteRAG)
	}

	if conRecordatorios && s.recordatorios != nil {
		datos, err := s.recordatorios.ExportarJSON()
		if err != nil {
			return fmt.Errorf("recordatorios: %w", err)
		}
		jsons = append(jsons, archivo{archivoRecordatorios, datos})
		man.Partes = append(man.Partes, ParteRecordatorios)
	}

	datosMan, err := aJSON(man)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(destino)
	if err := escribirEntrada(zw, nombreManifiesto, datosMan); err != nil {
		return err
	}
	for _, a := range jsons {
		if err := escribirEntrada(zw, a.nombre, a.datos); err != nil {
			return err
		}
	}
	if s.propios != nil {
		if err := s.propios.EscribirEnZip(zw, "propios/"); err != nil {
			return fmt.Errorf("comandos propios: %w", err)
		}
	}
	for nombre, datos := range archivosRAG {
		if err := escribirEntrada(zw, prefijoRAG+nombre, datos); err != nil {
			return err
		}
	}
	return zw.Close()
}

// ExportarTemporal escribe el respaldo en un archivo temporal de la carpeta de datos y devuelve su ruta.
// Quien lo pide lo borra con Descartar.
func (s *Servicio) ExportarTemporal(claves, economia, conRAG, conRecordatorios bool) (string, error) {
	f, err := os.CreateTemp(s.carpeta, "respaldo-exportar-*.zip")
	if err != nil {
		return "", err
	}
	ruta := f.Name()
	err = s.Exportar(f, claves, economia, conRAG, conRecordatorios)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(ruta)
		return "", err
	}
	return ruta, nil
}

// GuardarSubida copia un zip subido a un archivo temporal de la carpeta de datos y devuelve su ruta.
// Quien lo pide lo borra con Descartar. Si pesa más de TamanoMaximoZip, devuelve un 400.
func (s *Servicio) GuardarSubida(r io.Reader) (string, error) {
	f, err := os.CreateTemp(s.carpeta, "respaldo-subida-*.zip")
	if err != nil {
		return "", err
	}
	ruta := f.Name()
	n, err := io.Copy(f, io.LimitReader(r, TamanoMaximoZip+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > TamanoMaximoZip {
		err = pedido("El respaldo pesa más de 200 MB.")
	}
	if err != nil {
		_ = os.Remove(ruta)
		return "", err
	}
	return ruta, nil
}

// Descartar borra un archivo temporal de GuardarSubida o ExportarTemporal.
func (s *Servicio) Descartar(ruta string) {
	if ruta != "" {
		_ = os.Remove(ruta)
	}
}

// esParte dice si el id es una de las partes del respaldo.
func esParte(id string) bool {
	for _, p := range ordenPartes {
		if p == id {
			return true
		}
	}
	return false
}

// aJSON lo pasa a JSON con sangría de dos espacios, sin escapar <, > ni &.
func aJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func escribirEntrada(zw *zip.Writer, nombre string, datos []byte) error {
	w, err := zw.Create(nombre)
	if err != nil {
		return err
	}
	_, err = w.Write(datos)
	return err
}
