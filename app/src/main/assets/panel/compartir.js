// Exportar e importar configuraciones con sus imágenes (archivos «.boticaria»). Panel → Ajustes.
//
// Se carga después de panel.js y usa sus piezas (api, dialogo, tarjeta, casilla, S…).
// Los archivos no pasan por la página: la app los guarda y los abre con el selector del sistema
// (Botica.guardarArchivo / Botica.elegirArchivo) y se los pasa directo al guardián, que los arma y
// los revisa con el mismo esquema que la configuración (termux/bot/paquete.js y config.js).
'use strict'

;(function () {
  // ---------- traducciones de esta parte ----------
  // español -> [inglés EE. UU., alemán, pirata] (como en idiomas.js)
  const D = {
    "Exportar e importar": ["Export and import", "Exportieren und importieren", "Cargar y descargar el barco"],
    "Guardá tus comandos propios, efectos, respuestas e interacciones en un archivo «.boticaria», con sus imágenes y GIF adentro. Sirve para pasárselos a otra persona o para tener una copia.": ["Save your own commands, effects, replies and interactions in a “.boticaria” file, with their images and GIFs inside. Use it to share them with someone else or to keep a backup.", "Speichere deine eigenen Befehle, Effekte, Antworten und Interaktionen in einer „.boticaria“-Datei, mit ihren Bildern und GIFs darin. So kannst du sie weitergeben oder eine Sicherung haben.", "Guardá tus comandos propios, efectos, respuestas e interacciones en un cofre «.boticaria», con sus imágenes y GIF adentro. Sirve para pasárselos a otro pirata o para tener una copia del botín."],
    "Exportar todo": ["Export everything", "Alles exportieren", "Llevarse todo el botín"],
    "Exportar algunos": ["Export some", "Einige exportieren", "Llevarse algunos"],
    "Importar": ["Import", "Importieren", "Subir a bordo"],
    "Esta versión de la app todavía no puede guardar ni abrir archivos. Actualizala.": ["This version of the app can't save or open files yet. Please update it.", "Diese App-Version kann noch keine Dateien speichern oder öffnen. Aktualisiere sie.", "Este barco todavía no sabe guardar ni abrir cofres. Actualizá la app, marinero."],
    "Mirando qué va…": ["Checking what's included…", "Prüfe, was dabei ist…", "Contando el botín…"],
    "Armando el archivo…": ["Building the file…", "Datei wird erstellt…", "Llenando el cofre…"],
    "Leyendo el archivo…": ["Reading the file…", "Datei wird gelesen…", "Abriendo el cofre…"],
    "Importando…": ["Importing…", "Importiere…", "Subiendo el botín a bordo…"],
    "Qué va en el archivo": ["What goes in the file", "Was in die Datei kommt", "Qué va en el cofre"],
    "Qué trae el archivo": ["What's in the file", "Was die Datei enthält", "Qué trae el cofre"],
    "Comandos: {0}": ["Commands: {0}", "Befehle: {0}", "Comandos: {0}"],
    "Efectos: {0}": ["Effects: {0}", "Effekte: {0}", "Efectos: {0}"],
    "Respuestas automáticas: {0}": ["Auto replies: {0}", "Automatische Antworten: {0}", "Respuestas automáticas: {0}"],
    "Interacciones: {0}": ["Interactions: {0}", "Interaktionen: {0}", "Interacciones: {0}"],
    "{0} (lo usa un comando)": ["{0} (used by a command)", "{0} (von einem Befehl benutzt)", "{0} (lo usa un comando)"],
    "{0} imágenes o GIF · {1}": ["{0} images or GIFs · {1}", "{0} Bilder oder GIFs · {1}", "{0} imágenes o GIF · {1}"],
    "Una imagen o GIF · {0}": ["One image or GIF · {0}", "Ein Bild oder GIF · {0}", "Una imagen o GIF · {0}"],
    "Una cosa ya la tenés igual: se deja como está.": ["You already have one identical thing: it stays as it is.", "Eines hast du schon genauso: Es bleibt, wie es ist.", "Un tesoro ya lo tenés igual: queda como está."],
    "Sin imágenes · {0}": ["No images · {0}", "Keine Bilder · {0}", "Sin imágenes · {0}"],
    "Toda la configuración: ajustes, módulos, comandos del bot, buscador, personas y grupos.": ["The whole configuration: settings, modules, bot commands, search, people and groups.", "Die ganze Konfiguration: Einstellungen, Module, Bot-Befehle, Suche, Personen und Gruppen.", "Todo el barco: ajustes, módulos, comandos del bot, buscador, tripulación y grupos."],
    "Lleva los números de dueños, administradores y grupos: pasalo solo a alguien de confianza.": ["It includes the numbers of owners, admins and groups: only share it with someone you trust.", "Sie enthält die Nummern von Besitzern, Admins und Gruppen: gib sie nur an Leute, denen du vertraust.", "Lleva los números del capitán, la tripulación y los grupos: pasalo solo a un pirata de confianza."],
    "Pesa mucho ({0}): puede tardar, y WhatsApp o el correo quizás no lo dejen mandar.": ["It's big ({0}): it may take a while, and WhatsApp or email might not let you send it.", "Sie ist groß ({0}): Das kann dauern, und WhatsApp oder E-Mail lassen sie vielleicht nicht durch.", "Pesa mucho ({0}): puede tardar, y quizás no entre en ningún bote."],
    "Es demasiado para un solo archivo ({0}). Exportá menos cosas juntas.": ["That's too much for one file ({0}). Export fewer things at once.", "Das ist zu viel für eine Datei ({0}). Exportiere weniger auf einmal.", "Es demasiado para un solo cofre ({0}). Llevate menos cosas juntas."],
    "{0} imágenes ya no están en la galería: el archivo va sin ellas.": ["{0} images are no longer in the gallery: the file won't include them.", "{0} Bilder sind nicht mehr in der Galerie: Die Datei kommt ohne sie.", "{0} imágenes ya no están en la bodega: el cofre va sin ellas."],
    "Llevar también los colores de la app": ["Also include the app colors", "Auch die App-Farben mitnehmen", "Llevar también los colores del barco"],
    "Guardar archivo": ["Save file", "Datei speichern", "Guardar el cofre"],
    "Archivo guardado": ["File saved", "Datei gespeichert", "¡Cofre guardado!"],
    "Archivo guardado: {0}": ["File saved: {0}", "Datei gespeichert: {0}", "Cofre guardado: {0}"],
    "No se pudo exportar": ["Couldn't export", "Export nicht möglich", "No se pudo llenar el cofre"],
    "No se pudo importar": ["Couldn't import", "Import nicht möglich", "No se pudo subir el botín"],
    "Elegí qué exportar": ["Choose what to export", "Wähle, was exportiert wird", "Elegí qué botín llevarte"],
    "Lo que necesitan viene solo: un comando de efecto se lleva su efecto, y todo se lleva sus imágenes.": ["What they need comes along: an effect command takes its effect, and everything takes its images.", "Was gebraucht wird, kommt automatisch mit: Ein Effekt-Befehl nimmt seinen Effekt mit, und alles nimmt seine Bilder mit.", "Lo que hace falta viene solo: un comando de efecto se lleva su efecto, y todo se lleva sus imágenes."],
    "Comandos propios": ["Own commands", "Eigene Befehle", "Comandos propios"],
    "Efectos": ["Effects", "Effekte", "Efectos"],
    "Respuestas automáticas": ["Auto replies", "Automatische Antworten", "Respuestas automáticas"],
    "Interacciones": ["Interactions", "Interaktionen", "Interacciones"],
    "Todos": ["All", "Alle", "Todos"],
    "Ninguno": ["None", "Keine", "Ninguno"],
    "Se lleva el efecto «{0}»": ["Takes the effect “{0}” along", "Nimmt den Effekt „{0}“ mit", "Se lleva el efecto «{0}»"],
    "Siguiente": ["Next", "Weiter", "Seguir navegando"],
    "Marcá al menos una cosa.": ["Tick at least one thing.", "Wähle mindestens etwas aus.", "Marcá al menos un tesoro."],
    "No hay nada para exportar todavía.": ["There's nothing to export yet.", "Es gibt noch nichts zu exportieren.", "Todavía no hay botín para llevarse."],
    "Ese archivo no es de la boticaria.": ["That file isn't from la boticaria.", "Diese Datei ist nicht von la boticaria.", "Ese cofre no es de la boticaria."],
    "El archivo está dañado: no dice de qué versión es.": ["The file is damaged: it doesn't say which version it is.", "Die Datei ist beschädigt: Sie sagt nicht, welche Version sie ist.", "El cofre está roto: no dice de qué versión es."],
    "El archivo es de una boticaria más nueva. Actualizá la app y probá de nuevo.": ["The file comes from a newer boticaria. Update the app and try again.", "Die Datei stammt von einer neueren boticaria. Aktualisiere die App und versuch es nochmal.", "El cofre es de una boticaria más nueva. Actualizá la app y probá de nuevo."],
    "El archivo está dañado: no trae nada para importar.": ["The file is damaged: there's nothing to import.", "Die Datei ist beschädigt: Es gibt nichts zu importieren.", "El cofre está roto: no trae nada."],
    "El archivo está dañado: falta la configuración.": ["The file is damaged: the configuration is missing.", "Die Datei ist beschädigt: Die Konfiguration fehlt.", "El cofre está roto: falta la configuración."],
    "El archivo no trae comandos, efectos ni respuestas que se puedan usar.": ["The file has no commands, effects or replies that can be used.", "Die Datei enthält keine nutzbaren Befehle, Effekte oder Antworten.", "El cofre no trae comandos, efectos ni respuestas que sirvan."],
    "Este archivo no trae una configuración completa para reemplazar la tuya.": ["This file doesn't have a full configuration to replace yours.", "Diese Datei enthält keine vollständige Konfiguration, die deine ersetzen könnte.", "Este cofre no trae un barco completo para cambiar el tuyo."],
    "Se perdió el archivo elegido. Elegilo de nuevo.": ["The chosen file was lost. Choose it again.", "Die gewählte Datei ist verloren gegangen. Wähle sie nochmal.", "El cofre se cayó al agua. Elegilo de nuevo."],
    "Es demasiado para un solo archivo (más de 32 MB). Exportá menos cosas juntas.": ["That's too much for one file (over 32 MB). Export fewer things at once.", "Das ist zu viel für eine Datei (über 32 MB). Exportiere weniger auf einmal.", "Es demasiado para un solo cofre (más de 32 MB). Llevate menos cosas juntas."],
    "Hecho con la boticaria {0}": ["Made with la boticaria {0}", "Erstellt mit la boticaria {0}", "Hecho con la boticaria {0}"],
    "Una configuración completa.": ["A full configuration.", "Eine vollständige Konfiguration.", "Un barco completo."],
    "Personas: {0} dueños, {1} administradores, {2} bloqueados. Grupos: {3}.": ["People: {0} owners, {1} admins, {2} blocked. Groups: {3}.", "Personen: {0} Besitzer, {1} Admins, {2} gesperrt. Gruppen: {3}.", "Tripulación: {0} capitanes, {1} oficiales, {2} en la plancha. Grupos: {3}.", ],
    "Trae los colores de la app.": ["It includes app colors.", "Sie enthält App-Farben.", "Trae los colores del barco."],
    "{0} cosas ya las tenés iguales: se dejan como están.": ["You already have {0} identical things: they stay as they are.", "{0} Dinge hast du schon genauso: Sie bleiben, wie sie sind.", "{0} tesoros ya los tenés iguales: quedan como están."],
    "{0} imágenes no vienen en el archivo: lo que las usa queda sin ellas.": ["{0} images aren't in the file: whatever uses them goes without.", "{0} Bilder sind nicht in der Datei: Was sie nutzt, bleibt ohne.", "{0} imágenes no vienen en el cofre: lo que las usa queda sin ellas."],
    "{0} cosas del archivo no se entienden y se dejan afuera.": ["{0} things in the file can't be read and are left out.", "{0} Dinge in der Datei sind unlesbar und werden weggelassen.", "{0} cosas del cofre no se entienden y quedan afuera."],
    "Qué hacer": ["What to do", "Was tun", "Qué hacemos"],
    "Sumar a lo que tengo": ["Add to what I have", "Zu meinem hinzufügen", "Sumar a mi botín"],
    "Reemplazar todo": ["Replace everything", "Alles ersetzen", "Cambiar todo el barco"],
    "Pisa tu configuración entera con la del archivo. Se guarda una copia de la tuya en el teléfono, por las dudas.": ["Overwrites your whole configuration with the file's. A copy of yours is kept on the phone, just in case.", "Überschreibt deine ganze Konfiguration mit der aus der Datei. Eine Kopie deiner bleibt sicherheitshalber auf dem Handy.", "Cambia tu barco entero por el del cofre. Se guarda una copia del tuyo en el teléfono, por las dudas."],
    "Traer también personas y grupos": ["Also bring people and groups", "Auch Personen und Gruppen übernehmen", "Traer también la tripulación y los grupos"],
    "Dueños, administradores, bloqueados y ajustes de cada grupo. Solo si el archivo es tuyo: un dueño puede manejar todo el bot.": ["Owners, admins, blocked people and each group's settings. Only if the file is yours: an owner can control the whole bot.", "Besitzer, Admins, Gesperrte und die Einstellungen jeder Gruppe. Nur wenn die Datei von dir ist: Ein Besitzer kann den ganzen Bot steuern.", "Capitanes, oficiales, los de la plancha y los ajustes de cada grupo. Solo si el cofre es tuyo: un capitán maneja todo el barco."],
    "Usar también los colores de la app": ["Also use the app colors", "Auch die App-Farben verwenden", "Pintar el barco con esos colores"],
    "Ya tenés algo con el mismo nombre": ["You already have something with the same name", "Du hast schon etwas mit demselben Namen", "Ya tenés algo con el mismo nombre"],
    "Comando /{0}": ["Command /{0}", "Befehl /{0}", "Comando /{0}"],
    "Efecto «{0}»": ["Effect “{0}”", "Effekt „{0}“", "Efecto «{0}»"],
    "Respuesta «{0}»": ["Reply “{0}”", "Antwort „{0}“", "Respuesta «{0}»"],
    "Reemplazar": ["Replace", "Ersetzen", "Cambiar"],
    "Los dos": ["Keep both", "Beide", "Los dos"],
    "No traer": ["Skip", "Nicht übernehmen", "Dejarlo"],
    "Se va a llamar /{0}.": ["It will be called /{0}.", "Er heißt dann /{0}.", "Se va a llamar /{0}."],
    "Se va a llamar «{0}».": ["It will be called “{0}”.", "Er heißt dann „{0}“.", "Se va a llamar «{0}»."],
    "/{0} es un comando del bot: solo se puede traer con otro nombre.": ["/{0} is a bot command: it can only come in with another name.", "/{0} ist ein Bot-Befehl: Er kann nur mit anderem Namen kommen.", "/{0} es un comando del barco: solo puede subir con otro nombre."],
    "¿Reemplazar toda tu configuración?": ["Replace your whole configuration?", "Deine ganze Konfiguration ersetzen?", "¿Cambiar todo tu barco?"],
    "Tus comandos propios, efectos, respuestas y ajustes quedan como los del archivo. Se guarda una copia de los de ahora en el teléfono.": ["Your own commands, effects, replies and settings will be the file's. A copy of the current ones is kept on the phone.", "Deine eigenen Befehle, Effekte, Antworten und Einstellungen werden wie in der Datei. Eine Kopie der jetzigen bleibt auf dem Handy.", "Tus comandos, efectos, respuestas y ajustes quedan como los del cofre. Se guarda una copia de los de ahora en el teléfono."],
    "Listo: importado": ["Done: imported", "Fertig: importiert", "¡Botín a bordo!"],
    "Nuevos: {0}": ["New: {0}", "Neu: {0}", "Nuevos: {0}"],
    "Reemplazados: {0}": ["Replaced: {0}", "Ersetzt: {0}", "Cambiados: {0}"],
    "Con otro nombre: {0}": ["With another name: {0}", "Mit anderem Namen: {0}", "Con otro nombre: {0}"],
    "No se trajeron: {0}": ["Not brought in: {0}", "Nicht übernommen: {0}", "Quedaron en el muelle: {0}"],
    "{0} imágenes nuevas en la galería.": ["{0} new images in the gallery.", "{0} neue Bilder in der Galerie.", "{0} imágenes nuevas en la bodega."],
    "{0} imágenes no vinieron.": ["{0} images didn't come.", "{0} Bilder kamen nicht mit.", "{0} imágenes se perdieron en el mar."],
    "No entraron porque les falta algo:": ["Left out because something is missing:", "Nicht übernommen, weil etwas fehlt:", "No subieron porque les falta algo:"],
    "No había nada nuevo: ya tenías todo igual.": ["Nothing new: you already had everything the same.", "Nichts Neues: Du hattest schon alles genauso.", "Nada nuevo: ya tenías todo el botín igual."],
    "Toda la configuración quedó como la del archivo.": ["The whole configuration is now the file's.", "Die ganze Konfiguration ist jetzt wie in der Datei.", "Todo el barco quedó como el del cofre."],
    "Los colores de la app cambiaron. La pantalla principal los muestra la próxima vez que se abra.": ["The app colors changed. The main screen shows them next time it opens.", "Die App-Farben wurden geändert. Der Startbildschirm zeigt sie beim nächsten Öffnen.", "El barco cambió de colores. La pantalla principal los muestra la próxima vez que se abra."],
    "No se pudieron poner los colores del archivo.": ["Couldn't apply the file's colors.", "Die Farben aus der Datei konnten nicht übernommen werden.", "No se pudieron pintar los colores del cofre."],
    "Se importó una configuración completa desde un archivo.": ["A full configuration was imported from a file.", "Eine vollständige Konfiguration wurde aus einer Datei importiert.", "Se subió un barco completo desde un cofre."],
    "Se importó desde un archivo: {0}.": ["Imported from a file: {0}.", "Aus einer Datei importiert: {0}.", "Se subió desde un cofre: {0}."],
  }
  const PATRONES = ['Se importó desde un archivo: {0}.']
  if (window.Idiomas && window.Idiomas.sumar) window.Idiomas.sumar(D, PATRONES)

  // ---------- hablar con la app ----------

  const hayArchivos = () => !!(window.Botica && typeof window.Botica.guardarArchivo === 'function' && typeof window.Botica.elegirArchivo === 'function')

  let numero = 0
  /** Como api(), pero con los métodos de archivos y sin límite de tiempo (el selector puede quedar abierto). */
  function puente(metodo, ...args) {
    return new Promise((resolver) => {
      const id = 'archivo' + ++numero
      pendientes.set(id, { resolver, reloj: null }) // boticaRespuesta (panel.js) lo resuelve
      try {
        window.Botica[metodo](id, ...args)
      } catch (e) {
        pendientes.delete(id)
        resolver({ estado: 0, datos: { error: 'puente', mensaje: 'No se pudo hablar con la app.' } })
      }
    })
  }

  function temaDeLaApp() {
    try {
      const x = window.Botica && typeof window.Botica.temaParaExportar === 'function' ? window.Botica.temaParaExportar() : ''
      return x ? JSON.parse(x) : null
    } catch (e) {
      return null
    }
  }

  const peso = (b) => (b >= 1048576 ? (b / 1048576).toFixed(1).replace('.0', '') + ' MB' : Math.max(1, Math.round(b / 1024)) + ' KB')
  const unir = (lista) => lista.join(', ')
  const cuantasImagenes = (n, bytes) => (n > 1 ? t('{0} imágenes o GIF · {1}', n, peso(bytes)) : n === 1 ? t('Una imagen o GIF · {0}', peso(bytes)) : t('Sin imágenes · {0}', peso(bytes)))

  /** Un cartel de «esperá» mientras tarda algo (devuelve cómo cerrarlo). */
  function esperando(texto) {
    let cerrar = () => {}
    dialogo({ contenido: (c) => { cerrar = c; return el('div', { class: 'cargando' }, el('div', { class: 'ruedita' }), texto) } })
    return () => cerrar(null)
  }

  // ---------- exportar ----------

  async function exportar(pedido) {
    const listo = esperando(t('Mirando qué va…'))
    const r = await api('POST', '/exportar/resumen', pedido)
    listo()
    if (r.estado !== 200 || !r.datos.resumen) return alerta(t('No se pudo exportar'), mensajeDe(r))
    const res = r.datos.resumen
    if (res.demasiado) return alerta(t('No se pudo exportar'), t('Es demasiado para un solo archivo ({0}). Exportá menos cosas juntas.', peso(res.bytes)))

    const lista = []
    if (res.todo) lista.push(t('Toda la configuración: ajustes, módulos, comandos del bot, buscador, personas y grupos.'))
    if (res.comandos.length) lista.push(t('Comandos: {0}', unir(res.comandos.map((c) => '/' + c.nombre))))
    if (res.efectos.length) lista.push(t('Efectos: {0}', unir(res.efectos.map((e) => (e.arrastrado ? t('{0} (lo usa un comando)', td(e.nombre)) : td(e.nombre))))))
    if (res.respuestas.length) lista.push(t('Respuestas automáticas: {0}', unir(res.respuestas.map((x) => x.nombre))))
    if (res.interacciones.length) lista.push(t('Interacciones: {0}', unir(res.interacciones.map((c) => '/' + c.nombre))))
    lista.push(cuantasImagenes(res.medios, res.bytes))

    const tema = temaDeLaApp()
    let conTema = !!res.todo
    const caja = el('div', null,
      el('ul', null, lista.map((x) => el('li', null, x))),
      res.faltan ? el('p', null, t('{0} imágenes ya no están en la galería: el archivo va sin ellas.', res.faltan)) : null,
      res.pesado ? el('p', { style: { color: 'var(--ambar)' } }, t('Pesa mucho ({0}): puede tardar, y WhatsApp o el correo quizás no lo dejen mandar.', peso(res.bytes))) : null,
      res.todo ? el('p', null, t('Lleva los números de dueños, administradores y grupos: pasalo solo a alguien de confianza.')) : null,
      tema ? casilla(t('Llevar también los colores de la app'), conTema, (si) => { conTema = si }) : null)
    const ok = await dialogo({
      titulo: t('Qué va en el archivo'),
      contenido: caja,
      botones: [{ texto: t('Cancelar'), valor: null }, { texto: t('Guardar archivo'), valor: 'ok', clase: 'principal' }],
    })
    if (ok !== 'ok') return
    const cerrar = esperando(t('Armando el archivo…'))
    const g = await puente('guardarArchivo', r.datos.nombre || 'la-boticaria.boticaria', '/exportar', JSON.stringify({ ...pedido, tema: conTema && tema ? tema : null }))
    cerrar()
    if (g.datos.cancelado) return
    if (g.estado === 200 && g.datos.ok) return aviso(g.datos.nombre ? t('Archivo guardado: {0}', g.datos.nombre) : t('Archivo guardado'))
    await alerta(t('No se pudo exportar'), mensajeDe(g))
  }

  async function elegirQueExportar() {
    const c = S.config
    const grupos = [
      { clave: 'personalizados', titulo: t('Comandos propios'), items: c.personalizados.filter((p) => p.tipo !== 'interaccion').map((p) => ({ id: p.id, nombre: '/' + p.nombre, desc: p.tipo === 'efecto' && p.efecto.plantilla ? efectoDe(p.efecto.plantilla) : td(p.descripcion) })) },
      { clave: 'plantillas', titulo: t('Efectos'), items: c.plantillas.map((p) => ({ id: p.id, nombre: td(p.nombre) })) },
      { clave: 'respuestas', titulo: t('Respuestas automáticas'), items: c.respuestas.map((r) => ({ id: r.id, nombre: r.nombre })) },
      { clave: 'personalizados', titulo: t('Interacciones'), items: c.personalizados.filter((p) => p.tipo === 'interaccion').map((p) => ({ id: p.id, nombre: '/' + p.nombre, desc: td(p.descripcion) })) },
    ].filter((g) => g.items.length)
    if (!grupos.length) return alerta(t('Exportar algunos'), t('No hay nada para exportar todavía.'))
    const elegidos = { personalizados: new Set(), plantillas: new Set(), respuestas: new Set() }
    const caja = el('div', null, el('p', null, t('Lo que necesitan viene solo: un comando de efecto se lleva su efecto, y todo se lleva sus imágenes.')))
    for (const g of grupos) {
      const casillas = []
      const marcarTodos = (si) => {
        for (const x of casillas) {
          x.checked = si
          x.dispatchEvent(new Event('change'))
        }
      }
      caja.appendChild(el('div', { class: 'titulo-seccion', style: { display: 'flex', alignItems: 'center', gap: '8px', margin: '14px 0 4px' } },
        el('span', { style: { flex: '1' } }, g.titulo),
        el('button', { type: 'button', class: 'boton chico', onclick: () => marcarTodos(true) }, t('Todos')),
        el('button', { type: 'button', class: 'boton chico', onclick: () => marcarTodos(false) }, t('Ninguno'))))
      for (const it of g.items) {
        const c2 = casilla(it.nombre, false, (si) => { if (si) elegidos[g.clave].add(it.id); else elegidos[g.clave].delete(it.id) }, it.desc || null)
        casillas.push(c2.querySelector('input'))
        caja.appendChild(c2)
      }
    }
    const ok = await dialogo({
      titulo: t('Elegí qué exportar'),
      contenido: caja,
      botones: [{ texto: t('Cancelar'), valor: null }, { texto: t('Siguiente'), valor: 'ok', clase: 'principal' }],
    })
    if (ok !== 'ok') return
    const seleccion = { personalizados: [...elegidos.personalizados], plantillas: [...elegidos.plantillas], respuestas: [...elegidos.respuestas] }
    if (!seleccion.personalizados.length && !seleccion.plantillas.length && !seleccion.respuestas.length) return aviso(t('Marcá al menos una cosa.'), true)
    await exportar({ seleccion })
  }

  function efectoDe(id) {
    const p = S.config.plantillas.find((x) => x.id === id)
    return p ? t('Se lleva el efecto «{0}»', td(p.nombre)) : ''
  }

  // ---------- importar ----------

  function textoConflicto(x) {
    if (x.clase === 'personalizado') return t('Comando /{0}', x.nombre)
    if (x.clase === 'plantilla') return t('Efecto «{0}»', td(x.nombre))
    return t('Respuesta «{0}»', x.nombre)
  }

  async function importar() {
    const r = await puente('elegirArchivo', '/importar/revisar')
    if (r.datos.cancelado) return
    if (r.estado !== 200 || !r.datos.ficha) {
      const mensaje = r.datos.error === 'datos' ? t('Ese archivo no es de la boticaria.') : mensajeDe(r)
      return alerta(t('No se pudo importar'), mensaje)
    }
    const { ficha, resumen: res, tema } = r.datos

    const lista = []
    if (res.tipo === 'todo') lista.push(t('Una configuración completa.'))
    if (res.comandos.length) lista.push(t('Comandos: {0}', unir(res.comandos.map((c) => '/' + c.nombre))))
    if (res.efectos.length) lista.push(t('Efectos: {0}', unir(res.efectos.map((e) => td(e.nombre)))))
    if (res.respuestas.length) lista.push(t('Respuestas automáticas: {0}', unir(res.respuestas.map((x) => x.nombre))))
    if (res.interacciones.length) lista.push(t('Interacciones: {0}', unir(res.interacciones.map((c) => '/' + c.nombre))))
    lista.push(cuantasImagenes(res.medios, res.bytes))
    if (res.personas) lista.push(t('Personas: {0} dueños, {1} administradores, {2} bloqueados. Grupos: {3}.', res.personas.duenos, res.personas.admins, res.personas.bloqueados, res.personas.grupos))
    if (res.tema) lista.push(t('Trae los colores de la app.'))

    let modo = 'sumar'
    let personas = false
    let usarTema = res.tipo === 'todo'
    const decisiones = {}
    const caja = el('div', null,
      res.app ? el('p', null, t('Hecho con la boticaria {0}', res.app)) : null,
      el('ul', null, lista.map((x) => el('li', null, x))),
      res.iguales ? el('p', null, res.iguales === 1 ? t('Una cosa ya la tenés igual: se deja como está.') : t('{0} cosas ya las tenés iguales: se dejan como están.', res.iguales)) : null,
      res.faltanMedios ? el('p', { style: { color: 'var(--ambar)' } }, t('{0} imágenes no vienen en el archivo: lo que las usa queda sin ellas.', res.faltanMedios)) : null,
      res.descartados ? el('p', { style: { color: 'var(--ambar)' } }, t('{0} cosas del archivo no se entienden y se dejan afuera.', res.descartados)) : null)

    // choques: qué hacer con cada uno
    const choques = el('div', null)
    if (res.conflictos.length) {
      choques.appendChild(el('div', { class: 'titulo-seccion', style: { margin: '14px 0 4px' } }, t('Ya tenés algo con el mismo nombre')))
      for (const x of res.conflictos) {
        decisiones[x.clave] = x.reemplazable ? 'reemplazar' : 'ambos'
        const nota = el('small', { class: 'ayuda', style: { display: 'block' } })
        const explicar = () => {
          const d = decisiones[x.clave]
          nota.textContent = d === 'ambos' ? (x.clase === 'personalizado' ? t('Se va a llamar /{0}.', x.nuevoNombre) : t('Se va a llamar «{0}».', x.nuevoNombre)) : ''
          if (x.deBot && d === 'ambos') nota.textContent = t('/{0} es un comando del bot: solo se puede traer con otro nombre.', x.nombre) + ' ' + nota.textContent
        }
        const opciones = (x.reemplazable ? [['reemplazar', t('Reemplazar')]] : []).concat([['ambos', t('Los dos')], ['saltar', t('No traer')]])
        choques.appendChild(el('div', { class: 'campo' }, el('span', null, textoConflicto(x)), segmentos(opciones, decisiones[x.clave], (v) => { decisiones[x.clave] = v; explicar() }), nota))
        explicar()
      }
    }

    // archivo completo: sumar o reemplazar todo
    if (res.tipo === 'todo') {
      const detalle = el('div', { class: 'oculto' },
        el('p', null, t('Pisa tu configuración entera con la del archivo. Se guarda una copia de la tuya en el teléfono, por las dudas.')),
        casilla(t('Traer también personas y grupos'), false, (si) => { personas = si }, t('Dueños, administradores, bloqueados y ajustes de cada grupo. Solo si el archivo es tuyo: un dueño puede manejar todo el bot.')))
      caja.appendChild(el('div', { class: 'campo' }, el('span', null, t('Qué hacer')),
        segmentos([['sumar', t('Sumar a lo que tengo')], ['reemplazar', t('Reemplazar todo')]], modo, (v) => {
          modo = v
          detalle.classList.toggle('oculto', v !== 'reemplazar')
          choques.classList.toggle('oculto', v === 'reemplazar')
        })))
      caja.appendChild(detalle)
    }
    caja.appendChild(choques)
    const hayTema = !!(tema && window.Botica && typeof window.Botica.importarTema === 'function')
    if (hayTema) caja.appendChild(casilla(t('Usar también los colores de la app'), usarTema, (si) => { usarTema = si }))

    const ok = await dialogo({
      titulo: t('Qué trae el archivo'),
      contenido: caja,
      botones: [{ texto: t('Cancelar'), valor: null }, { texto: t('Importar'), valor: 'ok', clase: 'principal' }],
    })
    if (ok !== 'ok') return
    if (modo === 'reemplazar' && !(await confirmar(t('¿Reemplazar toda tu configuración?'), t('Tus comandos propios, efectos, respuestas y ajustes quedan como los del archivo. Se guarda una copia de los de ahora en el teléfono.'), t('Reemplazar'), true))) return

    const cerrar = esperando(t('Importando…'))
    const i = await api('POST', '/importar', { ficha, modo, decisiones, personas })
    cerrar()
    if (i.estado !== 200 || !i.datos.config) {
      return alerta(t('No se pudo importar'), mensajeDe(i), (i.datos.problemas || []).slice(1).map(tx))
    }
    S.config = i.datos.config
    cacheMedios.clear()
    await cargarMedios()

    let temaPuesto = null
    if (hayTema && usarTema) {
      try {
        temaPuesto = window.Botica.importarTema(JSON.stringify(tema)) === true
      } catch (e) {
        temaPuesto = false
      }
      if (temaPuesto && window.Idiomas) window.Idiomas.aplicar()
    }

    const inf = i.datos.informe || {}
    const renglones = []
    if (modo === 'reemplazar') renglones.push(t('Toda la configuración quedó como la del archivo.'))
    else {
      if ((inf.agregados || []).length) renglones.push(t('Nuevos: {0}', unir(inf.agregados.map(td))))
      if ((inf.reemplazados || []).length) renglones.push(t('Reemplazados: {0}', unir(inf.reemplazados.map(td))))
      if ((inf.renombrados || []).length) renglones.push(t('Con otro nombre: {0}', unir(inf.renombrados.map((x) => td(x.de) + ' → ' + x.a))))
      if ((inf.saltados || []).length) renglones.push(t('No se trajeron: {0}', unir(inf.saltados.map(td))))
      if (!renglones.length && !(inf.conProblemas || []).length) renglones.push(t('No había nada nuevo: ya tenías todo igual.'))
    }
    if (inf.medios) renglones.push(t('{0} imágenes nuevas en la galería.', inf.medios))
    if (inf.faltanMedios) renglones.push(t('{0} imágenes no vinieron.', inf.faltanMedios))
    if (temaPuesto === true) renglones.push(t('Los colores de la app cambiaron. La pantalla principal los muestra la próxima vez que se abra.'))
    if (temaPuesto === false) renglones.push(t('No se pudieron poner los colores del archivo.'))
    if ((inf.conProblemas || []).length) {
      renglones.push(t('No entraron porque les falta algo:'))
      renglones.push(...inf.conProblemas.map(tx))
    }
    await alerta(t('Listo: importado'), null, renglones)
    refrescar()
  }

  // ---------- la tarjeta de Ajustes ----------

  function tarjetaCompartir() {
    const puede = hayArchivos()
    const boton = (texto, ic, clase, accion) => {
      const b = el('button', { type: 'button', class: 'boton ' + clase, disabled: !puede }, icono(ic), texto)
      b.addEventListener('click', async () => {
        if (b.dataset.ocupado) return
        b.dataset.ocupado = '1'
        try {
          await accion()
        } catch (e) {
          console.error(e)
          aviso(t('Algo salió mal. Probá de nuevo.'), true)
        }
        delete b.dataset.ocupado
      })
      return b
    }
    return tarjeta(t('Exportar e importar'),
      t('Guardá tus comandos propios, efectos, respuestas e interacciones en un archivo «.boticaria», con sus imágenes y GIF adentro. Sirve para pasárselos a otra persona o para tener una copia.'),
      puede ? null : el('p', { class: 'ayuda', style: { color: 'var(--ambar)' } }, t('Esta versión de la app todavía no puede guardar ni abrir archivos. Actualizala.')),
      el('div', { class: 'botones', style: { flexWrap: 'wrap' } },
        boton(t('Exportar todo'), 'abajo', 'principal', () => exportar({ todo: true })),
        boton(t('Exportar algunos'), 'abajo', '', elegirQueExportar)),
      el('div', { class: 'botones', style: { marginTop: '8px' } }, boton(t('Importar'), 'subir', '', importar)))
  }

  window.Compartir = { tarjeta: tarjetaCompartir, exportar, importar, elegirQueExportar }
})()
