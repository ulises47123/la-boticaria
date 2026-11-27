// Sección «Avanzado»: consola de Termux con forma de chat. Cada mensaje es un comando que corre de
// verdad en Termux (el guardián lo corre con bash: POST /consola/ejecutar, ver termux/capa/consola.mjs).
// La carpeta en la que quedó (cd) se recuerda entre mensajes. La salida viene con los colores ANSI
// del programa: acá se pasan a HTML (escapando todo lo demás).
// Usa las ayudas de panel.js (el, icono, api, aviso…), que ya existen cuando se abre la sección.
'use strict'

window.Consola = (function () {
  const CLAVE_HISTORIAL = 'boticaria.consola.historial'
  const CLAVE_CWD = 'boticaria.consola.cwd'
  const CLAVE_AVISO = 'boticaria.consola.avisado'
  const MAX_HISTORIAL = 100
  const MAX_MENSAJES = 60
  const SEGUNDOS = 600 // el guardián corta a los 10 minutos; antes se puede cancelar
  const CASA_TERMUX = '/data/data/com.termux/files/home'

  const ATAJOS = [
    ['ls', 'ls -la'],
    ['pwd', 'pwd'],
    ['pkg list-installed', 'pkg list-installed'],
    ['node -v', 'node -v'],
    ['Registro del bot', 'tail -n 40 ~/.laboticaria/guardian.log'],
    ['uptime', 'uptime'],
    ['df -h', 'df -h'],
  ]

  // ---------- memoria (sobrevive a cambiar de sección; el historial, a cerrar el panel) ----------

  function leerGuardado(clave, defecto) {
    try {
      const x = window.localStorage.getItem(clave)
      return x === null ? defecto : JSON.parse(x)
    } catch (e) {
      return defecto
    }
  }
  function guardarGuardado(clave, valor) {
    try {
      window.localStorage.setItem(clave, JSON.stringify(valor))
    } catch (e) {}
  }

  const estado = {
    mensajes: [], // { tipo: 'yo', comando } | { tipo: 'salida', comando, r, corriendo, cancelando }
    cwd: null, // null: la carpeta del bot (la elige el guardián)
    casa: CASA_TERMUX,
    historial: [],
    posicion: -1, // dónde se está con ↑/↓ (-1: escribiendo uno nuevo)
    borrador: '',
  }
  ;(function () {
    const h = leerGuardado(CLAVE_HISTORIAL, [])
    estado.historial = Array.isArray(h) ? h.filter((x) => typeof x === 'string').slice(-MAX_HISTORIAL) : []
    const c = leerGuardado(CLAVE_CWD, null)
    if (c && typeof c.cwd === 'string') {
      estado.cwd = c.cwd
      if (typeof c.casa === 'string' && c.casa) estado.casa = c.casa
    }
  })()

  let vista = null // lo que está dibujado ahora (null si se salió de la sección)

  // ---------- colores ANSI -> HTML ----------

  const escaparHTML = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')

  /** Color 16..255 de la paleta de 256 (los 0..15 van con clase, para que sigan el tema). */
  function color256(n) {
    if (n >= 232) {
      const g = 8 + (n - 232) * 10
      return 'rgb(' + g + ',' + g + ',' + g + ')'
    }
    const i = n - 16
    const nivel = (v) => (v ? 55 + v * 40 : 0)
    return 'rgb(' + nivel(Math.floor(i / 36)) + ',' + nivel(Math.floor(i / 6) % 6) + ',' + nivel(i % 6) + ')'
  }

  /** Lee un color extendido (38;5;n o 38;2;r;g;b) desde p[i]. Devuelve [color, cuántos usó]. */
  function colorExtendido(p, i) {
    if (p[i + 1] === 5 && p[i + 2] !== undefined) {
      const n = p[i + 2]
      if (!(n >= 0 && n <= 255)) return [null, 2]
      return [n < 16 ? { indice: n } : { css: color256(n) }, 2]
    }
    if (p[i + 1] === 2) {
      let j = i + 2
      if (p.length - j >= 4 && Number.isNaN(p[j])) j++ // 38:2::r:g:b (sin espacio de color)
      const [r, g, b] = [p[j], p[j + 1], p[j + 2]].map((x) => Math.max(0, Math.min(255, x || 0)))
      return [{ css: 'rgb(' + r + ',' + g + ',' + b + ')' }, j + 2 - i]
    }
    return [null, 0]
  }

  function aplicarSGR(st, texto) {
    const p = texto === '' ? [0] : texto.split(/[;:]/).map((x) => (x === '' ? NaN : Number(x)))
    for (let i = 0; i < p.length; i++) {
      const c = Number.isNaN(p[i]) ? 0 : p[i]
      if (c === 0) Object.assign(st, { negrita: false, tenue: false, cursiva: false, subrayado: false, invertido: false, fg: null, bg: null })
      else if (c === 1) st.negrita = true
      else if (c === 2) st.tenue = true
      else if (c === 3) st.cursiva = true
      else if (c === 4) st.subrayado = true
      else if (c === 7) st.invertido = true
      else if (c === 22) st.negrita = st.tenue = false
      else if (c === 23) st.cursiva = false
      else if (c === 24) st.subrayado = false
      else if (c === 27) st.invertido = false
      else if (c >= 30 && c <= 37) st.fg = { indice: c - 30 }
      else if (c >= 90 && c <= 97) st.fg = { indice: c - 90 + 8 }
      else if (c === 39) st.fg = null
      else if (c >= 40 && c <= 47) st.bg = { indice: c - 40 }
      else if (c >= 100 && c <= 107) st.bg = { indice: c - 100 + 8 }
      else if (c === 49) st.bg = null
      else if (c === 38 || c === 48) {
        const [col, usados] = colorExtendido(p, i)
        if (col) st[c === 38 ? 'fg' : 'bg'] = col
        i += usados
      }
    }
  }

  function abrirSpan(st) {
    const clases = []
    const estilos = []
    let fg = st.fg
    let bg = st.bg
    if (st.invertido) {
      fg = st.bg || { invertidoFondo: true }
      bg = st.fg || { invertidoTexto: true }
    }
    if (st.negrita) clases.push('a-b')
    if (st.tenue) clases.push('a-d')
    if (st.cursiva) clases.push('a-i')
    if (st.subrayado) clases.push('a-u')
    if (fg) {
      if (fg.indice !== undefined) clases.push('a-f' + fg.indice)
      else if (fg.css) estilos.push('color:' + fg.css)
      else if (fg.invertidoFondo) clases.push('a-fi')
    }
    if (bg) {
      if (bg.indice !== undefined) clases.push('a-g' + bg.indice)
      else if (bg.css) estilos.push('background:' + bg.css)
      else if (bg.invertidoTexto) clases.push('a-gi')
    }
    if (!clases.length && !estilos.length) return ''
    return '<span' + (clases.length ? ' class="' + clases.join(' ') + '"' : '') + (estilos.length ? ' style="' + estilos.join(';') + '"' : '') + '>'
  }

  /** Saca lo que no se puede mostrar (cursor, borrar pantalla, títulos…) y resuelve \r y \b. */
  function limpiar(texto) {
    let s = String(texto || '')
      .replace(/\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)?/g, '') // OSC (título de la ventana, enlaces)
      .replace(/\x1b[PX^_][^\x1b]*(?:\x1b\\)?/g, '') // DCS y parecidos
      .replace(/\x1b\[[0-?]*[ -/]*([@-~])/g, (m, final) => (final === 'm' ? m : '')) // CSI: solo quedan los colores
      .replace(/\x1b[@-Z\\-_]/g, '') // otros escapes de dos caracteres
      .replace(/\x1b[()#][0-9A-Za-z]/g, '')
      .replace(/\r\n/g, '\n')
    // \r solo: la línea se vuelve a escribir (barras de avance): queda la última versión,
    // conservando los colores que se hayan puesto antes
    s = s
      .split('\n')
      .map((linea) => {
        if (!linea.includes('\r')) return linea
        const partes = linea.split('\r')
        let ultima = partes.length - 1
        while (ultima > 0 && partes[ultima] === '') ultima--
        const colores = partes.slice(0, ultima).join('').match(/\x1b\[[0-9;:]*m/g) || []
        return colores.join('') + partes[ultima]
      })
      .join('\n')
    while (/[^\x08\n]\x08/.test(s)) s = s.replace(/[^\x08\n]\x08/g, '')
    return s.replace(/[\x00-\x08\x0b\x0c\x0e-\x1a\x1c-\x1f\x7f]/g, '').replace(/\x1b(?!\[[0-9;:]*m)/g, '')
  }

  /** Texto con escapes ANSI -> HTML seguro. */
  function ansiAHTML(texto) {
    const s = limpiar(texto)
    const st = { negrita: false, tenue: false, cursiva: false, subrayado: false, invertido: false, fg: null, bg: null }
    let html = ''
    let abierto = false
    const re = /\x1b\[([0-9;:]*)m/g
    let ultimo = 0
    let m
    while ((m = re.exec(s))) {
      if (m.index > ultimo) html += escaparHTML(s.slice(ultimo, m.index))
      ultimo = re.lastIndex
      aplicarSGR(st, m[1])
      if (abierto) html += '</span>'
      const span = abrirSpan(st)
      html += span
      abierto = !!span
    }
    html += escaparHTML(s.slice(ultimo))
    if (abierto) html += '</span>'
    return html
  }

  /** El texto sin colores (para copiar). */
  const textoPlano = (texto) => limpiar(texto).replace(/\x1b\[[0-9;:]*m/g, '')

  // ---------- ayudas ----------

  function verCarpeta(cwd) {
    if (!cwd) return '~/la-boticaria'
    const casa = estado.casa || CASA_TERMUX
    if (cwd === casa) return '~'
    if (cwd.startsWith(casa + '/')) return '~' + cwd.slice(casa.length)
    return cwd
  }

  function hayTerminal() {
    const b = window.Botica
    if (!b || typeof b.abrirTerminal !== 'function') return false
    try {
      return typeof b.hayTerminal === 'function' ? !!b.hayTerminal() : true
    } catch (e) {
      return true
    }
  }

  async function copiar(texto) {
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(texto)
        return true
      }
    } catch (e) {}
    // en la app (file://) no siempre está el portapapeles moderno: se copia a la antigua
    const area = el('textarea', { readonly: true, style: { position: 'fixed', top: '-1000px', opacity: '0' } })
    area.value = texto
    document.body.appendChild(area)
    area.select()
    let ok = false
    try {
      ok = document.execCommand('copy')
    } catch (e) {
      ok = false
    }
    area.remove()
    return ok
  }

  const corriendo = () => estado.mensajes.some((m) => m.tipo === 'salida' && m.corriendo)

  function recordar(comando) {
    const h = estado.historial.filter((x) => x !== comando)
    h.push(comando)
    estado.historial = h.slice(-MAX_HISTORIAL)
    guardarGuardado(CLAVE_HISTORIAL, estado.historial)
    estado.posicion = -1
    estado.borrador = ''
  }

  // ---------- correr un comando ----------

  async function correr(comando) {
    comando = String(comando || '').replace(/\s+$/, '')
    if (!comando.trim() || corriendo()) return
    recordar(comando)
    const salida = { tipo: 'salida', comando, corriendo: true, r: null }
    estado.mensajes.push({ tipo: 'yo', comando }, salida)
    if (estado.mensajes.length > MAX_MENSAJES) estado.mensajes.splice(0, estado.mensajes.length - MAX_MENSAJES)
    redibujar(true)
    const cuerpo = { comando, segundos: SEGUNDOS }
    if (estado.cwd) cuerpo.cwd = estado.cwd
    const r = await api('POST', '/consola/ejecutar', cuerpo, (SEGUNDOS + 30) * 1000)
    if (!salida.corriendo) return // se dio por cancelado y el guardián no contestó a tiempo
    salida.corriendo = false
    salida.cancelando = false
    if (r.estado === 200) {
      salida.r = r.datos
      if (typeof r.datos.casa === 'string' && r.datos.casa) estado.casa = r.datos.casa
      if (typeof r.datos.cwd === 'string' && r.datos.cwd) estado.cwd = r.datos.cwd
      guardarGuardado(CLAVE_CWD, { cwd: estado.cwd, casa: estado.casa })
    } else {
      salida.error = mensajeDe(r)
    }
    redibujar(true)
  }

  async function cancelar(salida) {
    if (!salida.corriendo || salida.cancelando) return
    salida.cancelando = true
    redibujar(false)
    const r = await api('POST', '/consola/cancelar', {})
    // si el guardián no contesta, se lo da por cancelado igual para poder seguir escribiendo
    setTimeout(() => {
      if (!salida.corriendo) return
      salida.corriendo = false
      salida.cancelando = false
      salida.error = r.estado === 200 ? t('No contestó: lo doy por cancelado.') : mensajeDe(r)
      redibujar(true)
    }, r.estado === 200 ? 5000 : 0)
  }

  // ---------- dibujo ----------

  function burbujaSalida(m) {
    const caja = el('div', { class: 'consola-msg consola-salida' })
    if (m.corriendo) {
      caja.classList.add('corriendo')
      caja.appendChild(el('div', { class: 'consola-corriendo' },
        el('div', { class: 'ruedita' }),
        el('span', null, m.cancelando ? t('Cancelando…') : t('Corriendo…')),
        el('button', { type: 'button', class: 'boton chico peligro', disabled: !!m.cancelando, onclick: () => cancelar(m) }, t('Cancelar'))))
      return caja
    }
    if (m.error) {
      caja.classList.add('con-error')
      caja.appendChild(el('div', { class: 'consola-nota' }, m.error))
      return caja
    }
    const r = m.r || {}
    const texto = typeof r.salida === 'string' ? r.salida : ''
    const pre = el('pre', { class: 'consola-pre' })
    if (texto) pre.innerHTML = ansiAHTML(texto) // ansiAHTML escapa todo lo que no es color
    else pre.appendChild(el('span', { class: 'consola-vacia' }, t('(sin salida)')))
    caja.appendChild(pre)
    const notas = []
    if (r.cortado) notas.push(t('La salida era muy larga: se muestran los primeros 200 KB.'))
    if (r.tiempoAgotado) notas.push(t('Se cortó: tardó más de {0} s.', SEGUNDOS))
    if (r.cancelado) notas.push(t('Cancelado.'))
    for (const n of notas) caja.appendChild(el('div', { class: 'consola-nota' }, n))
    const bien = r.codigo === 0
    const pie = el('div', { class: 'consola-pie' },
      el('span', { class: 'consola-codigo ' + (bien ? 'bien' : 'mal'), title: t('Código de salida') }, bien ? '✓ 0' : '✗ ' + r.codigo),
      typeof r.ms === 'number' ? el('span', { class: 'consola-tiempo' }, r.ms < 1000 ? r.ms + ' ms' : (r.ms / 1000).toFixed(1) + ' s') : null,
      texto ? el('button', {
        type: 'button', class: 'consola-copiar', 'aria-label': t('Copiar la salida'),
        onclick: async () => aviso((await copiar(textoPlano(texto))) ? t('Copiado') : t('No se pudo copiar'), false),
      }, t('Copiar')) : null)
    caja.appendChild(pie)
    return caja
  }

  function dibujarMensajes(lista) {
    lista.textContent = ''
    if (!estado.mensajes.length) {
      lista.appendChild(el('p', { class: 'vacio' }, t('Escribí un comando y tocá Correr. Por ejemplo: ls')))
      return
    }
    for (const m of estado.mensajes) {
      if (m.tipo === 'yo') lista.appendChild(el('div', { class: 'consola-msg consola-yo' }, el('pre', { class: 'consola-pre' }, m.comando)))
      else lista.appendChild(burbujaSalida(m))
    }
  }

  function redibujar(bajar) {
    if (!vista || !document.body.contains(vista.lista)) {
      vista = null
      return
    }
    dibujarMensajes(vista.lista)
    vista.carpeta.textContent = verCarpeta(estado.cwd)
    const ocupado = corriendo()
    vista.correr.disabled = ocupado
    for (const b of vista.atajos.querySelectorAll('button')) b.disabled = ocupado
    if (bajar) requestAnimationFrame(() => window.scrollTo(0, document.documentElement.scrollHeight))
  }

  function moverHistorial(entrada, paso) {
    const h = estado.historial
    if (!h.length) return
    if (estado.posicion === -1) {
      if (paso > 0) return
      estado.borrador = entrada.value
      estado.posicion = h.length - 1
    } else {
      estado.posicion += paso
      if (estado.posicion >= h.length) {
        estado.posicion = -1
        entrada.value = estado.borrador
        ajustarAlto(entrada)
        return
      }
      if (estado.posicion < 0) estado.posicion = 0
    }
    entrada.value = h[estado.posicion]
    ajustarAlto(entrada)
    entrada.setSelectionRange(entrada.value.length, entrada.value.length)
  }

  function ajustarAlto(entrada) {
    entrada.style.height = 'auto'
    entrada.style.height = Math.min(entrada.scrollHeight, 140) + 'px'
  }

  function dibujar(v) {
    // barra de arriba: la carpeta, como el prompt de Termux
    const carpeta = el('span', { class: 'consola-carpeta' })
    const barra = el('div', { class: 'consola-barra' },
      el('code', { class: 'consola-prompt' }, carpeta, el('span', { class: 'consola-dolar' }, ' $')))
    if (hayTerminal()) {
      barra.appendChild(el('button', {
        type: 'button', class: 'boton chico consola-terminal', 'aria-label': t('Abrir la terminal completa'),
        onclick: () => {
          try {
            window.Botica.abrirTerminal()
          } catch (e) {
            aviso(t('No se pudo abrir la terminal.'), true)
          }
        },
      }, icono('consola'), t('Terminal completa')))
    }
    v.appendChild(barra)

    // aviso chico, la primera vez
    if (!leerGuardado(CLAVE_AVISO, false)) {
      const cartel = el('div', { class: 'consola-cuidado', role: 'note' },
        el('span', null, t('Esto es la consola de Termux: los comandos corren de verdad. Cuidado con rm.')))
      cartel.appendChild(el('button', { type: 'button', class: 'boton chico', onclick: () => { guardarGuardado(CLAVE_AVISO, true); cartel.remove() } }, t('Entendido')))
      v.appendChild(cartel)
    }

    const lista = el('div', { class: 'consola-lista', role: 'log', 'aria-live': 'polite', 'aria-label': t('Mensajes de la consola') })
    v.appendChild(lista)
    v.appendChild(el('div', { class: 'consola-espacio' }))

    // abajo, fijo: atajos + lo que se escribe
    const atajos = el('div', { class: 'consola-atajos', role: 'group', 'aria-label': t('Atajos') })
    for (const [nombre, comando] of ATAJOS) {
      atajos.appendChild(el('button', { type: 'button', class: 'chip', title: comando, onclick: () => correr(comando) }, el('span', null, t(nombre))))
    }
    const entrada = el('textarea', {
      class: 'consola-entrada', rows: '1', placeholder: t('Escribí un comando…'), 'aria-label': t('Comando'),
      autocapitalize: 'off', autocorrect: 'off', autocomplete: 'off', spellcheck: 'false', enterkeyhint: 'send',
    })
    const enviar = () => {
      const x = entrada.value
      if (!x.trim() || corriendo()) return
      entrada.value = ''
      ajustarAlto(entrada)
      correr(x)
    }
    entrada.addEventListener('input', () => ajustarAlto(entrada))
    entrada.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault()
        enviar()
      } else if (e.key === 'ArrowUp' && !entrada.value.slice(0, entrada.selectionStart).includes('\n')) {
        e.preventDefault()
        moverHistorial(entrada, -1)
      } else if (e.key === 'ArrowDown' && !entrada.value.slice(entrada.selectionEnd).includes('\n')) {
        e.preventDefault()
        moverHistorial(entrada, 1)
      }
    })
    const anterior = el('button', { type: 'button', class: 'icono-boton', 'aria-label': t('Comando anterior'), onclick: () => { moverHistorial(entrada, -1); entrada.focus() } }, icono('arriba'))
    const siguiente = el('button', { type: 'button', class: 'icono-boton', 'aria-label': t('Comando siguiente'), onclick: () => { moverHistorial(entrada, 1); entrada.focus() } }, icono('abajo'))
    const correrBoton = el('button', { type: 'button', class: 'boton chico principal', onclick: () => { enviar(); entrada.focus() } }, t('Correr'))
    v.appendChild(el('div', { class: 'consola-dock' }, atajos, el('div', { class: 'consola-escribir' }, anterior, siguiente, entrada, correrBoton)))

    vista = { lista, carpeta, correr: correrBoton, atajos }
    estado.posicion = -1
    redibujar(estado.mensajes.length > 0)
  }

  return { dibujar, _ansiAHTML: ansiAHTML, _textoPlano: textoPlano }
})()
