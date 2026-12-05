// Economía del bot: monedas de juego por grupo. Solo funciona en grupos.
// Cada grupo tiene sus propias cuentas; todo se guarda en economia.json, al lado del bot.
import { existsSync, readFileSync, renameSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { cita, codigo, cursiva, negrita } from './formato.js'

const ARCHIVO = path.join(path.dirname(fileURLToPath(import.meta.url)), 'economia.json')
const MINUTO = 60 * 1000
const HORA = 60 * MINUTO

export const REGLAS = {
  diario: { espera: 24 * HORA, premio: 500 },
  trabajar: { espera: 30 * MINUTO, min: 60, max: 220 },
  crimen: { espera: HORA, acierto: 0.55, min: 200, max: 600, multaMin: 100, multaMax: 300 },
  robar: { espera: 2 * HORA, acierto: 0.4, parteMin: 0.1, parteMax: 0.3, multaMin: 80, multaMax: 250 },
  porPagina: 10,
}

// Colores de la ruleta europea (0 a 36). El 0 es verde.
const ROJOS = new Set([1, 3, 5, 7, 9, 12, 14, 16, 18, 19, 21, 23, 25, 27, 30, 32, 34, 36])
export const colorDe = (n) => (n === 0 ? 'verde' : ROJOS.has(n) ? 'rojo' : 'negro')

const TRABAJOS = [
  'Repartiste pizzas toda la tarde', 'Arreglaste la compu de un vecino', 'Vendiste empanadas en la plaza',
  'Paseaste seis perros a la vez', 'Hiciste de DJ en un cumpleaños', 'Lavaste autos en la esquina',
  'Diste clases particulares', 'Cuidaste el kiosco de tu tío',
]
const CRIMENES_BIEN = [
  'Vendiste entradas truchas para un recital', 'Te colaste en un casamiento y te llevaste los regalos',
  'Hackeaste la máquina de gaseosas', 'Revendiste figuritas repetidas a precio de oro',
]
const CRIMENES_MAL = [
  'Te agarró la policía saliendo por la ventana', 'El perro del dueño te corrió tres cuadras',
  'Te reconocieron por las cámaras', 'Tu cómplice te delató',
]

// Nombres con los que se puede escribir cada comando (sin la barra).
const NOMBRES = {
  saldo: ['saldo', 'balance', 'bal', 'coins', 'monedas'],
  diario: ['diario', 'daily'],
  trabajar: ['trabajar', 'work', 'chambear'],
  crimen: ['crimen', 'crime'],
  caraocruz: ['caraocruz', 'coinflip', 'flip', 'cf'],
  ruleta: ['ruleta', 'roulette', 'rt'],
  depositar: ['depositar', 'deposit', 'dep', 'd'],
  retirar: ['retirar', 'withdraw', 'with'],
  pagar: ['pagar', 'pay', 'dar', 'givecoins'],
  robar: ['robar', 'rob', 'steal'],
  top: ['top', 'baltop', 'ranking', 'eboard'],
  info: ['economia', 'economía', 'einfo', 'economyinfo'],
}
const COMANDO_DE = new Map(Object.entries(NOMBRES).flatMap(([cmd, nombres]) => nombres.map((n) => [n, cmd])))

/** Sección del menú de ayuda. Va con el mismo formato que el resto de la ayuda. */
export const AYUDA_ECONOMIA = [
  [['/saldo', '/bal', '/coins'], '<@mención>', 'Ver cuántas monedas tenés, o las de otra persona.'],
  [['/diario', '/daily'], '', 'Reclamar tu recompensa de cada día.'],
  [['/trabajar', '/work'], '', 'Ganar monedas trabajando.'],
  [['/crimen', '/crime'], '', 'Ganar monedas cometiendo un crimen. Si te agarran, pagás multa.'],
  [['/caraocruz', '/cf', '/flip'], '[cantidad] <cara/cruz>', 'Apostar monedas a cara o cruz.'],
  [['/ruleta', '/rt'], '[rojo/negro/verde o número] [cantidad]', 'Apostar en la ruleta. Rojo y negro pagan el doble; verde o un número, 36 veces.'],
  [['/depositar', '/dep', '/d'], '[cantidad | todo]', 'Guardar monedas en el banco, donde no te las pueden robar.'],
  [['/retirar', '/with'], '[cantidad | todo]', 'Sacar monedas del banco.'],
  [['/pagar', '/pay', '/dar'], '[@mención] [cantidad]', 'Regalarle monedas a alguien.'],
  [['/robar', '/rob', '/steal'], '[@mención]', 'Intentar robarle a alguien las monedas que tiene encima.'],
  [['/top', '/baltop', '/ranking'], '<página>', 'Ver el ranking del grupo.'],
  [['/economia', '/einfo'], '', 'Ver tu información de economía y cuánto falta para cada cosa.'],
]

let datos = null
function cargar() {
  if (datos) return datos
  try {
    datos = existsSync(ARCHIVO) ? JSON.parse(readFileSync(ARCHIVO, 'utf8')) : {}
  } catch {
    // archivo dañado: se guarda una copia y se arranca de cero, en vez de dejar al bot sin economía
    try { renameSync(ARCHIVO, `${ARCHIVO}.roto-${Date.now()}`) } catch {}
    datos = {}
  }
  return datos
}

let guardado = null
function guardar() {
  if (process.env.BOT_SIN_CONEXION) return // en las pruebas no se toca el archivo real
  clearTimeout(guardado)
  guardado = setTimeout(() => {
    try {
      writeFileSync(`${ARCHIVO}.tmp`, JSON.stringify(datos))
      renameSync(`${ARCHIVO}.tmp`, ARCHIVO)
    } catch (error) {
      console.error('[economía] no se pudo guardar:', error?.message || error)
    }
  }, 500)
}

/** Para las pruebas: empieza con cuentas vacías. */
export function reiniciarParaPruebas(inicial = {}) {
  datos = inicial
}

/** "5491112345678:12@s.whatsapp.net" -> "5491112345678@s.whatsapp.net" */
export const normalizar = (jid) => String(jid || '').replace(/:\d+(?=@)/, '')
const arroba = (jid) => '@' + normalizar(jid).split('@')[0]
const plata = (n) => Math.floor(n).toLocaleString('es-AR')

function cuenta(grupo, persona) {
  const d = cargar()
  const g = (d[grupo] ||= {})
  return (g[persona] ||= { mano: 0, banco: 0, esperas: {} })
}

// Huella de las cuentas del grupo que tienen algo (monedas o esperas). Las cuentas vacías que se crean
// al consultar no entran: así una consulta no reescribe el archivo, y si cambia algo de verdad, sí.
function huellaDelGrupo(grupo) {
  const g = cargar()[grupo] || {}
  return JSON.stringify(Object.entries(g).filter(([, c]) => c.mano || c.banco || Object.keys(c.esperas || {}).length))
}

function faltaPara(c, cosa, ahora) {
  return Math.max(0, (c.esperas[cosa] || 0) + REGLAS[cosa].espera - ahora)
}

function tiempo(ms) {
  const seg = Math.ceil(ms / 1000)
  const h = Math.floor(seg / 3600)
  const m = Math.floor((seg % 3600) / 60)
  const s = seg % 60
  return h ? `${h} h ${m} min` : m ? `${m} min ${s} s` : `${s} s`
}

const entre = (azar, min, max) => min + Math.floor(azar() * (max - min + 1))
const elegir = (azar, lista) => lista[Math.floor(azar() * lista.length)]

/** "500", "1.500", "2k", "todo" -> número entero, o null si no se entiende. */
export function cantidadDe(escrito, total) {
  const t = String(escrito || '').toLowerCase().trim()
  if (/^(todo|all|toda)$/.test(t)) return total
  const m = t.match(/^(\d[\d.,]*)(k|m)?$/)
  if (!m) return null
  const base = Number(m[2] ? m[1].replace(',', '.') : m[1].replace(/[.,]/g, ''))
  const n = Math.floor(base * (m[2] === 'k' ? 1000 : m[2] === 'm' ? 1000000 : 1))
  return Number.isFinite(n) ? n : null
}

const titulo = (t) => `» ⊹ ${codigo(t)} ⊹`
const respuesta = (cabecera, ...renglones) => [titulo(cabecera), ...renglones.filter(Boolean).map((r) => cita(r))].join('\n')

/** ¿El texto es un comando de economía? Devuelve { cmd, args } o null. */
export function comandoDeEconomia(texto) {
  const m = String(texto || '').match(/^[\/!.#]\s*([a-záéíóúñ]+)(?:\s+([\s\S]*))?$/i)
  const cmd = m && COMANDO_DE.get(m[1].toLowerCase())
  return cmd ? { cmd, args: (m[2] || '').trim().split(/\s+/).filter(Boolean) } : null
}

/**
 * Atiende un comando de economía. Devuelve { text, mentions } para mandar, o null si no era de economía.
 * `grupo` es el chat (vacío si no es un grupo), `autor` quien escribió y `mencionado` la persona
 * mencionada o citada, si hay.
 */
export function economia(texto, { grupo, autor, mencionado = '', ahora = Date.now(), azar = Math.random } = {}) {
  const pedido = comandoDeEconomia(texto)
  if (!pedido) return null
  if (!grupo || !grupo.endsWith('@g.us')) {
    return { text: respuesta('Economía', 'Los comandos de economía y la ruleta solo funcionan en grupos.'), mentions: [] }
  }
  autor = normalizar(autor)
  mencionado = normalizar(mencionado)
  // los argumentos que son menciones (@123...) no cuentan como cantidad ni como color
  const args = pedido.args.filter((a) => !a.startsWith('@'))
  const yo = cuenta(grupo, autor)
  const menciones = new Set()
  const antes = huellaDelGrupo(grupo)
  const listo = (cabecera, ...renglones) => {
    // todo cambio de monedas o de esperas termina en listo(); si no cambió nada, no se reescribe el archivo
    if (huellaDelGrupo(grupo) !== antes) guardar()
    return { text: respuesta(cabecera, ...renglones), mentions: [...menciones] }
  }
  const nombrar = (jid) => {
    menciones.add(jid)
    return arroba(jid)
  }
  const enMano = () => `En mano: ${negrita(plata(yo.mano))} monedas`

  switch (pedido.cmd) {
    case 'saldo': {
      const quien = mencionado || autor
      const c = cuenta(grupo, quien)
      return listo('Saldo', `Monedas de ${nombrar(quien)}`,
        `En mano: ${negrita(plata(c.mano))}`, `En el banco: ${negrita(plata(c.banco))}`, `Total: ${negrita(plata(c.mano + c.banco))}`)
    }

    case 'diario': {
      const falta = faltaPara(yo, 'diario', ahora)
      if (falta) return listo('Recompensa diaria', `Ya la reclamaste. Volvé en ${negrita(tiempo(falta))}.`)
      yo.esperas.diario = ahora
      yo.mano += REGLAS.diario.premio
      return listo('Recompensa diaria', `Recibiste ${negrita(plata(REGLAS.diario.premio))} monedas.`, enMano())
    }

    case 'trabajar': {
      const falta = faltaPara(yo, 'trabajar', ahora)
      if (falta) return listo('Trabajo', `Estás cansado. Podés volver a trabajar en ${negrita(tiempo(falta))}.`)
      const pago = entre(azar, REGLAS.trabajar.min, REGLAS.trabajar.max)
      yo.esperas.trabajar = ahora
      yo.mano += pago
      return listo('Trabajo', `${elegir(azar, TRABAJOS)} y ganaste ${negrita(plata(pago))} monedas.`, enMano())
    }

    case 'crimen': {
      const falta = faltaPara(yo, 'crimen', ahora)
      if (falta) return listo('Crimen', `La policía te está buscando. Esperá ${negrita(tiempo(falta))}.`)
      yo.esperas.crimen = ahora
      const r = REGLAS.crimen
      if (azar() < r.acierto) {
        const botin = entre(azar, r.min, r.max)
        yo.mano += botin
        return listo('Crimen', `${elegir(azar, CRIMENES_BIEN)} y te llevaste ${negrita(plata(botin))} monedas.`, enMano())
      }
      const multa = Math.min(yo.mano, entre(azar, r.multaMin, r.multaMax))
      yo.mano -= multa
      return listo('Crimen', `${elegir(azar, CRIMENES_MAL)}.`, multa ? `Pagaste ${negrita(plata(multa))} monedas de multa.` : 'No tenías nada encima, así que te soltaron.', enMano())
    }

    case 'caraocruz': {
      const lado = args.map((a) => a.toLowerCase()).find((a) => /^(cara|cruz|heads|tails)$/.test(a))
      const apuesta = cantidadDe(args.find((a) => cantidadDe(a, yo.mano) !== null), yo.mano)
      if (apuesta === null) return listo('Cara o cruz', `Decime cuánto apostás. Ejemplo: ${codigo('/caraocruz 100 cara')}`)
      if (apuesta < 1) return listo('Cara o cruz', 'La apuesta tiene que ser de al menos 1 moneda.')
      if (apuesta > yo.mano) return listo('Cara o cruz', `No te alcanza. ${enMano()}.`)
      const elegido = /^(cruz|tails)$/.test(lado || '') ? 'cruz' : 'cara'
      const salio = azar() < 0.5 ? 'cara' : 'cruz'
      const gano = salio === elegido
      yo.mano += gano ? apuesta : -apuesta
      return listo('Cara o cruz', `Elegiste ${negrita(elegido)} y salió ${negrita(salio)}.`,
        gano ? `Ganaste ${negrita(plata(apuesta))} monedas.` : `Perdiste ${negrita(plata(apuesta))} monedas.`, enMano())
    }

    case 'ruleta': {
      const ejemplo = `Ejemplo: ${codigo('/ruleta rojo 100')} o ${codigo('/ruleta 17 100')}`
      const palabras = args.map((a) => a.toLowerCase())
      const color = palabras.map((a) => ({ rojo: 'rojo', red: 'rojo', negro: 'negro', black: 'negro', verde: 'verde', green: 'verde' })[a]).find(Boolean)
      const resto = palabras.filter((a) => !/^(rojo|red|negro|black|verde|green)$/.test(a))
      // sin color: el primer número (0 a 36) es la casilla y el segundo la cantidad
      let numero = null
      if (!color) {
        if (resto.length < 2 || !/^\d{1,2}$/.test(resto[0]) || Number(resto[0]) > 36) {
          return listo('Ruleta', 'Elegí rojo, negro, verde o un número del 0 al 36, y cuánto apostás.', ejemplo)
        }
        numero = Number(resto.shift())
      }
      const apuesta = cantidadDe(resto[0], yo.mano)
      if (apuesta === null) return listo('Ruleta', 'Falta cuánto apostás.', ejemplo)
      if (apuesta < 1) return listo('Ruleta', 'La apuesta tiene que ser de al menos 1 moneda.')
      if (apuesta > yo.mano) return listo('Ruleta', `No te alcanza. ${enMano()}.`)
      const salio = Math.floor(azar() * 37)
      const colorSalio = colorDe(salio)
      const gano = numero !== null ? salio === numero : colorSalio === color
      // rojo o negro devuelven el doble; verde o un número exacto, 36 veces lo apostado
      const premio = gano ? apuesta * (numero !== null || color === 'verde' ? 35 : 1) : -apuesta
      yo.mano += premio
      return listo('Ruleta', `Apostaste ${negrita(plata(apuesta))} al ${negrita(numero !== null ? numero : color)}.`,
        `La bola cayó en el ${negrita(salio)} ${colorSalio}.`,
        gano ? `Ganaste ${negrita(plata(premio))} monedas.` : `Perdiste ${negrita(plata(apuesta))} monedas.`, enMano())
    }

    case 'depositar': {
      const n = cantidadDe(args[0], yo.mano)
      if (n === null) return listo('Banco', `Decime cuánto. Ejemplo: ${codigo('/depositar 500')} o ${codigo('/depositar todo')}`)
      if (n < 1 || n > yo.mano) return listo('Banco', `No tenés esa cantidad en mano. ${enMano()}.`)
      yo.mano -= n
      yo.banco += n
      return listo('Banco', `Depositaste ${negrita(plata(n))} monedas.`, enMano(), `En el banco: ${negrita(plata(yo.banco))}`)
    }

    case 'retirar': {
      const n = cantidadDe(args[0], yo.banco)
      if (n === null) return listo('Banco', `Decime cuánto. Ejemplo: ${codigo('/retirar 500')} o ${codigo('/retirar todo')}`)
      if (n < 1 || n > yo.banco) return listo('Banco', `No tenés esa cantidad en el banco. En el banco: ${negrita(plata(yo.banco))}.`)
      yo.banco -= n
      yo.mano += n
      return listo('Banco', `Retiraste ${negrita(plata(n))} monedas.`, enMano(), `En el banco: ${negrita(plata(yo.banco))}`)
    }

    case 'pagar': {
      if (!mencionado) return listo('Pagar', `Mencioná a quién. Ejemplo: ${codigo('/pagar @persona 100')}`)
      if (mencionado === autor) return listo('Pagar', 'No podés pagarte a vos mismo.')
      const n = cantidadDe(args[0], yo.mano)
      if (n === null) return listo('Pagar', `Falta la cantidad. Ejemplo: ${codigo('/pagar @persona 100')}`)
      if (n < 1 || n > yo.mano) return listo('Pagar', `No tenés esa cantidad en mano. ${enMano()}.`)
      yo.mano -= n
      cuenta(grupo, mencionado).mano += n
      return listo('Pagar', `Le diste ${negrita(plata(n))} monedas a ${nombrar(mencionado)}.`, enMano())
    }

    case 'robar': {
      if (!mencionado) return listo('Robo', `Mencioná a quién. Ejemplo: ${codigo('/robar @persona')}`)
      if (mencionado === autor) return listo('Robo', 'No podés robarte a vos mismo.')
      const falta = faltaPara(yo, 'robar', ahora)
      if (falta) return listo('Robo', `Todavía te vigilan. Esperá ${negrita(tiempo(falta))}.`)
      const victima = cuenta(grupo, mencionado)
      if (victima.mano < 1) return listo('Robo', `${nombrar(mencionado)} no tiene monedas encima. Lo que está en el banco no se puede robar.`)
      yo.esperas.robar = ahora
      const r = REGLAS.robar
      if (azar() < r.acierto) {
        const botin = Math.max(1, Math.floor(victima.mano * (r.parteMin + azar() * (r.parteMax - r.parteMin))))
        victima.mano -= botin
        yo.mano += botin
        return listo('Robo', `Le robaste ${negrita(plata(botin))} monedas a ${nombrar(mencionado)}.`, enMano())
      }
      const multa = Math.min(yo.mano, entre(azar, r.multaMin, r.multaMax))
      yo.mano -= multa
      victima.mano += multa
      return listo('Robo', `${nombrar(mencionado)} te descubrió.`,
        multa ? `Le tuviste que pagar ${negrita(plata(multa))} monedas.` : 'No tenías nada para pagarle.', enMano())
    }

    case 'top': {
      const todos = Object.entries(cargar()[grupo] || {})
        .map(([jid, c]) => [jid, c.mano + c.banco])
        .filter(([, total]) => total > 0)
        .sort((a, b) => b[1] - a[1])
      if (!todos.length) return listo('Ranking', `Todavía nadie tiene monedas. Empezá con ${codigo('/diario')}`)
      const paginas = Math.ceil(todos.length / REGLAS.porPagina)
      const pagina = Math.min(paginas, Math.max(1, Number(args[0]) || 1))
      const desde = (pagina - 1) * REGLAS.porPagina
      const filas = todos.slice(desde, desde + REGLAS.porPagina)
        .map(([jid, total], i) => `${desde + i + 1}. ${nombrar(jid)} · ${negrita(plata(total))}`)
      const puesto = todos.findIndex(([jid]) => jid === autor)
      return listo('Ranking del grupo', ...filas, cursiva(`Página ${pagina} de ${paginas}${puesto >= 0 ? ` · Tu puesto: ${puesto + 1}` : ''}`))
    }

    case 'info': {
      const esperas = ['diario', 'trabajar', 'crimen', 'robar'].map((cosa) => {
        const falta = faltaPara(yo, cosa, ahora)
        return `${cosa[0].toUpperCase()}${cosa.slice(1)}: ${falta ? 'en ' + tiempo(falta) : negrita('disponible')}`
      })
      // `foto`: el bot manda esta respuesta junto con la foto de perfil de la persona, si la puede ver
      return { ...listo('Tu economía', `Monedas de ${nombrar(autor)}`,
        `En mano: ${negrita(plata(yo.mano))}`, `En el banco: ${negrita(plata(yo.banco))}`, ...esperas), foto: autor }
    }
  }
  return null
}
