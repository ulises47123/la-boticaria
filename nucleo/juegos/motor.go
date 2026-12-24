package juegos

// Motor de juegos, economía y grupo. No se conecta a WhatsApp: recibe el contexto de cada mensaje
// y devuelve el texto a mandar y, si hace falta, la acción de grupo que debe ejecutar el bot.

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ErrDesconocido es el error de Ejecutar cuando el ID no existe en el catálogo.
var ErrDesconocido = errors.New("juegos: comando desconocido")

// Contexto es lo que el bot sabe del mensaje que disparó el comando.
type Contexto struct {
	ChatID, UsuarioID, Nombre string
	EsGrupo, EsAdmin, EsDueno bool
	Objetivo, NombreObjetivo  string // persona mencionada o a la que se responde ("" si no hay)
	Menciones                 []string
	Participantes             []string // IDs del grupo, si el juego necesita elegir a alguien
	Ahora                     time.Time

	// Campos de grupo (extensión): el motor no puede saber quién es admin ni quién es el bot
	// sin esto. Los comandos de grupo los necesitan para decidir.
	Admins     []string // IDs de los administradores del grupo
	Bot        string   // ID del propio bot
	BotEsAdmin bool     // el bot es admin del grupo (sin esto no puede sacar ni admitir a nadie)
}

// Respuesta es lo que el bot tiene que mandar. Si Accion no está vacía, el bot ejecuta la acción
// real con Objetivo; Texto es entonces el aviso de éxito (ver LEEME.md).
type Respuesta struct {
	Texto     string
	Menciones []string
	Accion    string // "" normalmente; "expulsar" | "admitir" | "cerrar" | "abrir" | "promover" | "degradar" | "todos" | "eliminar"
	Objetivo  string
	Foto      string // ID cuya foto de perfil va con el texto (solo /economia)
}

// Motor guarda las cuentas y los ajustes. Es seguro para uso concurrente: cada Ejecutar toma un
// candado y cada cambio se escribe a disco antes de responder.
type Motor struct {
	mu      sync.Mutex
	carpeta string
	ajustes Ajustes
	avisos  []string
	cuentas map[string]map[string]*Cuenta // grupo -> usuario -> cuenta
	azar    func() float64
}

// Cuenta es la cuenta de una persona dentro de un grupo. Mismo formato que economia.json de la
// boticaria: mano y banco en monedas enteras; esperas guarda el último uso en ms desde 1970.
type Cuenta struct {
	Mano    int64            `json:"mano"`
	Banco   int64            `json:"banco"`
	Esperas map[string]int64 `json:"esperas"`
}

// Abrir carga (o crea) los archivos de <carpeta>: economia.json y ajustes.json. Los problemas que no
// impiden arrancar (ajustes inválidos, economía dañada) quedan en Avisos().
func Abrir(carpeta string) (*Motor, error) {
	if err := os.MkdirAll(carpeta, 0o755); err != nil {
		return nil, err
	}
	m := &Motor{carpeta: carpeta, azar: rand.Float64, cuentas: map[string]map[string]*Cuenta{}}
	aj, avisos, err := cargarAjustes(filepath.Join(carpeta, archivoAjustes))
	if err != nil {
		return nil, err
	}
	m.ajustes = aj
	m.avisos = append(m.avisos, avisos...)
	if err := m.leerEconomia(); err != nil {
		return nil, err
	}
	return m, nil
}

const (
	archivoEconomia = "economia.json"
	archivoAjustes  = "ajustes.json"
)

// Avisos devuelve los problemas de carga (valores ignorados, economía dañada). Se leen una vez al abrir.
func (m *Motor) Avisos() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.avisos...)
}

// PonerAzar cambia la fuente de aleatoriedad (para pruebas). f devuelve valores en [0, 1).
func (m *Motor) PonerAzar(f func() float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.azar = f
}

// Saldo devuelve mano + banco de la persona sumando todos los grupos.
func (m *Motor) Saldo(usuarioID string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := normalizarID(usuarioID)
	var total int64
	for _, g := range m.cuentas {
		if c, ok := g[id]; ok {
			total += c.Mano + c.Banco
		}
	}
	return total
}

// SaldoEn devuelve mano y banco de la persona en un grupo concreto.
func (m *Motor) SaldoEn(grupo, usuarioID string) (mano, banco int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.cuentas[grupo][normalizarID(usuarioID)]; ok {
		return c.Mano, c.Banco
	}
	return 0, 0
}

// Resolver convierte una palabra (con o sin barra, en cualquier mayúscula) en el ID del catálogo.
func (m *Motor) Resolver(palabra string) (string, bool) {
	p := normalizarPalabra(palabra)
	for _, i := range catalogo {
		if p == i.ID {
			return i.ID, true
		}
		for _, a := range i.Alias {
			if p == a {
				return i.ID, true
			}
		}
	}
	return "", false
}

// normalizarLista pasa normalizarID a cada ID (sin tocar la lista original).
func normalizarLista(ids []string) []string {
	if ids == nil {
		return nil
	}
	salida := make([]string, len(ids))
	for i, id := range ids {
		salida[i] = normalizarID(id)
	}
	return salida
}

func normalizarPalabra(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	return strings.TrimLeft(p, "/!.# ")
}

// Ejecutar atiende un comando. id es Info.ID (o un alias, que también se acepta). args son las palabras
// después del comando; las que empiezan con @ (menciones) se quitan antes de procesar.
func (m *Motor) Ejecutar(ctx Contexto, id string, args []string) (Respuesta, error) {
	if _, ok := buscarInfo(id); !ok {
		cid, ok := m.Resolver(id)
		if !ok {
			return Respuesta{}, ErrDesconocido
		}
		id = cid
	}
	if ctx.Ahora.IsZero() {
		ctx.Ahora = time.Now()
	}
	ctx.UsuarioID = normalizarID(ctx.UsuarioID)
	ctx.Objetivo = normalizarID(ctx.Objetivo)
	ctx.Bot = normalizarID(ctx.Bot)
	ctx.Participantes = normalizarLista(ctx.Participantes)
	ctx.Admins = normalizarLista(ctx.Admins)
	var limpios []string
	for _, a := range args {
		if a != "" && !strings.HasPrefix(a, "@") {
			limpios = append(limpios, a)
		}
	}

	if esDeGrupo(id) {
		return ejecutarGrupo(ctx, id, limpios)
	}
	if esInteraccion(id) {
		return m.ejecutarInteraccion(ctx, id), nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if !ctx.EsGrupo {
		return Respuesta{Texto: respuestaCon("Economía", "Los comandos de economía y la ruleta solo funcionan en grupos.")}, nil
	}
	e := &ejecucion{m: m, ctx: ctx, args: limpios, ahora: ctx.Ahora.UnixMilli(), grupo: ctx.ChatID}
	e.yo = m.cuenta(ctx.ChatID, ctx.UsuarioID)
	return e.despachar(id)
}

// ejecucion reúne lo que necesita un comando de economía mientras se atiende.
type ejecucion struct {
	m         *Motor
	ctx       Contexto
	args      []string
	ahora     int64
	grupo     string
	yo        *Cuenta
	menciones []string
}

// mencionar agrega un ID a las menciones de la respuesta y devuelve su forma visible (@numero).
func (e *ejecucion) mencionar(id string) string {
	e.menciones = appendUnico(e.menciones, id)
	return arroba(id)
}

func appendUnico(lista []string, id string) []string {
	for _, x := range lista {
		if x == id {
			return lista
		}
	}
	return append(lista, id)
}

func (e *ejecucion) enMano() string {
	return fmt.Sprintf("En mano: %s monedas", negrita(plata(e.yo.Mano)))
}

// listo guarda la economía y arma la respuesta. Si no se puede guardar, recarga lo último que
// quedó en disco (para no dejar memoria distinta del archivo) y devuelve el error.
func (e *ejecucion) listo(cabecera string, renglones ...string) (Respuesta, error) {
	if err := e.m.guardarEconomia(); err != nil {
		e.m.leerEconomia()
		return Respuesta{}, fmt.Errorf("juegos: no se pudo guardar la economía: %w", err)
	}
	return Respuesta{Texto: respuestaCon(cabecera, renglones...), Menciones: e.menciones}, nil
}

// despachar elige el comando ya validado. Cada caso está en su archivo de juego.
func (e *ejecucion) despachar(id string) (Respuesta, error) {
	switch id {
	case "saldo":
		return e.saldo()
	case "diario":
		return e.diario()
	case "trabajar":
		return e.trabajar()
	case "crimen":
		return e.crimen()
	case "caraocruz":
		return e.caraOCruz()
	case "ruleta":
		return e.ruleta()
	case "depositar":
		return e.depositar()
	case "retirar":
		return e.retirar()
	case "pagar":
		return e.pagar()
	case "robar":
		return e.robar()
	case "top":
		return e.top()
	case "economia":
		return e.info()
	}
	return Respuesta{}, ErrDesconocido
}

// entre devuelve un entero entre min y max (ambos incluidos), como entre() del JS.
func (m *Motor) entre(min, max int64) int64 {
	return min + int64(m.azar()*float64(max-min+1))
}

// cuenta devuelve la cuenta (la crea si no existe). Hay que tener el candado.
func (m *Motor) cuenta(grupo, usuario string) *Cuenta {
	g := m.cuentas[grupo]
	if g == nil {
		g = map[string]*Cuenta{}
		m.cuentas[grupo] = g
	}
	c := g[usuario]
	if c == nil {
		c = &Cuenta{Esperas: map[string]int64{}}
		g[usuario] = c
	}
	if c.Esperas == nil {
		c.Esperas = map[string]int64{}
	}
	return c
}

// faltaPara cuánto falta (ms) para que la persona pueda volver a usar el juego.
func (e *ejecucion) faltaPara(cosa string) int64 {
	falta := e.yo.Esperas[cosa] + e.m.ajustes.esperaMs(cosa) - e.ahora
	if falta < 0 {
		return 0
	}
	return falta
}

// guardarEconomia escribe economia.json de forma atómica (archivo temporal y renombrado).
func (m *Motor) guardarEconomia() error {
	datos, err := json.Marshal(m.cuentas)
	if err != nil {
		return err
	}
	return escribirAtomico(filepath.Join(m.carpeta, archivoEconomia), datos)
}

// leerEconomia carga economia.json. Si está dañado, lo guarda como .roto-<ms> y arranca de cero.
func (m *Motor) leerEconomia() error {
	ruta := filepath.Join(m.carpeta, archivoEconomia)
	datos, err := os.ReadFile(ruta)
	cuentas := map[string]map[string]*Cuenta{}
	switch {
	case os.IsNotExist(err):
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(datos, &cuentas); err != nil {
			roto := fmt.Sprintf("%s.roto-%d", ruta, time.Now().UnixMilli())
			_ = os.Rename(ruta, roto)
			m.avisos = append(m.avisos, fmt.Sprintf("economia.json estaba dañado (%v); se guardó en %s y se empieza de cero", err, filepath.Base(roto)))
			cuentas = map[string]map[string]*Cuenta{}
		}
	}
	for _, g := range cuentas {
		for _, c := range g {
			if c.Esperas == nil {
				c.Esperas = map[string]int64{}
			}
		}
	}
	m.cuentas = cuentas
	return nil
}

// Importar trae los saldos de una boticaria anterior (economia.json del JS o del escritorio). Las
// cuentas que ya existen en el mismo grupo y persona se reemplazan; las demás no se tocan.
// Devuelve cuántas cuentas se importaron.
func (m *Motor) Importar(rutaJSONViejo string) (n int, err error) {
	datos, err := os.ReadFile(rutaJSONViejo)
	if err != nil {
		return 0, err
	}
	var viejo map[string]map[string]*Cuenta
	if err := json.Unmarshal(datos, &viejo); err != nil {
		return 0, fmt.Errorf("economia.json viejo no se entiende: %w", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	avisos := 0
	for grupo, usuarios := range viejo {
		for usuario, c := range usuarios {
			if c == nil {
				continue
			}
			if c.Mano < 0 || c.Banco < 0 {
				avisos++
				if c.Mano < 0 {
					c.Mano = 0
				}
				if c.Banco < 0 {
					c.Banco = 0
				}
			}
			if c.Esperas == nil {
				c.Esperas = map[string]int64{}
			}
			if m.cuentas[grupo] == nil {
				m.cuentas[grupo] = map[string]*Cuenta{}
			}
			m.cuentas[grupo][normalizarID(usuario)] = c
			n++
		}
	}
	if avisos > 0 {
		m.avisos = append(m.avisos, fmt.Sprintf("Importar: %d cuenta(s) con saldo negativo se pusieron en 0", avisos))
	}
	if err := m.guardarEconomia(); err != nil {
		m.leerEconomia()
		return 0, err
	}
	return n, nil
}

// buscarInfo busca un comando del catálogo por ID exacto.
func buscarInfo(id string) (Info, bool) {
	for _, i := range catalogo {
		if i.ID == id {
			return i, true
		}
	}
	return Info{}, false
}

// ordenarTop ordena por total descendente y, en empate, por ID (para que el ranking sea estable).
func ordenarTop(filas []filaTop) {
	sort.SliceStable(filas, func(i, j int) bool {
		if filas[i].total != filas[j].total {
			return filas[i].total > filas[j].total
		}
		return filas[i].id < filas[j].id
	})
}
