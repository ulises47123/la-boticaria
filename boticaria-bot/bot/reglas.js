// Quién puede usar qué, dónde y cuándo. Todo sale de la configuración (config.js); acá no se
// guarda nada: son funciones que reciben la config y la situación y contestan sí o no (y por qué).

import { COMANDOS, mismoNumero } from './config.js'

/**
 * La persona que escribió. `numeros`: sus números conocidos (sin el @); `jids`: sus cuentas tal
 * cual llegan (pueden ser @lid, que no tienen número); `propia`: el mensaje salió de la cuenta del bot.
 */
export function quienEs(config, { numeros = [], jids = [], propia = false } = {}) {
  const persona = { numeros: numeros.filter(Boolean), jids: jids.filter(Boolean) }
  if (propia || coincide(config.usuarios.duenos, persona)) return { ...persona, nivel: 'dueno', admin: null }
  const admin = config.usuarios.admins.find((a) => coincide([a.numero], persona)) || null
  return { ...persona, nivel: admin ? 'admin' : 'todos', admin }
}

/** Si la persona está en la lista (que mezcla números y cuentas completas). */
export function coincide(lista, persona) {
  for (const valor of lista || []) {
    if (valor.includes('@')) {
      if (persona.jids?.includes(valor)) return true
      continue
    }
    if (persona.numeros?.some((n) => mismoNumero(n, valor))) return true
    // una cuenta @s.whatsapp.net trae el número adentro
    if (persona.jids?.some((j) => j.endsWith('@s.whatsapp.net') && mismoNumero(j.split('@')[0], valor))) return true
  }
  return false
}

export const esAdminODueno = (quien) => quien.nivel === 'dueno' || quien.nivel === 'admin'

/** El administrador tiene ese permiso (el dueño los tiene todos). */
export function tienePermiso(quien, permiso) {
  if (quien.nivel === 'dueno') return true
  return quien.nivel === 'admin' && Boolean(quien.admin?.permisos.includes(permiso))
}

// ---------- horario ----------

/** Día (0 = domingo) y minutos desde las 00:00 en la hora del teléfono. */
export function horaLocal(config, ahora = new Date()) {
  const { zona, desfase } = config.general
  if (zona) {
    try {
      const partes = Object.fromEntries(
        new Intl.DateTimeFormat('en-US', { timeZone: zona, hour12: false, weekday: 'short', hour: '2-digit', minute: '2-digit' })
          .formatToParts(ahora)
          .map((p) => [p.type, p.value]),
      )
      const dia = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].indexOf(partes.weekday)
      const horas = Number(partes.hour) % 24
      if (dia >= 0 && Number.isFinite(horas)) return { dia, minutos: horas * 60 + Number(partes.minute) }
    } catch {
      // zona que este Node no conoce: se usa el desfase
    }
  }
  const local = new Date(ahora.getTime() - desfase * 60000)
  return { dia: local.getUTCDay(), minutos: local.getUTCHours() * 60 + local.getUTCMinutes() }
}

const aMinutos = (hhmm) => Number(hhmm.slice(0, 2)) * 60 + Number(hhmm.slice(3, 5))

/** Si ahora está dentro del horario de funcionamiento (o no hay horario). Acepta horarios que pasan la medianoche. */
export function dentroDelHorario(config, ahora = new Date()) {
  const h = config.general.horario
  if (!h.activo) return true
  const { dia, minutos } = horaLocal(config, ahora)
  const desde = aMinutos(h.desde)
  const hasta = aMinutos(h.hasta)
  if (desde === hasta) return h.dias.includes(dia)
  if (desde < hasta) return h.dias.includes(dia) && minutos >= desde && minutos < hasta
  // pasa la medianoche (ej. 22:00 a 06:00): la madrugada cuenta como parte del día anterior
  if (minutos >= desde) return h.dias.includes(dia)
  if (minutos < hasta) return h.dias.includes((dia + 6) % 7)
  return false
}

// ---------- dónde y a quién responde ----------

/**
 * Primer filtro, para cualquier mensaje: si el bot tiene que prestarle atención en este chat a
 * esta persona. Lo que se corta acá se ignora en silencio (no se contesta nada).
 * `administrar`: es un /bot de alguien que puede administrar; pasa aunque el bot esté pausado.
 */
export function atiende(config, quien, { grupo = '', ahora = new Date(), administrar = false } = {}) {
  if (quien.nivel === 'dueno') return { ok: true }
  if (coincide(config.usuarios.listaNegra, quien)) return { ok: false, motivo: 'lista_negra' }
  const g = grupo ? config.grupos[grupo] : null
  if (g?.bloqueado) return { ok: false, motivo: 'grupo_bloqueado' }
  if (administrar && quien.nivel === 'admin') return { ok: true }
  if (!config.general.activo) return { ok: false, motivo: 'pausado' }
  if (grupo) {
    if (!config.general.grupos) return { ok: false, motivo: 'sin_grupos' }
    if (config.general.modoGrupos === 'permitidos' && !g?.permitido) return { ok: false, motivo: 'grupo_no_permitido' }
    if (g && !g.activo) return { ok: false, motivo: 'grupo_apagado' }
  } else if (!config.general.privados) {
    return { ok: false, motivo: 'sin_privados' }
  }
  if (!dentroDelHorario(config, ahora)) return { ok: false, motivo: 'fuera_de_horario' }
  if (config.usuarios.listaBlanca.activa && quien.nivel !== 'admin' && !coincide(config.usuarios.listaBlanca.numeros, quien)) {
    return { ok: false, motivo: 'lista_blanca' }
  }
  return { ok: true }
}

const MENSAJES = {
  modulo: 'Eso está apagado por ahora.',
  comando: 'Ese comando está apagado por ahora.',
  grupo_comando: 'En este grupo ese comando no está permitido.',
  solo_admins_grupo: 'En este grupo solo los administradores del bot pueden usar comandos.',
  admin: 'Solo los administradores del bot pueden usar ese comando.',
  dueno: 'Solo el dueño del bot puede usar ese comando.',
  donde: 'Ese comando no está disponible en este chat.',
  persona: 'No tenés permiso para usar ese comando.',
}

/**
 * Segundo filtro, para un comando ya reconocido. `comando`: { tipo: 'bot'|'propio', id, nombre }.
 * Devuelve { ok } o { ok: false, motivo, mensaje } (el mensaje es para contestarle a la persona).
 */
export function puedeUsar(config, quien, comando, { grupo = '' } = {}) {
  const no = (motivo) => ({ ok: false, motivo, mensaje: MENSAJES[motivo] })
  const ajustes = comando.tipo === 'bot' ? config.comandos[comando.id] : config.personalizados.find((p) => p.id === comando.id)
  if (!ajustes) return no('comando')
  const modulo = comando.tipo === 'bot' ? COMANDOS[comando.id]?.modulo : moduloDePropio(ajustes)
  if (modulo && !config.modulos[modulo]) return no('modulo')
  if (!ajustes.activo) return no('comando')
  const g = grupo ? config.grupos[grupo] : null
  const clave = comando.tipo === 'bot' ? comando.id : ajustes.nombre
  if (g?.comandosBloqueados.includes(clave) && quien.nivel !== 'dueno') return no('grupo_comando')
  const nivel = ajustes.nivel
  if (nivel === 'dueno' && quien.nivel !== 'dueno') return no('dueno')
  if (nivel === 'admin' && !esAdminODueno(quien)) return no('admin')
  if (g?.soloAdmins && !esAdminODueno(quien)) return no('solo_admins_grupo')
  if (quien.nivel === 'dueno') return { ok: true }
  const enGrupos = ajustes.grupos
  if (enGrupos.modo === 'solo' && !enGrupos.lista.includes(grupo)) return no('donde')
  if (enGrupos.modo === 'excepto' && grupo && enGrupos.lista.includes(grupo)) return no('donde')
  const personas = ajustes.usuarios
  if (personas.modo === 'solo' && !coincide(personas.lista, quien)) return no('persona')
  if (personas.modo === 'excepto' && coincide(personas.lista, quien)) return no('persona')
  return { ok: true }
}

export function moduloDePropio(p) {
  return p.tipo === 'interaccion' ? 'interacciones' : p.tipo === 'efecto' ? 'efectos' : 'personalizados'
}

// ---------- respuestas automáticas ----------

/** Minúsculas, sin tildes y con los signos cambiados por espacios: "¡Hóla, Juan!" -> " hola juan ". */
export function paraComparar(texto) {
  const plano = String(texto ?? '')
    .toLowerCase()
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[^\p{L}\p{N}]+/gu, ' ')
    .trim()
  return plano
}

// Terminaciones del español (sin tildes, porque se compara ya sin tildes), de la más larga a la más
// corta: verbos (caminaremos, caminando, caminé...), plurales y diminutivos. Sacándolas, palabras
// de la misma familia quedan con la misma raíz: caminar / caminando / caminaré -> «camin».
const TERMINACIONES = [
  'ariamos', 'eriamos', 'iriamos', 'ieramos', 'iesemos',
  'aremos', 'eremos', 'iremos', 'abamos', 'aramos', 'asemos', 'ariais', 'eriais', 'iriais',
  'arian', 'erian', 'irian', 'aseis', 'asteis', 'isteis', 'iendo', 'yendo', 'ieron', 'ieran', 'iesen',
  'arias', 'erias', 'irias', 'iamos', 'ando', 'aron', 'aran', 'eran', 'iran', 'aban', 'aras', 'eras', 'iras',
  'abas', 'amos', 'emos', 'imos', 'iais', 'aste', 'iste', 'itos', 'itas', 'ados', 'adas', 'idos', 'idas',
  'aria', 'eria', 'iria', 'ara', 'era', 'ira', 'are', 'ere', 'ire', 'aba', 'ado', 'ada', 'ido', 'ida',
  'ito', 'ita', 'ian', 'ias', 'ais', 'eis', 'ar', 'er', 'ir', 'an', 'en', 'as', 'es', 'os', 'ia', 'io',
  'o', 'a', 'e', 's',
]
const RAIZ_MINIMA = 3 // si sacar la terminación deja menos letras, la palabra se deja como está

/** Raíz de una palabra (ya pasada por paraComparar): «caminaremos» -> «camin». */
export function raiz(palabra) {
  for (const t of TERMINACIONES) {
    if (palabra.endsWith(t) && palabra.length - t.length >= RAIZ_MINIMA) return palabra.slice(0, -t.length)
  }
  return palabra
}

/**
 * Si el texto activa el disparador (palabra suelta, mensaje exacto o que empiece así).
 * Con `variantes`, cada palabra vale también conjugada o en plural (caminar = caminando = caminé).
 */
export function activa(disparador, textoPlano) {
  if (disparador.tipo === 'persona') return true // se controla aparte, por quién escribe
  const t = paraComparar(textoPlano)
  if (!t) return false
  const igualar = disparador.variantes ? (x) => x.split(' ').map(raiz).join(' ') : (x) => x
  const texto = igualar(t)
  return disparador.palabras.some((palabra) => {
    const p = igualar(paraComparar(palabra))
    if (!p) return false
    if (disparador.tipo === 'exacto') return texto === p
    if (disparador.tipo === 'empieza') return texto === p || texto.startsWith(`${p} `)
    return ` ${texto} `.includes(` ${p} `)
  })
}

/**
 * La respuesta automática que corresponde a este mensaje, o null. Solo una por mensaje (la primera
 * de la lista que encaje), para no llenar el chat. `usadas`: Map "id|chat" -> cuándo se usó.
 */
export function elegirRespuesta(config, { texto, quien, grupo = '', chat = '', ahora = Date.now(), usadas = new Map(), azar = Math.random }) {
  if (!config.modulos.respuestas) return null
  for (const r of config.respuestas) {
    if (!r.activo) continue
    if (r.donde === 'grupos' && !grupo) continue
    if (r.donde === 'privados' && grupo) continue
    if (grupo && r.grupos.modo === 'solo' && !r.grupos.lista.includes(grupo)) continue
    if (grupo && r.grupos.modo === 'excepto' && r.grupos.lista.includes(grupo)) continue
    if (r.disparador.tipo === 'persona') {
      if (!coincide(r.disparador.personas, quien)) continue
      // si además tiene palabras, tienen que estar
      if (r.disparador.palabras.length && !activa({ tipo: 'contiene', palabras: r.disparador.palabras, variantes: r.disparador.variantes }, texto)) continue
    } else if (!activa(r.disparador, texto)) continue
    const clave = `${r.id}|${chat}`
    if (r.espera && ahora - (usadas.get(clave) || 0) < r.espera * 1000) continue
    if (r.probabilidad < 100 && azar() * 100 >= r.probabilidad) continue
    usadas.set(clave, ahora)
    return r
  }
  return null
}

/** Uno al azar de la lista. */
export const alAzar = (lista, azar = Math.random) => (lista.length ? lista[Math.floor(azar() * lista.length)] : undefined)

/** Reemplaza {autor}, {objetivo} y similares en una frase. */
export function rellenar(frase, valores) {
  return String(frase ?? '').replace(/\{(\w+)\}/g, (todo, nombre) => (nombre in valores ? String(valores[nombre]) : todo))
}
