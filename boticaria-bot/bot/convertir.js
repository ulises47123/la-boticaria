// Stickers -> imagen (PNG con transparencia, para .imagen) y detección de stickers animados.
import sharp from 'sharp'

/** Recorre los fragmentos RIFF del WebP y mira si hay un ANIM o ANMF (solo los animados los tienen). */
function tieneFragmentoAnimado(buffer) {
  if (buffer.length < 12 || buffer.toString('ascii', 0, 4) !== 'RIFF' || buffer.toString('ascii', 8, 12) !== 'WEBP') {
    return false
  }
  let i = 12
  while (i + 8 <= buffer.length) {
    const id = buffer.toString('ascii', i, i + 4)
    if (id === 'ANIM' || id === 'ANMF') return true
    const tamano = buffer.readUInt32LE(i + 4)
    i += 8 + tamano + (tamano % 2) // los fragmentos van alineados a 2 bytes
  }
  return false
}

/** Sticker animado si tiene el fragmento ANIM (o ANMF). No usa ffmpeg: alcanza con leer el WebP. */
export async function esStickerAnimado(webp) {
  return tieneFragmentoAnimado(Buffer.from(webp))
}

/**
 * Sticker -> PNG de máxima calidad con transparencia (lo que manda .imagen).
 * No aplana sobre blanco: el alfa del sticker sigue en el PNG. Si el sticker es animado, sale
 * solo el primer cuadro (sharp lee una página por defecto), también con transparencia.
 * La copia con Buffer.from evita quedarse con la ventana a la memoria de sharp (WebAssembly).
 */
export async function stickerAImagen(webp) {
  const png = Buffer.from(await sharp(webp).png({ compressionLevel: 9, adaptiveFiltering: true }).toBuffer())
  if (!png.length) throw new Error('No se pudo convertir el sticker en imagen.')
  const { format, width, height } = await sharp(png).metadata()
  if (format !== 'png' || !width || !height) throw new Error('La imagen del sticker salió dañada.')
  return { buffer: png, mimetype: 'image/png' }
}
