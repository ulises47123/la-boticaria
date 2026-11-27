// La configuración viva del bot y la charla con el guardián.
//
// - Al arrancar lee la configuración del archivo (BOT_CONFIG, que pasa el guardián).
// - Cuando se cambia algo en el panel, el guardián manda la configuración nueva por el canal
//   interno (IPC) y se aplica al toque, sin reiniciar el bot.
// - Lo que pasa (comandos, errores, cambios desde WhatsApp) se le cuenta al guardián, que lo guarda
//   en el historial que se ve en el panel.
// - El guardián también le pide cosas al bot (vista previa de un efecto, probar el buscador,
//   la lista de grupos), porque el bot ya tiene cargadas esas herramientas.
// Si el bot corre suelto (sin guardián), la config se lee y guarda directo en el archivo.
import { existsSync, readFileSync, renameSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { cambiarRuta, normalizar } from './config.js'

const ARCHIVO = path.resolve(process.env.BOT_CONFIG || 'config.json')
const conGuardian = () => typeof process.send === 'function' && process.connected

let actual = leer()
const avisosDeCambio = new Set()

function leer() {
  try {
    if (existsSync(ARCHIVO)) return normalizar(JSON.parse(readFileSync(ARCHIVO, 'utf8')))
  } catch {
    // dañado: se arranca con lo de fábrica (el guardián guarda una copia del dañado)
  }
  return normalizar({})
}

/** La configuración en uso (siempre completa y válida). */
export const config = () => actual

/** Para que otras partes se enteren cuando cambia. */
export function alCambiar(funcion) {
  avisosDeCambio.add(funcion)
}

function aplicar(nueva) {
  actual = normalizar(nueva)
  for (const f of avisosDeCambio) {
    try {
      f(actual)
    } catch {}
  }
}

/** Le manda algo al guardián (si hay). */
export function avisar(mensaje) {
  if (!conGuardian()) return false
  try {
    process.send(mensaje)
    return true
  } catch {
    return false
  }
}

/** Anota algo en el historial del panel. tipo: comando | error | admin | conexion | modulo. */
export function anotar(tipo, datos = {}) {
  avisar({ tipo: 'actividad', registro: { t: Date.now(), tipo, ...datos } })
}

/** Cuenta que vio a una persona o un grupo (para elegirlos en el panel sin escribir números). */
export function conocer(datos) {
  avisar({ tipo: 'conocido', ...datos })
}

/**
 * Cambios pedidos desde WhatsApp (/bot ...): [{ ruta, valor }]. Los aplica el guardián, que es el
 * único que guarda el archivo, y después manda la config nueva a todos.
 */
export function cambiar(cambios, { quien = '', texto = '' } = {}) {
  let nueva = actual
  for (const { ruta, valor } of cambios) nueva = cambiarRuta(nueva, ruta, valor)
  nueva = normalizar({ ...nueva, revision: actual.revision + 1 })
  aplicar(nueva) // se aplica enseguida, para que el comando siguiente ya lo vea
  if (!avisar({ tipo: 'cambiar_config', cambios, quien, texto })) {
    try {
      writeFileSync(`${ARCHIVO}.tmp`, JSON.stringify(nueva, null, 1))
      renameSync(`${ARCHIVO}.tmp`, ARCHIVO)
    } catch {}
  }
}

// ---------- pedidos del guardián ----------

const atendedores = new Map() // tipo de pedido -> async (datos) => respuesta

/** Registra quién atiende un pedido del guardián (ej. 'vista_previa'). */
export function atender(tipo, funcion) {
  atendedores.set(tipo, funcion)
}

process.on('message', async (mensaje) => {
  if (mensaje?.tipo === 'config' && mensaje.config) {
    aplicar(mensaje.config)
    return
  }
  if (mensaje?.tipo === 'pedido' && mensaje.id) {
    const funcion = atendedores.get(mensaje.pedido)
    try {
      if (!funcion) throw new Error('El bot no sabe hacer eso.')
      avisar({ tipo: 'respuesta', id: mensaje.id, datos: await funcion(mensaje.datos || {}) })
    } catch (error) {
      avisar({ tipo: 'respuesta', id: mensaje.id, error: String(error?.message || error) })
    }
  }
})
