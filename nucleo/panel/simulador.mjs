// Simulador mínimo del motor del bot para probar el panel (solo para desarrollo).
// Uso: node simulador.mjs                 -> http://127.0.0.1:8799/panel/
//      PUERTO=8801 node simulador.mjs     -> otro puerto
//      CLAVE=1234 node simulador.mjs      -> exige la cabecera X-Clave (para probar el 401)
//      ERROR_CARGA=1 node simulador.mjs   -> /propios trae error_carga (para probar ese aviso)
//      AYUDA_ERROR_CARGA=1 node simulador.mjs -> GET /ayuda trae error_carga (para probar ese aviso)
// Datos en memoria; los tiempos de vinculación y sincronización están acelerados.
// Limitación: los GIF se guardan tal cual; el navegador no los reproduce como MP4 (el panel muestra un aviso).
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import zlib from 'node:zlib';
import crypto from 'node:crypto';
import { fileURLToPath } from 'node:url';

const PUERTO = Number(process.env.PUERTO) || 8799;
const RAIZ_WEB = path.join(path.dirname(fileURLToPath(import.meta.url)), 'web');
const CLAVE = process.env.CLAVE || '';
const ERROR_CARGA = process.env.ERROR_CARGA === '1';
const VERSION = '1.2.0';

const TIPOS = { '.html': 'text/html; charset=utf-8', '.css': 'text/css; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.png': 'image/png' };

// ---------- estado en memoria ----------
let estado = 'desconectado';
let cuenta = '';
let renovaciones = 0;
let temporizador = null;
let fase = 'preparando';     // fase de sincronización simulada (se pisa en cada transición)
let progreso = -1;
let timerSync = null;
setTimeout(() => { if (fase === 'preparando') fase = null; }, 2500);   // arranque: "preparando" un rato

const ajustes = {
  responder: 'todos',
  permitidos: [],
  prefijos: ['/', '.', '!'],
  paquete_nombre: 'La boticaria',
  paquete_autor: 'Panel de prueba',
  pausado: false,
  reacciones: { activas: true, espera: '⏳', enviando: '📤', listo: '✅', error: '❌' },
  administradores: ['5491155550002@s.whatsapp.net'],
  juegos_activos: false,
  avanzadas_activas: false,
  comandos: { ayuda: true, sticker: true, clima: false },
};

// Comandos fijos y de juegos. "por_defecto" y "categoria" como en el contrato.
const COMANDOS = [
  { id: 'ayuda', nombre: '/ayuda', descripcion: 'Muestra los comandos disponibles.', ejemplo: '/ayuda', alias: ['help', 'menu', 'comandos'], categoria: 'basicos', por_defecto: true },
  { id: 'sticker', nombre: '/sticker', descripcion: 'Convierte una imagen en sticker.', ejemplo: 'Respondé una imagen con /sticker', categoria: 'basicos', por_defecto: true },
  { id: 'clima', nombre: '/clima', descripcion: 'Pronóstico de la ciudad.', ejemplo: '/clima Jujuy', categoria: 'basicos', por_defecto: false },
  { id: 'saldo', nombre: '/saldo', descripcion: 'Ver cuántas monedas tenés, o las de otra persona.', ejemplo: '/saldo @persona', alias: ['balance', 'bal', 'coins', 'monedas'], categoria: 'economia', por_defecto: false, solo_grupos: true },
  { id: 'diario', nombre: '/diario', descripcion: 'Cobra el premio del día.', ejemplo: '/diario', categoria: 'economia', por_defecto: false },
  { id: 'trabajar', nombre: '/trabajar', descripcion: 'Trabaja y gana monedas.', ejemplo: '/trabajar', categoria: 'economia', por_defecto: false },
  { id: 'crimen', nombre: '/crimen', descripcion: 'Arriesga monedas con un golpe.', ejemplo: '/crimen', categoria: 'economia', por_defecto: false },
  { id: 'top', nombre: '/top', descripcion: 'Ranking de monedas del grupo.', ejemplo: '/top', categoria: 'economia', por_defecto: false },
  { id: 'caraocruz', nombre: '/caraocruz', descripcion: 'Apuesta a cara o cruz.', ejemplo: '/caraocruz 50 cara', categoria: 'juegos', por_defecto: false },
  { id: 'ruleta', nombre: '/ruleta', descripcion: 'Gira la ruleta con tus monedas.', ejemplo: '/ruleta 100 rojo', categoria: 'juegos', por_defecto: false },
  { id: 'felicitar', nombre: '/felicitar', descripcion: 'Felicitar a alguien.', ejemplo: '/felicitar @persona', categoria: 'juegos', por_defecto: false },
  { id: 'robar', nombre: '/robar', descripcion: 'Intenta robar monedas a otra persona.', ejemplo: '/robar @persona', categoria: 'avanzadas', por_defecto: false },
  { id: 'kill', nombre: '/kill', descripcion: 'Acción avanzada sobre otra persona.', ejemplo: '/kill @persona', categoria: 'avanzadas', por_defecto: false },
  { id: 'admitir', nombre: '/admitir', descripcion: 'Admite a una persona que pidió entrar al grupo.', ejemplo: '/admitir @persona', categoria: 'grupo', por_defecto: true },
  { id: 'cerrar', nombre: 'Cerrar el grupo', descripcion: 'Solo los admins pueden escribir (el bot tiene que ser admin).', ejemplo: '.cerrar', categoria: 'grupo', por_defecto: true },
  { id: 'abrir', nombre: 'Abrir el grupo', descripcion: 'Todos pueden volver a escribir (el bot tiene que ser admin).', ejemplo: '.abrir', categoria: 'grupo', por_defecto: true },
  { id: 'promover', nombre: 'Dar admin', descripcion: 'Hace admin del grupo a una persona.', ejemplo: '.promover @persona', categoria: 'grupo', por_defecto: true },
  { id: 'degradar', nombre: 'Quitar admin', descripcion: 'Le saca el admin del grupo a una persona.', ejemplo: '.degradar @persona', categoria: 'grupo', por_defecto: true },
  { id: 'todos', nombre: 'Mencionar a todos', descripcion: 'Manda un aviso que les llega como mención a todos los del grupo.', ejemplo: '.todos mañana hay reunión', categoria: 'grupo', por_defecto: true },
  { id: 'eliminar', nombre: 'Borrar un mensaje', descripcion: 'Borra para todos el mensaje al que respondés.', ejemplo: '.eliminar  (respondiendo al mensaje)', categoria: 'grupo', por_defecto: true },
];

const JUEGOS_AJUSTES = {
  _nota: 'Valores de balance. Se guardan al cambiarlos; el bot los usa al responder.',
  caraocruz: { probabilidadCara: 0.5 },
  crimen: { acierto: 0.55, esperaMinutos: 60, premioMin: 50, premioMax: 300 },
  diario: { esperaMinutos: 1440, premio: 500 },
  ranking: { porPagina: 10 },
  robar: { probabilidad: 0.3, maximo: 200, esperaMinutos: 120 },
  trabajar: { esperaMinutos: 30, ganancia: 150 },
  ruleta: { apuestaMaxima: 1000 },
};

// Lista de comandos como la informa /ajustes (con el nombre del asistente al día)
function listaComandos() {
  const basicos = COMANDOS.filter((c) => c.categoria === 'basicos');
  const resto = COMANDOS.filter((c) => c.categoria !== 'basicos');
  const mica = { id: 'mica', nombre: ia.nombre + ' (IA)', descripcion: 'Responde una pregunta corta con inteligencia artificial.', ejemplo: '/' + ia.nombre.toLowerCase() + ' ¿qué hora es?', categoria: 'basicos', por_defecto: true };
  return [...basicos, mica, ...resto].map((c) => {
    const salida = { id: c.id, nombre: c.nombre, descripcion: c.descripcion, ejemplo: c.ejemplo, categoria: c.categoria, por_defecto: c.por_defecto };
    return salida;
  });
}

function encendidoJuego(c) {
  const maestro = c.categoria === 'avanzadas' ? ajustes.avanzadas_activas : (c.categoria === 'juegos' || c.categoria === 'economia') ? ajustes.juegos_activos : true;
  const valor = typeof ajustes.comandos[c.id] === 'boolean' ? ajustes.comandos[c.id] : c.por_defecto;
  return !!(maestro && valor);
}

function verAjustes() {
  return { ...ajustes, lista_comandos: listaComandos() };
}

const proveedores = [
  { id: 'openrouter', nombre: 'OpenRouter', url_base: 'https://openrouter.ai/api/v1', url_crear_clave: 'https://openrouter.ai/keys', url_docs: 'https://openrouter.ai/docs', modelo_por_defecto: 'meta-llama/llama-3.1-8b-instruct:free', prefijo_clave: 'sk-or-', gratis: 'Tiene modelos gratuitos' },
  { id: 'groq', nombre: 'Groq', url_base: 'https://api.groq.com/openai/v1', url_crear_clave: 'https://console.groq.com/keys', url_docs: 'https://console.groq.com/docs', modelo_por_defecto: 'llama-3.1-8b-instant', prefijo_clave: 'gsk_', gratis: true },
  { id: 'compatible', nombre: 'Compatible con OpenAI', url_base: '', url_crear_clave: '', url_docs: '', modelo_por_defecto: '', prefijo_clave: '', gratis: false },
];
const ia = {
  activo: true,
  nombre: 'Boti',
  prompt_activo: 'p1',
  memoria_mensajes: 10,
  memoria_minutos: 60,
  limite_diario: 0,
  max_tokens: 300,
  temperatura: 0.7,
  prompts: [
    { id: 'p1', nombre: 'Boticaria amable', texto: 'Sos {nombre}, asistente de {bot}. Hoy es {fecha}, {hora}. Respondé corto y en español rioplatense.' },
    { id: 'p2', nombre: 'Seria', texto: 'Respondé de forma técnica y breve.' },
  ],
  claves: [],
};
let secuencia = 1;
const enmascarar = (c) => c.slice(0, 6) + '…' + c.slice(-4);
const vista = (c) => ({ id: c.id, proveedor: c.proveedor, etiqueta: c.etiqueta, clave: enmascarar(c.clave), modelo: c.modelo, url_base: c.url_base, activa: c.activa, ultimo_error: c.ultimo_error, ultimo_uso: c.ultimo_uso });
const verIA = () => ({ ...ia, claves: ia.claves.map(vista), proveedores });

// ---------- PNG y GIF de prueba ----------
const TABLA_CRC = Array.from({ length: 256 }, (_, n) => { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; return c >>> 0; });
function crc32(buf) { let c = 0xffffffff; for (const b of buf) c = TABLA_CRC[(c ^ b) & 0xff] ^ (c >>> 8); return (c ^ 0xffffffff) >>> 0; }
function trozo(tipo, datos) {
  const len = Buffer.alloc(4); len.writeUInt32BE(datos.length);
  const td = Buffer.concat([Buffer.from(tipo, 'ascii'), datos]);
  const crc = Buffer.alloc(4); crc.writeUInt32BE(crc32(td));
  return Buffer.concat([len, td, crc]);
}
// Cuadrado de colores (n = semilla de patrón), con cuadrícula
function pngDibujo(n, lado = 160, escala = 8) {
  const filas = [];
  const cel = Math.floor(lado / escala);
  for (let y = 0; y < lado; y++) {
    const fila = Buffer.alloc(1 + lado * 3, 255); fila[0] = 0;
    for (let x = 0; x < lado; x++) {
      const gx = Math.floor(x / escala), gy = Math.floor(y / escala);
      const oscuro = (gx * 7 + gy * 13 + (gx ^ gy) + n) % 3 === 0 || (gx < 2 && gy < 2);
      const r = oscuro ? 20 : (60 * n + 90) % 255, g = oscuro ? 20 : (gx * 9 + 120) % 255, b = oscuro ? 20 : (gy * 11 + 160) % 255;
      fila[1 + x * 3] = r; fila[2 + x * 3] = g; fila[3 + x * 3] = b;
    }
    filas.push(fila);
  }
  void cel;
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(lado, 0); ihdr.writeUInt32BE(lado, 4); ihdr[8] = 8; ihdr[9] = 2; ihdr[10] = 0; ihdr[11] = 0; ihdr[12] = 0;
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    trozo('IHDR', ihdr),
    trozo('IDAT', zlib.deflateSync(Buffer.concat(filas))),
    trozo('IEND', Buffer.alloc(0)),
  ]);
}
// GIF mínimo válido de 1x1 (para probar la subida; el navegador no lo muestra como video)
const GIF_MINIMO = Buffer.from('474946383961010001000080000000ffffff21f90401000000002c00000000010001000002024401003b', 'hex');

// ---------- archivos propios (memoria) ----------
const LIMITES = { max_imagenes: 200, max_gifs: 50, max_comandos: 100, max_bytes_imagen: 5242880, max_bytes_gif: 8388608 };
const archivos = { imagen: [], gif: [] };   // { id, nombre, tipo, formato, bytes, ancho, alto, subido, data }
const comandosPropios = [];
function nuevoId() { return crypto.randomBytes(16).toString('hex'); }
function ahora() { return new Date().toISOString().replace(/\.\d+Z$/, '-03:00'); }
function registrarArchivo(tipo, nombre, data, formato, ancho, alto) {
  const a = { id: nuevoId(), nombre, tipo, formato, bytes: data.length, ancho, alto, subido: ahora(), data };
  archivos[tipo].push(a);
  return a;
}
const medidas = (buf) => (buf.length > 24 && buf.toString('ascii', 1, 4) === 'PNG') ? [buf.readUInt32BE(16), buf.readUInt32BE(20)] : [0, 0];
{
  // datos de ejemplo: dos imágenes y un GIF
  registrarArchivo('imagen', 'img1.png', pngDibujo(1, 160), 'png', 160, 160);
  registrarArchivo('imagen', 'img2.png', pngDibujo(2, 120), 'png', 120, 120);
  registrarArchivo('gif', 'anim.gif', GIF_MINIMO, 'gif', 1, 1);
  comandosPropios.push({
    id: nuevoId(), nombre: 'Hola con fotos', tipo: 'respuesta', disparos: ['hola'], con_prefijo: false, al_entrar: false, al_salir: false,
    textos: ['¡Hola {nombre}, bienvenido! 👋', 'Buenas {nombre}, ¿qué tal?'], imagenes: [archivos.imagen[0].id, archivos.imagen[1].id],
    gifs: [], pide_objetivo: false, texto_sin_objetivo: '', solo_grupos: false, espera_segundos: 1, activo: true,
  });
}
const buscarArchivo = (id) => archivos.imagen.find((a) => a.id === id) || archivos.gif.find((a) => a.id === id);
const quitarRef = (id) => {
  for (const c of comandosPropios) {
    c.imagenes = c.imagenes.filter((x) => x !== id);
    c.gifs = c.gifs.filter((x) => x !== id);
  }
};
function vistaPropios() {
  const salida = { limites: LIMITES, imagenes: archivos.imagen.map(sinDatos), gifs: archivos.gif.map(sinDatos), comandos: comandosPropios.map((c) => ({ ...c })) };
  if (ERROR_CARGA) salida.error_carga = 'comandos.json: línea 3, columna 1: se esperaba una coma (simulado)';
  return salida;
}
function sinDatos(a) {
  return { id: a.id, nombre: a.nombre, tipo: a.tipo, formato: a.formato, bytes: a.bytes, ancho: a.ancho, alto: a.alto, subido: a.subido };
}

// Revisa una plantilla de texto: solo {nombre}, {objetivo}, {grupo}, {bot}
function plantillasMalas(textos) {
  const malos = [];
  for (const t of textos) {
    for (const m of t.matchAll(/\{([^{}]*)\}/g)) {
      if (!['nombre', 'objetivo', 'grupo', 'bot'].includes(m[1]) && !malos.includes(m[0])) malos.push(m[0]);
    }
  }
  return malos;
}
const RESERVADAS = ['s', 'sa', 'imagen', 'bot', 'mica', 'saldo', 'kill', 'kick', 'admitir', 'ayuda', 'sticker'];

// Valida un comando propio (cuerpo ya sin id). Devuelve el texto del error o ''.
function problemaComando(c, idActual) {
  if (typeof c.nombre !== 'string' || !c.nombre.trim()) return 'Ponele un nombre al comando.';
  if (!['respuesta', 'accion'].includes(c.tipo || 'respuesta')) return 'El tipo tiene que ser respuesta o accion.';
  if (!Array.isArray(c.textos) || !c.textos.length) return 'Hace falta al menos un texto.';
  const malos = plantillasMalas(c.textos);
  if (malos.length) return 'Plantilla desconocida: ' + malos.join(', ') + '. Solo se admiten {nombre}, {objetivo}, {grupo} y {bot}.';
  for (const d of c.disparos || []) {
    if (RESERVADAS.includes(d)) return '«' + d + '» es una palabra reservada del bot.';
  }
  if (!(Number.isInteger(c.espera_segundos ?? 0) && (c.espera_segundos ?? 0) >= 0 && (c.espera_segundos ?? 0) <= 3600)) return 'La espera va de 0 a 3600 segundos.';
  for (const id of c.imagenes || []) if (!archivos.imagen.some((a) => a.id === id)) return 'Una imagen elegida ya no está en la biblioteca.';
  for (const id of c.gifs || []) if (!archivos.gif.some((a) => a.id === id)) return 'Un GIF elegido ya no está en la biblioteca.';
  const otro = comandosPropios.find((x) => x.id !== idActual && (x.disparos || []).some((d) => (c.disparos || []).includes(d)));
  if (otro) return 'La palabra «' + otro.disparos.find((d) => (c.disparos || []).includes(d)) + '» ya la usa «' + otro.nombre + '».';
  return '';
}

// ---------- multipart (mínimo, para el simulador) ----------
function leerMultipart(buf, contentType) {
  const m = /boundary=(?:"([^"]+)"|([^;]+))/i.exec(contentType || '');
  if (!m) return [];
  const sep = Buffer.from('--' + (m[1] || m[2]));
  const partes = [];
  let pos = buf.indexOf(sep);
  while (pos >= 0) {
    const ini = pos + sep.length;
    const fin = buf.indexOf(sep, ini);
    if (fin < 0) break;
    let bloque = buf.subarray(ini, fin);
    if (bloque.subarray(0, 2).toString() === '\r\n') bloque = bloque.subarray(2);
    if (bloque.subarray(bloque.length - 2).toString() === '\r\n') bloque = bloque.subarray(0, bloque.length - 2);
    const corte = bloque.indexOf('\r\n\r\n');
    if (corte >= 0) {
      const cab = bloque.subarray(0, corte).toString('utf8');
      const nombre = /name="([^"]*)"/.exec(cab);
      const archivo = /filename="([^"]*)"/.exec(cab);
      partes.push({ name: nombre ? nombre[1] : '', filename: archivo ? archivo[1] : null, data: bloque.subarray(corte + 4) });
    }
    pos = fin;
  }
  return partes;
}

// Clasifica un archivo subido por su contenido (no por la extensión)
function revisarSubida(tipo, nombre, data) {
  const max = tipo === 'imagen' ? LIMITES.max_bytes_imagen : LIMITES.max_bytes_gif;
  if (data.length > max) return { error: '«' + nombre + '» pesa más del máximo permitido.' };
  if (tipo === 'imagen') {
    const png = data.subarray(0, 8).toString('hex') === '89504e470d0a1a0a';
    const jpg = data[0] === 0xff && data[1] === 0xd8 && data[2] === 0xff;
    const webp = data.subarray(0, 4).toString() === 'RIFF' && data.subarray(8, 12).toString() === 'WEBP';
    if (!png && !jpg && !webp) return { error: '«' + nombre + '» no es una imagen JPEG, PNG o WEBP. Puede ser otro tipo de archivo con la extensión cambiada.' };
    const [ancho, alto] = png ? medidas(data) : [0, 0];
    return { formato: png ? 'png' : jpg ? 'jpg' : 'webp', ancho, alto };
  }
  const gif = data.subarray(0, 4).toString() === 'GIF8';
  const mp4 = data.subarray(4, 8).toString() === 'ftyp';
  if (!gif && !mp4) return { error: '«' + nombre + '» no es un GIF ni un MP4 corto.' };
  return { formato: gif ? 'gif' : 'mp4', ancho: gif ? data.readUInt16LE(6) : 0, alto: gif ? data.readUInt16LE(8) : 0 };
}

// ZIP sin compresión (para la exportación de prueba)
function zip(entradas) {
  const locales = [];
  const centrales = [];
  let offset = 0;
  for (const { nombre, data } of entradas) {
    const nb = Buffer.from(nombre, 'utf8');
    const crc = crc32(data);
    const loc = Buffer.alloc(30);
    loc.writeUInt32LE(0x04034b50, 0); loc.writeUInt16LE(20, 4); loc.writeUInt32LE(crc, 14);
    loc.writeUInt32LE(data.length, 18); loc.writeUInt32LE(data.length, 22); loc.writeUInt16LE(nb.length, 26);
    locales.push(loc, nb, data);
    const cen = Buffer.alloc(46);
    cen.writeUInt32LE(0x02014b50, 0); cen.writeUInt16LE(20, 4); cen.writeUInt16LE(20, 6); cen.writeUInt32LE(crc, 16);
    cen.writeUInt32LE(data.length, 20); cen.writeUInt32LE(data.length, 24); cen.writeUInt16LE(nb.length, 28);
    cen.writeUInt32LE(offset, 42);
    centrales.push(cen, nb);
    offset += 30 + nb.length + data.length;
  }
  const cdir = Buffer.concat(centrales);
  const fin = Buffer.alloc(22);
  fin.writeUInt32LE(0x06054b50, 0); fin.writeUInt16LE(entradas.length, 8); fin.writeUInt16LE(entradas.length, 10);
  fin.writeUInt32LE(cdir.length, 12); fin.writeUInt32LE(offset, 16);
  return Buffer.concat([...locales, cdir, fin]);
}

// ---------- utilidades HTTP ----------
function enviar(res, codigo, cuerpo, tipo = 'application/json; charset=utf-8', cabeceras = {}) {
  res.writeHead(codigo, { 'Content-Type': tipo, 'Cache-Control': 'no-store', ...cabeceras });
  res.end(typeof cuerpo === 'string' || Buffer.isBuffer(cuerpo) ? cuerpo : JSON.stringify(cuerpo));
}
const error = (res, codigo, texto) => enviar(res, codigo, { error: texto });
function leerBruto(req, limite) {
  return new Promise((ok, mal) => {
    const trozos = [];
    let total = 0;
    req.on('data', (t) => { total += t.length; if (total > limite) { req.destroy(); mal(new Error('grande')); } else trozos.push(t); });
    req.on('end', () => ok(Buffer.concat(trozos)));
    req.on('error', mal);
  });
}
async function leerCuerpo(req) {
  const buf = await leerBruto(req, 1e6);
  const datos = buf.toString('utf8');
  if (!datos) return {};
  return JSON.parse(datos);
}
function programar(fn, ms) {
  if (temporizador) clearTimeout(temporizador);
  temporizador = setTimeout(fn, ms);
}

// Sincronización simulada: "conectando" y luego "sincronizando" con progreso hasta "listo"
function sincronizar() {
  if (timerSync) clearInterval(timerSync);
  fase = 'conectando'; progreso = -1;
  setTimeout(() => {
    fase = 'sincronizando'; progreso = 0;
    timerSync = setInterval(() => {
      progreso += 10;
      if (progreso >= 100) { progreso = 100; fase = 'listo'; clearInterval(timerSync); timerSync = null; }
    }, 700);
  }, 1200);
}

function faseActual() {
  if (fase) return fase;
  if (estado === 'conectado') return 'listo';
  return estado;
}

// ---------- rutas de la API ----------
async function api(req, res, url) {
  const m = req.method;
  const p = url.pathname;
  let cuerpo = {};
  const esMultipart = (req.headers['content-type'] || '').startsWith('multipart/form-data');
  let bruto = null;
  if (['POST', 'PUT', 'DELETE'].includes(m)) {
    try {
      if (esMultipart) bruto = await leerBruto(req, 10 * LIMITES.max_bytes_gif + 1048576);
      else cuerpo = await leerCuerpo(req);
    } catch (e) { return error(res, 400, 'El cuerpo no es JSON válido.'); }
  }
  const idClave = (p.match(/^\/ia\/claves\/([^/]+)/) || [])[1];
  const idPrompt = (p.match(/^\/ia\/prompts\/([^/]+)$/) || [])[1];
  const idArchivo = (p.match(/^\/propios\/archivos\/([^/]+)$/) || [])[1];
  const idComando = (p.match(/^\/propios\/comandos\/([^/]+)$/) || [])[1];

  // ----- estado, vinculación -----
  if (m === 'GET' && p === '/estado') {
    return enviar(res, 200, {
      estado, fase: faseActual(), progreso, pausado: ajustes.pausado, preparando: fase === 'preparando',
      cuenta: cuenta || undefined, renovaciones_qr: renovaciones, version: VERSION,
    });
  }
  if (m === 'POST' && p === '/vincular-qr') {
    estado = 'esperando_qr'; renovaciones++;
    programar(() => { estado = 'conectado'; cuenta = '+54 9 388 555-0101'; sincronizar(); }, 12000);
    return enviar(res, 200, { estado });
  }
  if (m === 'GET' && p === '/qr.png') {
    if (estado !== 'esperando_qr') return error(res, 404, 'Todavía no hay QR.');
    return enviar(res, 200, pngDibujo(5, 232, 8), 'image/png');
  }
  if (m === 'POST' && p === '/vincular') {
    const t = String(cuerpo.telefono || '');
    if (!/^\d{8,15}$/.test(t)) return error(res, 400, 'El número no es válido. Usá solo dígitos con código de país.');
    estado = 'esperando_codigo';
    programar(() => { estado = 'conectado'; cuenta = '+' + t; sincronizar(); }, 9000);
    return enviar(res, 200, { codigo: 'ABCD-EFGH' });
  }
  if (m === 'POST' && p === '/conectar') { estado = 'conectado'; sincronizar(); return enviar(res, 200, { estado }); }
  if (m === 'POST' && p === '/desconectar') { estado = 'desconectado'; fase = null; return enviar(res, 200, { estado }); }
  if (m === 'POST' && p === '/cerrar-sesion') { estado = 'desconectado'; cuenta = ''; fase = null; return enviar(res, 200, { estado }); }
  if (m === 'GET' && p === '/version') return enviar(res, 200, { nucleo: VERSION + '-sim', whatsmeow: 'simulado', go: 'go1.22 (simulado)', os: 'android', arch: 'arm64' });
  if (m === 'GET' && p === '/registro') {
    const entradas = [
      { hora: '10:02:11', comando: '/ayuda', resultado: 'ok', duracion_ms: 12 },
      { hora: '10:03:40', comando: '/clima Jujuy', resultado: 'ok', duracion_ms: 310 },
      { hora: '10:05:02', comando: '/sticker', resultado: 'error: falta la imagen', duracion_ms: 4 },
    ];
    return enviar(res, 200, { entradas });
  }

  // ----- ajustes -----
  if (m === 'GET' && p === '/ajustes') return enviar(res, 200, verAjustes());
  if (m === 'PUT' && p === '/ajustes') {
    const c = cuerpo;
    if (c.responder !== undefined) {
      if (!['todos', 'solo_yo', 'lista'].includes(c.responder)) return error(res, 400, 'Valor de "quién responde" no válido.');
      ajustes.responder = c.responder;
    }
    if (c.permitidos !== undefined) ajustes.permitidos = c.permitidos;
    if (c.paquete_nombre !== undefined) ajustes.paquete_nombre = c.paquete_nombre;
    if (c.paquete_autor !== undefined) ajustes.paquete_autor = c.paquete_autor;
    if (c.pausado !== undefined) {
      if (typeof c.pausado !== 'boolean') return error(res, 400, 'pausado tiene que ser sí o no.');
      ajustes.pausado = c.pausado;
    }
    if (c.juegos_activos !== undefined) ajustes.juegos_activos = !!c.juegos_activos;
    if (c.avanzadas_activas !== undefined) ajustes.avanzadas_activas = !!c.avanzadas_activas;
    if (c.comandos) {
      for (const [id, v] of Object.entries(c.comandos)) {
        if (!COMANDOS.some((x) => x.id === id)) return error(res, 400, 'No conozco el comando "' + id + '".');
        ajustes.comandos[id] = !!v;
      }
    }
    if (c.prefijos !== undefined) {
      const lista = [...new Set(c.prefijos)];
      if (!lista.length) return error(res, 400, 'Hace falta al menos un prefijo.');
      if (lista.length > 8) return error(res, 400, 'Como máximo 8 prefijos.');
      for (const x of lista) {
        if (typeof x !== 'string' || Array.from(x).length < 1 || Array.from(x).length > 3 || /[\s@0-9]/.test(x) || x.toLowerCase() !== x.toUpperCase()) {
          return error(res, 400, 'Prefijo no válido: "' + x + '". De 1 a 3 caracteres, sin letras, números, espacios ni @.');
        }
      }
      ajustes.prefijos = lista;
    }
    if (c.administradores !== undefined) {
      const normal = [];
      for (const x of c.administradores) {
        const s = String(x).trim();
        if (/@s\.whatsapp\.net$/.test(s)) { if (!normal.includes(s)) normal.push(s); continue; }
        const d = s.replace(/\D/g, '');
        if (d.length < 8 || d.length > 15) return error(res, 400, 'Número no válido: "' + s + '". Escribilo con código de país.');
        const jid = d + '@s.whatsapp.net';
        if (!normal.includes(jid)) normal.push(jid);
      }
      ajustes.administradores = normal;
    }
    if (c.reacciones !== undefined) {
      for (const [k, v] of Object.entries(c.reacciones)) {
        if (k === 'activas') { ajustes.reacciones.activas = !!v; continue; }
        if (!['espera', 'enviando', 'listo', 'error'].includes(k)) return error(res, 400, 'Reacción desconocida: ' + k);
        const s = String(v);
        if (!s || /\s/.test(s) || Array.from(s).length > 8 || /[0-9]/.test(s) || s.toLowerCase() !== s.toUpperCase()) {
          return error(res, 400, 'El emoji de ' + k + ' no es válido.');
        }
        ajustes.reacciones[k] = s;
      }
    }
    return enviar(res, 200, verAjustes());
  }

  // ----- juegos -----
  if (m === 'GET' && p === '/juegos') {
    const lista = COMANDOS.filter((c) => c.categoria !== 'basicos').map((c) => ({
      id: c.id, nombre: c.nombre, descripcion: c.descripcion, ejemplo: c.ejemplo, alias: c.alias || [], categoria: c.categoria,
      por_defecto: c.por_defecto, solo_grupos: !!c.solo_grupos, solo_admins: false, encendido: encendidoJuego(c),
    }));
    return enviar(res, 200, { lista, ajustes: JUEGOS_AJUSTES, avisos: [] });
  }
  if (m === 'PUT' && p === '/juegos/ajustes') {
    const d = cuerpo.diario || {};
    if (d.premio !== undefined && !(d.premio >= 1 && d.premio <= 1000000)) {
      return error(res, 400, 'valores no válidos: ajustes.json: diario.premio = ' + d.premio + ' está fuera de rango (1 a 1000000); se usa 500');
    }
    for (const [sec, obj] of Object.entries(cuerpo)) {
      if (sec === '_nota' || !obj || typeof obj !== 'object') continue;
      for (const [k, v] of Object.entries(obj)) {
        if (/^probabilidad|^acierto/.test(k) && typeof v === 'number' && !(v >= 0 && v <= 1)) {
          return error(res, 400, 'valores no válidos: ajustes.json: ' + sec + '.' + k + ' = ' + v + ' está fuera de rango (0 a 1); se usa el anterior');
        }
      }
    }
    for (const sec of Object.keys(cuerpo)) if (sec !== '_nota') JUEGOS_AJUSTES[sec] = cuerpo[sec];
    return enviar(res, 200, { lista: COMANDOS.filter((c) => c.categoria !== 'basicos').map((c) => ({ id: c.id, nombre: c.nombre, descripcion: c.descripcion, ejemplo: c.ejemplo, alias: c.alias || [], categoria: c.categoria, por_defecto: c.por_defecto, solo_grupos: !!c.solo_grupos, solo_admins: false, encendido: encendidoJuego(c) })), ajustes: JUEGOS_AJUSTES, avisos: [] });
  }

  // ----- mensaje de ayuda (.ayuda) -----
  if (m === 'GET' && p === '/ayuda') return enviar(res, 200, verAyuda());
  if (m === 'PUT' && p === '/ayuda') {
    if (AYUDA_ERROR_CARGA) return error(res, 400, 'No se puede guardar: ayuda.json tiene un error. Revisalo primero.');
    const nueva = fusionarAyuda(cuerpo);
    const malo = validarAyudaSim(nueva);
    if (malo) return error(res, 400, malo);
    Object.assign(ayuda, nueva);
    return enviar(res, 200, verAyuda());
  }
  if (m === 'POST' && p === '/ayuda/vista') {
    const cfg = cuerpo.config !== undefined ? fusionarAyuda(cuerpo.config) : JSON.parse(JSON.stringify(ayuda));
    const malo = validarAyudaSim(cfg);
    if (malo) return error(res, 400, malo);
    return enviar(res, 200, vistaAyuda(cfg, cuerpo.categoria || '', cuerpo.como_admin !== false));
  }
  if (m === 'GET' && p === '/ayuda/vista.html') {
    return enviar(res, 200, paginaAyuda(vistaAyuda(ayuda, url.searchParams.get('categoria') || '', true)), 'text/html; charset=utf-8');
  }

  // ----- comandos propios -----
  if (ERROR_CARGA && (m !== 'GET') && p.startsWith('/propios') && p !== '/propios/exportar') {
    return error(res, 400, 'No se puede guardar: comandos.json tiene un error. Revisalo primero.');
  }
  if (m === 'GET' && p === '/propios') return enviar(res, 200, vistaPropios());
  if (m === 'POST' && p === '/propios/archivos') {
    const tipo = url.searchParams.get('tipo');
    if (tipo !== 'imagen' && tipo !== 'gif') return error(res, 400, 'Tipo de archivo no válido.');
    if (!bruto) return error(res, 400, 'Falta el archivo.');
    const partes = leerMultipart(bruto, req.headers['content-type']).filter((x) => x.name === 'archivo' && x.filename !== null);
    if (!partes.length) return error(res, 400, 'Falta el campo archivo.');
    const agregados = [];
    const errores = [];
    const max = tipo === 'imagen' ? LIMITES.max_imagenes : LIMITES.max_gifs;
    for (const pt of partes) {
      const nombre = pt.filename || 'archivo';
      const rev = revisarSubida(tipo, nombre, pt.data);
      if (rev.error) { errores.push({ nombre, error: rev.error }); continue; }
      if (archivos[tipo].length >= max) { errores.push({ nombre, error: 'No hay lugar: el máximo es ' + max + '.' }); continue; }
      const a = registrarArchivo(tipo, nombre, pt.data, rev.formato, rev.ancho, rev.alto);
      agregados.push(sinDatos(a));
    }
    return enviar(res, 200, { agregados, errores });
  }
  if (idArchivo !== undefined) {
    const id = decodeURIComponent(idArchivo);
    const a = buscarArchivo(id);
    if (m === 'GET') {
      if (!a) return error(res, 404, 'No existe ese archivo.');
      if (a.tipo === 'imagen') {
        const tipoMime = a.formato === 'png' ? 'image/png' : a.formato === 'webp' ? 'image/webp' : 'image/jpeg';
        return enviar(res, 200, a.data, tipoMime, { 'Cache-Control': 'private, max-age=3600' });
      }
      if (url.searchParams.get('original') === '1') return enviar(res, 200, a.data, 'image/gif', { 'Cache-Control': 'private, max-age=3600' });
      return enviar(res, 200, a.data, 'video/mp4', { 'Cache-Control': 'private, max-age=3600' });
    }
    if (m === 'DELETE') {
      if (!a) return error(res, 404, 'No existe ese archivo.');
      archivos[a.tipo] = archivos[a.tipo].filter((x) => x.id !== id);
      quitarRef(id);
      return enviar(res, 200, { borrado: id });
    }
  }
  if (m === 'POST' && p === '/propios/comandos') {
    const err = problemaComando(cuerpo, null);
    if (err) return error(res, 400, err);
    const c = { ...cuerpo, id: nuevoId(), tipo: cuerpo.tipo || 'respuesta' };
    comandosPropios.push(c);
    return enviar(res, 201, c);
  }
  if (idComando !== undefined) {
    const id = decodeURIComponent(idComando);
    const i = comandosPropios.findIndex((x) => x.id === id);
    if (i < 0) return error(res, 404, 'No encontré ese comando.');
    if (m === 'PUT') {
      const err = problemaComando(cuerpo, id);
      if (err) return error(res, 400, err);
      comandosPropios[i] = { ...cuerpo, id, tipo: cuerpo.tipo || 'respuesta' };
      return enviar(res, 200, comandosPropios[i]);
    }
    if (m === 'DELETE') {
      comandosPropios.splice(i, 1);
      return enviar(res, 200, { borrado: id });
    }
  }
  if (m === 'GET' && p === '/propios/exportar') {
    const datosCom = JSON.stringify(comandosPropios, null, 2);
    const datosArch = JSON.stringify([...archivos.imagen, ...archivos.gif].map(sinDatos), null, 2);
    const entradas = [{ nombre: 'comandos.json', data: Buffer.from(datosCom) }, { nombre: 'archivos.json', data: Buffer.from(datosArch) }];
    for (const a of archivos.imagen) entradas.push({ nombre: 'imagenes/' + a.id + '.' + a.formato, data: a.data });
    for (const a of archivos.gif) entradas.push({ nombre: 'gifs/' + a.id + '.gif', data: a.data });
    const hoy = new Date().toISOString().slice(0, 10);
    return enviar(res, 200, zip(entradas), 'application/zip', { 'Content-Disposition': 'attachment; filename="boticaria-comandos-' + hoy + '.zip"' });
  }
  if (m === 'POST' && p === '/propios/importar') {
    if (!bruto) return error(res, 400, 'Falta el archivo zip.');
    const partes = leerMultipart(bruto, req.headers['content-type']);
    if (!partes.some((x) => x.name === 'archivo' && x.filename)) return error(res, 400, 'Falta el campo archivo.');
    // Simulado: no se lee el zip; solo se confirma y se deja la biblioteca como estaba.
    return enviar(res, 200, vistaPropios());
  }

  // ----- IA -----
  if (m === 'GET' && p === '/ia') return enviar(res, 200, verIA());
  if (m === 'PUT' && p === '/ia') {
    const campos = ['activo', 'nombre', 'memoria_mensajes', 'memoria_minutos', 'limite_diario', 'max_tokens', 'temperatura'];
    if (cuerpo.memoria_mensajes !== undefined && !(cuerpo.memoria_mensajes >= 1 && cuerpo.memoria_mensajes <= 30)) return error(res, 400, 'La memoria va de 1 a 30 mensajes.');
    for (const c of campos) if (cuerpo[c] !== undefined) ia[c] = cuerpo[c];
    if (cuerpo.prompt_activo !== undefined) {
      if (!ia.prompts.some((x) => x.id === cuerpo.prompt_activo)) return error(res, 404, 'Ese prompt no existe.');
      ia.prompt_activo = cuerpo.prompt_activo;
    }
    return enviar(res, 200, verIA());
  }
  if (m === 'POST' && p === '/ia/claves') {
    const prov = proveedores.find((x) => x.id === cuerpo.proveedor);
    if (!prov) return error(res, 400, 'Elegí un proveedor de la lista.');
    if (!cuerpo.clave || cuerpo.clave.length < 8) return error(res, 400, 'La clave es demasiado corta.');
    const c = { id: String(secuencia++), proveedor: prov.id, etiqueta: cuerpo.etiqueta || '', clave: cuerpo.clave, modelo: cuerpo.modelo || prov.modelo_por_defecto, url_base: cuerpo.url_base || prov.url_base, activa: true, ultimo_error: '', ultimo_uso: '' };
    ia.claves.push(c);
    return enviar(res, 200, { clave: vista(c) });
  }
  if (idClave !== undefined) {
    const id = decodeURIComponent(idClave);
    const i = ia.claves.findIndex((c) => c.id === id);
    if (i < 0) return error(res, 404, 'No encontré esa clave.');
    const c = ia.claves[i];
    if (m === 'PUT' && p.endsWith('/probar') === false) {
      if (cuerpo.posicion !== undefined) {
        ia.claves.splice(i, 1);
        ia.claves.splice(Math.max(0, Math.min(ia.claves.length, cuerpo.posicion)), 0, c);
      }
      for (const k of ['etiqueta', 'modelo', 'url_base', 'activa']) if (cuerpo[k] !== undefined) c[k] = cuerpo[k];
      if (cuerpo.clave) c.clave = cuerpo.clave;
      return enviar(res, 200, vista(c));
    }
    if (m === 'DELETE') { ia.claves.splice(i, 1); return enviar(res, 200, { ok: true }); }
    if (m === 'POST' && p.endsWith('/probar')) {
      if (c.clave.endsWith('x')) { c.ultimo_error = 'Error 401: la clave no es válida.'; return enviar(res, 200, { ok: false, error: c.ultimo_error }); }
      c.ultimo_error = ''; c.ultimo_uso = new Date().toISOString();
      return enviar(res, 200, { ok: true, ms: 240 + i * 37 });
    }
    if (m === 'GET' && p.endsWith('/modelos')) {
      return enviar(res, 200, { modelos: ['llama-3.1-8b-instant', 'llama-3.3-70b-versatile', 'mixtral-8x7b-32768', 'gemma2-9b-it', 'qwen-2.5-32b'] });
    }
  }
  if (m === 'POST' && p === '/ia/prompts') {
    if (!cuerpo.nombre || !cuerpo.texto) return error(res, 400, 'Faltan el nombre o el texto.');
    const pr = { id: 'p' + secuencia++, nombre: cuerpo.nombre, texto: cuerpo.texto };
    ia.prompts.push(pr);
    return enviar(res, 200, pr);
  }
  if (idPrompt !== undefined) {
    const id = decodeURIComponent(idPrompt);
    const pr = ia.prompts.find((x) => x.id === id);
    if (!pr) return error(res, 404, 'Ese prompt no existe.');
    if (m === 'PUT') { if (cuerpo.nombre !== undefined) pr.nombre = cuerpo.nombre; if (cuerpo.texto !== undefined) pr.texto = cuerpo.texto; return enviar(res, 200, pr); }
    if (m === 'DELETE') { ia.prompts = ia.prompts.filter((x) => x.id !== id); return enviar(res, 200, { ok: true }); }
  }
  if (m === 'POST' && p === '/ia/probar') {
    if (!cuerpo.texto) return error(res, 400, 'Escribí un mensaje.');
    if (!ia.activo) return error(res, 409, 'El asistente está apagado.');
    return enviar(res, 200, { respuesta: `(simulado) ${ia.nombre} responde a: "${cuerpo.texto}"` });
  }
  return error(res, 404, 'Ruta no encontrada: ' + p);
}

// ---------- mensaje de ayuda (.ayuda) ----------
// Imita GET/PUT /ayuda, POST /ayuda/vista y GET /ayuda/vista.html del contrato 1.2.0 (Parte 3).
const AYUDA_ERROR_CARGA = process.env.AYUDA_ERROR_CARGA === '1';
const AYUDA_DEFECTO = {
  activo: true,
  banner: { tipo: 'ninguno', archivo: '' },
  titulo: 'Ayuda de {bot}',
  saludo: '',
  pie: '',
  mostrar: { nombre: false, version: true, estado: false, encendido_desde: false, tiempo_encendido: true, cantidad_comandos: false },
  estilos: { titulo: 'sans_negrita', categorias: 'normal', descripciones: 'normal', informacion: 'normal', pie: 'normal', acentos: 'dejar' },
  comandos_formato: 'normal',
  distribucion: 'amplia',
  alias: 'uno',
  descripciones_formato: 'cursiva',
  descripcion_max: 70,
  categorias_orden: [],
  categorias_ocultas: [],
  enlace: { activo: true, url: 'https://ulises47123.github.io/la-boticaria-web/', texto: 'Guía y descargas:' },
  limite_caracteres: 1000,
};
const ayuda = JSON.parse(JSON.stringify(AYUDA_DEFECTO));
// Lista de estilos: 6 (sin "script", que ya no existe)
const ESTILOS_AYUDA = [
  { id: 'normal', nombre: 'Normal (sin estilo)', uso_sugerido: 'Cuerpo del texto, comandos y descripciones.', riesgo: 'bajo', muestra: 'Ayuda' },
  { id: 'versalitas', nombre: 'Versalitas', uso_sugerido: 'Etiquetas y encabezados cortos de sección.', riesgo: 'medio', muestra: 'ᴀʏᴜᴅᴀ' },
  { id: 'sans_negrita', nombre: 'Negrita sans', uso_sugerido: 'Título principal del mensaje.', riesgo: 'medio', muestra: '𝗔𝘆𝘂𝗱𝗮' },
  { id: 'cursiva', nombre: 'Cursiva matematica', uso_sugerido: 'Palabras sueltas de énfasis.', riesgo: 'medio', muestra: '𝐴𝑦𝑢𝑑𝑎' },
  { id: 'doble_trazo', nombre: 'Doble trazo', uso_sugerido: 'Nombre del bot o título de una sola línea.', riesgo: 'medio', muestra: '𝔸𝕪𝕦𝕕𝕒' },
  { id: 'circulado', nombre: 'Circulado', uso_sugerido: 'Viñetas o categorías de una palabra.', riesgo: 'medio', muestra: 'Ⓐⓨⓤⓓⓐ' },
];
const NOMBRE_CAT_AYUDA = { basicos: 'Básicos', juegos: 'Juegos', economia: 'Economía', grupo: 'Grupo', avanzadas: 'Avanzadas', propios: 'Comandos de este bot' };
const ORDEN_CAT_AYUDA = ['basicos', 'juegos', 'economia', 'grupo', 'avanzadas', 'propios'];
const COMODINES_AYUDA = ['bot', 'version', 'prefijo', 'estado', 'encendido', 'tiempo', 'comandos'];
const ESTILOS_TITULO_AYUDA = { sans_negrita: [0x1D5D4, 0x1D5EE], cursiva: [0x1D434, 0x1D44E] };

function categoriasAyuda() {
  const cuenta = (cat) => {
    if (cat === 'propios') return comandosPropios.filter((c) => c.activo !== false).length;
    const base = COMANDOS.filter((c) => c.categoria === cat).length;
    return cat === 'basicos' ? base + 3 : base;   // mica, /bot on y /bot off
  };
  return ORDEN_CAT_AYUDA.map((id) => ({ id, nombre: NOMBRE_CAT_AYUDA[id], comandos: cuenta(id) }));
}

function verAyuda() {
  if (AYUDA_ERROR_CARGA) {
    return { categorias: categoriasAyuda(), config: JSON.parse(JSON.stringify(AYUDA_DEFECTO)), estilos: ESTILOS_AYUDA,
      error_carga: 'ayuda.json: línea 1, columna 1: no es JSON válido (simulado)' };
  }
  return { categorias: categoriasAyuda(), config: ayuda, estilos: ESTILOS_AYUDA };
}

// Mezcla un cuerpo parcial con los valores por defecto (los campos que faltan toman el valor por defecto)
function fusionarAyuda(cuerpo) {
  const salida = JSON.parse(JSON.stringify(AYUDA_DEFECTO));
  for (const k of Object.keys(cuerpo || {})) {
    const v = cuerpo[k];
    if (salida[k] && typeof salida[k] === 'object' && !Array.isArray(salida[k]) && v && typeof v === 'object' && !Array.isArray(v)) Object.assign(salida[k], v);
    else salida[k] = v;
  }
  return salida;
}

function validarAyudaSim(c) {
  const pre = 'configuración de ayuda inválida: ';
  const largo = (s) => Array.from(String(s == null ? '' : s)).length;
  if (typeof c.activo !== 'boolean') return pre + 'activo debe ser sí o no';
  if (!String(c.titulo || '').trim()) return pre + 'titulo no puede estar vacío';
  if (largo(c.titulo) > 200) return pre + 'titulo tiene más de 200 caracteres';
  for (const k of ['saludo', 'pie']) {
    if (largo(c[k]) > 1000) return pre + k + ' tiene más de 1000 caracteres';
  }
  for (const k of ['titulo', 'saludo', 'pie']) {
    const malo = (String(c[k] || '').match(/\{[^}]*\}/g) || []).filter((x) => !COMODINES_AYUDA.includes(x.slice(1, -1)))[0];
    if (malo) return pre + k + ': comodín desconocido ' + malo;
  }
  const l = c.limite_caracteres;
  if (!Number.isInteger(l) || l < 300 || l > 4000) return pre + 'limite_caracteres debe estar entre 300 y 4000 (es ' + l + ')';
  const d = c.descripcion_max;
  if (!Number.isInteger(d) || d < 30 || d > 160) return pre + 'descripcion_max debe estar entre 30 y 160 (es ' + d + ')';
  if (!['cursiva', 'normal', 'cita'].includes(c.descripciones_formato)) return pre + 'descripciones_formato: valor desconocido "' + c.descripciones_formato + '"';
  for (const k of ['titulo', 'categorias', 'descripciones', 'informacion', 'pie']) {
    if (!ESTILOS_AYUDA.some((e) => e.id === c.estilos[k])) return pre + 'estilos.' + k + ': estilo desconocido "' + c.estilos[k] + '"';
  }
  if (!['dejar', 'combinar'].includes(c.estilos.acentos)) return pre + 'estilos.acentos: valor desconocido';
  if (!['normal', 'monoespaciado'].includes(c.comandos_formato)) return pre + 'comandos_formato: valor desconocido';
  if (!['amplia', 'compacta'].includes(c.distribucion)) return pre + 'distribucion: valor desconocido';
  if (!['ninguno', 'uno', 'todos'].includes(c.alias)) return pre + 'alias: valor desconocido';
  if (!['ninguno', 'imagen', 'gif'].includes(c.banner.tipo)) return pre + 'banner.tipo: valor desconocido';
  if (c.banner.tipo !== 'ninguno') {
    if (!c.banner.archivo) return pre + 'banner.archivo vacío: elegí un archivo';
    const a = buscarArchivo(c.banner.archivo);
    if (!a) return pre + 'banner.archivo ' + c.banner.archivo + ' no existe en la biblioteca de comandos propios';
    if ((c.banner.tipo === 'gif') !== (a.tipo === 'gif')) {
      return pre + 'banner.archivo ' + c.banner.archivo + ' es ' + (a.tipo === 'gif' ? 'un GIF' : 'una imagen') + ' y el banner es de tipo ' + c.banner.tipo;
    }
  }
  if (c.enlace.activo) {
    if (!/^https?:\/\/\S+$/.test(c.enlace.url || '') || largo(c.enlace.url) > 300) return pre + 'enlace.url debe ser http o https, sin espacios';
  }
  if (largo(c.enlace.texto) > 100) return pre + 'enlace.texto tiene más de 100 caracteres';
  return null;
}

function estiloTituloAyuda(id, s) {
  const base = ESTILOS_TITULO_AYUDA[id];
  if (!base) return s;
  return Array.from(s).map((ch) => {
    const c = ch.codePointAt(0);
    if (c >= 65 && c <= 90) return String.fromCodePoint(base[0] + c - 65);
    if (c >= 97 && c <= 122) return String.fromCodePoint(base[1] + c - 97);
    return ch;
  }).join('');
}

function sustituirAyuda(s, com) {
  return String(s || '').replace(/\{(\w+)\}/g, (_, k) => (com[k] !== undefined ? com[k] : '{' + k + '}'));
}

// Comandos que aparecen para la categoría (lo que está encendido para este chat)
function comandosAyuda(cat, comoAdmin) {
  const lista = [];
  if (cat === 'propios') {
    for (const c of comandosPropios) {
      if (c.activo !== false && c.disparos && c.disparos.length) {
        lista.push({ nombre: '/' + c.disparos[0], alias: c.disparos.slice(1).map((a) => '/' + a), descripcion: 'Comando propio: ' + c.nombre });
      }
    }
    return lista;
  }
  for (const c of COMANDOS) {
    if (c.categoria !== cat || !encendidoJuego(c)) continue;
    lista.push({ nombre: c.nombre, alias: (c.alias || []).map((a) => '/' + a), descripcion: c.descripcion });
  }
  if (cat === 'basicos') {
    if (ia.activo) lista.push({ nombre: '/' + ia.nombre.toLowerCase(), alias: ['/mica'], descripcion: 'Pregúntale algo a ' + ia.nombre + '.' });
    if (comoAdmin) {
      lista.push({ nombre: '/bot on', alias: ['/boton'], descripcion: 'Enciende el bot: vuelve a responder.' });
      lista.push({ nombre: '/bot off', alias: ['/botoff'], descripcion: 'Apaga el bot: no responde a nadie hasta que lo prendas.' });
    }
  }
  return lista;
}

function formatoComandoAyuda(nombre, alias, cfg) {
  const f = (x) => (cfg.comandos_formato === 'monoespaciado' ? '`' + x + '`' : x);
  const al = cfg.alias === 'ninguno' ? [] : cfg.alias === 'uno' ? alias.slice(0, 1) : alias;
  return [nombre].concat(al).map(f).join(' · ');
}

// Descripción de una sola línea, cortada a descripcion_max, con el formato elegido
function descripcionAyuda(d, cfg) {
  let t = String(d || '');
  if (Array.from(t).length > cfg.descripcion_max) t = Array.from(t).slice(0, cfg.descripcion_max - 1).join('') + '…';
  if (cfg.descripciones_formato === 'cursiva') return '_' + t + '_';
  if (cfg.descripciones_formato === 'cita' && cfg.distribucion !== 'compacta') return '> ' + t;
  return t;
}

// Bloque de una categoría: texto y líneas que cuentan para linea_mas_larga (encabezado y comandos)
function bloqueCategoriaAyuda(cat, cfg, comoAdmin) {
  const items = comandosAyuda(cat, comoAdmin);
  if (!items.length) return null;
  const cabecera = '*' + NOMBRE_CAT_AYUDA[cat] + '*';
  const medir = [cabecera];
  const lineas = [cabecera];
  for (const it of items) {
    const cab = formatoComandoAyuda(it.nombre, it.alias, cfg);
    const desc = descripcionAyuda(it.descripcion, cfg);
    if (cfg.distribucion === 'compacta') {
      lineas.push(cab + ' — ' + desc);
      medir.push(cab);
    } else {
      lineas.push(cab);
      medir.push(cab);
      lineas.push(cfg.descripciones_formato === 'cita' ? desc : '  ' + desc);
    }
  }
  return { id: cat, texto: lineas.join('\n'), medir };
}

function vistaAyuda(cfg, categoria, comoAdmin) {
  const bot = ia.nombre || 'La Boticaria';
  const cats = categoriasAyuda();
  const com = {
    bot, version: VERSION, prefijo: ajustes.prefijos[0] || '/',
    estado: ajustes.pausado ? 'En pausa' : 'Activo', encendido: '07/12 19:40', tiempo: '3 h 12 min',
    comandos: String(cats.reduce((a, k) => a + k.comandos, 0)),
  };
  const orden = (cfg.categorias_orden || []).concat(ORDEN_CAT_AYUDA.filter((x) => (cfg.categorias_orden || []).indexOf(x) < 0))
    .filter((x) => (cfg.categorias_ocultas || []).indexOf(x) < 0);
  // Lo que cuenta para linea_mas_larga: título, información, comandos y encabezados (no descripciones ni la URL)
  const medir = [];
  const tituloLinea = '*' + estiloTituloAyuda(cfg.estilos.titulo, sustituirAyuda(cfg.titulo, com)) + '*';
  medir.push(tituloLinea);
  const cabecera = [tituloLinea];
  if (cfg.saludo) cabecera.push(sustituirAyuda(cfg.saludo, com));
  const m = cfg.mostrar;
  const info = [];
  if (m.nombre) info.push('Nombre: ' + bot);
  if (m.version) info.push('Versión: ' + VERSION);
  if (m.estado) info.push('Estado: ' + com.estado);
  if (m.encendido_desde) info.push('Encendido desde: ' + com.encendido);
  if (m.tiempo_encendido) info.push('Tiempo encendido: ' + com.tiempo);
  if (m.cantidad_comandos) info.push('Comandos: ' + com.comandos);
  if (info.length) { cabecera.push(info.join('\n')); for (const l of info) medir.push(l); }

  const secciones = [];
  if (categoria) {
    const b = bloqueCategoriaAyuda(categoria, cfg, comoAdmin);
    if (b) secciones.push(b);
  } else {
    const mas = [];
    for (const id of orden) {
      const n = comandosAyuda(id, comoAdmin).length;
      if (!n) continue;
      if (id === 'basicos') secciones.push(bloqueCategoriaAyuda(id, cfg, comoAdmin));
      else mas.push('/ayuda ' + id + ' — ' + n + (n === 1 ? ' comando' : ' comandos'));
    }
    if (mas.length) {
      secciones.push({ id: null, texto: '*Más categorías*\n' + mas.join('\n'), medir: ['*Más categorías*'].concat(mas) });
    }
  }
  const pie = [];
  if (cfg.pie) pie.push(sustituirAyuda(cfg.pie, com));
  if (cfg.enlace.activo) pie.push((cfg.enlace.texto ? cfg.enlace.texto + '\n' : '') + cfg.enlace.url);

  const unir = (lista) => lista.filter(Boolean).join('\n\n');
  let usadas = secciones.slice();
  let recortado = false;
  let texto = unir([cabecera.join('\n\n')].concat(usadas.map((s) => s.texto), [pie.join('\n\n')]));
  while (texto.length > cfg.limite_caracteres && usadas.length) {
    usadas.pop();
    recortado = true;
    texto = unir([cabecera.join('\n\n')].concat(usadas.map((s) => s.texto), [pie.join('\n\n')]));
  }
  if (texto.length > cfg.limite_caracteres) { texto = texto.slice(0, cfg.limite_caracteres); recortado = true; }

  const midas = medir.concat(usadas.reduce((a, s) => a.concat(s.medir || []), []));
  const lineasTexto = texto.split('\n');
  let larga = 0;
  for (const l of midas) larga = Math.max(larga, Array.from(l.replace(/[*_~`]/g, '')).length);
  return {
    banner: { tipo: cfg.banner.tipo, archivo: cfg.banner.archivo || '' },
    caracteres: texto.length,
    categorias: usadas.filter((s) => s.id).map((s) => s.id),
    linea_mas_larga: larga,
    lineas: lineasTexto.length,
    recortado,
    texto,
  };
}

function paginaAyuda(v) {
  const esc = (s) => String(s).replace(/[&<>"]/g, (ch) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[ch]);
  let banner = '';
  if (v.banner.tipo !== 'ninguno' && v.banner.archivo) {
    const u = '/propios/archivos/' + encodeURIComponent(v.banner.archivo);
    banner = v.banner.tipo === 'gif' ? '<video src="' + u + '" autoplay muted loop playsinline></video>' : '<img src="' + u + '" alt="">';
  }
  return '<!DOCTYPE html><html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Ayuda</title>'
    + '<style>body{font:16px system-ui;background:#0E1017;color:#F4F7FF;margin:0;padding:12px}.burbuja{max-width:520px;margin:auto;background:#202C33;border-radius:10px;padding:8px}img,video{max-width:100%;display:block;border-radius:8px}pre{white-space:pre-wrap;font:16px/1.45 system-ui,sans-serif;margin:8px 4px}</style></head>'
    + '<body><div class="burbuja">' + banner + '<pre>' + esc(v.texto) + '</pre></div></body></html>';
}

// ---------- servidor ----------
const servidor = http.createServer(async (req, res) => {
  try {
    const url = new URL(req.url, 'http://127.0.0.1');
    const p = url.pathname;
    if (p === '/') { res.writeHead(302, { Location: '/panel/' }); return res.end(); }
    if (p === '/panel') { res.writeHead(302, { Location: '/panel/' }); return res.end(); }
    if (p.startsWith('/panel/')) {
      let rel = decodeURIComponent(p.slice('/panel/'.length)) || 'index.html';
      const archivo = path.normalize(path.join(RAIZ_WEB, rel));
      if (!archivo.startsWith(RAIZ_WEB)) return error(res, 403, 'Prohibido');
      if (!fs.existsSync(archivo) || fs.statSync(archivo).isDirectory()) return error(res, 404, 'No existe');
      return enviar(res, 200, fs.readFileSync(archivo), TIPOS[path.extname(archivo)] || 'application/octet-stream');
    }
    if (CLAVE && req.headers['x-clave'] !== CLAVE) return error(res, 401, 'No autorizado');
    return await api(req, res, url);
  } catch (e) {
    return error(res, 500, 'Error interno del simulador: ' + e.message);
  }
});
servidor.listen(PUERTO, '127.0.0.1', () => {
  console.log(`Simulador del panel en http://127.0.0.1:${PUERTO}/panel/ ${CLAVE ? '(exige X-Clave)' : '(sin clave)'}`);
});
