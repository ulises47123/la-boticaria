// Consola de Termux para la sección «Avanzado» del panel (consola tipo chat).
// La usa el guardián (guardian.mjs): las rutas quedan detrás de su control de «solo este teléfono
// + clave». Los comandos corren de verdad, en el Termux del teléfono (pkg, node, ls…).
//
//   POST /consola/ejecutar {comando, cwd?, segundos?} -> {salida, codigo, cwd, cortado, casa, ms, tiempoAgotado?, cancelado?}
//        Un comando suelto con `bash -lc`. Salida (stdout+stderr juntas) con tope de 200 KB
//        (cortado:true si se pasó). `cwd` vuelve con la carpeta donde quedó (así `cd algo` sigue
//        en el próximo mensaje). segundos: tiempo máximo (120 por defecto, hasta 600); si se pasa, codigo 124.
//   POST /consola/cancelar {} -> {cancelados}        mata el comando que esté corriendo (codigo 130)
//
// (La terminal completa es la de Termux, que viene en la misma app: no pasa por acá.)
import { spawn } from 'node:child_process'
import fs from 'node:fs'
import os from 'node:os'
import { randomBytes } from 'node:crypto'

const TOPE_SALIDA = 200 * 1024 // lo que se devuelve de un comando suelto
const COLA_SALIDA = 8 * 1024 // lo último que se guarda aparte para encontrar la marca del final
const SEGUNDOS_DEFECTO = 120
const SEGUNDOS_MAXIMO = 600
const POSIX = process.platform !== 'win32'

/** Para meter un texto en un comando de bash, sin que se interprete nada. */
const comillas = (s) => `'${String(s).replace(/'/g, `'\\''`)}'`

const entero = (x, min, max, defecto) => {
  const n = Math.round(Number(x))
  return Number.isFinite(n) ? Math.min(max, Math.max(min, n)) : defecto
}

/** Mata un proceso y todo lo que haya abierto (se los arranca en su propio grupo). */
function matar(hijo, senal = 'SIGTERM') {
  if (!hijo || hijo.exitCode !== null || hijo.signalCode !== null) return
  try {
    if (POSIX) process.kill(-hijo.pid, senal)
    else hijo.kill(senal)
  } catch {
    try {
      hijo.kill(senal)
    } catch {}
  }
}

function matarDelTodo(hijo) {
  matar(hijo, 'SIGTERM')
  setTimeout(() => matar(hijo, 'SIGKILL'), 2000).unref()
}

/**
 * Arma la consola. `Aviso`: la clase de errores del guardián (http, codigo, mensaje).
 * `inicio`: carpeta donde arrancan los comandos sueltos. `anotar(texto)`: deja algo en el historial.
 */
export function crearConsola({ Aviso, inicio = os.homedir(), anotar = () => {} }) {
  const casa = os.homedir()
  const entorno = () => ({ ...process.env, TERM: 'xterm-256color' })

  // ---------- comandos sueltos ----------

  const corriendo = new Set()

  async function ejecutar(cuerpo) {
    const comando = typeof cuerpo?.comando === 'string' ? cuerpo.comando : ''
    if (!comando.trim()) throw new Aviso(400, 'comando', 'Escribí un comando.')
    if (comando.length > 16000) throw new Aviso(400, 'comando', 'El comando es demasiado largo.')
    const cwd = typeof cuerpo.cwd === 'string' && cuerpo.cwd.trim() ? cuerpo.cwd.trim() : inicio
    const segundos = entero(cuerpo.segundos, 1, SEGUNDOS_MAXIMO, SEGUNDOS_DEFECTO)
    anotar(`Consola: ${comando.replace(/\s+/g, ' ').trim()}`)

    // Al final (aunque el comando haga `exit`) se escribe una marca con el código y la carpeta.
    const marca = `\u001e__boticaria_fin_${randomBytes(6).toString('hex')}__`
    const guion = [
      'exec 2>&1',
      `cd -- ${comillas(cwd)} 2>/dev/null || cd -- ${comillas(inicio)} 2>/dev/null || cd`,
      `trap '__c=$?; printf "\\n%s%s:%s\\n" "${marca}" "$__c" "$PWD"' EXIT`, // la marca no tiene comillas ni $
      comando,
      '',
    ].join('\n')

    return new Promise((resolver) => {
      const empezo = Date.now()
      const cabeza = [] // los primeros TOPE_SALIDA bytes
      let enCabeza = 0
      let cola = Buffer.alloc(0) // lo último (para la marca)
      let total = 0
      let motivo = null // 'tiempo' | 'cancelado'
      let hijo
      try {
        hijo = spawn('bash', ['-lc', guion], { cwd: fs.existsSync(inicio) ? inicio : casa, env: entorno(), stdio: ['ignore', 'pipe', 'pipe'], detached: POSIX, windowsHide: true })
      } catch (e) {
        resolver({ salida: `No se pudo correr bash: ${e.message}\n`, codigo: 127, cwd, cortado: false, casa, ms: 0 })
        return
      }
      const registro = { hijo, cancelar: () => { motivo = motivo || 'cancelado'; matarDelTodo(hijo) } }
      corriendo.add(registro)
      const recibir = (trozo) => {
        total += trozo.length
        if (enCabeza < TOPE_SALIDA) {
          const parte = trozo.subarray(0, TOPE_SALIDA - enCabeza)
          cabeza.push(parte)
          enCabeza += parte.length
        }
        cola = Buffer.concat([cola, trozo])
        if (cola.length > COLA_SALIDA) cola = cola.subarray(cola.length - COLA_SALIDA)
      }
      hijo.stdout.on('data', recibir)
      hijo.stderr.on('data', recibir)
      const reloj = setTimeout(() => {
        motivo = 'tiempo'
        matarDelTodo(hijo)
      }, segundos * 1000)
      let terminado = false
      const terminar = (codigoSalida, senal, error) => {
        if (terminado) return
        terminado = true
        clearTimeout(reloj)
        corriendo.delete(registro)
        const marcaB = Buffer.from(marca)
        let codigo = codigoSalida ?? (senal ? 128 + (os.constants.signals[senal] || 1) : 1)
        let cwdFinal = cwd
        let cortado = total > TOPE_SALIDA
        let crudo
        // la marca está en la cola: de ahí salen el código y la carpeta, y se la saca de la salida
        const enCola = cola.lastIndexOf(marcaB)
        if (enCola >= 0) {
          const fin = cola.indexOf(0x0a, enCola)
          const info = cola.subarray(enCola + marcaB.length, fin < 0 ? cola.length : fin).toString('utf8')
          const dos = info.indexOf(':')
          if (dos > 0) {
            const n = Number(info.slice(0, dos))
            if (Number.isFinite(n)) codigo = n
            if (info.slice(dos + 1)) cwdFinal = info.slice(dos + 1)
          }
          const posMarca = total - cola.length + enCola // dónde empieza la marca en toda la salida
          let hasta = Math.min(posMarca, enCabeza)
          crudo = Buffer.concat(cabeza).subarray(0, hasta)
          // el printf pone un «\n» antes de la marca: no es de la salida
          if (hasta === posMarca && crudo.length && crudo[crudo.length - 1] === 0x0a) crudo = crudo.subarray(0, crudo.length - 1)
          cortado = posMarca > TOPE_SALIDA
        } else {
          crudo = Buffer.concat(cabeza)
        }
        let salida = crudo.toString('utf8')
        if (error) salida += `${salida && !salida.endsWith('\n') ? '\n' : ''}No se pudo correr bash: ${error.message}\n`
        if (motivo === 'tiempo') codigo = 124
        if (motivo === 'cancelado') codigo = 130
        const respuesta = { salida, codigo, cwd: cwdFinal, cortado, casa, ms: Date.now() - empezo }
        if (motivo === 'tiempo') respuesta.tiempoAgotado = true
        if (motivo === 'cancelado') respuesta.cancelado = true
        resolver(respuesta)
      }
      hijo.on('error', (e) => terminar(127, null, e))
      hijo.on('close', (c, s) => terminar(c, s))
      // si dejó algo corriendo de fondo (`algo &`), la salida no se cierra nunca: no se lo espera
      hijo.on('exit', (c, s) => setTimeout(() => {
        if (terminado) return
        terminar(c, s)
        hijo.stdout.destroy()
        hijo.stderr.destroy()
      }, 700))
    })
  }

  async function cancelar() {
    const cuantos = corriendo.size
    for (const r of corriendo) r.cancelar()
    return { cancelados: cuantos }
  }

  /** Al apagar el guardián no queda nada corriendo. */
  function cerrarTodo() {
    for (const r of corriendo) matar(r.hijo, 'SIGKILL')
  }
  process.on('exit', cerrarTodo)

  return {
    cerrarTodo,
    rutas: {
      'POST /consola/ejecutar': ejecutar,
      'POST /consola/cancelar': cancelar,
    },
  }
}
