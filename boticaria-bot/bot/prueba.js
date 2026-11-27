// Prueba sin WhatsApp: genera una imagen y un video de ejemplo y los convierte a sticker.
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import ffmpegPath from 'ffmpeg-static'
import { generateWAMessageContent } from 'plogme'
import sharp from 'sharp'
import { audioDelVideo, barrasNegras, primerCuadro, stickerAnimado, stickerAnimadoConSonido, stickerEstatico, stickerTexto } from './sticker.js'

mkdirSync('prueba', { recursive: true })

const foto = await sharp({ create: { width: 1200, height: 700, channels: 3, background: '#22d3ee' } }).jpeg().toBuffer()
const s1 = await stickerEstatico(foto)
writeFileSync('prueba/estatico.webp', s1)

execFileSync(ffmpegPath, ['-y', '-f', 'lavfi', '-i', 'testsrc=duration=8:size=640x360:rate=30', '-pix_fmt', 'yuv420p', 'prueba/video.mp4'], { stdio: 'ignore' })
const video = readFileSync('prueba/video.mp4')
const s2 = await stickerAnimado(video)
writeFileSync('prueba/animado.webp', s2)
const s3 = await stickerEstatico(await primerCuadro(video))
writeFileSync('prueba/cuadro.webp', s3)

execFileSync(ffmpegPath, ['-y', '-f', 'lavfi', '-i', 'testsrc=duration=3:size=640x360:rate=15', '-f', 'lavfi', '-i', 'sine=frequency=440:duration=3', '-c:v', 'libx264', '-pix_fmt', 'yuv420p', '-c:a', 'aac', '-shortest', 'prueba/video-audio.mp4'], { stdio: 'ignore' })
execFileSync(ffmpegPath, ['-y', '-f', 'lavfi', '-i', 'testsrc=duration=3:size=640x360:rate=15', '-f', 'lavfi', '-i', 'sine=frequency=440:duration=3', '-vf', 'pad=640:480:0:60:black', '-c:v', 'libx264', '-pix_fmt', 'yuv420p', '-c:a', 'aac', '-shortest', 'prueba/video-barras.mp4'], { stdio: 'ignore' })
const recorte = await barrasNegras(readFileSync('prueba/video-barras.mp4'))
const mRecorte = recorte.match(/crop=iw\*([\d.]+):ih\*([\d.]+):iw\*([\d.]+):ih\*([\d.]+)/)
const bienRecorte = Boolean(mRecorte) && Number(mRecorte[2]) < 0.8 && Number(mRecorte[4]) > 0.05 && !(await barrasNegras(readFileSync('prueba/video-audio.mp4')))
console.log(bienRecorte ? '/sa detecta y recorta las barras negras del video' : `FALTA /sa recorte: ${JSON.stringify({ recorte })}`)
if (!bienRecorte) process.exitCode = 1
const conAudio = await stickerAnimadoConSonido(readFileSync('prueba/video-barras.mp4'))
writeFileSync('prueba/animado-sonoro.webp', conAudio.sticker)
writeFileSync('prueba/audio-sonoro.ogg', conAudio.audio)
let infoAudio = ''
try {
  execFileSync(ffmpegPath, ['-i', 'prueba/audio-sonoro.ogg'], { stdio: ['ignore', 'pipe', 'pipe'] })
} catch (e) {
  infoAudio = String(e.stderr || '')
}
const bienAudio = /Audio: opus/i.test(infoAudio) && conAudio.audio.length > 0 && conAudio.audio.length <= 100 * 1024
const bienTamano = conAudio.sticker.length <= 1000 * 1024
const sinAudio = await audioDelVideo(video).then(() => false, (e) => /no tiene audio/i.test(e.message))
const preparado = await generateWAMessageContent({ sticker: conAudio.sticker, stickerAudio: conAudio.audio }, { upload: async () => ({ url: 'https://mmg.whatsapp.net/mms/image/fake' }) })
const bienAdjunto = Boolean(preparado.stickerMessage?.audioMessage) && preparado.stickerMessage.audioMessage.mimetype === 'audio/ogg; codecs=opus'
console.log(bienAudio && bienTamano && sinAudio && bienAdjunto ? '/sa genera WebP animado y Ogg/Opus mono, adjunto al sticker' : `FALLA /sa audio: ${JSON.stringify({ bienAudio, bienTamano, sinAudio, bienAdjunto, infoAudio: infoAudio.slice(0, 300) })}`)
if (!(bienAudio && bienTamano && sinAudio && bienAdjunto)) process.exitCode = 1
execFileSync(ffmpegPath, ['-y', '-f', 'lavfi', '-i', 'testsrc=duration=12:size=640x360:rate=30', '-f', 'lavfi', '-i', 'sine=frequency=440:duration=12', '-c:v', 'libx264', '-pix_fmt', 'yuv420p', '-c:a', 'aac', '-shortest', 'prueba/video-12s.mp4'], { stdio: 'ignore' })
const largo = await stickerAnimadoConSonido(readFileSync('prueba/video-12s.mp4'))
const mLargo = await sharp(largo.sticker, { animated: true }).metadata()
const duracionLargo = (mLargo.delay || []).reduce((s, d) => s + d, 0) / 1000
const bienLargo = duracionLargo >= 11.5 && largo.sticker.length <= 1000 * 1024 && largo.audio.length <= 100 * 1024
console.log(bienLargo ? '/sa mantiene 12 s y sigue entrando en el tamaño' : `FALLA /sa largo: ${JSON.stringify({ duracionLargo, webp: largo.sticker.length, audio: largo.audio.length })}`)
if (!bienLargo) process.exitCode = 1

const s4 = await stickerTexto('hola')
writeFileSync('prueba/texto-corto.webp', s4)
writeFileSync('prueba/texto-palabra.webp', await stickerTexto('Otorrinolaringologicamente no'))
const s5 = await stickerTexto('Este es un texto bastante más largo, con <signos> & varios renglones\npara ver cómo se acomoda solo dentro del sticker')
writeFileSync('prueba/texto-largo.webp', s5)

for (const [nombre, buf] of [['estatico', s1], ['animado', s2], ['animado-sonoro', conAudio.sticker], ['cuadro', s3], ['texto-corto', s4], ['texto-largo', s5]]) {
  const meta = await sharp(buf, { animated: true }).metadata()
  console.log(nombre, `${(buf.length / 1024).toFixed(0)} KB`, `${meta.width}x${meta.pageHeight || meta.height}`, `cuadros=${meta.pages || 1}`, `alpha=${meta.hasAlpha}`, `exif=${Boolean(meta.exif)}`)
}

// Mensajes del bot: se muestran tal cual salen y se controla que no quede ningún emoji.
process.env.BOT_SIN_CONEXION = '1'
const { AYUDA, CMD_STICKER, CMD_STICKER_AUDIO, comandoReciente, destinoFoto, elegirGrupo, enviarSticker, esSesionCerrada, grupoDe, resolverChat } = await import('./index.js')
const citando = { extendedTextMessage: { contextInfo: { participant: '111@s.whatsapp.net' } } }
const mencion = { extendedTextMessage: { contextInfo: { participant: '111@s.whatsapp.net', mentionedJid: ['222@s.whatsapp.net'] } } }
const casosFoto = [
  [destinoFoto(mencion, 'g@g.us'), '222@s.whatsapp.net'],
  [destinoFoto(citando, 'g@g.us'), '111@s.whatsapp.net'],
  [destinoFoto({}, 'g@g.us', '+54 9 11 2233-4455'), '5491122334455@s.whatsapp.net'],
  [destinoFoto({}, '333@s.whatsapp.net'), '333@s.whatsapp.net'],
]
const malFoto = casosFoto.filter(([sale, espera]) => sale !== espera)
console.log(malFoto.length ? `FALLA /foto: ${JSON.stringify(malFoto)}` : '/foto elige bien a la persona')
if (malFoto.length) process.exitCode = 1
const sockLid = { signalRepository: { lidMapping: { getPNForLID: async (jid) => jid === '123@lid' ? '5491112345678@s.whatsapp.net' : null } } }
const bienChat = await resolverChat(sockLid, { key: { remoteJid: '123@lid' } }) === '5491112345678@s.whatsapp.net' && await resolverChat(sockLid, { key: { remoteJid: 'g@g.us' } }) === 'g@g.us'
console.log(bienChat ? 'respuestas van al número, no al @lid' : 'FALTA resolver @lid')
if (!bienChat) process.exitCode = 1
const bienCmd = CMD_STICKER_AUDIO.test('/sa') && CMD_STICKER_AUDIO.test('/sticker-audio') && !CMD_STICKER_AUDIO.test('/s video') && !CMD_STICKER.test('/sa') && AYUDA.includes('/sa') && AYUDA.includes('@crysnovax/baileys')
console.log(bienCmd ? '/sa no se confunde con /s y aparece en la ayuda' : 'FALLA /sa: el comando o la ayuda')
if (!bienCmd) process.exitCode = 1
const bien405 = esSesionCerrada(405) && esSesionCerrada(401) && esSesionCerrada(411) && !esSesionCerrada(503)
console.log(bien405 ? '405/401/411 cortan la reconexión; 503 reintenta' : 'FALLA reconexión: códigos de sesión')
if (!bien405) process.exitCode = 1
const mensajeVideo = (id, sha) => ({
  key: { id, remoteJid: '1@s.whatsapp.net' },
  messageTimestamp: 1000,
  message: { videoMessage: { fileSha256: Buffer.from(sha) } },
})
const repetidos = [
  { m: mensajeVideo('a', 'mismo'), tipo: 'video', seg: 1000, visto: Date.now() },
  { m: mensajeVideo('b', 'mismo'), tipo: 'video', seg: 1000, visto: Date.now() },
  { m: mensajeVideo('c', 'mismo'), tipo: 'video', seg: 1000, visto: Date.now() },
]
const unico = grupoDe({ tipo: 'video', mensaje: mensajeVideo('a', 'mismo') }, repetidos)
const dos = grupoDe({ tipo: 'video', mensaje: mensajeVideo('a', 'mismo') }, [
  ...repetidos,
  { m: mensajeVideo('d', 'otro'), tipo: 'video', seg: 1000, visto: Date.now() },
])
const bienAlbum = unico.length === 1 && dos.length === 2
console.log(bienAlbum ? '/sa no repite el mismo video adjunto' : `FALLA álbum: ${unico.length}/${dos.length}`)
if (!bienAlbum) process.exitCode = 1
const cuatro = ['a', 'b', 'c', 'd'].map((s) => ({ m: mensajeVideo(s, s), tipo: 'video', seg: 1000, visto: Date.now() }))
const baseCuatro = { tipo: 'video', mensaje: mensajeVideo('a', 'a') }
const bienUnVideo = elegirGrupo(baseCuatro, true, cuatro).length === 1 && elegirGrupo(baseCuatro, false, cuatro).length === 4
console.log(bienUnVideo ? '/sa hace un sticker por video, no cuatro' : 'FALLA /sa: agrupó varios videos')
if (!bienUnVideo) process.exitCode = 1
const mViejo = mensajeVideo('z', 'hash-unico-comando')
const medioViejo = { tipo: 'video', mensaje: mViejo }
const t = Date.now()
const bienDedupe = !comandoReciente(mViejo, medioViejo, true, t) && comandoReciente(mViejo, medioViejo, true, t + 1000) && !comandoReciente(mViejo, medioViejo, true, t + 25000)
console.log(bienDedupe ? 'comandos duplicados se ignoran' : 'FALLA dedupe de comandos')
if (!bienDedupe) process.exitCode = 1
const enviados = []
await enviarSticker(async (cuerpo) => { enviados.push(cuerpo); return { message: { stickerMessage: {} } } }, s2, conAudio.audio)
const cae = enviados.length === 3 && enviados[0].stickerAudio === conAudio.audio && enviados[1].audio === conAudio.audio && /audio aparte/.test(enviados[2].text)
const enviadosOk = []
await enviarSticker(async (cuerpo) => { enviadosOk.push(cuerpo); return { message: { stickerMessage: { audioMessage: {} } } } }, s2, conAudio.audio)
const noCae = enviadosOk.length === 1 && Boolean(enviadosOk[0].stickerAudio)
console.log(cae && noCae ? '/sa adjunta el audio y cae a sticker + audio si no se adjunta' : `FALLA /sa fallback: ${JSON.stringify({ cae, noCae })}`)
if (!(cae && noCae)) process.exitCode = 1
// /bf: se controla que se saquen bien las direcciones y que, si la primera no baja, pase a la siguiente.
const { primeraImagen, resultadosDeBing } = await import('./imagenes.js')
const htmlBing =
  '<a class="iusc" m="{&quot;murl&quot;:&quot;https://a.com/1.jpg?x=1&amp;y=2&quot;,&quot;turl&quot;:&quot;https://tse1.mm.bing.net/th/id/OIP.abc?pid=15.1&quot;,&quot;t&quot;:&quot;Título&quot;}"></a>' +
  '<a m="{&quot;murl&quot;:&quot;https://b.com/2.png&quot;}"></a>'
const sacadas = resultadosDeBing(htmlBing)
const bienBing =
  sacadas.length === 2 &&
  sacadas[0].url === 'https://a.com/1.jpg?x=1&y=2' &&
  sacadas[0].mini === 'https://tse1.mm.bing.net/th/id/OIP.abc?pid=15.1' &&
  sacadas[1].url === 'https://b.com/2.png' &&
  sacadas[1].mini === null
const fotoBf = `data:image/jpeg;base64,${foto.toString('base64')}`
const rBf = await primeraImagen('algo', [
  ['Roto', async () => { throw new Error('caído') }],
  ['Simulado', async () => ['http://127.0.0.1:9/no-existe.jpg', fotoBf]],
])
const bienBf = bienBing && rBf.buscador === 'Simulado' && rBf.mimetype === 'image/jpeg' && rBf.buffer.length > 1000
const sinPedido = await primeraImagen('   ', []).then(() => false, () => true)
// si la original no baja, manda la miniatura del MISMO resultado; un buscador sin configurar (null) no figura como error
const ROTA = 'http://127.0.0.1:9/rota.jpg'
const conMini = await primeraImagen('repuesto', [
  ['SinClave', async () => null],
  ['Simulado', async () => [{ url: ROTA, mini: fotoBf }]],
])
const errorClaro = await primeraImagen('nada', [
  ['SinClave', async () => null],
  ['Simulado', async () => [{ url: ROTA, mini: null }]],
]).then(() => '', (e) => e.message)
const bienMini = conMini.miniatura === true && conMini.url === ROTA && !/SinClave/.test(errorClaro) && /no se pudo bajar/.test(errorClaro)
console.log(bienMini ? '/bf usa la miniatura si la original falla y explica bien el error' : `FALLA /bf repuesto: ${JSON.stringify({ mini: conMini.miniatura, errorClaro })}`)
if (!bienMini) process.exitCode = 1
// pedir lo mismo varias veces no repite hasta agotar los resultados, y el orden es al azar
const colores = ['#ef4444', '#22c55e', '#3b82f6', '#eab308', '#a855f7', '#f97316']
const seisFotos = []
for (const background of colores) {
  const jpg = await sharp({ create: { width: 300, height: 300, channels: 3, background } }).jpeg().toBuffer()
  seisFotos.push(`data:image/jpeg;base64,${jpg.toString('base64')}`)
}
const simulado = [['Simulado', async () => seisFotos]]
const ordenes = new Set()
let sinRepetir = true
for (let ronda = 0; ronda < 5; ronda++) {
  const salieron = []
  // se alternan mayúsculas y espacios: tiene que contar como la misma búsqueda
  for (let i = 0; i < seisFotos.length; i++) salieron.push(seisFotos.indexOf((await primeraImagen(i % 2 ? 'Auto ' : 'auto', simulado)).url))
  if (new Set(salieron).size !== seisFotos.length) sinRepetir = false
  ordenes.add(salieron.join(''))
}
const variaBf = sinRepetir && ordenes.size > 1
console.log(variaBf ? '/bf elige al azar y no repite la imagen al pedir lo mismo' : `FALLA /bf azar: ${JSON.stringify({ sinRepetir, ordenes: [...ordenes] })}`)
if (!variaBf) process.exitCode = 1
console.log(bienBf && sinPedido ? '/bf saca las direcciones y pasa a la siguiente si una falla' : `FALLA /bf: ${JSON.stringify({ sacadas, buscador: rBf.buscador, sinPedido })}`)
if (!(bienBf && sinPedido)) process.exitCode = 1
const { bloque, cita, codigo, cursiva, lista, negrita, numerada, tachado } = await import('./formato.js')
const muestras = [
  AYUDA,
  negrita('Título con *asteriscos* y _guiones_'),
  cursiva('cursiva'),
  tachado('tachado'),
  codigo('codigo'),
  bloque('bloque\nde dos renglones'),
  lista(['uno', 'dos']),
  numerada(['uno', 'dos']),
  cita('cita\nde dos renglones'),
]
console.log('\n' + muestras.join('\n\n'))
const conEmoji = muestras.filter((t) => /\p{Extended_Pictographic}/u.test(t))
console.log(conEmoji.length ? `\nFALLA: ${conEmoji.length} mensajes con emojis` : '\nSin emojis: bien')
if (conEmoji.length) process.exitCode = 1
