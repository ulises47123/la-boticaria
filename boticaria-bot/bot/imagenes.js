// Buscador BF: busca imágenes y GIF en internet y elige una al azar sin repetir.
//
// Google no entrega resultados a programas: sin JavaScript no muestra nada, a un navegador
// automático le pone un captcha y su API propia está cerrada para cuentas nuevas. La forma de tener
// resultados de Google es Serper (serper.dev), con clave: si hay una en clave.json se usa; si no
// hay, se acabó el crédito o falla, se busca en Bing.
//
// Cómo se elige (antes salían siempre las primeras y se repetían):
//   1. Se juntan muchos resultados (la cantidad se elige en el panel; Bing se pide por páginas).
//   2. Se sacan los repetidos: misma dirección (sin lo que va después del «?») o misma miniatura.
//   3. Se dejan para el final los que ya se mandaron hace poco (una memoria que se guarda en un
//      archivo y sobrevive a los reinicios). Cuando ya se mandaron todos, vuelven los más viejos.
//   4. Entre los que quedan se elige al azar, de verdad entre todos, sin preferir los primeros.
//   5. Después de bajar la imagen también se compara su contenido: si es la misma foto que ya se
//      mandó (aunque venga de otra página), se prueba con otra.
import { createHash } from 'node:crypto'
import { existsSync, readFileSync, renameSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import sharp from 'sharp'

const AGENTE =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'
const MAX_BYTES = 12 * 1024 * 1024
const MAX_BYTES_GIF = 8 * 1024 * 1024
const MAX_LADO = 2000 // WhatsApp achica igual las fotos más grandes
const INTENTOS = 6 // resultados que se prueban si los anteriores no se pueden bajar
const ARCHIVO_CLAVE = new URL('./clave.json', import.meta.url)

/** Lo que va en el filtro de Bing para cada tipo de búsqueda. */
const FILTRO_BING = {
  todo: '',
  foto: '+filterui:photo-photo',
  gif: '+filterui:photo-animatedgif',
  dibujo: '+filterui:photo-clipart',
  png: '+filterui:photo-transparent',
  lineas: '+filterui:photo-linedrawing',
}

/** Clave de Serper si está cargada en clave.json: { "serper": "..." }. */
export function claveSerper() {
  if (!existsSync(ARCHIVO_CLAVE)) return null
  try {
    return JSON.parse(readFileSync(ARCHIVO_CLAVE, 'utf8')).serper || null
  } catch {
    return null
  }
}

/**
 * Resultados de Bing en orden: [{ url, mini, pagina }]. Cada resultado viene en un atributo
 * m="{...}" con la imagen original ("murl") y la miniatura que guarda Bing ("turl"), que sirve de
 * repuesto cuando la página original no deja bajar la suya.
 */
export function resultadosDeBing(html) {
  const resultados = []
  const patron = /\bm="(\{[^"]*\})"/g
  let r
  while ((r = patron.exec(html))) {
    let datos
    try {
      datos = JSON.parse(r[1].replace(/&quot;/g, '"').replace(/&amp;/g, '&'))
    } catch {
      continue
    }
    if (!/^https?:\/\//.test(datos.murl || '') || resultados.some((x) => x.url === datos.murl)) continue
    resultados.push({
      url: datos.murl,
      mini: /^https?:\/\//.test(datos.turl || '') ? datos.turl : null,
      pagina: /^https?:\/\//.test(datos.purl || '') ? datos.purl : null,
    })
  }
  return resultados
}

/** Resultados de Google Imágenes a través de Serper (no tiene filtro de GIF: se pide en el texto). */
async function buscarEnGoogle(consulta, { tipo = 'todo', cantidad = 60 } = {}) {
  const clave = claveSerper()
  if (!clave) return null // sin clave cargada: no es un error, se pasa al otro buscador
  const extra = { gif: ' gif', dibujo: ' clipart', png: ' png transparente', lineas: ' para colorear' }[tipo] || ''
  const respuesta = await fetch('https://google.serper.dev/images', {
    method: 'POST',
    headers: { 'X-API-KEY': clave, 'Content-Type': 'application/json' },
    body: JSON.stringify({ q: consulta + extra, gl: 'ar', hl: 'es', num: Math.min(100, cantidad) }),
    signal: AbortSignal.timeout(15000),
  })
  const datos = await respuesta.json().catch(() => ({}))
  if (!respuesta.ok) throw new Error(datos?.message || `respondió ${respuesta.status}`)
  let lista = (datos.images || []).filter((i) => i.imageUrl).map((i) => ({ url: i.imageUrl, mini: i.thumbnailUrl || null }))
  if (tipo === 'gif') lista = lista.filter((x) => /\.gif(\?|$)/i.test(x.url))
  return lista
}

/** Bing de a páginas de 35 hasta juntar `cantidad` resultados distintos. */
async function buscarEnBing(consulta, { tipo = 'todo', cantidad = 60, filtro = 'off' } = {}) {
  const q = encodeURIComponent(consulta)
  const qft = FILTRO_BING[tipo] ? `&qft=${encodeURIComponent(FILTRO_BING[tipo])}` : ''
  const cabeceras = { 'User-Agent': AGENTE, 'Accept-Language': 'es-AR,es;q=0.9' }
  const todos = []
  for (let pagina = 0; pagina < 5 && todos.length < cantidad; pagina++) {
    const desde = 1 + pagina * 35
    const destino =
      pagina === 0
        ? `https://www.bing.com/images/search?form=HDRSC2&adlt=${filtro}&setlang=es&q=${q}${qft}`
        : `https://www.bing.com/images/async?q=${q}&first=${desde}&count=35&adlt=${filtro}&setlang=es&mmasync=1${qft}`
    let respuesta
    try {
      respuesta = await fetch(destino, { headers: cabeceras, signal: AbortSignal.timeout(15000) })
    } catch (error) {
      if (pagina === 0) throw error
      break // con lo que ya hay alcanza
    }
    if (!respuesta.ok) {
      if (pagina === 0) throw new Error(`Bing respondió ${respuesta.status}`)
      break
    }
    const nuevos = resultadosDeBing(await respuesta.text()).filter((x) => !todos.some((y) => y.url === x.url))
    if (!nuevos.length) break
    todos.push(...nuevos)
  }
  return todos.slice(0, cantidad)
}

export const BUSCADORES = [['Google', buscarEnGoogle], ['Bing', buscarEnBing]]

// ---------- memoria de lo ya mandado ----------

/** Dirección sin lo que cambia entre copias de la misma imagen (lo de después del «?», el «www.»). */
export function claveDeDireccion(url) {
  const texto = String(url)
  if (texto.startsWith('data:')) return `data:${createHash('sha1').update(texto).digest('hex')}`
  try {
    const u = new URL(texto)
    return `${u.hostname.replace(/^www\./, '')}${u.pathname}`.toLowerCase()
  } catch {
    return texto
  }
}

const archivoMemoria = () => path.resolve(process.env.BOT_BUSCADOR_MEMORIA || 'buscador-memoria.json')
let memoria = null // { direcciones: [clave...], contenidos: ['huella|clave'...] } de la más vieja a la más nueva
let guardado = null

function cargarMemoria() {
  if (memoria) return memoria
  memoria = { direcciones: [], contenidos: [] }
  try {
    const datos = JSON.parse(readFileSync(archivoMemoria(), 'utf8'))
    if (Array.isArray(datos.direcciones)) memoria.direcciones = datos.direcciones.filter((x) => typeof x === 'string')
    if (Array.isArray(datos.contenidos)) memoria.contenidos = datos.contenidos.filter((x) => typeof x === 'string')
  } catch {}
  return memoria
}

function guardarMemoria() {
  if (process.env.BOT_SIN_CONEXION) return // en las pruebas no se escribe nada
  clearTimeout(guardado)
  guardado = setTimeout(() => {
    try {
      const ruta = archivoMemoria()
      writeFileSync(`${ruta}.tmp`, JSON.stringify(memoria))
      renameSync(`${ruta}.tmp`, ruta)
    } catch {}
  }, 2000)
  guardado.unref?.()
}

function recordar(lista, valor, limite) {
  const i = lista.indexOf(valor)
  if (i >= 0) lista.splice(i, 1)
  lista.push(valor)
  if (lista.length > limite) lista.splice(0, lista.length - limite)
}

/** Para las pruebas: empieza sin memoria. */
export function olvidarTodo() {
  memoria = { direcciones: [], contenidos: [] }
}

/** Copia de la lista en orden aleatorio (Fisher-Yates). */
export function mezclar(lista, azar = Math.random) {
  const copia = [...lista]
  for (let i = copia.length - 1; i > 0; i--) {
    const j = Math.floor(azar() * (i + 1))
    ;[copia[i], copia[j]] = [copia[j], copia[i]]
  }
  return copia
}

/**
 * Orden en que se van a probar los resultados: primero los que nunca se mandaron (mezclados al
 * azar), después los ya mandados, del que se mandó hace más tiempo al más reciente.
 */
export function ordenarCandidatos(resultados, memoriaDirecciones, azar = Math.random) {
  const vistos = new Set()
  const unicos = []
  for (const r of resultados) {
    const clave = claveDeDireccion(r.url)
    const mini = r.mini ? claveDeDireccion(r.mini) : null
    if (vistos.has(clave) || (mini && vistos.has(`m:${mini}`))) continue
    vistos.add(clave)
    if (mini) vistos.add(`m:${mini}`)
    unicos.push({ ...r, clave })
  }
  const posicion = new Map(memoriaDirecciones.map((c, i) => [c, i]))
  const nuevos = mezclar(unicos.filter((r) => !posicion.has(r.clave)), azar)
  const usados = unicos.filter((r) => posicion.has(r.clave)).sort((a, b) => posicion.get(a.clave) - posicion.get(b.clave))
  return [...nuevos, ...usados.map((r) => ({ ...r, usado: true }))]
}

// ---------- bajar ----------

async function bajar(url, maximo) {
  const cabeceras = { 'User-Agent': AGENTE, Accept: 'image/avif,image/webp,image/*,*/*;q=0.8' }
  if (/^https?:/.test(url)) cabeceras.Referer = new URL(url).origin + '/'
  const respuesta = await fetch(url, { headers: cabeceras, signal: AbortSignal.timeout(12000) })
  if (!respuesta.ok) throw new Error(`respondió ${respuesta.status}`)
  const largo = Number(respuesta.headers.get('content-length') || 0)
  if (largo > maximo) throw new Error('pesa demasiado')
  const crudo = Buffer.from(await respuesta.arrayBuffer())
  if (crudo.length > maximo) throw new Error('pesa demasiado')
  return crudo
}

export const esGif = (b) => b.length > 6 && b.subarray(0, 4).toString('latin1') === 'GIF8'

/** Baja la imagen y la deja en JPEG (o PNG si tiene transparencia), que es lo que WhatsApp muestra bien. */
async function bajarImagen(url) {
  const crudo = await bajar(url, MAX_BYTES)
  const meta = await sharp(crudo).metadata() // falla si no es una imagen
  const imagen = sharp(crudo).rotate().resize(MAX_LADO, MAX_LADO, { fit: 'inside', withoutEnlargement: true })
  // Buffer.from: el sharp del teléfono entrega una ventana a su memoria, que se puede pisar después
  if (meta.hasAlpha) return { buffer: Buffer.from(await imagen.png().toBuffer()), mimetype: 'image/png', original: crudo }
  return { buffer: Buffer.from(await imagen.jpeg({ quality: 88 }).toBuffer()), mimetype: 'image/jpeg', original: crudo }
}

/** Baja un GIF tal cual (el bot lo convierte a video para que WhatsApp lo muestre animado). */
export async function bajarGif(url) {
  const crudo = await bajar(url, MAX_BYTES_GIF)
  if (!esGif(crudo)) throw new Error('no es un GIF')
  return { buffer: crudo, mimetype: 'image/gif', original: crudo, gif: true }
}

// ---------- buscar ----------

const limpiarPedido = (consulta) => String(consulta ?? '').replace(/\s+/g, ' ').trim().slice(0, 200)
const deUnaForma = (x) => (typeof x === 'string' ? { url: x, mini: null } : x)

/** Solo los resultados (sin bajar nada), para la prueba del panel. */
export async function resultadosDe(consulta, { tipo = 'todo', cantidad = 60, filtro = 'off', buscadores = BUSCADORES } = {}) {
  const pedido = limpiarPedido(consulta)
  if (!pedido) throw new Error('Falta qué buscar.')
  const problemas = []
  for (const [buscador, buscar] of buscadores) {
    try {
      const lista = (await buscar(pedido, { tipo, cantidad, filtro }))?.map(deUnaForma)
      if (!lista) continue // ese buscador no está configurado
      if (lista.length) return { resultados: lista, buscador, pedido }
      problemas.push(`${buscador} no devolvió resultados`)
    } catch (error) {
      problemas.push(`${buscador}: ${error?.message || error}`)
    }
  }
  throw new Error(`No encontré nada para "${pedido}". ${problemas.join('; ') || 'Ningún buscador respondió.'}`)
}

/**
 * Una imagen (o un GIF, con tipo 'gif') para la búsqueda, elegida al azar entre todos los
 * resultados y sin repetir lo mandado hace poco. Devuelve { buffer, mimetype, url, buscador, gif?, miniatura? }.
 * Opciones: tipo, cantidad (resultados a juntar), memoria (cuántas recordar), filtro, buscadores, azar.
 */
export async function buscarImagen(consulta, opciones = {}) {
  const { tipo = 'todo', memoria: limite = 300, buscadores = BUSCADORES, azar = Math.random } = opciones
  const pedido = limpiarPedido(consulta)
  if (!pedido) throw new Error('Falta qué buscar.')
  const problemas = []
  const recuerdos = cargarMemoria()
  for (const [buscador, buscar] of buscadores) {
    let resultados
    try {
      resultados = (await buscar(pedido, { tipo, cantidad: opciones.cantidad ?? 60, filtro: opciones.filtro ?? 'off' }))?.map(deUnaForma)
      if (!resultados) continue
    } catch (error) {
      problemas.push(`${buscador}: ${error?.message || error}`)
      continue
    }
    if (!resultados.length) {
      problemas.push(`${buscador} no devolvió resultados`)
      continue
    }
    let candidatos = ordenarCandidatos(resultados, recuerdos.direcciones, azar)
    if (limite && candidatos.length > 1 && candidatos.every((c) => c.usado)) {
      // Ya salieron todas: empieza otra vuelta en otro orden al azar. La última que salió va al
      // final de la vuelta nueva, para que no se repita dos veces seguidas.
      const ultima = recuerdos.direcciones.filter((d) => candidatos.some((c) => c.clave === d)).at(-1)
      const olvidar = new Set(candidatos.map((c) => c.clave))
      recuerdos.direcciones = recuerdos.direcciones.filter((d) => !olvidar.has(d))
      recuerdos.contenidos = recuerdos.contenidos.filter((x) => !olvidar.has(x.slice(x.indexOf('|') + 1)))
      candidatos = ordenarCandidatos(resultados, recuerdos.direcciones, azar)
      candidatos = [...candidatos.filter((c) => c.clave !== ultima), ...candidatos.filter((c) => c.clave === ultima)]
    }
    const fallos = []
    let probadas = 0
    for (const { url, mini, clave, usado } of candidatos) {
      if (probadas >= INTENTOS) break
      probadas++
      if (limite) recordar(recuerdos.direcciones, clave, limite) // también las que fallan: no se reintentan enseguida
      const direcciones = tipo === 'gif' ? [url] : [url, mini].filter(Boolean)
      for (const [n, direccion] of direcciones.entries()) {
        try {
          const r = tipo === 'gif' ? await bajarGif(direccion) : await bajarImagen(direccion)
          const huella = createHash('sha1').update(r.original).digest('hex')
          // la misma imagen que ya se mandó, aunque venga de otra página (si quedan otras para probar)
          const repetida = recuerdos.contenidos.some((x) => x.startsWith(`${huella}|`) && !x.endsWith(`|${clave}`))
          if (limite && !usado && repetida && probadas < candidatos.length) {
            fallos.push('repetida')
            break
          }
          if (limite) recordar(recuerdos.contenidos, `${huella}|${clave}`, limite)
          guardarMemoria()
          const { original, ...resto } = r
          return { ...resto, url, buscador, ...(n > 0 ? { miniatura: true } : {}) }
        } catch (error) {
          fallos.push(error?.name === 'TimeoutError' ? 'tardó demasiado' : error?.message || 'error')
        }
      }
    }
    guardarMemoria()
    problemas.push(`${buscador}: no se pudo bajar ninguna de las ${probadas} que probé (${[...new Set(fallos)].join(', ')})`)
  }
  throw new Error(`No encontré ${tipo === 'gif' ? 'ningún GIF' : 'ninguna imagen'} para "${pedido}". ${problemas.join('; ') || 'Ningún buscador respondió.'}`)
}

/** Como antes (lo usan las pruebas): buscar con buscadores simulados. */
export function primeraImagen(consulta, buscadores = BUSCADORES) {
  return buscarImagen(consulta, { buscadores })
}
