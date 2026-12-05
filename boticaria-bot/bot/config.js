// Configuración del bot: lo que se cambia desde el panel de la boticaria.
//
// Este archivo lo usan los dos lados:
//   - el guardián (capa/guardian.mjs), que la guarda en ~/.laboticaria/config.json y es el único
//     que escribe ese archivo;
//   - el bot (index.js, por medio de ajustes.js), que la lee y la aplica sin reiniciarse.
//
// `normalizar()` acepta cualquier cosa (un archivo viejo, a medio escribir o tocado a mano) y
// devuelve siempre una configuración completa y válida: lo que no se entiende se reemplaza por el
// valor de fábrica. `problemas()` dice en palabras simples qué estaba mal, para mostrarlo en el panel.

export const VERSION = 1

// ---------- catálogos ----------

/** Partes del bot que se pueden prender y apagar por separado. */
export const MODULOS = {
  stickers: { nombre: 'Stickers de fotos', descripcion: 'Convierte fotos en stickers (/s).' },
  stickers_video: { nombre: 'Stickers de videos', descripcion: 'Convierte videos y GIF en stickers con movimiento (/s).' },
  stickers_audio: { nombre: 'Stickers con sonido', descripcion: 'Stickers animados con el audio del video (/sa).' },
  stickers_texto: { nombre: 'Stickers de texto', descripcion: 'Stickers con lo que escribas (/s hola).' },
  descargas: { nombre: 'Música y videos', descripcion: 'Bajar de YouTube, Instagram, TikTok y otras páginas.' },
  buscador: { nombre: 'Buscador BF', descripcion: 'Buscar imágenes y GIF en internet (/bf y /gif).' },
  foto: { nombre: 'Fotos de perfil', descripcion: 'Ver la foto de perfil de alguien (/foto).' },
  juegos: { nombre: 'Juegos y economía', descripcion: 'Monedas, ruleta, robar, ranking... (solo en grupos).' },
  interacciones: { nombre: 'Interacciones con GIF', descripcion: 'Abrazar, saludar, golpear... a alguien con un GIF.' },
  efectos: { nombre: 'Efectos de fotos', descripcion: 'Comandos que le ponen un efecto a una foto (como /gey).' },
  personalizados: { nombre: 'Comandos propios', descripcion: 'Los comandos de respuesta que creaste vos.' },
  respuestas: { nombre: 'Respuestas automáticas', descripcion: 'Contestar solo cuando alguien escribe ciertas palabras.' },
  conversiones: { nombre: 'Conversiones', descripcion: 'Pasar un sticker a imagen (/imagen) y un video a mensaje circular (/circular).' },
  grupos_admin: { nombre: 'Administrar grupos', descripcion: 'Sacar gente del grupo (/kill) y aceptar solicitudes (/admitir). Solo los admins del grupo.' },
  mica: { nombre: 'Mica (IA)', descripcion: 'Asistente con inteligencia artificial (/mica), con preguntas por día para cada persona.' },
}

/** Tonos de Mica: la personalidad de cada uno está en mica.js. Acá solo los nombres, para el panel. */
export const TONOS_MICA = { normal: 'Normal', enojada: 'Enojada', loca: 'Loca' }

/**
 * Comandos que trae el bot. `nombres` son los que ya entiende (sin la barra); desde el panel se les
 * pueden sumar alias, apagarlos o cambiarles quién los puede usar.
 * `fijo`: no se puede apagar (sin /ayuda ni /bot no hay forma de manejar el bot desde WhatsApp).
 */
export const COMANDOS = {
  ayuda: { modulo: null, nombres: ['ayuda', 'help', 'menu', 'menú', 'comandos'], descripcion: 'Mostrar todos los comandos.', fijo: true },
  bot: { modulo: null, nombres: ['bot'], descripcion: 'Administrar el bot desde WhatsApp (dueño y administradores).', fijo: true },
  s: { modulo: null, modulos: ['stickers', 'stickers_video', 'stickers_texto'], nombres: ['s', 'sticker', 'stiker', 'stickers'], argumento: '<foto, video o texto>', descripcion: 'Hacer un sticker con la foto, el video o el texto.' },
  sa: { modulo: 'stickers_audio', nombres: ['sa', 'sticker-audio', 'con-sonido'], argumento: '<video con sonido>', descripcion: 'Sticker animado de hasta 12 s con el audio del video.' },
  buscar: { modulo: 'descargas', nombres: ['buscar', 'play', 'musica', 'música'], argumento: '[canción]', descripcion: 'Buscar una canción y recibirla como audio.' },
  'youtube-m': { modulo: 'descargas', nombres: ['youtube-m', 'yt-m'], argumento: '[nombre o enlace]', descripcion: 'Bajar solo el audio de un video de YouTube.' },
  youtube: { modulo: 'descargas', nombres: ['youtube', 'yt'], argumento: '[nombre o enlace]', descripcion: 'Bajar un video de YouTube.' },
  ins: { modulo: 'descargas', nombres: ['ins', 'insta', 'instagram', 'ig', 'tiktok', 'tt'], argumento: '[enlace]', descripcion: 'Bajar el video de Instagram, TikTok u otra página.' },
  bf: { modulo: 'buscador', nombres: ['bf'], argumento: '[foto|gif|dibujo|png] [búsqueda]', descripcion: 'Buscar una imagen. «/bf otra» manda otra de la última búsqueda.' },
  gif: { modulo: 'buscador', nombres: ['gif'], argumento: '[búsqueda]', descripcion: 'Buscar un GIF.' },
  foto: { modulo: 'foto', nombres: ['foto', 'perfil'], argumento: '<@mención>', descripcion: 'Ver la foto de perfil de alguien.' },
  imagen: { modulo: 'conversiones', nombres: ['imagen', 'toimg', 'toimage'], argumento: '<respondiendo a un sticker>', descripcion: 'Pasar un sticker a imagen.' },
  circular: { modulo: 'conversiones', nombres: ['circular', 'circulo', 'ptv'], argumento: '<video o enlace>', descripcion: 'Convertir un video en mensaje circular.' },
  kill: { modulo: 'grupos_admin', nombres: ['kill', 'sacar', 'expulsar', 'kick'], argumento: '<@mención>', descripcion: 'Sacar a alguien del grupo (solo admins del grupo).' },
  admitir: { modulo: 'grupos_admin', nombres: ['admitir', 'aceptar'], argumento: '[número]', descripcion: 'Aceptar las solicitudes para entrar al grupo, o agregar un número.' },
  mica: { modulo: 'mica', nombres: ['mica'], argumento: '[enojada|loca] <pregunta>', descripcion: 'Preguntarle algo a Mica, la asistente con IA.' },
  economia: { modulo: 'juegos', nombres: ['saldo', 'diario', 'trabajar', 'crimen', 'caraocruz', 'ruleta', 'depositar', 'retirar', 'pagar', 'robar', 'top', 'economia'], descripcion: 'Los comandos de monedas y juegos (ver /ayuda).', sinAlias: true },
}

/** Lo que un dueño puede dejar hacer a cada administrador. */
export const PERMISOS_ADMIN = {
  apagar: 'Pausar y encender el bot',
  modulos: 'Prender y apagar módulos',
  comandos: 'Prender y apagar comandos',
  grupos: 'Manejar el bot en los grupos',
  usuarios: 'Bloquear y desbloquear personas',
}

export const NIVELES = { todos: 'Todos', admin: 'Administradores', dueno: 'Solo el dueño' }

/** Tipos de búsqueda del buscador BF (lo que va en «/bf gif gatos»). */
export const TIPOS_BUSQUEDA = {
  todo: { nombre: 'Todo', palabras: [] },
  foto: { nombre: 'Fotos', palabras: ['foto', 'fotos'] },
  gif: { nombre: 'GIF', palabras: ['gif', 'gifs'] },
  dibujo: { nombre: 'Dibujos', palabras: ['dibujo', 'dibujos', 'clipart'] },
  png: { nombre: 'Sin fondo (PNG)', palabras: ['png', 'transparente', 'sinfondo'] },
  lineas: { nombre: 'Para pintar', palabras: ['lineas', 'líneas', 'colorear', 'pintar'] },
}

/** Categorías de GIF de reserva (nekos.best), por si la búsqueda en internet no encuentra nada. */
export const CATEGORIAS_GIF = [
  'angry', 'baka', 'bite', 'bleh', 'blowkiss', 'blush', 'bonk', 'bored', 'carry', 'clap', 'confused', 'cry',
  'cuddle', 'dance', 'facepalm', 'feed', 'handhold', 'handshake', 'happy', 'highfive', 'hug', 'kabedon', 'kick',
  'kiss', 'lappillow', 'laugh', 'lurk', 'nod', 'nom', 'nope', 'nya', 'pat', 'peck', 'poke', 'pout', 'punch',
  'run', 'salute', 'shake', 'shocked', 'shoot', 'shrug', 'sip', 'slap', 'sleep', 'smile', 'smug', 'spin',
  'stare', 'tableflip', 'teehee', 'think', 'thumbsup', 'tickle', 'wag', 'wave', 'wink', 'yawn', 'yeet',
]

export const FILTROS_CONTENIDO = { off: 'Sin filtro', moderate: 'Moderado', strict: 'Estricto' }

// ---------- valores de fábrica ----------

const accesoLibre = () => ({ modo: 'todos', lista: [] })

function interaccion(id, nombre, descripcion, busqueda, categoria, frases, frasesSolo) {
  return {
    id, nombre, alias: [], descripcion, categoria: 'Interacción', palabras: [], tipo: 'interaccion', activo: true,
    nivel: 'todos', grupos: accesoLibre(), usuarios: accesoLibre(),
    respuesta: { textos: [], medio: '' },
    efecto: { plantilla: '', origen: 'auto', salida: 'imagen', texto: '' },
    interaccion: { busqueda, categoria, frases, frasesSolo },
  }
}

export function deFabrica() {
  return {
    version: VERSION,
    revision: 0,
    general: {
      activo: true,
      privados: true,
      grupos: true,
      modoGrupos: 'todos', // 'todos' | 'permitidos' (solo los grupos marcados como permitidos)
      avisoSinPermiso: true,
      horario: { activo: false, desde: '08:00', hasta: '23:00', dias: [0, 1, 2, 3, 4, 5, 6] },
      zona: '', // zona horaria del teléfono (la pone el panel), para el horario
      desfase: 0, // minutos (Date#getTimezoneOffset), por si la zona no se entiende
    },
    usuarios: {
      duenos: [], // además de la propia cuenta del bot, que siempre es dueña
      admins: [], // [{ numero, nombre, permisos: [...] }]
      listaBlanca: { activa: false, numeros: [] },
      listaNegra: [],
      conocidos: {}, // numero -> nombre, para mostrar nombres en el panel
    },
    grupos: {}, // jid -> { nombre, activo, permitido, bloqueado, soloAdmins, comandosBloqueados: [] }
    modulos: Object.fromEntries(Object.keys(MODULOS).map((m) => [m, true])),
    comandos: {}, // id de COMANDOS -> { activo, nivel, alias, grupos, usuarios }
    personalizados: [
      {
        id: 'gey', nombre: 'gey', alias: [], descripcion: 'Igual que /foto, pero con la bandera arcoíris encima.',
        categoria: 'Efectos', palabras: [], tipo: 'efecto', activo: true, nivel: 'todos',
        grupos: accesoLibre(), usuarios: accesoLibre(),
        respuesta: { textos: [], medio: '' },
        efecto: { plantilla: 'arcoiris', origen: 'perfil', salida: 'imagen', texto: '' },
        interaccion: { busqueda: '', categoria: '', frases: [], frasesSolo: [] },
      },
      interaccion('matar', 'matar', 'Eliminar a alguien en una batalla ficticia.', 'anime kill gif', 'shoot',
        ['{autor} eliminó a {objetivo} en una batalla ficticia', '{autor} derrotó a {objetivo} sin piedad'], ['{autor} se tropezó solo y quedó fuera de combate']),
      interaccion('abrazar', 'abrazar', 'Darle un abrazo a alguien.', 'anime hug gif', 'hug',
        ['{autor} abrazó a {objetivo}', '{autor} le dio un abrazo enorme a {objetivo}'], ['{autor} se abrazó a sí mismo']),
      interaccion('besar', 'besar', 'Darle un beso a alguien.', 'anime kiss cheek gif', 'peck',
        ['{autor} le dio un beso a {objetivo}'], ['{autor} le tiró un beso al aire']),
      interaccion('golpear', 'golpear', 'Golpear a alguien (de mentira).', 'anime punch gif', 'punch',
        ['{autor} golpeó a {objetivo}', '{autor} le dio una piña a {objetivo}'], ['{autor} le pegó al aire']),
      interaccion('saludar', 'saludar', 'Saludar a alguien.', 'anime wave hello gif', 'wave',
        ['{autor} saludó a {objetivo}'], ['{autor} saludó a todos']),
      interaccion('acariciar', 'acariciar', 'Acariciarle la cabeza a alguien.', 'anime head pat gif', 'pat',
        ['{autor} acarició a {objetivo}'], ['{autor} se acarició la cabeza']),
      interaccion('huir', 'huir', 'Salir corriendo de alguien.', 'anime running away gif', 'run',
        ['{autor} salió corriendo de {objetivo}'], ['{autor} salió corriendo']),
      interaccion('felicitar', 'felicitar', 'Felicitar a alguien.', 'anime congratulations clap gif', 'clap',
        ['{autor} felicitó a {objetivo}', '¡{autor} aplaude a {objetivo}!'], ['{autor} se felicitó a sí mismo']),
    ],
    plantillas: [
      {
        id: 'arcoiris',
        nombre: 'Arcoíris',
        actual: 'v1',
        versiones: [
          {
            id: 'v1', nombre: 'Original', fecha: '2026-11-26T00:00:00.000Z',
            filtros: filtrosNeutros(),
            capas: [{ id: 'c1', tipo: 'imagen', medio: 'rec:arcoiris.jpg', x: 0.5, y: 0.5, ancho: 1, alto: 1, estirar: true, rotacion: 0, opacidad: 0.3, espejo: false }],
          },
        ],
      },
    ],
    respuestas: [],
    buscador: { resultados: 60, memoria: 300, filtro: 'off', tipoPorDefecto: 'todo' },
    registro: { maximo: 3000 },
    mica: { cupoDiario: 5, tonoPorDefecto: 'normal' },
    // cómo se presenta el bot: su nombre (también el de la IA, que contesta a /mica y a /<nombre>)
    // y lo que manda arriba de /ayuda: un saludo y una imagen o GIF de la galería
    presentacion: { nombre: 'Mica', saludo: '', medio: '' },
  }
}

export function filtrosNeutros() {
  return { brillo: 1, saturacion: 1, tono: 0, contraste: 1, gris: false, sepia: false, invertir: false, desenfoque: 0 }
}

// ---------- ayudas de validación ----------

const esObjeto = (x) => x !== null && typeof x === 'object' && !Array.isArray(x)
const booleano = (x, porDefecto) => (typeof x === 'boolean' ? x : porDefecto)
const numero = (x, min, max, porDefecto) => {
  const n = typeof x === 'number' ? x : typeof x === 'string' && x.trim() !== '' ? Number(x) : NaN
  return Number.isFinite(n) ? Math.min(max, Math.max(min, n)) : porDefecto
}
const texto = (x, largo, porDefecto = '') => (typeof x === 'string' ? x.replace(/\r/g, '').slice(0, largo) : porDefecto)
const unoDe = (x, opciones, porDefecto) => (opciones.includes(x) ? x : porDefecto)
const lista = (x, maximo, cadaUno) => (Array.isArray(x) ? x.map(cadaUno).filter((v) => v !== null && v !== undefined && v !== '').slice(0, maximo) : [])
const sinRepetir = (valores) => [...new Set(valores)]
const idValido = (x) => (typeof x === 'string' && /^[A-Za-z0-9_-]{1,40}$/.test(x) ? x : null)

/** Número de teléfono: solo dígitos, entre 8 y 15. Acepta "+54 9 388 412-3456". */
export function limpiarNumero(x) {
  const d = String(x ?? '').replace(/\D/g, '')
  return d.length >= 8 && d.length <= 15 ? d : null
}

/**
 * Dos números son la misma persona si coinciden los últimos 10 dígitos: así da igual si se
 * escribió con o sin el 9 de celular, con 0 o con el código de país.
 */
export function mismoNumero(a, b) {
  const x = String(a ?? '').replace(/\D/g, '')
  const y = String(b ?? '').replace(/\D/g, '')
  if (!x || !y) return false
  if (x.length >= 10 && y.length >= 10) return x.slice(-10) === y.slice(-10)
  return x === y
}

/** Nombre de comando: minúsculas, sin la barra, sin espacios. */
export function limpiarNombreComando(x) {
  const n = String(x ?? '').trim().toLowerCase().replace(/^[\/!.]+/, '').replace(/\s+/g, '-')
  return /^[a-z0-9ñáéíóúü_-]{1,24}$/.test(n) ? n : null
}

const hora = (x, porDefecto) => (typeof x === 'string' && /^([01]\d|2[0-3]):[0-5]\d$/.test(x) ? x : porDefecto)
const jidGrupo = (x) => (typeof x === 'string' && /^[\d-]{5,40}@g\.us$/.test(x) ? x : null)
/** En listas de personas se aceptan números o cuentas completas (las @lid no tienen número). */
const persona = (x) => {
  if (typeof x !== 'string') return null
  if (/^\d{5,20}@(lid|s\.whatsapp\.net)$/.test(x)) return x
  return limpiarNumero(x)
}

function acceso(x) {
  const a = esObjeto(x) ? x : {}
  return { modo: unoDe(a.modo, ['todos', 'solo', 'excepto'], 'todos'), lista: sinRepetir(lista(a.lista, 500, (v) => jidGrupo(v) || persona(v))) }
}

function filtros(x) {
  const f = esObjeto(x) ? x : {}
  const n = filtrosNeutros()
  return {
    brillo: numero(f.brillo, 0.2, 2, n.brillo),
    saturacion: numero(f.saturacion, 0, 3, n.saturacion),
    tono: numero(f.tono, -180, 180, n.tono),
    contraste: numero(f.contraste, 0.2, 2, n.contraste),
    gris: booleano(f.gris, false),
    sepia: booleano(f.sepia, false),
    invertir: booleano(f.invertir, false),
    desenfoque: numero(f.desenfoque, 0, 20, 0),
  }
}

const color = (x, porDefecto) => (typeof x === 'string' && /^#[0-9a-fA-F]{6}$/.test(x) ? x.toLowerCase() : porDefecto)
/** Referencia a una imagen: "med:<id>" (subida desde el panel) o "rec:<archivo>" (viene con el bot). */
export const referenciaMedio = (x) => (typeof x === 'string' && /^(med:[A-Za-z0-9_-]{1,40}|rec:[A-Za-z0-9_.-]{1,60})$/.test(x) ? x : '')

function capa(x, i) {
  if (!esObjeto(x)) return null
  const comun = {
    id: idValido(x.id) || `c${i + 1}`,
    x: numero(x.x, -1, 2, 0.5),
    y: numero(x.y, -1, 2, 0.5),
    rotacion: numero(x.rotacion, -360, 360, 0),
    opacidad: numero(x.opacidad, 0, 1, 1),
  }
  if (x.tipo === 'imagen') {
    const medio = referenciaMedio(x.medio)
    if (!medio) return null
    return { ...comun, tipo: 'imagen', medio, ancho: numero(x.ancho, 0.02, 4, 0.5), alto: numero(x.alto, 0.02, 4, 0.5), estirar: booleano(x.estirar, false), espejo: booleano(x.espejo, false) }
  }
  if (x.tipo === 'texto') {
    const t = texto(x.texto, 200).trim()
    if (!t) return null
    return { ...comun, tipo: 'texto', texto: t, tamano: numero(x.tamano, 0.02, 0.6, 0.12), color: color(x.color, '#ffffff'), borde: x.borde === '' ? '' : color(x.borde, '#000000') }
  }
  if (x.tipo === 'color') {
    return { ...comun, tipo: 'color', color: color(x.color, '#ff0000'), x: 0.5, y: 0.5, rotacion: 0 }
  }
  return null
}

function version(x, i) {
  if (!esObjeto(x)) return null
  const capas = lista(x.capas, 12, capa)
  // ids de capa sin repetir
  const vistos = new Set()
  for (const [n, c] of capas.entries()) {
    while (vistos.has(c.id)) c.id = `c${n + 1}${Math.random().toString(36).slice(2, 5)}`
    vistos.add(c.id)
  }
  return {
    id: idValido(x.id) || `v${i + 1}`,
    nombre: texto(x.nombre, 40).trim() || `Versión ${i + 1}`,
    fecha: typeof x.fecha === 'string' && !Number.isNaN(Date.parse(x.fecha)) ? x.fecha : new Date(0).toISOString(),
    filtros: filtros(x.filtros),
    capas,
  }
}

function plantilla(x) {
  if (!esObjeto(x)) return null
  const id = idValido(x.id)
  if (!id) return null
  const versiones = lista(x.versiones, 20, version)
  if (!versiones.length) versiones.push(version({ id: 'v1', nombre: 'Original', capas: [] }, 0))
  return {
    id,
    nombre: texto(x.nombre, 40).trim() || id,
    versiones,
    actual: versiones.some((v) => v.id === x.actual) ? x.actual : versiones[0].id,
  }
}

const textos = (x, maximo, largo) => lista(x, maximo, (t) => texto(t, largo).trim() || null)

function personalizado(x) {
  if (!esObjeto(x)) return null
  const nombre = limpiarNombreComando(x.nombre)
  const id = idValido(x.id)
  if (!nombre || !id) return null
  const tipo = unoDe(x.tipo, ['respuesta', 'efecto', 'interaccion'], 'respuesta')
  const r = esObjeto(x.respuesta) ? x.respuesta : {}
  const e = esObjeto(x.efecto) ? x.efecto : {}
  const i = esObjeto(x.interaccion) ? x.interaccion : {}
  return {
    id,
    nombre,
    alias: sinRepetir(lista(x.alias, 10, limpiarNombreComando)).filter((a) => a !== nombre),
    descripcion: texto(x.descripcion, 160).trim(),
    categoria: texto(x.categoria, 30).trim() || (tipo === 'interaccion' ? 'Interacción' : tipo === 'efecto' ? 'Efectos' : 'Otros'),
    palabras: sinRepetir(textos(x.palabras, 20, 40).map((p) => p.toLowerCase())),
    tipo,
    activo: booleano(x.activo, true),
    nivel: unoDe(x.nivel, Object.keys(NIVELES), 'todos'),
    grupos: acceso(x.grupos),
    usuarios: acceso(x.usuarios),
    respuesta: { textos: textos(r.textos, 20, 2000), medio: referenciaMedio(r.medio) },
    efecto: {
      plantilla: idValido(e.plantilla) || '',
      origen: unoDe(e.origen, ['auto', 'perfil', 'imagen', 'fija'], 'auto'),
      salida: unoDe(e.salida, ['imagen', 'sticker'], 'imagen'),
      texto: texto(e.texto, 300).trim(),
      fija: referenciaMedio(e.fija),
    },
    interaccion: {
      busqueda: texto(i.busqueda, 80).trim(),
      categoria: unoDe(i.categoria, CATEGORIAS_GIF, ''),
      frases: textos(i.frases, 20, 300),
      frasesSolo: textos(i.frasesSolo, 20, 300),
    },
  }
}

const MAX_MEDIOS_RESPUESTA = 50

function respuesta(x) {
  if (!esObjeto(x)) return null
  const id = idValido(x.id)
  if (!id) return null
  const d = esObjeto(x.disparador) ? x.disparador : {}
  // varias imágenes: el bot elige una al azar. Las configuraciones viejas solo tienen «medio».
  const medios = sinRepetir([referenciaMedio(x.medio), ...lista(x.medios, MAX_MEDIOS_RESPUESTA, referenciaMedio)].filter(Boolean)).slice(0, MAX_MEDIOS_RESPUESTA)
  return {
    id,
    nombre: texto(x.nombre, 40).trim() || 'Respuesta',
    activo: booleano(x.activo, true),
    disparador: {
      tipo: unoDe(d.tipo, ['contiene', 'exacto', 'empieza', 'persona'], 'contiene'),
      palabras: sinRepetir(textos(d.palabras, 30, 60).map((p) => p.toLowerCase())),
      variantes: booleano(d.variantes, false), // también conjugadas / en plural (caminar = caminando)
      personas: sinRepetir(lista(d.personas, 50, persona)),
    },
    donde: unoDe(x.donde, ['todos', 'grupos', 'privados'], 'todos'),
    grupos: acceso(x.grupos),
    textos: textos(x.textos, 20, 2000),
    medio: medios[0] || '',
    medios,
    espera: numero(x.espera, 0, 86400, 30),
    probabilidad: numero(x.probabilidad, 1, 100, 100),
    citar: booleano(x.citar, true),
  }
}

function grupo(x) {
  const g = esObjeto(x) ? x : {}
  return {
    nombre: texto(g.nombre, 100).trim(),
    activo: booleano(g.activo, true),
    permitido: booleano(g.permitido, false),
    bloqueado: booleano(g.bloqueado, false),
    soloAdmins: booleano(g.soloAdmins, false),
    comandosBloqueados: sinRepetir(lista(g.comandosBloqueados, 100, (c) => (typeof c === 'string' && /^[a-z0-9ñáéíóúü_-]{1,40}$/.test(c) ? c : null))),
  }
}

function admin(x) {
  if (!esObjeto(x)) return null
  const numeroLimpio = persona(x.numero)
  if (!numeroLimpio) return null
  return {
    numero: numeroLimpio,
    nombre: texto(x.nombre, 60).trim(),
    permisos: sinRepetir(lista(x.permisos, 10, (p) => (p in PERMISOS_ADMIN ? p : null))),
  }
}

// ---------- normalizar ----------

/** Devuelve siempre una configuración completa y válida a partir de lo que sea. */
export function normalizar(entrada) {
  const c = esObjeto(entrada) ? entrada : {}
  const fabrica = deFabrica()
  const g = esObjeto(c.general) ? c.general : {}
  const h = esObjeto(g.horario) ? g.horario : {}
  const u = esObjeto(c.usuarios) ? c.usuarios : {}
  const lb = esObjeto(u.listaBlanca) ? u.listaBlanca : {}
  const b = esObjeto(c.buscador) ? c.buscador : {}
  const reg = esObjeto(c.registro) ? c.registro : {}

  const salida = {
    version: VERSION,
    revision: numero(c.revision, 0, Number.MAX_SAFE_INTEGER, 0),
    general: {
      activo: booleano(g.activo, true),
      privados: booleano(g.privados, true),
      grupos: booleano(g.grupos, true),
      modoGrupos: unoDe(g.modoGrupos, ['todos', 'permitidos'], 'todos'),
      avisoSinPermiso: booleano(g.avisoSinPermiso, true),
      horario: {
        activo: booleano(h.activo, false),
        desde: hora(h.desde, '08:00'),
        hasta: hora(h.hasta, '23:00'),
        dias: sinRepetir(lista(h.dias, 7, (d) => (Number.isInteger(d) && d >= 0 && d <= 6 ? d : null))).sort(),
      },
      zona: typeof g.zona === 'string' && /^[A-Za-z_+\-/0-9]{1,60}$/.test(g.zona) ? g.zona : '',
      desfase: numero(g.desfase, -900, 900, 0),
    },
    usuarios: {
      duenos: sinRepetir(lista(u.duenos, 10, persona)),
      admins: [],
      listaBlanca: { activa: booleano(lb.activa, false), numeros: sinRepetir(lista(lb.numeros, 1000, persona)) },
      listaNegra: sinRepetir(lista(u.listaNegra, 1000, persona)),
      conocidos: {},
    },
    grupos: {},
    modulos: {},
    comandos: {},
    personalizados: [],
    plantillas: [],
    respuestas: [],
    buscador: {
      resultados: Math.round(numero(b.resultados, 10, 150, fabrica.buscador.resultados)),
      memoria: Math.round(numero(b.memoria, 0, 5000, fabrica.buscador.memoria)),
      filtro: unoDe(b.filtro, Object.keys(FILTROS_CONTENIDO), 'off'),
      tipoPorDefecto: unoDe(b.tipoPorDefecto, Object.keys(TIPOS_BUSQUEDA), 'todo'),
    },
    registro: { maximo: Math.round(numero(reg.maximo, 100, 20000, fabrica.registro.maximo)) },
    mica: {
      cupoDiario: Math.round(numero(esObjeto(c.mica) ? c.mica.cupoDiario : undefined, 1, 100, fabrica.mica.cupoDiario)),
      tonoPorDefecto: unoDe(esObjeto(c.mica) ? c.mica.tonoPorDefecto : undefined, Object.keys(TONOS_MICA), 'normal'),
    },
    presentacion: {
      nombre: nombreDelBot(esObjeto(c.presentacion) ? c.presentacion.nombre : undefined),
      saludo: texto(esObjeto(c.presentacion) ? c.presentacion.saludo : undefined, 1000).trim(),
      medio: referenciaMedio(esObjeto(c.presentacion) ? c.presentacion.medio : undefined),
    },
  }
  if (!Array.isArray(h.dias)) salida.general.horario.dias = fabrica.general.horario.dias

  // administradores sin repetir (por número)
  for (const a of lista(u.admins, 50, admin)) {
    if (!salida.usuarios.admins.some((x) => x.numero === a.numero || mismoNumero(x.numero, a.numero))) salida.usuarios.admins.push(a)
  }
  if (esObjeto(u.conocidos)) {
    for (const [n, nombre] of Object.entries(u.conocidos).slice(-2000)) {
      const p = persona(n)
      if (p && typeof nombre === 'string') salida.usuarios.conocidos[p] = nombre.slice(0, 60)
    }
  }
  if (esObjeto(c.grupos)) {
    for (const [jid, datos] of Object.entries(c.grupos).slice(0, 500)) {
      if (jidGrupo(jid)) salida.grupos[jid] = grupo(datos)
    }
  }
  const m = esObjeto(c.modulos) ? c.modulos : {}
  for (const id of Object.keys(MODULOS)) salida.modulos[id] = booleano(m[id], true)

  const cm = esObjeto(c.comandos) ? c.comandos : {}
  for (const [id, info] of Object.entries(COMANDOS)) {
    const x = esObjeto(cm[id]) ? cm[id] : {}
    salida.comandos[id] = {
      activo: info.fijo ? true : booleano(x.activo, true),
      nivel: id === 'bot' ? 'admin' : unoDe(x.nivel, Object.keys(NIVELES), 'todos'),
      alias: info.sinAlias ? [] : sinRepetir(lista(x.alias, 10, limpiarNombreComando)).filter((a) => !info.nombres.includes(a)),
      grupos: acceso(x.grupos),
      usuarios: acceso(x.usuarios),
    }
  }

  // plantillas antes que los comandos, para poder revisar a qué plantilla apunta cada efecto
  const idsPlantillas = new Set()
  for (const p of lista(Array.isArray(c.plantillas) ? c.plantillas : fabrica.plantillas, 60, plantilla)) {
    if (idsPlantillas.has(p.id)) continue
    idsPlantillas.add(p.id)
    salida.plantillas.push(p)
  }

  // comandos propios: sin ids ni nombres repetidos, y sin pisar a los del bot
  const ocupados = new Set(nombresDelBot(salida))
  const ids = new Set()
  for (const p of lista(Array.isArray(c.personalizados) ? c.personalizados : fabrica.personalizados, 200, personalizado)) {
    if (ids.has(p.id)) continue
    // Si el bot sumó un comando con el mismo nombre (pasó con /mica, /kill, /imagen…), el propio no se
    // pierde: pasa a llamarse /nombre-propio (o /nombre-propio2…).
    if (ocupados.has(p.nombre)) p.nombre = nombreLibre(p.nombre, ocupados)
    if (!p.nombre) continue
    p.alias = p.alias.filter((a) => !ocupados.has(a))
    ids.add(p.id)
    for (const n of [p.nombre, ...p.alias]) ocupados.add(n)
    salida.personalizados.push(p)
  }

  const idsRespuestas = new Set()
  for (const r of lista(c.respuestas, 200, respuesta)) {
    if (idsRespuestas.has(r.id)) continue
    idsRespuestas.add(r.id)
    salida.respuestas.push(r)
  }
  return salida
}

/** Un nombre de comando que no esté ocupado, a partir de otro: «kill» -> «kill-propio», «kill-propio2»… */
function nombreLibre(nombre, ocupados) {
  for (let i = 1; i < 100; i++) {
    const sufijo = i === 1 ? '-propio' : `-propio${i}`
    const n = limpiarNombreComando(nombre.slice(0, 24 - sufijo.length) + sufijo)
    if (n && !ocupados.has(n)) return n
  }
  return null
}

/** Todos los nombres que ya usa el bot (los propios y sus alias): no se pueden repetir. */
export function nombresDelBot(config) {
  const nombres = []
  for (const [cmd, info] of Object.entries(COMANDOS)) {
    nombres.push(...info.nombres, ...(config?.comandos?.[cmd]?.alias || []))
  }
  // los de economía se escriben de muchas formas: todos quedan reservados
  nombres.push('bal', 'balance', 'coins', 'monedas', 'daily', 'work', 'chambear', 'crime', 'coinflip', 'flip', 'cf',
    'roulette', 'rt', 'deposit', 'dep', 'd', 'withdraw', 'with', 'pay', 'dar', 'givecoins', 'rob', 'steal', 'baltop',
    'ranking', 'eboard', 'economía', 'einfo', 'economyinfo', 'stikers', 'stiker', 'stickers', 'stickeraudio', 'stikeraudio',
    'pinterest', 'pinteres', 'pin', 'sticker-s', 'sticker-m')
  return nombres
}

// ---------- problemas (para avisar en el panel) ----------

/**
 * Revisa lo que mandó el panel antes de guardarlo y devuelve una lista de problemas en palabras
 * simples. Vacía: está todo bien. Lo que no es grave (un campo de más, un número con espacios) lo
 * arregla `normalizar` sin quejarse.
 */
export function problemas(entrada) {
  const lista = []
  if (!esObjeto(entrada)) return ['La configuración llegó vacía o dañada.']
  const limpia = normalizar(entrada)
  const nombres = new Map()
  for (const n of nombresDelBot({ comandos: {} })) nombres.set(n, 'un comando del bot')
  for (const [cmd, x] of Object.entries(esObjeto(entrada.comandos) ? entrada.comandos : {})) {
    for (const a of Array.isArray(x?.alias) ? x.alias : []) {
      const n = limpiarNombreComando(a)
      if (!n) lista.push(`El alias «${a}» de /${cmd} no sirve: usá letras, números o guiones, sin espacios.`)
      else if (nombres.has(n) && !COMANDOS[cmd]?.nombres.includes(n)) lista.push(`El alias /${n} ya lo usa ${nombres.get(n)}.`)
      else if (n) nombres.set(n, `/${cmd}`)
    }
  }
  for (const p of Array.isArray(entrada.personalizados) ? entrada.personalizados : []) {
    const n = limpiarNombreComando(p?.nombre)
    if (!n) {
      lista.push(`El nombre «${p?.nombre ?? ''}» no sirve para un comando: usá letras, números o guiones, sin espacios (hasta 24).`)
      continue
    }
    if (nombres.has(n)) lista.push(`El nombre /${n} ya lo usa ${nombres.get(n)}.`)
    nombres.set(n, `el comando /${n}`)
    for (const a of Array.isArray(p.alias) ? p.alias : []) {
      const an = limpiarNombreComando(a)
      if (!an) lista.push(`El alias «${a}» de /${n} no sirve.`)
      else if (nombres.has(an)) lista.push(`El alias /${an} de /${n} ya lo usa ${nombres.get(an)}.`)
      else nombres.set(an, `/${n}`)
    }
    const tipo = p.tipo || 'respuesta'
    if (tipo === 'respuesta' && !(p.respuesta?.textos || []).some((t) => String(t).trim()) && !referenciaMedio(p.respuesta?.medio)) {
      lista.push(`/${n} no tiene ni mensaje ni imagen para responder.`)
    }
    if (tipo === 'efecto') {
      if (!p.efecto?.plantilla) lista.push(`/${n} es un efecto pero no tiene plantilla elegida.`)
      else if (!limpia.plantillas.some((x) => x.id === p.efecto.plantilla)) lista.push(`/${n} usa una plantilla que ya no existe.`)
      if (p.efecto?.origen === 'fija' && !referenciaMedio(p.efecto?.fija)) lista.push(`/${n} usa una foto fija pero no tiene foto elegida.`)
    }
    if (tipo === 'interaccion' && !(p.interaccion?.frases || []).some((t) => String(t).trim())) {
      lista.push(`/${n} necesita al menos una frase (por ejemplo: {autor} abrazó a {objetivo}).`)
    }
  }
  for (const r of Array.isArray(entrada.respuestas) ? entrada.respuestas : []) {
    const nombre = r?.nombre || 'una respuesta automática'
    const d = r?.disparador || {}
    if ((d.tipo || 'contiene') === 'persona') {
      if (!(d.personas || []).some(persona)) lista.push(`«${nombre}»: elegí al menos una persona.`)
    } else if (!(d.palabras || []).some((t) => String(t).trim())) {
      lista.push(`«${nombre}»: escribí al menos una palabra que la active.`)
    }
    if (!(r?.textos || []).some((t) => String(t).trim()) && !referenciaMedio(r?.medio) && !(r?.medios || []).some(referenciaMedio)) lista.push(`«${nombre}»: falta qué responder (un mensaje o una imagen).`)
  }
  const u = entrada.usuarios || {}
  for (const n of [...(u.duenos || []), ...(u.listaNegra || []), ...(u.listaBlanca?.numeros || [])]) {
    if (!persona(n)) lista.push(`El número «${n}» no se entiende. Escribilo completo, con el código de país.`)
  }
  for (const a of u.admins || []) {
    if (!persona(a?.numero)) lista.push(`El número del administrador «${a?.nombre || a?.numero || ''}» no se entiende.`)
  }
  const h = entrada.general?.horario
  if (h?.activo) {
    if (!hora(h.desde, null) || !hora(h.hasta, null)) lista.push('El horario tiene que estar escrito así: 08:00.')
    if (Array.isArray(h.dias) && !h.dias.length) lista.push('Elegí al menos un día del horario.')
  }
  return [...new Set(lista)]
}

// ---------- leer y cambiar partes ----------

/** Cambia un valor por su ruta ("general.activo", "grupos.123@g.us.activo"). Devuelve una copia. */
export function cambiarRuta(config, ruta, valor) {
  const copia = structuredClone(config)
  const partes = partirRuta(ruta)
  let lugar = copia
  for (const p of partes.slice(0, -1)) {
    if (!esObjeto(lugar[p])) lugar[p] = {}
    lugar = lugar[p]
  }
  lugar[partes.at(-1)] = valor
  return copia
}

export function leerRuta(config, ruta) {
  let lugar = config
  for (const p of partirRuta(ruta)) lugar = esObjeto(lugar) ? lugar[p] : undefined
  return lugar
}

/** "grupos.123-456@g.us.activo" -> ["grupos", "123-456@g.us", "activo"] (los jid llevan punto). */
function partirRuta(ruta) {
  const r = String(ruta)
  const jid = r.match(/^(grupos)\.([^.]+@g\.us)(?:\.(.+))?$/)
  if (jid) return [jid[1], jid[2], ...(jid[3] ? jid[3].split('.') : [])]
  return r.split('.')
}

/** El comando propio o del bot que se escribe así (sin barra), o null. */
/** El nombre con que se presenta el bot: letras, números y espacios, hasta 20. Vacío -> «Mica». */
export function nombreDelBot(x) {
  const n = typeof x === 'string' ? x.replace(/[^\p{L}\p{N} ._-]/gu, '').replace(/\s+/g, ' ').trim().slice(0, 20) : ''
  return n || 'Mica'
}

/** La palabra para hablarle por su nombre («Mika» -> "mika"), o '' si es mica o ya la usa otro comando. */
export function palabraDelBot(config) {
  const p = String(config?.presentacion?.nombre || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9-]/g, '').slice(0, 24)
  if (!p || p === 'mica' || buscarComando(config, p)) return ''
  return p
}

export function buscarComando(config, nombre) {
  const n = String(nombre || '').toLowerCase()
  for (const p of config.personalizados) {
    if (p.nombre === n || p.alias.includes(n)) return { tipo: 'propio', id: p.id, comando: p }
  }
  for (const [cmd, info] of Object.entries(COMANDOS)) {
    if (info.nombres.includes(n) || config.comandos[cmd]?.alias.includes(n)) return { tipo: 'bot', id: cmd, info }
  }
  return null
}
