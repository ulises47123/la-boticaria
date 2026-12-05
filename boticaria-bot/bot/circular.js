// Video -> video circular de WhatsApp (ptv): cuadrado, recortado al centro, H.264 baseline y audio AAC.
import { execFile } from 'node:child_process'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { promisify } from 'node:util'
import ffmpegPath from 'ffmpeg-static'

const run = promisify(execFile)

export const LADO_CIRCULAR = 480
export const SEGUNDOS_CIRCULAR = 120
const FPS = 30

/** Lee la duración y si hay audio de la salida de ffmpeg -i (sin ffprobe). */
async function sondear(archivo) {
  let info = ''
  try {
    await run(ffmpegPath, ['-hide_banner', '-i', archivo], { windowsHide: true, timeout: 20000 })
  } catch (error) {
    info = String(error?.stderr || '') // ffmpeg -i sin salida siempre termina con error; lo que importa es el texto
  }
  const d = /Duration: (\d+):(\d+):(\d+(?:\.\d+)?)/.exec(info)
  const segundos = d ? Number(d[1]) * 3600 + Number(d[2]) * 60 + Number(d[3]) : 0
  return { segundos, audio: /Stream #\d+:\d+.*Audio:/.test(info) }
}

/**
 * Video (o GIF/webp animado) -> mp4 cuadrado de 480x480 para mandar como video circular.
 * Si pasa de 120 s, se corta (el resto se descarta). Devuelve el mp4 como Buffer.
 */
export async function aCircular(video) {
  const dir = await mkdtemp(path.join(tmpdir(), 'circular-'))
  const entrada = path.join(dir, 'entrada')
  const salida = path.join(dir, 'circular.mp4')
  try {
    await writeFile(entrada, video)
    const origen = await sondear(entrada)
    // el recorte es cuadrado y centrado: min(iw,ih) en los dos lados. Las comas van escapadas para ffmpeg.
    const filtro = `crop=min(iw\\,ih):min(iw\\,ih),scale=${LADO_CIRCULAR}:${LADO_CIRCULAR},fps=${FPS},format=yuv420p`
    const audio = origen.audio
      ? ['-map', '0:a:0', '-c:a', 'aac', '-b:a', '64k', '-ar', '44100', '-ac', '1']
      : ['-an']
    try {
      await run(
        ffmpegPath,
        ['-y', '-hide_banner', '-loglevel', 'error', '-i', entrada, '-t', String(SEGUNDOS_CIRCULAR),
          '-map', '0:v:0', '-vf', filtro,
          '-c:v', 'libx264', '-profile:v', 'baseline', '-level:v', '3.1', '-pix_fmt', 'yuv420p',
          '-preset', 'veryfast', '-crf', '26',
          ...audio,
          '-movflags', '+faststart', salida],
        { windowsHide: true, maxBuffer: 16 * 1024 * 1024 },
      )
    } catch (error) {
      throw new Error(`No se pudo armar el video circular: ${String(error?.stderr || error?.message || '').slice(-200)}`)
    }
    const mp4 = await readFile(salida)
    if (!mp4.length) throw new Error('El video circular salió vacío.')
    return mp4
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}
