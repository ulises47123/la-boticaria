// GIF para los comandos de interacción (/abrazar @alguien) y para /gif.
//
// WhatsApp no muestra los .gif animados: hay que mandarlos como un video corto sin sonido con
// "gifPlayback", así que todo GIF se convierte a MP4 con ffmpeg antes de mandarlo.
//
// De dónde sale el GIF de una interacción, en este orden:
//   1. La categoría de reserva elegida en el panel (nekos.best: GIF de anime hechos para esto,
//      rápidos y sin clave). Se elige uno al azar entre 20 y se evita repetir los últimos.
//   2. La búsqueda escrita en el panel ("anime hug gif"), con el buscador BF en modo GIF.
//   3. Si nada funciona, el bot manda solo la frase (nunca se queda sin contestar).
import { execFile } from 'node:child_process'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { promisify } from 'node:util'
import ffmpegPath from 'ffmpeg-static'
import { bajarGif, buscarImagen } from './imagenes.js'

const correr = promisify(execFile)
const recientes = [] // direcciones de nekos.best mandadas hace poco
const MAX_RECIENTES = 60

/** GIF -> MP4 chico (máx. 480 px de ancho, 15 s, sin sonido), que WhatsApp reproduce en bucle. */
export async function gifAVideo(gif) {
  const carpeta = await mkdtemp(path.join(tmpdir(), 'gif-'))
  try {
    const entrada = path.join(carpeta, 'entrada.gif')
    const salida = path.join(carpeta, 'salida.mp4')
    await writeFile(entrada, gif)
    await correr(ffmpegPath, [
      '-y', '-i', entrada, '-t', '15', '-an', '-movflags', '+faststart', '-pix_fmt', 'yuv420p',
      '-vf', "fps=20,scale='trunc(min(480,iw)/2)*2':-2:flags=lanczos", '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '28',
      salida,
    ], { timeout: 90000 })
    return await readFile(salida)
  } finally {
    await rm(carpeta, { recursive: true, force: true }).catch(() => {})
  }
}

/** Un GIF al azar de una categoría de nekos.best, o null. */
async function deCategoria(categoria) {
  const respuesta = await fetch(`https://nekos.best/api/v2/${encodeURIComponent(categoria)}?amount=20`, {
    headers: { 'User-Agent': 'la-boticaria-bot' },
    signal: AbortSignal.timeout(12000),
  })
  if (!respuesta.ok) throw new Error(`nekos.best respondió ${respuesta.status}`)
  const datos = await respuesta.json()
  const lista = (datos.results || []).map((r) => r.url).filter((u) => /^https:\/\//.test(u || ''))
  if (!lista.length) return null
  const nuevos = lista.filter((u) => !recientes.includes(u))
  const elegido = (nuevos.length ? nuevos : lista)[Math.floor(Math.random() * (nuevos.length || lista.length))]
  recientes.push(elegido)
  if (recientes.length > MAX_RECIENTES) recientes.shift()
  return (await bajarGif(elegido)).buffer
}

/**
 * El video (MP4) para una interacción, o null si no se consiguió ninguno. `buscador`: los ajustes
 * del buscador BF (cantidad, memoria, filtro). Los problemas se juntan en `problemas`.
 */
export async function videoDeInteraccion({ categoria, busqueda }, buscador = {}, problemas = []) {
  const intentos = []
  if (categoria) intentos.push(['categoría', () => deCategoria(categoria)])
  if (busqueda) intentos.push(['búsqueda', async () => (await buscarImagen(busqueda, { ...buscador, tipo: 'gif' })).buffer])
  for (const [nombre, traer] of intentos) {
    try {
      const gif = await traer()
      if (gif) return await gifAVideo(gif)
    } catch (error) {
      problemas.push(`${nombre}: ${error?.message || error}`)
    }
  }
  return null
}
