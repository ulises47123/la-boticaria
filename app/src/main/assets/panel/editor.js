// Editor visual de efectos (plantillas). Dibuja con las MISMAS reglas que el bot (termux/bot/efectos.js):
//   - lienzo = la foto base a su tamaño (máx 1024 px de lado), W×H;
//   - filtros solo sobre la base; blur = desenfoque * W / 512 px;
//   - capas en orden (la primera queda abajo): color, imagen (centro x,y; ancho fracción de W; alto
//     fracción de H solo si «estirar», si no mantiene la proporción; rotación en grados horaria;
//     espejo horizontal) y texto (tamaño fracción de W; borde de grosor max(2, px*0.08) por fuera
//     de la letra, o sea lineWidth = 2*grosor dibujado antes del relleno; interlineado 1.18).
// Usa las ayudas de panel.js (el, campo, deslizador, api, …), que ya existen cuando se abre el editor.
// Los textos pasan por t() (idiomas.js).
'use strict'

window.Efectos = (function () {
  const MAX_CAPAS = 12
  const cacheImagenes = new Map() // id de medio -> Promise<HTMLImageElement|null>
  let fotoBase = null // la foto de ejemplo elegida (canvas o imagen); se recuerda mientras el panel esté abierto

  const filtrosNeutros = () => ({ brillo: 1, saturacion: 1, tono: 0, contraste: 1, gris: false, sepia: false, invertir: false, desenfoque: 0 })

  function imagenDe(id) {
    if (!id) return Promise.resolve(null)
    if (!cacheImagenes.has(id)) {
      // de un video se usa el primer cuadro (el bot lo manda animado)
      const esVideo = (datosDeMedio(id) || {}).tipo === 'video'
      cacheImagenes.set(id, urlMedio(id).then((u) => (u ? (esVideo ? cuadroDeVideo(u) : cargarImagen(u)) : null)).catch(() => null))
    }
    return cacheImagenes.get(id)
  }

  async function imagenesDe(version) {
    const mapa = new Map()
    await Promise.all(version.capas.filter((c) => c.tipo === 'imagen').map(async (c) => {
      const img = await imagenDe(c.medio)
      if (img) mapa.set(c.medio, img)
    }))
    return mapa
  }

  /** Una cara simple, para probar los efectos sin elegir una foto. */
  function fotoEjemplo() {
    const c = document.createElement('canvas')
    c.width = c.height = 512
    const x = c.getContext('2d')
    const g = x.createLinearGradient(0, 0, 512, 512)
    g.addColorStop(0, '#8fd3b0')
    g.addColorStop(1, '#2f6f8f')
    x.fillStyle = g
    x.fillRect(0, 0, 512, 512)
    x.fillStyle = '#3b2a20'
    x.beginPath()
    x.arc(256, 230, 150, Math.PI, 0)
    x.fill()
    x.fillStyle = '#f1c7a1'
    x.beginPath()
    x.ellipse(256, 260, 125, 145, 0, 0, Math.PI * 2)
    x.fill()
    x.fillStyle = '#2a2a2a'
    for (const ox of [-45, 45]) {
      x.beginPath()
      x.arc(256 + ox, 240, 13, 0, Math.PI * 2)
      x.fill()
    }
    x.strokeStyle = '#a24b3a'
    x.lineWidth = 9
    x.lineCap = 'round'
    x.beginPath()
    x.arc(256, 300, 50, 0.15 * Math.PI, 0.85 * Math.PI)
    x.stroke()
    x.fillStyle = '#e9885f'
    x.fillRect(96, 420, 320, 92)
    return c
  }

  function base() {
    if (!fotoBase) fotoBase = fotoEjemplo()
    return fotoBase
  }
  const anchoDe = (img) => img.naturalWidth || img.width
  const altoDe = (img) => img.naturalHeight || img.height

  function filtroCss(f, W) {
    const p = []
    if (f.brillo !== 1) p.push('brightness(' + f.brillo + ')')
    if (f.contraste !== 1) p.push('contrast(' + f.contraste + ')')
    if (f.saturacion !== 1) p.push('saturate(' + f.saturacion + ')')
    if (f.tono) p.push('hue-rotate(' + f.tono + 'deg)')
    if (f.gris) p.push('grayscale(1)')
    if (f.sepia) p.push('sepia(1)')
    if (f.invertir) p.push('invert(1)')
    if (f.desenfoque > 0) p.push('blur(' + ((f.desenfoque * W) / 512).toFixed(2) + 'px)')
    return p.length ? p.join(' ') : 'none'
  }

  /** El texto en un lienzo aparte, del tamaño justo (así la opacidad se aplica al conjunto). */
  function lienzoDeTexto(c, W) {
    const px = Math.max(1, c.tamano * W)
    const lineas = String(c.texto || '').split('\n')
    const fuente = 'bold ' + px + 'px sans-serif'
    const medir = document.createElement('canvas').getContext('2d')
    medir.font = fuente
    const grosor = c.borde ? Math.max(2, px * 0.08) : 0
    const renglon = px * 1.18
    const ancho = Math.ceil(Math.max(1, ...lineas.map((l) => medir.measureText(l).width)) + grosor * 2 + 4)
    const alto = Math.ceil(lineas.length * renglon + grosor * 2)
    const lienzo = document.createElement('canvas')
    lienzo.width = ancho
    lienzo.height = alto
    const x = lienzo.getContext('2d')
    x.font = fuente
    x.textAlign = 'center'
    x.textBaseline = 'middle'
    x.lineJoin = 'round'
    lineas.forEach((l, i) => {
      const y = grosor + renglon * (i + 0.5)
      if (c.borde) {
        x.strokeStyle = c.borde
        x.lineWidth = grosor * 2
        x.strokeText(l, ancho / 2, y)
      }
      x.fillStyle = c.color
      x.fillText(l, ancho / 2, y)
    })
    return lienzo
  }

  /** Tamaño en px de una capa (para dibujarla y para saber si se tocó). */
  function medidas(c, W, H, imagenes) {
    if (c.tipo === 'imagen') {
      const img = imagenes.get(c.medio)
      if (!img) return null
      const w = c.ancho * W
      const h = c.estirar ? c.alto * H : (w * altoDe(img)) / anchoDe(img)
      return { w, h, img }
    }
    if (c.tipo === 'texto') {
      const l = lienzoDeTexto(c, W)
      return { w: l.width, h: l.height, img: l }
    }
    return null
  }

  function dibujar(ctx, foto, version, imagenes) {
    const W = ctx.canvas.width
    const H = ctx.canvas.height
    ctx.save()
    ctx.clearRect(0, 0, W, H)
    ctx.filter = filtroCss(version.filtros || filtrosNeutros(), W)
    ctx.drawImage(foto, 0, 0, W, H)
    ctx.restore()
    for (const c of version.capas) {
      ctx.save()
      ctx.globalAlpha = Math.max(0, Math.min(1, c.opacidad))
      if (c.tipo === 'color') {
        ctx.fillStyle = c.color
        ctx.fillRect(0, 0, W, H)
      } else {
        const m = medidas(c, W, H, imagenes)
        if (m) {
          ctx.translate(c.x * W, c.y * H)
          ctx.rotate((c.rotacion * Math.PI) / 180)
          if (c.tipo === 'imagen' && c.espejo) ctx.scale(-1, 1)
          ctx.drawImage(m.img, -m.w / 2, -m.h / 2, m.w, m.h)
        }
      }
      ctx.restore()
    }
  }

  /** Tamaño del lienzo para una foto: la misma, con máximo 1024 px de lado. */
  function ajustarLienzo(lienzo, foto, maximo) {
    const escala = Math.min(1, (maximo || 1024) / Math.max(anchoDe(foto), altoDe(foto)))
    lienzo.width = Math.max(1, Math.round(anchoDe(foto) * escala))
    lienzo.height = Math.max(1, Math.round(altoDe(foto) * escala))
  }

  /** Dibujo chico para la lista de efectos. */
  function miniatura(lienzo, version) {
    const foto = base()
    const ctx = lienzo.getContext('2d')
    dibujar(ctx, foto, version, new Map())
    imagenesDe(version).then((imgs) => dibujar(ctx, foto, version, imgs))
  }

  // ---------- el editor ----------

  const NOMBRE_CAPA = { imagen: 'Imagen', texto: 'Texto', color: 'Color' }
  const pct = (x) => Math.round(x * 100) + ' %'

  function dibujarEditor(v, params) {
    const original = S.config.plantillas.find((p) => p.id === params.id)
    if (!original) {
      v.appendChild(tarjeta(t('Ese efecto ya no existe'), t('Puede que lo hayan borrado. Volvé atrás.')))
      return
    }
    let plantilla = clonar(original)
    let versionId = plantilla.actual
    let d = clonar(plantilla.versiones.find((x) => x.id === versionId) || plantilla.versiones[0])
    let elegida = d.capas.length ? d.capas.length - 1 : -1
    let imagenes = new Map()
    const sucio = () => { S.sucio = true }

    // --- versión ---
    const zonaVersion = el('div')
    function dibujarVersion() {
      zonaVersion.textContent = ''
      const opciones = plantilla.versiones.map((x) => [x.id, td(x.nombre) + (x.id === plantilla.actual ? ' ' + t('(en uso)') : '')])
      const sel = selector(opciones, versionId, async (id) => {
        if (S.sucio && !(await confirmar(t('¿Cambiar de versión?'), t('Los cambios que no guardaste se pierden.'), t('Cambiar'), true))) {
          sel.value = versionId
          return
        }
        versionId = id
        d = clonar(plantilla.versiones.find((x) => x.id === id))
        elegida = d.capas.length ? d.capas.length - 1 : -1
        S.sucio = false
        todo()
      })
      const botones = el('div', { class: 'botones', style: { flexWrap: 'wrap' } })
      if (versionId !== plantilla.actual) {
        botones.appendChild(el('button', {
          type: 'button', class: 'boton chico principal',
          onclick: async () => {
            if (S.sucio && !(await confirmar(t('Hay cambios sin guardar'), t('Primero guardá, o se usa la versión como estaba guardada.'), t('Usar igual')))) return
            const ok = await cambiarYGuardar((c) => { const p = c.plantillas.find((x) => x.id === plantilla.id); if (p) p.actual = versionId }, t('Ahora los comandos usan esta versión'))
            if (ok) { recargarPlantilla(); dibujarVersion() }
          },
        }, t('Usar esta versión')))
      }
      botones.appendChild(el('button', {
        type: 'button', class: 'boton chico',
        onclick: async () => {
          const actual = plantilla.versiones.find((x) => x.id === versionId)
          const nombre = await pedirTexto(t('Nombre de la versión'), t('Nombre'), actual.nombre)
          if (!nombre) return
          const ok = await cambiarYGuardar((c) => { const p = c.plantillas.find((x) => x.id === plantilla.id); const q = p && p.versiones.find((x) => x.id === versionId); if (q) q.nombre = nombre.slice(0, 40) }, t('Nombre cambiado'))
          if (ok) { recargarPlantilla(); d.nombre = nombre.slice(0, 40); dibujarVersion() }
        },
      }, t('Renombrar')))
      if (plantilla.versiones.length > 1) {
        botones.appendChild(el('button', {
          type: 'button', class: 'boton chico peligro',
          onclick: async () => {
            const actual = plantilla.versiones.find((x) => x.id === versionId)
            if (!(await confirmar(t('¿Borrar la versión «{0}»?', td(actual.nombre)), t('No se puede deshacer.'), t('Borrar'), true))) return
            const ok = await cambiarYGuardar((c) => {
              const p = c.plantillas.find((x) => x.id === plantilla.id)
              if (!p) return
              p.versiones = p.versiones.filter((x) => x.id !== versionId)
              if (p.actual === versionId) p.actual = p.versiones[0].id
            }, t('Versión borrada'))
            if (ok) {
              recargarPlantilla()
              versionId = plantilla.actual
              d = clonar(plantilla.versiones.find((x) => x.id === versionId))
              elegida = d.capas.length - 1
              S.sucio = false
              todo()
            }
          },
        }, t('Borrar versión')))
      }
      agregarHijos(zonaVersion, [campo(t('Versión'), sel, t('Podés guardar distintas versiones y elegir cuál usan los comandos.')), botones])
    }
    function recargarPlantilla() {
      const p = S.config.plantillas.find((x) => x.id === plantilla.id)
      if (p) plantilla = clonar(p)
    }

    // --- lienzo ---
    const lienzo = el('canvas', { 'aria-label': t('Vista previa del efecto') })
    const ctx = lienzo.getContext('2d')
    const caja = el('div', { class: 'lienzo-caja' }, lienzo, el('span', { class: 'lienzo-pista' }, t('Arrastrá para mover · dos dedos: tamaño y giro')))
    function redibujar() {
      const foto = base()
      const clave = anchoDe(foto) + 'x' + altoDe(foto)
      if (lienzo.dataset.foto !== clave) {
        ajustarLienzo(lienzo, foto)
        lienzo.dataset.foto = clave
      }
      dibujar(ctx, foto, d, imagenes)
    }
    function cargarYRedibujar() {
      redibujar()
      imagenesDe(d).then((m) => { imagenes = m; redibujar() })
    }

    // tocar y arrastrar
    const dedos = new Map()
    let gesto = null
    const punto = (e) => {
      const r = lienzo.getBoundingClientRect()
      return { x: ((e.clientX - r.left) / r.width) * lienzo.width, y: ((e.clientY - r.top) / r.height) * lienzo.height }
    }
    function capaEn(p) {
      const W = lienzo.width
      const H = lienzo.height
      for (let i = d.capas.length - 1; i >= 0; i--) {
        const c = d.capas[i]
        if (c.tipo === 'color') continue
        const m = medidas(c, W, H, imagenes)
        if (!m) continue
        const a = (-c.rotacion * Math.PI) / 180
        const dx = p.x - c.x * W
        const dy = p.y - c.y * H
        const lx = dx * Math.cos(a) - dy * Math.sin(a)
        const ly = dx * Math.sin(a) + dy * Math.cos(a)
        if (Math.abs(lx) <= m.w / 2 && Math.abs(ly) <= m.h / 2) return i
      }
      return -1
    }
    function empezarGesto() {
      const c = d.capas[elegida]
      if (!c || c.tipo === 'color') { gesto = null; return }
      const ps = [...dedos.values()]
      if (ps.length === 1) gesto = { tipo: 'mover', desde: ps[0], x: c.x, y: c.y }
      else if (ps.length >= 2) {
        gesto = {
          tipo: 'pellizco',
          distancia: Math.hypot(ps[1].x - ps[0].x, ps[1].y - ps[0].y) || 1,
          angulo: Math.atan2(ps[1].y - ps[0].y, ps[1].x - ps[0].x),
          ancho: c.ancho, alto: c.alto, tamano: c.tamano, rotacion: c.rotacion,
        }
      }
    }
    lienzo.addEventListener('pointerdown', (e) => {
      e.preventDefault()
      lienzo.setPointerCapture(e.pointerId)
      const p = punto(e)
      dedos.set(e.pointerId, p)
      if (dedos.size === 1) {
        const i = capaEn(p)
        if (i >= 0 && i !== elegida) {
          elegida = i
          dibujarCapas()
          dibujarControles()
        }
      }
      empezarGesto()
    })
    lienzo.addEventListener('pointermove', (e) => {
      if (!dedos.has(e.pointerId) || !gesto) return
      dedos.set(e.pointerId, punto(e))
      const c = d.capas[elegida]
      if (!c) return
      const ps = [...dedos.values()]
      if (gesto.tipo === 'mover' && ps.length === 1) {
        c.x = Math.max(-1, Math.min(2, gesto.x + (ps[0].x - gesto.desde.x) / lienzo.width))
        c.y = Math.max(-1, Math.min(2, gesto.y + (ps[0].y - gesto.desde.y) / lienzo.height))
      } else if (gesto.tipo === 'pellizco' && ps.length >= 2) {
        const f = Math.hypot(ps[1].x - ps[0].x, ps[1].y - ps[0].y) / gesto.distancia
        const giro = ((Math.atan2(ps[1].y - ps[0].y, ps[1].x - ps[0].x) - gesto.angulo) * 180) / Math.PI
        if (c.tipo === 'imagen') {
          c.ancho = Math.max(0.02, Math.min(4, gesto.ancho * f))
          c.alto = Math.max(0.02, Math.min(4, gesto.alto * f))
        } else c.tamano = Math.max(0.02, Math.min(0.6, gesto.tamano * f))
        let r = gesto.rotacion + giro
        while (r > 180) r -= 360
        while (r < -180) r += 360
        c.rotacion = Math.round(r)
      }
      sucio()
      redibujar()
    })
    const soltar = (e) => {
      if (!dedos.has(e.pointerId)) return
      dedos.delete(e.pointerId)
      const habiaGesto = !!gesto
      empezarGesto()
      if (habiaGesto && dedos.size === 0) dibujarControles()
    }
    lienzo.addEventListener('pointerup', soltar)
    lienzo.addEventListener('pointercancel', soltar)

    const cambiarFoto = el('button', { type: 'button', class: 'boton chico' }, t('Cambiar foto de prueba'))
    cambiarFoto.addEventListener('click', async () => {
      const opcion = await dialogo({
        titulo: t('Foto de prueba'),
        texto: t('Es solo para ver cómo queda. El bot usa la foto de cada persona.'),
        botones: [{ texto: t('La de ejemplo'), valor: 'ejemplo' }, { texto: t('Elegir del teléfono'), valor: 'telefono', clase: 'principal' }],
      })
      if (opcion === 'ejemplo') fotoBase = fotoEjemplo()
      else if (opcion === 'telefono') {
        const archivo = await elegirArchivo('image/*')
        if (!archivo) return
        try {
          fotoBase = await cargarImagen(await achicarImagen(archivo, 1024, 'image/jpeg'))
        } catch (e) {
          aviso(t('No se pudo abrir esa foto.'), true)
          return
        }
      } else return
      lienzo.dataset.foto = ''
      redibujar()
    })
    const real = el('button', { type: 'button', class: 'boton chico' }, icono('ojo'), t('Vista previa real'))
    real.addEventListener('click', async () => {
      real.disabled = true
      const foto = base()
      const c = document.createElement('canvas')
      ajustarLienzo(c, foto, 512)
      c.getContext('2d').drawImage(foto, 0, 0, c.width, c.height)
      const r = await api('POST', '/vista-previa', { version: { filtros: d.filtros, capas: d.capas }, foto: c.toDataURL('image/jpeg', 0.9).split(',')[1] })
      real.disabled = false
      if (r.estado === 200 && r.datos.imagen) {
        const src = String(r.datos.imagen).startsWith('data:') ? r.datos.imagen : 'data:image/jpeg;base64,' + r.datos.imagen
        dialogo({ titulo: t('Así lo manda el bot'), contenido: el('img', { src, alt: t('Vista previa real'), class: 'vista-real' }), botones: [{ texto: t('Cerrar'), valor: null, clase: 'principal' }] })
      } else if (r.estado === 503 || r.estado === 0) {
        alerta(t('No se puede ahora'), t('Para la vista previa real el bot tiene que estar conectado. La de arriba igual muestra cómo va a quedar.'))
      } else aviso(mensajeDe(r), true)
    })

    // --- capas ---
    const listaCapas = el('div')
    const botonesAgregar = el('div', { class: 'botones', style: { marginTop: '8px' } })
    function textoCapa(c) {
      if (c.tipo === 'texto') return c.texto.replace(/\n/g, ' ')
      if (c.tipo === 'color') return c.color
      const m = datosDeMedio(c.medio)
      return (m && m.nombre) || c.medio.replace(/^(med|rec):/, '')
    }
    function dibujarCapas() {
      listaCapas.textContent = ''
      if (!d.capas.length) listaCapas.appendChild(el('p', { class: 'ayuda' }, t('Todavía no hay nada encima de la foto. Agregá una imagen, un texto o un color.')))
      for (let i = d.capas.length - 1; i >= 0; i--) {
        const c = d.capas[i]
        const muestra = el('span', { class: 'muestra' })
        if (c.tipo === 'color') muestra.style.background = c.color
        else if (c.tipo === 'texto') { muestra.textContent = 'T'; muestra.style.color = c.color; muestra.style.background = c.borde || 'var(--resalte)' }
        else urlMedio(c.medio).then((u) => { if (u) muestra.style.backgroundImage = 'url("' + u + '")' })
        const subir = el('button', { type: 'button', class: 'icono-boton', 'aria-label': t('Poner más arriba'), disabled: i === d.capas.length - 1 }, icono('arriba'))
        subir.addEventListener('click', () => mover(i, 1))
        const bajar = el('button', { type: 'button', class: 'icono-boton', 'aria-label': t('Poner más abajo'), disabled: i === 0 }, icono('abajo'))
        bajar.addEventListener('click', () => mover(i, -1))
        const borrar = el('button', { type: 'button', class: 'icono-boton', 'aria-label': t('Quitar capa') }, icono('basura'))
        borrar.addEventListener('click', async () => {
          if (!(await confirmar(t('¿Quitar esta capa?'), t(NOMBRE_CAPA[c.tipo]) + ': ' + textoCapa(c), t('Quitar'), true))) return
          d.capas.splice(i, 1)
          elegida = Math.min(elegida, d.capas.length - 1)
          sucio()
          dibujarCapas()
          dibujarControles()
          redibujar()
        })
        const cuerpo = el('div', { class: 'cuerpo' }, el('div', { class: 'nombre' }, t(NOMBRE_CAPA[c.tipo])), el('div', { class: 'desc' }, textoCapa(c) + ' · ' + pct(c.opacidad)))
        cuerpo.addEventListener('click', () => { elegida = i; dibujarCapas(); dibujarControles() })
        listaCapas.appendChild(el('div', { class: 'capa-fila' + (i === elegida ? ' elegida' : '') }, muestra, cuerpo, subir, bajar, borrar))
      }
      botonesAgregar.textContent = ''
      const lleno = d.capas.length >= MAX_CAPAS
      for (const [tipo, texto] of [['imagen', 'Imagen'], ['texto', 'Texto'], ['color', 'Color']]) {
        botonesAgregar.appendChild(el('button', { type: 'button', class: 'boton chico', disabled: lleno, onclick: () => agregar(tipo) }, icono('mas'), t(texto)))
      }
      if (lleno) listaCapas.appendChild(el('p', { class: 'ayuda' }, t('Llegaste al máximo de {0} capas.', MAX_CAPAS)))
    }
    function mover(i, paso) {
      const j = i + paso
      if (j < 0 || j >= d.capas.length) return
      const [c] = d.capas.splice(i, 1)
      d.capas.splice(j, 0, c)
      if (elegida === i) elegida = j
      else if (elegida === j) elegida = i
      sucio()
      dibujarCapas()
      redibujar()
    }
    async function agregar(tipo) {
      const id = 'c' + Date.now().toString(36)
      let capa
      if (tipo === 'imagen') {
        const medio = await elegirMedio(t('Elegí la imagen para poner encima'))
        if (!medio) return
        capa = { id, tipo: 'imagen', medio, x: 0.5, y: 0.5, ancho: 0.6, alto: 0.6, estirar: false, rotacion: 0, opacidad: 1, espejo: false }
      } else if (tipo === 'texto') {
        const escrito = await pedirTexto(t('Texto'), t('Qué dice'), '', t('Después lo podés mover y cambiar de color.'))
        if (!escrito) return
        capa = { id, tipo: 'texto', texto: escrito, x: 0.5, y: 0.85, tamano: 0.12, color: '#ffffff', borde: '#000000', rotacion: 0, opacidad: 1 }
      } else {
        capa = { id, tipo: 'color', color: '#ff4fa3', x: 0.5, y: 0.5, rotacion: 0, opacidad: 0.3 }
      }
      d.capas.push(capa)
      elegida = d.capas.length - 1
      sucio()
      dibujarCapas()
      dibujarControles()
      cargarYRedibujar()
    }

    // --- controles de la capa elegida ---
    const controles = el('section', { class: 'tarjeta' })
    function dibujarControles() {
      controles.textContent = ''
      const c = d.capas[elegida]
      if (!c) {
        controles.classList.add('oculto')
        return
      }
      controles.classList.remove('oculto')
      const cambio = () => { sucio(); redibujar() }
      const cambioLista = () => { sucio(); redibujar(); dibujarCapas() }
      controles.appendChild(el('h2', null, t('Capa elegida: {0}', t(NOMBRE_CAPA[c.tipo]))))
      const opacidad = deslizador(t('Opacidad'), { min: 0, max: 100, valor: Math.round(c.opacidad * 100), formato: (x) => x + ' %', alCambiar: (x) => { c.opacidad = x / 100; cambio() }, alSoltar: () => dibujarCapas() })
      const posicion = [
        deslizador(t('Posición: izquierda ↔ derecha'), { min: -50, max: 150, valor: Math.round(c.x * 100), formato: (x) => x + ' %', alCambiar: (x) => { c.x = x / 100; cambio() } }),
        deslizador(t('Posición: arriba ↕ abajo'), { min: -50, max: 150, valor: Math.round(c.y * 100), formato: (x) => x + ' %', alCambiar: (x) => { c.y = x / 100; cambio() } }),
      ]
      const rotacion = deslizador(t('Girar'), { min: -180, max: 180, valor: Math.round(c.rotacion), formato: (x) => x + '°', alCambiar: (x) => { c.rotacion = x; cambio() } })
      if (c.tipo === 'imagen') {
        const zonaTamano = el('div')
        const dibujarTamano = () => {
          zonaTamano.textContent = ''
          if (c.estirar) {
            zonaTamano.appendChild(deslizador(t('Ancho'), { min: 2, max: 200, valor: Math.round(c.ancho * 100), formato: (x) => x + ' %', alCambiar: (x) => { c.ancho = x / 100; cambio() } }))
            zonaTamano.appendChild(deslizador(t('Alto'), { min: 2, max: 200, valor: Math.round(c.alto * 100), formato: (x) => x + ' %', alCambiar: (x) => { c.alto = x / 100; cambio() } }))
          } else {
            zonaTamano.appendChild(deslizador(t('Tamaño'), { min: 2, max: 200, valor: Math.round(c.ancho * 100), formato: (x) => x + ' %', alCambiar: (x) => { c.ancho = x / 100; cambio() } }))
          }
        }
        dibujarTamano()
        const cubrir = el('button', { type: 'button', class: 'boton chico', style: { marginTop: '10px' } }, t('Que cubra toda la foto'))
        cubrir.addEventListener('click', () => {
          Object.assign(c, { x: 0.5, y: 0.5, ancho: 1, alto: 1, estirar: true, rotacion: 0 })
          sucio()
          dibujarControles()
          redibujar()
        })
        agregarHijos(controles, [
          campo(t('Imagen'), selectorMedio(c.medio, (id) => { c.medio = id; sucio(); dibujarCapas(); cargarYRedibujar() }, { sinQuitar: true })),
          opacidad,
          cubrir,
          zonaTamano,
          fila({ nombre: t('Estirar'), desc: t('Elegir ancho y alto por separado (se puede deformar).'), control: interruptor(c.estirar, (si) => { c.estirar = si; if (si) c.alto = c.alto || c.ancho; dibujarTamano(); cambio() }, t('Estirar')) }),
          posicion,
          rotacion,
          fila({ nombre: t('Espejo'), desc: t('Darla vuelta de izquierda a derecha.'), control: interruptor(c.espejo, (si) => { c.espejo = si; cambio() }, t('Espejo')) }),
        ])
      } else if (c.tipo === 'texto') {
        const color = el('input', { type: 'color', value: c.color, 'aria-label': t('Color de la letra') })
        color.addEventListener('input', () => { c.color = color.value; cambioLista() })
        const colorBorde = el('input', { type: 'color', value: c.borde || '#000000', 'aria-label': t('Color del borde'), disabled: !c.borde })
        colorBorde.addEventListener('input', () => { c.borde = colorBorde.value; cambioLista() })
        agregarHijos(controles, [
          campo(t('Qué dice'), area(c.texto, (x) => { c.texto = x.slice(0, 200) || ' '; cambioLista() }, t('Tu texto'), 200), t('Podés usar varios renglones.')),
          deslizador(t('Tamaño de letra'), { min: 2, max: 60, valor: Math.round(c.tamano * 100), formato: (x) => x + ' %', alCambiar: (x) => { c.tamano = x / 100; cambio() } }),
          fila({ nombre: t('Color de la letra'), control: color }),
          fila({ nombre: t('Borde'), desc: t('Una línea alrededor de las letras para que se lean mejor.'), control: interruptor(!!c.borde, (si) => { c.borde = si ? colorBorde.value || '#000000' : ''; colorBorde.disabled = !si; cambioLista() }, t('Borde')) }),
          fila({ nombre: t('Color del borde'), control: colorBorde }),
          opacidad,
          posicion,
          rotacion,
        ])
      } else {
        const color = el('input', { type: 'color', value: c.color, 'aria-label': t('Color') })
        color.addEventListener('input', () => { c.color = color.value; cambioLista() })
        agregarHijos(controles, [
          el('p', { class: 'ayuda' }, t('Pinta toda la foto con un color. Con poca opacidad le da un tono.')),
          fila({ nombre: t('Color'), control: color }),
          opacidad,
        ])
      }
    }

    // --- filtros ---
    const zonaFiltros = el('div')
    function dibujarFiltros() {
      zonaFiltros.textContent = ''
      const f = d.filtros
      const cambio = () => { sucio(); redibujar() }
      const porc = (clave, etiqueta, min, max) => deslizador(t(etiqueta), { min, max, valor: Math.round(f[clave] * 100), formato: (x) => x + ' %', alCambiar: (x) => { f[clave] = x / 100; cambio() } })
      agregarHijos(zonaFiltros, [
        porc('brillo', 'Brillo', 20, 200),
        porc('contraste', 'Contraste', 20, 200),
        porc('saturacion', 'Colores (saturación)', 0, 300),
        deslizador(t('Tono'), { min: -180, max: 180, valor: f.tono, formato: (x) => x + '°', alCambiar: (x) => { f.tono = x; cambio() } }),
        deslizador(t('Desenfoque'), { min: 0, max: 20, valor: f.desenfoque, alCambiar: (x) => { f.desenfoque = x; cambio() } }),
        fila({ nombre: t('Blanco y negro'), control: interruptor(f.gris, (si) => { f.gris = si; cambio() }, t('Blanco y negro')) }),
        fila({ nombre: t('Sepia (foto vieja)'), control: interruptor(f.sepia, (si) => { f.sepia = si; cambio() }, t('Sepia')) }),
        fila({ nombre: t('Invertir colores'), control: interruptor(f.invertir, (si) => { f.invertir = si; cambio() }, t('Invertir colores')) }),
        el('button', { type: 'button', class: 'boton chico', style: { marginTop: '8px' }, onclick: () => { d.filtros = filtrosNeutros(); sucio(); dibujarFiltros(); redibujar() } }, t('Quitar filtros')),
      ])
    }

    // --- guardar ---
    async function guardarVersion(nueva) {
      let nombre = null
      if (nueva) {
        nombre = await pedirTexto(t('Versión nueva'), t('Nombre'), t('Versión {0}', plantilla.versiones.length + 1))
        if (!nombre) return false
      }
      const c = clonar(S.config)
      const p = c.plantillas.find((x) => x.id === plantilla.id)
      if (!p) {
        await alerta(t('Ese efecto ya no existe'), t('Puede que lo hayan borrado.'))
        return false
      }
      const v2 = clonar(d)
      v2.fecha = new Date().toISOString()
      if (nueva) {
        v2.id = 'v' + Date.now().toString(36)
        v2.nombre = nombre.slice(0, 40)
        p.versiones.push(v2)
        p.actual = v2.id
      } else {
        const i = p.versiones.findIndex((x) => x.id === versionId)
        if (i >= 0) p.versiones[i] = v2
        else p.versiones.push(v2)
      }
      if (p.versiones.length > 20) {
        await alerta(t('Demasiadas versiones'), t('Un efecto puede tener hasta 20 versiones. Borrá alguna vieja.'))
        return false
      }
      const ok = await guardar(c, nueva ? t('Guardada como versión nueva. Ahora los comandos usan esta.') : t('Efecto guardado'))
      if (ok) {
        S.sucio = false
        recargarPlantilla()
        versionId = v2.id
        d = clonar(plantilla.versiones.find((x) => x.id === versionId) || v2)
        dibujarVersion()
      }
      return ok
    }

    const botonGuardar = el('button', { type: 'button', class: 'boton principal', onclick: () => guardarVersion(false) }, t('Guardar'))
    const botonNueva = el('button', { type: 'button', class: 'boton', onclick: () => guardarVersion(true) }, t('Guardar como versión nueva'))
    const botonComando = el('button', {
      type: 'button', class: 'boton',
      onclick: async () => {
        if (S.sucio) {
          if (!(await confirmar(t('Primero hay que guardar'), t('Guardo el efecto y después creamos el comando.'), t('Guardar')))) return
          if (!(await guardarVersion(false))) return
        }
        ir('comando', {
          nuevo: nuevoPersonalizado('efecto', {
            descripcion: t('Le pone el efecto «{0}» a una foto.', plantilla.nombre),
            efecto: { plantilla: plantilla.id, origen: 'auto', salida: 'imagen', texto: '', fija: '' },
          }),
        })
      },
    }, t('Crear un comando con este efecto'))
    const botonRenombrar = el('button', {
      type: 'button', class: 'boton',
      onclick: async () => {
        const nombre = await pedirTexto(t('Nombre del efecto'), t('Nombre'), td(plantilla.nombre))
        if (!nombre) return
        const ok = await cambiarYGuardar((c) => { const p = c.plantillas.find((x) => x.id === plantilla.id); if (p) p.nombre = nombre.slice(0, 40) }, t('Nombre cambiado'))
        if (ok) { recargarPlantilla(); $('#titulo').textContent = plantilla.nombre }
      },
    }, t('Cambiar el nombre del efecto'))
    const botonBorrar = el('button', {
      type: 'button', class: 'boton peligro',
      onclick: async () => {
        const usos = S.config.personalizados.filter((c) => c.tipo === 'efecto' && c.efecto.plantilla === plantilla.id).map((c) => '/' + c.nombre)
        if (usos.length) {
          await alerta(t('Este efecto se está usando'), t('Primero cambiá de efecto o borrá estos comandos:'), usos)
          return
        }
        if (!(await confirmar(t('¿Borrar el efecto «{0}»?', td(plantilla.nombre)), t('Se borran todas sus versiones. No se puede deshacer.'), t('Borrar'), true))) return
        const ok = await cambiarYGuardar((c) => { c.plantillas = c.plantillas.filter((x) => x.id !== plantilla.id) }, t('Efecto borrado'))
        if (ok) { S.sucio = false; volver() }
      },
    }, icono('basura'), t('Borrar efecto'))

    function todo() {
      dibujarVersion()
      dibujarCapas()
      dibujarControles()
      dibujarFiltros()
      cargarYRedibujar()
    }

    agregarHijos(v, [
      tarjeta(null, null, zonaVersion),
      caja,
      el('div', { class: 'botones', style: { margin: '8px 0 12px' } }, cambiarFoto, real),
      tarjeta(t('Capas'), t('Lo que va encima de la foto. Las de más arriba en la lista quedan encima. Tocá una para cambiarla.'), listaCapas, botonesAgregar),
      controles,
      tarjeta(t('Filtros de la foto'), t('Cambian la foto de abajo, no las capas.'), zonaFiltros),
      botonGuardar, botonNueva, botonComando, botonRenombrar, botonBorrar,
    ])
    todo()
  }

  return { dibujar, miniatura, filtrosNeutros, dibujarEditor, fotoEjemplo, filtroCss }
})()
