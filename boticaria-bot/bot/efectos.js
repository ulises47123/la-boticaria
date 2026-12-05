// Efectos de fotos: dibuja una plantilla (filtros + capas) sobre una foto.
//
// Las reglas son las mismas que usa el editor del panel para la vista previa (canvas), así lo que
// se ve en el panel es lo que manda el bot:
//   - El lienzo es la foto a su tamaño (como mucho 1024 px de lado).
//   - Los filtros se aplican solo a la foto, en este orden: brillo, contraste, saturación, tono,
//     gris, sepia, invertir, desenfoque (las mismas cuentas que los filtros CSS del navegador).
//   - Las capas se apilan en orden (la primera queda abajo):
//       color:  pinta todo con un color a cierta opacidad.
//       imagen: centrada en (x·W, y·H), ancho = ancho·W, alto = estirar ? alto·H : proporcional;
//               rotación en grados (sentido horario), espejo horizontal, opacidad.
//       texto:  letra negrita de tamaño tamano·W, con borde opcional de grosor max(2, 8 %),
//               renglones a 1,18 de interlineado, el bloque centrado en (x·W, y·H).
//
// Capas animadas: si una capa de imagen es un GIF o un video, aplicarEfectoAnimado() arma un video
// (MP4, para mandar como GIF de WhatsApp o pasar a sticker animado). Cada cuadro se dibuja con las
// mismas reglas de arriba; las capas animadas más cortas se repiten hasta llegar a la más larga.
import { spawn } from 'node:child_process'
import { closeSync, existsSync, openSync, readdirSync, readFileSync, readSync, statSync } from 'node:fs'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import ffmpegPath from 'ffmpeg-static'
import opentype from 'opentype.js'
import sharp from 'sharp'

export const LADO_MAXIMO = 1024
// Los efectos animados se arman más chicos: son muchos cuadros y corren en el teléfono.
export const LADO_ANIMADO = 512
export const CUADROS_POR_SEGUNDO = 10
export const SEGUNDOS_ANIMADO = 6
const RECURSOS = path.join(path.dirname(fileURLToPath(import.meta.url)), 'recursos')

/** Carpeta de las imágenes subidas desde el panel (la pone el guardián). */
export const carpetaMedios = () => process.env.BOT_MEDIOS || path.resolve('medios')

/** "rec:arcoiris.jpg" (viene con el bot) o "med:abc123" (subida desde el panel) -> ruta en el disco. */
function rutaMedio(referencia) {
  const [tipo, nombre] = String(referencia || '').split(/:(.*)/s)
  if (tipo === 'rec' && /^[A-Za-z0-9_.-]{1,60}$/.test(nombre || '') && !nombre.includes('..')) {
    const ruta = path.join(RECURSOS, nombre)
    if (existsSync(ruta)) return ruta
  }
  if (tipo === 'med' && /^[A-Za-z0-9_-]{1,40}$/.test(nombre || '')) {
    const carpeta = carpetaMedios()
    const archivo = existsSync(carpeta) && readdirSync(carpeta).find((f) => f.startsWith(`${nombre}.`) && !f.endsWith('.json'))
    if (archivo) return path.join(carpeta, archivo)
  }
  throw new Error('Falta una de las imágenes del efecto (puede que la hayan borrado de la galería).')
}

// Memo chica de archivos ya leídos: un mismo efecto usa las mismas capas varias veces (detección,
// animado, quieto). Es poca memoria a propósito (teléfonos chicos) y cada uso revisa inodo, tamaño y
// fecha de modificación, porque el guardián puede borrar o reemplazar un archivo en cualquier momento.
const MEMO_MAX_ENTRADAS = 6
const MEMO_MAX_BYTES = 8 * 1024 * 1024
const CABECERA_BYTES = 64 // alcanza para reconocer GIF, MP4/MOV/3GP y WebM/MKV
const memo = new Map() // ruta -> { ino, size, mtimeMs, datos }
let memoBytes = 0

function leerConMemo(ruta) {
  const st = statSync(ruta) // el stat va ANTES de leer: si el archivo cambia en el medio, la próxima vez no coincide
  const previo = memo.get(ruta)
  if (previo && previo.ino === st.ino && previo.size === st.size && previo.mtimeMs === st.mtimeMs) return previo.datos
  if (previo) {
    memo.delete(ruta)
    memoBytes -= previo.datos.length
  }
  const datos = readFileSync(ruta)
  if (datos.length <= MEMO_MAX_BYTES) {
    while (memo.size >= MEMO_MAX_ENTRADAS || memoBytes + datos.length > MEMO_MAX_BYTES) {
      const [viejaRuta, vieja] = memo.entries().next().value
      memo.delete(viejaRuta)
      memoBytes -= vieja.datos.length
    }
    memo.set(ruta, { ino: st.ino, size: st.size, mtimeMs: st.mtimeMs, datos })
    memoBytes += datos.length
  }
  return datos
}

/** Solo los primeros bytes de un archivo (para saber si es GIF o video sin leerlo entero). */
function leerCabecera(ruta) {
  const fd = openSync(ruta, 'r')
  try {
    const buf = Buffer.alloc(CABECERA_BYTES)
    const n = readSync(fd, buf, 0, CABECERA_BYTES, 0)
    return buf.subarray(0, n)
  } finally {
    closeSync(fd)
  }
}

/** "rec:..." o "med:..." -> Buffer con el archivo entero (no tocar: puede venir de la memo). */
export function cargarMedio(referencia) {
  return leerConMemo(rutaMedio(referencia))
}

/** "rec:..." o "med:..." -> primeros bytes del archivo. Tira error si no existe. */
export function cabeceraMedio(referencia) {
  return leerCabecera(rutaMedio(referencia))
}

// ---------- GIF y video ----------

/** MP4/MOV/3GP («ftyp» en el byte 4) o WebM/MKV. */
export const esVideo = (b) => b.length > 12 && (b.subarray(4, 8).toString('latin1') === 'ftyp' || b.readUInt32BE(0) === 0x1a45dfa3)
const esGif = (b) => b.length > 6 && b.subarray(0, 4).toString('latin1') === 'GIF8'
/** Lo que puede tener movimiento (los WEBP animados no: el ffmpeg no los lee). */
export const puedeMoverse = (b) => esVideo(b) || esGif(b)

/** Corre ffmpeg y devuelve lo que escribe en la salida. `alimentar(stdin)` le manda datos. */
function ffmpeg(argumentos, alimentar = null) {
  return new Promise((resolver, rechazar) => {
    const p = spawn(ffmpegPath, ['-v', 'error', ...argumentos], { stdio: [alimentar ? 'pipe' : 'ignore', 'pipe', 'pipe'], windowsHide: true })
    const partes = []
    let errores = ''
    p.stdout.on('data', (d) => partes.push(d))
    p.stderr.on('data', (d) => { errores = (errores + d).slice(-2000) })
    p.on('error', (e) => rechazar(new Error(`No pude usar ffmpeg (${e.message}). En Termux: pkg install ffmpeg`)))
    p.on('close', (codigo) => {
      if (codigo === 0) resolver(Buffer.concat(partes))
      else rechazar(new Error(`ffmpeg no pudo con el GIF o video del efecto: ${errores.trim().split('\n').pop() || codigo}`))
    })
    if (alimentar) {
      p.stdin.on('error', () => {}) // si ffmpeg se corta, el error que importa llega por «close»
      alimentar(p.stdin).catch((e) => { p.kill(); rechazar(e) })
    }
  })
}

/** Primer cuadro de un GIF o video, como PNG (para la vista previa y los efectos quietos). */
export async function primerCuadro(medio) {
  const dir = await mkdtemp(path.join(tmpdir(), 'efecto-'))
  try {
    const entrada = path.join(dir, 'entrada')
    await writeFile(entrada, medio)
    return await ffmpeg(['-i', entrada, '-frames:v', '1', '-f', 'image2pipe', '-vcodec', 'png', 'pipe:1'])
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}

/** Los videos no los lee sharp: se usa su primer cuadro. */
const legible = async (b) => (esVideo(b) ? primerCuadro(b) : b)

// ---------- filtros (mismas cuentas que CSS) ----------

const MATRIZ_SEPIA = [0.393, 0.769, 0.189, 0.349, 0.686, 0.168, 0.272, 0.534, 0.131]
const matrizSaturacion = (s) => [
  0.213 + 0.787 * s, 0.715 - 0.715 * s, 0.072 - 0.072 * s,
  0.213 - 0.213 * s, 0.715 + 0.285 * s, 0.072 - 0.072 * s,
  0.213 - 0.213 * s, 0.715 - 0.715 * s, 0.072 + 0.928 * s,
]
const MATRIZ_GRIS = [0.2126, 0.7152, 0.0722, 0.2126, 0.7152, 0.0722, 0.2126, 0.7152, 0.0722]
function matrizTono(grados) {
  const a = (grados * Math.PI) / 180
  const c = Math.cos(a)
  const s = Math.sin(a)
  return [
    0.213 + c * 0.787 - s * 0.213, 0.715 - c * 0.715 - s * 0.715, 0.072 - c * 0.072 + s * 0.928,
    0.213 - c * 0.213 + s * 0.143, 0.715 + c * 0.285 + s * 0.14, 0.072 - c * 0.072 - s * 0.283,
    0.213 - c * 0.213 - s * 0.787, 0.715 - c * 0.715 + s * 0.715, 0.072 + c * 0.928 + s * 0.072,
  ]
}

// El sharp del teléfono (WebAssembly) entrega los resultados como una ventana a su propia memoria,
// que la operación siguiente puede pisar: todo lo que sale de sharp se copia antes de seguir usándolo.
const copiar = (b) => Buffer.from(b)
const crudoCopiado = async (s) => {
  const r = await s.raw().toBuffer({ resolveWithObject: true })
  return { data: copiar(r.data), info: r.info }
}
const aBuffer = async (s) => copiar(await s.toBuffer())

const recortar = (v) => (v < 0 ? 0 : v > 255 ? 255 : Math.round(v))

/** Aplica una matriz de color a cada píxel (RGB, 3 canales). Cambia el buffer. */
function aplicarMatriz(px, m) {
  for (let i = 0; i < px.length; i += 3) {
    const r = px[i]
    const g = px[i + 1]
    const b = px[i + 2]
    px[i] = recortar(m[0] * r + m[1] * g + m[2] * b)
    px[i + 1] = recortar(m[3] * r + m[4] * g + m[5] * b)
    px[i + 2] = recortar(m[6] * r + m[7] * g + m[8] * b)
  }
}

function aplicarLineal(px, a, b) {
  for (let i = 0; i < px.length; i++) px[i] = recortar(px[i] * a + b)
}

/** Los filtros sobre la foto (píxeles RGB crudos). Devuelve los píxeles nuevos. */
async function filtrar(px, ancho, alto, f) {
  if (f.brillo !== 1) aplicarLineal(px, f.brillo, 0)
  if (f.contraste !== 1) aplicarLineal(px, f.contraste, 128 * (1 - f.contraste))
  if (f.saturacion !== 1) aplicarMatriz(px, matrizSaturacion(f.saturacion))
  if (f.tono) aplicarMatriz(px, matrizTono(f.tono))
  if (f.gris) aplicarMatriz(px, MATRIZ_GRIS)
  if (f.sepia) aplicarMatriz(px, MATRIZ_SEPIA)
  if (f.invertir) aplicarLineal(px, -1, 255)
  const sigma = (f.desenfoque * ancho) / 512
  if (sigma >= 0.3) {
    return (await crudoCopiado(sharp(px, { raw: { width: ancho, height: alto, channels: 3 } }).blur(sigma))).data
  }
  return px
}

// ---------- letras ----------

const FUENTES = [
  process.env.BOT_FUENTE,
  '/system/fonts/Roboto-Bold.ttf',
  '/system/fonts/SourceSansPro-Bold.ttf',
  '/system/fonts/NotoSans-Bold.ttf',
  '/system/fonts/Roboto-Regular.ttf',
  '/system/fonts/DroidSans-Bold.ttf',
  'C:/Windows/Fonts/arialbd.ttf',
  '/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf',
].filter(Boolean)
let fuente = null
function letra() {
  if (fuente) return fuente
  for (const ruta of FUENTES) {
    if (!existsSync(ruta)) continue
    try {
      const datos = readFileSync(ruta)
      fuente = opentype.parse(datos.buffer.slice(datos.byteOffset, datos.byteOffset + datos.byteLength))
      return fuente
    } catch {}
  }
  throw new Error('No encontré una letra en este teléfono para escribir el texto del efecto.')
}

const escaparXml = (s) => String(s).replace(/[<>&"]/g, (c) => ({ '<': '&lt;', '>': '&gt;', '&': '&amp;', '"': '&quot;' })[c])

/** Texto -> imagen PNG transparente (sin rotar), del tamaño justo más el borde. */
async function imagenDeTexto(capa, ancho) {
  const f = letra()
  const tamano = Math.max(4, capa.tamano * ancho)
  const grosor = capa.borde ? Math.max(2, tamano * 0.08) : 0
  const renglones = capa.texto.split('\n')
  const interlinea = tamano * 1.18
  const anchos = renglones.map((r) => f.getAdvanceWidth(r, tamano))
  const margen = Math.ceil(grosor) + 2 // el borde va por fuera de la letra, como en el panel (grosor del trazo = 2·grosor)
  const w = Math.max(1, Math.ceil(Math.max(...anchos))) + margen * 2
  const h = Math.max(1, Math.ceil(renglones.length * interlinea)) + margen * 2
  const subida = (f.ascender / f.unitsPerEm) * tamano
  const bajada = (-f.descender / f.unitsPerEm) * tamano
  const trazos = renglones
    .map((r, i) => {
      const x = margen + (w - margen * 2 - anchos[i]) / 2
      const y = margen + i * interlinea + (interlinea - (subida + bajada)) / 2 + subida
      return f.getPath(r, x, y, tamano).toPathData(2)
    })
    .join(' ')
  const borde = capa.borde
    ? `<path d="${trazos}" fill="none" stroke="${capa.borde}" stroke-width="${(grosor * 2).toFixed(2)}" stroke-linejoin="round"/>`
    : ''
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}">${borde}<path d="${trazos}" fill="${escaparXml(capa.color)}"/></svg>`
  return aBuffer(sharp(Buffer.from(svg)).png())
}

// ---------- capas ----------

/**
 * Pega una imagen RGBA cruda centrada en (cx, cy) sobre el lienzo RGB, recortando lo que se sale.
 * La mezcla se hace acá, píxel por píxel: el «composite» del sharp del teléfono (WebAssembly)
 * ubica mal las capas que vienen en crudo.
 */
function pegar(lienzo, W, H, capaRaw, cx, cy) {
  const { data, info } = capaRaw
  const izquierda = Math.round(cx - info.width / 2)
  const arriba = Math.round(cy - info.height / 2)
  const x0 = Math.max(0, izquierda)
  const y0 = Math.max(0, arriba)
  const x1 = Math.min(W, izquierda + info.width)
  const y1 = Math.min(H, arriba + info.height)
  for (let y = y0; y < y1; y++) {
    let o = (y * W + x0) * 3
    let c = ((y - arriba) * info.width + (x0 - izquierda)) * 4
    for (let x = x0; x < x1; x++, o += 3, c += 4) {
      const a = data[c + 3]
      if (!a) continue
      if (a === 255) {
        lienzo[o] = data[c]
        lienzo[o + 1] = data[c + 1]
        lienzo[o + 2] = data[c + 2]
      } else {
        const f = a / 255
        lienzo[o] = Math.round(data[c] * f + lienzo[o] * (1 - f))
        lienzo[o + 1] = Math.round(data[c + 1] * f + lienzo[o + 1] * (1 - f))
        lienzo[o + 2] = Math.round(data[c + 2] * f + lienzo[o + 2] * (1 - f))
      }
    }
  }
}

/** Pinta todo el lienzo RGB con el color de la capa, a su opacidad. */
function mezclarColor(lienzo, capa) {
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(capa.color.slice(i, i + 2), 16))
  const f = capa.opacidad
  for (let i = 0; i < lienzo.length; i += 3) {
    lienzo[i] = Math.round(r * f + lienzo[i] * (1 - f))
    lienzo[i + 1] = Math.round(g * f + lienzo[i + 1] * (1 - f))
    lienzo[i + 2] = Math.round(b * f + lienzo[i + 2] * (1 - f))
  }
}

/**
 * Imagen (PNG/JPG...) -> RGBA cruda ya rotada y con la opacidad aplicada.
 * `sinComprimir`: { width, height, channels } si `imagen` son píxeles sin comprimir (un cuadro de un video).
 */
async function prepararCapa(imagen, { ancho, alto, rotacion, opacidad, espejo }, sinComprimir = null) {
  let s = sharp(imagen, sinComprimir ? { raw: sinComprimir } : undefined).resize(Math.max(1, Math.round(ancho)), Math.max(1, Math.round(alto)), { fit: 'fill' }).ensureAlpha()
  if (espejo) s = s.flop()
  // Se pasa siempre por PNG: la rotación usa así la imagen ya achicada, y el sharp del teléfono
  // (WebAssembly) entregaba mal los píxeles de un JPG achicado si se pedían crudos directamente.
  s = sharp(await aBuffer(s.png()))
  if (rotacion % 360) s = s.rotate(rotacion, { background: { r: 0, g: 0, b: 0, alpha: 0 } })
  const crudo = await crudoCopiado(s.ensureAlpha())
  if (crudo.info.channels !== 4) throw new Error('No pude preparar una de las imágenes del efecto.')
  if (opacidad < 1) {
    const px = crudo.data
    for (let i = 3; i < px.length; i += 4) px[i] = Math.round(px[i] * opacidad)
  }
  return crudo
}

/**
 * Dibuja la plantilla sobre la foto. `version`: { filtros, capas } (normalizada por config.js).
 * Devuelve un Buffer JPEG (o PNG si se pide `formato: 'png'`).
 */
export async function aplicarEfecto(foto, version, { formato = 'jpeg', medio = cargarMedio } = {}) {
  // la foto, derecha, sin transparencia y como mucho de 1024 px
  const base = await sharp(await legible(foto))
    .rotate()
    .resize(LADO_MAXIMO, LADO_MAXIMO, { fit: 'inside', withoutEnlargement: true })
    .flatten({ background: '#ffffff' })
    .removeAlpha()
    .raw()
    .toBuffer({ resolveWithObject: true })
  base.data = copiar(base.data)
  const W = base.info.width
  const H = base.info.height
  const px = await filtrar(base.data, W, H, version.filtros)
  const lienzo = px // RGB crudo: cada capa se mezcla directamente acá

  for (const capa of version.capas || []) {
    if (capa.opacidad <= 0) continue
    if (capa.tipo === 'color') {
      mezclarColor(lienzo, capa)
    } else if (capa.tipo === 'imagen') {
      const imagen = await legible(medio(capa.medio)) // un GIF o video aporta su primer cuadro
      const meta = await sharp(imagen).metadata()
      const ancho = capa.ancho * W
      const alto = capa.estirar ? capa.alto * H : ancho * ((meta.height || 1) / (meta.width || 1))
      if (ancho < 1 || alto < 1) continue
      const crudo = await prepararCapa(imagen, { ancho, alto, rotacion: capa.rotacion, opacidad: capa.opacidad, espejo: capa.espejo })
      pegar(lienzo, W, H, crudo, capa.x * W, capa.y * H)
    } else if (capa.tipo === 'texto') {
      const png = await imagenDeTexto(capa, W)
      const meta = await sharp(png).metadata()
      const crudo = await prepararCapa(png, { ancho: meta.width, alto: meta.height, rotacion: capa.rotacion, opacidad: capa.opacidad, espejo: false })
      pegar(lienzo, W, H, crudo, capa.x * W, capa.y * H)
    }
  }
  const salida = sharp(lienzo, { raw: { width: W, height: H, channels: 3 } })
  return aBuffer(formato === 'png' ? salida.png() : salida.jpeg({ quality: 90 }))
}

/** ¿La plantilla tiene alguna capa con un GIF o video? (sin cargar nada pesado: solo la cabecera) */
export function tieneCapaAnimada(version, medio = cabeceraMedio) {
  return (version.capas || []).some((c) => {
    if (c.tipo !== 'imagen' || c.opacidad <= 0) return false
    try {
      return puedeMoverse(medio(c.medio))
    } catch {
      return false
    }
  })
}

/** ¿La plantilla tiene una capa de video? (su sonido va en el resultado) */
export function tieneCapaDeVideo(version, medio = cabeceraMedio) {
  return (version.capas || []).some((c) => {
    if (c.tipo !== 'imagen' || c.opacidad <= 0) return false
    try {
      return esVideo(medio(c.medio))
    } catch {
      return false
    }
  })
}

/**
 * Como aplicarEfecto, pero las capas que son GIF o video se mueven. Devuelve un MP4 (H.264, como
 * mucho SEGUNDOS_ANIMADO, con el sonido del primer video de la plantilla si tiene) o null si en
 * realidad nada se mueve (por ejemplo, un GIF de un solo cuadro): en ese caso conviene aplicarEfecto().
 */
export async function aplicarEfectoAnimado(foto, version, { medio = cargarMedio } = {}) {
  const base = await sharp(await legible(foto))
    .rotate()
    .resize(LADO_ANIMADO, LADO_ANIMADO, { fit: 'inside', withoutEnlargement: true })
    .flatten({ background: '#ffffff' })
    .removeAlpha()
    .raw()
    .toBuffer({ resolveWithObject: true })
  const W = base.info.width
  const H = base.info.height
  const fondo = await filtrar(copiar(base.data), W, H, version.filtros)

  const dir = await mkdtemp(path.join(tmpdir(), 'efecto-'))
  try {
    // Cada capa se prepara una sola vez: las quietas son un cuadro, las animadas una lista.
    const capas = []
    let total = 1
    let sonido = null // el primer video de la plantilla: su sonido va en el resultado
    for (const capa of version.capas || []) {
      if (capa.opacidad <= 0) continue
      if (capa.tipo === 'color') {
        capas.push({ capa })
      } else if (capa.tipo === 'texto') {
        const png = await imagenDeTexto(capa, W)
        const meta = await sharp(png).metadata()
        capas.push({ capa, cuadros: [await prepararCapa(png, { ancho: meta.width, alto: meta.height, rotacion: capa.rotacion, opacidad: capa.opacidad, espejo: false })] })
      } else if (capa.tipo === 'imagen') {
        const datos = medio(capa.medio)
        const quieta = await legible(datos)
        const meta = await sharp(quieta).metadata()
        const ancho = capa.ancho * W
        const alto = capa.estirar ? capa.alto * H : ancho * ((meta.height || 1) / (meta.width || 1))
        if (ancho < 1 || alto < 1) continue
        const forma = { ancho, alto, rotacion: capa.rotacion, opacidad: capa.opacidad, espejo: capa.espejo }
        if (!puedeMoverse(datos)) {
          capas.push({ capa, cuadros: [await prepararCapa(quieta, forma)] })
          continue
        }
        // ffmpeg entrega los cuadros ya achicados, en RGBA crudo, uno atrás del otro
        const w = Math.max(1, Math.round(ancho))
        const h = Math.max(1, Math.round(alto))
        const archivo = path.join(dir, `capa-${capas.length}`)
        await writeFile(archivo, datos)
        if (!sonido && esVideo(datos)) sonido = archivo
        const crudos = await ffmpeg(['-t', String(SEGUNDOS_ANIMADO), '-i', archivo, '-an',
          '-vf', `fps=${CUADROS_POR_SEGUNDO},scale=${w}:${h}:flags=bicubic,format=rgba`,
          '-f', 'rawvideo', '-pix_fmt', 'rgba', 'pipe:1'])
        const tamano = w * h * 4
        const cantidad = Math.min(Math.floor(crudos.length / tamano), CUADROS_POR_SEGUNDO * SEGUNDOS_ANIMADO)
        if (!cantidad) throw new Error('No pude leer los cuadros de un GIF o video del efecto.')
        const cuadros = []
        for (let i = 0; i < cantidad; i++) {
          const cuadro = Buffer.from(crudos.subarray(i * tamano, (i + 1) * tamano))
          cuadros.push(await prepararCapa(cuadro, { ...forma, ancho: w, alto: h }, { width: w, height: h, channels: 4 }))
        }
        capas.push({ capa, cuadros })
        total = Math.max(total, cantidad)
      }
    }
    if (total < 2) return null

    // Se dibuja cuadro por cuadro y se le pasa a ffmpeg, que arma el MP4 (medidas pares para H.264).
    // Si hay una capa de video, se le suma su sonido («1:a?»: si el video es mudo, sale mudo igual).
    const salida = path.join(dir, 'efecto.mp4')
    const conSonido = sonido
      ? ['-t', String(SEGUNDOS_ANIMADO), '-i', sonido, '-map', '0:v', '-map', '1:a?', '-c:a', 'aac', '-b:a', '96k']
      : []
    await ffmpeg(['-y', '-f', 'rawvideo', '-pix_fmt', 'rgb24', '-s', `${W}x${H}`, '-r', String(CUADROS_POR_SEGUNDO), '-i', 'pipe:0',
      ...conSonido, '-t', String(total / CUADROS_POR_SEGUNDO),
      '-vf', 'scale=trunc(iw/2)*2:trunc(ih/2)*2', '-c:v', 'libx264', '-pix_fmt', 'yuv420p', '-preset', 'veryfast', '-crf', '26',
      '-movflags', '+faststart', salida], async (entrada) => {
      for (let k = 0; k < total; k++) {
        const lienzo = Buffer.from(fondo)
        for (const { capa, cuadros } of capas) {
          if (capa.tipo === 'color') mezclarColor(lienzo, capa)
          else pegar(lienzo, W, H, cuadros[k % cuadros.length], capa.x * W, capa.y * H)
        }
        if (!entrada.write(lienzo)) await new Promise((ok) => entrada.once('drain', ok))
      }
      entrada.end()
    })
    return await readFile(salida)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}

/** La versión en uso de una plantilla, o null. */
export function versionEnUso(config, idPlantilla) {
  const p = config.plantillas.find((x) => x.id === idPlantilla)
  return p ? p.versiones.find((v) => v.id === p.actual) || p.versiones[0] : null
}
