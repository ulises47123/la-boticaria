// Exportar e importar configuraciones con sus imágenes: el archivo «.boticaria».
//
// Es un JSON así:
//   { formato: 'la-boticaria', version: 1, creado, app, tipo: 'todo' | 'algunos',
//     contenido: { config } (todo)  o  { personalizados, plantillas, respuestas } (algunos),
//     medios: { 'med:xxx': { tipo: 'image/png', nombre, base64 } },
//     tema?: { elegido, propios: [...] } }   (los colores de la app; los maneja la app, no el bot)
//
// Acá solo hay cuentas, sin leer ni escribir archivos: lo usan el guardián (panel), el bot (/exportar
// por WhatsApp) y el simulador de la PC, cada uno con su forma de leer y guardar las imágenes.
// Todo lo que entra pasa por normalizar() y problemas() de config.js, igual que lo que se guarda
// desde el panel: un archivo tocado a mano no puede meter basura.
import { normalizar, problemas, limpiarNombreComando, nombresDelBot } from './config.js'

export const FORMATO = 'la-boticaria'
export const VERSION_ARCHIVO = 1
export const AVISO_BYTES = 25 * 1024 * 1024 // más que esto: se avisa que es pesado
export const MAX_BYTES = 32 * 1024 * 1024 // más que esto no se arma ni se acepta
export const MAX_MEDIO = 5 * 1024 * 1024 // lo mismo que acepta la galería
export const EXTENSION = '.boticaria'

const esObjeto = (x) => x !== null && typeof x === 'object' && !Array.isArray(x)
const igual = (a, b) => JSON.stringify(a) === JSON.stringify(b)
const copia = (x) => JSON.parse(JSON.stringify(x))
/** ¿Es lo mismo que ya está? Las imágenes se comparan por contenido: equivalente(ref) da la de acá. */
const igualConMedios = (local, item, clase, equivalente) => {
  if (!local) return false
  if (!equivalente) return igual(local, item)
  const c = copia(item)
  cambiarMedios({ [clase]: [c] }, (ref) => equivalente(ref) || ref)
  return igual(local, c)
}

// ---------- qué imágenes usa cada cosa ----------

export const mediosDeComando = (p) => [p?.respuesta?.medio, p?.efecto?.fija].filter(Boolean)
export const mediosDePlantilla = (pl) => (pl?.versiones || []).flatMap((v) => (v.capas || []).filter((c) => c.tipo === 'imagen' && c.medio).map((c) => c.medio))
export const mediosDeRespuesta = (r) => [r?.medio, ...(r?.medios || [])].filter(Boolean)

export function mediosDe({ personalizados = [], plantillas = [], respuestas = [], presentacion }) {
  return [...new Set([...personalizados.flatMap(mediosDeComando), ...plantillas.flatMap(mediosDePlantilla), ...respuestas.flatMap(mediosDeRespuesta), presentacion?.medio].filter(Boolean))]
}

/** Cambia cada referencia a imagen con `cambiar(ref)` ('' = ya no está). Modifica lo que recibe. */
function cambiarMedios({ personalizados = [], plantillas = [], respuestas = [], presentacion }, cambiar) {
  if (presentacion?.medio) presentacion.medio = cambiar(presentacion.medio)
  for (const p of personalizados) {
    if (p.respuesta?.medio) p.respuesta.medio = cambiar(p.respuesta.medio)
    if (p.efecto?.fija) p.efecto.fija = cambiar(p.efecto.fija)
  }
  for (const pl of plantillas) {
    for (const v of pl.versiones || []) {
      for (const c of v.capas || []) if (c.tipo === 'imagen' && c.medio) c.medio = cambiar(c.medio)
      v.capas = (v.capas || []).filter((c) => c.tipo !== 'imagen' || c.medio)
    }
  }
  for (const r of respuestas) {
    r.medios = [...new Set(mediosDeRespuesta(r).map(cambiar).filter(Boolean))]
    r.medio = r.medios[0] || ''
  }
}

// ---------- exportar ----------

/**
 * Lo que va en el archivo. seleccion: { personalizados: [ids], plantillas: [ids], respuestas: [ids] }
 * (las interacciones son comandos propios de tipo «interaccion»). Arrastra lo que hace falta: un
 * comando de efecto se lleva su plantilla, y todo se lleva sus imágenes.
 */
export function juntar(config, { todo = false, seleccion = {} } = {}) {
  if (todo) {
    const c = copia(config)
    return { todo: true, config: c, personalizados: c.personalizados, plantillas: c.plantillas, respuestas: c.respuestas, arrastradas: [], medios: mediosDe(c) }
  }
  const quiere = (lista) => new Set(Array.isArray(lista) ? lista.map(String) : [])
  const ids = { personalizados: quiere(seleccion.personalizados), plantillas: quiere(seleccion.plantillas), respuestas: quiere(seleccion.respuestas) }
  const personalizados = config.personalizados.filter((p) => ids.personalizados.has(p.id)).map(copia)
  const arrastradas = []
  for (const p of personalizados) {
    const pl = p.tipo === 'efecto' && p.efecto?.plantilla
    if (pl && !ids.plantillas.has(pl) && config.plantillas.some((x) => x.id === pl)) {
      ids.plantillas.add(pl)
      arrastradas.push(pl)
    }
  }
  const plantillas = config.plantillas.filter((p) => ids.plantillas.has(p.id)).map(copia)
  const respuestas = config.respuestas.filter((r) => ids.respuestas.has(r.id)).map(copia)
  return { todo: false, personalizados, plantillas, respuestas, arrastradas, medios: mediosDe({ personalizados, plantillas, respuestas }) }
}

/** Para mostrar antes de exportar: qué va y cuánto pesa más o menos. tamano(ref) -> bytes o null. */
export function resumenExportacion(config, pedido, tamano) {
  const j = juntar(config, pedido)
  let bytes = 2000 + JSON.stringify(j.todo ? j.config : { a: j.personalizados, b: j.plantillas, c: j.respuestas }).length
  const faltan = []
  for (const ref of j.medios) {
    const b = tamano(ref)
    if (b == null) faltan.push(ref)
    else bytes += Math.ceil(b / 3) * 4 + 200
  }
  return {
    todo: j.todo,
    comandos: j.personalizados.filter((p) => p.tipo !== 'interaccion').map((p) => ({ id: p.id, nombre: p.nombre, tipo: p.tipo })),
    interacciones: j.personalizados.filter((p) => p.tipo === 'interaccion').map((p) => ({ id: p.id, nombre: p.nombre })),
    efectos: j.plantillas.map((p) => ({ id: p.id, nombre: p.nombre, arrastrado: j.arrastradas.includes(p.id) })),
    respuestas: j.respuestas.map((r) => ({ id: r.id, nombre: r.nombre })),
    medios: j.medios.length - faltan.length,
    faltan: faltan.length,
    bytes,
    pesado: bytes > AVISO_BYTES,
    demasiado: bytes > MAX_BYTES,
  }
}

/**
 * Arma el archivo. leerMedio(ref) -> { mime, nombre, base64 } o null si ya no está.
 * Devuelve { paquete, faltan: [refs] }.
 */
export function armarPaquete(config, pedido, { leerMedio, app = '', tema = null } = {}) {
  const j = juntar(config, pedido)
  const medios = {}
  const faltan = []
  for (const ref of j.medios) {
    const m = leerMedio(ref)
    if (m && m.base64) medios[ref] = { tipo: m.mime || 'application/octet-stream', nombre: String(m.nombre || '').slice(0, 40), base64: m.base64 }
    else faltan.push(ref)
  }
  const contenido = j.todo ? { config: j.config } : { personalizados: j.personalizados, plantillas: j.plantillas, respuestas: j.respuestas }
  if (j.todo) {
    delete contenido.config.revision
  }
  const paquete = { formato: FORMATO, version: VERSION_ARCHIVO, creado: new Date().toISOString(), app: String(app || ''), tipo: j.todo ? 'todo' : 'algunos', contenido, medios }
  if (tema && esObjeto(tema)) paquete.tema = tema
  return { paquete, faltan }
}

/** Nombre de archivo sugerido: «fuego.boticaria», «la-boticaria-2026-11-27.boticaria». */
export function nombreDeArchivo(resumenOPaquete, fecha = new Date()) {
  const r = resumenOPaquete || {}
  const dia = fecha.toISOString().slice(0, 10)
  if (r.todo || r.tipo === 'todo') return `la-boticaria-${dia}${EXTENSION}`
  const nombres = [...(r.comandos || []), ...(r.interacciones || []), ...(r.efectos || []).filter((e) => !e.arrastrado), ...(r.respuestas || [])].map((x) => x.nombre)
  const limpio = (s) => String(s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/[^A-Za-z0-9_-]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 30)
  if (nombres.length === 1 && limpio(nombres[0])) return limpio(nombres[0]) + EXTENSION
  return `boticaria-${dia}${EXTENSION}`
}

// ---------- leer un archivo ----------

export class ErrorPaquete extends Error {}

const BASE64 = /^[A-Za-z0-9+/]*={0,2}$/
const LETRAS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/'

/** Los primeros bytes de un base64, sin depender de Buffer ni de atob (anda en Node y en el navegador). */
function primerosBytes(b64, cuantos = 16) {
  const s = b64.slice(0, Math.ceil(cuantos / 3) * 4).replace(/=+$/, '')
  const bytes = []
  for (let i = 0; i + 1 < s.length; i += 4) {
    const n = [0, 1, 2, 3].map((k) => (i + k < s.length ? LETRAS.indexOf(s[i + k]) : 0))
    bytes.push((n[0] << 2) | (n[1] >> 4))
    if (i + 2 < s.length) bytes.push(((n[1] & 15) << 4) | (n[2] >> 2))
    if (i + 3 < s.length) bytes.push(((n[2] & 3) << 6) | n[3])
  }
  return bytes
}

const texto4 = (b, desde) => String.fromCharCode(...b.slice(desde, desde + 4))

/** Qué es por sus primeros bytes (lo mismo que acepta la galería del guardián). */
export function tipoDeMedio(b64) {
  const b = primerosBytes(b64, 16)
  if (b[0] === 0x89 && texto4(b, 1).startsWith('PNG')) return { ext: 'png', mime: 'image/png', tipo: 'imagen' }
  if (b[0] === 0xff && b[1] === 0xd8 && b[2] === 0xff) return { ext: 'jpg', mime: 'image/jpeg', tipo: 'imagen' }
  if (texto4(b, 0) === 'GIF8') return { ext: 'gif', mime: 'image/gif', tipo: 'gif' }
  if (texto4(b, 0) === 'RIFF' && texto4(b, 8) === 'WEBP') return { ext: 'webp', mime: 'image/webp', tipo: 'imagen' }
  if (texto4(b, 4) === 'ftyp') return { ext: 'mp4', mime: 'video/mp4', tipo: 'video' }
  if (b[0] === 0x1a && b[1] === 0x45 && b[2] === 0xdf && b[3] === 0xa3) return { ext: 'webm', mime: 'video/webm', tipo: 'video' }
  return null
}

export const bytesDeBase64 = (b64) => Math.floor((b64.length * 3) / 4) - (b64.endsWith('==') ? 2 : b64.endsWith('=') ? 1 : 0)

/**
 * Revisa un archivo .boticaria (ya pasado a objeto) y lo deja limpio: { tipo, app, creado, config?,
 * personalizados, plantillas, respuestas, medios, tema, descartados }. Si no sirve, tira ErrorPaquete.
 */
export function leerPaquete(x) {
  if (!esObjeto(x) || x.formato !== FORMATO) throw new ErrorPaquete('Ese archivo no es de la boticaria.')
  const version = Number(x.version)
  if (!Number.isFinite(version) || version < 1) throw new ErrorPaquete('El archivo está dañado: no dice de qué versión es.')
  if (version > VERSION_ARCHIVO) throw new ErrorPaquete('El archivo es de una boticaria más nueva. Actualizá la app y probá de nuevo.')
  const c = esObjeto(x.contenido) ? x.contenido : null
  if (!c) throw new ErrorPaquete('El archivo está dañado: no trae nada para importar.')
  const tipo = x.tipo === 'todo' || esObjeto(c.config) ? 'todo' : 'algunos'

  let limpio
  let descartados = 0
  if (tipo === 'todo') {
    if (!esObjeto(c.config)) throw new ErrorPaquete('El archivo está dañado: falta la configuración.')
    limpio = normalizar(c.config)
  } else {
    const arr = (k) => (Array.isArray(c[k]) ? c[k] : [])
    limpio = normalizar({ personalizados: arr('personalizados'), plantillas: arr('plantillas'), respuestas: arr('respuestas') })
    descartados = arr('personalizados').length + arr('plantillas').length + arr('respuestas').length - limpio.personalizados.length - limpio.plantillas.length - limpio.respuestas.length
  }
  if (tipo === 'algunos' && !limpio.personalizados.length && !limpio.plantillas.length && !limpio.respuestas.length) {
    throw new ErrorPaquete('El archivo no trae comandos, efectos ni respuestas que se puedan usar.')
  }

  // imágenes: solo las que de verdad son imágenes o videos, y no más pesadas que las de la galería
  const medios = {}
  let mediosMalos = 0
  const usados = new Set(mediosDe(limpio))
  for (const [ref, m] of Object.entries(esObjeto(x.medios) ? x.medios : {})) {
    if (!usados.has(ref)) continue // no lo usa nada: no se importa
    const b64 = esObjeto(m) && typeof m.base64 === 'string' ? m.base64.replace(/^data:[^,]*,/, '').replace(/\s+/g, '') : ''
    const info = b64 && BASE64.test(b64) ? tipoDeMedio(b64) : null
    if (!info || bytesDeBase64(b64) > MAX_MEDIO) {
      mediosMalos++
      continue
    }
    medios[ref] = { mime: info.mime, ext: info.ext, tipo: info.tipo, nombre: String(m.nombre || '').replace(/[^\p{L}\p{N} ._-]/gu, '').slice(0, 40), base64: b64, bytes: bytesDeBase64(b64) }
  }
  // colores de la app: { elegido, propios } con el texto que guarda Tema.java (elegido null = el original)
  let tema = null
  if (esObjeto(x.tema)) {
    const s = (v) => (typeof v === 'string' && v.length <= 300 ? v : null)
    tema = { elegido: s(x.tema.elegido), propios: Array.isArray(x.tema.propios) ? x.tema.propios.slice(0, 8).map(s) : [] }
  }
  return {
    tipo,
    app: typeof x.app === 'string' ? x.app.slice(0, 40) : '',
    creado: typeof x.creado === 'string' && !Number.isNaN(Date.parse(x.creado)) ? x.creado : null,
    config: tipo === 'todo' ? limpio : null,
    personalizados: limpio.personalizados,
    plantillas: limpio.plantillas,
    respuestas: limpio.respuestas,
    medios,
    mediosMalos,
    descartados: Math.max(0, descartados),
    tema,
  }
}

// ---------- comparar con lo que ya hay ----------

/** Un nombre libre a partir de otro: fuego -> fuego2, fuego3… */
function nombreLibre(base, ocupados) {
  for (let i = 2; i < 1000; i++) {
    const sufijo = String(i)
    const n = limpiarNombreComando(base.slice(0, 24 - sufijo.length) + sufijo)
    if (n && !ocupados.has(n)) return n
  }
  return null
}

function idLibre(base, ocupados) {
  if (!ocupados.has(base)) return base
  for (let i = 2; i < 10000; i++) {
    const sufijo = String(i)
    const id = base.slice(0, 40 - sufijo.length) + sufijo
    if (!ocupados.has(id)) return id
  }
  return base.slice(0, 30) + Date.now().toString(36)
}

function nombresOcupados(config, sinId) {
  const s = new Set(nombresDelBot(config))
  for (const p of config.personalizados) if (p.id !== sinId) for (const n of [p.nombre, ...p.alias]) s.add(n)
  return s
}

/** De qué comando propio local es este nombre (o null). */
const duenoDelNombre = (config, n) => config.personalizados.find((p) => p.nombre === n || p.alias.includes(n)) || null

/**
 * Qué choca con lo que ya está. Cada conflicto: { clave, clase, id, nombre, motivo, igual,
 * reemplazable, nuevoNombre }. Los que son idénticos a lo que ya hay no se preguntan: se saltean.
 */
export function conflictos(config, leido, equivalente = null) {
  const lista = []
  const delBot = new Set(nombresDelBot(config))
  const propios = new Set(config.personalizados.flatMap((p) => [p.nombre, ...p.alias]))
  for (const pl of leido.plantillas) {
    const local = config.plantillas.find((x) => x.id === pl.id)
    if (!local) continue
    const mismo = igualConMedios(local, pl, 'plantillas', equivalente)
    lista.push({ clave: `plantilla:${pl.id}`, clase: 'plantilla', id: pl.id, nombre: pl.nombre, nombreLocal: local.nombre, motivo: 'id', igual: mismo, reemplazable: true, nuevoNombre: `${pl.nombre.slice(0, 34)} (2)` })
  }
  for (const p of leido.personalizados) {
    const porNombre = duenoDelNombre(config, p.nombre)
    const porId = config.personalizados.find((x) => x.id === p.id)
    const local = porNombre || porId
    const chocaBot = !local && delBot.has(p.nombre) && !propios.has(p.nombre)
    if (!local && !chocaBot) continue
    const mismo = igualConMedios(local, p, 'personalizados', equivalente)
    lista.push({
      clave: `personalizado:${p.id}`, clase: 'personalizado', id: p.id, nombre: p.nombre, tipo: p.tipo,
      nombreLocal: local ? local.nombre : p.nombre, motivo: porNombre || chocaBot ? 'nombre' : 'id', igual: mismo,
      reemplazable: !!local, deBot: chocaBot, nuevoNombre: nombreLibre(p.nombre, nombresOcupados(config)),
    })
  }
  for (const r of leido.respuestas) {
    const local = config.respuestas.find((x) => x.id === r.id) || config.respuestas.find((x) => x.nombre === r.nombre && r.nombre !== 'Respuesta')
    if (!local) continue
    lista.push({ clave: `respuesta:${r.id}`, clase: 'respuesta', id: r.id, nombre: r.nombre, nombreLocal: local.nombre, motivo: local.id === r.id ? 'id' : 'nombre', igual: igualConMedios(local, r, 'respuestas', equivalente), reemplazable: true, nuevoNombre: `${r.nombre.slice(0, 34)} (2)` })
  }
  return lista
}

/** Resumen para mostrar al elegir el archivo. */
export function resumenImportacion(config, leido, equivalente = null) {
  const choques = conflictos(config, leido, equivalente)
  const ver = (x) => ({ id: x.id, nombre: x.nombre, tipo: x.tipo })
  const c = leido.config
  return {
    tipo: leido.tipo,
    app: leido.app,
    creado: leido.creado,
    comandos: leido.personalizados.filter((p) => p.tipo !== 'interaccion').map(ver),
    interacciones: leido.personalizados.filter((p) => p.tipo === 'interaccion').map(ver),
    efectos: leido.plantillas.map(ver),
    respuestas: leido.respuestas.map(ver),
    medios: Object.keys(leido.medios).length,
    bytes: Object.values(leido.medios).reduce((s, m) => s + m.bytes, 0),
    faltanMedios: mediosDe(leido).filter((ref) => !leido.medios[ref] && !ref.startsWith('rec:')).length,
    descartados: leido.descartados,
    tema: !!leido.tema,
    personas: c ? { duenos: c.usuarios.duenos.length, admins: c.usuarios.admins.length, bloqueados: c.usuarios.listaNegra.length, grupos: Object.keys(c.grupos).length } : null,
    conflictos: choques.filter((x) => !x.igual),
    iguales: choques.filter((x) => x.igual).length,
  }
}

// ---------- importar ----------

/**
 * Junta lo importado con la configuración actual y devuelve { config, informe }.
 * opciones:
 *   modo: 'sumar' (agrega al lado de lo que hay) | 'reemplazar' (solo archivos «todo»: pisa la config)
 *   decisiones: { [clave de conflicto]: 'reemplazar' | 'ambos' | 'saltar' } (sin decisión: 'ambos')
 *   personas: true para traer también dueños, administradores, listas y grupos (solo con 'reemplazar')
 * medio(ref, info) -> la referencia nueva en la galería de acá ('' si no se pudo). info es lo que
 *   trae el archivo para esa ref (o undefined si no la trae; para «rec:» se usa la del bot si existe).
 * No guarda nada: quien llama revisa, guarda las imágenes y la config.
 */
export function importar(config, leido, { modo = 'sumar', decisiones = {}, personas = false } = {}, medio) {
  const informe = { agregados: [], reemplazados: [], renombrados: [], saltados: [], conProblemas: [], faltanMedios: 0 }
  const mapaMedios = new Map()
  const cambiarRef = (ref) => {
    if (!mapaMedios.has(ref)) {
      const nueva = medio(ref, leido.medios[ref]) || ''
      if (!nueva) informe.faltanMedios++
      mapaMedios.set(ref, nueva)
    }
    return mapaMedios.get(ref)
  }

  if (modo === 'reemplazar') {
    if (leido.tipo !== 'todo') throw new ErrorPaquete('Este archivo no trae una configuración completa para reemplazar la tuya.')
    const nueva = copia(leido.config)
    cambiarMedios(nueva, cambiarRef)
    nueva.revision = config.revision
    nueva.general.zona = config.general.zona
    nueva.general.desfase = config.general.desfase
    if (!personas) {
      nueva.usuarios = copia(config.usuarios)
      nueva.grupos = copia(config.grupos)
    } else {
      nueva.usuarios.conocidos = { ...config.usuarios.conocidos, ...nueva.usuarios.conocidos }
    }
    const lista = problemas(nueva)
    if (lista.length) throw Object.assign(new ErrorPaquete(lista[0]), { problemas: lista })
    informe.agregados.push(...nueva.personalizados.map((p) => `/${p.nombre}`))
    return { config: normalizar(nueva), informe }
  }

  const nueva = copia(config)
  const decidir = (clave) => (['reemplazar', 'ambos', 'saltar'].includes(decisiones[clave]) ? decisiones[clave] : 'ambos')
  const items = { personalizados: copia(leido.personalizados), plantillas: copia(leido.plantillas), respuestas: copia(leido.respuestas) }

  // 1. efectos (plantillas): primero, porque los comandos apuntan a ellas
  const mapaPlantillas = new Map()
  const plantillasNuevas = []
  for (const pl of items.plantillas) {
    const i = nueva.plantillas.findIndex((x) => x.id === pl.id)
    if (i < 0) {
      plantillasNuevas.push(pl)
      continue
    }
    if (igualConMedios(nueva.plantillas[i], pl, 'plantillas', cambiarRef)) continue // ya está igual
    const d = decidir(`plantilla:${pl.id}`)
    if (d === 'saltar') {
      informe.saltados.push(pl.nombre)
    } else if (d === 'reemplazar') {
      nueva.plantillas[i] = pl
      informe.reemplazados.push(pl.nombre)
      cambiarMedios({ plantillas: [pl] }, cambiarRef)
    } else {
      const id = idLibre(pl.id, new Set([...nueva.plantillas, ...items.plantillas, ...plantillasNuevas].map((x) => x.id)))
      mapaPlantillas.set(pl.id, id)
      informe.renombrados.push({ de: pl.nombre, a: `${pl.nombre.slice(0, 34)} (2)` })
      pl.id = id
      pl.nombre = `${pl.nombre.slice(0, 34)} (2)`
      plantillasNuevas.push(pl)
    }
  }
  for (const pl of plantillasNuevas) {
    cambiarMedios({ plantillas: [pl] }, cambiarRef)
    nueva.plantillas.push(pl)
    if (!informe.renombrados.some((r) => r.a === pl.nombre)) informe.agregados.push(pl.nombre)
  }

  // lo importado que tiene problemas (por ejemplo, una foto fija que no venía) no entra, y lo de acá queda
  const plantillasFinales = normalizar({ plantillas: nueva.plantillas }).plantillas
  const tieneProblemas = (extra) => {
    const l = problemas({ personalizados: [], respuestas: [], ...extra, plantillas: plantillasFinales })
    informe.conProblemas.push(...l)
    return l.length > 0
  }

  // 2. comandos propios e interacciones
  for (const p of items.personalizados) {
    if (p.tipo === 'efecto' && mapaPlantillas.has(p.efecto.plantilla)) p.efecto.plantilla = mapaPlantillas.get(p.efecto.plantilla)
    const porNombre = duenoDelNombre(nueva, p.nombre)
    const local = porNombre || nueva.personalizados.find((x) => x.id === p.id)
    const chocaBot = !local && nombresOcupados(nueva).has(p.nombre)
    if (igualConMedios(local, p, 'personalizados', cambiarRef)) continue
    let d = local || chocaBot ? decidir(`personalizado:${p.id}`) : 'agregar'
    if (d === 'reemplazar' && !local) d = 'ambos'
    if (d === 'saltar') {
      informe.saltados.push(`/${p.nombre}`)
      continue
    }
    cambiarMedios({ personalizados: [p] }, cambiarRef)
    if (tieneProblemas({ personalizados: [p] })) continue
    if (d === 'reemplazar') {
      const i = nueva.personalizados.indexOf(local)
      // si el id del que entra ya lo usa otro comando, se le da uno nuevo
      if (nueva.personalizados.some((x, k) => k !== i && x.id === p.id)) p.id = idLibre(p.id, new Set(nueva.personalizados.map((x) => x.id)))
      nueva.personalizados[i] = p
      const ocupados = nombresOcupados(nueva, p.id)
      p.alias = p.alias.filter((a) => !ocupados.has(a))
      informe.reemplazados.push(`/${p.nombre}`)
      continue
    }
    const ocupados = nombresOcupados(nueva)
    if (ocupados.has(p.nombre)) {
      const n = nombreLibre(p.nombre, ocupados)
      if (!n) {
        informe.saltados.push(`/${p.nombre}`)
        continue
      }
      informe.renombrados.push({ de: `/${p.nombre}`, a: `/${n}` })
      p.nombre = n
    } else {
      informe.agregados.push(`/${p.nombre}`)
    }
    p.id = idLibre(p.id, new Set(nueva.personalizados.map((x) => x.id)))
    p.alias = p.alias.filter((a) => !ocupados.has(a) && a !== p.nombre)
    nueva.personalizados.push(p)
  }

  // 3. respuestas automáticas
  for (const r of items.respuestas) {
    const local = nueva.respuestas.find((x) => x.id === r.id) || nueva.respuestas.find((x) => x.nombre === r.nombre && r.nombre !== 'Respuesta')
    if (igualConMedios(local, r, 'respuestas', cambiarRef)) continue
    const d = local ? decidir(`respuesta:${r.id}`) : 'agregar'
    if (d === 'saltar') {
      informe.saltados.push(r.nombre)
      continue
    }
    cambiarMedios({ respuestas: [r] }, cambiarRef)
    if (tieneProblemas({ respuestas: [r] })) continue
    if (d === 'reemplazar') {
      const i = nueva.respuestas.indexOf(local)
      if (nueva.respuestas.some((x, k) => k !== i && x.id === r.id)) r.id = idLibre(r.id, new Set(nueva.respuestas.map((x) => x.id)))
      nueva.respuestas[i] = r
      informe.reemplazados.push(r.nombre)
      continue
    }
    if (local) {
      informe.renombrados.push({ de: r.nombre, a: `${r.nombre.slice(0, 34)} (2)` })
      r.nombre = `${r.nombre.slice(0, 34)} (2)`
    } else informe.agregados.push(r.nombre)
    r.id = idLibre(r.id, new Set(nueva.respuestas.map((x) => x.id)))
    nueva.respuestas.push(r)
  }

  const final = normalizar(nueva)
  const lista = problemas(final)
  if (lista.length) throw Object.assign(new ErrorPaquete(lista[0]), { problemas: lista })
  return { config: final, informe }
}
