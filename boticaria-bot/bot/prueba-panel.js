// Prueba sin WhatsApp de lo que se configura desde el panel: permisos, comandos propios,
// /bot, respuestas automáticas, alias, interacciones y efectos. Uso: node prueba-panel.js
// (desde la carpeta bot; en la PC poner BOT_FFMPEG apuntando a un ffmpeg)
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'

const carpeta = mkdtempSync(path.join(tmpdir(), 'boticaria-'))
process.env.BOT_SIN_CONEXION = '1'
process.env.BOT_CONFIG = path.join(carpeta, 'config.json')
process.env.BOT_MEDIOS = path.join(carpeta, 'medios')
process.env.BOT_BUSCADOR_MEMORIA = path.join(carpeta, 'memoria.json')

const { normalizar } = await import('./config.js')
const cfg = normalizar({
  usuarios: { admins: [{ numero: '5493882222222', nombre: 'Ana', permisos: ['apagar', 'grupos'] }] },
  comandos: { s: { alias: ['pegatina'] } },
  personalizados: [
    ...normalizar({}).personalizados,
    { id: 'p1', nombre: 'hola', tipo: 'respuesta', respuesta: { textos: ['Hola {autor}!'] } },
    { id: 'p2', nombre: 'secreto', tipo: 'respuesta', nivel: 'admin', respuesta: { textos: ['solo admins'] } },
  ],
  respuestas: [{ id: 'r1', nombre: 'saludo', disparador: { tipo: 'contiene', palabras: ['buen dia'] }, textos: ['Buen día {autor}'], espera: 0 }],
})
writeFileSync(process.env.BOT_CONFIG, JSON.stringify(cfg))

const sharp = (await import('sharp')).default
await sharp.listo
const bot = await import('./index.js')
const ajustes = await import('./ajustes.js')

const enviados = []
const foto = await sharp({ create: { width: 400, height: 400, channels: 3, background: '#3366cc' } }).jpeg().toBuffer()
const sock = {
  user: { id: '5493881111111:5@s.whatsapp.net' },
  sendMessage: async (chat, cuerpo) => {
    enviados.push({ chat, ...cuerpo })
    return { message: {} }
  },
  sendPresenceUpdate: async () => {},
  profilePictureUrl: async () => `data:image/jpeg;base64,${foto.toString('base64')}`,
  groupMetadata: async () => ({ subject: 'Grupo de prueba' }),
  signalRepository: { lidMapping: { getPNForLID: async () => null } },
}
bot.conexionDePrueba(sock)

let n = 0
const mensaje = (texto, { de = '5493884444444', grupo = '120363000@g.us', mencion = null, propio = false } = {}) => ({
  key: { id: `m${++n}`, remoteJid: grupo, participant: grupo ? `${de}@s.whatsapp.net` : undefined, fromMe: propio },
  pushName: 'Julián',
  messageTimestamp: Math.floor(Date.now() / 1000),
  message: mencion ? { extendedTextMessage: { text: texto, contextInfo: { mentionedJid: [mencion] } } } : { conversation: texto },
})
async function enviar(texto, opciones) {
  enviados.length = 0
  await bot.atender(sock, mensaje(texto, opciones))
  return [...enviados]
}

let fallas = 0
const revisar = (nombre, condicion, detalle = '') => {
  console.log(`${condicion ? 'bien ' : 'FALLA'} ${nombre}${condicion ? '' : ` ${detalle}`}`)
  if (!condicion) fallas++
}

let r = await enviar('/ayuda')
revisar('/ayuda muestra comandos propios y alias', /\/hola/.test(r[0]?.text) && /\/pegatina/.test(r[0]?.text) && !/\/secreto/.test(r[0]?.text) && !/\/bot/.test(r[0]?.text))
r = await enviar('/hola')
revisar('comando propio responde con {autor}', r[0]?.text === 'Hola Julián!', JSON.stringify(r))
r = await enviar('/secreto')
revisar('comando de admins avisa sin permiso', /administradores/.test(r[0]?.text || ''), JSON.stringify(r))
r = await enviar('/secreto', { de: '5493882222222' })
revisar('el admin sí puede', r[0]?.text === 'solo admins')
r = await enviar('buen dia gente')
revisar('respuesta automática', r[0]?.text === 'Buen día Julián', JSON.stringify(r))
r = await enviar('/comandoquenoexiste')
revisar('comando inexistente: silencio', r.length === 0)
r = await enviar('/pegatina')
revisar('alias de /s funciona', /Falta la foto/.test(r[0]?.text || ''), JSON.stringify(r))
r = await enviar('/bot pausar')
revisar('/bot pausar sin permiso: silencio para gente común', r.length === 0 || /permiso|administradores/.test(r[0]?.text || ''), JSON.stringify(r))
r = await enviar('/bot pausar', { de: '5493882222222' })
revisar('admin pausa el bot', /pausó/.test(r[0]?.text || '') && ajustes.config().general.activo === false, JSON.stringify(r))
r = await enviar('/hola')
revisar('pausado: no contesta a la gente', r.length === 0)
r = await enviar('/hola', { propio: true, de: '5493881111111' })
revisar('pausado: al dueño sí', r[0]?.text === 'Hola Julián!')
r = await enviar('/bot activar', { de: '5493882222222' })
revisar('admin reactiva', ajustes.config().general.activo === true)
r = await enviar('/bot grupo off', { de: '5493882222222' })
revisar('/bot grupo off', ajustes.config().grupos['120363000@g.us']?.activo === false && ajustes.config().grupos['120363000@g.us']?.nombre === 'Grupo de prueba', JSON.stringify(ajustes.config().grupos))
r = await enviar('/hola')
revisar('grupo apagado: silencio', r.length === 0)
r = await enviar('/hola', { grupo: '' , de: '5493884444444' })
revisar('en privado sigue andando', r[0]?.text === 'Hola Julián!', JSON.stringify(r))
await enviar('/bot grupo on', { de: '5493882222222' })
r = await enviar('/gey', { mencion: '5493885555555@s.whatsapp.net' })
revisar('/gey manda la foto con el efecto', Buffer.isBuffer(r[0]?.image) && r[0].image.length > 1000, JSON.stringify(r.map((x) => Object.keys(x))))
if (r[0]?.image) writeFileSync(path.join(carpeta, 'gey.jpg'), r[0].image)
r = await enviar('/abrazar', { mencion: '5493885555555@s.whatsapp.net' })
const conGif = Buffer.isBuffer(r[0]?.video) && r[0].gifPlayback
revisar('interacción con GIF y mención', (conGif || typeof r[0]?.text === 'string') && /Julián/.test(r[0]?.caption || r[0]?.text || '') && r[0]?.mentions?.[0] === '5493885555555@s.whatsapp.net', JSON.stringify(r.map((x) => ({ ...x, video: x.video?.length }))))
console.log(conGif ? '      (llegó con GIF)' : '      (sin GIF: solo la frase)')
r = await enviar('/abrazar')
revisar('interacción sin mención usa la frase sola', /abraz/.test(r[0]?.caption || r[0]?.text || ''), JSON.stringify(r.map((x) => ({ ...x, video: x.video?.length }))))
ajustes.cambiar([{ ruta: 'modulos.interacciones', valor: false }])
r = await enviar('/abrazar', { mencion: '5493885555555@s.whatsapp.net' })
revisar('módulo apagado avisa', /apagado/.test(r[0]?.text || ''), JSON.stringify(r))

rmSync(carpeta, { recursive: true, force: true })
console.log(fallas ? `\n${fallas} pruebas fallaron` : '\nTodo bien')
process.exit(fallas ? 1 : 0)
