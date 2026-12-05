// Bot de WhatsApp de la boticaria: stickers, descargas, buscador, juegos, interacciones,
// efectos de fotos, respuestas automáticas y comandos propios.
// Motor WhatsApp: @crysnovax/baileys by Crysnovax (https://github.com/crysnovax/bailey).
//
// Casi todo se configura desde el panel de la app (ver config.js): qué comandos y módulos están
// prendidos, quién puede usar cada cosa, en qué grupos, en qué horario, los comandos propios, los
// efectos y las respuestas automáticas. La config llega por ajustes.js y se aplica sin reiniciar.
import makeWASocket, {
  DisconnectReason,
  downloadMediaMessage,
  normalizeMessageContent,
  useMultiFileAuthState,
} from 'plogme'
import { appendFileSync, readFileSync, renameSync, statSync } from 'node:fs'
import { format } from 'node:util'
import pino from 'pino'
import qrcode from 'qrcode-terminal'
import sharp from 'sharp'
import { anotar, atender as atenderPedido, cambiar, conocer, config } from './ajustes.js'
import { COMANDOS, MODULOS, PERMISOS_ADMIN, TIPOS_BUSQUEDA, buscarComando, limpiarNombreComando, normalizar, palabraDelBot } from './config.js'
import { SEGUNDOS_ANIMADO, aplicarEfecto, aplicarEfectoAnimado, cargarMedio, esVideo, tieneCapaAnimada, tieneCapaDeVideo, versionEnUso } from './efectos.js'
import { cita, codigo, cursiva, negrita, plano } from './formato.js'
import { AYUDA_ECONOMIA, comandoDeEconomia, economia } from './economia.js'
import { buscarImagen, esGif, resultadosDe } from './imagenes.js'
import { gifAVideo, videoDeInteraccion } from './interacciones.js'
import { alAzar, atiende, elegirRespuesta, esAdminODueno, moduloDePropio, puedeUsar, quienEs, rellenar, tienePermiso } from './reglas.js'
import { audioDelVideo, stickerAnimado, stickerAnimadoConSonido, stickerEstatico, stickerTexto } from './sticker.js'
import { descargar } from './youtube.js'
import { aCircular } from './circular.js'
import { esStickerAnimado, stickerAImagen } from './convertir.js'
import { admitir, expulsar, gifDeExpulsion } from './grupo.js'
import { preguntarAMica, separarTono } from './mica.js'

const logger = pino({ level: 'silent' })
const CARPETA_SESION = 'sesion'

export function esSesionCerrada(codigo) {
  return [DisconnectReason.loggedOut, 405, DisconnectReason.multideviceMismatch].includes(codigo)
}

// Los comandos empiezan con / (también valen ! y .), sin importar mayúsculas.
const CMD_AYUDA = /^[\/!.]\s*(?:ayuda|help|menu|menú|comandos)\b/i
const CMD_BOT = /^[\/!.]\s*bot(?:\s+([\s\S]*))?$/i
// /s es el comando; /stiker y /sticker (con o sin -s / -m) siguen valiendo y hacen lo mismo.
export const CMD_STICKER = /^[\/!.]\s*(?:s|sti(?:c)?ker(?:s)?(?:[\s\-_]*[sm])?)(?=[\s*_.]|$)/i
export const CMD_STICKER_AUDIO = /^[\/!.]\s*(?:sa|stikers?audio|sticker-?audio|con-?sonido)(?=[\s*_.]|$)/i
const CMD_BUSCAR = /^[\/!.]\s*(?:buscar|play|m[uú]sica)(?:\s+([\s\S]*))?$/i
const CMD_INSTAGRAM = /^[\/!.]\s*(?:ins|insta|instagram|ig|tiktok|tt|descargar)(?:\s+([\s\S]*))?$/i
// /descargar y /buscarfoto no están en COMANDOS.nombres a propósito: config.js borra los comandos propios
// que chocan con esos nombres, y alguien podía tener uno así. Un comando propio con ese nombre gana.
const CMD_BF = /^[\/!.]\s*(?:bf|buscarfoto)(?:\s+([\s\S]*))?$/i
const CMD_GIF = /^[\/!.]\s*gifs?(?:\s+([\s\S]*))?$/i
const CMD_FOTO = /^[\/!.]\s*(?:foto|perfil)(?:\s+([\s\S]*))?$/i
const CMD_YOUTUBE = /^[\/!.]\s*(?:youtube|yt)(?:[\-_]\s*(m))?(?:\s+([\s\S]*))?$/i
const CMD_IMAGEN = /^[\/!.]\s*(?:imagen|toimg|toimage)(?:\s+([\s\S]*))?$/i
const CMD_CIRCULAR = /^[\/!.]\s*(?:circular|c[ií]rculo|ptv)(?:\s+([\s\S]*))?$/i
const CMD_KILL = /^[\/!.]\s*(?:kill|sacar|expulsar|kick)(?:\s+([\s\S]*))?$/i
const CMD_ADMITIR = /^[\/!.]\s*(?:admitir|aceptar)(?:\s+([\s\S]*))?$/i
const CMD_MICA = /^[\/!.]\s*mica(?:\s+([\s\S]*))?$/i

/** Qué comando del bot es el texto: { id, r } (r = lo que encontró la expresión), o null. */
export function identificar(texto) {
  let r
  if (CMD_AYUDA.test(texto)) return { id: 'ayuda', r: [] }
  if ((r = texto.match(CMD_BOT))) return { id: 'bot', r }
  if ((r = texto.match(CMD_FOTO))) return { id: 'foto', r }
  if ((r = texto.match(CMD_BF))) return { id: 'bf', r }
  if ((r = texto.match(CMD_GIF))) return { id: 'gif', r }
  if ((r = texto.match(CMD_BUSCAR))) return { id: 'buscar', r }
  if ((r = texto.match(CMD_INSTAGRAM))) return { id: 'ins', r }
  if ((r = texto.match(CMD_YOUTUBE))) return { id: r[1] ? 'youtube-m' : 'youtube', r }
  if ((r = texto.match(CMD_IMAGEN))) return { id: 'imagen', r }
  if ((r = texto.match(CMD_CIRCULAR))) return { id: 'circular', r }
  if ((r = texto.match(CMD_KILL))) return { id: 'kill', r }
  if ((r = texto.match(CMD_ADMITIR))) return { id: 'admitir', r }
  if ((r = texto.match(CMD_MICA))) return { id: 'mica', r }
  if (CMD_STICKER_AUDIO.test(texto)) return { id: 'sa', r: [] }
  if (CMD_STICKER.test(texto)) return { id: 's', r: [] }
  if (comandoDeEconomia(texto)) return { id: 'economia', r: [] }
  return null
}

/** La palabra del comando, sin la barra: "/Abrazar @x" -> "abrazar". */
export const palabraDe = (texto) => texto.match(/^[\/!.]\s*([^\s*_~`]+)/)?.[1]?.toLowerCase() || ''

/**
 * Si la palabra es un alias que se le puso a un comando del bot desde el panel, devuelve el texto
 * con el nombre original ("/pegatina" -> "/s"), para que lo entienda igual que siempre.
 */
export function traducirAlias(cfg, texto) {
  const palabra = palabraDe(texto)
  if (!palabra) return texto
  if (palabra === palabraDelBot(cfg)) return texto.replace(/^([\/!.]\s*)[^\s*_~`]+/, (todo, inicio) => `${inicio}mica`)
  for (const [id, info] of Object.entries(COMANDOS)) {
    if (cfg.comandos[id]?.alias.includes(palabra)) {
      return texto.replace(/^([\/!.]\s*)[^\s*_~`]+/, (todo, inicio) => `${inicio}${info.nombres[0]}`)
    }
  }
  return texto
}

// ---------- ayuda ----------

// El formato usa la sintaxis propia de WhatsApp (ver formato.js). Cada sección lleva un título,
// una cita que la explica y los comandos en letra de código con su descripción citada debajo.
// Solo se usan signos de texto (» ⊹ ✧), nunca emojis.
const seccion = (titulo, descripcion, comandos) => [
  `» ⊹ ${codigo(titulo)} ⊹`,
  cita(descripcion),
  '',
  ...comandos.flatMap(([nombres, argumento, explicacion]) => [
    `✧ ${nombres.map(codigo).join(' ')}${argumento ? ' ' + cursiva(argumento) : ''}`,
    cita(explicacion),
  ]),
].join('\n')

/** Si el comando del bot está disponible (prendido y con su módulo prendido). */
function disponible(cfg, id) {
  const info = COMANDOS[id]
  if (!cfg.comandos[id]?.activo) return false
  if (info.modulo && !cfg.modulos[info.modulo]) return false
  if (info.modulos && !info.modulos.some((m) => cfg.modulos[m])) return false
  return true
}

const nombresCon = (cfg, id, nombres) => [...nombres, ...cfg.comandos[id].alias].map((n) => `/${n}`)

/** La lista de comandos, armada con lo que está prendido. Los administradores ven también /bot. */
export function ayudaPara(cfg, quien = { nivel: 'todos' }) {
  const fila = (id, nombres, argumento, explicacion) => (disponible(cfg, id) ? [[nombresCon(cfg, id, nombres), argumento, explicacion]] : [])
  const secciones = []
  const agregar = (titulo, descripcion, comandos) => {
    if (comandos.length) secciones.push(seccion(titulo, descripcion, comandos))
  }
  const st = []
  if (disponible(cfg, 's')) {
    if (cfg.modulos.stickers || cfg.modulos.stickers_video) st.push([nombresCon(cfg, 's', ['s', 'sticker', 'stiker']), '<foto o video>', 'Hacer un sticker. Mandalo junto con la foto o el video, o respondiendo a uno.'])
    if (cfg.modulos.stickers_texto) st.push([nombresCon(cfg, 's', ['s']), '[tu texto]', 'Hacer un sticker con lo que escribas, sin foto.'])
  }
  st.push(...fila('sa', ['sa', 'sticker-audio', 'con-sonido'], '<video con sonido>', 'Hacer un sticker animado de hasta 12 s con el audio del video.'))
  agregar('Stickers', 'Comandos para crear stickers con tus fotos, videos o textos.', st)
  agregar('Música', 'Comandos para bajar canciones.', [
    ...fila('buscar', ['buscar', 'play'], '[nombre de la canción]', 'Buscar una canción y recibirla como audio.'),
    ...fila('youtube-m', ['youtube-m', 'yt-m'], '[nombre o enlace]', 'Bajar solo el audio de un video de YouTube.'),
  ])
  agregar('Videos', 'Comandos para bajar videos de YouTube y de otras páginas.', [
    ...fila('youtube', ['youtube', 'yt'], '[nombre o enlace]', 'Bajar un video de YouTube.'),
    ...fila('ins', ['ins', 'insta', 'instagram', 'ig', 'tiktok', 'descargar'], '[enlace]', 'Bajar el video de Instagram, TikTok u otra página.'),
  ])
  agregar('Conversiones', 'Pasar stickers y videos a otro formato.', [
    ...fila('imagen', ['imagen'], '<respondiendo a un sticker>', 'Recibir el sticker como imagen.'),
    ...fila('circular', ['circular'], '<video o enlace>', 'Convertir un video en mensaje circular (hasta 2 minutos).'),
  ])
  const palabraIA = palabraDelBot(cfg)
  const llamarIA = palabraIA || 'mica'
  agregar(cfg.presentacion.nombre, 'Una asistente con inteligencia artificial. Contesta corto y tiene un límite de preguntas por día.', [
    ...fila('mica', palabraIA ? [palabraIA, 'mica'] : ['mica'], '<pregunta>', 'Preguntarle lo que quieras.'),
    ...fila('mica', [`${llamarIA} enojada`, `${llamarIA} loca`], '<pregunta>', 'Lo mismo, pero con otro humor.'),
  ])
  agregar('Grupo', 'Solo para los administradores del grupo. El bot tiene que ser admin.', [
    ...fila('kill', ['kill', 'sacar'], '<@mención>', 'Sacar a alguien del grupo.'),
    ...fila('admitir', ['admitir'], '[número]', 'Aceptar las solicitudes para entrar, o agregar un número.'),
  ])
  agregar('Imágenes', 'Comandos para buscar imágenes, GIF y fotos de perfil.', [
    ...fila('bf', ['bf', 'buscarfoto'], '[lo que quieras buscar]', 'Recibir una imagen al azar de esa búsqueda, sin repetir.'),
    ...fila('bf', ['bf'], 'gif | dibujo | png | foto [búsqueda]', 'Buscar solo ese tipo de imagen. Ejemplo: /bf dibujo gato'),
    ...fila('bf', ['bf otra'], '', 'Otra imagen de tu última búsqueda.'),
    ...fila('gif', ['gif'], '[búsqueda]', 'Recibir un GIF animado.'),
    ...fila('foto', ['foto', 'perfil'], '<@mención>', 'Ver la foto de perfil de alguien, mencionándolo o respondiendo a un mensaje suyo.'),
  ])
  // comandos propios (efectos, interacciones, respuestas), agrupados por su categoría
  const porCategoria = new Map()
  for (const p of cfg.personalizados) {
    if (!p.activo || !cfg.modulos[moduloDePropio(p)]) continue
    if (p.nivel === 'dueno' && quien.nivel !== 'dueno') continue
    if (p.nivel === 'admin' && !esAdminODueno(quien)) continue
    const argumento = p.tipo === 'interaccion' ? '<@mención>' : p.tipo === 'efecto' && p.efecto.origen !== 'fija' ? '<@mención o foto>' : ''
    if (!porCategoria.has(p.categoria)) porCategoria.set(p.categoria, [])
    porCategoria.get(p.categoria).push([[p.nombre, ...p.alias].map((n) => `/${n}`), argumento, p.descripcion || 'Comando propio.'])
  }
  for (const [categoria, comandos] of porCategoria) {
    const descripcion = categoria === 'Interacción' ? 'Hacele algo a alguien con un GIF, mencionándolo.' : categoria === 'Efectos' ? 'Efectos para fotos de perfil o imágenes.' : 'Comandos agregados desde la boticaria.'
    agregar(categoria, descripcion, comandos)
  }
  if (disponible(cfg, 'economia')) agregar('Economía', 'Comandos para ganar monedas y jugar con tus amigos. Solo funcionan en grupos.', AYUDA_ECONOMIA)
  if (esAdminODueno(quien)) {
    agregar('Administrar', 'Solo para el dueño y los administradores del bot.', [[['/bot'], '', 'Ver cómo está el bot y los comandos para manejarlo.']])
  }
  agregar('Ayuda', 'Para volver a ver esta lista.', [[nombresCon(cfg, 'ayuda', ['ayuda', 'menu', 'comandos']), '', 'Mostrar todos los comandos.']])
  return [
    `» °9•(=^●ω●^=)• ⊹ ${negrita('Comandos del bot')} ⊹`,
    cita('Todo lo que sé hacer. Escribí el comando tal cual, empezando con la barra /'),
    '',
    secciones.join('\n\n'),
    '',
    cita('Motor WhatsApp: @crysnovax/baileys by Crysnovax'),
  ].join('\n')
}

/** Se cumple cuando el procesador de imágenes terminó de prepararse (ver capa/sharp). */
export const imagenesListas = Promise.resolve(sharp.listo).catch(() => {})

/** La ayuda con todo prendido (la usan las pruebas). */
export const AYUDA = ayudaPara(normalizar({}), { nivel: 'dueno' })

const SIN_MEDIO = [
  negrita('Falta la foto, el video o el texto'),
  'Mandá el comando junto con la imagen, o respondiendo a una que ya esté en el chat:',
  '/s',
  'O escribí al lado lo que querés que diga el sticker:',
  '/s tu texto',
].join('\n')

const SIN_AUDIO = [
  negrita('/sa necesita un video con sonido'),
  'Mandá el comando junto con un video que tenga audio, o respondiendo a uno.',
].join('\n')

function textoDe(contenido) {
  return (
    contenido?.conversation ||
    contenido?.extendedTextMessage?.text ||
    contenido?.imageMessage?.caption ||
    contenido?.videoMessage?.caption ||
    contenido?.documentMessage?.caption ||
    ''
  ).trim()
}

function medioDe(contenido) {
  if (contenido?.imageMessage) return { tipo: 'imagen' }
  if (contenido?.videoMessage) return { tipo: 'video' }
  if (contenido?.stickerMessage) return { tipo: 'imagen' }
  const mime = contenido?.documentMessage?.mimetype || ''
  if (mime.startsWith('image/')) return { tipo: mime === 'image/gif' ? 'video' : 'imagen' }
  if (mime.startsWith('video/')) return { tipo: 'video' }
  return null
}

/** Devuelve el mensaje que trae la imagen/video: el propio, o el mensaje al que se respondió. */
function buscarMedio(m, contenido) {
  const propio = medioDe(contenido)
  if (propio) return { ...propio, mensaje: m }

  const ctx = contenido?.extendedTextMessage?.contextInfo
  const citado = normalizeMessageContent(ctx?.quotedMessage)
  const medioCitado = medioDe(citado)
  if (!medioCitado) return null
  return {
    ...medioCitado,
    mensaje: {
      key: { remoteJid: m.key.remoteJid, id: ctx.stanzaId, participant: ctx.participant, fromMe: false },
      message: citado,
    },
  }
}

// --- Álbumes -------------------------------------------------------------------------------
// Cuando se mandan varias imágenes juntas, WhatsApp las entrega como mensajes separados y el
// texto (el comando) viaja solo en una. Por eso se recuerdan por un rato las imágenes/videos
// recientes de cada persona, para convertir todo el grupo y no solo la que trae el comando.
const RECORDAR_MS = 10 * 60 * 1000
const VENTANA_ALBUM_S = 6 // segundos de diferencia para considerar que van juntas
const ESPERA_ALBUM_MS = 4000 // lo máximo que se espera a que termine de llegar el resto
const PAUSA_ALBUM_MS = 2000 // si en este rato no llegó otra imagen, se da el álbum por completo
const MAX_POR_COMANDO = 30
const PEDIDO_VIEJO_S = 180 // un comando que llega con más atraso que esto es una reentrega
const recientes = new Map() // "chat|persona" -> [{ m, tipo, seg, visto }]
const ultimosComandos = new Map()
const enCurso = new Set() // stickers que se están haciendo ahora: no se empiezan dos veces
const idsVistos = new Map() // id de mensaje -> cuándo llegó

/**
 * WhatsApp manda las fotos y videos en HD como DOS mensajes: primero la versión normal y enseguida
 * otra con la versión HD, con el mismo texto. Esa segunda copia no es un pedido nuevo: sin esto,
 * un /sa sobre un video HD devolvía dos stickers iguales.
 */
export function esCopiaHD(m) {
  const contenido = normalizeMessageContent(m.message) || {}
  const medio = contenido.videoMessage || contenido.imageMessage || contenido.documentMessage
  const par = medio?.contextInfo?.pairedMediaType
  if (typeof par === 'number' ? par > 0 && par % 2 === 0 : /_CHILD$/.test(String(par || ''))) return true
  const tipo = (m.message?.messageContextInfo || contenido.messageContextInfo)?.messageAssociation?.associationType
  return typeof tipo === 'number' ? [5, 10, 12, 19, 21, 22].includes(tipo) : /DUAL_UPLOAD|MOTION_PHOTO/.test(String(tipo || ''))
}

/** WhatsApp a veces entrega el mismo mensaje más de una vez: cada id se atiende una sola vez. */
export function yaVisto(id, ahora = Date.now()) {
  if (!id) return false
  if (idsVistos.has(id)) return true
  idsVistos.set(id, ahora)
  return false
}

const segundosDe = (m) => Number(m.messageTimestamp?.low ?? m.messageTimestamp ?? 0)
const claveDe = (m) => `${m.key.remoteJid}|${m.key.fromMe ? 'yo' : m.key.participant || m.key.remoteJid}`

function recordarMedio(m, contenido) {
  const medio = medioDe(contenido)
  if (!medio) return
  const ahora = Date.now()
  const lista = (recientes.get(claveDe(m)) || []).filter((x) => ahora - x.visto < RECORDAR_MS)
  lista.push({ m, tipo: medio.tipo, seg: segundosDe(m), visto: ahora })
  recientes.set(claveDe(m), lista)
}

// Sin esto, las fotos de quien no vuelve a escribir quedarían en memoria para siempre.
setInterval(() => {
  const ahora = Date.now()
  for (const [clave, lista] of recientes) {
    const vigentes = lista.filter((x) => ahora - x.visto < RECORDAR_MS)
    if (vigentes.length) recientes.set(clave, vigentes)
    else recientes.delete(clave)
  }
  for (const [clave, visto] of ultimosComandos) {
    if (ahora - visto >= RECORDAR_MS) ultimosComandos.delete(clave)
  }
  for (const [id, visto] of idsVistos) {
    if (ahora - visto >= RECORDAR_MS) idsVistos.delete(id)
  }
  // quién ya se le contó al guardián: con un día basta, después se puede volver a contar
  for (const [clave, visto] of vistos) {
    if (ahora - visto >= 24 * 3600 * 1000) vistos.delete(clave)
  }
}, RECORDAR_MS).unref()

function claveMedio(m) {
  // normalizado: en chats con mensajes temporales el video viene envuelto y si no, no se lo encuentra
  const contenido = normalizeMessageContent(m.message) || {}
  const medio = contenido.videoMessage || contenido.imageMessage || contenido.documentMessage || contenido.stickerMessage
  // Primero por peso + duración + medidas: al reenviar el mismo video, el teléfono lo vuelve a empaquetar
  // y la huella (sha) cambia aunque sea idéntico, así que por la huella sola no se detectaba el repetido.
  const peso = medio?.fileLength != null ? String(medio.fileLength) : ''
  if (peso && peso !== '0') return `tam:${peso}:${medio.seconds || 0}:${medio.width || 0}x${medio.height || 0}`
  const sha = medio?.fileSha256 || medio?.fileEncSha256
  if (sha) {
    const bytes = typeof sha === 'string' ? Buffer.from(sha, 'base64') : Buffer.from(sha)
    if (bytes.length) return `sha:${bytes.toString('hex')}`
  }
  return `id:${m.key.id}`
}

/** Las imágenes/videos enviados junto con `base` (mismo chat, misma persona, casi al mismo tiempo). */
export function grupoDe(base, lista = recientes.get(claveDe(base.mensaje)) || []) {
  const idBase = base.mensaje.key.id
  const enLista = lista.find((x) => x.m.key.id === idBase)
  const segBase = enLista?.seg ?? segundosDe(base.mensaje)
  const grupo = [{ ...base }]
  const claves = new Set([claveMedio(base.mensaje)])
  if (!segBase) return grupo
  // se extiende hacia los dos lados mientras cada mensaje esté pegado en el tiempo al anterior
  const orden = [...lista].sort((a, b) => a.seg - b.seg)
  let desde = segBase
  let hasta = segBase
  let cambio = true
  while (cambio) {
    cambio = false
    for (const x of orden) {
      if (x.m.key.id === idBase || grupo.some((g) => g.mensaje.key.id === x.m.key.id)) continue
      const clave = claveMedio(x.m)
      if (claves.has(clave)) continue
      if (x.seg >= desde - VENTANA_ALBUM_S && x.seg <= hasta + VENTANA_ALBUM_S) {
        claves.add(clave)
        grupo.push({ tipo: x.tipo, mensaje: x.m })
        desde = Math.min(desde, x.seg)
        hasta = Math.max(hasta, x.seg)
        cambio = true
      }
    }
  }
  return grupo.sort((a, b) => segundosDe(a.mensaje) - segundosDe(b.mensaje)).slice(0, MAX_POR_COMANDO)
}

export function elegirGrupo(medio, conSonido = false, lista) {
  const grupo = grupoDe(medio, lista)
  return conSonido ? grupo.slice(0, 1) : grupo
}

// La clave es el chat + el archivo + el comando, sin la persona: el mismo pedido puede llegar
// con el número escrito de dos formas (@lid o @s.whatsapp.net) y tiene que contar como uno solo.
const claveComando = (chat, medio, conSonido) => `${conSonido ? 'sa' : 's'}|${chat}|${claveMedio(medio.mensaje)}`

export function comandoReciente(m, medio, conSonido = false, ahora = Date.now(), chat = m.key.remoteJid) {
  const clave = claveComando(chat, medio, conSonido)
  const anterior = ultimosComandos.get(clave) || 0
  if (ahora - anterior < 20000) return true
  ultimosComandos.set(clave, ahora)
  return false
}

/** Espera a que termine de llegar un álbum: corta apenas pasa un rato sin que llegue otra imagen. */
async function esperarAlbum(clave) {
  const inicio = Date.now()
  for (;;) {
    await esperar(500)
    const ahora = Date.now()
    const ultima = Math.max(inicio, ...(recientes.get(clave) || []).map((x) => x.visto))
    if (ahora - ultima >= PAUSA_ALBUM_MS || ahora - inicio >= ESPERA_ALBUM_MS) return
  }
}

let colaVideo = Promise.resolve()
function enColaVideo(tarea) {
  const resultado = colaVideo.then(tarea, tarea)
  colaVideo = resultado.catch(() => {})
  return resultado
}

/** Si WhatsApp no contesta a tiempo, corta con un error claro en vez de quedarse esperando para siempre. */
function conLimite(promesa, ms, mensaje) {
  let reloj
  const limite = new Promise((_, falla) => {
    reloj = setTimeout(() => falla(new Error(mensaje)), ms)
  })
  return Promise.race([promesa, limite]).finally(() => clearTimeout(reloj))
}

const esperar = (ms) => new Promise((ok) => setTimeout(ok, ms))

// La conexión con WhatsApp que está abierta ahora (cambia cada vez que el bot se reconecta).
let conexionViva = null
async function conexionLista() {
  for (let i = 0; i < 60 && !conexionViva; i++) await esperar(500) // hasta 30 s esperando la reconexión
  if (!conexionViva) throw new Error('El bot está sin conexión con WhatsApp. Probá de nuevo en un rato.')
  return conexionViva
}
const hora = () => new Date().toLocaleTimeString()
const duracion = (s) => `${Math.floor(s / 60)}:${String(Math.round(s % 60)).padStart(2, '0')}`

/**
 * Muestra "escribiendo..." en el chat mientras dura la tarea: avisa que el bot está trabajando
 * sin mandar mensajes ni reacciones. WhatsApp lo apaga solo a los pocos segundos, por eso se repite.
 */
async function conAviso(sock, chat, tarea) {
  const avisar = () => sock.sendPresenceUpdate('composing', chat).catch(() => {})
  avisar()
  const reloj = setInterval(avisar, 8000)
  try {
    return await tarea()
  } finally {
    clearInterval(reloj)
    sock.sendPresenceUpdate('paused', chat).catch(() => {})
  }
}

/** Manda el sticker con audio; si el cliente no lo entiende, cae a sticker + audio por separado. */
export async function enviarSticker(responder, sticker, audio = null) {
  if (!audio) return responder({ sticker })
  try {
    const enviado = await responder({ sticker, stickerAudio: audio })
    if (enviado?.message?.stickerMessage?.audioMessage) return
    await responder({ audio, mimetype: 'audio/ogg; codecs=opus', ptt: true })
    await responder({ text: cursiva('El sticker llegó sin sonido; te mando el audio aparte.') })
  } catch (error) {
    console.error(`[${hora()}] sticker con sonido no admitido:`, error?.message || error)
    await responder({ sticker })
    await responder({ audio, mimetype: 'audio/ogg; codecs=opus', ptt: true })
    await responder({ text: cursiva('Tu WhatsApp no mostró el sonido; te mando el sticker y el audio aparte.') })
  }
}

async function hacerSticker({ sock, m, contenido, chat, responder }, escrito = '', conSonido = false) {
  const medio = buscarMedio(m, contenido)
  if (!medio) {
    if (conSonido) return responder({ text: SIN_AUDIO })
    // sin foto ni video: el sticker se hace con el texto que acompaña al comando,
    // o con el del mensaje al que se respondió
    const citado = normalizeMessageContent(contenido?.extendedTextMessage?.contextInfo?.quotedMessage)
    const letras = escrito || textoDe(citado)
    if (!letras) return responder({ text: SIN_MEDIO })
    if (!config().modulos.stickers_texto) return responder({ text: cita('Los stickers de texto están apagados por ahora.') })
    const t0 = Date.now()
    const sticker = await stickerTexto(letras)
    const t1 = Date.now()
    await responder({ sticker })
    console.log(`[${hora()}] sticker de texto enviado a ${chat}: armar ${((t1 - t0) / 1000).toFixed(1)} s, enviar ${((Date.now() - t1) / 1000).toFixed(1)} s`)
    return
  }

  const clave = claveComando(chat, medio, conSonido)
  if (enCurso.has(clave) || comandoReciente(m, medio, conSonido, Date.now(), chat)) {
    console.log(`[${hora()}] ${conSonido ? '/sa' : '/s'} duplicado ignorado (${m.key.id}): ya se hizo o se está haciendo ese mismo archivo`)
    return
  }
  enCurso.add(clave)
  const inicio = Date.now()
  try {
    await hacerGrupo({ sock, m, chat, responder }, medio, conSonido)
  } finally {
    enCurso.delete(clave)
    ultimosComandos.set(clave, Date.now()) // un repetido que llegue apenas terminó tampoco se rehace
  }
  console.log(`[${hora()}] ${conSonido ? '/sa' : '/s'} (${m.key.id}) listo en ${((Date.now() - inicio) / 1000).toFixed(1)} s`)
}

async function hacerGrupo({ sock, m, chat, responder }, medio, conSonido) {
  // Solo se espera el resto del álbum si el comando vino pegado a la imagen. Respondiendo a un
  // mensaje viejo ya llegó todo, y /sa usa un solo video: ahí la espera era tiempo perdido.
  if (!conSonido && medio.mensaje === m) await esperarAlbum(claveDe(m))
  const grupo = elegirGrupo(medio, conSonido)
  console.log(`[${hora()}]   ${medio.mensaje === m ? 'adjunto al comando' : 'respondiendo a un mensaje'}: ${grupo.map((g) => g.tipo).join(', ')}`)

  let hechos = 0
  const fallos = []
  for (const item of grupo) {
    const t0 = Date.now()
    let t1 = t0
    let t2 = t0
    try {
      const original = await conLimite(
        downloadMediaMessage(item.mensaje, 'buffer', {}, { logger, reuploadRequest: sock.updateMediaMessage }),
        60000,
        'WhatsApp tardó demasiado en entregar el archivo. Probá mandarlo de nuevo.',
      )
      t1 = t2 = Date.now()
      // el formato se detecta solo: video o GIF -> con movimiento; imagen -> fijo
      let sticker
      let audio = null
      if (conSonido && item.tipo !== 'video') {
        throw new Error('/sa solo saca el audio de un video.')
      }
      if (!conSonido && !config().modulos[item.tipo === 'video' ? 'stickers_video' : 'stickers']) {
        throw new Error(item.tipo === 'video' ? 'Los stickers de videos están apagados por ahora.' : 'Los stickers de fotos están apagados por ahora.')
      }
      if (item.tipo === 'video') {
        // los videos se convierten de a uno: varios a la vez se pisan el procesador y tardan todos más
        const generado = await enColaVideo(async () => conSonido
          ? stickerAnimadoConSonido(original)
          : { sticker: await stickerAnimado(original), audio: null })
        sticker = generado.sticker
        audio = generado.audio
      } else {
        sticker = await stickerEstatico(original)
      }
      t2 = Date.now()
      await enviarSticker(responder, sticker, audio)
      hechos++
      const s = (ms) => (ms / 1000).toFixed(1)
      console.log(`[${hora()}]   ${item.tipo} de ${Math.round(original.length / 1024)} KB -> sticker de ${Math.round(sticker.length / 1024)} KB: bajar ${s(t1 - t0)} s, armar ${s(t2 - t1)} s (con espera de turno), enviar ${s(Date.now() - t2)} s`)
    } catch (error) {
      fallos.push(error?.message || 'error desconocido')
      console.error(`[${hora()}]   falló el ${item.tipo} (${item.mensaje.key.id}):`, error?.message || error)
    }
  }

  if (fallos.length) {
    const resumen = grupo.length > 1 ? `Hice ${hechos} de ${grupo.length} stickers.` : 'No pude hacer el sticker.'
    await responder({ text: `${negrita(resumen)}\n${cita(fallos[0])}` })
  }
  console.log(`[${hora()}] ${hechos}/${grupo.length} stickers enviados a ${chat}`)
}

/**
 * De quién es la foto que se pide, en este orden: la persona mencionada, la persona a la que se
 * respondió, un número escrito al lado del comando, o el chat mismo (la otra persona o el grupo).
 */
export function destinoFoto(contenido, chat, escrito = '') {
  const ctx = contenido?.extendedTextMessage?.contextInfo
  if (ctx?.mentionedJid?.length) return ctx.mentionedJid[0]
  if (ctx?.participant) return ctx.participant
  const numero = escrito.replace(/\D/g, '')
  if (numero.length >= 8) return `${numero}@s.whatsapp.net`
  return chat
}

/** Foto de perfil de una persona como Buffer, o null si no tiene o su privacidad no deja verla. */
async function fotoDePerfil(sock, jid) {
  try {
    const url = await sock.profilePictureUrl(jid, 'image', 15000)
    const respuesta = url && (await fetch(url, { signal: AbortSignal.timeout(15000) }))
    return respuesta?.ok ? Buffer.from(await respuesta.arrayBuffer()) : null
  } catch {
    return null
  }
}

async function mandarFotoPerfil({ sock, contenido, chat, responder }, escrito) {
  const jid = destinoFoto(contenido, chat, escrito)
  const image = await fotoDePerfil(sock, jid)
  if (!image) throw new Error('No tiene foto de perfil, o su privacidad no deja que esta cuenta la vea.')
  await responder({ image, caption: cursiva(jid.endsWith('@g.us') ? 'Foto del grupo' : 'Foto de perfil') })
  console.log(`[${hora()}] foto de perfil enviada a ${chat}`)
}

// ---------- buscador BF ----------

const ultimasBusquedas = new Map() // chat -> { pedido, tipo }

/** "gif gatos" -> { tipo: 'gif', pedido: 'gatos' }. La primera palabra puede elegir el tipo. */
export function separarTipo(escrito, porDefecto = 'todo') {
  const [primera, ...resto] = escrito.trim().split(/\s+/)
  const normal = (primera || '').toLowerCase()
  for (const [tipo, info] of Object.entries(TIPOS_BUSQUEDA)) {
    if (info.palabras.includes(normal) && resto.length) return { tipo, pedido: resto.join(' ') }
  }
  return { tipo: porDefecto, pedido: escrito.trim() }
}

/** Manda un GIF como video que se repite solo (así lo muestra WhatsApp). */
async function mandarGif(responder, gif, caption) {
  const video = await gifAVideo(gif)
  return responder({ video, gifPlayback: true, mimetype: 'video/mp4', caption })
}

/** /bf y /gif: imagen o GIF al azar para la búsqueda, sin repetir. "/bf otra" repite la última búsqueda. */
async function buscarParaChat({ contenido, chat, responder }, escrito, soloGif = false) {
  const cfg = config()
  const citado = normalizeMessageContent(contenido?.extendedTextMessage?.contextInfo?.quotedMessage)
  let texto = escrito.trim()
  let busqueda
  if (/^(otra|otro|mas|más|nueva)$/i.test(texto)) {
    busqueda = ultimasBusquedas.get(chat)
    if (!busqueda) return responder({ text: [negrita('Todavía no buscaste nada en este chat'), soloGif ? '/gif gato bailando' : '/bf gato naranja'].join('\n') })
  } else {
    if (!texto) texto = textoDe(citado)
    if (!texto) return responder({ text: [negrita('Decime qué buscar'), soloGif ? '/gif gato bailando' : '/bf gato naranja', soloGif ? '' : 'Para un tipo: /bf gif gato · /bf dibujo gato · /bf png gato'].filter(Boolean).join('\n') })
    busqueda = soloGif ? { tipo: 'gif', pedido: texto } : separarTipo(texto, cfg.buscador.tipoPorDefecto)
  }
  ultimasBusquedas.set(chat, busqueda)
  if (ultimasBusquedas.size > 2000) ultimasBusquedas.delete(ultimasBusquedas.keys().next().value)
  const r = await buscarImagen(busqueda.pedido, {
    tipo: busqueda.tipo,
    cantidad: cfg.buscador.resultados,
    memoria: cfg.buscador.memoria,
    filtro: cfg.buscador.filtro,
  })
  const pie = cursiva(busqueda.pedido.slice(0, 100))
  if (r.gif || esGif(r.buffer)) await mandarGif(responder, r.buffer, pie)
  else await responder({ image: r.buffer, mimetype: r.mimetype, caption: pie })
  console.log(`[${hora()}] ${busqueda.tipo === 'gif' ? 'GIF' : 'imagen'} de "${busqueda.pedido}" (${r.buscador}) enviada a ${chat}`)
}

// ---------- descargas ----------

/** Reacciona al mensaje del pedido (⏳ mientras baja, ✅ o ❌ al final). Si WhatsApp no la acepta, sigue igual. */
async function reaccionar(sock, chat, m, emoji) {
  try {
    await conLimite((conexionViva || sock).sendMessage(chat, { react: { text: emoji, key: m.key } }), 15000, 'WhatsApp no contestó.')
  } catch (error) {
    console.log(`[${hora()}]   no se pudo reaccionar con ${emoji} (${error?.message || error})`)
  }
}

const CUADROS_BARRA = 10
const barra = (porcentaje) => {
  const llenos = Math.round((porcentaje / 100) * CUADROS_BARRA)
  return '▓'.repeat(llenos) + '░'.repeat(CUADROS_BARRA - llenos)
}
const megas = (bytes) => `${(bytes / 1048576).toFixed(1)} MB`

/** El texto del mensaje de estado en cada etapa de la descarga (ver alProgreso en youtube.js). */
function textoDeEstado(p, titulo, enlace) {
  // el título es texto ajeno: cursiva() le quita las marcas que romperían el formato
  const nombre = titulo ? `\n${cursiva(titulo.slice(0, 80))}` : ''
  switch (p.etapa) {
    case 'esperando':
      return `⏳ ${negrita('En espera')}\n${cursiva('Hay otra descarga antes; la tuya arranca apenas termine.')}`
    case 'buscando':
      return `🔎 ${negrita(enlace ? 'Abriendo el enlace…' : 'Buscando…')}`
    case 'descargando': {
      const parte = p.parte > 1 ? ` (parte ${p.parte})` : '' // en los videos, imagen y sonido bajan por separado
      // sin el tamaño total (pasa en algunos directos y páginas) no hay porcentaje: se muestra lo bajado
      if (p.porcentaje == null) return `⬇️ ${negrita(`Descargando${parte}`)}: ${megas(p.bajado)}${nombre}`
      return `⬇️ ${negrita(`Descargando${parte}`)}: ${p.porcentaje}% ${barra(p.porcentaje)}${nombre}`
    }
    case 'convirtiendo':
      return `⚙️ ${negrita(p.paso === 'Merger' ? 'Uniendo imagen y sonido…' : 'Convirtiendo…')}${nombre}`
    case 'enviando':
      return `📤 ${negrita('Enviando…')}${nombre}`
    case 'listo':
      return `✅ ${negrita('Listo')}${nombre}`
    default:
      return `❌ ${negrita('No se pudo bajar')}${nombre}`
  }
}

const EDICION_CADA_MS = 3000 // como mucho una edición por porcentaje cada 3 s...
const EDICION_PUNTOS = 5 // ...y solo si avanzó 5 puntos o más
const EDICION_MINIMA_MS = 1200 // aun los cambios de etapa se espacian un poco: si llegan juntos, se muestra el último

/**
 * Mensaje de estado de una descarga: se manda una vez y después se edita con cómo va.
 * Las ediciones se espacian para que WhatsApp no limite al bot. Si mandar o editar falla,
 * se deja de insistir y la descarga sigue igual.
 */
function mensajeDeEstado(sock, chat, responder, { enlace = false } = {}) {
  let clave = null // key del mensaje ya mandado, para editarlo
  let roto = false
  let fallas = 0
  let mostrado = ''
  let pendiente = null // el texto que falta mostrar; si llegan varios mientras se manda, queda el más nuevo
  let enviando = null
  let ultimaVez = 0
  let ultimo = { etapa: '' }
  let titulo = ''

  const mandar = async () => {
    await null // primero se guarda la promesa en `enviando`
    try {
      while (pendiente !== null && !roto) {
        const falta = ultimaVez + EDICION_MINIMA_MS - Date.now()
        if (clave && falta > 0) await esperar(falta)
        const texto = pendiente
        pendiente = null
        if (texto === mostrado) continue
        try {
          if (!clave) {
            clave = (await responder({ text: texto }))?.key || null
            if (!clave) roto = true
          } else {
            const actual = conexionViva || sock
            await conLimite(actual.sendMessage(chat, { text: texto, edit: clave }), 20000, 'WhatsApp no contestó.')
          }
          mostrado = texto
          ultimaVez = Date.now()
          fallas = 0
        } catch (error) {
          console.log(`[${hora()}]   no se pudo ${clave ? 'editar' : 'mandar'} el estado de la descarga (${error?.message || error})`)
          if (!clave || ++fallas >= 2) roto = true
        }
      }
    } finally {
      enviando = null
    }
  }
  const poner = (texto) => {
    pendiente = texto
    if (!enviando) enviando = mandar()
    return enviando
  }

  return {
    /** Recibe el progreso de descargar() y decide si vale la pena editar el mensaje. */
    progreso(p) {
      if (p.titulo) titulo = p.titulo
      if (p.etapa === 'descargando' && p.estado === 'finished') return
      if (p.etapa === 'convirtiendo' && (p.estado !== 'started' || p.paso === 'MoveFiles')) return // mover el archivo no se muestra
      const cambioDeEtapa = p.etapa !== ultimo.etapa || (p.parte || 0) !== ultimo.parte || p.paso !== ultimo.paso
      if (!cambioDeEtapa) {
        if (enviando || Date.now() - ultimaVez < EDICION_CADA_MS) return
        const poco = p.porcentaje != null
          ? Math.abs(p.porcentaje - ultimo.porcentaje) < EDICION_PUNTOS
          : p.bajado - ultimo.bajado < 1048576 // sin porcentaje: cada 1 MB
        if (poco) return
      }
      ultimo = { etapa: p.etapa, parte: p.parte || 0, paso: p.paso, porcentaje: p.porcentaje ?? 0, bajado: p.bajado || 0 }
      poner(textoDeEstado(p, titulo, enlace))
    },
    /** Último cambio ('enviando', 'listo' o 'fallo'). Espera a que se muestre, pero nunca más de 15 s. */
    async etapa(etapa, tituloFinal) {
      if (tituloFinal) titulo = tituloFinal
      ultimo = { etapa }
      if (etapa === 'fallo' && !clave && !enviando) return // nunca se llegó a mandar: no hay nada que corregir
      await conLimite(poner(textoDeEstado({ etapa }, titulo, enlace)), 15000, '').catch(() => {})
    },
  }
}

/** tipo: 'video', 'musica' (audio m4a), 'mp3' o 'enlace' (video de cualquier página) */
async function bajarDeYoutube({ sock, m, chat, responder }, tipo, pedido) {
  if (!pedido.trim() && tipo === 'enlace') {
    return responder({
      text: [negrita('Falta el enlace'), 'Pegalo después del comando:', '/ins https://www.instagram.com/reel/...'].join('\n'),
    })
  }
  if (!pedido.trim()) {
    return responder({
      text: [negrita('Decime qué bajar'), '/buscar nombre de la canción', '/youtube-m nombre o enlace', '/youtube nombre o enlace'].join('\n'),
    })
  }
  // Mientras baja: ⏳ en el mensaje del pedido y un mensaje de estado que se va editando con el porcentaje.
  // Al final la reacción pasa a ✅ o ❌. El motivo de un error lo sigue contando quien llama (atender).
  const reaccion = reaccionar(sock, chat, m, '⏳')
  const estado = mensajeDeEstado(sock, chat, responder, { enlace: /^https?:\/\//i.test(pedido.trim()) })
  try {
    const r = await descargar(pedido, tipo, { alProgreso: (p) => estado.progreso(p) })
    const nombre = r.titulo.replace(/[\\/:*?"<>|]/g, ' ').trim().slice(0, 80) || 'descarga'
    const soloMusica = tipo === 'musica' || tipo === 'mp3'
    // el título es texto ajeno: negrita() le quita las marcas que romperían el formato
    const pie = `${negrita(r.titulo) || 'Descarga'}${r.segundos ? `\n${cursiva(`Duración ${duracion(r.segundos)}`)}` : ''}`

    estado.etapa('enviando', r.titulo) // sin esperar: el archivo sale mientras se edita el mensaje
    if (soloMusica) {
      const mimetype = r.extension === 'mp3' ? 'audio/mpeg' : 'audio/mp4'
      await responder({ audio: r.buffer, mimetype, fileName: `${nombre}.${r.extension}` })
      await responder({ text: pie })
    } else {
      await responder({ video: r.buffer, mimetype: 'video/mp4', fileName: `${nombre}.mp4`, caption: pie })
    }
    console.log(`[${hora()}] ${soloMusica ? 'música' : 'video'} "${r.titulo}" enviado a ${chat}`)
    await estado.etapa('listo')
    await reaccion
    await reaccionar(sock, chat, m, '✅')
  } catch (error) {
    await estado.etapa('fallo')
    await reaccion
    await reaccionar(sock, chat, m, '❌')
    throw error
  }
}

// ---------- conversiones, grupo y Mica ----------

const bajarDeWhatsApp = (sock, mensaje, ms, queCosa) =>
  conLimite(downloadMediaMessage(mensaje, 'buffer', {}, { logger, reuploadRequest: sock.updateMediaMessage }), ms, `WhatsApp tardó demasiado en entregar ${queCosa}.`)

/** /imagen: el sticker al que se respondió, como imagen (PNG con transparencia). */
async function convertirAImagen({ sock, m, contenido, responder }) {
  const medio = buscarMedio(m, contenido)
  if (!medio?.mensaje?.message?.stickerMessage) {
    return responder({ text: [negrita('Respondé a un sticker'), 'Mantené apretado el sticker, tocá «Responder» y escribí /imagen.'].join('\n') })
  }
  const webp = await bajarDeWhatsApp(sock, medio.mensaje, 60000, 'el sticker')
  const animado = await esStickerAnimado(webp)
  const { buffer, mimetype } = await stickerAImagen(webp)
  await responder({ image: buffer, mimetype, caption: animado ? cursiva('Es el primer cuadro: una imagen no se puede mover.') : undefined })
}

/** /circular: un video (mandado, respondido o de un enlace) como mensaje circular. */
async function hacerCircular({ sock, m, contenido, responder }, escrito) {
  const enlace = escrito.match(/https?:\/\/\S+/)?.[0]
  let video
  if (enlace) {
    video = (await descargar(enlace, 'enlace')).buffer
  } else {
    const medio = buscarMedio(m, contenido)
    if (!medio || medio.tipo !== 'video') {
      return responder({ text: [negrita('Falta el video'), 'Mandá /circular junto con un video, respondiendo a uno, o con un enlace:', '/circular https://...'].join('\n') })
    }
    video = await bajarDeWhatsApp(sock, medio.mensaje, 120000, 'el video')
  }
  await responder({ video: await aCircular(video), ptv: true })
}

/** /kill: saca a alguien del grupo; si salió bien, va con el GIF de recursos/kill. */
async function comandoExpulsar({ sock, m, contenido, grupo, responder }, escrito, quien) {
  const r = await expulsar({ sock, m, contenido, grupo, texto: escrito, esDuenoBot: quien.nivel === 'dueno' })
  const gif = r.ok ? gifDeExpulsion() : null
  if (gif) {
    try {
      return await responder({ video: readFileSync(gif), gifPlayback: true, mimetype: 'video/mp4', caption: r.text, mentions: r.mentions })
    } catch {} // sin el GIF, va solo el texto
  }
  return responder({ text: r.text, mentions: r.mentions })
}

/** /mica [tono] pregunta. La clave la guarda el panel en «mica-clave» (fuera de la config). */
async function comandoMica({ responder }, escrito, quien) {
  const cfg = config()
  const { tono, pregunta } = separarTono(escrito)
  const r = await preguntarAMica({
    pregunta, tono,
    usuarioId: quien.numeros[0] || quien.jids[0] || '',
    sinLimite: quien.nivel === 'dueno',
    ajustes: { cupoDiario: cfg.mica.cupoDiario, tonoPorDefecto: cfg.mica.tonoPorDefecto, zona: cfg.general.zona || undefined, nombre: cfg.presentacion.nombre, palabra: palabraDelBot(cfg) || 'mica' },
  })
  return responder({ text: r.texto })
}

// ---------- comandos propios ----------

const arroba = (jid) => `@${String(jid).split('@')[0].split(':')[0]}`

// WhatsApp corta los pies de foto largos: si saludo + lista no entran, va la imagen con el saludo y la lista aparte
const MAX_PIE = 1000

/** /ayuda: el saludo de la presentación (con su imagen o GIF, si tiene) y la lista de comandos. */
async function mandarAyuda({ m, responder }, cfg, quien) {
  const lista = ayudaPara(cfg, quien)
  const { nombre, saludo, medio } = cfg.presentacion
  const hola = saludo ? rellenar(saludo, { autor: plano(m.pushName) || 'alguien', bot: nombre }) : ''
  const junto = hola ? `${hola}\n\n${lista}` : lista
  if (!medio) return responder({ text: junto })
  try {
    if (junto.length <= MAX_PIE) return await mandarMedio(responder, medio, junto)
    await mandarMedio(responder, medio, hola || undefined)
  } catch (error) {
    // la imagen se borró o no se pudo convertir: la ayuda sale igual, sin imagen
    console.error(`[${hora()}] /ayuda sin imagen: ${error?.message || error}`)
    return responder({ text: junto })
  }
  return responder({ text: lista })
}

/** Manda una imagen o GIF de la galería del panel. */
async function mandarMedio(responder, referencia, caption, mentions = []) {
  const datos = cargarMedio(referencia)
  if (esGif(datos)) return responder({ video: await gifAVideo(datos), gifPlayback: true, mimetype: 'video/mp4', caption, mentions })
  if (esVideo(datos)) return responder({ video: datos, mimetype: 'video/mp4', caption, mentions })
  return responder({ image: datos, caption, mentions })
}

/** Comando de respuesta: un mensaje al azar de la lista (y la imagen, si tiene). */
async function comandoRespuesta({ m, responder }, p) {
  const texto = rellenar(alAzar(p.respuesta.textos) || '', { autor: plano(m.pushName) || 'alguien' })
  if (p.respuesta.medio) return mandarMedio(responder, p.respuesta.medio, texto || undefined)
  return responder({ text: texto })
}

/** Efecto: la foto (de perfil, la que se mandó o una fija) con la plantilla encima. */
async function comandoEfecto(ctx, p, escrito) {
  const { sock, m, contenido, chat, responder } = ctx
  const version = versionEnUso(config(), p.efecto.plantilla)
  if (!version) throw new Error('A este efecto le falta la plantilla. Revisalo en la boticaria.')
  let foto = null
  const origen = p.efecto.origen
  if (origen === 'fija') {
    foto = cargarMedio(p.efecto.fija)
  } else {
    const medio = origen === 'perfil' ? null : buscarMedio(m, contenido)
    if (medio?.tipo === 'imagen') {
      foto = await conLimite(downloadMediaMessage(medio.mensaje, 'buffer', {}, { logger, reuploadRequest: sock.updateMediaMessage }), 60000, 'WhatsApp tardó demasiado en entregar la foto.')
    } else if (origen === 'imagen') {
      return responder({ text: [negrita(`/${p.nombre} necesita una foto`), 'Mandalo junto con una foto, o respondiendo a una.'].join('\n') })
    } else {
      const jid = destinoFoto(contenido, chat, escrito)
      foto = await fotoDePerfil(sock, jid)
      if (!foto) throw new Error('No tiene foto de perfil, o su privacidad no deja que esta cuenta la vea.')
    }
  }
  const pie = p.efecto.texto ? rellenar(p.efecto.texto, { autor: plano(m.pushName) || 'alguien' }) : ''
  // Con una capa de GIF o video el resultado se mueve: sale como GIF de WhatsApp o sticker animado
  const animado = tieneCapaAnimada(version) ? await aplicarEfectoAnimado(foto, version) : null
  if (animado) {
    // con una capa de video sale con su sonido: video normal (no GIF, que es mudo) o sticker con audio
    const conVideo = tieneCapaDeVideo(version)
    if (p.efecto.salida === 'sticker') {
      const [sticker, audio] = await Promise.all([
        stickerAnimado(animado, SEGUNDOS_ANIMADO, ''),
        conVideo ? audioDelVideo(animado).catch(() => null) : null, // video mudo: sticker sin sonido
      ])
      await enviarSticker(responder, sticker, audio)
      if (pie) await responder({ text: pie })
    } else {
      await responder({ video: animado, gifPlayback: !conVideo, mimetype: 'video/mp4', caption: pie ? pie : cursiva(p.nombre) })
    }
    console.log(`[${hora()}] efecto animado /${p.nombre} enviado a ${chat}`)
    return
  }
  const resultado = await aplicarEfecto(foto, version)
  if (p.efecto.salida === 'sticker') {
    await responder({ sticker: await stickerEstatico(resultado) })
    if (pie) await responder({ text: pie })
  } else {
    await responder({ image: resultado, caption: pie ? pie : cursiva(p.nombre) })
  }
  console.log(`[${hora()}] efecto /${p.nombre} enviado a ${chat}`)
}

/** Interacción: "{autor} abrazó a {objetivo}" con un GIF, mencionando a la otra persona. */
async function comandoInteraccion({ m, contenido, chat, responder }, p) {
  const info = contenido?.extendedTextMessage?.contextInfo
  const objetivo = info?.mentionedJid?.[0] || info?.participant || ''
  const autor = plano(m.pushName) || 'Alguien'
  const frases = objetivo ? p.interaccion.frases : p.interaccion.frasesSolo.length ? p.interaccion.frasesSolo : null
  if (!frases) return responder({ text: [negrita(`¿A quién?`), `Mencioná a alguien: /${p.nombre} @nombre`].join('\n') })
  const texto = rellenar(alAzar(frases), { autor, objetivo: objetivo ? arroba(objetivo) : '' })
  const mentions = objetivo ? [objetivo] : []
  const problemas = []
  const cfg = config()
  const video = await videoDeInteraccion(p.interaccion, { cantidad: cfg.buscador.resultados, memoria: cfg.buscador.memoria, filtro: cfg.buscador.filtro }, problemas)
  if (video) await responder({ video, gifPlayback: true, mimetype: 'video/mp4', caption: texto, mentions })
  else {
    // sin GIF igual se contesta: la frase sola
    await responder({ text: texto, mentions })
    if (problemas.length) anotar('error', { modulo: 'interacciones', comando: p.nombre, texto: `Sin GIF para /${p.nombre}: ${problemas.join('; ')}` })
  }
  console.log(`[${hora()}] interacción /${p.nombre} enviada a ${chat}${video ? '' : ' (sin GIF)'}`)
}

// ---------- /bot: administrar desde WhatsApp ----------

const SI = /^(on|si|sí|prender|encender|activar|1)$/i
const NO = /^(off|no|apagar|desactivar|pausar|0)$/i

function estadoDelBot(cfg, grupo) {
  const apagados = Object.entries(cfg.modulos).filter(([, v]) => !v).map(([k]) => MODULOS[k].nombre)
  const g = grupo ? cfg.grupos[grupo] : null
  return [
    `» ⊹ ${codigo('Estado del bot')} ⊹`,
    cita(cfg.general.activo ? 'Activo: contesta los comandos.' : 'En pausa: solo contesta al dueño y a los administradores.'),
    grupo ? cita(g && !g.activo ? 'En este grupo está apagado.' : 'En este grupo está prendido.') : '',
    apagados.length ? cita(`Apagado: ${apagados.join(', ')}.`) : cita('Todos los módulos prendidos.'),
    '',
    `» ⊹ ${codigo('Comandos para administrar')} ⊹`,
    '✧ `/bot pausar` · `/bot activar`',
    cita('Pausar o volver a prender el bot en todos lados.'),
    '✧ `/bot grupo on` · `/bot grupo off`',
    cita('Prender o apagar el bot solo en este grupo.'),
    '✧ `/bot modulo` _nombre_ `on|off`',
    cita(`Módulos: ${Object.keys(MODULOS).join(', ')}`),
    '✧ `/bot comando` _nombre_ `on|off`',
    cita('Prender o apagar un comando, por ejemplo: /bot comando bf off'),
    '✧ `/bot bloquear` _@persona_ · `/bot desbloquear` _@persona_',
    cita('Que el bot ignore (o vuelva a atender) a esa persona.'),
    '✧ `/bot admin` _@persona_ · `/bot quitar-admin` _@persona_',
    cita('Solo el dueño: sumar o sacar administradores.'),
    '',
    cita('Todo esto también se cambia desde la app la boticaria.'),
  ].filter((x) => x !== '').join('\n')
}

/** Números (o cuenta @lid) de la persona mencionada o citada. */
async function personaMencionada(sock, contenido) {
  const info = contenido?.extendedTextMessage?.contextInfo
  const jid = info?.mentionedJid?.[0] || info?.participant
  if (!jid) return null
  const numero = await numeroDe(sock, jid)
  return { jid, valor: numero || jid.replace(/:\d+(?=@)/, '') }
}

async function comandoBot(ctx, escrito, quien) {
  const { sock, m, contenido, responder, grupo } = ctx
  const cfg = config()
  const [accion = '', ...resto] = escrito.trim().split(/\s+/)
  const a = accion.toLowerCase()
  const decir = (texto) => responder({ text: texto })
  const sinPermiso = () => decir(cita('No tenés permiso para hacer eso. Pedíselo al dueño del bot.'))
  const autor = plano(m.pushName) || quien.numeros[0] || 'alguien'
  const hecho = (cambios, texto) => {
    cambiar(cambios, { quien: autor, texto })
    anotar('admin', { texto, quien: quien.numeros[0] || '', nombre: autor })
    return decir(`${negrita('Listo')}\n${cita(texto)}`)
  }
  if (!a || a === 'estado' || a === 'ayuda') return decir(estadoDelBot(cfg, grupo))
  if (/^(pausar|apagar|off|pausa)$/.test(a)) {
    if (!tienePermiso(quien, 'apagar')) return sinPermiso()
    return hecho([{ ruta: 'general.activo', valor: false }], `${autor} pausó el bot. Solo contesta al dueño y a los administradores hasta que se escriba /bot activar.`)
  }
  if (/^(activar|encender|prender|on|seguir)$/.test(a)) {
    if (!tienePermiso(quien, 'apagar')) return sinPermiso()
    return hecho([{ ruta: 'general.activo', valor: true }], `${autor} volvió a activar el bot.`)
  }
  if (a === 'grupo' || a === 'aca' || a === 'acá' || a === 'aqui' || a === 'aquí') {
    if (!grupo) return decir(cita('Eso se usa dentro de un grupo.'))
    if (!tienePermiso(quien, 'grupos')) return sinPermiso()
    const valor = resto[0] || ''
    if (!SI.test(valor) && !NO.test(valor)) return decir(cita('Escribí /bot grupo on o /bot grupo off.'))
    const prender = SI.test(valor)
    const nombre = ctx.nombreGrupo || cfg.grupos[grupo]?.nombre || ''
    return hecho(
      [{ ruta: `grupos.${grupo}`, valor: { ...(cfg.grupos[grupo] || {}), nombre, activo: prender, ...(prender && cfg.general.modoGrupos === 'permitidos' ? { permitido: true } : {}) } }],
      `${autor} ${prender ? 'prendió' : 'apagó'} el bot en este grupo${nombre ? ` (${nombre})` : ''}.`,
    )
  }
  if (a === 'modulo' || a === 'módulo') {
    if (!tienePermiso(quien, 'modulos')) return sinPermiso()
    const [nombre = '', valor = ''] = resto
    const id = Object.keys(MODULOS).find((k) => k === nombre.toLowerCase() || MODULOS[k].nombre.toLowerCase() === nombre.toLowerCase())
    if (!id || (!SI.test(valor) && !NO.test(valor))) return decir(cita(`Escribí /bot modulo nombre on|off. Módulos: ${Object.keys(MODULOS).join(', ')}`))
    return hecho([{ ruta: `modulos.${id}`, valor: SI.test(valor) }], `${autor} ${SI.test(valor) ? 'prendió' : 'apagó'} el módulo «${MODULOS[id].nombre}».`)
  }
  if (a === 'comando') {
    if (!tienePermiso(quien, 'comandos')) return sinPermiso()
    const [nombre = '', valor = ''] = resto
    const encontrado = buscarComando(cfg, limpiarNombreComando(nombre) || '')
    if (!encontrado || (!SI.test(valor) && !NO.test(valor))) return decir(cita('Escribí /bot comando nombre on|off. Ejemplo: /bot comando bf off'))
    if (encontrado.tipo === 'bot' && COMANDOS[encontrado.id].fijo) return decir(cita('Ese comando no se puede apagar.'))
    const prender = SI.test(valor)
    if (encontrado.tipo === 'bot') return hecho([{ ruta: `comandos.${encontrado.id}.activo`, valor: prender }], `${autor} ${prender ? 'prendió' : 'apagó'} el comando /${encontrado.id}.`)
    const lista = cfg.personalizados.map((p) => (p.id === encontrado.id ? { ...p, activo: prender } : p))
    return hecho([{ ruta: 'personalizados', valor: lista }], `${autor} ${prender ? 'prendió' : 'apagó'} el comando /${encontrado.comando.nombre}.`)
  }
  if (a === 'bloquear' || a === 'desbloquear') {
    if (!tienePermiso(quien, 'usuarios')) return sinPermiso()
    const persona = await personaMencionada(sock, contenido)
    if (!persona) return decir(cita(`Mencioná a la persona: /bot ${a} @nombre`))
    const otro = quienEs(cfg, { numeros: [persona.valor.replace(/\D/g, '')], jids: [persona.jid] })
    if (a === 'bloquear' && (otro.nivel === 'dueno' || (otro.nivel === 'admin' && quien.nivel !== 'dueno'))) return decir(cita('A esa persona no se la puede bloquear.'))
    const lista = cfg.usuarios.listaNegra.filter((x) => x !== persona.valor)
    if (a === 'bloquear') lista.push(persona.valor)
    return hecho([{ ruta: 'usuarios.listaNegra', valor: lista }], `${autor} ${a === 'bloquear' ? 'bloqueó' : 'desbloqueó'} a ${arroba(persona.jid)}.`)
  }
  if (a === 'admin' || a === 'quitar-admin' || a === 'quitaradmin') {
    if (quien.nivel !== 'dueno') return decir(cita('Solo el dueño del bot puede sumar o sacar administradores.'))
    const persona = await personaMencionada(sock, contenido)
    if (!persona) return decir(cita(`Mencioná a la persona: /bot ${a} @nombre`))
    let lista = cfg.usuarios.admins.filter((x) => x.numero !== persona.valor)
    if (a === 'admin') lista = [...lista, { numero: persona.valor, nombre: cfg.usuarios.conocidos[persona.valor] || '', permisos: Object.keys(PERMISOS_ADMIN).filter((p) => p !== 'apagar') }]
    return hecho([{ ruta: 'usuarios.admins', valor: lista }], `${autor} ${a === 'admin' ? 'hizo administrador a' : 'sacó de administrador a'} ${arroba(persona.jid)}.`)
  }
  return decir(estadoDelBot(cfg, grupo))
}

// ---------- quién escribe ----------

/** El número de una cuenta: directo si es @s.whatsapp.net, o preguntándole a WhatsApp si es @lid. */
async function numeroDe(sock, jid) {
  if (!jid) return ''
  const limpio = jid.replace(/:\d+(?=@)/, '')
  if (limpio.endsWith('@s.whatsapp.net')) return limpio.split('@')[0]
  if (limpio.endsWith('@lid')) {
    try {
      const pn = await sock.signalRepository?.lidMapping?.getPNForLID(limpio)
      if (pn) return String(pn).replace(/:\d+(?=@)/, '').split('@')[0]
    } catch {}
  }
  return ''
}

/** Quién escribió el mensaje: sus cuentas y números, y si es el dueño o un administrador. */
async function personaDe(sock, m) {
  const k = m.key
  const propia = Boolean(k.fromMe)
  const enGrupo = k.remoteJid?.endsWith('@g.us')
  const jids = (enGrupo ? [k.participant, k.participantAlt] : [k.remoteJid, k.remoteJidAlt]).filter(Boolean).map((j) => j.replace(/:\d+(?=@)/, ''))
  if (propia) jids.push(...[sock.user?.id, sock.user?.lid].filter(Boolean).map((j) => j.replace(/:\d+(?=@)/, '')))
  const numeros = [...new Set((await Promise.all(jids.map((j) => numeroDe(sock, j)))).filter(Boolean))]
  return quienEs(config(), { numeros, jids, propia })
}

const nombresDeGrupo = new Map() // jid -> { nombre, cuando }
const VENCE_NOMBRE_GRUPO_MS = 6 * 3600 * 1000
async function nombreDeGrupo(sock, jid) {
  const guardado = nombresDeGrupo.get(jid)
  if (guardado && Date.now() - guardado.cuando < VENCE_NOMBRE_GRUPO_MS) return guardado.nombre
  try {
    const datos = await conLimite(sock.groupMetadata(jid), 10000, 'sin respuesta')
    nombresDeGrupo.set(jid, { nombre: datos?.subject || '', cuando: Date.now() })
    return datos?.subject || ''
  } catch {
    return guardado?.nombre || ''
  }
}

const vistos = new Map() // "persona|grupo" -> cuándo se le contó al guardián
function contarQuienEs(quien, m, grupo, nombreGrupo) {
  const clave = `${quien.numeros[0] || quien.jids[0]}|${grupo}`
  if (Date.now() - (vistos.get(clave) || 0) < 10 * 60 * 1000) return
  vistos.set(clave, Date.now())
  conocer({
    usuario: { numero: quien.numeros[0] || '', jid: quien.jids[0] || '', nombre: plano(m.pushName).slice(0, 60) },
    grupo: grupo ? { jid: grupo, nombre: nombreGrupo } : null,
  })
}

// ---------- atender un mensaje ----------

export async function resolverChat(sock, m) {
  const jid = m.key.remoteJid
  if (!jid?.endsWith('@lid')) return jid
  try {
    return (await sock.signalRepository?.lidMapping?.getPNForLID(jid)) || jid
  } catch {
    return jid
  }
}

/** A qué módulo pertenece un comando del bot (para el historial y el estado de los módulos). */
function moduloDe(id, ctx) {
  if (id === 's') {
    const medio = buscarMedio(ctx.m, ctx.contenido)
    return medio ? (medio.tipo === 'video' ? 'stickers_video' : 'stickers') : 'stickers_texto'
  }
  return COMANDOS[id]?.modulo || 'sistema'
}

export async function atender(sock, m) {
  const contenido = normalizeMessageContent(m.message)
  // se quitan signos sueltos delante de la barra ("./s", "* /s", "•/s"): la gente los copia de la ayuda
  // y las marcas de formato que queden al final ("*/s*", "`/s`")
  const textoOriginal = textoDe(contenido).replace(/^[\s.*•·_~`'">-]+(?=[\/!])/, '').replace(/[\s*~`]+$/, '')
  recordarMedio(m, contenido) // se guarda aunque no traiga comando, por si es parte de un álbum
  const cfg = config()
  const esComando = /^[\/!.]/.test(textoOriginal)
  // sin comando solo interesa si hay respuestas automáticas o comandos con palabras clave
  const hayPalabras = cfg.respuestas.some((r) => r.activo) || cfg.personalizados.some((p) => p.activo && p.palabras.length)
  if (!esComando && (!hayPalabras || !textoOriginal || m.key.fromMe)) return

  const grupo = m.key.remoteJid?.endsWith('@g.us') ? m.key.remoteJid : ''
  const quien = await personaDe(sock, m)
  const texto = esComando ? traducirAlias(cfg, textoOriginal) : textoOriginal

  // qué se pidió: un comando propio, uno del bot, o (sin barra) palabras clave / respuesta automática
  let pedido = null
  if (esComando) {
    const propio = buscarComando(cfg, palabraDe(texto))
    if (propio?.tipo === 'propio') pedido = { tipo: 'propio', id: propio.id, comando: propio.comando }
    else {
      const delBot = identificar(texto)
      if (delBot) pedido = { tipo: 'bot', id: delBot.id, r: delBot.r }
    }
    if (!pedido) return // un comando que no existe: no se contesta nada
  } else {
    const normal = ` ${texto.toLowerCase()} `
    const conPalabra = cfg.personalizados.find((p) => p.activo && p.palabras.some((w) => normal.includes(` ${w} `)))
    if (conPalabra) pedido = { tipo: 'propio', id: conPalabra.id, comando: conPalabra, porPalabra: true }
  }

  const administrar = pedido?.tipo === 'bot' && pedido.id === 'bot' && esAdminODueno(quien)
  if (!atiende(cfg, quien, { grupo, administrar }).ok) return

  const chat = await resolverChat(sock, m)
  // Se manda por la conexión que esté viva en ese momento: si se cortó mientras se armaba el sticker,
  // espera a que vuelva en vez de perder el pedido. Y con límite, para que nunca quede colgado.
  let citar = true
  const responder = async (cuerpo) => {
    for (let intento = 0; ; intento++) {
      const actual = await conexionLista()
      try {
        return await conLimite(actual.sendMessage(chat, cuerpo, citar ? { quoted: m } : {}), 120000, 'WhatsApp tardó demasiado en recibir la respuesta.')
      } catch (error) {
        // Hay mensajes que WhatsApp no deja citar ("not-acceptable"): se contesta igual, sin la cita.
        if (citar && /not-acceptable/i.test(error?.message || '')) {
          console.log(`[${hora()}]   WhatsApp no aceptó la respuesta citando el mensaje, va sin cita (${m.key.id})`)
          citar = false
          continue
        }
        const cortada = /connection (closed|was lost|terminated)|stream errored/i.test(error?.message || '')
        if (!cortada || intento >= 1) throw error
        console.log(`[${hora()}]   se cortó la conexión al responder, reintento (${m.key.id})`)
        await esperar(4000)
      }
    }
  }

  // respuesta automática (mensajes sin comando)
  if (!pedido) {
    const r = elegirRespuesta(cfg, { texto, quien, grupo, chat, usadas: respuestasUsadas })
    if (!r) return
    try {
      citar = r.citar
      const frase = rellenar(alAzar(r.textos) || '', { autor: plano(m.pushName) || 'alguien' })
      const medio = alAzar(r.medios?.length ? r.medios : [r.medio].filter(Boolean)) // varias: una al azar
      if (medio) await mandarMedio(responder, medio, frase || undefined)
      else await responder({ text: frase })
      anotar('comando', { comando: `auto:${r.nombre}`, modulo: 'respuestas', quien: quien.numeros[0] || '', nombre: plano(m.pushName), chat: grupo || chat, ok: true, texto: `Respuesta automática «${r.nombre}»` })
    } catch (error) {
      anotar('error', { modulo: 'respuestas', comando: r.nombre, texto: `Respuesta automática «${r.nombre}»: ${error?.message || error}` })
    }
    return
  }

  // cuánto tardó WhatsApp en entregar el mensaje: separa la demora de la red de la del bot
  const llegada = segundosDe(m) ? Math.max(0, Math.round(Date.now() / 1000 - segundosDe(m))) : '?'
  console.log(`[${hora()}] pedido "${texto.slice(0, 40).replace(/\s+/g, ' ')}" (${m.key.id}) de ${chat}, llegó en ${llegada} s`)
  // Tras un corte, WhatsApp puede volver a entregar pedidos viejos que ya se atendieron: no se rehacen.
  if (llegada !== '?' && llegada > PEDIDO_VIEJO_S) {
    console.log(`[${hora()}] pedido viejo ignorado (${m.key.id})`)
    return
  }

  const nombreGrupo = grupo ? await nombreDeGrupo(sock, grupo) : ''
  contarQuienEs(quien, m, grupo, nombreGrupo)
  const ctx = { sock, m, contenido, chat, responder, grupo, nombreGrupo }
  const nombreComando = pedido.tipo === 'propio' ? pedido.comando.nombre : pedido.id
  const modulo = pedido.tipo === 'propio' ? moduloDePropio(pedido.comando) : moduloDe(pedido.id, ctx)
  const registro = { comando: nombreComando, modulo, quien: quien.numeros[0] || quien.jids[0] || '', nombre: plano(m.pushName).slice(0, 60), chat: grupo || chat, grupo: nombreGrupo }

  const permiso = puedeUsar(cfg, quien, pedido, { grupo })
  if (!permiso.ok) {
    console.log(`[${hora()}] /${nombreComando} sin permiso (${permiso.motivo})`)
    anotar('comando', { ...registro, ok: false, texto: `/${nombreComando}: ${permiso.mensaje}` })
    if (cfg.general.avisoSinPermiso && !pedido.porPalabra) await responder({ text: cita(permiso.mensaje) }).catch(() => {})
    return
  }

  const inicio = Date.now()
  try {
    await ejecutar(ctx, pedido, texto, quien)
    anotar('comando', { ...registro, ok: true, ms: Date.now() - inicio, texto: `/${nombreComando}` })
  } catch (error) {
    console.error(`[${hora()}] error:`, error?.message || error)
    anotar('error', { ...registro, ok: false, texto: `/${nombreComando}: ${error?.message || 'error desconocido'}` })
    const aviso = `${negrita('No pude hacerlo')}\n${cita(error?.message || 'error desconocido')}`
    await responder({ text: aviso }).catch(() => {})
  }
}

const respuestasUsadas = new Map()
setInterval(() => {
  const ahora = Date.now()
  for (const [clave, cuando] of respuestasUsadas) if (ahora - cuando > 86400000) respuestasUsadas.delete(clave)
}, 3600000).unref()

/** Hace lo que pide el comando (ya se revisó que la persona puede usarlo). */
async function ejecutar(ctx, pedido, texto, quien) {
  const { sock, m, contenido, chat, responder } = ctx
  const cfg = config()
  if (pedido.tipo === 'propio') {
    const p = pedido.comando
    const escrito = texto.replace(/^[\/!.]\s*[^\s*_~`]+/, '').trim()
    if (p.tipo === 'efecto') return conAviso(sock, chat, () => comandoEfecto(ctx, p, escrito))
    if (p.tipo === 'interaccion') return conAviso(sock, chat, () => comandoInteraccion(ctx, p))
    return comandoRespuesta(ctx, p)
  }
  const r = pedido.r
  switch (pedido.id) {
    case 'ayuda':
      return mandarAyuda(ctx, cfg, quien)
    case 'bot':
      return comandoBot(ctx, r[1] || '', quien)
    case 'economia': {
      // Economía: monedas de juego por grupo. Se identifica a cada persona por su cuenta dentro del grupo.
      const info = contenido?.extendedTextMessage?.contextInfo
      const juego = economia(texto, {
        grupo: m.key.remoteJid?.endsWith('@g.us') ? m.key.remoteJid : '',
        autor: m.key.participant || (m.key.fromMe ? sock.user?.lid || sock.user?.id : m.key.remoteJid),
        mencionado: info?.mentionedJid?.[0] || info?.participant || '',
      })
      if (!juego) return
      const { foto, ...mensaje } = juego
      // /economia va con la foto de perfil, como /foto; si no se puede ver, sale solo el texto
      const image = foto ? await fotoDePerfil(sock, foto) : null
      return responder(image ? { image, caption: mensaje.text, mentions: mensaje.mentions } : mensaje)
    }
    case 'foto':
      return conAviso(sock, chat, () => mandarFotoPerfil(ctx, r[1] || ''))
    case 'bf':
      return conAviso(sock, chat, () => buscarParaChat(ctx, r[1] || ''))
    case 'gif':
      return conAviso(sock, chat, () => buscarParaChat(ctx, r[1] || '', true))
    case 'buscar':
      return conAviso(sock, chat, () => bajarDeYoutube(ctx, 'mp3', r[1] || ''))
    case 'ins':
      return conAviso(sock, chat, () => bajarDeYoutube(ctx, 'enlace', r[1] || ''))
    case 'youtube':
    case 'youtube-m':
      return conAviso(sock, chat, () => bajarDeYoutube(ctx, pedido.id === 'youtube-m' ? 'musica' : 'video', r[2] || ''))
    case 'imagen':
      return conAviso(sock, chat, () => convertirAImagen(ctx))
    case 'circular':
      return conAviso(sock, chat, () => hacerCircular(ctx, r[1] || ''))
    case 'kill':
      return comandoExpulsar(ctx, r[1] || '', quien)
    case 'admitir':
      return responder(await admitir({ sock, m, contenido, grupo: ctx.grupo, texto: r[1] || '', esDuenoBot: quien.nivel === 'dueno' }))
    case 'mica':
      return conAviso(sock, chat, () => comandoMica(ctx, r[1] || '', quien))
    case 'sa': {
      const escrito = texto.replace(CMD_STICKER_AUDIO, '').replace(/^[\s*_.]+/, '').trim()
      return conAviso(sock, chat, () => hacerSticker(ctx, escrito, true))
    }
    case 's': {
      const escrito = texto.replace(CMD_STICKER, '').replace(/^[\s*_.]+/, '').trim()
      return conAviso(sock, chat, () => hacerSticker(ctx, escrito))
    }
  }
}

/** Para las pruebas: usar una conexión simulada. */
export function conexionDePrueba(sock) {
  conexionViva = sock
}

// ---------- pedidos del guardián (panel) ----------

/** Foto de ejemplo para la vista previa cuando el panel no manda una. */
async function fotoDeEjemplo() {
  const svg = '<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512"><rect width="512" height="512" fill="#8fb8a3"/><circle cx="256" cy="210" r="96" fill="#f3d2b3"/><rect x="128" y="320" width="256" height="200" rx="110" fill="#2f8f57"/></svg>'
  return Buffer.from(await sharp(Buffer.from(svg)).jpeg().toBuffer())
}

atenderPedido('vista_previa', async ({ version, foto }) => {
  const limpia = normalizar({ plantillas: [{ id: 'vista', versiones: [{ id: 'v', ...version }] }] }).plantillas[0].versiones[0]
  const base = foto ? Buffer.from(String(foto).replace(/^data:[^,]*,/, ''), 'base64') : await fotoDeEjemplo()
  const imagen = await aplicarEfecto(base, limpia)
  return { imagen: imagen.toString('base64') }
})

atenderPedido('probar_busqueda', async ({ texto, tipo }) => {
  const cfg = config()
  const r = await resultadosDe(texto, { tipo: TIPOS_BUSQUEDA[tipo] ? tipo : 'todo', cantidad: cfg.buscador.resultados, filtro: cfg.buscador.filtro })
  return { buscador: r.buscador, resultados: r.resultados.slice(0, 40).map(({ url, mini }) => ({ url, mini })) }
})

atenderPedido('grupos', async () => {
  const sock = await conexionLista()
  const todos = await conLimite(sock.groupFetchAllParticipating(), 20000, 'WhatsApp no contestó la lista de grupos.')
  return {
    grupos: Object.values(todos || {}).map((g) => ({ jid: g.id, nombre: g.subject || '', participantes: g.participants?.length || 0 })),
  }
})

// ---------- conexión ----------

async function iniciar() {
  const { state, saveCreds } = await useMultiFileAuthState(CARPETA_SESION)
  // emitOwnEvents: false -> los mensajes que manda el bot no vuelven como eventos 'append'
  // (si no, al atender los 'append' el bot podría leer sus propias respuestas como comandos)
  const sock = makeWASocket({ auth: state, logger, markOnlineOnConnect: false, syncFullHistory: false, emitOwnEvents: false })

  sock.ev.on('creds.update', saveCreds)

  let reconectando = false // un mismo corte puede avisarse dos veces: no hay que abrir dos conexiones
  sock.ev.on('connection.update', ({ connection, lastDisconnect, qr }) => {
    if (qr) {
      console.log(`\n[${hora()}] Escaneá este código desde WhatsApp → Dispositivos vinculados → Vincular un dispositivo:\n`)
      qrcode.generate(qr, { small: true })
    }
    if (connection === 'open') {
      conexionViva = sock
      console.log(`\n[${hora()}] Bot conectado. Escribí /ayuda en cualquier chat para ver los comandos.\n`)
      anotar('conexion', { texto: 'Conectado a WhatsApp.' })
    }
    if (connection === 'close') {
      if (conexionViva === sock) conexionViva = null
      const codigo = lastDisconnect?.error?.output?.statusCode
      const motivo = lastDisconnect?.error?.message || ''
      if (esSesionCerrada(codigo)) {
        console.log(`Sesión cerrada (${codigo})${motivo ? `: ${motivo}` : ''}. Hay que vincular de nuevo.`)
        anotar('conexion', { texto: `WhatsApp cerró la sesión (${codigo}). Hay que vincular de nuevo.` })
        setTimeout(() => process.exit(1), 300) // el guardián borra la sesión y avisa en la app
        return
      }
      if (reconectando) return
      reconectando = true
      console.log(`[${hora()}] Conexión cerrada (${codigo ?? 'sin código'})${motivo ? `: ${motivo}` : ''}, reconectando...`)
      anotar('conexion', { texto: `Se cortó la conexión (${codigo ?? 'sin código'}). Reconectando.` })
      setTimeout(arrancar, 3000)
    }
  })

  sock.ev.on('messages.upsert', ({ messages, type }) => {
    // 'notify' = llegó con el bot conectado. 'append' = llegó mientras el bot estaba desconectado o
    // reconectándose: se atienden igual; los muy viejos los frena PEDIDO_VIEJO_S y los repetidos, yaVisto.
    if (type !== 'notify' && type !== 'append') return
    for (const m of messages) {
      if (!m.message || m.key.remoteJid === 'status@broadcast') continue
      if (yaVisto(m.key.id)) continue
      if (esCopiaHD(m)) {
        console.log(`[${hora()}] copia HD de un mensaje ya recibido, ignorada (${m.key.id})`)
        continue
      }
      // sin "await": una descarga larga no frena los demás comandos
      atender(sock, m).catch((e) => console.error('Error atendiendo mensaje:', e?.message || e))
    }
  })
}

// Si abrir la conexión falla (sin internet, WhatsApp caído), se reintenta solo cada vez más espaciado.
let fallosSeguidos = 0
function arrancar() {
  iniciar().then(
    () => {
      fallosSeguidos = 0
    },
    (error) => {
      fallosSeguidos++
      const espera = Math.min(60, 5 * fallosSeguidos)
      console.error(`[${hora()}] No se pudo conectar (${error?.message || error}). Reintento en ${espera} s.`)
      setTimeout(arrancar, espera * 1000)
    },
  )
}

// Al importar este archivo desde una prueba (BOT_SIN_CONEXION=1) no se conecta a WhatsApp.
if (!process.env.BOT_SIN_CONEXION) {
  // Lo que se ve en la ventana también queda en bot.log, para poder revisar después qué pasó.
  // Se saltea el volcado de claves de la sesión que imprime la librería ("Closing session").
  // bot.log se escribe línea por línea de forma sincrónica a propósito: si el bot se cae, las últimas
  // líneas (las que explican por qué) quedan guardadas. Para que no llene el teléfono se rota: si pasa
  // de 2 MB se guarda como bot.log.1 y se empieza de nuevo. Se mira el tamaño al arrancar y cada 500 líneas.
  const ARCHIVO_LOG = 'bot.log'
  const MAX_LOG_BOT = 2 * 1024 * 1024
  let lineasDesdeChequeo = 0
  const rotarLog = () => {
    try {
      if (statSync(ARCHIVO_LOG).size > MAX_LOG_BOT) renameSync(ARCHIVO_LOG, `${ARCHIVO_LOG}.1`)
    } catch {} // todavía no existe, o no se pudo: se sigue escribiendo igual
  }
  const escribirLog = (linea) => {
    if (++lineasDesdeChequeo >= 500) {
      lineasDesdeChequeo = 0
      rotarLog()
    }
    appendFileSync(ARCHIVO_LOG, `${linea}\n`)
  }
  rotarLog()
  let ultimoAvisoDescifrado = 0
  for (const nivel of ['log', 'error']) {
    const original = console[nivel]
    console[nivel] = (...partes) => {
      original(...partes)
      try {
        let linea = format(...partes)
        if (/SessionEntry|privKey|[▄█▀]/.test(linea)) return
        // Los errores de descifrado de la librería ocupan decenas de renglones: se resumen en uno,
        // y como mucho uno cada medio minuto. Aparecen cuando WhatsApp reentrega un mensaje ya recibido.
        if (/Session error|Failed to decrypt|Bad MAC|MessageCounterError|session_cipher/.test(linea)) {
          if (Date.now() - ultimoAvisoDescifrado < 30000) return
          ultimoAvisoDescifrado = Date.now()
          linea = `[${hora()}] WhatsApp reentregó un mensaje que no se pudo descifrar (suele ser uno repetido)`
        }
        escribirLog(linea)
      } catch {}
    }
  }
  // un error suelto de la conexión no tiene que tirar abajo el bot
  process.on('unhandledRejection', (e) => console.error(`[${hora()}] error no atendido:`, e?.message || e))
  // Antes de conectarse se prepara la memoria del procesador de imágenes (ver capa/sharp).
  Promise.resolve(sharp.listo).catch(() => {}).finally(arrancar)
}
