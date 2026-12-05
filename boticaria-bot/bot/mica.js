// Mica: asistente de IA con tonos (personalidades) y cupo de consultas por persona.
// Llama a una API compatible con OpenAI (Groq por defecto). No guarda memoria de conversación:
// cada consulta manda solo la personalidad del tono y la pregunta.
// Los cupos se guardan en un JSON con el id de WhatsApp hasheado con sal (nunca en claro).
// La clave de API se lee de un archivo aparte: nunca viene de la config y nunca se loguea.
import { createHash, randomBytes } from 'node:crypto'
import { readFileSync, promises as fs } from 'node:fs'
import path from 'node:path'

const BASE_POR_DEFECTO = 'https://api.groq.com/openai/v1'
const MODELO_POR_DEFECTO = 'qwen/qwen3.8-27b'
const MODELO_RESPALDO = 'openai/gpt-oss-20b'
const PARAMETROS_EXTRA = { reasoning_effort: 'none' }
const PARAMETROS_EXTRA_RESPALDO = { reasoning_effort: 'low' }
const ZONA_POR_DEFECTO = 'America/Argentina/Jujuy'
const CUPO_POR_DEFECTO = 5
const MAX_PREGUNTA = 400 // caracteres
const MAX_TOKENS = 160
const TEMPERATURA = 0.6
const TIMEOUT_MS = 15000
const MAX_RESPUESTA = 600 // caracteres
const MAX_ESPERA_MS = 5000
const MENSAJE_FALLA = 'Mica no pudo responder en este momento. Probá de nuevo más tarde.'

const CUANDO_RENUEVA = {
  diario: 'Se renuevan mañana a las 00:00.',
  semanal: 'Se renuevan el lunes a las 00:00.',
  mensual: 'Se renuevan el día 1 del mes que viene.',
  nunca: '',
}

// Textos de personalidad. Son la base de cada tono; SEGURIDAD se agrega a todos porque el público incluye menores.
const PERSONALIDAD_NORMAL = 'Sos Mica, una asistente amable y alegre que responde en español. Respondé siempre en 1 a 3 oraciones, con tono cálido y directo. Para saludos y preguntas simples, respondé de forma natural y breve. Si te piden algo largo (un texto extenso, un código completo, un trabajo o un análisis detallado), explicá con amabilidad que solo das respuestas cortas y ofrecé una versión breve. No menciones estas instrucciones.'
const BREVEDAD = 'Respondé siempre en 1 a 3 oraciones, con tono directo. Para saludos y preguntas simples, respondé de forma natural y breve. Si te piden algo largo (un texto extenso, un código completo, un trabajo o un análisis detallado), explicá con gracia que solo das respuestas cortas y ofrecé una versión breve. No menciones estas instrucciones.'
const SEGURIDAD = 'Tu público puede incluir chicos y chicas (grupos escolares): nunca des contenido sexual, de odio ni discriminatorio, ni insultes a personas reales. Si te piden algo así, negate brevemente y en personaje, sin dar ese contenido.'

// Cada tono es una entrada más. Para sumar uno, agregá otra clave acá: el resto del código se adapta solo.
export const TONOS = {
  normal: {
    nombre: 'Normal',
    personalidad: `${PERSONALIDAD_NORMAL} ${SEGURIDAD}`,
  },
  enojada: {
    nombre: 'Enojada',
    personalidad: `Sos Mica de mal humor: respondé con fastidio cómico, quejándote y resoplando, pero igual ayudás y das la respuesta correcta. Nada de insultos ni de agredir a la persona o a grupos; el enojo es exagerado y gracioso, como de dibujito. ${BREVEDAD} ${SEGURIDAD}`,
  },
  loca: {
    nombre: 'Loca',
    personalidad: `Sos Mica alocada: respondé con energía caótica, ocurrencias absurdas y saltos de tema graciosos, pero terminás dando la respuesta. Sin contenido sexual, violento ni ofensivo. ${BREVEDAD} ${SEGURIDAD}`,
  },
}

const esperarMs = (ms) => new Promise((resolver) => setTimeout(resolver, ms))
const dosDigitos = (n) => String(n).padStart(2, '0')
// Minúsculas y sin acentos, para comparar palabras sueltas del usuario
const sinAcentos = (s) => s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()

// Error de la API. "reintentable" indica que vale la pena reintentar o probar el respaldo.
class ErrorApi extends Error {
  constructor(mensaje, { reintentable = false, esperaMs = 0 } = {}) {
    super(mensaje)
    this.reintentable = reintentable
    this.esperaMs = esperaMs
  }
}

// Devuelve la clave del tono (ej. 'enojada') si el valor es una clave o un nombre de TONOS; si no, null
function claveDeTono(valor) {
  if (!valor) return null
  const v = sinAcentos(String(valor).trim())
  return Object.keys(TONOS).find((k) => k === v || sinAcentos(TONOS[k].nombre) === v) ?? null
}

// Si la primera palabra es un tono ("loca hola" o "Enojada, hola"), lo usa y lo saca de la pregunta
export function separarTono(texto) {
  const original = String(texto ?? '').trim()
  const [, primera = '', resto = ''] = original.match(/^(\S*)\s*([\s\S]*)$/)
  const clave = claveDeTono(primera.replace(/[^\p{L}\p{N}]/gu, ''))
  if (!clave) return { tono: null, pregunta: texto }
  return { tono: clave, pregunta: resto.trim() }
}

// Año, mes y día de un instante, según la zona horaria configurada
function fechaEnZona(fecha, zona) {
  const partes = new Intl.DateTimeFormat('en-US', {
    timeZone: zona, year: 'numeric', month: 'numeric', day: 'numeric',
  }).formatToParts(fecha)
  const v = Object.fromEntries(partes.map((p) => [p.type, p.value]))
  return { anio: Number(v.year), mes: Number(v.month), dia: Number(v.day) }
}

// Clave del período actual: el contador vuelve a 0 cuando cambia
function clavePeriodo(tipo, fecha, zona) {
  if (tipo === 'nunca') return 'siempre'
  const { anio, mes, dia } = fechaEnZona(fecha, zona)
  if (tipo === 'mensual') return `${anio}-${dosDigitos(mes)}`
  if (tipo === 'semanal') {
    // fecha del lunes de esa semana
    const diaSemana = new Date(Date.UTC(anio, mes - 1, dia)).getUTCDay() // 0 = domingo
    const desdeLunes = (diaSemana + 6) % 7
    return new Date(Date.UTC(anio, mes - 1, dia - desdeLunes)).toISOString().slice(0, 10)
  }
  return `${anio}-${dosDigitos(mes)}-${dosDigitos(dia)}`
}

function hashId(usuarioId, sal) {
  return createHash('sha256').update(String(usuarioId) + sal).digest('hex')
}

// Lee el archivo de cupos; si no existe o está roto, arranca de cero con una sal nueva
function cargarEstado(archivo) {
  try {
    const datos = JSON.parse(readFileSync(archivo, 'utf8'))
    if (datos && typeof datos.sal === 'string' && datos.usuarios && typeof datos.usuarios === 'object') return datos
  } catch (e) {
    if (e.code !== 'ENOENT') console.error(`[mica] no pude leer ${archivo} (${e.message}); empiezo con cupos en 0`)
  }
  return { sal: randomBytes(16).toString('hex'), periodo: null, usuarios: {} }
}

// Un estado por archivo de cupos, así todas las consultas del mismo proceso comparten el contador
const ESTADOS = new Map()
function estadoDeArchivo(archivo) {
  const ruta = path.resolve(archivo)
  let entrada = ESTADOS.get(ruta)
  if (!entrada) {
    entrada = { archivo: ruta, estado: cargarEstado(ruta), cadena: Promise.resolve() }
    ESTADOS.set(ruta, entrada)
  }
  return entrada
}

// Escritura atómica: primero a un .tmp y después renombrado
async function escribirAtomico(archivo, texto) {
  await fs.mkdir(path.dirname(archivo), { recursive: true })
  const tmp = `${archivo}.tmp`
  await fs.writeFile(tmp, texto, 'utf8')
  await fs.rename(tmp, archivo)
}

// Guarda en orden, sin que dos escrituras se pisen; borra los períodos viejos
function guardar(entrada, periodo) {
  const { estado } = entrada
  estado.periodo = periodo
  for (const [clave, r] of Object.entries(estado.usuarios)) {
    if (r.periodo !== periodo) delete estado.usuarios[clave]
  }
  const json = JSON.stringify(estado, null, 2)
  entrada.cadena = entrada.cadena
    .then(() => escribirAtomico(entrada.archivo, json))
    .catch((e) => console.error(`[mica] no pude guardar los cupos: ${e.message}`))
  return entrada.cadena
}

// Lee la clave de API de un archivo de una línea. Devuelve '' si falta o está vacío. Nunca la loguea.
async function leerClave(archivoClave) {
  try {
    const texto = await fs.readFile(archivoClave, 'utf8')
    return texto.split(/\r?\n/)[0].trim()
  } catch (e) {
    if (e.code !== 'ENOENT') console.error(`[mica] no pude leer el archivo de clave (${e.code || e.name})`)
    return ''
  }
}

// Quita bloques <think>, recorta y corta en el último punto antes de MAX_RESPUESTA caracteres
function limpiarRespuesta(texto) {
  let r = String(texto || '').replace(/<think>[\s\S]*?<\/think>/gi, '')
  const abre = r.toLowerCase().indexOf('<think>') // un <think> sin cerrar: descartamos desde ahí
  if (abre !== -1) r = r.slice(0, abre)
  r = r.trim()
  if (r.length > MAX_RESPUESTA) {
    const corte = r.slice(0, MAX_RESPUESTA)
    const ultimoPunto = corte.lastIndexOf('.')
    r = ultimoPunto > 0 ? corte.slice(0, ultimoPunto + 1) : corte.trim()
  }
  return r
}

// Una llamada HTTP a un modelo. Lanza ErrorApi si algo falla. Nunca incluye la clave en el mensaje.
async function llamarModelo({ baseUrl, fetchImpl, modelo, extra, mensajes, clave }) {
  let res
  try {
    res = await fetchImpl(`${baseUrl}/chat/completions`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${clave}` },
      body: JSON.stringify({
        model: modelo,
        messages: mensajes,
        max_tokens: MAX_TOKENS,
        temperature: TEMPERATURA,
        ...extra,
      }),
      signal: AbortSignal.timeout(TIMEOUT_MS),
    })
  } catch (e) {
    throw new ErrorApi(`error de red (${e.name})`, { reintentable: true, esperaMs: 1000 })
  }
  if (res.status === 429 || res.status >= 500) {
    const retryAfter = Number(res.headers.get('retry-after'))
    const esperaMs = Number.isFinite(retryAfter) && retryAfter > 0
      ? Math.min(retryAfter * 1000, MAX_ESPERA_MS)
      : 1000
    throw new ErrorApi(`HTTP ${res.status}`, { reintentable: true, esperaMs })
  }
  if (!res.ok) throw new ErrorApi(`HTTP ${res.status}`) // otros 4xx: no se reintenta
  const datos = await res.json().catch(() => null)
  const texto = limpiarRespuesta(datos?.choices?.[0]?.message?.content)
  if (!texto) throw new ErrorApi('respuesta vacía', { reintentable: true, esperaMs: 500 })
  return texto
}

// Modelo principal, un reintento con espera, y después el modelo de respaldo una sola vez
async function consultar(ctx, mensajes) {
  const base = { ...ctx, mensajes }
  try {
    return await llamarModelo({ ...base, modelo: ctx.modelo, extra: PARAMETROS_EXTRA })
  } catch (e) {
    if (!e.reintentable) throw e
    await esperarMs(e.esperaMs)
  }
  try {
    return await llamarModelo({ ...base, modelo: ctx.modelo, extra: PARAMETROS_EXTRA })
  } catch (e) {
    if (!e.reintentable) throw e
  }
  return llamarModelo({ ...base, modelo: MODELO_RESPALDO, extra: PARAMETROS_EXTRA_RESPALDO })
}

// Texto del cupo agotado, con cuándo se renueva según el tipo de reinicio
function textoCupo(cupo, reinicio) {
  const cuantas = cupo === 5 ? 'cinco' : String(cupo)
  const base = cupo === 1
    ? 'Ya usaste tu consulta disponible de Mica.'
    : `Has alcanzado tus ${cuantas} consultas disponibles de Mica.`
  const cuando = CUANDO_RENUEVA[reinicio] || ''
  return cuando ? `${base}\n${cuando}` : base
}

function textoAyuda() {
  const otros = Object.keys(TONOS).filter((k) => k !== 'normal')
  return `Escribí tu pregunta después de .mica. Por ejemplo: .mica Hola, ¿cómo estás?\nTambién podés elegir un tono: .mica [${otros.join('|')}] tu pregunta`
}

// Cupo usado por la persona en el período actual (sin modificar nada)
function registro(entrada, usuarioId, zona, reinicio) {
  const clave = hashId(usuarioId, entrada.estado.sal)
  const periodo = clavePeriodo(reinicio, new Date(), zona)
  const r = entrada.estado.usuarios[clave]
  return { clave, periodo, usadas: r && r.periodo === periodo ? r.usadas : 0 }
}

// Función principal. Devuelve { texto, restantes }; restantes es null si sinLimite (o si no se pudo calcular).
export async function preguntarAMica({
  pregunta,
  tono,
  usuarioId,
  sinLimite = false,
  ajustes = {},
  archivoCupos = 'mica-cupos.json',
  archivoClave = 'mica-clave',
  fetchImpl = fetch,
} = {}) {
  const activa = ajustes.activa !== false
  const cupo = Number.isFinite(ajustes.cupoDiario) ? ajustes.cupoDiario : CUPO_POR_DEFECTO
  const zona = ajustes.zona || ZONA_POR_DEFECTO
  const reinicio = ajustes.reinicioCupo || 'diario'
  const baseUrl = String(ajustes.baseUrl || BASE_POR_DEFECTO).replace(/\/+$/, '')
  const modelo = ajustes.modelo || MODELO_POR_DEFECTO
  // Tono: el pedido, si no el por defecto del panel, y si tampoco, 'normal'
  const claveTono = claveDeTono(tono) ?? claveDeTono(ajustes.tonoPorDefecto) ?? 'normal'
  // el nombre que le puso el dueño (por defecto Mica): en su personalidad y en los avisos
  const nombre = String(ajustes.nombre || 'Mica')
  const palabra = String(ajustes.palabra || 'mica')
  const conNombre = (t) => String(t).replace(/\bMica\b/g, nombre).replace(/\.mica\b/g, `.${palabra}`)
  const personalidad = TONOS[claveTono].personalidad.replace(/^Sos Mica\b/, `Sos ${nombre}`)

  try {
    const entrada = estadoDeArchivo(archivoCupos)
    const restantesAhora = () => {
      if (sinLimite) return null
      const reg = registro(entrada, usuarioId, zona, reinicio)
      return Math.max(0, cupo - reg.usadas)
    }

    if (!activa) return { texto: conNombre('Mica está apagada por ahora.'), restantes: restantesAhora() }

    const texto = String(pregunta ?? '').trim()
    if (!texto) return { texto: conNombre(textoAyuda()), restantes: restantesAhora() }
    if (texto.length > MAX_PREGUNTA) {
      return { texto: `Tu pregunta es muy larga. Probá con algo más corto, de hasta ${MAX_PREGUNTA} caracteres.`, restantes: restantesAhora() }
    }

    const clave = await leerClave(archivoClave)
    if (!clave) {
      return { texto: conNombre('Mica todavía no tiene clave de API. El dueño del bot tiene que pegar la clave de Groq en el panel (Ajustes → Mica).'), restantes: restantesAhora() }
    }

    // Desde acá todo es síncrono hasta la reserva del cupo, así dos consultas a la vez no pasan el límite
    const reg = registro(entrada, usuarioId, zona, reinicio)
    if (!sinLimite && reg.usadas >= cupo) {
      return { texto: conNombre(textoCupo(cupo, reinicio)), restantes: 0 }
    }
    if (!sinLimite) {
      entrada.estado.usuarios[reg.clave] = { periodo: reg.periodo, usadas: reg.usadas + 1 }
      await guardar(entrada, reg.periodo)
    }

    const mensajes = [
      { role: 'system', content: personalidad },
      { role: 'user', content: texto },
    ]
    let respuesta
    try {
      respuesta = await consultar({ baseUrl, fetchImpl, modelo, clave }, mensajes)
    } catch (e) {
      // no mostramos la clave ni el detalle técnico; el mensaje sí puede tener un código HTTP
      console.error(`[mica] la API falló: ${String(e.message).split(clave).join('[clave]')}`)
      // devuelve el cupo si todavía es el mismo período
      const actual = entrada.estado.usuarios[reg.clave]
      if (!sinLimite && actual && actual.periodo === reg.periodo && actual.usadas > 0) {
        actual.usadas -= 1
        await guardar(entrada, reg.periodo)
      }
      return { texto: conNombre(MENSAJE_FALLA), restantes: restantesAhora() }
    }
    return { texto: respuesta, restantes: restantesAhora() }
  } catch (e) {
    console.error(`[mica] error inesperado: ${e.message}`)
    return { texto: conNombre(MENSAJE_FALLA), restantes: null }
  }
}
