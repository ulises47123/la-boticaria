#!/usr/bin/env node
// Guardián de la boticaria. Corre en Termux y hace tres cosas:
//   1. Enciende el bot (bot/index.js, la copia tal cual del bot de la PC) y lo vuelve a levantar si se cae.
//   2. Maneja la vinculación con código de 8 caracteres (en vez del QR).
//   3. Le cuenta a la app el estado real por http://127.0.0.1 (solo este teléfono, con clave).
//
// Uso:  node capa/guardian.mjs [clave]     enciende
//       node capa/guardian.mjs --probar    carga el bot sin conectarse a WhatsApp y termina
import http from 'node:http'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { execFile, spawn } from 'node:child_process'
import { randomBytes, timingSafeEqual } from 'node:crypto'
import { fileURLToPath } from 'node:url'
import { crearConsola } from './consola.mjs'
import { COMANDOS, CATEGORIAS_GIF, FILTROS_CONTENIDO, MODULOS, NIVELES, PERMISOS_ADMIN, TIPOS_BUSQUEDA, TONOS_MICA, cambiarRuta, deFabrica, normalizar, problemas } from '../bot/config.js'
import { createHash } from 'node:crypto'
import * as Paquete from '../bot/paquete.js' // exportar e importar archivos .boticaria

const RAIZ = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const BOT = process.env.BOTICARIA_BOT || path.join(RAIZ, 'bot', 'index.js') // la variable es solo para pruebas
// Todo lo privado (sesión de WhatsApp, clave, registro) va a la carpeta privada de Termux
const DATOS = process.env.BOTICARIA_DATOS || path.join(os.homedir(), '.laboticaria')
const SESION = path.join(DATOS, 'sesion') // el bot usa la carpeta "sesion" de donde se lo arranca
const ARCHIVO_CLAVE = path.join(DATOS, 'clave')
const ARCHIVO_VINCULO = path.join(DATOS, 'vinculado.json')
const ARCHIVO_CONFIG = path.join(DATOS, 'config.json') // lo que se cambia desde el panel
// La clave de la IA de Mica va aparte: nunca vuelve al panel, no está en config.json ni en las copias de seguridad.
// El bot la lee de su carpeta de trabajo (que es DATOS) con el nombre «mica-clave».
const ARCHIVO_CLAVE_MICA = path.join(DATOS, 'mica-clave')
const ARCHIVO_ACTIVIDAD = path.join(DATOS, 'actividad.jsonl') // historial que se ve en el panel
const ARCHIVO_CONOCIDOS = path.join(DATOS, 'conocidos.json') // personas y grupos que usaron el bot
const MEDIOS = path.join(DATOS, 'medios') // imágenes subidas desde el panel
const RECURSOS = path.join(RAIZ, 'bot', 'recursos') // imágenes que vienen con el bot
// Versión del bot que está instalada (la escribe el compilador). La app la compara con la que trae
// adentro: si son distintas, actualiza el bot sola, sin que haya que pegar nada en Termux.
const VERSION = (() => {
  try {
    return fs.readFileSync(path.join(RAIZ, 'VERSION'), 'utf8').trim()
  } catch {
    return 'sin-version'
  }
})()
const PUERTO = Number(process.env.BOTICARIA_PUERTO || 8766)
const CODIGO_DURA_MS = 120_000 // el código sirve 2 minutos
const ESPERA_CODIGO_MS = 45_000 // cuánto se espera a que WhatsApp entregue el código
const CAIDAS_MAXIMAS = 6 // más caídas que estas en 3 minutos: algo anda mal, no se insiste

class Aviso extends Error {
  constructor(http, codigo, mensaje) {
    super(mensaje)
    this.http = http
    this.codigo = codigo
  }
}

const hora = () => new Date().toLocaleTimeString('es-AR', { hour12: false })

fs.mkdirSync(DATOS, { recursive: true, mode: 0o700 })
try {
  fs.chmodSync(DATOS, 0o700)
} catch {}

// Lo que pasa también queda en guardian.log: cuando Termux corre de fondo nadie ve la pantalla, y
// así se puede saber después si el bot se cayó solo o si el teléfono cerró Termux (en ese caso el
// archivo se corta sin decir «Apagando.»). Si pasa de ~200 KB, se guarda la mitad más nueva.
const ARCHIVO_LOG = path.join(DATOS, 'guardian.log')
const MAX_LOG = 200 * 1024
function registrar(texto) {
  const linea = `[${new Date().toISOString().slice(0, 10)} ${hora()}] ${texto}`
  console.log(linea)
  try {
    fs.appendFileSync(ARCHIVO_LOG, linea + '\n', { mode: 0o600 })
    if (fs.statSync(ARCHIVO_LOG).size > MAX_LOG) {
      const todo = fs.readFileSync(ARCHIVO_LOG, 'utf8')
      fs.writeFileSync(ARCHIVO_LOG, todo.slice(todo.indexOf('\n', todo.length / 2) + 1), { mode: 0o600 })
    }
  } catch {}
}

// ---------- estado ----------

let bot = null // el proceso del bot
let estado = 'apagado'
let error = null
let codigo = null
let codigoVence = 0
let numeroAVincular = null
let sesionCerrada = false
let deteniendo = false
let caidas = []
let temporizador = null
let reintento = null
// «Solo panel»: el guardián atiende al panel de control (configuración, imágenes, historial) sin
// encender el bot ni conectarse a WhatsApp. Se sale de este modo al encender o al vincular.
let modoPanel = false
const renglones = [] // lo último que escribió el bot, para diagnosticar

function vinculo() {
  try {
    return JSON.parse(fs.readFileSync(ARCHIVO_VINCULO, 'utf8'))
  } catch {
    return null
  }
}

function borrarSesion() {
  fs.rmSync(SESION, { recursive: true, force: true })
  fs.rmSync(ARCHIVO_VINCULO, { force: true })
}

function cambiar(nuevo, mensajeError = null) {
  if (estado !== nuevo) {
    registrar(`Estado: ${nuevo}${mensajeError ? ` (${mensajeError})` : ''}`)
    const textos = { conectado: 'Conectado a WhatsApp.', reconectando: 'Reconectando con WhatsApp.', sin_vincular: 'WhatsApp sin vincular.', sesion_cerrada: 'WhatsApp cerró la sesión.', error: 'El bot tiene un problema.' }
    if (textos[nuevo] && typeof anotarActividad === 'function') anotarActividad({ tipo: 'conexion', texto: `${textos[nuevo]}${mensajeError ? ` ${mensajeError}` : ''}` })
  }
  estado = nuevo
  error = mensajeError
}

function soltarCodigo() {
  clearTimeout(temporizador)
  codigo = null
  codigoVence = 0
  numeroAVincular = null
}

// ---------- el bot ----------

function anotar(trozo) {
  for (const linea of String(trozo).split('\n')) {
    if (!linea.trim() || /SessionEntry|privKey|[▄█▀]/.test(linea)) continue
    renglones.push(linea.slice(0, 300))
    if (renglones.length > 60) renglones.shift()
  }
}

function encenderBot(numero = null) {
  if (bot) return
  clearTimeout(reintento)
  sesionCerrada = false
  deteniendo = false
  const proceso = spawn(process.execPath, [BOT], {
    cwd: DATOS,
    env: { ...process.env, BOT_NUMERO: numero || '', BOT_CONFIG: ARCHIVO_CONFIG, BOT_MEDIOS: MEDIOS },
    stdio: ['ignore', 'pipe', 'pipe', 'ipc'],
  })
  bot = proceso
  proceso.stdout.on('data', anotar)
  proceso.stderr.on('data', anotar)
  proceso.on('message', (aviso) => {
    if (bot === proceso) atenderAviso(aviso)
  })
  proceso.on('exit', (salida) => {
    if (bot !== proceso) return
    bot = null
    alTerminar(salida)
  })
  proceso.on('error', (e) => {
    anotar(`No se pudo arrancar el bot: ${e.message}`)
  })
}

function detenerBot() {
  clearTimeout(reintento)
  const proceso = bot
  if (!proceso) return
  deteniendo = true
  bot = null
  try {
    proceso.kill('SIGTERM')
  } catch {}
  setTimeout(() => {
    try {
      proceso.kill('SIGKILL')
    } catch {}
  }, 3000).unref()
}

function fallarVinculacion(mensaje) {
  detenerBot()
  soltarCodigo()
  borrarSesion()
  cambiar('sin_vincular', mensaje)
}

function atenderAviso(aviso) {
  switch (aviso?.tipo) {
    case 'actividad':
      anotarActividad(aviso.registro)
      return
    case 'conocido':
      sumarConocido(aviso)
      return
    case 'cambiar_config':
      cambiarDesdeWhatsApp(aviso)
      return
    case 'respuesta':
      responderPedido(aviso)
      return
    case 'conectando':
      if (numeroAVincular) break // se está vinculando: el estado lo lleva el código
      cambiar(estado === 'conectado' || estado === 'reconectando' ? 'reconectando' : 'conectando')
      break
    case 'codigo': {
      const crudo = String(aviso.codigo || '')
      codigo = `${crudo.slice(0, 4)}-${crudo.slice(4)}`
      codigoVence = Date.now() + CODIGO_DURA_MS
      clearTimeout(temporizador)
      temporizador = setTimeout(() => {
        if (estado === 'esperando_codigo') fallarVinculacion('El código venció. Pedí uno nuevo.')
      }, CODIGO_DURA_MS)
      cambiar('esperando_codigo')
      break
    }
    case 'codigo_vencido':
      if (numeroAVincular) fallarVinculacion('El código venció. Pedí uno nuevo.')
      break
    case 'error_codigo':
      fallarVinculacion('WhatsApp no entregó el código. Revisá el número y probá de nuevo.')
      break
    case 'falta_numero':
      // WhatsApp pide vincular pero no hay número: la sesión guardada ya no sirve
      detenerBot()
      borrarSesion()
      cambiar('sin_vincular', vinculo() ? 'Hay que vincular de nuevo.' : null)
      break
    case 'conectado':
      fs.writeFileSync(ARCHIVO_VINCULO, JSON.stringify({ numero: aviso.numero, desde: new Date().toISOString() }), { mode: 0o600 })
      soltarCodigo()
      caidas = []
      cambiar('conectado')
      break
    case 'desconectado':
      if (!numeroAVincular) cambiar('reconectando') // el bot se reconecta solo a los 3 segundos
      break
    case 'sesion_cerrada':
      sesionCerrada = true
      break
  }
}

function alTerminar(salida) {
  if (deteniendo) return
  if (sesionCerrada) {
    soltarCodigo()
    borrarSesion()
    cambiar('sesion_cerrada', 'WhatsApp cerró la sesión de este dispositivo. Hay que vincular de nuevo.')
    return
  }
  if (numeroAVincular) {
    fallarVinculacion('No se pudo completar la vinculación. Probá de nuevo.')
    return
  }
  // Se cayó solo: se lo vuelve a levantar, salvo que se caiga una y otra vez
  const ahora = Date.now()
  caidas = caidas.filter((t) => ahora - t < 180_000)
  caidas.push(ahora)
  registrar(`El bot se cerró (${salida ?? 'sin código'}). Lo último que escribió:\n  ${renglones.slice(-8).join('\n  ') || '(nada)'}`)
  if (caidas.length > CAIDAS_MAXIMAS) {
    cambiar('error', 'El bot se cierra apenas arranca. Apagalo y encendelo; si sigue, hay que revisar la instalación.')
    return
  }
  cambiar('reconectando')
  reintento = setTimeout(() => encenderBot(), 4000)
}

// ---------- lo que puede pedir la app ----------

function resumen() {
  const v = vinculo()
  return {
    bot: true,
    estado,
    numero: v?.numero || null,
    codigo: estado === 'esperando_codigo' ? codigo : null,
    segundos: estado === 'esperando_codigo' ? Math.max(0, Math.round((codigoVence - Date.now()) / 1000)) : 0,
    error,
    version: VERSION,
    soloPanel: modoPanel,
  }
}

/** Arranca el bot (o queda esperando la vinculación). «desdePanel»: venía del modo solo panel. */
function arrancarBot(desdePanel = false) {
  modoPanel = false
  if (desdePanel) execFile('termux-wake-lock', () => {}) // iniciar.sh no lo pidió en modo solo panel
  const v = vinculo()
  if (v) {
    registrar(`WhatsApp vinculado al ${v.numero}: arrancando el bot.`)
    cambiar('conectando')
    encenderBot()
  } else {
    cambiar('sin_vincular')
    registrar('WhatsApp todavía no está vinculado: hacelo desde la app.')
  }
}

async function encenderDesdePanel() {
  if (modoPanel) arrancarBot(true)
  return resumen()
}

async function vincular({ numero }) {
  const limpio = String(numero ?? '').replace(/\D/g, '')
  if (limpio.length < 8 || limpio.length > 15) {
    throw new Aviso(400, 'numero', 'Escribí el número completo con el código de país, solo números. Ejemplo: 5493881234567')
  }
  if (vinculo()) throw new Aviso(409, 'ya_vinculado', 'Ya está vinculado. Para cambiar de número, primero cerrá la sesión.')
  if (modoPanel) {
    modoPanel = false
    execFile('termux-wake-lock', () => {})
  }
  detenerBot()
  soltarCodigo()
  borrarSesion() // restos de un intento anterior
  numeroAVincular = limpio
  cambiar('pidiendo_codigo')
  // darle un momento al proceso anterior para que suelte la carpeta de sesión
  await new Promise((r) => setTimeout(r, 400))
  encenderBot(limpio)
  clearTimeout(temporizador)
  temporizador = setTimeout(() => {
    if (estado === 'pidiendo_codigo') fallarVinculacion('No pude conectarme a WhatsApp. Revisá que el teléfono tenga internet.')
  }, ESPERA_CODIGO_MS)
  return resumen()
}

async function cancelar() {
  if (numeroAVincular) {
    detenerBot()
    soltarCodigo()
    borrarSesion()
    cambiar('sin_vincular')
  }
  return resumen()
}

async function cerrarSesion() {
  soltarCodigo()
  if (bot && estado === 'conectado') {
    // se le pide al bot que avise a WhatsApp, y se espera un poco a que termine
    try {
      bot.send({ tipo: 'cerrar_sesion' })
    } catch {}
    const fin = Date.now() + 8000
    while (bot && Date.now() < fin) await new Promise((r) => setTimeout(r, 200))
  }
  detenerBot()
  borrarSesion()
  cambiar('sin_vincular')
  return resumen()
}

function apagar() {
  registrar('Apagando.')
  detenerBot()
  execFile('termux-wake-unlock', () => {})
  setTimeout(() => process.exit(0), 600)
  return { apagado: true }
}

// ---------- configuración (el panel) ----------
// El guardián es el único que escribe config.json. El bot la recibe por el canal interno cada vez
// que cambia y la aplica sin reiniciarse.

let configuracion = cargarConfig()

function cargarConfig() {
  try {
    if (fs.existsSync(ARCHIVO_CONFIG)) return normalizar(JSON.parse(fs.readFileSync(ARCHIVO_CONFIG, 'utf8')))
  } catch (e) {
    // dañada: se guarda aparte para poder revisarla y se arranca con la de fábrica
    try {
      fs.renameSync(ARCHIVO_CONFIG, `${ARCHIVO_CONFIG}.danada-${Date.now()}`)
    } catch {}
    registrar(`La configuración estaba dañada (${e?.message || e}); se usa la de fábrica.`)
  }
  return normalizar({})
}

function guardarConfig(nueva) {
  configuracion = normalizar(nueva)
  const temporal = `${ARCHIVO_CONFIG}.tmp`
  fs.writeFileSync(temporal, JSON.stringify(configuracion, null, 1), { mode: 0o600 })
  fs.renameSync(temporal, ARCHIVO_CONFIG)
  try {
    bot?.send({ tipo: 'config', config: configuracion })
  } catch {}
  return configuracion
}

/** Qué partes cambiaron, en palabras (para el historial). */
function queCambio(antes, despues) {
  const nombres = { general: 'ajustes generales', usuarios: 'personas', grupos: 'grupos', modulos: 'módulos', comandos: 'comandos del bot', personalizados: 'comandos propios', plantillas: 'efectos', respuestas: 'respuestas automáticas', buscador: 'buscador', registro: 'historial', mica: 'Mica' }
  return Object.keys(nombres).filter((k) => JSON.stringify(antes[k]) !== JSON.stringify(despues[k])).map((k) => nombres[k])
}

async function leerConfig() {
  return {
    config: configuracion,
    catalogo: { modulos: MODULOS, comandos: COMANDOS, permisos: PERMISOS_ADMIN, niveles: NIVELES, tiposBusqueda: TIPOS_BUSQUEDA, categoriasGif: CATEGORIAS_GIF, filtros: FILTROS_CONTENIDO, tonosMica: TONOS_MICA },
  }
}

async function escribirConfig({ config: nueva }) {
  if (!nueva || typeof nueva !== 'object') throw new Aviso(400, 'datos', 'Falta la configuración.')
  if (Number(nueva.revision) !== configuracion.revision) {
    throw Object.assign(new Aviso(409, 'revision', 'Alguien cambió algo desde WhatsApp mientras editabas. Ya cargué lo último: revisalo y guardá de nuevo.'), { extra: { config: configuracion } })
  }
  const lista = problemas(nueva)
  if (lista.length) throw Object.assign(new Aviso(400, 'problemas', lista[0]), { extra: { problemas: lista } })
  const antes = configuracion
  const guardada = guardarConfig({ ...nueva, revision: configuracion.revision + 1 })
  const partes = queCambio(antes, guardada)
  if (partes.length) anotarActividad({ tipo: 'config', texto: `Cambios desde la boticaria: ${partes.join(', ')}.` })
  return { config: guardada }
}

/** Vuelve todo a como viene de fábrica (no toca la vinculación ni la galería de imágenes). */
async function configDeFabrica() {
  const vieja = `${ARCHIVO_CONFIG}.antes-de-reset-${Date.now()}`
  try {
    fs.copyFileSync(ARCHIVO_CONFIG, vieja)
  } catch {}
  const guardada = guardarConfig({ ...deFabrica(), revision: configuracion.revision + 1 })
  anotarActividad({ tipo: 'config', texto: 'Se volvió a la configuración de fábrica desde la boticaria.' })
  return { config: guardada }
}

/** Si hay clave de Mica guardada (nunca se devuelve la clave). */
async function estadoMica() {
  let tieneClave = false
  try {
    tieneClave = fs.readFileSync(ARCHIVO_CLAVE_MICA, 'utf8').trim().length > 0
  } catch {}
  return { tieneClave }
}

/** Guarda la clave de Groq que se pega en el panel. Vacía: la borra. */
async function guardarClaveMica({ clave }) {
  const texto = String(clave ?? '').trim()
  if (!texto) {
    fs.rmSync(ARCHIVO_CLAVE_MICA, { force: true })
    anotarActividad({ tipo: 'config', texto: 'Se borró la clave de Mica desde la boticaria.' })
    return { tieneClave: false }
  }
  if (!/^[A-Za-z0-9_\-.]{20,200}$/.test(texto)) throw new Aviso(400, 'clave_mica', 'Esa clave no parece de Groq: tiene que ser una sola palabra larga, sin espacios (empieza con gsk_).')
  fs.writeFileSync(ARCHIVO_CLAVE_MICA, `${texto}\n`, { mode: 0o600 })
  anotarActividad({ tipo: 'config', texto: 'Se guardó una clave nueva para Mica desde la boticaria.' })
  return { tieneClave: true }
}

/** Cambios pedidos desde WhatsApp con /bot (el bot ya revisó que la persona puede hacerlos). */
function cambiarDesdeWhatsApp({ cambios, quien, texto }) {
  try {
    let nueva = configuracion
    for (const { ruta, valor } of cambios || []) nueva = cambiarRuta(nueva, ruta, valor)
    guardarConfig({ ...nueva, revision: configuracion.revision + 1 })
    anotarActividad({ tipo: 'admin', texto: texto || 'Cambio desde WhatsApp.', nombre: quien || '' })
  } catch (e) {
    registrar(`No se pudo guardar un cambio desde WhatsApp: ${e?.message || e}`)
  }
}

// ---------- historial (actividad) ----------

let actividad = []
try {
  actividad = fs
    .readFileSync(ARCHIVO_ACTIVIDAD, 'utf8')
    .split('\n')
    .filter(Boolean)
    .map((l) => {
      try {
        return JSON.parse(l)
      } catch {
        return null
      }
    })
    .filter(Boolean)
} catch {}

const recortarTexto = (x, n) => (typeof x === 'string' ? x.slice(0, n) : undefined)

function anotarActividad(registro) {
  if (!registro || typeof registro !== 'object') return
  const r = {
    t: Number(registro.t) || Date.now(),
    tipo: ['comando', 'error', 'config', 'admin', 'conexion', 'modulo'].includes(registro.tipo) ? registro.tipo : 'modulo',
    texto: recortarTexto(registro.texto, 500) || '',
  }
  for (const campo of ['quien', 'nombre', 'chat', 'grupo', 'comando', 'modulo']) {
    const v = recortarTexto(registro[campo], 120)
    if (v) r[campo] = v
  }
  if (typeof registro.ok === 'boolean') r.ok = registro.ok
  if (Number.isFinite(registro.ms)) r.ms = Math.round(registro.ms)
  actividad.push(r)
  const maximo = configuracion?.registro?.maximo || 3000
  try {
    if (actividad.length > maximo * 1.2) {
      actividad = actividad.slice(-maximo)
      fs.writeFileSync(ARCHIVO_ACTIVIDAD, actividad.map((x) => JSON.stringify(x)).join('\n') + '\n', { mode: 0o600 })
    } else {
      fs.appendFileSync(ARCHIVO_ACTIVIDAD, JSON.stringify(r) + '\n', { mode: 0o600 })
    }
  } catch {}
}

async function verActividad(_, consulta) {
  const tipo = consulta.get('tipo') || ''
  const buscar = (consulta.get('buscar') || '').toLowerCase()
  const antes = Number(consulta.get('antes')) || Infinity
  const limite = Math.min(500, Math.max(1, Number(consulta.get('limite')) || 100))
  const tipos = tipo ? tipo.split(',') : null
  const filtrados = actividad.filter(
    (r) => (!tipos || tipos.includes(r.tipo)) && (!buscar || [r.texto, r.nombre, r.quien, r.grupo, r.comando].some((v) => v?.toLowerCase().includes(buscar))),
  )
  const registros = []
  for (let i = filtrados.length - 1; i >= 0 && registros.length < limite; i--) {
    if (filtrados[i].t < antes) registros.push(filtrados[i])
  }
  return { registros, total: filtrados.length }
}

async function borrarActividad() {
  actividad = []
  try {
    fs.writeFileSync(ARCHIVO_ACTIVIDAD, '', { mode: 0o600 })
  } catch {}
  anotarActividad({ tipo: 'config', texto: 'Se borró el historial desde la boticaria.' })
  return { ok: true }
}

/** Errores de la última hora y último uso de cada módulo (para los puntitos de colores). */
async function estadoModulos() {
  const hace = Date.now() - 3600_000
  const modulos = {}
  for (const id of Object.keys(MODULOS)) modulos[id] = { errores: 0, ultimoError: null, ultimoUso: null }
  for (const r of actividad) {
    const m = modulos[r.modulo]
    if (!m) continue
    if (r.tipo === 'error') {
      if (r.t >= hace) m.errores++
      m.ultimoError = { t: r.t, texto: r.texto }
    } else if (r.tipo === 'comando' && r.ok) m.ultimoUso = r.t
  }
  return { modulos }
}

// ---------- personas y grupos que usaron el bot ----------

let conocidos = { usuarios: {}, grupos: {} }
try {
  const leidos = JSON.parse(fs.readFileSync(ARCHIVO_CONOCIDOS, 'utf8'))
  if (leidos?.usuarios && leidos?.grupos) conocidos = leidos
} catch {}
let guardarConocidos = null
let pendienteDesde = 0 // cuándo quedó el primer cambio sin guardar
let revisarTope = true // el tope de personas solo se revisa al arrancar o cuando entra alguien nuevo

function escribirConocidos() {
  clearTimeout(guardarConocidos)
  guardarConocidos = null
  pendienteDesde = 0
  try {
    fs.writeFileSync(ARCHIVO_CONOCIDOS, JSON.stringify(conocidos), { mode: 0o600 })
  } catch {}
}

function sumarConocido({ usuario, grupo }) {
  const ahora = Date.now()
  if (usuario && (usuario.numero || usuario.jid)) {
    const clave = String(usuario.numero || usuario.jid).slice(0, 60)
    const antes = conocidos.usuarios[clave] || { usos: 0 }
    if (!conocidos.usuarios[clave]) revisarTope = true
    conocidos.usuarios[clave] = { numero: String(usuario.numero || '').slice(0, 20), jid: String(usuario.jid || '').slice(0, 60), nombre: String(usuario.nombre || antes.nombre || '').slice(0, 60), visto: ahora, usos: antes.usos + 1 }
  }
  if (grupo?.jid) {
    conocidos.grupos[grupo.jid] = { jid: grupo.jid, nombre: String(grupo.nombre || conocidos.grupos[grupo.jid]?.nombre || '').slice(0, 100), visto: ahora }
    // el nombre del grupo también va a la config, para que se vea en el panel aunque no se haya tocado nada
    const g = configuracion.grupos[grupo.jid]
    if (grupo.nombre && g && g.nombre !== grupo.nombre) guardarConfig(cambiarRuta(configuracion, `grupos.${grupo.jid}.nombre`, grupo.nombre))
  }
  // como mucho 2000 personas: se olvidan las que hace más que no usan el bot
  if (revisarTope) {
    revisarTope = false
    const usuarios = Object.entries(conocidos.usuarios)
    if (usuarios.length > 2000) conocidos.usuarios = Object.fromEntries(usuarios.sort((a, b) => b[1].visto - a[1].visto).slice(0, 2000))
  }
  // se guarda 3 s después del último cambio, pero si el primer cambio sin guardar tiene más de 30 s, se guarda ya
  if (!pendienteDesde) pendienteDesde = ahora
  if (ahora - pendienteDesde >= 30000) {
    escribirConocidos()
  } else {
    clearTimeout(guardarConocidos)
    guardarConocidos = setTimeout(escribirConocidos, 3000)
  }
}

async function verConocidos() {
  return {
    usuarios: Object.values(conocidos.usuarios).sort((a, b) => b.visto - a.visto),
    grupos: Object.values(conocidos.grupos).sort((a, b) => b.visto - a.visto),
  }
}

// ---------- galería de imágenes ----------

fs.mkdirSync(MEDIOS, { recursive: true, mode: 0o700 })
const ARCHIVO_INDICE = path.join(MEDIOS, 'medios.json')
const MAX_MEDIO = 5 * 1024 * 1024

function indiceMedios() {
  try {
    return JSON.parse(fs.readFileSync(ARCHIVO_INDICE, 'utf8'))
  } catch {
    return {}
  }
}

/** Tipo de imagen (o video) por sus primeros bytes. */
function tipoDeImagen(b) {
  if (b.length > 8 && b.readUInt32BE(0) === 0x89504e47) return { ext: 'png', mime: 'image/png', tipo: 'imagen' }
  if (b.length > 3 && b[0] === 0xff && b[1] === 0xd8 && b[2] === 0xff) return { ext: 'jpg', mime: 'image/jpeg', tipo: 'imagen' }
  if (b.length > 6 && b.subarray(0, 4).toString('latin1') === 'GIF8') return { ext: 'gif', mime: 'image/gif', tipo: 'gif' }
  if (b.length > 12 && b.subarray(0, 4).toString('latin1') === 'RIFF' && b.subarray(8, 12).toString('latin1') === 'WEBP') return { ext: 'webp', mime: 'image/webp', tipo: 'imagen' }
  // videos cortos, para usar como capa animada en los efectos
  if (b.length > 12 && b.subarray(4, 8).toString('latin1') === 'ftyp') return { ext: 'mp4', mime: 'video/mp4', tipo: 'video' }
  if (b.length > 4 && b.readUInt32BE(0) === 0x1a45dfa3) return { ext: 'webm', mime: 'video/webm', tipo: 'video' }
  return null
}

/** Ancho y alto sin cargar una librería de imágenes (PNG, GIF y JPEG). */
function medidas(b, ext) {
  try {
    if (ext === 'png') return { ancho: b.readUInt32BE(16), alto: b.readUInt32BE(20) }
    if (ext === 'gif') return { ancho: b.readUInt16LE(6), alto: b.readUInt16LE(8) }
    if (ext === 'jpg') {
      for (let i = 2; i < b.length - 9; ) {
        if (b[i] !== 0xff) return {}
        const marca = b[i + 1]
        if (marca >= 0xc0 && marca <= 0xcf && ![0xc4, 0xc8, 0xcc].includes(marca)) return { alto: b.readUInt16BE(i + 5), ancho: b.readUInt16BE(i + 7) }
        i += 2 + b.readUInt16BE(i + 2)
      }
    }
  } catch {}
  return {}
}

function archivoDeMedio(id) {
  const [tipo, nombre] = String(id || '').split(/:(.*)/s)
  if (tipo === 'rec' && /^[A-Za-z0-9_.-]{1,60}$/.test(nombre || '') && !nombre.includes('..')) return path.join(RECURSOS, nombre)
  if (tipo === 'med' && /^[A-Za-z0-9_-]{1,40}$/.test(nombre || '')) {
    const archivo = fs.readdirSync(MEDIOS).find((f) => f.startsWith(`${nombre}.`) && !f.endsWith('.json'))
    if (archivo) return path.join(MEDIOS, archivo)
  }
  return null
}

/** Solo los primeros bytes del archivo: alcanzan para el tipo y las medidas, sin leer un video entero. */
function leerCabeza(archivo, bytes = 65536) {
  const fd = fs.openSync(archivo, 'r')
  try {
    const buf = Buffer.alloc(Math.min(bytes, fs.statSync(archivo).size))
    const leidos = fs.readSync(fd, buf, 0, buf.length, 0)
    return buf.subarray(0, leidos)
  } finally {
    fs.closeSync(fd)
  }
}

/** Tipo, tamaño y medidas de un archivo de la galería (null si no es una imagen ni un video). */
function infoDeArchivo(archivo) {
  const bytes = fs.statSync(archivo).size
  let cabeza = leerCabeza(archivo)
  const t = tipoDeImagen(cabeza)
  if (!t) return null
  let m = medidas(cabeza, t.ext)
  // un JPEG con un EXIF muy grande puede tener el SOF más allá de la cabeza: en ese caso se lee entero
  if (t.ext === 'jpg' && m.ancho === undefined && cabeza.length < bytes) {
    cabeza = fs.readFileSync(archivo)
    m = medidas(cabeza, 'jpg')
  }
  return { t, bytes, m }
}

async function listarMedios() {
  const indice = indiceMedios()
  const medios = []
  try {
    for (const f of fs.readdirSync(RECURSOS)) {
      const info = infoDeArchivo(path.join(RECURSOS, f))
      if (info) medios.push({ id: `rec:${f}`, nombre: f.replace(/\.[^.]+$/, ''), tipo: info.t.tipo, bytes: info.bytes, fecha: null, deFabrica: true, ...info.m })
    }
  } catch {}
  for (const f of fs.readdirSync(MEDIOS)) {
    if (f.endsWith('.json') || f.endsWith('.tmp')) continue
    const id = f.replace(/\.[^.]+$/, '')
    const meta = indice[id] || {}
    const info = infoDeArchivo(path.join(MEDIOS, f))
    if (!info) continue
    medios.push({ id: `med:${id}`, nombre: meta.nombre || id, tipo: info.t.tipo, bytes: info.bytes, fecha: meta.fecha || null, ...info.m })
  }
  return { medios }
}

async function verMedio(_, consulta) {
  const archivo = archivoDeMedio(consulta.get('id'))
  if (!archivo || !fs.existsSync(archivo)) throw new Aviso(404, 'medio', 'Esa imagen ya no está.')
  const b = fs.readFileSync(archivo)
  return { id: consulta.get('id'), mime: tipoDeImagen(b)?.mime || 'application/octet-stream', datos: b.toString('base64') }
}

async function subirMedio({ nombre, datos }) {
  const crudo = Buffer.from(String(datos || '').replace(/^data:[^,]*,/, ''), 'base64')
  if (!crudo.length) throw new Aviso(400, 'datos', 'No llegó la imagen.')
  if (crudo.length > MAX_MEDIO) throw new Aviso(413, 'grande', 'El archivo es muy pesado (máximo 5 MB).')
  const tipo = tipoDeImagen(crudo)
  if (!tipo) throw new Aviso(400, 'formato', 'Eso no es algo que el bot entienda (PNG, JPG, GIF, WEBP o un video MP4/WEBM).')
  const id = `m${Date.now().toString(36)}${randomBytes(3).toString('hex')}`
  fs.writeFileSync(path.join(MEDIOS, `${id}.${tipo.ext}`), crudo, { mode: 0o600 })
  const indice = indiceMedios()
  indice[id] = { nombre: String(nombre || '').replace(/[^\p{L}\p{N} ._-]/gu, '').slice(0, 40) || 'imagen', fecha: new Date().toISOString() }
  fs.writeFileSync(ARCHIVO_INDICE, JSON.stringify(indice), { mode: 0o600 })
  return { medio: { id: `med:${id}`, nombre: indice[id].nombre, tipo: tipo.tipo, bytes: crudo.length, fecha: indice[id].fecha, ...medidas(crudo, tipo.ext) } }
}

/** Dónde se usa una imagen (para no borrar una que algún comando necesita). */
function usosDeMedio(id) {
  const usos = []
  for (const p of configuracion.personalizados) {
    if (p.respuesta.medio === id || p.efecto.fija === id) usos.push(`el comando /${p.nombre}`)
  }
  for (const r of configuracion.respuestas) if (r.medio === id || (r.medios || []).includes(id)) usos.push(`la respuesta «${r.nombre}»`)
  if (configuracion.presentacion?.medio === id) usos.push('la presentación de /ayuda (Ajustes)')
  for (const pl of configuracion.plantillas) {
    if (pl.versiones.some((v) => v.capas.some((c) => c.medio === id))) usos.push(`el efecto «${pl.nombre}»`)
  }
  return [...new Set(usos)]
}

async function borrarMedio({ id }) {
  if (!String(id || '').startsWith('med:')) throw new Aviso(400, 'medio', 'Las imágenes que vienen con el bot no se pueden borrar.')
  const usos = usosDeMedio(id)
  if (usos.length) throw new Aviso(409, 'en_uso', `No se puede borrar: la usa ${usos.join(', ')}. Sacala de ahí primero.`)
  const archivo = archivoDeMedio(id)
  if (archivo) fs.rmSync(archivo, { force: true })
  const indice = indiceMedios()
  delete indice[id.slice(4)]
  fs.writeFileSync(ARCHIVO_INDICE, JSON.stringify(indice), { mode: 0o600 })
  return { ok: true }
}

// ---------- exportar e importar (archivos .boticaria) ----------
// Las cuentas están en bot/paquete.js; acá se leen y se guardan las imágenes. Importar va en dos
// pasos: «revisar» recibe el archivo entero (lo manda la app directo, sin pasar por la página) y
// contesta un resumen; «importar» lo aplica con lo que la persona eligió en cada choque.

const pedidoDeExportar = (c) => ({ todo: c?.todo === true, seleccion: c?.seleccion && typeof c.seleccion === 'object' ? c.seleccion : {} })

function tamanoDeMedio(ref) {
  try {
    const a = archivoDeMedio(ref)
    return a && fs.existsSync(a) ? fs.statSync(a).size : null
  } catch {
    return null
  }
}

function medioParaExportar(ref) {
  try {
    const a = archivoDeMedio(ref)
    if (!a || !fs.existsSync(a)) return null
    const b = fs.readFileSync(a)
    const t = tipoDeImagen(b)
    if (!t) return null
    const nombre = ref.startsWith('med:') ? indiceMedios()[ref.slice(4)]?.nombre : path.basename(a).replace(/\.[^.]+$/, '')
    return { mime: t.mime, nombre: nombre || '', base64: b.toString('base64') }
  } catch {
    return null
  }
}

async function resumirExportacion(cuerpo) {
  const resumen = Paquete.resumenExportacion(configuracion, pedidoDeExportar(cuerpo), tamanoDeMedio)
  return { resumen, nombre: Paquete.nombreDeArchivo(resumen) }
}

async function exportarPaquete(cuerpo) {
  const pedido = pedidoDeExportar(cuerpo)
  if (Paquete.resumenExportacion(configuracion, pedido, tamanoDeMedio).demasiado) throw new Aviso(413, 'grande', 'Es demasiado para un solo archivo (más de 32 MB). Exportá menos cosas juntas.')
  const tema = cuerpo?.tema && typeof cuerpo.tema === 'object' ? cuerpo.tema : null
  return Paquete.armarPaquete(configuracion, pedido, { leerMedio: medioParaExportar, app: VERSION, tema }).paquete
}

let importacion = null // { ficha, leido, vence }: el archivo elegido, mientras la persona decide

async function revisarImportacion(cuerpo) {
  let leido
  try {
    leido = Paquete.leerPaquete(cuerpo)
  } catch (e) {
    if (e instanceof Paquete.ErrorPaquete) throw new Aviso(400, 'archivo', e.message)
    throw e
  }
  importacion = { ficha: randomBytes(8).toString('hex'), leido, vence: Date.now() + 30 * 60_000 }
  // las imágenes que ya están en la galería cuentan como iguales (para no preguntar por lo repetido)
  const huellas = huellasDeMedios()
  const equivalentes = new Map()
  for (const [ref, m] of Object.entries(leido.medios)) {
    const h = createHash('sha256').update(Buffer.from(m.base64, 'base64')).digest('hex')
    if (huellas.has(h)) equivalentes.set(ref, huellas.get(h))
  }
  return { ficha: importacion.ficha, resumen: Paquete.resumenImportacion(configuracion, leido, (ref) => equivalentes.get(ref)), tema: leido.tema }
}

/** Huella de cada imagen de la galería: si el archivo trae una que ya está, se usa esa. */
function huellasDeMedios() {
  const huellas = new Map()
  for (const f of fs.readdirSync(MEDIOS)) {
    if (f.endsWith('.json') || f.endsWith('.tmp')) continue
    try {
      huellas.set(createHash('sha256').update(fs.readFileSync(path.join(MEDIOS, f))).digest('hex'), `med:${f.replace(/\.[^.]+$/, '')}`)
    } catch {}
  }
  return huellas
}

async function aplicarImportacion({ ficha, modo, decisiones, personas }) {
  if (!importacion || importacion.ficha !== ficha || Date.now() > importacion.vence) throw new Aviso(410, 'vencido', 'Se perdió el archivo elegido. Elegilo de nuevo.')
  const reemplazar = modo === 'reemplazar'
  const huellas = huellasDeMedios()
  const nuevas = new Map() // ref nueva -> { id, ext, datos, nombre }: se guardan solo si todo sale bien
  const medio = (ref, info) => {
    const propio = ref.startsWith('rec:') ? archivoDeMedio(ref) : null
    if (propio && fs.existsSync(propio)) return ref
    if (!info) return ''
    const datos = Buffer.from(info.base64, 'base64')
    const huella = createHash('sha256').update(datos).digest('hex')
    if (huellas.has(huella)) return huellas.get(huella)
    const id = `m${Date.now().toString(36)}${randomBytes(3).toString('hex')}`
    huellas.set(huella, `med:${id}`)
    nuevas.set(`med:${id}`, { id, ext: info.ext, datos, nombre: info.nombre })
    return `med:${id}`
  }
  let r
  try {
    r = Paquete.importar(configuracion, importacion.leido, { modo: reemplazar ? 'reemplazar' : 'sumar', decisiones: decisiones && typeof decisiones === 'object' ? decisiones : {}, personas: personas === true }, medio)
  } catch (e) {
    if (e instanceof Paquete.ErrorPaquete) throw Object.assign(new Aviso(400, 'problemas', e.message), { extra: { problemas: e.problemas || [e.message] } })
    throw e
  }
  const usadas = new Set(Paquete.mediosDe(r.config))
  const indice = indiceMedios()
  let guardadas = 0
  for (const [ref, m] of nuevas) {
    if (!usadas.has(ref)) continue
    fs.writeFileSync(path.join(MEDIOS, `${m.id}.${m.ext}`), m.datos, { mode: 0o600 })
    indice[m.id] = { nombre: m.nombre || 'importada', fecha: new Date().toISOString() }
    guardadas++
  }
  if (guardadas) fs.writeFileSync(ARCHIVO_INDICE, JSON.stringify(indice), { mode: 0o600 })
  if (reemplazar) {
    try {
      fs.copyFileSync(ARCHIVO_CONFIG, `${ARCHIVO_CONFIG}.antes-de-importar-${Date.now()}`)
    } catch {}
  }
  const guardada = guardarConfig({ ...r.config, revision: configuracion.revision + 1 })
  importacion = null
  const i = r.informe
  const nombres = [...i.agregados, ...i.reemplazados, ...i.renombrados.map((x) => x.a)]
  anotarActividad({ tipo: 'config', texto: reemplazar ? 'Se importó una configuración completa desde un archivo.' : `Se importó desde un archivo: ${nombres.join(', ') || 'nada nuevo'}.` })
  return { config: guardada, informe: { ...i, medios: guardadas } }
}

// ---------- pedidos al bot ----------
// La vista previa de un efecto, la prueba del buscador y la lista de grupos las hace el bot, que
// ya tiene cargadas esas herramientas (así el guardián gasta poca memoria).

const pedidosAlBot = new Map()
let numeroDePedido = 0

function preguntarAlBot(pedido, datos, ms = 45000) {
  if (!bot || !bot.connected) return Promise.reject(new Aviso(503, 'bot_apagado', 'El bot tiene que estar conectado a WhatsApp para esto.'))
  const id = `p${++numeroDePedido}`
  return new Promise((resolver, rechazar) => {
    const reloj = setTimeout(() => {
      pedidosAlBot.delete(id)
      rechazar(new Aviso(504, 'tarde', 'El bot tardó demasiado en contestar. Probá de nuevo.'))
    }, ms)
    pedidosAlBot.set(id, { resolver, rechazar, reloj })
    try {
      bot.send({ tipo: 'pedido', id, pedido, datos })
    } catch {
      clearTimeout(reloj)
      pedidosAlBot.delete(id)
      rechazar(new Aviso(503, 'bot_apagado', 'El bot tiene que estar conectado a WhatsApp para esto.'))
    }
  })
}

function responderPedido({ id, datos, error: problema }) {
  const p = pedidosAlBot.get(id)
  if (!p) return
  clearTimeout(p.reloj)
  pedidosAlBot.delete(id)
  if (problema) p.rechazar(new Aviso(400, 'bot', problema))
  else p.resolver(datos)
}

// ---------- servidor local ----------

function leerClave() {
  try {
    return fs.readFileSync(ARCHIVO_CLAVE, 'utf8').trim()
  } catch {
    return ''
  }
}

function claveCorrecta(recibida) {
  const real = leerClave()
  if (!real || typeof recibida !== 'string') return false
  const a = Buffer.from(recibida)
  const b = Buffer.from(real)
  return a.length === b.length && timingSafeEqual(a, b)
}

function leerCuerpo(pedido, maximo = 65536) {
  return new Promise((resolver, rechazar) => {
    const partes = []
    let total = 0
    pedido.on('data', (p) => {
      total += p.length
      if (total > maximo) {
        rechazar(new Aviso(413, 'grande', 'Pedido demasiado grande.'))
        pedido.destroy()
        return
      }
      partes.push(p)
    })
    pedido.on('end', () => {
      if (!partes.length) return resolver({})
      try {
        resolver(JSON.parse(Buffer.concat(partes).toString('utf8')))
      } catch {
        rechazar(new Aviso(400, 'datos', 'El pedido no se entiende.'))
      }
    })
    pedido.on('error', rechazar)
  })
}

// Consola de Termux (sección «Avanzado» del panel, consola tipo chat): consola.mjs.
// Cada comando suelto queda en el historial, para saber qué se corrió.
const consola = crearConsola({ Aviso, inicio: RAIZ, anotar: (texto) => anotarActividad({ tipo: 'admin', comando: 'consola', nombre: 'Consola', texto }) })

const RUTAS = {
  ...consola.rutas,
  'GET /estado': async () => resumen(),
  'GET /registro': async () => ({ renglones }),
  'POST /vincular': vincular,
  'POST /cancelar': cancelar,
  'POST /cerrar-sesion': cerrarSesion,
  'POST /apagar': async () => apagar(),
  'POST /encender': encenderDesdePanel,
  // panel de control
  'GET /config': leerConfig,
  'PUT /config': escribirConfig,
  'POST /config/fabrica': configDeFabrica,
  'GET /mica': estadoMica,
  'POST /mica/clave': guardarClaveMica,
  'GET /medios': listarMedios,
  'GET /medio': verMedio,
  'POST /medios': subirMedio,
  'POST /medios/borrar': borrarMedio,
  'GET /actividad': verActividad,
  'POST /actividad/borrar': borrarActividad,
  'GET /modulos-estado': estadoModulos,
  'GET /conocidos': verConocidos,
  'GET /grupos-whatsapp': async () => preguntarAlBot('grupos', {}, 30000),
  'POST /vista-previa': async (cuerpo) => preguntarAlBot('vista_previa', { version: cuerpo.version, foto: cuerpo.foto }, 60000),
  'POST /probar-busqueda': async (cuerpo) => preguntarAlBot('probar_busqueda', { texto: cuerpo.texto, tipo: cuerpo.tipo }, 45000),
  // archivos .boticaria
  'POST /exportar/resumen': resumirExportacion,
  'POST /exportar': exportarPaquete,
  'POST /importar/revisar': revisarImportacion,
  'POST /importar': aplicarImportacion,
}
// los pedidos que pueden traer imágenes aceptan más datos
const GRANDES = new Set(['POST /medios', 'POST /vista-previa', 'PUT /config'])

const servidor = http.createServer(async (pedido, respuesta) => {
  const responder = (http, cuerpo) => {
    const texto = JSON.stringify(cuerpo)
    respuesta.writeHead(http, { 'Content-Type': 'application/json; charset=utf-8', 'Content-Length': Buffer.byteLength(texto) })
    respuesta.end(texto)
  }
  try {
    if (!['127.0.0.1', '::ffff:127.0.0.1', '::1'].includes(pedido.socket.remoteAddress)) {
      throw new Aviso(403, 'afuera', 'Solo se acepta desde este teléfono.')
    }
    if (pedido.headers.origin) throw new Aviso(403, 'afuera', 'Pedido no permitido.')
    if (!claveCorrecta(pedido.headers['x-clave'])) throw new Aviso(401, 'clave', 'Clave incorrecta.')
    const direccion = new URL(String(pedido.url), 'http://127.0.0.1')
    const clave = `${pedido.method} ${direccion.pathname}`
    const ruta = RUTAS[clave]
    if (!ruta) throw new Aviso(404, 'ruta', 'Eso no existe.')
    // el archivo .boticaria entero viene en el cuerpo: hasta 32 MB (más un poco de margen)
    const maximo = clave === 'POST /importar/revisar' ? Paquete.MAX_BYTES + 1024 * 1024 : GRANDES.has(clave) ? 8 * 1024 * 1024 : 65536
    const cuerpo = pedido.method === 'POST' || pedido.method === 'PUT' ? await leerCuerpo(pedido, maximo) : {}
    responder(200, await ruta(cuerpo, direccion.searchParams))
  } catch (e) {
    if (e instanceof Aviso) return responder(e.http, { error: e.codigo, mensaje: e.message, ...(e.extra || {}) })
    registrar(`Error: ${e?.stack || e}`)
    responder(500, { error: 'interno', mensaje: 'El guardián tuvo un problema. Mirá Termux para ver el detalle.' })
  }
})

// ---------- arranque ----------

// node guardian.mjs [clave] [--solo-panel]   (el orden no importa)
const argumentos = process.argv.slice(2)
const argumento = argumentos.find((a) => a === '--probar' || !a.startsWith('-'))
const soloPanel = argumentos.includes('--solo-panel')
if (argumento === '--probar') {
  // Carga el bot entero (con sus librerías y la capa de Android) sin conectarse a WhatsApp
  // Se espera a que termine de preparar el procesador de imágenes antes de salir: si se corta en
  // el medio, la versión WebAssembly tira un error falso ("unwind").
  const prueba = spawn(process.execPath, ['-e', `let bien = false; import(${JSON.stringify(new URL('../bot/index.js', import.meta.url).href)}).then(async (m) => { await m.imagenesListas; bien = true; console.log('El bot cargó bien (Node ' + process.version + '). No se conectó a nada.'); process.exit(0) }).catch((e) => { if (bien) process.exit(0); console.error('El bot NO cargó: ' + (e?.stack || e)); process.exit(1) })`], {
    cwd: DATOS,
    env: { ...process.env, BOT_SIN_CONEXION: '1' },
    stdio: 'inherit',
  })
  prueba.on('exit', (salida) => process.exit(salida ?? 1))
} else {
  if (argumento && !argumento.startsWith('-')) {
    if (!/^[A-Za-z0-9]{16,64}$/.test(argumento)) {
      console.error('La clave tiene que tener entre 16 y 64 letras o números.')
      process.exit(1)
    }
    fs.writeFileSync(ARCHIVO_CLAVE, argumento + '\n', { mode: 0o600 })
  }
  if (!leerClave()) {
    console.error('Falta la clave. Encendé el bot desde la app la boticaria.')
    process.exit(1)
  }
  servidor.on('error', (e) => {
    if (e.code === 'EADDRINUSE') {
      console.log('El bot ya estaba encendido. No hace falta hacer nada más.')
      process.exit(0)
    }
    console.error(`No se pudo encender: ${e.message}`)
    process.exit(1)
  })
  servidor.listen(PUERTO, '127.0.0.1', () => {
    registrar(`Guardián encendido (solo para este teléfono, puerto ${PUERTO}).`)
    if (soloPanel) {
      modoPanel = true
      cambiar('apagado')
      registrar('Modo solo panel: el panel de control funciona y el bot queda apagado.')
    } else {
      arrancarBot()
    }
    console.log('Podés volver a la app. Dejá Termux abierto en segundo plano.')
  })
  const salir = () => {
    detenerBot()
    process.exit(0)
  }
  process.on('SIGTERM', salir)
  process.on('SIGINT', salir)
  process.on('uncaughtException', (e) => registrar(`Error inesperado: ${e?.message || e}`))
  process.on('unhandledRejection', (e) => registrar(`Error inesperado: ${e?.message || e}`))
}
