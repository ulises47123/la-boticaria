// Descargas de YouTube con yt-dlp. Todo se baja a una carpeta temporal que se borra al terminar.
import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdtemp, readFile, rm, stat } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import ffmpegPath from 'ffmpeg-static'

const AQUI = path.dirname(fileURLToPath(import.meta.url))
const YTDLP = existsSync(path.join(AQUI, 'bin', 'yt-dlp.exe')) ? path.join(AQUI, 'bin', 'yt-dlp.exe') : 'yt-dlp'

export const LIMITES = {
  minutosVideo: 10,
  minutosMusica: 20,
  minutosEnlace: 20, // /ins: video de cualquier página
  megasMax: 90, // por encima de esto WhatsApp suele rechazar el archivo
}

const RESULTADOS_BUSQUEDA = 8

const SITIOS = new Set(['youtube.com', 'www.youtube.com', 'm.youtube.com', 'music.youtube.com', 'youtu.be'])

/** Direcciones de la propia PC o de la red de casa: /ins no debe poder pedirlas. */
function esDireccionLocal(host) {
  const h = host.toLowerCase().replace(/^\[|\]$/g, '')
  if (h === 'localhost' || h.endsWith('.local') || h.endsWith('.lan') || h.endsWith('.internal') || !h.includes('.')) {
    return !/^[0-9a-f:]+$/.test(h) || h === '::1' || /^f[cde]/.test(h) // nombres sin punto, ::1, fc00::/7, fe80::/10
  }
  const m = h.match(/^(\d+)\.(\d+)\.(\d+)\.(\d+)$/)
  if (!m) return false
  const [a, b] = [Number(m[1]), Number(m[2])]
  return a === 0 || a === 10 || a === 127 || (a === 169 && b === 254) || (a === 172 && b >= 16 && b <= 31) ||
    (a === 192 && b === 168) || (a === 100 && b >= 64 && b <= 127)
}

/** Convierte lo que escribió la persona en algo seguro para yt-dlp: un enlace permitido o una búsqueda. */
function destino(texto, tipo) {
  const limpio = texto.trim()
  const esEnlace = tipo === 'enlace'
  if (!limpio) {
    throw new Error(
      esEnlace
        ? 'Falta el enlace. Ejemplo: /ins https://www.instagram.com/reel/...'
        : 'Falta el enlace o el nombre. Ejemplo: /youtube-m nombre de la canción',
    )
  }
  if (/^https?:\/\//i.test(limpio)) {
    let url
    try {
      url = new URL(limpio.split(/\s+/)[0])
    } catch {
      throw new Error('Ese enlace no es válido.')
    }
    if (esEnlace) {
      // /ins acepta cualquier página de Internet, pero no direcciones de la PC ni de la red de casa
      if (esDireccionLocal(url.hostname)) throw new Error('Ese enlace no es de una página de Internet.')
    } else if (!SITIOS.has(url.hostname.toLowerCase())) {
      throw new Error('Solo acepto enlaces de YouTube. Para otras páginas usá /ins.')
    }
    return url.toString()
  }
  if (esEnlace) throw new Error('Con /ins tenés que pegar el enlace del video.')
  // Se piden varios resultados: si el primero es muy largo o es un directo, se usa el siguiente que sirva.
  return `ytsearch${RESULTADOS_BUSQUEDA}:${limpio.slice(0, 120)}`
}

/** Las descargas van de a una, para no saturar la PC. */
let cola = Promise.resolve()
let enCurso = 0 // descargas en la cola, contando la que se está bajando
function enCola(tarea) {
  enCurso++
  const resultado = cola.then(tarea, tarea).finally(() => enCurso--)
  cola = resultado.catch(() => {})
  return resultado
}

// Las líneas de progreso de yt-dlp llevan esta marca para separarlas de la respuesta de --print.
// El título va como JSON ("j"): sale todo en ASCII ("Español"). Es que en Windows el progreso no
// respeta --encoding y la ñ llegaba rota, aunque el --print del final sí venga bien.
const MARCA = '@@BOTICARIA@@'
const PLANTILLAS_PROGRESO = [
  '--progress-template',
  `download:${MARCA}\tbajando\t%(progress.status)s\t%(progress.downloaded_bytes)s\t%(progress.total_bytes)s\t%(progress.total_bytes_estimate)s\t%(info.title)j`,
  '--progress-template',
  `postprocess:${MARCA}\tproceso\t%(progress.status)s\t%(progress.postprocessor)s`,
]

const numero = (s) => (/^\d+(\.\d+)?$/.test(s || '') ? Number(s) : 0) // yt-dlp escribe "NA" si no lo sabe
const deJson = (s) => {
  try {
    const t = JSON.parse(s)
    return typeof t === 'string' ? t.trim() : ''
  } catch {
    return '' // "NA": la página no informó el título
  }
}

/**
 * Lee una línea de progreso de yt-dlp (ver PLANTILLAS_PROGRESO). Devuelve null si no es de progreso.
 *   { etapa: 'descargando', estado, bajado, total, porcentaje, titulo }   porcentaje = null si no se sabe el tamaño
 *   { etapa: 'convirtiendo', estado, paso }                                paso: ExtractAudio, Merger, ...
 */
export function leerProgreso(linea) {
  if (!String(linea).startsWith(MARCA)) return null
  const partes = String(linea).replace(/\r$/, '').split('\t')
  if (partes[1] === 'bajando') {
    const bajado = numero(partes[3])
    const total = numero(partes[4]) || numero(partes[5]) // el tamaño exacto o, si no, el estimado
    const porcentaje = total ? Math.min(100, Math.floor((bajado / total) * 100)) : null
    return { etapa: 'descargando', estado: partes[2], bajado, total, porcentaje, titulo: deJson(partes.slice(6).join('\t')) }
  }
  if (partes[1] === 'proceso') return { etapa: 'convirtiendo', estado: partes[2], paso: partes[3] || '' }
  return null
}

/**
 * Corre yt-dlp y va pasando cada renglón de progreso a alLinea mientras descarga.
 * Se comporta como execFile: si termina con error, la promesa falla con { code, stdout, stderr }.
 * stdout y stderr vuelven sin los renglones de progreso.
 */
function correrYtdlp(args, alLinea, { timeout, maxBuffer }) {
  return new Promise((ok, falla) => {
    const hijo = spawn(YTDLP, args, { windowsHide: true })
    const salida = { stdout: '', stderr: '' }
    let pasado = false // escribió más de maxBuffer
    let porTiempo = false // pasó el tiempo límite
    const leer = (nombre) => {
      let resto = ''
      const flujo = hijo[nombre]
      flujo.setEncoding('utf8')
      flujo.on('data', (trozo) => {
        const lineas = (resto + trozo).split('\n')
        resto = lineas.pop()
        for (const l of lineas) guardar(nombre, l)
      })
      flujo.on('end', () => {
        if (resto) guardar(nombre, resto)
        resto = ''
      })
    }
    const guardar = (nombre, linea) => {
      if (linea.startsWith(MARCA)) return alLinea(linea)
      salida[nombre] += `${linea}\n`
      if (salida[nombre].length > maxBuffer) {
        pasado = true
        hijo.kill()
      }
    }
    leer('stdout')
    leer('stderr')
    const reloj = setTimeout(() => {
      porTiempo = true
      hijo.kill()
    }, timeout)
    hijo.on('error', (e) => {
      clearTimeout(reloj)
      falla(Object.assign(e, salida))
    })
    hijo.on('close', (code, signal) => {
      clearTimeout(reloj)
      if (code === 0) return ok(salida)
      const motivo = pasado ? 'yt-dlp escribió demasiado.' : porTiempo ? 'yt-dlp tardó demasiado y se cortó.' : `yt-dlp terminó con código ${code}`
      falla(Object.assign(new Error(motivo), { code, signal, porTiempo }, salida))
    })
  })
}

/**
 * Descarga un video de YouTube (tipo 'video'), solo el audio (tipo 'musica', m4a), el audio en MP3
 * (tipo 'mp3') o el video de cualquier página que yt-dlp soporte (tipo 'enlace').
 * Devuelve { buffer, titulo, segundos, extension }. No deja ningún archivo en el disco.
 *
 * alProgreso (opcional) recibe cómo va: { etapa: 'esperando' } si hay otra descarga antes,
 * { etapa: 'buscando' }, después lo de leerProgreso() y, si el video viene en varias partes
 * (imagen y sonido por separado), `parte` cuenta en cuál va. Si alProgreso falla, la descarga sigue igual.
 */
export function descargar(texto, tipo, { alProgreso } = {}) {
  const objetivo = destino(texto, tipo)
  const avisar = (p) => {
    try {
      alProgreso?.(p)
    } catch {}
  }
  if (enCurso > 0) avisar({ etapa: 'esperando' })
  return enCola(async () => {
    avisar({ etapa: 'buscando' })
    let parte = 1
    let terminadas = 0
    let delVideo = '' // en una búsqueda, si un resultado no sirve se pasa al siguiente: las partes se cuentan de nuevo
    const alLinea = (linea) => {
      const p = leerProgreso(linea)
      if (!p) return
      if (p.etapa === 'descargando') {
        if (p.titulo !== delVideo) {
          delVideo = p.titulo
          terminadas = 0
        }
        if (p.estado === 'finished') terminadas++
        else parte = terminadas + 1 // imagen y sonido se bajan por separado: cada uno empieza de 0 %
        avisar({ ...p, parte })
      } else avisar(p)
    }
    const dir = await mkdtemp(path.join(tmpdir(), 'yt-'))
    try {
      const minutos =
        tipo === 'enlace' ? LIMITES.minutosEnlace : tipo === 'video' ? LIMITES.minutosVideo : LIMITES.minutosMusica
      const FORMATOS = {
        musica: ['-f', 'ba[ext=m4a]/ba', '-x', '--audio-format', 'm4a'],
        mp3: ['-f', 'ba', '-x', '--audio-format', 'mp3', '--audio-quality', '4'],
        video: ['-f', 'bv*[height<=480][ext=mp4]+ba[ext=m4a]/b[height<=480][ext=mp4]/b[height<=480]/b',
          '--merge-output-format', 'mp4'],
        // "formato universal": MP4 con video H.264 y audio AAC, que se reproduce en cualquier equipo
        // Se prefiere 480p para que un video de 20 minutos entre en el límite de tamaño.
        enlace: ['-S', 'vcodec:h264,acodec:m4a,res:480', '--merge-output-format', 'mp4', '--remux-video', 'mp4'],
      }
      const formato = FORMATOS[tipo] || FORMATOS.video
      const args = [
        '--no-playlist', '--no-warnings', '--restrict-filenames',
        // --print calla todo, también el progreso: --progress lo vuelve a mostrar, un renglón por vez
        '--progress', '--newline', ...PLANTILLAS_PROGRESO,
        '--js-runtimes', 'node',
        '--encoding', 'utf-8', // sin esto, en Windows los títulos con ñ o acentos llegan rotos ("Espa�ol")
        '--ffmpeg-location', ffmpegPath,
        // "duration<=?N": también deja pasar cuando el sitio no informa la duración (pasa en Instagram)
        '--match-filter', `duration<=?${minutos * 60} & !is_live`,
        '--max-filesize', `${LIMITES.megasMax}M`,
        '--max-downloads', '1', // en una búsqueda, se queda con el primer resultado que pasa los filtros
        ...formato,
        '-P', dir, '-o', '%(id)s.%(ext)s',
        '--print', 'after_move:%(title)s\t%(duration)s\t%(filepath)s',
        '--', objetivo,
      ]
      let stdout
      let fallo = null
      try {
        ;({ stdout } = await correrYtdlp(args, alLinea, { timeout: 10 * 60 * 1000, maxBuffer: 8 * 1024 * 1024 }))
      } catch (e) {
        // yt-dlp termina con código 101 al llegar a --max-downloads: no es un error si ya descargó algo
        if (e.code === 101 && String(e.stdout || '').trim()) stdout = e.stdout
        else fallo = e
      }
      if (fallo) {
        const e = fallo
        if (e.porTiempo) throw new Error('La descarga tardó demasiado y se cortó.')
        const detalle = String(e.stderr || e.message || '').split('\n').find((l) => l.includes('ERROR')) || ''
        if (tipo === 'enlace' && /login|log in|cookies|rate.?limit|not available|empty media|private/i.test(detalle)) {
          throw new Error('La página no dejó bajarlo: el video es privado, pide iniciar sesión o bloqueó la descarga por ahora.')
        }
        if (tipo === 'enlace' && /no video formats|there is no video|unsupported url/i.test(detalle)) {
          throw new Error('No encontré ningún video en ese enlace.')
        }
        if (/file is larger than max-filesize/i.test(detalle)) {
          throw new Error(`El video pesa más de ${LIMITES.megasMax} MB, no lo puedo mandar.`)
        }
        throw new Error(detalle.replace(/^ERROR:\s*/, '').slice(0, 200) || 'yt-dlp no pudo descargarlo.')
      }
      const linea = String(stdout || '').trim().split('\n').filter(Boolean).pop()
      if (!linea) {
        throw new Error(
          objetivo.startsWith('ytsearch')
            ? `No encontré ningún resultado de menos de ${minutos} minutos. Probá con más palabras, por ejemplo el nombre y el artista.`
            : `No se descargó: es un directo o dura más de ${minutos} minutos.`,
        )
      }
      const [titulo, segundos, archivo] = linea.split('\t').map((s) => s.trim())
      // segundo control, por si la página no informaba la duración antes de descargar
      if (Number(segundos) > minutos * 60) throw new Error(`El video dura más de ${minutos} minutos.`)
      const info = await stat(archivo)
      if (info.size > LIMITES.megasMax * 1024 * 1024) {
        throw new Error(`El archivo pesa más de ${LIMITES.megasMax} MB, no lo puedo mandar.`)
      }
      return { buffer: await readFile(archivo), titulo, segundos: Number(segundos) || 0, extension: path.extname(archivo).slice(1) }
    } finally {
      await rm(dir, { recursive: true, force: true }) // los archivos son solo temporales
    }
  })
}
