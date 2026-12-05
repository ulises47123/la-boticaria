// Panel de control de la boticaria. Corre dentro de la app (WebView) y habla con el guardián por
// medio de la app: window.Botica.pedir(id, método, ruta, cuerpo) -> window.boticaRespuesta(id, estado, texto).
// El editor de efectos está en editor.js (se carga antes que este archivo).
// Los textos pasan por t() (idiomas.js); lo que viene del bot o de fábrica, por tx()/td().
'use strict'

// ---------- ayudas de DOM ----------

const $ = (s, r = document) => r.querySelector(s)

function el(tag, props, ...hijos) {
  const n = document.createElement(tag)
  if (props) {
    for (const [k, v] of Object.entries(props)) {
      if (v === null || v === undefined || v === false) continue
      if (k === 'class') n.className = v
      else if (k === 'style' && typeof v === 'object') Object.assign(n.style, v)
      else if (k.startsWith('on') && typeof v === 'function') n.addEventListener(k.slice(2), v)
      else if (k === 'value' || k === 'checked' || k === 'disabled' || k === 'selected') n[k] = v
      else n.setAttribute(k, v === true ? '' : String(v))
    }
  }
  agregarHijos(n, hijos)
  return n
}

function agregarHijos(n, hijos) {
  for (const h of hijos.flat(Infinity)) {
    if (h === null || h === undefined || h === false) continue
    n.appendChild(h instanceof Node ? h : document.createTextNode(String(h)))
  }
}

const ICONOS = {
  atras: '<path d="M15 18l-6-6 6-6"/>',
  cerrar: '<path d="M18 6L6 18M6 6l12 12"/>',
  flecha: '<path d="M9 6l6 6-6 6"/>',
  mas: '<path d="M12 5v14M5 12h14"/>',
  basura: '<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"/>',
  arriba: '<path d="M12 19V5M6 11l6-6 6 6"/>',
  abajo: '<path d="M12 5v14M6 13l6 6 6-6"/>',
  comandos: '<path d="M14 4l-4 16"/><rect x="2.5" y="3.5" width="19" height="17" rx="3"/>',
  efectos: '<rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="10" r="2"/><path d="M21 16l-5-5-9 9"/>',
  respuestas: '<path d="M4 5h16v11H9l-5 4z"/><path d="M8 9h8M8 12h5"/>',
  interacciones: '<path d="M12 20s-7-4.4-7-10a4 4 0 017-2.6A4 4 0 0119 10c0 5.6-7 10-7 10z"/>',
  personas: '<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 4-6 8-6s8 2 8 6"/>',
  grupos: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20c0-3.5 3-5.5 6.5-5.5s6.5 2 6.5 5.5"/><circle cx="17" cy="9" r="2.8"/><path d="M16 14.6c3.2 0 5.5 1.8 5.5 5"/>',
  modulos: '<rect x="3" y="3" width="7.5" height="7.5" rx="2"/><rect x="13.5" y="3" width="7.5" height="7.5" rx="2"/><rect x="3" y="13.5" width="7.5" height="7.5" rx="2"/><rect x="13.5" y="13.5" width="7.5" height="7.5" rx="2"/>',
  buscador: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5L21 21"/>',
  actividad: '<path d="M3 12h4l3-8 4 16 3-8h4"/>',
  ajustes: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 00.3 1.8l.1.1a2 2 0 11-2.8 2.8l-.1-.1a1.7 1.7 0 00-1.8-.3 1.7 1.7 0 00-1 1.5V21a2 2 0 11-4 0v-.1a1.7 1.7 0 00-1.1-1.5 1.7 1.7 0 00-1.8.3l-.1.1a2 2 0 11-2.8-2.8l.1-.1a1.7 1.7 0 00.3-1.8 1.7 1.7 0 00-1.5-1H3a2 2 0 110-4h.1a1.7 1.7 0 001.5-1.1 1.7 1.7 0 00-.3-1.8l-.1-.1a2 2 0 112.8-2.8l.1.1a1.7 1.7 0 001.8.3H9a1.7 1.7 0 001-1.5V3a2 2 0 114 0v.1a1.7 1.7 0 001 1.5 1.7 1.7 0 001.8-.3l.1-.1a2 2 0 112.8 2.8l-.1.1a1.7 1.7 0 00-.3 1.8V9a1.7 1.7 0 001.5 1H21a2 2 0 110 4h-.1a1.7 1.7 0 00-1.5 1z"/>',
  subir: '<path d="M12 16V4M6 10l6-6 6 6"/><path d="M4 20h16"/>',
  ojo: '<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>',
  consola: '<rect x="2.5" y="4" width="19" height="16" rx="3"/><path d="M7 10l3 2.5L7 15M12.5 15H17"/>',
}

function icono(nombre) {
  const t = document.createElement('template')
  t.innerHTML = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONOS[nombre] || ''}</svg>`
  return t.content.firstChild
}

const clonar = (x) => JSON.parse(JSON.stringify(x))
const nuevoId = (prefijo) => prefijo + Date.now().toString(36) + Math.random().toString(36).slice(2, 5)

// ---------- números y nombres (igual que termux/bot/config.js) ----------

function limpiarNumero(x) {
  const d = String(x == null ? '' : x).replace(/\D/g, '')
  return d.length >= 8 && d.length <= 15 ? d : null
}
function mismoNumero(a, b) {
  const x = String(a == null ? '' : a).replace(/\D/g, '')
  const y = String(b == null ? '' : b).replace(/\D/g, '')
  if (!x || !y) return false
  if (x.length >= 10 && y.length >= 10) return x.slice(-10) === y.slice(-10)
  return x === y
}
function limpiarNombreComando(x) {
  const n = String(x == null ? '' : x).trim().toLowerCase().replace(/^[\/!.]+/, '').replace(/\s+/g, '-')
  return /^[a-z0-9ñáéíóúü_-]{1,24}$/.test(n) ? n : null
}
function verNumero(n) {
  const s = String(n || '')
  if (s.includes('@lid')) return t('Cuenta sin número visible')
  const d = s.replace(/\D/g, '')
  return d ? '+' + d : s
}
function nombreDe(n) {
  if (!n) return ''
  const c = (S.config && S.config.usuarios.conocidos) || {}
  if (c[n]) return c[n]
  for (const [k, v] of Object.entries(c)) if (mismoNumero(k, n)) return v
  const u = (S.conocidos && S.conocidos.usuarios) || []
  const x = u.find((p) => p.jid === n || mismoNumero(p.numero, n))
  return x ? x.nombre || '' : ''
}

// ---------- puente con la app ----------

let siguienteId = 1
const pendientes = new Map()

window.boticaRespuesta = function (id, estado, texto) {
  const p = pendientes.get(String(id))
  if (!p) return
  pendientes.delete(String(id))
  clearTimeout(p.reloj)
  let datos = null
  try {
    datos = texto ? JSON.parse(texto) : null
  } catch (e) {
    datos = null
  }
  p.resolver({ estado: Number(estado) || 0, datos: datos || {} })
}

function api(metodo, ruta, cuerpo, espera) { // espera: ms (30 s si no se dice; la consola usa más)
  return new Promise((resolver) => {
    const id = String(siguienteId++)
    const reloj = setTimeout(() => {
      pendientes.delete(id)
      resolver({ estado: 0, datos: { error: 'tiempo', mensaje: 'El bot tardó demasiado en contestar. Probá de nuevo.' } })
    }, espera || 30000)
    pendientes.set(id, { resolver, reloj })
    try {
      window.Botica.pedir(id, metodo, ruta, cuerpo === undefined ? '' : JSON.stringify(cuerpo))
    } catch (e) {
      clearTimeout(reloj)
      pendientes.delete(id)
      resolver({ estado: 0, datos: { error: 'puente', mensaje: 'No se pudo hablar con la app.' } })
    }
  })
}

function mensajeDe(r) {
  if (r.datos && r.datos.mensaje) return tx(r.datos.mensaje)
  if (r.estado === 0) return t('El bot está apagado o no contesta. Encendelo desde la pantalla principal.')
  return t('Algo salió mal. Probá de nuevo.')
}

// ---------- avisos y diálogos ----------

function aviso(texto, error) {
  const caja = $('#avisos')
  const a = el('div', { class: 'aviso' + (error ? ' error' : '') }, texto)
  caja.appendChild(a)
  // sale deslizando (estilos.css: .aviso.saliendo); sin animaciones se va igual
  setTimeout(() => {
    a.classList.add('saliendo')
    setTimeout(() => a.remove(), 220)
  }, error ? 4500 : 2200)
}

const dialogos = []

/** botones: [{ texto, valor, clase }]. Devuelve el valor del botón tocado (null si se cerró). */
function dialogo({ titulo, texto, lista, contenido, botones, alAbrir }) {
  return new Promise((resolver) => {
    const velo = el('div', { class: 'velo' })
    const caja = el('div', { class: 'dialogo', role: 'dialog', 'aria-modal': 'true' })
    const cerrar = (valor) => {
      const i = dialogos.indexOf(registro)
      if (i >= 0) dialogos.splice(i, 1)
      velo.remove()
      resolver(valor)
    }
    const registro = { cerrar }
    if (titulo) caja.appendChild(el('h2', null, titulo))
    if (texto) caja.appendChild(el('p', null, texto))
    if (lista && lista.length) caja.appendChild(el('ul', null, lista.map((t) => el('li', null, t))))
    if (contenido) caja.appendChild(typeof contenido === 'function' ? contenido(cerrar) : contenido)
    if (botones && botones.length) {
      caja.appendChild(el('div', { class: 'botones' }, botones.map((b) =>
        el('button', { class: 'boton ' + (b.clase || ''), onclick: () => cerrar(b.valor) }, b.texto))))
    }
    velo.appendChild(caja)
    velo.addEventListener('click', (e) => { if (e.target === velo) cerrar(null) })
    document.body.appendChild(velo)
    dialogos.push(registro)
    if (alAbrir) alAbrir(caja)
  })
}

function confirmar(titulo, texto, ok, peligro) {
  return dialogo({
    titulo, texto,
    botones: [{ texto: t('Cancelar'), valor: false }, { texto: ok || t('Sí'), valor: true, clase: peligro ? 'peligro lleno' : 'principal' }],
  }).then((v) => v === true)
}

function alerta(titulo, texto, lista) {
  return dialogo({ titulo, texto, lista, botones: [{ texto: t('Entendido'), valor: true, clase: 'principal' }] })
}

function pedirTexto(titulo, etiqueta, valor, ayuda) {
  const entrada = el('input', { type: 'text', value: valor || '', maxlength: 60 })
  return dialogo({
    titulo,
    contenido: campo(etiqueta, entrada, ayuda),
    botones: [{ texto: t('Cancelar'), valor: null }, { texto: t('Listo'), valor: 'ok', clase: 'principal' }],
    alAbrir: () => setTimeout(() => entrada.focus(), 50),
  }).then((v) => (v === 'ok' ? entrada.value.trim() : null))
}

// ---------- piezas de formulario ----------

/** Interruptor: cambia al toque; si alCambiar devuelve false (o falla) vuelve atrás. */
function interruptor(valor, alCambiar, etiqueta, deshabilitado) {
  const b = el('button', { class: 'interruptor', role: 'switch', 'aria-checked': String(!!valor), 'aria-label': etiqueta || t('Activar'), disabled: !!deshabilitado })
  b.addEventListener('click', async (e) => {
    e.stopPropagation()
    if (b.dataset.ocupado) return
    const nuevo = b.getAttribute('aria-checked') !== 'true'
    b.setAttribute('aria-checked', String(nuevo))
    b.dataset.ocupado = '1'
    let ok = true
    try {
      ok = (await alCambiar(nuevo)) !== false
    } catch (err) {
      ok = false
    }
    delete b.dataset.ocupado
    if (!ok) b.setAttribute('aria-checked', String(!nuevo))
  })
  return b
}

function fila({ nombre, desc, control, alTocar, antes, clase }) {
  const f = el('div', { class: 'fila' + (alTocar ? ' tocable' : '') + (clase ? ' ' + clase : '') },
    antes || null,
    el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, nombre), desc ? el('div', { class: 'desc' }, desc) : null),
    control || null,
    alTocar && !control ? el('span', { class: 'flecha' }, icono('flecha')) : null)
  if (alTocar) {
    f.setAttribute('role', 'button')
    f.tabIndex = 0
    f.addEventListener('click', alTocar)
    f.addEventListener('keydown', (e) => { if (e.key === 'Enter') alTocar(e) })
  }
  return f
}

function tarjeta(titulo, ayuda, ...hijos) {
  return el('section', { class: 'tarjeta' }, titulo ? el('h2', null, titulo) : null, ayuda ? el('p', { class: 'ayuda' }, ayuda) : null, ...hijos)
}

function campo(etiqueta, control, ayuda) {
  // <label> solo si adentro hay un único control de texto: con botones adentro, tocar la etiqueta los apretaría
  const simple = /^(INPUT|SELECT|TEXTAREA)$/.test(control.tagName) || control.classList.contains('con-prefijo')
  return el(simple ? 'label' : 'div', { class: 'campo' }, el('span', null, etiqueta), control, ayuda ? el('small', null, ayuda) : null)
}

function entrada(valor, alCambiar, opciones) {
  const o = opciones || {}
  const i = el('input', { type: o.tipo || 'text', value: valor == null ? '' : valor, placeholder: o.placeholder || null, maxlength: o.max || null, inputmode: o.modo || null, autocomplete: 'off' })
  i.addEventListener('input', () => alCambiar(i.value))
  return i
}

function area(valor, alCambiar, placeholder, max) {
  const t = el('textarea', { placeholder: placeholder || null, maxlength: max || 2000, rows: 3 })
  t.value = valor || ''
  t.addEventListener('input', () => alCambiar(t.value))
  return t
}

function selector(opciones, valor, alCambiar) {
  const s = el('select', null, opciones.map(([v, t]) => el('option', { value: v, selected: v === valor }, t)))
  s.value = valor
  s.addEventListener('change', () => alCambiar(s.value))
  return s
}

function deslizador(etiqueta, { min, max, paso, valor, formato, alCambiar, alSoltar }) {
  const ver = (v) => (formato ? formato(Number(v)) : String(v))
  const valorTexto = el('span', null, ver(valor))
  const r = el('input', { type: 'range', min, max, step: paso || 1, value: valor, 'aria-label': etiqueta })
  r.addEventListener('input', () => {
    valorTexto.textContent = ver(r.value)
    if (alCambiar) alCambiar(Number(r.value))
  })
  if (alSoltar) r.addEventListener('change', () => alSoltar(Number(r.value)))
  return el('div', { class: 'deslizador' }, el('div', { class: 'arriba' }, el('span', null, etiqueta), valorTexto), r)
}

function segmentos(opciones, valor, alCambiar) {
  const caja = el('div', { class: 'segmentos', role: 'group' })
  const botones = opciones.map(([v, t]) => {
    const b = el('button', { type: 'button', 'aria-pressed': String(v === valor) }, t)
    b.addEventListener('click', () => {
      for (const x of botones) x.setAttribute('aria-pressed', String(x === b))
      alCambiar(v)
    })
    return b
  })
  agregarHijos(caja, botones)
  return caja
}

function casilla(texto, valor, alCambiar, desc) {
  const i = el('input', { type: 'checkbox', checked: !!valor })
  i.addEventListener('change', () => alCambiar(i.checked))
  return el('label', { class: 'casilla' }, i, el('div', { class: 'cuerpo' }, el('div', null, texto), desc ? el('div', { class: 'desc ayuda', style: { margin: 0 } }, desc) : null))
}

/** Lista de textos que se pueden agregar y quitar. Cambia el arreglo que recibe. */
function listaTextos(arreglo, { placeholder, multilinea, max, alCambiar, textoAgregar, largo }) {
  const caja = el('div', { class: 'lista-textos' })
  const dibujar = () => {
    caja.textContent = ''
    arreglo.forEach((texto, i) => {
      const control = multilinea
        ? area(texto, (v) => { arreglo[i] = v; if (alCambiar) alCambiar() }, placeholder, largo)
        : entrada(texto, (v) => { arreglo[i] = v; if (alCambiar) alCambiar() }, { placeholder, max: largo || 60 })
      const quitar = el('button', { type: 'button', class: 'icono-boton', 'aria-label': t('Quitar') }, icono('cerrar'))
      quitar.addEventListener('click', () => { arreglo.splice(i, 1); dibujar(); if (alCambiar) alCambiar() })
      caja.appendChild(el('div', { class: 'item' }, control, quitar))
    })
    if (arreglo.length < (max || 20)) {
      const mas = el('button', { type: 'button', class: 'boton chico', style: { marginTop: '8px' } }, icono('mas'), textoAgregar || t('Agregar'))
      mas.addEventListener('click', () => {
        arreglo.push('')
        dibujar()
        const ultimos = caja.querySelectorAll('input, textarea')
        if (ultimos.length) ultimos[ultimos.length - 1].focus()
        if (alCambiar) alCambiar()
      })
      caja.appendChild(mas)
    }
  }
  dibujar()
  return caja
}

const limpiarTextos = (arr) => (arr || []).map((t) => String(t).trim()).filter(Boolean)

// ---------- estado general ----------

const S = {
  config: null,
  catalogo: null,
  estado: null,
  medios: [],
  conocidos: null,
  gruposWA: null,
  sucio: false, // hay un editor con cambios sin guardar
}
const cacheMedios = new Map()

async function cargarConfig() {
  const r = await api('GET', '/config')
  if (r.estado !== 200 || !r.datos.config) throw new Error(mensajeDe(r))
  S.config = r.datos.config
  S.catalogo = r.datos.catalogo
}

async function cargarEstado() {
  const r = await api('GET', '/estado')
  S.estado = r.estado === 200 ? r.datos : null
  return S.estado
}

async function cargarMedios() {
  const r = await api('GET', '/medios')
  if (r.estado === 200) S.medios = r.datos.medios || []
  return S.medios
}

async function cargarConocidos(forzar) {
  if (S.conocidos && !forzar) return S.conocidos
  const r = await api('GET', '/conocidos')
  S.conocidos = r.estado === 200 ? { usuarios: r.datos.usuarios || [], grupos: r.datos.grupos || [] } : { usuarios: [], grupos: [] }
  return S.conocidos
}

async function cargarGruposWA() {
  const r = await api('GET', '/grupos-whatsapp')
  if (r.estado === 200) S.gruposWA = r.datos.grupos || []
  return r
}

/** Guarda la configuración entera. true si quedó guardada. */
async function guardar(nueva, mensajeOk) {
  try {
    nueva.general.zona = Intl.DateTimeFormat().resolvedOptions().timeZone || ''
  } catch (e) {
    nueva.general.zona = ''
  }
  nueva.general.desfase = new Date().getTimezoneOffset()
  const r = await api('PUT', '/config', { config: nueva })
  if (r.estado === 200 && r.datos.config) {
    S.config = r.datos.config
    if (mensajeOk !== null) aviso(mensajeOk || t('Guardado'))
    return true
  }
  if (r.estado === 409 && r.datos.config) {
    S.config = r.datos.config
    await alerta(t('Alguien cambió algo'), tx(r.datos.mensaje) || t('Mientras mirabas, se cambió algo desde WhatsApp. Ya cargué lo nuevo: revisá y probá de nuevo.'))
    refrescar()
    return false
  }
  if (r.estado === 400 && r.datos.problemas) {
    await alerta(t('Hay que corregir algo'), tx(r.datos.mensaje) || null, r.datos.problemas.map(tx))
    return false
  }
  aviso(mensajeDe(r), true)
  return false
}

/** Cambia algo de la configuración y lo guarda al toque (para interruptores). */
function cambiarYGuardar(cambio, mensajeOk) {
  const c = clonar(S.config)
  cambio(c)
  return guardar(c, mensajeOk)
}

// ---------- medios (imágenes y GIF) ----------

async function urlMedio(id) {
  if (!id) return ''
  if (cacheMedios.has(id)) return cacheMedios.get(id)
  const promesa = api('GET', '/medio?id=' + encodeURIComponent(id)).then((r) => {
    if (r.estado !== 200 || !r.datos.datos) {
      cacheMedios.delete(id)
      return ''
    }
    const d = String(r.datos.datos)
    return d.startsWith('data:') ? d : 'data:' + (r.datos.mime || 'image/png') + ';base64,' + d
  })
  cacheMedios.set(id, promesa)
  return promesa
}

function datosDeMedio(id) {
  return S.medios.find((m) => m.id === id) || null
}

function miniatura(id, { elegida, alTocar } = {}) {
  const m = datosDeMedio(id)
  const esVideo = !!(m && m.tipo === 'video')
  const img = el('img', { alt: (m && m.nombre) || t('Imagen'), loading: 'lazy' })
  urlMedio(id).then((u) => {
    if (!u) return
    if (!esVideo) img.src = u
    else cuadroDeVideo(u).then((c) => { img.src = c.toDataURL('image/jpeg', 0.8) }).catch(() => {})
  })
  const b = el('button', { type: 'button', class: 'miniatura' + (elegida ? ' elegida' : ''), 'aria-label': (m && m.nombre) || t('Imagen') }, img,
    m && (m.tipo === 'gif' || esVideo) ? el('span', { class: 'tipo' }, esVideo ? t('VIDEO') : 'GIF') : null)
  if (alTocar) b.addEventListener('click', alTocar)
  return b
}

function elegirArchivo(accept) {
  return new Promise((resolver) => {
    const i = el('input', { type: 'file', accept: accept || 'image/*', style: { display: 'none' } })
    i.addEventListener('change', () => {
      resolver(i.files && i.files[0] ? i.files[0] : null)
      i.remove()
    })
    document.body.appendChild(i)
    i.click()
  })
}

function leerComoDataURL(archivo) {
  return new Promise((ok, mal) => {
    const lector = new FileReader()
    lector.onload = () => ok(String(lector.result))
    lector.onerror = () => mal(new Error(t('No se pudo leer el archivo.')))
    lector.readAsDataURL(archivo)
  })
}

/** Primer cuadro de un video como canvas (sirve donde se usaría una imagen). */
function cuadroDeVideo(src) {
  return new Promise((ok, mal) => {
    const v = document.createElement('video')
    v.muted = true
    v.playsInline = true
    v.preload = 'auto'
    const listo = () => {
      const c = document.createElement('canvas')
      c.width = v.videoWidth || 1
      c.height = v.videoHeight || 1
      c.getContext('2d').drawImage(v, 0, 0, c.width, c.height)
      ok(c)
    }
    v.addEventListener('loadeddata', () => {
      if (v.currentTime > 0) return listo()
      v.addEventListener('seeked', listo, { once: true })
      v.currentTime = 0.05
    }, { once: true })
    v.addEventListener('error', () => mal(new Error(t('Ese video no se pudo abrir.'))), { once: true })
    v.src = src
  })
}

function cargarImagen(src) {
  return new Promise((ok, mal) => {
    const img = new Image()
    img.onload = () => ok(img)
    img.onerror = () => mal(new Error(t('Esa imagen no se pudo abrir.')))
    img.src = src
  })
}

/** Achica una imagen a máximo `lado` px y la devuelve como dataURL (PNG para conservar transparencia). */
async function achicarImagen(archivo, lado, formato) {
  const url = URL.createObjectURL(archivo)
  try {
    const img = await cargarImagen(url)
    const escala = Math.min(1, lado / Math.max(img.naturalWidth, img.naturalHeight))
    const c = document.createElement('canvas')
    c.width = Math.max(1, Math.round(img.naturalWidth * escala))
    c.height = Math.max(1, Math.round(img.naturalHeight * escala))
    c.getContext('2d').drawImage(img, 0, 0, c.width, c.height)
    return c.toDataURL(formato || 'image/png', 0.9)
  } finally {
    URL.revokeObjectURL(url)
  }
}

/** Sube una imagen, GIF o video corto del teléfono a la galería del bot. Devuelve el medio o null. */
async function subirDelTelefono() {
  const archivo = await elegirArchivo('image/*,video/*')
  if (!archivo) return null
  let datos
  try {
    if (String(archivo.type).startsWith('video/')) {
      if (!['video/mp4', 'video/webm', 'video/3gpp', 'video/quicktime'].includes(archivo.type)) {
        await alerta(t('Ese video no sirve'), t('Usá un video MP4 o WEBM.'))
        return null
      }
      if (archivo.size > 5 * 1024 * 1024) {
        await alerta(t('Ese video es muy pesado'), t('Elegí uno de menos de 5 MB. Para un efecto alcanza con unos segundos: se usan los primeros 6.'))
        return null
      }
      datos = await leerComoDataURL(archivo)
    } else if (archivo.type === 'image/gif') {
      if (archivo.size > 4 * 1024 * 1024) {
        await alerta(t('Ese GIF es muy pesado'), t('Elegí uno de menos de 4 MB.'))
        return null
      }
      datos = await leerComoDataURL(archivo)
    } else {
      datos = await achicarImagen(archivo, 1024)
      if (datos.length > 7.5 * 1024 * 1024) datos = await achicarImagen(archivo, 1024, 'image/jpeg')
    }
  } catch (e) {
    aviso(e.message || t('No se pudo abrir esa imagen.'), true)
    return null
  }
  aviso(t('Subiendo…'))
  const r = await api('POST', '/medios', { nombre: (archivo.name || 'imagen').slice(0, 60), datos })
  if (r.estado !== 200 || !r.datos.medio) {
    aviso(mensajeDe(r), true)
    return null
  }
  const medio = r.datos.medio
  S.medios = S.medios.filter((m) => m.id !== medio.id).concat([medio])
  cacheMedios.set(medio.id, Promise.resolve(datos))
  aviso(medio.tipo === 'video' ? t('Video guardado') : t('Imagen guardada'))
  return medio
}

/** Ventana para elegir una imagen de la galería (o subir una). Devuelve el id o null. */
async function elegirMedio(titulo, actual) {
  await cargarMedios()
  return dialogo({
    titulo: titulo || t('Elegí una imagen'),
    contenido: (cerrar) => {
      const caja = el('div')
      const grilla = el('div', { class: 'galeria' })
      const dibujar = () => {
        grilla.textContent = ''
        if (!S.medios.length) grilla.appendChild(el('p', { class: 'vacio', style: { gridColumn: '1 / -1' } }, t('Todavía no hay imágenes. Subí una del teléfono (también GIF o video).')))
        for (const m of S.medios) grilla.appendChild(miniatura(m.id, { elegida: m.id === actual, alTocar: () => cerrar(m.id) }))
      }
      dibujar()
      const subir = el('button', { type: 'button', class: 'boton principal' }, icono('subir'), t('Subir del teléfono'))
      subir.addEventListener('click', async () => {
        const m = await subirDelTelefono()
        if (m) cerrar(m.id)
      })
      caja.appendChild(subir)
      caja.appendChild(grilla)
      return caja
    },
    botones: [{ texto: t('Cancelar'), valor: null }],
  })
}

/** Muestra la imagen elegida con botones para cambiarla o quitarla. */
/** Varias imágenes (el bot elige una al azar). Cambia la lista que recibe. */
function selectorVariosMedios(lista, alCambiar, { maximo = 50 } = {}) {
  const caja = el('div', { class: 'medio-elegido' })
  const dibujar = () => {
    caja.textContent = ''
    const grilla = el('div', { class: 'galeria' })
    lista.forEach((id, i) => {
      const quitar = el('button', { type: 'button', class: 'boton chico peligro' }, t('Quitar'))
      quitar.addEventListener('click', () => { lista.splice(i, 1); alCambiar(lista); dibujar() })
      grilla.appendChild(el('div', null, miniatura(id), quitar))
    })
    if (lista.length) caja.appendChild(grilla)
    if (lista.length < maximo) {
      const agregar = el('button', { type: 'button', class: 'boton chico' }, lista.length ? t('Agregar otra imagen') : t('Elegir imagen o GIF'))
      agregar.addEventListener('click', async () => {
        const id = await elegirMedio()
        if (id && !lista.includes(id)) {
          lista.push(id)
          alCambiar(lista)
          dibujar()
        }
      })
      caja.appendChild(el('div', { class: 'botones' }, agregar))
    }
  }
  dibujar()
  return caja
}

function selectorMedio(valor, alCambiar, { titulo, sinQuitar } = {}) {
  const caja = el('div', { class: 'medio-elegido' })
  let actual = valor || ''
  const dibujar = () => {
    caja.textContent = ''
    if (actual) caja.appendChild(miniatura(actual))
    const elegir = el('button', { type: 'button', class: 'boton chico' }, actual ? t('Cambiar imagen') : t('Elegir imagen o GIF'))
    elegir.addEventListener('click', async () => {
      const id = await elegirMedio(titulo, actual)
      if (id) {
        actual = id
        alCambiar(id)
        dibujar()
      }
    })
    const botones = el('div', { class: 'botones' }, elegir)
    if (actual && !sinQuitar) {
      const quitar = el('button', { type: 'button', class: 'boton chico peligro', style: { marginTop: '6px' } }, t('Quitar'))
      quitar.addEventListener('click', () => { actual = ''; alCambiar(''); dibujar() })
      botones.appendChild(quitar)
    }
    caja.appendChild(botones)
  }
  dibujar()
  return caja
}

// ---------- personas y grupos ----------

/** Ventana para elegir a alguien: escribiendo el número o tocando a alguien que ya usó el bot. */
async function elegirPersona(titulo, ayuda) {
  const conocidos = await cargarConocidos()
  const numero = el('input', { type: 'tel', placeholder: t('Ej: 388 412-3456 con código de país'), inputmode: 'tel', autocomplete: 'off' })
  const nombre = el('input', { type: 'text', placeholder: t('Opcional'), maxlength: 60 })
  return dialogo({
    titulo: titulo || t('Elegí a una persona'),
    contenido: (cerrar) => {
      const caja = el('div', null,
        ayuda ? el('p', null, ayuda) : null,
        campo(t('Número de WhatsApp'), numero, t('Con el código de país. Ejemplo: +54 9 388 412-3456')),
        campo(t('Nombre'), nombre))
      const listo = el('button', { type: 'button', class: 'boton principal' }, t('Agregar este número'))
      listo.addEventListener('click', () => {
        const n = limpiarNumero(numero.value)
        if (!n) {
          aviso(t('Ese número no se entiende. Escribilo completo, con el código de país.'), true)
          numero.focus()
          return
        }
        cerrar({ numero: n, nombre: nombre.value.trim() })
      })
      caja.appendChild(listo)
      if (conocidos.usuarios.length) {
        caja.appendChild(el('div', { class: 'titulo-seccion', style: { margin: '18px 0 4px' } }, t('O tocá a alguien que ya usó el bot')))
        for (const u of conocidos.usuarios.slice(0, 60)) {
          caja.appendChild(fila({
            nombre: u.nombre || verNumero(u.numero || u.jid),
            desc: u.nombre ? verNumero(u.numero || u.jid) : null,
            alTocar: () => cerrar({ numero: u.numero || u.jid, nombre: u.nombre || '' }),
          }))
        }
      }
      return caja
    },
    botones: [{ texto: t('Cancelar'), valor: null }],
  })
}

/** Chips de personas que se pueden quitar, más un botón para agregar. Cambia el arreglo que recibe. */
function selectorPersonas(arreglo, { alCambiar, textoAgregar, confirmarQuitar, tituloElegir } = {}) {
  const caja = el('div')
  const dibujar = () => {
    caja.textContent = ''
    const chips = el('div', { class: 'chips' })
    if (!arreglo.length) chips.appendChild(el('span', { class: 'ayuda' }, t('Nadie todavía.')))
    arreglo.forEach((n, i) => {
      const nombre = nombreDe(n)
      const quitar = el('button', { type: 'button', class: 'quitar', 'aria-label': t('Quitar') }, '×')
      quitar.addEventListener('click', async (e) => {
        e.stopPropagation()
        if (confirmarQuitar && !(await confirmar(t('¿Quitar a esta persona?'), (nombre ? nombre + ' · ' : '') + verNumero(n), t('Quitar'), true))) return
        const copia = arreglo.slice()
        arreglo.splice(i, 1)
        if (alCambiar && (await alCambiar()) === false) arreglo.splice(0, arreglo.length, ...copia)
        dibujar()
      })
      chips.appendChild(el('span', { class: 'chip' }, el('span', null, nombre ? nombre + ' · ' + verNumero(n) : verNumero(n)), quitar))
    })
    caja.appendChild(chips)
    const mas = el('button', { type: 'button', class: 'boton chico', style: { marginTop: '10px' } }, icono('mas'), textoAgregar || t('Agregar persona'))
    mas.addEventListener('click', async () => {
      const p = await elegirPersona(tituloElegir)
      if (!p) return
      if (arreglo.some((x) => x === p.numero || mismoNumero(x, p.numero))) {
        aviso(t('Esa persona ya está en la lista.'))
        return
      }
      arreglo.push(p.numero)
      if (p.nombre) {
        S.config.usuarios.conocidos[p.numero] = p.nombre
        S.nombresNuevos = Object.assign(S.nombresNuevos || {}, { [p.numero]: p.nombre })
      }
      if (alCambiar && (await alCambiar()) === false) arreglo.pop()
      dibujar()
    })
    caja.appendChild(mas)
  }
  dibujar()
  return caja
}

/** Une los nombres que se escribieron al agregar personas (para mostrarlos después). */
function sumarNombresNuevos(c) {
  if (S.nombresNuevos) {
    Object.assign(c.usuarios.conocidos, S.nombresNuevos)
    S.nombresNuevos = null
  }
}

function gruposConocidos() {
  const mapa = new Map()
  for (const [jid, g] of Object.entries(S.config.grupos)) mapa.set(jid, { jid, nombre: g.nombre || '' })
  for (const g of S.gruposWA || []) mapa.set(g.jid, { jid: g.jid, nombre: g.nombre || (mapa.get(g.jid) || {}).nombre || '', participantes: g.participantes })
  for (const g of (S.conocidos && S.conocidos.grupos) || []) if (!mapa.has(g.jid) || !mapa.get(g.jid).nombre) mapa.set(g.jid, { jid: g.jid, nombre: g.nombre || '' })
  return [...mapa.values()].sort((a, b) => (a.nombre || 'zzz').localeCompare(b.nombre || 'zzz'))
}

/** Nombre del grupo, o '' si no se sabe. */
const nombreGrupo = (jid) => {
  const g = gruposConocidos().find((x) => x.jid === jid)
  return (g && g.nombre) || ''
}

/** Elegir en qué grupos o para qué personas vale algo: todos / solo estos / todos menos estos. */
function selectorAcceso(acceso, tipo, alCambiar) {
  const caja = el('div')
  const lista = el('div')
  const dibujarLista = () => {
    lista.textContent = ''
    if (acceso.modo === 'todos') return
    if (tipo === 'grupos') {
      const grupos = gruposConocidos()
      if (!grupos.length) lista.appendChild(el('p', { class: 'ayuda' }, t('Todavía no conozco grupos. Usá el bot en un grupo o abrí la sección Grupos.')))
      for (const g of grupos) {
        lista.appendChild(casilla(g.nombre || t('Grupo sin nombre'), acceso.lista.includes(g.jid), (si) => {
          acceso.lista = acceso.lista.filter((x) => x !== g.jid)
          if (si) acceso.lista.push(g.jid)
          if (alCambiar) alCambiar()
        }))
      }
    } else {
      lista.appendChild(selectorPersonas(acceso.lista, { alCambiar }))
    }
  }
  caja.appendChild(segmentos([['todos', t('Todos')], ['solo', t('Solo estos')], ['excepto', t('Menos estos')]], acceso.modo, (m) => {
    acceso.modo = m
    dibujarLista()
    if (alCambiar) alCambiar()
  }))
  caja.appendChild(el('small', { class: 'ayuda', style: { display: 'block', marginTop: '6px' } },
    tipo === 'grupos'
      ? t('«Solo estos»: funciona únicamente en los grupos que marques. «Menos estos»: en todos menos los que marques.')
      : t('«Solo estos»: lo pueden usar únicamente las personas que agregues. «Menos estos»: todos menos las que agregues.')))
  caja.appendChild(lista)
  dibujarLista()
  return caja
}

const OPCIONES_NIVEL = () => Object.entries(S.catalogo.niveles).map(([k, v]) => [k, td(v)])

// ---------- navegación ----------

const pila = []
let relojEstado = null

function ir(seccion, params) {
  if (pila.length) pila[pila.length - 1].scroll = window.scrollY
  pila.push({ seccion, params: params || {} })
  S.sucio = false
  mostrar('adelante')
  window.scrollTo(0, 0)
}

async function volver() {
  if (dialogos.length) {
    dialogos[dialogos.length - 1].cerrar(null)
    return true
  }
  if (pila.length <= 1) return false
  if (S.sucio && !(await confirmar(t('¿Salir sin guardar?'), t('Hiciste cambios que todavía no guardaste.'), t('Salir sin guardar'), true))) return true
  S.sucio = false
  pila.pop()
  const arriba = pila[pila.length - 1]
  mostrar('atras')
  window.scrollTo(0, arriba.scroll || 0)
  return true
}

/** La app llama a esto con el botón «atrás» de Android. true: el panel lo manejó. */
window.boticaAtras = function () {
  if (dialogos.length || pila.length > 1) {
    volver()
    return true
  }
  return false
}

function cerrarPanel() {
  try {
    window.Botica.cerrar()
  } catch (e) {
    aviso(t('Usá el botón atrás del teléfono para volver.'))
  }
}

function refrescar() {
  const y = window.scrollY
  mostrar()
  window.scrollTo(0, y)
}

let relojAnimacion = null

/** Dibuja la sección de arriba de la pila. `animar`: 'adelante' o 'atras' al cambiar de vista. */
function mostrar(animar) {
  clearInterval(relojEstado)
  const actual = pila[pila.length - 1]
  const def = SECCIONES[actual.seccion]
  const vista = $('#vista')
  vista.textContent = ''
  $('#titulo').textContent = typeof def.titulo === 'function' ? def.titulo(actual.params) : t(def.titulo)
  ponerChipEstado(actual.seccion === 'inicio')
  const boton = $('#atras')
  boton.textContent = ''
  boton.appendChild(icono(pila.length > 1 ? 'atras' : 'cerrar'))
  boton.setAttribute('aria-label', pila.length > 1 ? t('Volver') : t('Cerrar el panel'))
  // la vista entra deslizando y sus bloques aparecen de a uno (estilos.css); al refrescar, no
  clearTimeout(relojAnimacion)
  vista.classList.remove('entra-adelante', 'entra-atras')
  if (animar) {
    void vista.offsetWidth // reinicia la animación
    vista.classList.add('entra-' + animar)
    relojAnimacion = setTimeout(() => vista.classList.remove('entra-adelante', 'entra-atras'), 700)
  }
  try {
    def.dibujar(vista, actual.params)
  } catch (e) {
    console.error(e)
    vista.appendChild(tarjeta(t('Algo salió mal'), t('No se pudo mostrar esta parte del panel. Volvé atrás y probá de nuevo.')))
  }
}

/** Etiqueta de la cabecera (● ACTIVO, ● PAUSADO, ● APAGADO…), como en la app. Solo en el inicio. */
function ponerChipEstado(ver) {
  const chip = $('#chip-estado')
  if (!chip) return
  chip.classList.toggle('oculto', !ver)
  if (!ver) return
  const e = S.estado
  let texto = t('APAGADO'), clase = ''
  if (e && !e.soloPanel) {
    if (e.estado === 'conectado') [texto, clase] = S.config.general.activo ? [t('ACTIVO'), 'verde'] : [t('PAUSADO'), 'ambar']
    else if (e.estado === 'sin_vincular' || e.estado === 'sesion_cerrada') [texto, clase] = [t('FALTA VINCULAR'), 'cian']
    else if (e.estado === 'error') [texto, clase] = [t('PROBLEMA'), 'rosa']
    else [texto, clase] = [t('CONECTANDO'), 'cian']
  }
  chip.className = 'chip-estado ' + clase
  chip.textContent = '● ' + texto
}

// ---------- secciones ----------

const NOMBRES_ESTADO = {
  conectado: ['Conectado', 'verde'],
  conectando: ['Conectando…', 'ambar'],
  reconectando: ['Reconectando…', 'ambar'],
  sin_vincular: ['Falta vincular WhatsApp', 'rojo'],
  sesion_cerrada: ['WhatsApp cerró la sesión', 'rojo'],
  pidiendo_codigo: ['Pidiendo el código…', 'ambar'],
  esperando_codigo: ['Esperando el código', 'ambar'],
  error: ['Hay un problema', 'rojo'],
  apagado: ['Apagado', ''],
}

// El inicio, ordenado por lo que más se usa: primero manejar el bot, después el contenido, al final el sistema.
const MOSAICOS = [
  ['Manejar el bot', [
    ['comandos', 'comandos', 'Comandos', 'Prender, apagar y crear comandos'],
    ['grupos', 'grupos', 'Grupos', 'Dónde contesta el bot'],
    ['personas', 'personas', 'Personas', 'Dueños, administradores y bloqueos'],
    ['modulos', 'modulos', 'Módulos', 'Partes del bot y si andan bien'],
  ]],
  ['Contenido', [
    ['efectos', 'efectos', 'Efectos', 'Ponerle cosas encima a las fotos'],
    ['interacciones', 'interacciones', 'Interacciones', 'Abrazar, saludar… con un GIF'],
    ['respuestas', 'respuestas', 'Respuestas', 'Contestar solo a ciertas palabras'],
    ['buscador', 'buscador', 'Buscador', 'Imágenes y GIF del /bf'],
  ]],
  ['Sistema', [
    ['ajustes', 'ajustes', 'Ajustes', 'Horario, galería y más'],
    ['actividad', 'actividad', 'Actividad', 'Qué pasó y quién lo usó'],
    ['avanzado', 'consola', 'Avanzado', 'Consola de Termux'],
  ]],
]

function dibujarInicio(v) {
  const e = S.estado
  const conectadoAlGuardian = !!e
  const [nombreEstado, color] = conectadoAlGuardian ? NOMBRES_ESTADO[e.estado] || [e.estado, 'ambar'] : ['El bot está apagado', '']
  const nombreEstadoVisible = tx(nombreEstado)
  const activo = S.config.general.activo
  const detalle = !conectadoAlGuardian
    ? t('Encendelo desde la pantalla principal de la app.')
    : e.soloPanel
      ? t('Podés cambiar todo igual: se usa cuando enciendas el bot desde la pantalla principal.')
    : e.estado === 'conectado'
      ? (activo ? t('Contestando') : t('Pausado: solo le contesta al dueño')) + (e.numero ? ' · +' + e.numero : '')
      : tx(e.error || '')
  const estado = el('div', { class: 'estado-bot' },
    el('span', { class: 'punto ' + (conectadoAlGuardian && e.estado === 'conectado' && !activo ? 'ambar' : color) }),
    el('div', { class: 'cuerpo' }, el('div', { class: 'titulo' }, conectadoAlGuardian && e.estado === 'conectado' && !activo ? t('Pausado') : nombreEstadoVisible), detalle ? el('div', { class: 'ayuda', style: { margin: 0 } }, detalle) : null))
  const grande = el('div', { class: 'interruptor-grande' },
    el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, t('Bot activo')), el('div', { class: 'ayuda', style: { margin: 0 } }, activo ? t('Contesta los comandos en WhatsApp.') : t('En pausa. Sigue conectado, pero solo te contesta a vos.'))),
    interruptor(activo, async (si) => {
      if (!si && !(await confirmar(t('¿Pausar el bot?'), t('Deja de contestar a todos menos a vos (el dueño). Lo podés volver a activar acá o escribiendo /bot encender.'), t('Pausar'), true))) return false
      const ok = await cambiarYGuardar((c) => { c.general.activo = si }, si ? t('Bot activo') : t('Bot en pausa'))
      if (ok) refrescar()
      return ok
    }, t('Bot activo')))
  v.appendChild(el('section', { class: 'tarjeta' }, estado, grande))
  const pasos = tarjetaPrimerosPasos()
  if (pasos) v.appendChild(pasos)

  for (const [grupo, mosaicos] of MOSAICOS) {
    v.appendChild(el('h2', { class: 'titulo-seccion' }, t(grupo)))
    const grilla = el('div', { class: 'cuadricula' })
    for (const [seccion, ic, titulo, sub] of mosaicos) {
      grilla.appendChild(el('button', { type: 'button', class: 'mosaico', onclick: () => ir(seccion) },
        el('span', { class: 'icono' }, icono(ic)), el('b', null, t(titulo)), el('small', null, t(sub))))
    }
    v.appendChild(grilla)
  }

  relojEstado = setInterval(async () => {
    const antes = JSON.stringify(S.estado)
    await cargarEstado()
    if (JSON.stringify(S.estado) !== antes && pila.length === 1 && !dialogos.length) refrescar()
  }, 5000)
}

// Primeros pasos: una lista corta que se tilda sola. Se oculta para siempre con «Ocultar».
const CLAVE_PASOS = 'boticaria-primeros-pasos'

function pasosOcultos() {
  try {
    return localStorage.getItem(CLAVE_PASOS) === 'oculto'
  } catch (e) {
    return false
  }
}

function tarjetaPrimerosPasos() {
  if (pasosOcultos()) return null
  const caja = el('section', { class: 'tarjeta' })
  const dibujar = () => {
    caja.textContent = ''
    const c = S.config
    const pasos = [
      [t('Conectar WhatsApp'), t('Se hace desde la pantalla principal de la app.'), !!(S.estado && S.estado.estado === 'conectado'), null],
      [t('Probar un comando'), t('Escribí /ayuda o mandá una foto con /s en cualquier chat.'), !!(S.conocidos && S.conocidos.usuarios && S.conocidos.usuarios.length), null],
      [t('Elegir administradores'), t('Personas que te ayudan a manejar el bot.'), c.usuarios.admins.length > 0, 'personas'],
      // el bot viene con /gey como comando propio de fábrica: ese no cuenta
      [t('Crear tu propio comando'), t('En Comandos, tocá «Crear comando».'), c.personalizados.some((p) => p.id !== 'gey'), 'comandos'],
    ]
    const listos = pasos.every((p) => p[2])
    const ocultar = el('button', { type: 'button', class: 'boton' }, t('Ocultar'))
    ocultar.addEventListener('click', () => {
      try {
        localStorage.setItem(CLAVE_PASOS, 'oculto')
      } catch (e) {}
      caja.remove()
    })
    agregarHijos(caja, [
      el('h2', null, t('Primeros pasos')),
      listos ? el('p', { class: 'ayuda' }, t('¡Listo! Ya sabés lo básico.')) : null,
      pasos.map(([nombre, desc, hecho, destino]) => fila({
        antes: el('span', { class: 'paso' + (hecho ? ' hecho' : ''), 'aria-label': hecho ? t('Hecho') : t('Falta') }, hecho ? '✓' : '○'),
        nombre, desc,
        alTocar: destino ? () => ir(destino) : undefined,
      })),
      el('div', { class: 'botones' }, ocultar),
    ])
  }
  dibujar()
  // quién usó el bot se pide aparte, sin frenar el inicio
  if (!S.conocidos) cargarConocidos().then(() => { if (caja.isConnected) dibujar() })
  return caja
}

// ----- comandos -----

function nombreModulo(id) {
  return id && S.catalogo.modulos[id] ? td(S.catalogo.modulos[id].nombre) : t('Del sistema')
}

const NOMBRE_TIPO = { respuesta: 'Respuesta', efecto: 'Efecto', interaccion: 'Interacción' }

function dibujarComandos(v, params) {
  const c = S.config
  let filtro = ''
  const lista = el('div')
  const buscar = el('input', { type: 'search', placeholder: t('Buscar un comando…'), 'aria-label': t('Buscar un comando') })
  buscar.addEventListener('input', () => { filtro = buscar.value.trim().toLowerCase(); dibujar() })
  v.appendChild(buscar)
  v.appendChild(lista)

  const coincide = (...textos) => !filtro || textos.join(' ').toLowerCase().includes(filtro)

  function filaPropio(p) {
    const moduloApagado = c.modulos[moduloDeTipo(p.tipo)] === false
    return fila({
      nombre: el('span', null, el('code', { class: 'cmd' }, '/' + p.nombre), el('span', { class: 'etiqueta' }, t(NOMBRE_TIPO[p.tipo])), moduloApagado ? el('span', { class: 'etiqueta ambar' }, t('Módulo apagado')) : null),
      desc: td(p.descripcion) || null,
      alTocar: () => ir('comando', { id: p.id }),
      control: interruptor(p.activo, (si) => cambiarYGuardar((x) => { const q = x.personalizados.find((y) => y.id === p.id); if (q) q.activo = si }, si ? t('/{0} prendido', p.nombre) : t('/{0} apagado', p.nombre)), t('Activar /{0}', p.nombre)),
    })
  }

  function dibujar() {
    lista.textContent = ''
    // tus comandos, por categoría
    const propios = c.personalizados.filter((p) => coincide(p.nombre, p.alias.join(' '), p.descripcion, td(p.descripcion), p.categoria, td(p.categoria)))
    lista.appendChild(el('div', { class: 'titulo-seccion' }, t('Tus comandos')))
    if (!propios.length) {
      lista.appendChild(tarjeta(null, filtro ? t('Ningún comando tuyo coincide.') : t('Todavía no creaste comandos. Tocá «Crear comando».')))
    } else {
      const porCategoria = new Map()
      for (const p of propios) {
        const k = p.categoria || 'Otros'
        if (!porCategoria.has(k)) porCategoria.set(k, [])
        porCategoria.get(k).push(p)
      }
      for (const [cat, items] of [...porCategoria].sort((a, b) => a[0].localeCompare(b[0]))) {
        lista.appendChild(tarjeta(td(cat), null, items.map(filaPropio)))
      }
    }
    // los que trae el bot, por módulo
    lista.appendChild(el('div', { class: 'titulo-seccion' }, t('Los que trae el bot')))
    const porModulo = new Map()
    for (const [id, info] of Object.entries(S.catalogo.comandos)) {
      const ajuste = c.comandos[id] || {}
      if (!coincide(id, info.nombres.join(' '), (ajuste.alias || []).join(' '), info.descripcion, td(info.descripcion), nombreModulo(info.modulo))) continue
      const k = nombreModulo(info.modulo)
      if (!porModulo.has(k)) porModulo.set(k, [])
      porModulo.get(k).push([id, info, ajuste])
    }
    if (!porModulo.size) lista.appendChild(tarjeta(null, t('Ningún comando del bot coincide.')))
    for (const [mod, items] of porModulo) {
      lista.appendChild(tarjeta(mod, null, items.map(([id, info, ajuste]) => {
        const moduloApagado = info.modulo && c.modulos[info.modulo] === false
        return fila({
          nombre: el('span', null, el('code', { class: 'cmd' }, '/' + info.nombres[0]), moduloApagado ? el('span', { class: 'etiqueta ambar' }, t('Módulo apagado')) : null,
            ajuste.nivel && ajuste.nivel !== 'todos' ? el('span', { class: 'etiqueta' }, td(S.catalogo.niveles[ajuste.nivel])) : null),
          desc: td(info.descripcion),
          alTocar: () => ir('comandoBot', { id }),
          control: info.fijo
            ? el('span', { class: 'etiqueta verde' }, t('Siempre'))
            : interruptor(ajuste.activo !== false, (si) => cambiarYGuardar((x) => { x.comandos[id].activo = si }, si ? t('/{0} prendido', info.nombres[0]) : t('/{0} apagado', info.nombres[0])), t('Activar /{0}', info.nombres[0])),
        })
      })))
    }
  }
  dibujar()
  const crear = el('button', { type: 'button', class: 'flotante' }, icono('mas'), t('Crear comando'))
  crear.addEventListener('click', async () => {
    const tipo = await dialogo({
      titulo: t('¿Qué tipo de comando?'),
      contenido: (cerrar) => el('div', null,
        fila({ nombre: t('Respuesta'), desc: t('Contesta con un mensaje, una imagen o un GIF.'), alTocar: () => cerrar('respuesta') }),
        fila({ nombre: t('Efecto de foto'), desc: t('Le pone un efecto a una foto de perfil o a la imagen que manden.'), alTocar: () => cerrar('efecto') }),
        fila({ nombre: t('Interacción'), desc: t('Abrazar, saludar, golpear… a alguien con un GIF.'), alTocar: () => cerrar('interaccion') })),
      botones: [{ texto: t('Cancelar'), valor: null }],
    })
    if (tipo) ir('comando', { nuevo: nuevoPersonalizado(tipo) })
  })
  v.appendChild(crear)
}

function moduloDeTipo(tipo) {
  return tipo === 'efecto' ? 'efectos' : tipo === 'interaccion' ? 'interacciones' : 'personalizados'
}

function nuevoPersonalizado(tipo, extra) {
  return Object.assign({
    id: nuevoId('p'),
    nombre: '',
    alias: [],
    descripcion: '',
    categoria: tipo === 'interaccion' ? 'Interacción' : tipo === 'efecto' ? 'Efectos' : 'Otros',
    palabras: [],
    tipo,
    activo: true,
    nivel: 'todos',
    grupos: { modo: 'todos', lista: [] },
    usuarios: { modo: 'todos', lista: [] },
    respuesta: { textos: [''], medio: '' },
    efecto: { plantilla: (S.config.plantillas[0] || {}).id || '', origen: 'auto', salida: 'imagen', texto: '', fija: '' },
    interaccion: { busqueda: '', categoria: '', frases: tipo === 'interaccion' ? [t('{autor} … a {objetivo}')] : [], frasesSolo: [] },
  }, extra || {})
}

/** Nombres ocupados por todo lo demás (para avisar antes de guardar). */
function nombresOcupados(menosId) {
  const mapa = new Map()
  for (const [id, info] of Object.entries(S.catalogo.comandos)) {
    for (const n of info.nombres) mapa.set(n, n === info.nombres[0] ? t('el bot') : t('/{0} (del bot)', info.nombres[0]))
    for (const a of (S.config.comandos[id] || {}).alias || []) mapa.set(a, t('/{0} (del bot)', info.nombres[0]))
  }
  for (const p of S.config.personalizados) {
    if (p.id === menosId) continue
    mapa.set(p.nombre, '/' + p.nombre)
    for (const a of p.alias) mapa.set(a, '/' + p.nombre)
  }
  return mapa
}

const ETIQUETAS_GIF = {
  hug: 'abrazo', kiss: 'beso', peck: 'besito', slap: 'cachetada', punch: 'piña', kick: 'patada', pat: 'caricia', wave: 'saludo',
  run: 'correr', clap: 'aplauso', shoot: 'disparo', cry: 'llorar', dance: 'bailar', happy: 'feliz', laugh: 'reír', bite: 'morder',
  cuddle: 'acurrucar', highfive: 'chocar los cinco', handhold: 'de la mano', poke: 'pinchar', blush: 'sonrojarse', smile: 'sonreír',
  sleep: 'dormir', angry: 'enojado', bonk: 'coscorrón', tickle: 'cosquillas', feed: 'dar de comer', thumbsup: 'pulgar arriba',
  yeet: 'revolear', wink: 'guiñar', stare: 'mirar fijo', think: 'pensar', shrug: 'no sé', facepalm: 'mano en la cara', salute: 'saludo militar',
  bored: 'aburrido', confused: 'confundido', nod: 'decir que sí', nope: 'decir que no', pout: 'puchero', smug: 'canchero', yawn: 'bostezo',
  carry: 'llevar en brazos', handshake: 'dar la mano', blowkiss: 'tirar un beso', shocked: 'sorprendido', baka: 'tonto', spin: 'girar',
  tableflip: 'dar vuelta la mesa', lurk: 'espiar', nom: 'comer', sip: 'tomar', teehee: 'risita', wag: 'mover la cola', bleh: 'sacar la lengua',
  lappillow: 'regazo', kabedon: 'contra la pared', nya: 'miau', shake: 'sacudir',
}

function dibujarComando(v, params) {
  const existente = params.id ? S.config.personalizados.find((p) => p.id === params.id) : null
  if (params.id && !existente) {
    v.appendChild(tarjeta(t('Ese comando ya no existe'), t('Puede que lo hayan borrado. Volvé atrás.')))
    return
  }
  const d = clonar(existente || params.nuevo)
  if (!d.respuesta.textos.length) d.respuesta.textos.push('')
  // vista previa (estilo neón): cómo se vería en el chat
  const previa = vistaPrevia()
  const actualizarPrevia = () => previa.poner(d)
  const sucio = () => { S.sucio = true; actualizarPrevia() }
  v.appendChild(previa.caja)

  const vistaNombre = el('code', { class: 'cmd' }, '/' + (d.nombre || t('nombre')))
  const nombre = entrada(d.nombre, (x) => {
    d.nombre = x
    vistaNombre.textContent = '/' + (limpiarNombreComando(x) || x.trim().toLowerCase() || t('nombre'))
    sucio()
  }, { placeholder: t('ej: marco'), max: 24 })
  const conPrefijo = el('div', { class: 'con-prefijo' }, el('b', null, '/'), nombre)

  const categorias = [...new Set(S.config.personalizados.map((p) => p.categoria).concat(['Efectos', 'Interacción', 'Diversión', 'Otros']))]
  // las categorías de fábrica se muestran traducidas; si eligen una de esas, se guarda la original
  const datalist = el('datalist', { id: 'categorias' }, categorias.map((x) => el('option', { value: td(x) })))
  const desTraducir = (x) => categorias.find((k) => td(k) === x) || x
  const categoria = entrada(td(d.categoria), (x) => { d.categoria = desTraducir(x); sucio() }, { placeholder: t('ej: Diversión'), max: 30 })
  categoria.setAttribute('list', 'categorias')

  v.appendChild(tarjeta(t('1. ¿Qué nombre tendrá?'), null,
    el('div', { class: 'fila sin-borde' }, el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, t('Activo')), el('div', { class: 'desc' }, t('Si está apagado, el bot no lo contesta.'))),
      interruptor(d.activo, (si) => { d.activo = si; sucio() }, t('Activo'))),
    campo(t('Nombre del comando'), conPrefijo, t('Letras, números o guiones, sin espacios. Así se escribe:')),
    el('div', { style: { marginTop: '6px' } }, vistaNombre),
    campo(t('Para qué sirve'), entrada(td(d.descripcion), (x) => { d.descripcion = x; sucio() }, { placeholder: t('Se muestra en /ayuda'), max: 160 })),
    campo(t('Categoría'), categoria, t('Sirve para ordenar la lista de comandos y /ayuda.')), datalist))

  // tipo
  const zonaTipo = el('div')
  v.appendChild(tarjeta(t('2. ¿Qué pasa cuando alguien lo usa?'), null,
    segmentos([['respuesta', t('Respuesta')], ['efecto', t('Efecto')], ['interaccion', t('Interacción')]], d.tipo, (x) => {
      d.tipo = x
      if (x === 'interaccion' && !d.interaccion.frases.length) d.interaccion.frases.push(t('{autor} … a {objetivo}'))
      sucio()
      dibujarTipo()
    }),
    zonaTipo))

  function dibujarTipo() {
    zonaTipo.textContent = ''
    if (d.tipo === 'respuesta') {
      agregarHijos(zonaTipo, [
        el('p', { class: 'ayuda', style: { marginTop: '10px' } }, t('Si escribís varios mensajes, el bot elige uno al azar cada vez. Podés poner {autor} y lo cambia por el nombre de quien lo usó.')),
        campo(t('Mensajes'), listaTextos(d.respuesta.textos, { multilinea: true, placeholder: t('Lo que contesta el bot'), alCambiar: sucio, textoAgregar: t('Agregar otro mensaje'), largo: 2000 })),
        campo(t('Imagen o GIF (opcional)'), selectorMedio(d.respuesta.medio, (id) => { d.respuesta.medio = id; sucio() })),
      ])
    } else if (d.tipo === 'efecto') {
      const plantillas = S.config.plantillas
      const fija = el('div', { class: d.efecto.origen === 'fija' ? '' : 'oculto' },
        campo(t('Foto fija'), selectorMedio(d.efecto.fija, (id) => { d.efecto.fija = id; sucio() }, { titulo: t('Elegí la foto') })))
      agregarHijos(zonaTipo, [
        plantillas.length
          ? campo(t('Efecto que usa'), selector(plantillas.map((p) => [p.id, td(p.nombre)]), d.efecto.plantilla || plantillas[0].id, (x) => { d.efecto.plantilla = x; sucio() }), t('Los efectos se arman en la sección Efectos.'))
          : el('p', { class: 'ayuda' }, t('Todavía no hay efectos. Creá uno en la sección Efectos.')),
        el('button', { type: 'button', class: 'boton chico', style: { marginTop: '8px' }, onclick: () => d.efecto.plantilla && ir('efecto', { id: d.efecto.plantilla }) }, t('Abrir el editor de este efecto')),
        campo(t('Qué foto usa'), selector([
          ['auto', t('La imagen que manden; si no, la foto de perfil')],
          ['perfil', t('La foto de perfil (de quien mencionen)')],
          ['imagen', t('Solo la imagen que manden')],
          ['fija', t('Siempre la misma foto')],
        ], d.efecto.origen, (x) => { d.efecto.origen = x; fija.classList.toggle('oculto', x !== 'fija'); sucio() }),
        t('Con la foto de perfil: la de la persona mencionada, la de quien respondan, o la del que lo usa.')),
        fija,
        campo(t('Lo manda como'), segmentos([['imagen', t('Foto')], ['sticker', t('Sticker')]], d.efecto.salida, (x) => { d.efecto.salida = x; sucio() })),
        campo(t('Texto debajo de la foto (opcional)'), entrada(d.efecto.texto, (x) => { d.efecto.texto = x; sucio() }, { max: 300 })),
      ])
    } else {
      // «abrazo · hug»; en inglés, si la etiqueta es la misma palabra, solo «hug»
      const etiquetaGif = (k) => {
        const e = ETIQUETAS_GIF[k] ? t(ETIQUETAS_GIF[k]) : ''
        return e && e.toLowerCase() !== k ? e + ' · ' + k : k
      }
      const cats = [['', t('Ninguna')]].concat(S.catalogo.categoriasGif.map((k) => [k, etiquetaGif(k)]))
      agregarHijos(zonaTipo, [
        el('p', { class: 'ayuda', style: { marginTop: '10px' } }, t('Se usa así: /{0} @alguien. En las frases, {autor} es quien lo usa y {objetivo} es la persona mencionada.', d.nombre || t('nombre'))),
        campo(t('Frases'), listaTextos(d.interaccion.frases, { placeholder: t('{autor} abrazó a {objetivo}'), alCambiar: sucio, textoAgregar: t('Agregar otra frase'), largo: 300 }), t('Elige una al azar.')),
        campo(t('Frases si no menciona a nadie (opcional)'), listaTextos(d.interaccion.frasesSolo, { placeholder: t('{autor} se abrazó solo'), alCambiar: sucio, textoAgregar: t('Agregar frase'), largo: 300 }), t('Si no hay ninguna, el bot le pide que mencione a alguien.')),
        campo(t('Qué GIF busca en internet'), entrada(d.interaccion.busqueda, (x) => { d.interaccion.busqueda = x; sucio() }, { placeholder: t('ej: anime hug gif'), max: 80 }), t('Mejor en inglés: hay muchos más GIF.')),
        campo(t('GIF de reserva'), selector(cats, d.interaccion.categoria, (x) => { d.interaccion.categoria = x; sucio() }), t('Si hay una elegida, primero busca acá (es más rápido); si falla, busca en internet; y si tampoco, manda solo la frase.')),
      ])
    }
  }
  dibujarTipo()

  v.appendChild(tarjeta(t('3. Permisos y grupos'), null,
    campo(t('Permiso'), selector(OPCIONES_NIVEL(), d.nivel, (x) => { d.nivel = x; sucio() })),
    campo(t('En qué grupos'), selectorAcceso(d.grupos, 'grupos', sucio)),
    campo(t('Qué personas'), selectorAcceso(d.usuarios, 'usuarios', sucio))))

  v.appendChild(tarjeta(t('4. Otras formas de escribirlo'), null,
    campo(t('Alias'), listaTextos(d.alias, { placeholder: t('otro nombre'), alCambiar: sucio, textoAgregar: t('Agregar alias'), max: 10, largo: 24 }), t('Otros nombres para el mismo comando, sin la barra.')),
    campo(t('Palabras clave'), listaTextos(d.palabras, { placeholder: t('una palabra o frase'), alCambiar: sucio, textoAgregar: t('Agregar palabra'), max: 20, largo: 40 }), t('Si alguien escribe una de estas palabras (sin la barra), el comando se activa solo. Dejalo vacío si no querés.'))))

  const guardarBoton = el('button', { type: 'button', class: 'boton principal' }, t('Guardar'))
  guardarBoton.addEventListener('click', async () => {
    const n = limpiarNombreComando(d.nombre)
    if (!n) {
      await alerta(t('Falta un nombre que sirva'), t('Usá letras, números o guiones, sin espacios. Hasta 24.'))
      nombre.focus()
      return
    }
    const ocupados = nombresOcupados(d.id)
    if (ocupados.has(n)) {
      await alerta(t('Ese nombre ya existe'), t('/{0} ya lo usa {1}. Elegí otro.', n, ocupados.get(n)))
      return
    }
    d.nombre = n
    d.alias = [...new Set(limpiarTextos(d.alias).map(limpiarNombreComando).filter(Boolean))].filter((a) => a !== n)
    const choca = d.alias.find((a) => ocupados.has(a))
    if (choca) {
      await alerta(t('Un alias ya existe'), t('/{0} ya lo usa {1}.', choca, ocupados.get(choca)))
      return
    }
    d.palabras = limpiarTextos(d.palabras)
    d.respuesta.textos = limpiarTextos(d.respuesta.textos)
    d.interaccion.frases = limpiarTextos(d.interaccion.frases)
    d.interaccion.frasesSolo = limpiarTextos(d.interaccion.frasesSolo)
    if (d.tipo === 'respuesta' && !d.respuesta.textos.length && !d.respuesta.medio) {
      await alerta(t('Falta qué contestar'), t('Escribí un mensaje o elegí una imagen.'))
      if (!d.respuesta.textos.length) d.respuesta.textos.push('')
      return
    }
    if (d.tipo === 'efecto' && !d.efecto.plantilla) {
      await alerta(t('Falta el efecto'), t('Primero creá un efecto en la sección Efectos.'))
      return
    }
    if (d.tipo === 'interaccion' && !d.interaccion.frases.length) {
      await alerta(t('Falta una frase'), t('Escribí al menos una, por ejemplo: {autor} abrazó a {objetivo}'))
      d.interaccion.frases.push('')
      return
    }
    const c = clonar(S.config)
    sumarNombresNuevos(c)
    const i = c.personalizados.findIndex((p) => p.id === d.id)
    if (i >= 0) c.personalizados[i] = d
    else c.personalizados.push(d)
    if (await guardar(c, t('Comando /{0} guardado', n))) {
      S.sucio = false
      volver()
    }
  })
  guardarBoton.textContent = existente ? t('Guardar') : t('Crear comando')
  v.appendChild(el('div', { class: 'barra-abajo' }, el('div', { class: 'barra-abajo-caja' }, guardarBoton)))
  actualizarPrevia()

  if (existente) {
    const borrar = el('button', { type: 'button', class: 'boton peligro' }, icono('basura'), t('Borrar comando'))
    borrar.addEventListener('click', async () => {
      if (!(await confirmar(t('¿Borrar /{0}?', existente.nombre), t('No se puede deshacer.'), t('Borrar'), true))) return
      const c = clonar(S.config)
      c.personalizados = c.personalizados.filter((p) => p.id !== existente.id)
      if (await guardar(c, t('Comando borrado'))) {
        S.sucio = false
        volver()
      }
    })
    v.appendChild(borrar)
  }
}

/** Vista previa de un comando propio: la burbuja de quien lo escribe y la respuesta de la boticaria. */
function vistaPrevia() {
  const comando = el('div', { class: 'burbuja propia' })
  const tipo = el('span', { class: 'previa-tipo' })
  const mensaje = el('p', { class: 'previa-mensaje' })
  const caja = el('section', { class: 'tarjeta previa' },
    el('div', { class: 'previa-titulo' }, el('span', null, t('Vista previa')), el('small', null, t('Así se ve en el chat'))),
    el('div', { class: 'previa-chat' }, comando,
      el('div', { class: 'burbuja bot' }, el('div', { class: 'previa-arriba' }, el('b', null, 'la boticaria'), tipo), mensaje)))
  const poner = (d) => {
    const nombre = limpiarNombreComando(d.nombre || '') || t('nombre')
    const reemplazar = (x) => String(x || '').replace(/\{autor\}/g, '@' + t('vos')).replace(/\{objetivo\}/g, '@' + t('alguien'))
    let texto = ''
    if (d.tipo === 'respuesta') {
      texto = reemplazar((d.respuesta.textos || []).find((x) => x && x.trim()) || '') || (d.respuesta.medio ? t('(manda la imagen elegida)') : '…')
      tipo.textContent = '[' + t('Respuesta') + ']'
      comando.textContent = '/' + nombre
    } else if (d.tipo === 'efecto') {
      texto = d.efecto.salida === 'sticker' ? t('(manda la foto con el efecto, como sticker)') : t('(manda la foto con el efecto)')
      if (d.efecto.texto) texto += '\n' + d.efecto.texto
      tipo.textContent = '[' + t('Efecto') + ']'
      comando.textContent = '/' + nombre
    } else {
      texto = reemplazar((d.interaccion.frases || []).find((x) => x && x.trim()) || '') || '…'
      tipo.textContent = '[' + t('Interacción') + ']'
      comando.textContent = '/' + nombre + ' @' + t('alguien')
    }
    mensaje.textContent = texto
  }
  return { caja, poner }
}

function dibujarComandoBot(v, params) {
  const info = S.catalogo.comandos[params.id]
  if (!info) {
    v.appendChild(tarjeta(t('Ese comando no existe')))
    return
  }
  const d = clonar(S.config.comandos[params.id])
  const sucio = () => { S.sucio = true }
  v.appendChild(tarjeta(null, null,
    el('div', null, info.nombres.map((n) => el('code', { class: 'cmd', style: { marginRight: '6px', display: 'inline-block', marginBottom: '4px' } }, '/' + n))),
    el('p', { class: 'ayuda' }, td(info.descripcion) + (info.argumento ? ' ' + t('Se usa: /{0} {1}', info.nombres[0], td(info.argumento)) : '')),
    info.modulo ? el('p', { class: 'ayuda' }, S.config.modulos[info.modulo] === false ? t('Es parte del módulo «{0}», que ahora está apagado.', nombreModulo(info.modulo)) : t('Es parte del módulo «{0}».', nombreModulo(info.modulo))) : null,
    info.fijo
      ? el('p', { class: 'ayuda' }, t('Este comando no se puede apagar: sin él no habría forma de manejar el bot desde WhatsApp.'))
      : el('div', { class: 'fila' }, el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, t('Activo'))), interruptor(d.activo, (si) => { d.activo = si; sucio() }, t('Activo')))))

  if (!info.sinAlias) {
    v.appendChild(tarjeta(t('Otros nombres'), t('Sumale nombres propios. Los de arriba siguen andando igual.'),
      listaTextos(d.alias, { placeholder: t('otro nombre'), alCambiar: sucio, textoAgregar: t('Agregar alias'), max: 10, largo: 24 })))
  }
  v.appendChild(tarjeta(t('Quién lo puede usar'), null,
    params.id === 'bot'
      ? el('p', { class: 'ayuda' }, t('Solo el dueño y los administradores. Qué puede hacer cada administrador se elige en Personas.'))
      : campo(t('Permiso'), selector(OPCIONES_NIVEL(), d.nivel, (x) => { d.nivel = x; sucio() })),
    campo(t('En qué grupos'), selectorAcceso(d.grupos, 'grupos', sucio)),
    campo(t('Qué personas'), selectorAcceso(d.usuarios, 'usuarios', sucio))))

  const g = el('button', { type: 'button', class: 'boton principal' }, t('Guardar'))
  g.addEventListener('click', async () => {
    const ocupados = nombresOcupados(null)
    for (const n of info.nombres) ocupados.delete(n)
    for (const a of S.config.comandos[params.id].alias) ocupados.delete(a)
    d.alias = [...new Set(limpiarTextos(d.alias).map((a) => limpiarNombreComando(a)).filter(Boolean))].filter((a) => !info.nombres.includes(a))
    const choca = d.alias.find((a) => ocupados.has(a))
    if (choca) {
      await alerta(t('Ese alias ya existe'), t('/{0} ya lo usa {1}.', choca, ocupados.get(choca)))
      return
    }
    const c = clonar(S.config)
    sumarNombresNuevos(c)
    c.comandos[params.id] = d
    if (await guardar(c, t('Guardado'))) {
      S.sucio = false
      volver()
    }
  })
  v.appendChild(g)
}

// ----- respuestas automáticas -----

function dibujarRespuestas(v) {
  const c = S.config
  v.appendChild(tarjeta(null, t('El bot contesta solo cuando alguien escribe ciertas palabras, o cuando escribe una persona en especial. No hace falta la barra.')))
  if (c.modulos.respuestas === false) v.appendChild(tarjeta(null, t('El módulo «Respuestas automáticas» está apagado. Prendelo en Módulos para que funcionen.')))
  if (!c.respuestas.length) v.appendChild(el('p', { class: 'vacio' }, t('Todavía no hay respuestas. Tocá «Crear respuesta».')))
  else {
    v.appendChild(tarjeta(null, null, c.respuestas.map((r) => fila({
      nombre: r.nombre,
      desc: r.disparador.tipo === 'persona'
        ? t('Cuando escribe {0}', r.disparador.personas.map((p) => nombreDe(p) || verNumero(p)).join(', '))
        : t(({ contiene: 'Cuando alguien escribe {0}', exacto: 'Cuando el mensaje es justo {0}', empieza: 'Cuando empieza con {0}' })[r.disparador.tipo], r.disparador.palabras.map((p) => t('«{0}»', p)).join(', ')) + (r.disparador.variantes ? ' ' + t('(y variaciones)') : ''),
      alTocar: () => ir('respuesta', { id: r.id }),
      control: interruptor(r.activo, (si) => cambiarYGuardar((x) => { const q = x.respuestas.find((y) => y.id === r.id); if (q) q.activo = si }), t('Activar {0}', r.nombre)),
    }))))
  }
  const crear = el('button', { type: 'button', class: 'flotante' }, icono('mas'), t('Crear respuesta'))
  crear.addEventListener('click', () => ir('respuesta', {
    nuevo: { id: nuevoId('r'), nombre: '', activo: true, disparador: { tipo: 'contiene', palabras: [''], personas: [] }, donde: 'todos', grupos: { modo: 'todos', lista: [] }, textos: [''], medio: '', espera: 30, probabilidad: 100, citar: true },
  }))
  v.appendChild(crear)
}

function dibujarRespuesta(v, params) {
  const existente = params.id ? S.config.respuestas.find((r) => r.id === params.id) : null
  if (params.id && !existente) {
    v.appendChild(tarjeta(t('Esa respuesta ya no existe')))
    return
  }
  const d = clonar(existente || params.nuevo)
  if (!d.textos.length) d.textos.push('')
  if (!d.disparador.palabras.length) d.disparador.palabras.push('')
  if (!Array.isArray(d.medios)) d.medios = d.medio ? [d.medio] : [] // las viejas tienen una sola
  const sucio = () => { S.sucio = true }

  v.appendChild(tarjeta(null, null,
    el('div', { class: 'fila sin-borde' }, el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, t('Activa'))), interruptor(d.activo, (si) => { d.activo = si; sucio() }, t('Activa'))),
    campo(t('Nombre'), entrada(d.nombre, (x) => { d.nombre = x; sucio() }, { placeholder: t('ej: Saludo de la mañana'), max: 40 }), t('Solo para reconocerla en esta lista.'))))

  const zona = el('div')
  const dibujarDisparador = () => {
    zona.textContent = ''
    if (d.disparador.tipo === 'persona') {
      zona.appendChild(campo(t('Personas'), selectorPersonas(d.disparador.personas, { alCambiar: sucio }), t('Cuando cualquiera de estas personas escriba, el bot contesta.')))
    } else {
      const ayuda = { contiene: 'Si el mensaje tiene alguna de estas palabras.', exacto: 'Si el mensaje es exactamente una de estas.', empieza: 'Si el mensaje empieza con alguna de estas.' }[d.disparador.tipo]
      zona.appendChild(campo(t('Palabras'), listaTextos(d.disparador.palabras, { placeholder: t('ej: buen día'), alCambiar: sucio, textoAgregar: t('Agregar palabra'), max: 30, largo: 60 }), t(ayuda) + ' ' + t('No importan las mayúsculas.')))
    }
    // variaciones: vale también para las palabras del modo «Persona»
    zona.appendChild(el('div', { class: 'fila' },
      el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, t('También variaciones')),
        el('div', { class: 'desc' }, t('Cada palabra vale conjugada o en plural: «caminar» también responde a caminando, caminamos, caminaré, camine… Para palabras que significan lo mismo (trabajar y laburar), agregá las dos arriba.'))),
      interruptor(!!d.disparador.variantes, (si) => { d.disparador.variantes = si; sucio() }, t('También variaciones'))))
  }
  v.appendChild(tarjeta(t('Cuándo contesta'), null,
    segmentos([['contiene', t('Tiene')], ['exacto', t('Es justo')], ['empieza', t('Empieza')], ['persona', t('Persona')]], d.disparador.tipo, (t) => { d.disparador.tipo = t; sucio(); dibujarDisparador() }),
    zona,
    campo(t('Dónde'), selector([['todos', t('En grupos y privados')], ['grupos', t('Solo en grupos')], ['privados', t('Solo en privados')]], d.donde, (x) => { d.donde = x; sucio() })),
    campo(t('En qué grupos'), selectorAcceso(d.grupos, 'grupos', sucio))))
  dibujarDisparador()

  v.appendChild(tarjeta(t('Qué contesta'), t('Si escribís varios mensajes, elige uno al azar. {autor} se cambia por el nombre de quien escribió.'),
    listaTextos(d.textos, { multilinea: true, placeholder: t('Lo que contesta el bot'), alCambiar: sucio, textoAgregar: t('Agregar otro mensaje'), largo: 2000 }),
    campo(t('Imágenes o GIF (opcional)'), selectorVariosMedios(d.medios, () => { d.medio = d.medios[0] || ''; sucio() }), t('Si ponés varias, el bot elige una al azar cada vez.')),
    el('div', { class: 'fila' }, el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, t('Responder citando')), el('div', { class: 'desc' }, t('Contesta «respondiendo» al mensaje.'))), interruptor(d.citar, (si) => { d.citar = si; sucio() }, t('Responder citando')))))

  const verEspera = (s) => (s === 0 ? t('Sin espera') : s < 60 ? s + ' s' : s < 3600 ? Math.round(s / 60) + ' min' : Math.round(s / 3600) + ' h')
  const pasos = [0, 5, 10, 30, 60, 120, 300, 600, 1800, 3600, 7200, 21600, 43200, 86400]
  const indice = pasos.reduce((m, p, i) => (Math.abs(p - d.espera) < Math.abs(pasos[m] - d.espera) ? i : m), 0)
  v.appendChild(tarjeta(t('Para que no moleste'), null,
    deslizador(t('Espera entre respuestas'), { min: 0, max: pasos.length - 1, valor: indice, formato: (i) => verEspera(pasos[i]), alCambiar: (i) => { d.espera = pasos[i]; sucio() } }),
    el('small', { class: 'ayuda', style: { display: 'block' } }, t('Después de contestar en un chat, espera este tiempo antes de volver a contestar ahí.')),
    deslizador(t('Probabilidad'), { min: 1, max: 100, valor: d.probabilidad, formato: (x) => x + ' %', alCambiar: (x) => { d.probabilidad = x; sucio() } }),
    el('small', { class: 'ayuda', style: { display: 'block' } }, t('Con 100 % contesta siempre; con 50 %, una de cada dos veces más o menos.'))))

  const g = el('button', { type: 'button', class: 'boton principal' }, t('Guardar'))
  g.addEventListener('click', async () => {
    d.nombre = d.nombre.trim() || t('Respuesta')
    d.disparador.palabras = limpiarTextos(d.disparador.palabras)
    d.textos = limpiarTextos(d.textos)
    if (d.disparador.tipo === 'persona' ? !d.disparador.personas.length : !d.disparador.palabras.length) {
      await alerta(t('Falta cuándo contesta'), d.disparador.tipo === 'persona' ? t('Elegí al menos una persona.') : t('Escribí al menos una palabra.'))
      if (!d.disparador.palabras.length) d.disparador.palabras.push('')
      return
    }
    d.medios = d.medios.filter(Boolean)
    d.medio = d.medios[0] || ''
    if (!d.textos.length && !d.medio) {
      await alerta(t('Falta qué contesta'), t('Escribí un mensaje o elegí una imagen.'))
      d.textos.push('')
      return
    }
    const c = clonar(S.config)
    sumarNombresNuevos(c)
    const i = c.respuestas.findIndex((r) => r.id === d.id)
    if (i >= 0) c.respuestas[i] = d
    else c.respuestas.push(d)
    if (await guardar(c, t('Respuesta guardada'))) {
      S.sucio = false
      volver()
    }
  })
  v.appendChild(g)
  if (existente) {
    const b = el('button', { type: 'button', class: 'boton peligro' }, icono('basura'), t('Borrar respuesta'))
    b.addEventListener('click', async () => {
      if (!(await confirmar(t('¿Borrar «{0}»?', existente.nombre), t('No se puede deshacer.'), t('Borrar'), true))) return
      const c = clonar(S.config)
      c.respuestas = c.respuestas.filter((r) => r.id !== existente.id)
      if (await guardar(c, t('Respuesta borrada'))) {
        S.sucio = false
        volver()
      }
    })
    v.appendChild(b)
  }
}

// ----- interacciones -----

function dibujarInteracciones(v) {
  const c = S.config
  v.appendChild(tarjeta(t('Cómo funcionan'), null,
    el('p', { class: 'ayuda' }, t('Alguien escribe por ejemplo /abrazar @Juan y el bot manda un GIF con una frase como «Julián abrazó a @Juan».')),
    el('p', { class: 'ayuda' }, t('En las frases, {autor} es quien usa el comando y {objetivo} la persona mencionada. Tocá una para cambiar su nombre, sus frases o qué GIF busca.'))))
  if (c.modulos.interacciones === false) v.appendChild(tarjeta(null, t('El módulo «Interacciones con GIF» está apagado. Prendelo en Módulos para que funcionen.')))
  const lista = c.personalizados.filter((p) => p.tipo === 'interaccion')
  if (!lista.length) v.appendChild(el('p', { class: 'vacio' }, t('No hay interacciones. Tocá «Crear interacción».')))
  else {
    v.appendChild(tarjeta(null, null, lista.map((p) => fila({
      nombre: el('code', { class: 'cmd' }, '/' + p.nombre),
      desc: p.interaccion.frases[0] || td(p.descripcion),
      alTocar: () => ir('comando', { id: p.id }),
      control: interruptor(p.activo, (si) => cambiarYGuardar((x) => { const q = x.personalizados.find((y) => y.id === p.id); if (q) q.activo = si }), t('Activar /{0}', p.nombre)),
    }))))
  }
  const crear = el('button', { type: 'button', class: 'flotante' }, icono('mas'), t('Crear interacción'))
  crear.addEventListener('click', () => ir('comando', { nuevo: nuevoPersonalizado('interaccion') }))
  v.appendChild(crear)
}

// ----- personas -----

function dibujarPersonas(v) {
  const u = S.config.usuarios
  const guardarListas = (mensaje) => {
    const c = clonar(S.config)
    sumarNombresNuevos(c)
    return guardar(c, mensaje)
  }
  // El arreglo de S.config se cambia en el lugar y se guarda entero; si falla, se recarga.
  const alCambiarLista = (mensaje) => async () => {
    const ok = await guardarListas(mensaje)
    if (!ok) {
      try { await cargarConfig() } catch (e) { /* queda lo de antes */ }
      refrescar()
    }
    return ok
  }

  v.appendChild(tarjeta(t('Dueño'), t('El dueño puede todo: pausar el bot, nombrar administradores y usar los comandos aunque estén bloqueados.'),
    fila({ nombre: S.estado && S.estado.numero ? '+' + S.estado.numero : t('La cuenta del bot'), desc: t('La cuenta de WhatsApp vinculada. Siempre es dueña.') }),
    el('div', { class: 'titulo-seccion', style: { margin: '8px 0 0' } }, t('Otros dueños')),
    selectorPersonas(u.duenos, { alCambiar: alCambiarLista(t('Dueños guardados')), confirmarQuitar: true, textoAgregar: t('Agregar dueño'), tituloElegir: t('Agregar un dueño') })))

  const adminCaja = el('div')
  const dibujarAdmins = () => {
    adminCaja.textContent = ''
    if (!S.config.usuarios.admins.length) adminCaja.appendChild(el('p', { class: 'ayuda' }, t('No hay administradores.')))
    for (const a of S.config.usuarios.admins) {
      const caja = el('div', { class: 'fila', style: { flexDirection: 'column', alignItems: 'stretch' } })
      const quitar = el('button', { type: 'button', class: 'icono-boton', 'aria-label': t('Quitar administrador') }, icono('basura'))
      quitar.addEventListener('click', async () => {
        if (!(await confirmar(t('¿Quitar a {0}?', a.nombre || verNumero(a.numero)), t('Deja de ser administrador.'), t('Quitar'), true))) return
        if (await cambiarYGuardar((c) => { c.usuarios.admins = c.usuarios.admins.filter((x) => x.numero !== a.numero) }, t('Administrador quitado'))) dibujarAdmins()
      })
      caja.appendChild(el('div', { style: { display: 'flex', alignItems: 'center', gap: '8px' } },
        el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, a.nombre || nombreDe(a.numero) || verNumero(a.numero)), el('div', { class: 'desc' }, verNumero(a.numero))), quitar))
      for (const [permiso, texto] of Object.entries(S.catalogo.permisos)) {
        caja.appendChild(casilla(td(texto), a.permisos.includes(permiso), async (si) => {
          const ok = await cambiarYGuardar((c) => {
            const x = c.usuarios.admins.find((y) => y.numero === a.numero)
            if (!x) return
            x.permisos = x.permisos.filter((p) => p !== permiso)
            if (si) x.permisos.push(permiso)
          }, null)
          if (!ok) dibujarAdmins()
        }))
      }
      adminCaja.appendChild(caja)
    }
  }
  dibujarAdmins()
  const agregarAdmin = el('button', { type: 'button', class: 'boton chico', style: { marginTop: '10px' } }, icono('mas'), t('Agregar administrador'))
  agregarAdmin.addEventListener('click', async () => {
    const p = await elegirPersona(t('Nuevo administrador'), t('Los administradores usan /bot desde WhatsApp para lo que les permitas.'))
    if (!p) return
    if (S.config.usuarios.admins.some((x) => mismoNumero(x.numero, p.numero) || x.numero === p.numero)) return aviso(t('Ya es administrador.'))
    if (await cambiarYGuardar((c) => {
      c.usuarios.admins.push({ numero: p.numero, nombre: p.nombre || nombreDe(p.numero) || '', permisos: ['comandos', 'grupos'] })
      if (p.nombre) c.usuarios.conocidos[p.numero] = p.nombre
    }, t('Administrador agregado'))) refrescar()
  })
  v.appendChild(tarjeta(t('Administradores'), t('Marcá qué puede hacer cada uno. Desde WhatsApp escriben /bot para ver las opciones.'), adminCaja, agregarAdmin))

  v.appendChild(tarjeta(t('Lista blanca'), t('Si la activás, el bot solo le contesta a estas personas (y a los dueños).'),
    el('div', { class: 'fila sin-borde' }, el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, t('Solo contestar a la lista blanca'))),
      interruptor(u.listaBlanca.activa, async (si) => {
        if (si && !u.listaBlanca.numeros.length && !(await confirmar(t('La lista está vacía'), t('Si la activás así, el bot solo te contesta a vos. ¿Activarla igual?'), t('Activar')))) return false
        return cambiarYGuardar((c) => { c.usuarios.listaBlanca.activa = si }, si ? t('Lista blanca activada') : t('Lista blanca apagada'))
      }, t('Solo contestar a la lista blanca'))),
    selectorPersonas(u.listaBlanca.numeros, { alCambiar: alCambiarLista(t('Lista blanca guardada')), confirmarQuitar: true })))

  v.appendChild(tarjeta(t('Bloqueados'), t('El bot no les contesta nada a estas personas.'),
    selectorPersonas(u.listaNegra, { alCambiar: alCambiarLista(t('Bloqueos guardados')), confirmarQuitar: true, textoAgregar: t('Bloquear a alguien'), tituloElegir: t('Bloquear a alguien') })))

  // personas que usaron el bot
  const recientes = el('div', null, el('div', { class: 'cargando' }, el('div', { class: 'ruedita' }), t('Buscando…')))
  v.appendChild(tarjeta(t('Personas que usaron el bot'), t('Tocá a alguien para hacerlo administrador o bloquearlo.'), recientes))
  cargarConocidos(true).then((k) => {
    recientes.textContent = ''
    if (!k.usuarios.length) {
      recientes.appendChild(el('p', { class: 'ayuda' }, t('Todavía nadie usó el bot.')))
      return
    }
    for (const p of k.usuarios.slice(0, 100)) {
      const n = p.numero || p.jid
      const bloqueado = S.config.usuarios.listaNegra.some((x) => x === n || mismoNumero(x, n))
      const esAdmin = S.config.usuarios.admins.some((x) => x.numero === n || mismoNumero(x.numero, n))
      recientes.appendChild(fila({
        nombre: el('span', null, p.nombre || verNumero(n), esAdmin ? el('span', { class: 'etiqueta verde' }, t('Admin')) : null, bloqueado ? el('span', { class: 'etiqueta roja' }, t('Bloqueado')) : null),
        desc: verNumero(n) + (p.usos ? ' · ' + (p.usos === 1 ? t('usó el bot {0} vez', p.usos) : t('usó el bot {0} veces', p.usos)) : ''),
        alTocar: async () => {
          const accion = await dialogo({
            titulo: p.nombre || verNumero(n),
            texto: verNumero(n),
            botones: [
              { texto: esAdmin ? t('Ya es admin') : t('Hacer admin'), valor: esAdmin ? null : 'admin', clase: esAdmin ? '' : 'principal' },
              { texto: bloqueado ? t('Desbloquear') : t('Bloquear'), valor: bloqueado ? 'desbloquear' : 'bloquear', clase: bloqueado ? '' : 'peligro' },
            ],
          })
          if (!accion) return
          if (accion === 'bloquear' && !(await confirmar(t('¿Bloquear a {0}?', p.nombre || verNumero(n)), t('El bot no le va a contestar nada.'), t('Bloquear'), true))) return
          const ok = await cambiarYGuardar((c) => {
            if (p.nombre) c.usuarios.conocidos[n] = p.nombre
            if (accion === 'admin') c.usuarios.admins.push({ numero: n, nombre: p.nombre || '', permisos: ['comandos', 'grupos'] })
            if (accion === 'bloquear') c.usuarios.listaNegra.push(n)
            if (accion === 'desbloquear') c.usuarios.listaNegra = c.usuarios.listaNegra.filter((x) => !(x === n || mismoNumero(x, n)))
          }, accion === 'admin' ? t('Ahora es administrador') : accion === 'bloquear' ? t('Bloqueado') : t('Desbloqueado'))
          if (ok) refrescar()
        },
      }))
    }
  })
}

// ----- grupos -----

const grupoPorDefecto = (nombre) => ({ nombre: nombre || '', activo: true, permitido: false, bloqueado: false, soloAdmins: false, comandosBloqueados: [] })

function dibujarGrupos(v) {
  const g = S.config.general
  v.appendChild(tarjeta(t('Dónde contesta'), null,
    fila({ nombre: t('Contestar en grupos'), control: interruptor(g.grupos, (si) => cambiarYGuardar((c) => { c.general.grupos = si }), t('Contestar en grupos')), clase: 'sin-borde' }),
    fila({ nombre: t('Contestar en privados'), desc: t('Chats de a dos con el bot.'), control: interruptor(g.privados, (si) => cambiarYGuardar((c) => { c.general.privados = si }), t('Contestar en privados')) }),
    fila({ nombre: t('Solo grupos permitidos'), desc: t('Contesta únicamente en los grupos que marques como «Permitido».'), control: interruptor(g.modoGrupos === 'permitidos', async (si) => { const ok = await cambiarYGuardar((c) => { c.general.modoGrupos = si ? 'permitidos' : 'todos' }); if (ok) refrescar(); return ok }, t('Solo grupos permitidos')) })))

  const lista = el('div', null, el('div', { class: 'cargando' }, el('div', { class: 'ruedita' }), t('Buscando tus grupos…')))
  v.appendChild(el('div', { class: 'titulo-seccion' }, t('Tus grupos')))
  v.appendChild(lista)

  const dibujarLista = (aviso503) => {
    lista.textContent = ''
    const grupos = gruposConocidos()
    if (aviso503) lista.appendChild(tarjeta(null, t('No pude traer la lista de grupos de WhatsApp (el bot tiene que estar conectado). Muestro los que ya conozco.')))
    if (!grupos.length) {
      lista.appendChild(el('p', { class: 'vacio' }, t('Todavía no conozco ningún grupo.')))
      return
    }
    const permitidos = S.config.general.modoGrupos === 'permitidos'
    lista.appendChild(tarjeta(null, null, grupos.map((x) => {
      const ajuste = S.config.grupos[x.jid] || grupoPorDefecto(x.nombre)
      const etiquetas = []
      if (ajuste.bloqueado) etiquetas.push(el('span', { class: 'etiqueta roja' }, t('Bloqueado')))
      if (permitidos) etiquetas.push(ajuste.permitido ? el('span', { class: 'etiqueta verde' }, t('Permitido')) : el('span', { class: 'etiqueta' }, t('No permitido')))
      if (ajuste.soloAdmins) etiquetas.push(el('span', { class: 'etiqueta' }, t('Solo admins')))
      if (ajuste.comandosBloqueados.length) etiquetas.push(el('span', { class: 'etiqueta ambar' }, t('{0} bloqueados', ajuste.comandosBloqueados.length)))
      return fila({
        nombre: el('span', null, x.nombre || t('Grupo sin nombre'), etiquetas),
        desc: x.participantes ? t('{0} personas', x.participantes) : null,
        alTocar: () => ir('grupo', { jid: x.jid }),
        control: interruptor(ajuste.activo, (si) => cambiarYGuardar((c) => {
          if (!c.grupos[x.jid]) c.grupos[x.jid] = grupoPorDefecto(x.nombre)
          c.grupos[x.jid].activo = si
          if (x.nombre) c.grupos[x.jid].nombre = x.nombre
        }, si ? t('Prendido en el grupo') : t('Apagado en el grupo')), x.nombre ? t('Activar en {0}', x.nombre) : t('Activar en el grupo')),
      })
    })))
  }
  Promise.all([cargarGruposWA(), cargarConocidos()]).then(([r]) => dibujarLista(r.estado !== 200))
}

function dibujarGrupo(v, params) {
  const jid = params.jid
  const nombreReal = nombreGrupo(jid)
  const nombre = nombreReal || t('Grupo sin nombre')
  const d = clonar(S.config.grupos[jid] || grupoPorDefecto(nombreReal))
  if (!d.nombre && nombreReal) d.nombre = nombreReal
  const sucio = () => { S.sucio = true }
  const opcion = (titulo, desc, clave) => fila({ nombre: titulo, desc, control: interruptor(d[clave], (si) => { d[clave] = si; sucio() }, titulo) })
  v.appendChild(tarjeta(nombre, null,
    opcion(t('Bot prendido en este grupo'), t('Si lo apagás, solo contesta /bot a los administradores.'), 'activo'),
    opcion(t('Bloqueado'), t('No contesta nada en este grupo, ni siquiera a los administradores.'), 'bloqueado'),
    opcion(t('Permitido'), S.config.general.modoGrupos === 'permitidos' ? t('Está activado «Solo grupos permitidos»: marcalo para que conteste acá.') : t('Solo importa si activás «Solo grupos permitidos».'), 'permitido'),
    opcion(t('Solo administradores'), t('En este grupo, solo los dueños y administradores pueden usar el bot.'), 'soloAdmins')))

  const comandos = Object.entries(S.catalogo.comandos).filter(([, i]) => !i.fijo).map(([id, i]) => [id, '/' + i.nombres[0], td(i.descripcion)])
    .concat(S.config.personalizados.map((p) => [p.id, '/' + p.nombre, td(p.descripcion)]))
  v.appendChild(tarjeta(t('Comandos bloqueados en este grupo'), t('Marcá los que no querés que se usen acá.'),
    comandos.map(([id, n, desc]) => casilla(n, d.comandosBloqueados.includes(id), (si) => {
      d.comandosBloqueados = d.comandosBloqueados.filter((x) => x !== id)
      if (si) d.comandosBloqueados.push(id)
      sucio()
    }, desc))))

  const g = el('button', { type: 'button', class: 'boton principal' }, t('Guardar'))
  g.addEventListener('click', async () => {
    if (d.bloqueado && !(S.config.grupos[jid] || {}).bloqueado && !(await confirmar(t('¿Bloquear este grupo?'), t('El bot no va a contestar nada acá.'), t('Bloquear'), true))) return
    const c = clonar(S.config)
    c.grupos[jid] = d
    if (await guardar(c, t('Grupo guardado'))) {
      S.sucio = false
      volver()
    }
  })
  v.appendChild(g)
}

// ----- módulos -----

function dibujarModulos(v) {
  const lista = el('div')
  v.appendChild(tarjeta(null, t('Cada parte del bot se puede apagar sola, sin afectar a las demás. El punto rojo avisa si tuvo errores en la última hora.'), lista))
  const dibujar = (estado) => {
    lista.textContent = ''
    for (const [id, info] of Object.entries(S.catalogo.modulos)) {
      const activo = S.config.modulos[id] !== false
      const e = (estado && estado[id]) || {}
      const conErrores = activo && e.errores > 0
      const nombre = td(info.nombre)
      // el guardián manda el último error como { t, texto }; las versiones viejas, como texto
      const ultimo = e.ultimoError && typeof e.ultimoError === 'object' ? e.ultimoError.texto : e.ultimoError
      lista.appendChild(fila({
        antes: el('span', { class: 'punto ' + (conErrores ? 'rojo' : activo ? 'verde' : '') }),
        nombre: el('span', null, nombre, conErrores ? el('span', { class: 'etiqueta roja' }, e.errores === 1 ? t('{0} error', e.errores) : t('{0} errores', e.errores)) : !activo ? el('span', { class: 'etiqueta' }, t('Apagado'))
          // «Funcionando» solo con el estado real cargado y el bot conectado: nunca sin datos
          : estado && S.estado && S.estado.estado === 'conectado' ? el('span', { class: 'etiqueta verde' }, t('Funcionando')) : null),
        desc: td(info.descripcion) + (conErrores && ultimo ? ' ' + t('Último error: {0}', tx(ultimo)) : ''),
        control: interruptor(activo, async (si) => {
          const ok = await cambiarYGuardar((c) => { c.modulos[id] = si }, si ? t('{0}: prendido', nombre) : t('{0}: apagado', nombre))
          if (ok) dibujar(estado)
          return ok
        }, nombre),
      }))
    }
  }
  dibujar(null)
  api('GET', '/modulos-estado').then((r) => { if (r.estado === 200) dibujar(r.datos.modulos || {}) })
}

// ----- buscador -----

function dibujarBuscador(v) {
  const b = S.config.buscador
  const guardarCampo = (cambio, mensaje) => cambiarYGuardar((c) => cambio(c.buscador), mensaje || t('Guardado'))
  const tipos = () => Object.entries(S.catalogo.tiposBusqueda).map(([k, x]) => [k, td(x.nombre)])
  v.appendChild(tarjeta(t('Cómo busca'), t('El /bf junta muchos resultados y elige uno al azar, sin repetir los que ya mandó hace poco.'),
    deslizador(t('Resultados que junta'), { min: 10, max: 150, paso: 5, valor: b.resultados, formato: (x) => t('{0} imágenes', x), alSoltar: (x) => guardarCampo((y) => { y.resultados = x }) }),
    el('small', { class: 'ayuda', style: { display: 'block' } }, t('Más resultados: más variedad, pero tarda un poquito más.')),
    deslizador(t('Memoria para no repetir'), { min: 0, max: 5000, paso: 50, valor: b.memoria, formato: (x) => (x ? t('{0} imágenes', x) : t('Sin memoria')), alSoltar: (x) => guardarCampo((y) => { y.memoria = x }) }),
    el('small', { class: 'ayuda', style: { display: 'block' } }, t('Cuántas imágenes ya mandadas recuerda para no repetirlas.')),
    campo(t('Filtro de contenido'), selector(Object.entries(S.catalogo.filtros).map(([k, x]) => [k, td(x)]), b.filtro, (x) => guardarCampo((y) => { y.filtro = x })), t('Estricto saca todo lo de adultos (y a veces imágenes médicas). Sin filtro no saca nada.')),
    campo(t('Tipo de imagen si no se aclara'), selector(tipos(), b.tipoPorDefecto, (x) => guardarCampo((y) => { y.tipoPorDefecto = x })),
      t('También se puede elegir al buscar: {0}.', Object.entries(S.catalogo.tiposBusqueda).filter(([, x]) => x.palabras.length).map(([, x]) => '/bf ' + x.palabras[0]).join(', ')))))

  let tipo = b.tipoPorDefecto
  const texto = el('input', { type: 'search', placeholder: t('ej: gato naranja'), 'aria-label': t('Qué buscar') })
  const resultados = el('div')
  const probar = el('button', { type: 'button', class: 'boton principal' }, icono('buscador'), t('Buscar'))
  const hacer = async () => {
    const busqueda = texto.value.trim()
    if (!busqueda) { texto.focus(); return }
    probar.disabled = true
    resultados.textContent = ''
    resultados.appendChild(el('div', { class: 'cargando' }, el('div', { class: 'ruedita' }), t('Buscando…')))
    const r = await api('POST', '/probar-busqueda', { texto: busqueda, tipo })
    probar.disabled = false
    resultados.textContent = ''
    if (r.estado !== 200) {
      resultados.appendChild(el('p', { class: 'ayuda' }, r.estado === 503 ? t('Para probar el buscador, el bot tiene que estar conectado.') : mensajeDe(r)))
      return
    }
    const lista = r.datos.resultados || []
    resultados.appendChild(el('p', { class: 'ayuda' }, lista.length ? t('{0} resultados{1}. El bot elige uno al azar entre estos.', lista.length, r.datos.buscador ? ' (' + r.datos.buscador + ')' : '') : t('No encontró nada.')))
    resultados.appendChild(el('div', { class: 'resultados' }, lista.slice(0, 60).map((x) => {
      const img = el('img', { src: x.mini || x.url, alt: '', loading: 'lazy', referrerpolicy: 'no-referrer' })
      img.addEventListener('error', () => { if (x.mini && img.src !== x.url) img.src = x.url; else img.parentNode && img.parentNode.remove() }, { once: false })
      return el('a', { href: x.url, target: '_blank', rel: 'noopener' }, img)
    })))
  }
  probar.addEventListener('click', hacer)
  texto.addEventListener('keydown', (e) => { if (e.key === 'Enter') hacer() })
  v.appendChild(tarjeta(t('Probar una búsqueda'), t('Mirá qué encuentra antes de usarlo en WhatsApp.'),
    texto,
    el('div', { style: { marginTop: '8px' } }, selector(tipos(), tipo, (x) => { tipo = x })),
    probar, resultados))
}

// ----- actividad -----

const TIPOS_ACTIVIDAD = [
  ['', 'Todo', ''], ['comando', 'Comandos', 'verde'], ['error', 'Errores', 'rojo'], ['admin', 'Administración', 'ambar'],
  ['config', 'Cambios', 'ambar'], ['conexion', 'Conexión', ''], ['modulo', 'Módulos', ''],
]

function dibujarActividad(v) {
  const estado = { tipo: '', buscar: '', registros: [], total: 0, cargando: false }
  const chips = el('div', { class: 'chips', style: { marginTop: 0 } })
  const dibujarChips = () => {
    chips.textContent = ''
    for (const [tipo, nombre] of TIPOS_ACTIVIDAD) {
      chips.appendChild(el('button', { type: 'button', class: 'chip', 'aria-pressed': String(estado.tipo === tipo), onclick: () => { estado.tipo = tipo; dibujarChips(); cargar(false) } }, el('span', null, t(nombre))))
    }
  }
  dibujarChips()
  const buscar = el('input', { type: 'search', placeholder: t('Buscar (nombre, comando, grupo…)'), 'aria-label': t('Buscar en la actividad'), style: { marginTop: '10px' } })
  let reloj = null
  buscar.addEventListener('input', () => { clearTimeout(reloj); reloj = setTimeout(() => { estado.buscar = buscar.value.trim(); cargar(false) }, 400) })
  const lista = el('div')
  const mas = el('button', { type: 'button', class: 'boton oculto' }, t('Cargar más'))
  mas.addEventListener('click', () => cargar(true))
  const limpiar = el('button', { type: 'button', class: 'boton peligro' }, icono('basura'), t('Borrar todo el registro'))
  limpiar.addEventListener('click', async () => {
    if (!(await confirmar(t('¿Borrar todo el registro?'), t('Se borra la lista de actividad. La configuración no se toca.'), t('Borrar'), true))) return
    const r = await api('POST', '/actividad/borrar', {})
    if (r.estado === 200) { aviso(t('Registro borrado')); cargar(false) } else aviso(mensajeDe(r), true)
  })
  v.appendChild(el('section', { class: 'tarjeta' }, chips, buscar))
  v.appendChild(el('section', { class: 'tarjeta' }, lista))
  v.appendChild(mas)
  v.appendChild(limpiar)

  const color = (tipo) => (TIPOS_ACTIVIDAD.find((x) => x[0] === tipo) || [])[2] || ''
  const nombreTipo = (tipo) => t((TIPOS_ACTIVIDAD.find((x) => x[0] === tipo) || [, tipo])[1])
  const fecha = (ms) => {
    try {
      return new Date(ms).toLocaleString(window.Idiomas ? window.Idiomas.formato() : 'es-AR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })
    } catch (e) {
      return new Date(ms).toLocaleString()
    }
  }
  async function cargar(agregar) {
    if (estado.cargando) return
    estado.cargando = true
    if (!agregar) {
      estado.registros = []
      lista.textContent = ''
      lista.appendChild(el('div', { class: 'cargando' }, el('div', { class: 'ruedita' }), t('Cargando…')))
    }
    const q = ['limite=100']
    if (estado.tipo) q.push('tipo=' + encodeURIComponent(estado.tipo))
    if (estado.buscar) q.push('buscar=' + encodeURIComponent(estado.buscar))
    if (agregar && estado.registros.length) q.push('antes=' + estado.registros[estado.registros.length - 1].t)
    const r = await api('GET', '/actividad?' + q.join('&'))
    estado.cargando = false
    if (r.estado !== 200) {
      lista.textContent = ''
      lista.appendChild(el('p', { class: 'ayuda' }, mensajeDe(r)))
      return
    }
    const nuevos = r.datos.registros || []
    estado.registros = estado.registros.concat(nuevos)
    estado.total = r.datos.total || estado.registros.length
    lista.textContent = ''
    if (!estado.registros.length) lista.appendChild(el('p', { class: 'vacio' }, t('No hay nada para mostrar.')))
    for (const x of estado.registros) {
      const meta = [fecha(x.t), nombreTipo(x.tipo)]
      if (x.nombre || x.quien) meta.push(x.nombre || verNumero(x.quien))
      if (x.grupo) meta.push(x.grupo)
      else if (x.chat && !String(x.chat).endsWith('@g.us')) meta.push(t('privado'))
      lista.appendChild(el('div', { class: 'registro' },
        el('span', { class: 'punto ' + (x.ok === false ? 'rojo' : color(x.tipo)) }),
        el('div', { class: 'cuerpo' }, el('div', { class: 'texto' }, tx(x.texto) || x.comando || ''), el('div', { class: 'meta' }, meta.join(' · ')))))
    }
    mas.classList.toggle('oculto', !(nuevos.length >= 100 && estado.registros.length < estado.total))
  }
  cargar(false)
}

// ----- ajustes -----

const DIAS = ['Dom', 'Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb']

function dibujarAjustes(v) {
  const g = S.config.general
  const h = g.horario
  const horas = el('div', { class: h.activo ? '' : 'oculto' })
  const desde = el('input', { type: 'time', value: h.desde, 'aria-label': t('Desde') })
  const hasta = el('input', { type: 'time', value: h.hasta, 'aria-label': t('Hasta') })
  const guardarHora = () => {
    if (!/^\d\d:\d\d$/.test(desde.value) || !/^\d\d:\d\d$/.test(hasta.value)) return
    cambiarYGuardar((c) => { c.general.horario.desde = desde.value; c.general.horario.hasta = hasta.value }, t('Horario guardado'))
  }
  desde.addEventListener('change', guardarHora)
  hasta.addEventListener('change', guardarHora)
  const dias = el('div', { class: 'chips' })
  const dibujarDias = () => {
    dias.textContent = ''
    DIAS.forEach((nombre, i) => {
      dias.appendChild(el('button', {
        type: 'button', class: 'chip', 'aria-pressed': String(S.config.general.horario.dias.includes(i)),
        onclick: async () => {
          const actuales = S.config.general.horario.dias
          const nuevos = actuales.includes(i) ? actuales.filter((d) => d !== i) : actuales.concat([i]).sort()
          if (!nuevos.length) return aviso(t('Tiene que quedar al menos un día.'), true)
          await cambiarYGuardar((c) => { c.general.horario.dias = nuevos }, t('Días guardados'))
          dibujarDias()
        },
      }, el('span', null, t(nombre))))
    })
  }
  dibujarDias()
  agregarHijos(horas, [el('div', { class: 'botones', style: { marginTop: '8px' } }, campo(t('Desde'), desde), campo(t('Hasta'), hasta)), el('div', { class: 'campo' }, el('span', null, t('Días')), dias),
    el('small', { class: 'ayuda', style: { display: 'block' } }, t('Si «Hasta» es más temprano que «Desde» (ej: 20:00 a 02:00), sigue andando pasada la medianoche. Fuera de horario solo te contesta a vos.'))])
  v.appendChild(tarjeta(t('Horario'), t('El bot contesta solo en estas horas.'),
    fila({ nombre: t('Usar horario'), clase: 'sin-borde', control: interruptor(h.activo, async (si) => { const ok = await cambiarYGuardar((c) => { c.general.horario.activo = si }, si ? t('Horario activado') : t('Horario apagado')); if (ok) horas.classList.toggle('oculto', !si); return ok }, t('Usar horario')) }),
    horas))

  v.appendChild(tarjeta(t('Permisos'), null,
    fila({ nombre: t('Avisar cuando no hay permiso'), desc: t('Si alguien usa un comando que no puede usar, el bot le avisa. Si lo apagás, lo ignora sin decir nada.'), clase: 'sin-borde', control: interruptor(g.avisoSinPermiso, (si) => cambiarYGuardar((c) => { c.general.avisoSinPermiso = si }), t('Avisar cuando no hay permiso')) })))

  // Mica (IA): la clave se manda al guardián y nunca vuelve (solo se sabe si hay una guardada)
  const mica = S.config.mica || { cupoDiario: 5, tonoPorDefecto: 'normal' }
  const estadoClave = el('span', { class: 'etiqueta' }, t('Revisando…'))
  const entradaClave = el('input', { type: 'password', autocomplete: 'off', spellcheck: 'false', placeholder: 'gsk_…', maxlength: 200 })
  const guardarClave = el('button', { type: 'button', class: 'boton principal' }, t('Guardar clave'))
  const borrarClave = el('button', { type: 'button', class: 'boton peligro', disabled: true }, icono('basura'), t('Borrar clave'))
  const pintarClave = (tiene) => {
    estadoClave.textContent = tiene ? t('Clave guardada') : t('Falta la clave')
    estadoClave.className = 'etiqueta ' + (tiene ? 'verde' : 'ambar')
    borrarClave.disabled = !tiene
  }
  api('GET', '/mica').then((r) => pintarClave(r.estado === 200 && !!r.datos.tieneClave))
  const mandarClave = async (clave, mensajeOk) => {
    guardarClave.disabled = true
    const r = await api('POST', '/mica/clave', { clave })
    guardarClave.disabled = false
    if (r.estado === 200) {
      entradaClave.value = ''
      pintarClave(!!r.datos.tieneClave)
      aviso(mensajeOk)
    } else await alerta(t('No se pudo guardar la clave'), mensajeDe(r))
  }
  guardarClave.addEventListener('click', () => {
    if (!entradaClave.value.trim()) return aviso(t('Pegá la clave primero.'), true)
    mandarClave(entradaClave.value, t('Clave guardada'))
  })
  borrarClave.addEventListener('click', async () => {
    if (await confirmar(t('¿Borrar la clave de Mica?'), t('Mica deja de contestar hasta que pegues otra.'), t('Borrar'), true)) mandarClave('', t('Clave borrada'))
  })
  const tonos = Object.entries((S.catalogo && S.catalogo.tonosMica) || { normal: 'Normal' }).map(([id, nombre]) => [id, td(nombre)])
  v.appendChild(tarjeta(t('Mica (IA)'), t('Mica contesta con la inteligencia artificial de Groq. Necesita una clave gratis de console.groq.com. La clave queda solo en este teléfono: no se vuelve a mostrar y no va en las copias de seguridad. El dueño no tiene límite de preguntas.'),
    fila({ nombre: t('Clave de Groq'), clase: 'sin-borde', control: estadoClave }),
    campo(t('Pegar una clave nueva'), entradaClave),
    el('div', { class: 'botones' }, guardarClave, borrarClave),
    deslizador(t('Preguntas por día para cada persona'), { min: 1, max: 50, paso: 1, valor: mica.cupoDiario, formato: (x) => t('{0} por día', x), alSoltar: (x) => cambiarYGuardar((c) => { c.mica.cupoDiario = x }) }),
    campo(t('Tono si no se elige uno'), selector(tonos, mica.tonoPorDefecto, (x) => cambiarYGuardar((c) => { c.mica.tonoPorDefecto = x })), t('Igual se puede pedir otro escribiendo, por ejemplo: /mica enojada hola'))))

  // Presentación: el nombre del bot (la IA contesta a /mica y a /<nombre>) y lo que manda arriba de /ayuda
  const pres = Object.assign({ nombre: 'Mica', saludo: '', medio: '' }, S.config.presentacion || {})
  const borrador = { nombre: pres.nombre, saludo: pres.saludo }
  const palabraDe = (n) => String(n || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9-]/g, '').slice(0, 24)
  const pistaNombre = el('small')
  const guardarPres = el('button', { type: 'button', class: 'boton principal', disabled: true }, t('Guardar presentación'))
  const marcarPres = () => {
    const p = palabraDe(borrador.nombre)
    pistaNombre.textContent = p && p !== 'mica' ? t('La IA contesta a /{0} y también a /mica.', p) : t('La IA contesta a /mica.')
    guardarPres.disabled = borrador.nombre.trim() === pres.nombre && borrador.saludo.trim() === pres.saludo
  }
  const entradaNombre = entrada(borrador.nombre, (x) => { borrador.nombre = x; marcarPres() }, { placeholder: 'Mica', max: 20 })
  const entradaSaludo = area(borrador.saludo, (x) => { borrador.saludo = x; marcarPres() }, t('Hola, soy {bot}. Esto es lo que sé hacer:'), 1000)
  guardarPres.addEventListener('click', async () => {
    if (!borrador.nombre.trim()) return aviso(t('El bot necesita un nombre.'), true)
    const ok = await cambiarYGuardar((c) => { c.presentacion = Object.assign({}, c.presentacion, { nombre: borrador.nombre.trim(), saludo: borrador.saludo.trim() }) }, t('Presentación guardada'))
    if (!ok) return
    const guardada = S.config.presentacion || {}
    pres.nombre = borrador.nombre = guardada.nombre || borrador.nombre.trim()
    pres.saludo = borrador.saludo = guardada.saludo != null ? guardada.saludo : borrador.saludo.trim()
    entradaNombre.value = pres.nombre
    entradaSaludo.value = pres.saludo
    marcarPres()
  })
  marcarPres()
  v.appendChild(tarjeta(t('Presentación del bot'), t('Cómo se llama el bot y qué manda arriba de la lista de /ayuda.'),
    campo(t('Nombre del bot'), entradaNombre),
    pistaNombre,
    campo(t('Saludo de /ayuda (opcional)'), entradaSaludo, t('Podés poner {bot} (el nombre) y {autor} (quien lo pidió).')),
    el('div', { class: 'botones' }, guardarPres),
    campo(t('Imagen o GIF de /ayuda (opcional)'), selectorMedio(pres.medio, (id) => cambiarYGuardar((c) => { c.presentacion = Object.assign({}, c.presentacion, { medio: id || '' }) }, id ? t('Imagen guardada') : t('Imagen quitada'))))))

  v.appendChild(tarjeta(t('Registro de actividad'), null,
    deslizador(t('Guardar como máximo'), { min: 100, max: 20000, paso: 100, valor: S.config.registro.maximo, formato: (x) => t('{0} registros', x), alSoltar: (x) => cambiarYGuardar((c) => { c.registro.maximo = x }) }),
    el('small', { class: 'ayuda', style: { display: 'block' } }, t('Cuando se llena, se borran los más viejos.'))))

  // galería
  const grilla = el('div', { class: 'galeria' })
  const dibujarGaleria = () => {
    grilla.textContent = ''
    if (!S.medios.length) grilla.appendChild(el('p', { class: 'vacio', style: { gridColumn: '1 / -1' } }, t('No hay imágenes.')))
    for (const m of S.medios) {
      grilla.appendChild(miniatura(m.id, {
        alTocar: async () => {
          const src = await urlMedio(m.id)
          const accion = await dialogo({
            titulo: m.nombre || t('Imagen'),
            contenido: el('div', null, m.tipo === 'video'
              ? el('video', { src, class: 'vista-real', autoplay: true, loop: true, muted: true, playsinline: true, controls: true })
              : el('img', { src, alt: '', class: 'vista-real', style: { background: 'repeating-conic-gradient(#ccc 0 25%, #eee 0 50%) 0 0 / 16px 16px' } }),
              el('p', { style: { marginTop: '8px' } }, [m.tipo === 'gif' ? 'GIF' : m.tipo === 'video' ? t('Video') : t('Imagen'), m.ancho && m.alto ? m.ancho + '×' + m.alto : '', m.bytes ? Math.round(m.bytes / 1024) + ' KB' : '', String(m.id).startsWith('rec:') ? t('viene con el bot') : ''].filter(Boolean).join(' · '))),
            botones: String(m.id).startsWith('rec:') ? [{ texto: t('Cerrar'), valor: null }] : [{ texto: t('Cerrar'), valor: null }, { texto: t('Borrar'), valor: 'borrar', clase: 'peligro' }],
          })
          if (accion !== 'borrar') return
          if (!(await confirmar(t('¿Borrar esta imagen?'), t('No se puede deshacer.'), t('Borrar'), true))) return
          const r = await api('POST', '/medios/borrar', { id: m.id })
          if (r.estado === 200) {
            S.medios = S.medios.filter((x) => x.id !== m.id)
            cacheMedios.delete(m.id)
            aviso(t('Imagen borrada'))
            dibujarGaleria()
          } else await alerta(t('No se pudo borrar'), mensajeDe(r))
        },
      }))
    }
  }
  const subir = el('button', { type: 'button', class: 'boton principal' }, icono('subir'), t('Subir del teléfono'))
  subir.addEventListener('click', async () => { if (await subirDelTelefono()) dibujarGaleria() })
  v.appendChild(tarjeta(t('Galería de imágenes'), t('Las imágenes y GIF que usan los comandos, los efectos y las respuestas.'), subir, grilla))
  dibujarGaleria()
  cargarMedios().then(dibujarGaleria)

  // exportar e importar archivos .boticaria (compartir.js)
  if (window.Compartir) v.appendChild(window.Compartir.tarjeta())

  // reset: todo como viene de fábrica
  const reset = el('button', { type: 'button', class: 'boton peligro' }, icono('basura'), t('Reset'))
  reset.addEventListener('click', async () => {
    const seguro = await confirmar(
      t('¿Volver a la configuración de fábrica?'),
      t('Se borran tus comandos propios, efectos, respuestas automáticas, administradores, bloqueos, ajustes de grupos y del buscador. WhatsApp sigue vinculado, y las imágenes de la galería, el historial y las monedas de los juegos no se tocan.'),
      t('Reset'),
      true,
    )
    if (!seguro) return
    const r = await api('POST', '/config/fabrica', {})
    if (r.estado === 200 && r.datos.config) {
      S.config = r.datos.config
      aviso(t('Listo: el bot quedó como de fábrica'))
      refrescar()
    } else await alerta(t('No se pudo hacer el reset'), mensajeDe(r))
  })
  v.appendChild(tarjeta(t('Reset'), t('Deja el bot con la configuración de fábrica, como recién instalado.'), reset))
}

// ----- efectos (lista; el editor está en editor.js) -----

function dibujarEfectos(v) {
  v.appendChild(tarjeta(null, t('Un efecto es una «receta» para las fotos: imágenes encima, textos, colores y filtros. Después se usa en un comando (como /gey).')))
  if (S.config.modulos.efectos === false) v.appendChild(tarjeta(null, t('El módulo «Efectos de fotos» está apagado. Prendelo en Módulos para que los comandos de efectos funcionen.')))
  const plantillas = S.config.plantillas
  if (!plantillas.length) v.appendChild(el('p', { class: 'vacio' }, t('Todavía no hay efectos. Tocá «Crear efecto».')))
  const grilla = el('div', { class: 'cuadricula' })
  for (const p of plantillas) {
    const version = p.versiones.find((x) => x.id === p.actual) || p.versiones[0]
    const lienzo = el('canvas', { width: 240, height: 240, style: { width: '100%', height: 'auto', borderRadius: '12px', display: 'block' } })
    window.Efectos.miniatura(lienzo, version)
    const usos = S.config.personalizados.filter((c) => c.tipo === 'efecto' && c.efecto.plantilla === p.id).map((c) => '/' + c.nombre)
    grilla.appendChild(el('button', { type: 'button', class: 'mosaico', onclick: () => ir('efecto', { id: p.id }) },
      lienzo, el('b', null, td(p.nombre)), el('small', null, usos.length ? t('Lo usa {0}', usos.join(', ')) : t('Ningún comando lo usa'))))
  }
  v.appendChild(grilla)
  const crear = el('button', { type: 'button', class: 'flotante' }, icono('mas'), t('Crear efecto'))
  crear.addEventListener('click', async () => {
    const nombre = await pedirTexto(t('Nuevo efecto'), t('Nombre'), '', t('Por ejemplo: Marco dorado'))
    if (!nombre) return
    const id = nuevoId('t')
    const ok = await cambiarYGuardar((c) => {
      c.plantillas.push({ id, nombre: nombre.slice(0, 40), actual: 'v1', versiones: [{ id: 'v1', nombre: 'Original', fecha: new Date().toISOString(), filtros: window.Efectos.filtrosNeutros(), capas: [] }] })
    }, t('Efecto creado'))
    if (ok) ir('efecto', { id })
  })
  v.appendChild(crear)
}

// ---------- tabla de secciones ----------

const SECCIONES = {
  inicio: { titulo: 'Panel de control', dibujar: dibujarInicio },
  comandos: { titulo: 'Comandos', dibujar: dibujarComandos },
  comando: { titulo: (p) => (p.id ? t('Editar comando') : p.nuevo && p.nuevo.tipo === 'interaccion' ? t('Nueva interacción') : t('Nuevo comando')), dibujar: dibujarComando },
  comandoBot: { titulo: (p) => '/' + ((S.catalogo.comandos[p.id] || {}).nombres || [p.id])[0], dibujar: dibujarComandoBot },
  efectos: { titulo: 'Efectos', dibujar: dibujarEfectos },
  efecto: { titulo: (p) => (td((S.config.plantillas.find((x) => x.id === p.id) || {}).nombre) || t('Efecto')), dibujar: (v, p) => window.Efectos.dibujarEditor(v, p) },
  respuestas: { titulo: 'Respuestas automáticas', dibujar: dibujarRespuestas },
  respuesta: { titulo: (p) => (p.id ? t('Editar respuesta') : t('Nueva respuesta')), dibujar: dibujarRespuesta },
  interacciones: { titulo: 'Interacciones', dibujar: dibujarInteracciones },
  personas: { titulo: 'Personas', dibujar: dibujarPersonas },
  grupos: { titulo: 'Grupos', dibujar: dibujarGrupos },
  grupo: { titulo: 'Grupo', dibujar: dibujarGrupo },
  modulos: { titulo: 'Módulos', dibujar: dibujarModulos },
  buscador: { titulo: 'Buscador', dibujar: dibujarBuscador },
  actividad: { titulo: 'Actividad', dibujar: dibujarActividad },
  ajustes: { titulo: 'Ajustes', dibujar: dibujarAjustes },
  avanzado: { titulo: 'Avanzado', dibujar: (v, p) => window.Consola.dibujar(v, p) }, // consola.js
}

// ---------- arranque ----------

async function arrancar() {
  // idioma y colores elegidos en la app (en la PC, el simulador los saca de la URL)
  if (window.Idiomas) window.Idiomas.aplicar()
  const vista = $('#vista')
  vista.textContent = ''
  vista.appendChild(el('div', { class: 'cargando' }, el('div', { class: 'ruedita' }), t('Abriendo el panel…')))
  try {
    await cargarConfig()
  } catch (e) {
    vista.textContent = ''
    const reintentar = el('button', { type: 'button', class: 'boton principal', onclick: arrancar }, t('Probar de nuevo'))
    const salir = el('button', { type: 'button', class: 'boton', onclick: cerrarPanel }, t('Volver a la app'))
    vista.appendChild(tarjeta(t('No pude abrir el panel'), e.message || t('El bot no contesta.'), reintentar, salir))
    return
  }
  await Promise.all([cargarEstado(), cargarMedios()])
  pila.length = 0
  pila.push({ seccion: 'inicio', params: {} })
  mostrar('adelante')
}

$('#atras').addEventListener('click', async () => {
  if (!(await volver())) cerrarPanel()
})

/** Espera a que la app (o el simulador de la PC) ponga window.Botica. */
;(function esperarPuente(intentos) {
  if (window.Botica) return arrancar()
  if (intentos <= 0) {
    $('#vista').textContent = ''
    $('#vista').appendChild(tarjeta(t('Falta la app'), t('Este panel se abre desde la app la boticaria.')))
    return
  }
  setTimeout(() => esperarPuente(intentos - 1), 100)
})(40)
