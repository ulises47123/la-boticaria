// El bot hace `import sharp from 'sharp'`. En Android no existe el sharp "nativo": se usa el de
// WebAssembly ("sharp-real", instalado con --cpu=wasm32), que hace todo igual salvo una cosa:
// no sabe dibujar texto (sharp({ text: ... })), que es lo que usa el sticker de texto (/s hola).
//
// Este archivo se pone en el lugar de sharp, le pasa todo al real y resuelve él ese único caso:
// convierte las letras en trazos con una fuente del teléfono y se los da a sharp como un dibujo
// SVG, que sí sabe leer. El resultado es el mismo tipo de imagen que daría el sharp de la PC.
import { existsSync, readFileSync } from 'node:fs'
import opentype from 'opentype.js'
import real from 'sharp-real'

const FUENTES = [
  process.env.BOT_FUENTE,
  '/system/fonts/Roboto-Bold.ttf', // Android hasta el 11
  '/system/fonts/SourceSansPro-Bold.ttf', // Android 12 en adelante
  '/system/fonts/NotoSans-Bold.ttf',
  '/system/fonts/NotoSerif-Bold.ttf',
  '/system/fonts/Roboto-Regular.ttf',
  '/system/fonts/DroidSans-Bold.ttf',
  'C:/Windows/Fonts/arialbd.ttf', // para probar en la PC
  '/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf',
].filter(Boolean)

let fuente = null
function cargarFuente() {
  if (fuente) return fuente
  for (const ruta of FUENTES) {
    if (!existsSync(ruta)) continue
    try {
      const datos = readFileSync(ruta)
      fuente = opentype.parse(datos.buffer.slice(datos.byteOffset, datos.byteOffset + datos.byteLength))
      return fuente
    } catch {}
  }
  throw new Error('En este teléfono no encontré una letra para escribir el sticker de texto.')
}

/** Saca las marcas (<span ...>) y deja el texto como lo escribió la persona. */
function textoPlano(marcado) {
  return String(marcado ?? '')
    .replace(/<[^>]*>/g, '')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&apos;/g, "'")
    .replace(/&amp;/g, '&')
}

const INTERLINEA = 1.18

/** Parte el texto en renglones que entren en el ancho, sin cortar palabras. null si no entra. */
function renglones(letra, texto, tamano, ancho) {
  const lineas = []
  for (const parrafo of texto.split('\n')) {
    let actual = ''
    for (const palabra of parrafo.split(' ').filter(Boolean)) {
      if (letra.getAdvanceWidth(palabra, tamano) > ancho) return null // una palabra sola no entra
      const prueba = actual ? `${actual} ${palabra}` : palabra
      if (letra.getAdvanceWidth(prueba, tamano) <= ancho) actual = prueba
      else {
        lineas.push(actual)
        actual = palabra
      }
    }
    lineas.push(actual)
  }
  return lineas
}

/** Dibujo SVG con el texto en blanco, lo más grande que entre en la caja (igual que hace sharp). */
function dibujoDeTexto({ text, width = 512, height = 512, align = 'centre' }) {
  const letra = cargarFuente()
  const texto = textoPlano(text).replace(/\r/g, '').trim()
  if (!texto) throw new Error('No hay texto para poner en el sticker.')
  const alto = (lineas, tamano) => Math.ceil(lineas.length * tamano * INTERLINEA)
  let menor = 6
  let mayor = Math.max(8, Math.floor(height))
  let mejor = null
  while (menor <= mayor) {
    const tamano = Math.floor((menor + mayor) / 2)
    const lineas = renglones(letra, texto, tamano, width)
    if (lineas && alto(lineas, tamano) <= height) {
      mejor = { tamano, lineas }
      menor = tamano + 1
    } else {
      mayor = tamano - 1
    }
  }
  if (!mejor) mejor = { tamano: 6, lineas: renglones(letra, texto, 6, 1e9) }
  const { tamano, lineas } = mejor
  const anchos = lineas.map((l) => letra.getAdvanceWidth(l, tamano))
  const anchoTotal = Math.max(1, Math.ceil(Math.max(...anchos)))
  const altoTotal = Math.max(1, alto(lineas, tamano))
  const renglon = tamano * INTERLINEA
  const subida = (letra.ascender / letra.unitsPerEm) * tamano
  const bajada = (-letra.descender / letra.unitsPerEm) * tamano
  const trazos = lineas
    .map((linea, i) => {
      const x = align === 'left' ? 0 : align === 'right' ? anchoTotal - anchos[i] : (anchoTotal - anchos[i]) / 2
      const y = i * renglon + (renglon - (subida + bajada)) / 2 + subida // línea de base del renglón
      return letra.getPath(linea, x, y, tamano).toPathData(2)
    })
    .join(' ')
  return Buffer.from(
    `<svg xmlns="http://www.w3.org/2000/svg" width="${anchoTotal}" height="${altoTotal}" viewBox="0 0 ${anchoTotal} ${altoTotal}"><path d="${trazos}" fill="#ffffff"/></svg>`,
  )
}

function sharp(entrada, opciones) {
  const esTexto = entrada && typeof entrada === 'object' && !Buffer.isBuffer(entrada) && !ArrayBuffer.isView(entrada) && entrada.text
  if (!esTexto) return real(entrada, opciones)
  return real(dibujoDeTexto(entrada.text), opciones)
}
// lo demás (sharp.format, sharp.versions, sharp.cache...) es lo del real
Object.setPrototypeOf(sharp, real)

// El sharp de WebAssembly entrega imágenes corruptas (colores corridos, rayas) cuando tiene que
// agrandar su memoria en medio de un trabajo. Pasa la primera vez que se procesa algo grande. Para
// que no le toque a un sticker ni a un efecto, apenas arranca se hace un trabajo grande de prueba
// que deja la memoria agrandada. El bot espera a `sharp.listo` antes de conectarse a WhatsApp.
async function calentar() {
  const lado = Number(process.env.BOT_SHARP_CALENTAR || 1400)
  if (!lado) return
  const crudo = Buffer.alloc(lado * lado * 4, 128)
  const png = await real(crudo, { raw: { width: lado, height: lado, channels: 4 } })
    .resize(Math.round(lado * 0.7), Math.round(lado * 0.6), { fit: 'fill' })
    .png({ compressionLevel: 1 })
    .toBuffer()
  await real(Buffer.from(png)).rotate(15, { background: { r: 0, g: 0, b: 0, alpha: 0 } }).raw().toBuffer()
}
sharp.listo = calentar().catch(() => {})

export default sharp
