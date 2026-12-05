// Comandos de administración de grupos: /kill (sacar a alguien) y /admitir (aprobar solicitudes de
// ingreso o agregar un número). Los puede usar un admin del grupo o el dueño del bot (esDuenoBot).
// El bot tiene que ser admin del grupo para poder hacer cualquiera de las dos cosas.
// Funciones de plogme usadas (lib/Socket/groups.js):
//   groupMetadata(jid)                                  metadata con participantes y flags de admin
//   groupParticipantsUpdate(jid, [jids], 'remove'|'add')
//   groupRequestParticipantsList(jid)                   solicitudes de ingreso pendientes
//   groupRequestParticipantsUpdate(jid, [jids], 'approve')
import { readdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { cita, negrita } from './formato.js'

const CARPETA_KILL = join(dirname(fileURLToPath(import.meta.url)), 'recursos', 'kill')

/** Parte de usuario de un jid: "549111:12@s.whatsapp.net" -> "549111". */
const parteUsuario = (jid) => String(jid || '').split('@')[0].split(':')[0]

/**
 * Si dos jids son la misma persona. WhatsApp puede usar @lid o @s.whatsapp.net para el mismo
 * usuario: se compara el número y, si no coincide, los campos id/lid/phoneNumber de cada participante.
 */
function mismoUsuario(a, b, participantes = []) {
  const ua = parteUsuario(a)
  const ub = parteUsuario(b)
  if (!ua || !ub) return false
  if (ua === ub) return true
  return participantes.some(p => {
    const ids = [p.id, p.lid, p.phoneNumber, p.jid].map(parteUsuario).filter(Boolean)
    return ids.includes(ua) && ids.includes(ub)
  })
}

const esAdmin = (p) => p?.admin === 'admin' || p?.admin === 'superadmin'

/** Participante de la metadata que corresponde a un jid. */
const buscarParticipante = (jid, participantes) =>
  participantes.find(p => mismoUsuario(jid, p.id, participantes)) || null

/** Participante que es el propio bot (sock.user.id o sock.user.lid). */
function buscarBot(sock, participantes) {
  const propios = [sock.user?.id, sock.user?.lid].filter(Boolean)
  return participantes.find(p => propios.some(j => mismoUsuario(j, p.id, participantes))) || null
}

/** Quien mandó el mensaje, dentro de la metadata del grupo (puede venir como @lid o como número). */
function buscarAutor(m, participantes) {
  const jids = [m.key?.participant, m.key?.participantAlt].filter(Boolean)
  for (const jid of jids) {
    const p = buscarParticipante(jid, participantes)
    if (p) return p
  }
  return null
}

/** Número a mostrar de un participante (si es @lid y no trae número, queda el id). */
const numeroDe = (p) => parteUsuario(p.phoneNumber || p.id)

/** Lee los participantes del grupo; null si falla. */
async function leerParticipantes(sock, chat) {
  try {
    const meta = await sock.groupMetadata(chat)
    return meta?.participants || null
  } catch {
    return null
  }
}

/** contextInfo del mensaje (puede estar dentro del tipo de mensaje, p. ej. extendedTextMessage). */
function contextoDe(contenido) {
  if (!contenido) return {}
  if (contenido.contextInfo) return contenido.contextInfo
  const interno = Object.values(contenido).find(v => v?.contextInfo)
  return interno?.contextInfo || {}
}

/** Primer número de 8+ dígitos del texto, o null. */
const numeroEscrito = (texto) => String(texto || '').replace(/[\s+-]/g, '').match(/\d{8,}/)?.[0] || null

/**
 * A quién se aplica el comando. Prioridad: @mención, mensaje citado, número escrito.
 * Devuelve { participante } o { error }.
 */
function resolverDestino({ contenido, texto, participantes }) {
  const ctx = contextoDe(contenido)
  if (ctx.mentionedJid?.[0]) {
    const p = buscarParticipante(ctx.mentionedJid[0], participantes)
    return p ? { participante: p } : { error: 'Esa persona no está en el grupo.' }
  }
  if (ctx.participant) {
    const p = buscarParticipante(ctx.participant, participantes)
    return p ? { participante: p } : { error: 'Esa persona no está en el grupo.' }
  }
  const numero = numeroEscrito(texto)
  if (numero) {
    const p = participantes.find(x =>
      parteUsuario(x.id) === numero || parteUsuario(x.phoneNumber) === numero || parteUsuario(x.lid) === numero)
    return p ? { participante: p } : { error: 'Ese número no está en el grupo.' }
  }
  return { error: 'Decime a quién saco: mencionalo con @, respondé a su mensaje o escribí su número.' }
}

/**
 * Chequeos comunes: está en un grupo, el bot es admin y quien pide es admin (o dueño del bot).
 * Devuelve { chat, participantes } o { text } con el mensaje de rechazo.
 */
async function verificar({ sock, m, grupo, esDuenoBot, necesidad, permiso }) {
  const chat = grupo || m?.key?.remoteJid || ''
  if (!chat.endsWith('@g.us')) return { text: cita('Esto solo funciona en grupos.') }
  const participantes = await leerParticipantes(sock, chat)
  if (!participantes) return { text: cita('No pude leer los datos del grupo. Probá de nuevo.') }
  const bot = buscarBot(sock, participantes)
  if (!esAdmin(bot)) return { text: cita(`No puedo ${necesidad}: necesito ser admin del grupo.`) }
  if (!esDuenoBot && !esAdmin(buscarAutor(m, participantes))) {
    return { text: cita(`Solo los admins del grupo pueden usar ${permiso}.`) }
  }
  return { chat, participantes, bot }
}

/**
 * /kill: saca a una persona del grupo. No saca al bot, ni al dueño del grupo, ni a otro admin.
 * Devuelve { text, mentions? }.
 */
export async function expulsar({ sock, m, contenido, grupo, texto, esDuenoBot = false }) {
  const previo = await verificar({ sock, m, grupo, esDuenoBot, necesidad: 'sacar a nadie', permiso: '/kill' })
  if (previo.text) return previo
  const { chat, participantes, bot } = previo

  const destino = resolverDestino({ contenido, texto, participantes })
  if (destino.error) return { text: cita(destino.error) }
  const obj = destino.participante
  const etiqueta = `@${numeroDe(obj)}`

  if (mismoUsuario(obj.id, bot.id, participantes)) return { text: cita('No me puedo sacar a mí mismo.') }
  if (esAdmin(obj)) return { text: cita(`No puedo sacar a ${etiqueta} porque es admin.`), mentions: [obj.id] }

  try {
    const res = await sock.groupParticipantsUpdate(chat, [obj.id], 'remove')
    const estado = String(res?.[0]?.status)
    if (estado === '200') {
      return { text: `${negrita('Listo')}\n${cita(`Saqué a ${etiqueta} del grupo.`)}`, mentions: [obj.id], ok: true }
    }
    return { text: cita(`No pude sacar a ${etiqueta} (código ${res?.[0]?.status ?? 'sin respuesta'}).`), mentions: [obj.id] }
  } catch (error) {
    return { text: cita(`No pude sacar a ${etiqueta}: ${error.message}`), mentions: [obj.id] }
  }
}

/**
 * /admitir: sin argumentos aprueba todas las solicitudes de ingreso pendientes. Con un número, aprueba
 * esa solicitud o, si no hay, intenta agregarla directamente. Devuelve { text, mentions? }.
 */
export async function admitir({ sock, m, contenido, grupo, texto, esDuenoBot = false }) {
  const previo = await verificar({ sock, m, grupo, esDuenoBot, necesidad: 'admitir a nadie', permiso: '/admitir' })
  if (previo.text) return previo
  const { chat } = previo

  const escrito = String(texto || '').trim()
  const numero = numeroEscrito(escrito)
  if (escrito && !numero) return { text: cita('Escribí el número de la persona, por ejemplo: /admitir 5492215555555.') }

  let pendientes
  try {
    pendientes = (await sock.groupRequestParticipantsList(chat)) || []
  } catch (error) {
    return { text: cita(`No pude leer las solicitudes de ingreso: ${error.message}`) }
  }

  if (numero) {
    const solicitud = pendientes.find(s => parteUsuario(s.jid) === numero)
    if (solicitud) return aprobar(sock, chat, [solicitud.jid])
    return agregar(sock, chat, numero)
  }

  if (!pendientes.length) return { text: cita('No hay solicitudes de ingreso pendientes.') }
  return aprobar(sock, chat, pendientes.map(s => s.jid))
}

/** Aprueba solicitudes pendientes y cuenta cuántas salieron bien. */
async function aprobar(sock, chat, jids) {
  let res
  try {
    res = (await sock.groupRequestParticipantsUpdate(chat, jids, 'approve')) || []
  } catch (error) {
    return { text: cita(`No pude admitir a nadie: ${error.message}`) }
  }
  const ok = res.filter(r => String(r.status) === '200').length
  const fallos = res.filter(r => String(r.status) !== '200').map(r => `${parteUsuario(r.jid)} (código ${r.status})`)
  let salida = `Admití a ${ok} persona${ok === 1 ? '' : 's'}.`
  if (fallos.length) salida += ` No se pudo con: ${fallos.join(', ')}.`
  return { text: `${negrita(ok > 0 ? 'Listo' : 'Ups')}\n${cita(salida)}` }
}

/** Agrega directamente a un número que no pidió entrar, y explica los códigos más comunes de WhatsApp. */
async function agregar(sock, chat, numero) {
  const jid = `${numero}@s.whatsapp.net`
  let estado
  try {
    const res = await sock.groupParticipantsUpdate(chat, [jid], 'add')
    estado = String(res?.[0]?.status)
  } catch (error) {
    return { text: cita(`No pude agregar a ${numero}: ${error.message}`) }
  }
  if (estado === '200') return { text: `${negrita('Listo')}\n${cita(`Agregué a @${numero} al grupo.`)}`, mentions: [jid] }
  if (estado === '403') {
    return { text: cita(`No pude agregar a ${numero}: su privacidad no deja agregarla directamente. Mandale el enlace de invitación del grupo para que entre.`) }
  }
  if (estado === '409') return { text: cita(`${numero} ya está en el grupo.`) }
  return { text: cita(`No pude agregar a ${numero} (código ${estado}).`) }
}

/**
 * Ruta de un gif al azar de recursos/kill/*.mp4 para festejar un /kill, o null si no hay ninguno.
 * index.js lo manda junto con el aviso cuando la expulsión salió bien (`ok: true`).
 */
export function gifDeExpulsion() {
  let archivos
  try {
    archivos = readdirSync(CARPETA_KILL).filter(f => f.toLowerCase().endsWith('.mp4'))
  } catch {
    return null
  }
  if (!archivos.length) return null
  return join(CARPETA_KILL, archivos[Math.floor(Math.random() * archivos.length)])
}
