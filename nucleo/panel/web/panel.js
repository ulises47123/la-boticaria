/* La boticaria · panel de control (1.2.0). Un solo archivo, sin frameworks ni recursos remotos.
 *  1. Utilidades: crear nodos, avisos, diálogos, copiar, segmentos, interruptores
 *  2. API: pedir() central, clave ?clave=, archivos protegidos (blob), descargas, guardarDelMotor (puente de la app)
 *  3. Estado global, sondeo de /estado y barra de carga
 *  4. Inicio: vincular (código y QR), encender/apagar, desvincular
 *  5. Comandos: pausa, reacciones, prefijos, administradores, básicos
 *     5b. Juegos y economía, funciones avanzadas
 *     5c. Comandos propios: biblioteca de imágenes y GIF, comandos, exportar e importar
 *     5d. Mensaje de ayuda (.ayuda): ajustes, banner, textos, tipografías y vista previa en vivo
 *  6. IA: asistente, claves, prompts, memoria y límites, probar
 *  7. Más: ajustes avanzados, actualización, recordatorios, cuenta de X, respaldo completo (exportar, analizar, importar), registro, versión, puente Android (window.Botica)
 *  8. Navegación y arranque
 * Regla: el texto que viene del servidor se pone SIEMPRE con textContent (nunca innerHTML).
 * Sin sintaxis nueva (ni encadenamiento opcional ni coalescencia nula, ni \p{...}) para WebView de Android viejos.
 */
(function () {
  'use strict';

  const SESION_VENCIDA = 'Sesión del panel vencida: volvé a abrir la app';
  const SONDEO_MS = 3000;
  const QR_MS = 2000;
  const LOTE_SUBIDA = 10;                       // contrato: máximo 10 archivos por petición
  const COMODINES = ['nombre', 'objetivo', 'grupo', 'bot'];
  const CATEGORIAS = { basicos: 'Básicos', juegos: 'Juegos', economia: 'Economía', grupo: 'Grupo', avanzadas: 'Avanzadas' };
  const CATEGORIAS_EN_SUBPANTALLA = ['juegos', 'economia', 'grupo', 'avanzadas'];

  // ============ 1. Utilidades ============

  const $ = (sel, raiz) => (raiz || document).querySelector(sel);

  // el(tag, props, ...hijos): los strings van como texto; props con nombre de propiedad del DOM se asignan como propiedad
  function el(tag, props, ...hijos) {
    const nodo = document.createElement(tag);
    if (props) {
      for (const [k, v] of Object.entries(props)) {
        if (v === undefined || v === null || v === false) continue;
        if (k === 'class') nodo.className = v;
        else if (k === 'on') { for (const [ev, fn] of Object.entries(v)) nodo.addEventListener(ev, fn); }
        else if (k === 'dataset') Object.assign(nodo.dataset, v);
        else if (k in nodo) nodo[k] = v;
        else nodo.setAttribute(k, v === true ? '' : String(v));
      }
    }
    for (const h of hijos.flat()) {
      if (h === undefined || h === null || h === false) continue;
      nodo.append(h instanceof Node ? h : document.createTextNode(String(h)));
    }
    return nodo;
  }

  class ErrorPanel extends Error {
    constructor(mensaje, status) { super(mensaje); this.status = status || 0; }
  }

  // Aviso flotante accesible (aria-live en #avisos)
  function aviso(texto, esError) {
    const caja = $('#avisos');
    const nodo = el('div', { class: 'aviso' + (esError ? ' error' : '') }, texto);
    caja.append(nodo);
    while (caja.children.length > 3) caja.firstElementChild.remove();
    setTimeout(() => {
      nodo.classList.add('saliendo');
      setTimeout(() => nodo.remove(), 220);
    }, esError ? 5000 : 2600);
  }

  // Diálogo propio con <dialog>. cuerpo: nodo o función(cerrar) -> nodo.
  // acciones: [{texto, clase, alPulsar}]. alPulsar puede lanzar error (se muestra y el diálogo queda abierto)
  // o devolver false (queda abierto). Cualquier otro valor cierra y se resuelve con ese valor.
  // Cancelar (o Esc) resuelve null.
  function dialogo({ titulo, cuerpo, acciones = [] }) {
    return new Promise((resolver) => {
      let resuelto = false;
      let dlg = null;
      const fin = (valor) => {
        if (!resuelto) { resuelto = true; resolver(valor); }
        if (dlg && dlg.open) dlg.close();
      };
      const error = el('p', { class: 'error-form', role: 'alert', hidden: true });
      const pie = el('div', { class: 'botones' });
      const botonesAccion = [];
      const cancelar = el('button', { type: 'button', class: 'boton' }, 'Cancelar');
      cancelar.addEventListener('click', () => fin(null));
      pie.append(cancelar);
      for (const a of acciones) {
        const b = el('button', { type: 'button', class: a.clase || 'boton principal' }, a.texto);
        b.addEventListener('click', async () => {
          botonesAccion.forEach((x) => { x.disabled = true; });
          error.hidden = true;
          try {
            const v = a.alPulsar ? await a.alPulsar() : true;
            if (v === false) { /* se queda abierto */ } else fin(v === undefined ? true : v);
          } catch (e) {
            error.textContent = e.message || 'No se pudo completar.';
            error.hidden = false;
          }
          botonesAccion.forEach((x) => { x.disabled = false; });
        });
        botonesAccion.push(b);
        pie.append(b);
      }
      const contenido = typeof cuerpo === 'function' ? cuerpo(fin) : cuerpo;
      dlg = el('dialog', { class: 'dialogo' }, el('h2', {}, titulo), contenido, error, pie);
      dlg.addEventListener('close', () => {
        dlg.remove();
        if (!resuelto) { resuelto = true; resolver(null); }
      });
      document.body.append(dlg);
      dlg.showModal();
      const primero = dlg.querySelector('input, textarea, select');
      (primero || botonesAccion[0] || cancelar).focus();
    });
  }

  function confirmar(titulo, texto, textoOk, peligro) {
    return dialogo({
      titulo,
      cuerpo: el('p', { class: 'ayuda' }, texto),
      acciones: [{ texto: textoOk, clase: peligro ? 'boton peligro lleno' : 'boton principal', alPulsar: async () => true }],
    }).then((v) => v === true);
  }

  async function copiarTexto(texto) {
    try { await navigator.clipboard.writeText(texto); return true; } catch (e) { /* sigue con el plan B */ }
    const ta = el('textarea', { value: texto, readonly: true });
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.append(ta);
    ta.select();
    let ok = false;
    try { ok = document.execCommand('copy'); } catch (e) { ok = false; }
    ta.remove();
    return ok;
  }

  // Segmentos (una opción elegida). opciones: [[valor, texto]]. Los valores son texto (no booleanos).
  function segmentos(opciones, valor, alElegir) {
    const grupo = el('div', { class: 'segmentos', role: 'group' });
    for (const [v, texto] of opciones) {
      const b = el('button', { type: 'button', 'aria-pressed': String(v === valor), dataset: { valor: v } }, texto);
      b.addEventListener('click', () => {
        for (const x of grupo.children) x.setAttribute('aria-pressed', String(x.dataset.valor === v));
        alElegir(v);
      });
      grupo.append(b);
    }
    return grupo;
  }

  // Interruptor on/off. alCambiar(nuevoValor) devuelve promesa; si falla se revierte.
  function interruptor(valor, etiqueta, alCambiar) {
    let ocupado = false;
    const b = el('button', { type: 'button', class: 'interruptor', role: 'switch', 'aria-checked': String(!!valor), 'aria-label': etiqueta });
    b.addEventListener('click', async () => {
      if (ocupado) return;
      ocupado = true;
      const nuevo = b.getAttribute('aria-checked') !== 'true';
      b.setAttribute('aria-checked', String(nuevo));
      try {
        await alCambiar(nuevo);
      } catch (e) {
        b.setAttribute('aria-checked', String(!nuevo));
        aviso(e.message, true);
      } finally {
        ocupado = false;
      }
    });
    return b;
  }

  // Fila con texto a la izquierda y interruptor a la derecha
  function filaSwitch(etiqueta, texto, valor, alCambiar) {
    return el('div', { class: 'interruptor-fila fila-form' },
      el('div', { class: 'cuerpo' },
        el('div', { class: 'nombre' }, etiqueta),
        texto ? el('div', { class: 'desc ayuda' }, texto) : null),
      interruptor(!!valor, etiqueta, alCambiar));
  }

  // Campo con etiqueta visible (el input va dentro del label)
  function campo(texto, control, ayuda) {
    return el('label', { class: 'campo' },
      el('span', { class: 'campo-etiqueta' }, texto),
      control,
      ayuda ? el('small', { class: 'campo-ayuda' }, ayuda) : null);
  }

  function titulo(texto) { return el('h2', { class: 'titulo-seccion' }, texto); }

  // Encabezado de una pantalla hija: botón Volver + título
  function cabeceraSub(texto, volverA) {
    return el('div', { class: 'cabecera-sub' },
      el('button', { type: 'button', class: 'boton chico volver', on: { click: () => mostrar(volverA) } }, '← Volver'),
      el('h2', { class: 'titulo-sub' }, texto));
  }

  function cargando(texto) {
    return el('div', { class: 'cargando', role: 'status' }, el('span', { class: 'ruedita', 'aria-hidden': 'true' }), texto || 'Cargando…');
  }

  function errorCaja(e, reintentar) {
    const caja = el('div', { class: 'error-caja', role: 'alert' }, el('p', {}, e.message || 'Algo salió mal.'));
    if (reintentar) caja.append(el('button', { type: 'button', class: 'boton chico', on: { click: reintentar } }, 'Reintentar'));
    return caja;
  }

  // Tamaño legible: 900 B, 340 KB, 4,8 MB
  function tamano(bytes) {
    const n = Number(bytes) || 0;
    if (n < 1024) return n + ' B';
    if (n < 1048576) return Math.round(n / 1024) + ' KB';
    return (n / 1048576).toFixed(1).replace('.', ',') + ' MB';
  }

  // ============ 2. API ============

  const API = { clave: '' };

  // Quita ?clave=XXXX de la URL y la guarda solo en memoria
  function tomarClaveDeUrl() {
    const u = new URL(location.href);
    const c = u.searchParams.get('clave');
    if (c !== null) {
      if (c) API.clave = c;
      u.searchParams.delete('clave');
      history.replaceState(null, '', u.pathname + u.search + u.hash);
    }
  }

  function sesionVencida() {
    const banda = $('#sesion-vencida');
    banda.textContent = SESION_VENCIDA;
    banda.hidden = false;
  }

  // Núcleo de todas las peticiones JSON o multipart. Devuelve el JSON (o null) o lanza ErrorPanel.
  async function pedir(metodo, ruta, cuerpo, formulario) {
    const cab = { Accept: 'application/json' };
    if (API.clave) cab['X-Clave'] = API.clave;
    const init = { method: metodo, headers: cab, credentials: 'same-origin', cache: 'no-store' };
    if (formulario) {
      init.body = formulario;            // el navegador pone el Content-Type con el boundary
    } else if (cuerpo !== undefined) {
      cab['Content-Type'] = 'application/json';
      init.body = JSON.stringify(cuerpo);
    }
    let res;
    try {
      res = await fetch(ruta, init);
    } catch (e) {
      throw new ErrorPanel('No hay conexión con el bot. Revisá que la app esté abierta.', 0);
    }
    const texto = await res.text();
    let datos = null;
    if (texto) { try { datos = JSON.parse(texto); } catch (e) { datos = null; } }
    if (res.status === 401) {
      sesionVencida();
      throw new ErrorPanel(SESION_VENCIDA, 401);
    }
    if (!res.ok) {
      throw new ErrorPanel((datos && datos.error) || ('El bot respondió con error ' + res.status + '.'), res.status);
    }
    $('#sesion-vencida').hidden = true;
    return datos;
  }

  // api(metodo, ruta, cuerpo): JSON en el cuerpo
  async function api(metodo, ruta, cuerpo) {
    return pedir(metodo, ruta, cuerpo, null);
  }

  // apiForm(ruta, formData): multipart (subidas e importación)
  async function apiForm(ruta, formulario) {
    return pedir('POST', ruta, undefined, formulario);
  }

  // Los <img>, <video> y descargas no mandan cabeceras: se piden con fetch y se usan como blob
  async function blobProtegido(ruta, textoFallo) {
    const cab = {};
    if (API.clave) cab['X-Clave'] = API.clave;
    let res;
    try {
      res = await fetch(ruta, { headers: cab, credentials: 'same-origin', cache: 'no-store' });
    } catch (e) {
      throw new ErrorPanel('No hay conexión con el bot.', 0);
    }
    if (res.status === 401) { sesionVencida(); throw new ErrorPanel(SESION_VENCIDA, 401); }
    if (!res.ok) throw new ErrorPanel(textoFallo || 'No se pudo cargar.', res.status);
    return URL.createObjectURL(await res.blob());
  }

  function imagenProtegida(ruta) {
    return blobProtegido(ruta, 'Todavía no hay QR.');
  }

  // Descarga un archivo (zip) con la clave en la cabecera
  async function descargarArchivo(ruta, nombreDefecto) {
    const cab = {};
    if (API.clave) cab['X-Clave'] = API.clave;
    let res;
    try {
      res = await fetch(ruta, { headers: cab, credentials: 'same-origin', cache: 'no-store' });
    } catch (e) {
      throw new ErrorPanel('No hay conexión con el bot.', 0);
    }
    if (res.status === 401) { sesionVencida(); throw new ErrorPanel(SESION_VENCIDA, 401); }
    if (!res.ok) {
      let msg = 'No se pudo exportar (error ' + res.status + ').';
      try { const d = JSON.parse(await res.text()); if (d && d.error) msg = d.error; } catch (e) { /* sin texto */ }
      throw new ErrorPanel(msg, res.status);
    }
    let nombre = nombreDefecto;
    const cd = res.headers.get('Content-Disposition') || '';
    const m = /filename="?([^";]+)"?/i.exec(cd);
    if (m) nombre = m[1];
    const url = URL.createObjectURL(await res.blob());
    const enlace = el('a', { href: url, download: nombre });
    document.body.append(enlace);
    enlace.click();
    enlace.remove();
    setTimeout(() => URL.revokeObjectURL(url), 30000);
  }

  // Respuesta de window.alGuardarDelMotor (la app la llama al terminar «Guardar como»)
  let esperaGuardar = null;   // función que resuelve la promesa de guardarDelMotor
  window.alGuardarDelMotor = function (ok, mensaje) {
    const resolver = esperaGuardar;
    esperaGuardar = null;
    if (resolver) resolver({ ok: !!ok, mensaje: mensaje || '' });
  };

  // Guarda un archivo del motor. Resuelve { ok, mensaje }: ok=false y mensaje vacío = cancelado (no es error).
  // Con la app: «Guardar como» nativo (Botica.guardarDelMotor). En un navegador: descarga normal, y los errores lanzan.
  // Si se llama de nuevo antes de que termine el anterior, el anterior queda cancelado.
  function guardarDelMotor(ruta, nombre) {
    if (window.Botica && typeof window.Botica.guardarDelMotor === 'function') {
      return new Promise((resolver) => {
        if (esperaGuardar) esperaGuardar({ ok: false, mensaje: '' });
        esperaGuardar = resolver;
        try {
          window.Botica.guardarDelMotor(ruta, nombre);
        } catch (e) {
          esperaGuardar = null;
          resolver({ ok: false, mensaje: 'No se pudo abrir «Guardar como» desde la app.' });
        }
      });
    }
    return descargarArchivo(ruta, nombre).then(() => ({ ok: true, mensaje: 'Descarga lista.' }));
  }

  // ============ 3. Estado global, sondeo y barra de carga ============

  let estado = null;     // { valor, cuenta, renovaciones, version, fase, progreso, pausado, preparando }
  let ajustes = null;    // última respuesta de /ajustes
  let propios = null;    // última respuesta de /propios
  let vistaActual = null;
  let generacion = 0;    // para descartar respuestas de pantallas que ya no están
  const ui = { inicio: null, responder: null, qr: null, qrTimer: null, pausa: null, erroresSubida: null };
  const IA = { datos: null, sub: 'claves', nodoSub: null, nodoClaves: null, nodoPrompts: null, nodoPromptChat: null };
  const SUBS = [['claves', 'Claves'], ['prompts', 'Prompts'], ['memoria', 'Memoria'], ['probar', 'Probar']];
  const BLOBS = [];      // URLs de blob de miniaturas (se liberan al cambiar de pantalla)
  const MINI = {};       // id -> promesa de la URL de blob

  const TEXTO_ESTADO = {
    conectado: ['Conectado a WhatsApp', 'verde'],
    desconectado: ['Desconectado', ''],
    esperando_qr: ['Esperando que escanees el QR', 'ambar'],
    esperando_codigo: ['Esperando el código en tu celular', 'ambar'],
  };
  const CHIP = {
    conectado: ['CONECTADO', 'verde'],
    desconectado: ['DESCONECTADO', ''],
    esperando_qr: ['ESPERANDO QR', 'ambar'],
    esperando_codigo: ['ESPERANDO CÓDIGO', 'ambar'],
  };
  const CHIP_FASE = {
    preparando: ['PREPARANDO', 'ambar'],
    conectando: ['CONECTANDO', 'ambar'],
    sincronizando: ['SINCRONIZANDO', 'ambar'],
  };
  const TEXTO_FASE = {
    preparando: 'Preparando el entorno de Android…',
    conectando: 'Conectando con WhatsApp…',
    sincronizando: 'Sincronizando mensajes…',
  };

  function pintarChip(texto, clase) {
    const chip = $('#chip-estado');
    chip.textContent = texto;
    chip.className = 'chip-estado' + (clase ? ' ' + clase : '');
  }

  // Barra de carga: solo mientras el motor prepara, conecta o sincroniza
  function pintarBarra() {
    const caja = $('#barra-carga');
    if (!caja || !estado) return;
    const enCurso = estado.preparando || !!TEXTO_FASE[estado.fase];
    if (!enCurso) { caja.hidden = true; return; }
    const hayNumero = estado.progreso >= 0 && estado.progreso <= 100;
    const texto = TEXTO_FASE[estado.fase] || TEXTO_FASE.preparando;
    $('#barra-texto').textContent = texto + (hayNumero ? ' ' + estado.progreso + ' %' : '');
    const pista = $('#barra-pista');
    pista.classList.toggle('indeterminada', !hayNumero);
    $('#barra-relleno').style.width = hayNumero ? estado.progreso + '%' : '';
    caja.hidden = false;
  }

  // Guarda el estado sin tocar la vista
  function guardarEstado(e) {
    e = e || {};
    estado = {
      valor: e.estado || 'desconectado',
      cuenta: e.cuenta ? String(e.cuenta) : '',
      renovaciones: Number(e.renovaciones_qr) || 0,
      version: e.version ? String(e.version) : (estado && estado.version) || '',
      fase: typeof e.fase === 'string' ? e.fase : '',
      progreso: typeof e.progreso === 'number' ? e.progreso : -1,
      pausado: !!e.pausado,
      preparando: !!e.preparando,
    };
    const [texto, clase] = CHIP_FASE[estado.fase] || CHIP[estado.valor] || ['ESTADO ' + estado.valor.toUpperCase(), 'ambar'];
    pintarChip(texto, clase);
    pintarBarra();
  }

  // Guarda el estado y reacciona: si cambia si hay cuenta vinculada, se rehace Inicio; si no, solo se actualiza
  function aplicarEstado(e) {
    const teniaCuenta = !!(estado && estado.cuenta);
    const pausadoAntes = estado ? estado.pausado : null;
    guardarEstado(e);
    if (vistaActual === 'inicio') {
      if (teniaCuenta !== !!estado.cuenta) mostrar('inicio');
      else actualizarInicio();
    }
    if (ui.pausa && ui.pausa.nodo.isConnected && pausadoAntes !== estado.pausado) pintarPausa();
  }

  async function refrescarEstado() {
    aplicarEstado(await api('GET', '/estado'));
  }

  let sondeando = false;
  async function sondear() {
    if (sondeando || document.hidden) return;
    sondeando = true;
    try {
      aplicarEstado(await api('GET', '/estado'));
    } catch (e) {
      if (e.status !== 401) pintarChip('SIN CONEXIÓN', 'rojo');
    } finally {
      sondeando = false;
    }
  }

  // ============ 4. Inicio ============

  async function vistaInicio() {
    guardarEstado(await api('GET', '/estado'));
    return nodoInicio();
  }

  function nodoInicio() {
    const punto = el('span', { class: 'punto' });
    const titulo1 = el('p', { class: 'estado-titulo', role: 'status' });
    const cuenta = el('p', { class: 'ayuda' });
    const btnEnc = el('button', { type: 'button', class: 'boton principal', on: { click: () => accionBot('/conectar', 'Encendiendo el bot…') } }, 'Encender');
    const btnApa = el('button', { type: 'button', class: 'boton', on: { click: () => accionBot('/desconectar', 'Bot apagado.') } }, 'Apagar');
    ui.inicio = { punto, titulo: titulo1, cuenta, btnEnc, btnApa };
    const bloque = el('section', { class: 'tarjeta' },
      el('div', { class: 'estado-fila' }, punto, el('div', { class: 'cuerpo' }, titulo1, cuenta)),
      el('div', { class: 'botones' }, btnEnc, btnApa));
    actualizarInicio();
    return el('div', {}, bloque, estado.cuenta ? tarjetaCuenta() : asistenteVinculo());
  }

  function actualizarInicio() {
    const r = ui.inicio;
    if (!r || !r.titulo.isConnected || !estado) return;
    const [texto, color] = TEXTO_ESTADO[estado.valor] || [estado.valor, ''];
    r.punto.className = 'punto' + (color ? ' ' + color : '');
    r.titulo.textContent = texto;
    let linea = estado.cuenta ? 'Cuenta: ' + estado.cuenta : 'No hay ninguna cuenta vinculada.';
    if (estado.valor === 'esperando_qr' && estado.renovaciones > 1) linea += ' · QR renovado ' + estado.renovaciones + ' veces.';
    r.cuenta.textContent = linea;
    r.btnEnc.disabled = estado.valor === 'conectado';
    r.btnApa.disabled = estado.valor === 'desconectado';
  }

  async function accionBot(ruta, textoAviso) {
    try {
      await api('POST', ruta);
      aviso(textoAviso);
      await refrescarEstado();
    } catch (e) {
      aviso(e.message, true);
    } finally {
      actualizarInicio();
    }
  }

  function tarjetaCuenta() {
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Cuenta vinculada'),
      el('p', { class: 'ayuda' }, estado.cuenta),
      el('p', { class: 'ayuda' }, 'Si la desvinculás, el bot sale de esa cuenta y hay que vincularla de nuevo.'),
      el('button', { type: 'button', class: 'boton peligro', on: { click: desvincular } }, 'Desvincular cuenta'));
  }

  async function desvincular() {
    const ok = await confirmar('¿Desvincular la cuenta?',
      'El bot se desconecta de WhatsApp. Para volver a usarlo hay que vincularlo otra vez.', 'Desvincular', true);
    if (!ok) return;
    try {
      await api('POST', '/cerrar-sesion');
      aviso('Cuenta desvinculada.');
      await refrescarEstado();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  // Asistente de vinculación: con código o con QR
  function asistenteVinculo() {
    const cuerpo = el('div', { class: 'form-cuerpo' });
    const pintarModo = (modo) => {
      detenerQR();
      cuerpo.replaceChildren(modo === 'codigo' ? panelCodigo() : panelQR());
    };
    pintarModo('codigo');
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Vincular WhatsApp'),
      el('p', { class: 'ayuda' }, 'Elegí cómo querés vincular la cuenta del bot.'),
      segmentos([['codigo', 'Con código'], ['qr', 'Con QR']], 'codigo', pintarModo),
      cuerpo);
  }

  function panelCodigo() {
    const tel = el('input', { type: 'tel', inputmode: 'numeric', autocomplete: 'tel', placeholder: '5491123456789', 'aria-describedby': 'ayuda-tel' });
    const errorTel = el('p', { class: 'error-campo', role: 'alert', hidden: true });
    const resultado = el('div', { hidden: true });
    const boton = el('button', { type: 'button', class: 'boton principal' }, 'Pedir código');
    const pedirCodigo = async () => {
      const num = tel.value.replace(/\D/g, '');
      errorTel.hidden = true;
      if (num.length < 8 || num.length > 15) {
        errorTel.textContent = 'Escribí el número completo con código de país y sin el +. Solo números.';
        errorTel.hidden = false;
        tel.focus();
        return;
      }
      boton.disabled = true;
      boton.textContent = 'Pidiendo código…';
      try {
        const r = await api('POST', '/vincular', { telefono: num });
        mostrarCodigo(resultado, r && r.codigo ? String(r.codigo) : '');
        aviso('Código listo. Escribilo en tu celular.');
        await refrescarEstado();
      } catch (e) {
        errorTel.textContent = e.message;
        errorTel.hidden = false;
      } finally {
        boton.disabled = false;
        boton.textContent = 'Pedir código';
      }
    };
    boton.addEventListener('click', pedirCodigo);
    return el('div', {},
      campo('Número de WhatsApp de la cuenta del bot', tel,
        'Con código de país y sin el +. Ejemplo: 5491123456789 (Argentina, celular).'),
      errorTel,
      boton,
      resultado);
  }

  function mostrarCodigo(contenedor, codigo) {
    const copiar = el('button', { type: 'button', class: 'boton chico', on: { click: async () => {
      const ok = await copiarTexto(codigo);
      aviso(ok ? 'Código copiado.' : 'No se pudo copiar: anotalo a mano.', !ok);
    } } }, 'Copiar código');
    contenedor.replaceChildren(el('div', { class: 'codigo-box' },
      el('p', { class: 'ayuda' }, 'Tu código de vinculación'),
      el('p', { class: 'codigo-grande' }, codigo),
      copiar,
      el('ol', { class: 'pasos' },
        el('li', {}, 'Abrí WhatsApp en el celular de la cuenta del bot.'),
        el('li', {}, 'Entrá en Dispositivos vinculados.'),
        el('li', {}, 'Tocá Vincular con el número de teléfono y escribí este código.'))));
    contenedor.hidden = false;
  }

  function panelQR() {
    const img = el('img', { class: 'qr-img', alt: 'Código QR para vincular WhatsApp', width: 280, height: 280, hidden: true });
    const msg = el('p', { class: 'ayuda-qr', role: 'status' }, 'Todavía no hay QR.');
    const caja = el('div', { class: 'qr-caja' }, img, msg);
    const boton = el('button', { type: 'button', class: 'boton principal', on: { click: async () => {
      boton.disabled = true;
      try {
        await api('POST', '/vincular-qr');
        await refrescarEstado();
        await refrescarQR(true);
      } catch (e) {
        aviso(e.message, true);
      } finally {
        boton.disabled = false;
      }
    } } }, 'Generar QR');
    ui.qr = { caja, img, msg, url: null, ocupado: false };
    // se refresca cada 2 s mientras el estado sea esperando_qr; se detiene solo cuando el panel deja de estar
    ui.qrTimer = setInterval(() => refrescarQR(false), QR_MS);
    return el('div', {},
      el('p', { class: 'ayuda' }, 'En WhatsApp: Dispositivos vinculados › Vincular un dispositivo. Escaneá el código de esta pantalla.'),
      boton,
      caja);
  }

  function detenerQR() {
    if (ui.qrTimer) clearInterval(ui.qrTimer);
    ui.qrTimer = null;
    ui.qr = null;
  }

  async function refrescarQR(forzar) {
    const q = ui.qr;
    if (!q || !q.caja.isConnected) { detenerQR(); return; }
    if (q.ocupado || document.hidden) return;
    if (!forzar && (!estado || estado.valor !== 'esperando_qr')) return;
    q.ocupado = true;
    try {
      const url = await imagenProtegida('/qr.png?t=' + Date.now());
      const anterior = q.url;
      q.url = url;
      q.img.src = url;
      q.img.hidden = false;
      q.msg.hidden = true;
      if (anterior) setTimeout(() => URL.revokeObjectURL(anterior), 4000);
    } catch (e) {
      if (e.status === 401) return;
      q.img.hidden = true;
      q.msg.textContent = e.status === 404
        ? 'Todavía no hay QR. Tocá "Generar QR".'
        : e.message;
      q.msg.hidden = false;
    } finally {
      q.ocupado = false;
    }
  }

  // ============ 5. Comandos ============

  // Nombre del asistente: lo da la API en lista_comandos (id "mica"), si no, el de la pestaña IA
  function nombreAsistente() {
    const m = ((ajustes && ajustes.lista_comandos) || []).find((c) => c.id === 'mica');
    if (m && m.nombre) return String(m.nombre).replace(/\s*\(IA\)\s*$/, '');
    return (IA.datos && IA.datos.nombre) || 'el asistente';
  }

  function textoLlamarAsistente() {
    const n = nombreAsistente().toLowerCase();
    return n === 'mica' ? 'Al asistente se lo llama con /mica.' : 'Al asistente se lo llama con /mica o con /' + n + '.';
  }

  function pausadoActual() {
    if (estado) return !!estado.pausado;
    return !!(ajustes && ajustes.pausado);
  }

  // Un comando está encendido si tiene valor propio; si no, el valor por defecto de la API
  function comandoEncendido(c) {
    const cmds = (ajustes && ajustes.comandos) || {};
    if (typeof cmds[c.id] === 'boolean') return cmds[c.id];
    return c.por_defecto !== undefined ? !!c.por_defecto : true;
  }

  async function guardarAjustes(cambios, textoOk) {
    const r = await api('PUT', '/ajustes', cambios);
    if (r) ajustes = r;
    if (textoOk) aviso(textoOk);
    return ajustes;
  }

  async function vistaComandos() {
    ajustes = await api('GET', '/ajustes');
    return el('div', {},
      tarjetaBot(),
      tarjetaReacciones(),
      tarjetaPrefijos(),
      tarjetaAdministradores(),
      titulo('Comandos'),
      el('p', { class: 'ayuda' }, 'Apagá los comandos que el bot no debe usar. ' + textoLlamarAsistente()),
      seccionesComandos((ajustes.lista_comandos || []).filter((c) => CATEGORIAS_EN_SUBPANTALLA.indexOf(c.categoria) < 0), (c) => filaComando(c, [])),
      titulo('Más comandos'),
      tarjetaAccesos());
  }

  // Agrupa por categoria (en el orden en que vienen) y pinta cada grupo con su título
  function seccionesComandos(items, fila) {
    if (!items.length) return el('p', { class: 'vacio' }, 'Sin comandos para mostrar.');
    const grupos = {};
    const orden = [];
    for (const c of items) {
      const k = c.categoria || 'basicos';
      if (!grupos[k]) { grupos[k] = []; orden.push(k); }
      grupos[k].push(c);
    }
    return el('div', {}, orden.map((k) => el('div', { class: 'grupo-cmd' },
      titulo(CATEGORIAS[k] || k),
      el('div', { class: 'tarjeta' }, grupos[k].map((c) => fila(c))))));
  }

  // Una fila: nombre, descripción, ejemplo, notas y el interruptor del comando
  function filaComando(c, notas) {
    const nombre = c.nombre || c.id;
    const sw = interruptor(comandoEncendido(c), 'Comando ' + nombre, async (v) => {
      await guardarAjustes({ comandos: { [c.id]: v } }, nombre + (v ? ': encendido.' : ': apagado.'));
    });
    return el('div', { class: 'fila-cmd' },
      el('div', { class: 'cuerpo' },
        el('div', { class: 'nombre' }, nombre),
        c.descripcion ? el('div', { class: 'desc' }, c.descripcion) : null,
        c.ejemplo ? el('code', { class: 'cmd' }, c.ejemplo) : null,
        (notas || []).map((n) => el('div', { class: 'desc ayuda nota-cmd' }, n))),
      sw);
  }

  function tarjetaAccesos() {
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Administración, juegos, avanzadas, propios y ayuda'),
      el('p', { class: 'ayuda' }, 'Administración de grupos, juegos y economía, funciones avanzadas (que actúan sobre otras personas), tus comandos con imágenes y GIF, y el mensaje que responde .ayuda.'),
      el('div', { class: 'botones' },
        el('button', { type: 'button', class: 'boton', on: { click: () => mostrar('comandos/grupo') } }, 'Administración'),
        el('button', { type: 'button', class: 'boton', on: { click: () => mostrar('comandos/juegos') } }, 'Juegos'),
        el('button', { type: 'button', class: 'boton', on: { click: () => mostrar('comandos/avanzadas') } }, 'Funciones avanzadas'),
        el('button', { type: 'button', class: 'boton', on: { click: () => mostrar('comandos/propios') } }, 'Comandos propios'),
        el('button', { type: 'button', class: 'boton', on: { click: () => mostrar('comandos/ayuda') } }, 'Mensaje de ayuda')));
  }

  // ---- estado del bot (pausa) ----

  function tarjetaBot() {
    ui.pausa = { nodo: el('section', { class: 'tarjeta' }) };
    pintarPausa();
    return ui.pausa.nodo;
  }

  function pintarPausa() {
    const p = ui.pausa;
    if (!p) return;
    const pausado = pausadoActual();
    const boton = el('button', { type: 'button', class: pausado ? 'boton principal' : 'boton', on: { click: alternarPausa } },
      pausado ? 'Reanudar el bot' : 'Pausar el bot');
    p.nodo.replaceChildren(
      el('div', { class: 'interruptor-fila' },
        el('div', { class: 'cuerpo' },
          el('div', { class: 'nombre' }, 'Estado del bot'),
          el('div', { class: 'desc ayuda' }, pausado ? 'Pausado: no responde a ningún comando.' : 'Encendido: responde a los comandos.')),
        el('span', { class: 'chip-estado ' + (pausado ? 'ambar' : 'verde') }, pausado ? 'PAUSADO' : 'ENCENDIDO')),
      el('p', { class: 'ayuda' }, pausado
        ? 'Reanudar es lo mismo que escribir "bot on" en el chat.'
        : 'Pausar es lo mismo que escribir "bot off" en el chat: con el bot pausado, ningún comando responde (tampoco el tuyo) hasta que alguien escriba "bot on".'),
      boton);
  }

  async function alternarPausa() {
    const nuevo = !pausadoActual();
    try {
      await guardarAjustes({ pausado: nuevo }, nuevo ? 'Bot pausado.' : 'Bot reanudado.');
      await refrescarEstado();
    } catch (e) {
      aviso(e.message, true);
    }
    pintarPausa();
  }

  // ---- reacciones ----

  // Un emoji: 1 a 8 caracteres, sin espacios, letras ni dígitos
  function problemaEmoji(v) {
    if (!v) return 'Escribí un emoji.';
    if (/\s/.test(v)) return 'Sin espacios.';
    if (Array.from(v).length > 8) return 'Como máximo 8 caracteres.';
    if (/[0-9]/.test(v)) return 'No puede tener números.';
    if (v.toLowerCase() !== v.toUpperCase()) return 'No puede tener letras: poné un emoji.';
    return '';
  }

  function tarjetaReacciones() {
    const r = ajustes.reacciones || {};
    const etiquetas = [['espera', 'Mientras procesa'], ['enviando', 'Mientras envía'], ['listo', 'Cuando termina'], ['error', 'Si algo falla']];
    const inputs = {};
    const err = el('p', { class: 'error-form', role: 'alert', hidden: true });
    const filas = etiquetas.map(([clave, texto]) => {
      const inp = el('input', { type: 'text', value: r[clave] || '', maxlength: 16, autocapitalize: 'off', spellcheck: false, 'aria-label': 'Emoji ' + texto.toLowerCase() });
      inputs[clave] = inp;
      return campo(texto, inp);
    });
    const guardar = el('button', { type: 'button', class: 'boton principal', on: { click: async () => {
      const cambios = {};
      for (const [clave, texto] of etiquetas) {
        const v = inputs[clave].value.trim();
        const problema = problemaEmoji(v);
        if (problema) {
          err.textContent = texto + ': ' + problema;
          err.hidden = false;
          inputs[clave].focus();
          return;
        }
        cambios[clave] = v;
      }
      err.hidden = true;
      try {
        await guardarAjustes({ reacciones: cambios }, 'Emojis de reacción guardados.');
      } catch (e) {
        err.textContent = e.message;
        err.hidden = false;
      }
    } } }, 'Guardar emojis');
    const sw = interruptor(!!r.activas, 'Reacciones activas', async (v) => {
      await guardarAjustes({ reacciones: { activas: v } }, v ? 'Reacciones encendidas.' : 'Reacciones apagadas.');
    });
    return el('section', { class: 'tarjeta' },
      el('div', { class: 'interruptor-fila' },
        el('div', { class: 'cuerpo' },
          el('div', { class: 'nombre' }, 'Reacciones con emoji'),
          el('div', { class: 'desc ayuda' }, 'El bot reacciona al mensaje con un emoji mientras trabaja.')),
        sw),
      el('div', { class: 'lista-sep' }, filas),
      err,
      guardar);
  }

  // ---- prefijos y administradores (lista editable con chips) ----

  function validarPrefijo(v, lista) {
    if (!v) return 'Escribí el prefijo.';
    if (Array.from(v).length > 3) return 'Como máximo 3 caracteres.';
    if (/[\s@]/.test(v)) return 'Sin espacios ni @.';
    if (/[0-9]/.test(v)) return 'No puede tener números.';
    if (v.toLowerCase() !== v.toUpperCase()) return 'No puede tener letras.';
    if (lista.indexOf(v) >= 0) return 'Ya está en la lista.';
    if (lista.length >= 8) return 'Como máximo 8 prefijos.';
    return '';
  }

  function validarAdministrador(v, lista) {
    if (!v) return 'Escribí un número.';
    const digitos = v.replace(/\D/g, '');
    if (!/@s\.whatsapp\.net$/.test(v) && (digitos.length < 8 || digitos.length > 15)) {
      return 'Escribí el número completo con código de país (entre 8 y 15 cifras).';
    }
    if (lista.indexOf(v) >= 0) return 'Ya está en la lista.';
    return '';
  }

  // Lista editable: se guarda con PUT /ajustes al agregar o quitar (el servidor devuelve la lista normalizada)
  function editorLista(opts) {
    let lista = (opts.valores || []).slice();
    const caja = el('div', { class: 'chips' });
    const err = el('p', { class: 'error-form', role: 'alert', hidden: true });
    const input = el('input', { type: 'text', placeholder: opts.placeholder || '', autocapitalize: 'off', spellcheck: false, 'aria-label': opts.etiqueta, maxlength: opts.maxlength || 60 });
    const mostrarErr = (t) => { err.textContent = t; err.hidden = false; };
    const pintar = () => {
      caja.replaceChildren(...(lista.length
        ? lista.map((v) => el('span', { class: 'chip' },
            el('span', { class: 'mono' }, v),
            el('button', { type: 'button', class: 'quitar', 'aria-label': 'Quitar ' + v, on: { click: () => quitar(v) } }, '×')))
        : [el('p', { class: 'vacio' }, opts.textoVacio)]));
    };
    const guardar = async (nueva, texto) => {
      const r = await guardarAjustes({ [opts.clave]: nueva }, texto);
      lista = Array.isArray(r && r[opts.clave]) ? r[opts.clave].slice() : nueva;
      pintar();
    };
    const quitar = async (v) => {
      err.hidden = true;
      if (opts.textoMinimo && lista.length <= 1) { mostrarErr(opts.textoMinimo); return; }
      try { await guardar(lista.filter((x) => x !== v), opts.textoQuitado); } catch (e) { mostrarErr(e.message); }
    };
    const agregar = async () => {
      const v = input.value.trim();
      const problema = opts.validar(v, lista);
      if (problema) { mostrarErr(problema); input.focus(); return; }
      err.hidden = true;
      try {
        await guardar([...lista, v], opts.textoAgregado);
        input.value = '';
      } catch (e) {
        mostrarErr(e.message);   // lo escrito queda
      }
    };
    input.addEventListener('keydown', (ev) => { if (ev.key === 'Enter') { ev.preventDefault(); agregar(); } });
    pintar();
    return el('section', { class: 'tarjeta' },
      el('h2', {}, opts.titulo),
      el('p', { class: 'ayuda' }, opts.ayuda),
      caja,
      err,
      el('div', { class: 'fila-agregar' }, input, el('button', { type: 'button', class: 'boton chico', on: { click: agregar } }, 'Agregar')));
  }

  function tarjetaPrefijos() {
    return editorLista({
      titulo: 'Prefijos de los comandos',
      ayuda: 'Un mensaje es un comando si empieza con alguno de estos caracteres. Entre 1 y 8, de 1 a 3 caracteres cada uno.',
      clave: 'prefijos',
      valores: ajustes.prefijos || [],
      validar: validarPrefijo,
      placeholder: 'Ej.: #',
      etiqueta: 'Nuevo prefijo',
      maxlength: 3,
      textoVacio: 'Sin prefijos.',
      textoMinimo: 'Hace falta al menos un prefijo.',
      textoAgregado: 'Prefijo agregado.',
      textoQuitado: 'Prefijo quitado.',
    });
  }

  function tarjetaAdministradores() {
    return editorLista({
      titulo: 'Administradores del bot',
      ayuda: 'Pueden escribir "bot on" y "bot off" en el chat. El dueño de la cuenta vinculada siempre puede.',
      clave: 'administradores',
      valores: ajustes.administradores || [],
      validar: validarAdministrador,
      placeholder: '+54 9 11 5555-0001',
      etiqueta: 'Número de administrador',
      maxlength: 60,
      textoVacio: 'Solo el dueño puede usar bot on y bot off.',
      textoMinimo: '',
      textoAgregado: 'Administrador agregado.',
      textoQuitado: 'Administrador quitado.',
    });
  }

  // ---- quién responde, permitidos, paquete (ajustes avanzados) ----

  function tarjetaResponder() {
    ui.responder = el('section', { class: 'tarjeta' });
    pintarResponder();
    return ui.responder;
  }

  function pintarResponder() {
    const cont = ui.responder;
    if (!cont || !ajustes) return;
    const nodos = [
      el('h2', {}, 'Quién puede usar el bot'),
      el('p', { class: 'ayuda' }, 'Define a quién le responde el bot en WhatsApp.'),
      segmentos([['todos', 'Todos'], ['solo_yo', 'Solo yo'], ['lista', 'Lista']], ajustes.responder, cambiarResponder),
    ];
    if (ajustes.responder === 'lista') nodos.push(listaPermitidos());
    cont.replaceChildren(...nodos);
  }

  async function cambiarResponder(valor) {
    try {
      await guardarAjustes({ responder: valor }, 'Quién puede usar el bot: cambiado.');
    } catch (e) {
      aviso(e.message, true);
    }
    pintarResponder();
  }

  function listaPermitidos() {
    const lista = Array.isArray(ajustes.permitidos) ? ajustes.permitidos : [];
    const chips = lista.length
      ? el('div', { class: 'chips' }, lista.map((j) => el('span', { class: 'chip' },
          el('span', { class: 'mono' }, j),
          el('button', { type: 'button', class: 'quitar', 'aria-label': 'Quitar ' + j, on: { click: () => quitarPermitido(j) } }, '×'))))
      : el('p', { class: 'vacio' }, 'Nadie está en la lista todavía.');
    const input = el('input', { type: 'text', placeholder: 'Número o JID de WhatsApp', autocapitalize: 'off', spellcheck: false, 'aria-label': 'Número o JID para agregar a la lista' });
    const agregar = el('button', { type: 'button', class: 'boton chico', on: { click: async () => {
      const v = input.value.trim();
      if (!v) { aviso('Escribí un número o JID.', true); return; }
      if (lista.includes(v)) { aviso('Ya está en la lista.', true); return; }
      try {
        await guardarAjustes({ permitidos: [...lista, v] }, 'Agregado a la lista.');
        pintarResponder();
      } catch (e) {
        aviso(e.message, true);   // el texto escrito queda
      }
    } } }, 'Agregar');
    return el('div', { class: 'lista-sep' }, chips, el('div', { class: 'fila-agregar' }, input, agregar));
  }

  async function quitarPermitido(jid) {
    try {
      const nuevos = (ajustes.permitidos || []).filter((x) => x !== jid);
      await guardarAjustes({ permitidos: nuevos }, 'Quitado de la lista.');
      pintarResponder();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  function tarjetaPaquete() {
    const nombre = el('input', { type: 'text', value: ajustes.paquete_nombre || '', maxlength: 60 });
    const autor = el('input', { type: 'text', value: ajustes.paquete_autor || '', maxlength: 60 });
    const guardar = el('button', { type: 'button', class: 'boton principal', on: { click: async () => {
      try {
        await guardarAjustes({ paquete_nombre: nombre.value.trim(), paquete_autor: autor.value.trim() }, 'Paquete guardado.');
      } catch (e) {
        aviso(e.message, true);
      }
    } } }, 'Guardar paquete');
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Paquete de stickers'),
      el('p', { class: 'ayuda' }, 'Nombre y autor que aparecen en los stickers que arma el bot.'),
      campo('Nombre del paquete', nombre),
      campo('Autor', autor),
      guardar);
  }

  // ---- 5b. Juegos y economía, funciones avanzadas ----

  // Interruptor general de una sección (juegos_activos o avanzadas_activas)
  function tarjetaMaestro(clave, etiqueta, texto, peligroso) {
    const sw = interruptor(!!ajustes[clave], etiqueta, async (v) => {
      await guardarAjustes({ [clave]: v }, etiqueta + (v ? ': encendido.' : ': apagado.'));
      mostrar(vistaActual);   // rehace la pantalla para mostrar el efecto en cada comando
    });
    return el('section', { class: 'tarjeta' + (peligroso ? ' aviso-fuerte' : '') },
      el('div', { class: 'interruptor-fila' },
        el('div', { class: 'cuerpo' },
          el('div', { class: 'nombre' }, etiqueta),
          el('div', { class: 'desc ayuda' }, ajustes[clave] ? 'Encendido' : 'Apagado')),
        sw),
      el('p', { class: 'ayuda' }, texto));
  }

  async function vistaJuegos() {
    const [aj, juegos] = await Promise.all([api('GET', '/ajustes'), api('GET', '/juegos')]);
    ajustes = aj;
    const lista = (juegos.lista || []).filter((c) => c.categoria === 'juegos' || c.categoria === 'economia');
    return el('div', {},
      tarjetaMaestro('juegos_activos', 'Juegos y economía',
        'Enciende o apaga todos los juegos y comandos de economía (saldo, diario, trabajar...). Si está apagado, ninguno responde, aunque tenga su interruptor encendido.'),
      seccionesComandos(lista, (c) => filaComando(c, notasJuego(c))),
      titulo('Valores de juego'),
      formularioBalance(juegos));
  }

  function notasJuego(c) {
    const n = [];
    if (c.alias && c.alias.length) n.push('También: ' + c.alias.join(', ') + '.');
    if (c.solo_grupos) n.push('Solo en grupos.');
    if (c.solo_admins) n.push('Solo administradores.');
    if (c.encendido === false && comandoEncendido(c)) n.push('Apagado por el interruptor general de arriba.');
    return n;
  }

  async function vistaAvanzadas() {
    ajustes = await api('GET', '/ajustes');
    const items = (ajustes.lista_comandos || []).filter((c) => c.categoria === 'avanzadas');
    const avanzadasOn = !!ajustes.avanzadas_activas;
    return el('div', {},
      tarjetaMaestro('avanzadas_activas', 'Funciones avanzadas',
        'Son comandos que actúan sobre otras personas: por ejemplo, robar monedas a alguien. Un mal uso puede molestar a los miembros del grupo. Están apagados por defecto: activalos solo si sabés lo que hacen. Sin este interruptor, ninguno de los avanzados funciona.',
        true),
      seccionesComandos(items, (c) => filaComando(c, c.categoria === 'avanzadas' && !avanzadasOn && comandoEncendido(c)
        ? ['Apagado por el interruptor general de arriba.'] : [])));
  }

  async function vistaGrupo() {
    ajustes = await api('GET', '/ajustes');
    const items = (ajustes.lista_comandos || []).filter((c) => c.categoria === 'grupo');
    return el('div', {},
      el('p', { class: 'ayuda' }, 'Solo los pueden usar los admins del grupo, el dueño y los administradores del bot. Para casi todos, el bot también tiene que ser admin del grupo.'),
      seccionesComandos(items, (c) => filaComando(c, [])),
      el('p', { class: 'ayuda' }, 'Para sacar gente con .kill, encendelo en Funciones avanzadas.'));
  }

  const ETIQUETAS_SECCION = { diario: 'Diario', trabajar: 'Trabajar', crimen: 'Crimen', robar: 'Robar', caraocruz: 'Cara o cruz', ruleta: 'Ruleta', ranking: 'Ranking' };
  const ETIQUETAS_CAMPO = { esperaMinutos: 'Espera (minutos)', premio: 'Premio (monedas)', probabilidadCara: 'Probabilidad de cara (0 a 1)', acierto: 'Probabilidad de acierto (0 a 1)', porPagina: 'Filas por página' };

  // Valores de balance de juegos/ajustes.json: se editan los números; el resto se muestra tal cual
  function formularioBalance(datos) {
    const base = datos.ajustes || {};
    const campos = [];
    const bloques = [];
    for (const [sec, valor] of Object.entries(base)) {
      if (sec === '_nota') continue;
      if (!valor || typeof valor !== 'object' || Array.isArray(valor)) {
        bloques.push(el('p', { class: 'ayuda' }, sec + ': ' + JSON.stringify(valor) + ' (solo lectura)'));
        continue;
      }
      const filas = [];
      for (const [clave, v] of Object.entries(valor)) {
        const nombre = ETIQUETAS_CAMPO[clave] || clave;
        if (typeof v === 'number') {
          const inp = el('input', { type: 'number', inputmode: 'decimal', step: 'any', value: String(v), 'aria-label': nombre });
          campos.push({ seccion: sec, clave, inp });
          filas.push(campo(nombre, inp, 'Clave: ' + clave));
        } else {
          filas.push(el('p', { class: 'ayuda' }, nombre + ': ' + (typeof v === 'string' ? v : JSON.stringify(v)) + ' (solo lectura)'));
        }
      }
      bloques.push(el('section', { class: 'tarjeta sub-tarjeta' }, el('h3', {}, ETIQUETAS_SECCION[sec] || sec), filas));
    }
    const avisos = (datos.avisos || []).length
      ? el('div', { class: 'caja-ambar', role: 'status' },
          el('p', {}, 'Se ignoraron estos valores al cargar:'),
          el('ul', { class: 'lista-simple' }, datos.avisos.map((a) => el('li', {}, typeof a === 'string' ? a : JSON.stringify(a)))))
      : null;
    const err = el('p', { class: 'error-form', role: 'alert', hidden: true });
    const guardar = el('button', { type: 'button', class: 'boton principal' }, 'Guardar valores');
    guardar.addEventListener('click', async () => {
      const cuerpo = JSON.parse(JSON.stringify(base));
      for (const c of campos) {
        const texto = c.inp.value.trim();
        const n = Number(texto);
        if (!texto || !isFinite(n)) {
          err.textContent = (ETIQUETAS_CAMPO[c.clave] || c.clave) + ': escribí un número.';
          err.hidden = false;
          c.inp.focus();
          return;
        }
        cuerpo[c.seccion][c.clave] = n;
      }
      err.hidden = true;
      guardar.disabled = true;
      try {
        await api('PUT', '/juegos/ajustes', cuerpo);
        aviso('Valores de juego guardados.');
        mostrar(vistaActual);
      } catch (e) {
        err.textContent = e.message;   // el servidor dice qué rango falta; nada cambia
        err.hidden = false;
        guardar.disabled = false;
      }
    });
    return el('div', {},
      el('p', { class: 'ayuda' }, 'Premios, esperas y probabilidades de los juegos. Si un valor no sirve, el bot dice el rango permitido.'),
      avisos,
      bloques,
      err,
      guardar);
  }

  // ---- 5c. Comandos propios ----

  async function vistaPropios() {
    propios = await api('GET', '/propios');
    return propiosNodo();
  }

  function propiosNodo() {
    const lim = propios.limites || {};
    const nodos = [];
    if (propios.error_carga) {
      nodos.push(el('section', { class: 'error-caja', role: 'alert' },
        el('p', {}, 'Hay un problema con los comandos propios: ' + propios.error_carga),
        el('p', { class: 'ayuda' }, 'Mientras no se arregle, no se puede guardar nada aquí.')));
    }
    const erroresSub = ui.erroresSubida;
    ui.erroresSubida = null;
    if (erroresSub && erroresSub.length) {
      nodos.push(el('div', { class: 'caja-error-lista', role: 'alert' },
        el('p', {}, 'No se pudieron subir:'),
        el('ul', { class: 'lista-simple' }, erroresSub.map((e) => el('li', {}, (e.nombre ? e.nombre + ': ' : '') + e.error)))));
    }
    nodos.push(titulo('Biblioteca'));
    nodos.push(seccionMedios('imagen', 'Imágenes', propios.imagenes || [], lim.max_imagenes, lim.max_bytes_imagen,
      'JPEG, PNG o WEBP.'));
    nodos.push(seccionMedios('gif', 'GIF', propios.gifs || [], lim.max_gifs, lim.max_bytes_gif,
      'GIF o MP4 corto. Se guardan como video mudo de hasta 15 segundos.'));
    nodos.push(titulo('Mis comandos'));
    nodos.push(el('button', { type: 'button', class: 'boton principal', on: { click: () => abrirFormularioComando(null) } }, 'Nuevo comando'));
    nodos.push(listaComandosPropios());
    nodos.push(titulo('Copia de seguridad'));
    nodos.push(tarjetaCopia());
    return el('div', {}, nodos);
  }

  function seccionMedios(tipo, etiqueta, items, max, maxBytes, ayuda) {
    const lleno = !!max && items.length >= max;
    const input = el('input', { type: 'file', multiple: true,
      accept: tipo === 'imagen' ? 'image/jpeg,image/png,image/webp' : 'image/gif,video/mp4',
      'aria-label': 'Elegir ' + etiqueta.toLowerCase(), disabled: lleno });
    const boton = el('button', { type: 'button', class: 'boton chico', disabled: lleno, on: { click: () => subirArchivos(tipo, input, boton) } },
      'Subir ' + etiqueta.toLowerCase());
    const grid = items.length
      ? el('div', { class: 'grid-medios' }, items.map((a) => tileMedio(a, tipo, { borrar: (x) => borrarMedio(x, tipo) })))
      : el('p', { class: 'vacio' }, 'Todavía no hay ' + etiqueta.toLowerCase() + ' en la biblioteca.');
    return el('section', { class: 'tarjeta' },
      el('div', { class: 'clave-fila' },
        el('h2', {}, etiqueta),
        el('span', { class: 'cupo', 'aria-label': items.length + ' de ' + (max || 0) + ' ' + etiqueta.toLowerCase() }, items.length + ' de ' + (max || 0))),
      el('p', { class: 'ayuda' }, ayuda + ' Máximo ' + tamano(maxBytes) + ' cada uno.'),
      lleno ? el('p', { class: 'campo-aviso' }, 'No hay lugar: borrá alguno para subir más.') : null,
      campo('Archivos', input),
      boton,
      grid);
  }

  // Miniatura protegida: una sola petición por id (se reutiliza en todas las pantallas)
  function miniatura(id) {
    if (!MINI[id]) {
      MINI[id] = blobProtegido('/propios/archivos/' + encodeURIComponent(id), 'No se pudo cargar.').then((url) => {
        BLOBS.push(url);
        return url;
      }, (e) => {
        delete MINI[id];
        throw e;
      });
    }
    return MINI[id];
  }

  function liberarMiniaturas() {
    for (const u of BLOBS) URL.revokeObjectURL(u);
    BLOBS.length = 0;
    for (const k of Object.keys(MINI)) delete MINI[k];
  }

  function datosMedio(a) {
    return tamano(a.bytes) + (a.ancho ? ' · ' + a.ancho + '×' + a.alto : '');
  }

  // Imagen o video (GIF) de una miniatura. El GIF se reproduce al tocarlo, siempre mudo.
  function construirMedia(tipo, url, nombre, reproducible) {
    if (tipo === 'imagen') return el('img', { src: url, alt: 'Imagen ' + nombre });
    const v = el('video', { muted: true, loop: true, playsinline: true, preload: 'auto', src: url });
    v.addEventListener('error', () => {
      v.replaceWith(el('span', { class: 'texto-ayuda' }, 'No se puede mostrar la vista previa.'));
    });
    if (!reproducible) return v;
    const boton = el('button', { type: 'button', class: 'tile-btn', 'aria-label': 'Reproducir o pausar ' + nombre },
      v, el('span', { class: 'marca-play', 'aria-hidden': 'true' }, '▶'));
    boton.addEventListener('click', () => {
      if (v.paused) {
        const p = v.play();
        if (p && p.catch) p.catch(() => {});
        boton.classList.add('reproduciendo');
      } else {
        v.pause();
        boton.classList.remove('reproduciendo');
      }
    });
    return boton;
  }

  // opc: { borrar(a) } para la biblioteca, o { alElegir(a, on), elegido } para elegir en un comando
  function tileMedio(a, tipo, opc) {
    opc = opc || {};
    const marco = el('div', { class: 'tile-marco' }, el('span', { class: 'texto-ayuda' }, 'Cargando…'));
    const info = el('div', { class: 'tile-info' },
      el('div', { class: 'tile-nombre' }, a.nombre || a.id),
      el('div', { class: 'tile-datos' }, datosMedio(a)));
    miniatura(a.id).then((url) => {
      marco.replaceChildren(construirMedia(tipo, url, a.nombre || 'archivo', !opc.alElegir));
    }).catch((e) => {
      marco.replaceChildren(el('span', { class: 'texto-ayuda' },
        tipo === 'gif' && e.status === 404 ? 'Todavía se prepara…' : 'No se pudo cargar.'));
    });
    if (opc.alElegir) {
      const b = el('button', { type: 'button', class: 'tile tile-sel' + (opc.elegido ? ' elegido' : ''),
        'aria-pressed': String(!!opc.elegido), 'aria-label': a.nombre || a.id }, marco, info);
      b.addEventListener('click', () => {
        const on = b.getAttribute('aria-pressed') !== 'true';
        b.setAttribute('aria-pressed', String(on));
        b.classList.toggle('elegido', on);
        opc.alElegir(a, on);
      });
      return b;
    }
    return el('div', { class: 'tile' }, marco, info,
      opc.borrar ? el('div', { class: 'tile-acc' },
        el('button', { type: 'button', class: 'boton chico peligro', on: { click: () => opc.borrar(a) } }, 'Borrar')) : null);
  }

  async function subirArchivos(tipo, input, boton) {
    const archivos = Array.from(input.files || []);
    if (!archivos.length) { aviso('Elegí al menos un archivo.', true); return; }
    const lim = propios.limites || {};
    const max = tipo === 'imagen' ? lim.max_imagenes : lim.max_gifs;
    const bytesMax = tipo === 'imagen' ? lim.max_bytes_imagen : lim.max_bytes_gif;
    const actuales = (tipo === 'imagen' ? propios.imagenes : propios.gifs) || [];
    const lugar = (max || 0) - actuales.length;
    const errores = [];
    const validos = [];
    for (const f of archivos) {
      if (bytesMax && f.size > bytesMax) errores.push({ nombre: f.name, error: 'Pesa más de ' + tamano(bytesMax) + '.' });
      else if (max && validos.length >= lugar) errores.push({ nombre: f.name, error: 'No hay lugar: el máximo es ' + max + '.' });
      else validos.push(f);
    }
    boton.disabled = true;
    boton.textContent = 'Subiendo…';
    let subidos = 0;
    for (let i = 0; i < validos.length; i += LOTE_SUBIDA) {
      const lote = validos.slice(i, i + LOTE_SUBIDA);
      const fd = new FormData();
      for (const f of lote) fd.append('archivo', f, f.name);
      try {
        const r = await apiForm('/propios/archivos?tipo=' + tipo, fd);
        subidos += (r && r.agregados ? r.agregados.length : 0);
        for (const e of ((r && r.errores) || [])) errores.push(e);
      } catch (e) {
        for (const f of lote) errores.push({ nombre: f.name, error: e.message });
      }
    }
    input.value = '';
    ui.erroresSubida = errores;
    if (subidos) aviso(subidos === 1 ? 'Se subió 1 archivo.' : 'Se subieron ' + subidos + ' archivos.');
    else if (errores.length) aviso('No se subió ningún archivo.', true);
    mostrar('comandos/propios');
  }

  async function borrarMedio(a, tipo) {
    const ok = await confirmar('¿Borrar ' + (tipo === 'imagen' ? 'esta imagen' : 'este GIF') + '?',
      'Se borra «' + (a.nombre || a.id) + '». También se quita de los comandos que lo usan.', 'Borrar', true);
    if (!ok) return;
    try {
      await api('DELETE', '/propios/archivos/' + encodeURIComponent(a.id));
      aviso('Borrado.');
    } catch (e) {
      aviso(e.message, true);
      return;
    }
    mostrar('comandos/propios');
  }

  function etiquetaTipo(c) {
    if (c.al_entrar) return 'Bienvenida (al entrar al grupo)';
    if (c.al_salir) return 'Despedida (al salir del grupo)';
    if (c.tipo === 'accion') return 'Acción con GIF';
    const medios = [];
    if ((c.imagenes || []).length) medios.push('imagen');
    if ((c.gifs || []).length) medios.push('GIF');
    return 'Texto' + (medios.length ? ' con ' + medios.join(' o ') : '');
  }

  function listaComandosPropios() {
    const lista = propios.comandos || [];
    if (!lista.length) return el('p', { class: 'vacio' }, 'Todavía no creaste comandos propios.');
    return el('div', {}, lista.map((c) => {
      const sw = interruptor(c.activo !== false, 'Activo: ' + (c.nombre || c.id), async (v) => {
        await api('PUT', '/propios/comandos/' + encodeURIComponent(c.id), cuerpoComando(Object.assign({}, c, { activo: v })));
        c.activo = v;
        aviso((c.nombre || 'Comando') + (v ? ': activado.' : ': desactivado.'));
      });
      const disparos = (c.disparos || []).map((d) => el('span', { class: 'chip' }, (c.con_prefijo ? '/' : '') + d));
      return el('article', { class: 'clave cmd-propio' },
        el('div', { class: 'clave-cab' },
          el('div', { class: 'cuerpo' },
            el('h3', {}, c.nombre || '(sin nombre)'),
            el('div', { class: 'desc' }, etiquetaTipo(c))),
          sw),
        disparos.length
          ? el('div', { class: 'chips' }, disparos)
          : el('p', { class: 'ayuda' }, 'Sin palabras: se usa por evento.'),
        el('p', { class: 'ayuda' }, 'Espera ' + (c.espera_segundos || 5) + ' s' + (c.solo_grupos ? ' · solo grupos' : '') + (c.activo === false ? ' · apagado' : '')),
        el('div', { class: 'botones-clave' },
          el('button', { type: 'button', class: 'boton', on: { click: () => abrirFormularioComando(c) } }, 'Editar'),
          el('button', { type: 'button', class: 'boton peligro', on: { click: () => borrarComando(c) } }, 'Borrar')));
    }));
  }

  // Quita el id: así se manda el comando completo a PUT
  function cuerpoComando(c) {
    const o = {};
    for (const k of Object.keys(c)) if (k !== 'id') o[k] = c[k];
    return o;
  }

  async function borrarComando(c) {
    const ok = await confirmar('¿Borrar este comando?', 'Se borra «' + (c.nombre || c.id) + '». No se puede deshacer.', 'Borrar', true);
    if (!ok) return;
    try {
      await api('DELETE', '/propios/comandos/' + encodeURIComponent(c.id));
      aviso('Comando borrado.');
    } catch (e) {
      aviso(e.message, true);
      return;
    }
    mostrar('comandos/propios');
  }

  function plantillaComando() {
    return {
      nombre: '', tipo: 'respuesta', disparos: [], con_prefijo: false, textos: [''], imagenes: [], gifs: [],
      pide_objetivo: false, texto_sin_objetivo: '', solo_grupos: false, espera_segundos: 1, al_entrar: false, al_salir: false, activo: true,
    };
  }

  function copiaComando(c) {
    const copia = JSON.parse(JSON.stringify(c));
    const base = plantillaComando();
    for (const k of Object.keys(base)) if (copia[k] === undefined) copia[k] = base[k];
    if (!copia.textos.length) copia.textos = [''];
    return copia;
  }

  function abrirFormularioComando(c) {
    const st = c ? copiaComando(c) : plantillaComando();
    if (c) st.id = c.id;
    $('#vista').replaceChildren(el('div', {},
      cabeceraSub(c ? 'Editar comando' : 'Nuevo comando', 'comandos/propios'),
      formularioComando(st, !!c)));
  }

  // Ejemplos de un toque. Usan las imágenes y el GIF que ya estén en la biblioteca.
  function ejemplosComando() {
    const imgs = (propios && propios.imagenes) || [];
    const gifs = (propios && propios.gifs) || [];
    return [
      { etiqueta: 'hola → imagen al azar', valor: {
        nombre: 'Hola con imagen', tipo: 'respuesta', disparos: ['hola'], con_prefijo: false,
        textos: ['¡Hola {nombre}, bienvenido! 👋', 'Buenas {nombre}, ¿qué tal?'],
        imagenes: imgs.slice(0, 2).map((a) => a.id), gifs: [], espera_segundos: 1, activo: true } },
      { etiqueta: 'bienvenida al entrar al grupo', valor: {
        nombre: 'Bienvenida', tipo: 'respuesta', disparos: [], con_prefijo: false,
        textos: ['¡Bienvenido {nombre} al grupo! 🎉'], imagenes: [], gifs: [], al_entrar: true, al_salir: false,
        solo_grupos: true, espera_segundos: 1, activo: true } },
      { etiqueta: 'acción con GIF (@Z abrazó a @Nico)', valor: {
        nombre: 'Abrazo', tipo: 'accion', disparos: ['abrazo'], con_prefijo: false,
        textos: ['{nombre} abrazó a {objetivo} 🤗'], imagenes: [], gifs: gifs.slice(0, 1).map((a) => a.id),
        pide_objetivo: true, texto_sin_objetivo: '¿A quién querés abrazar? Mencionalo después de la palabra abrazo.',
        espera_segundos: 1, activo: true } },
    ];
  }

  function toggleId(lista, id, on) {
    const i = lista.indexOf(id);
    if (on && i < 0) lista.push(id);
    if (!on && i >= 0) lista.splice(i, 1);
  }

  // Campo de texto ligado a st[clave] (lo que se escribe queda en st)
  function enlazar(st, clave, props) {
    const inp = el('input', Object.assign({ type: 'text', value: st[clave] == null ? '' : String(st[clave]) }, props || {}));
    inp.addEventListener('input', () => { st[clave] = inp.value; });
    return inp;
  }

  function formularioComando(st, editando) {
    const ejemplos = ejemplosComando();
    const err = el('p', { class: 'error-form', role: 'alert', hidden: true });
    const dinamico = el('div', {});
    const ultimo = { ta: null };
    const avisoPlantilla = el('p', { class: 'campo-aviso', role: 'status', hidden: true });

    const plantillasMalas = () => {
      const malos = [];
      for (const t of st.textos) {
        const re = /\{([^{}]*)\}/g;
        let m;
        while ((m = re.exec(t)) !== null) {
          if (COMODINES.indexOf(m[1]) < 0 && malos.indexOf(m[0]) < 0) malos.push(m[0]);
        }
      }
      return malos;
    };
    const revisarPlantilla = () => {
      const malos = plantillasMalas();
      avisoPlantilla.textContent = malos.length
        ? 'Plantilla no reconocida: ' + malos.join(', ') + '. Solo se usan {nombre}, {objetivo}, {grupo} y {bot}.'
        : '';
      avisoPlantilla.hidden = !malos.length;
    };

    // Lista de textos (cada uno es una variante al azar)
    const listaTextos = el('div', { class: 'textos-lista' });
    const pintarTextos = () => {
      listaTextos.replaceChildren(...st.textos.map((t, i) => {
        const ta = el('textarea', { rows: 2, maxlength: 1000, value: t, 'aria-label': 'Texto ' + (i + 1) });
        ta.addEventListener('input', () => { st.textos[i] = ta.value; revisarPlantilla(); });
        ta.addEventListener('focus', () => { ultimo.ta = ta; });
        return el('div', { class: 'texto-item' }, ta,
          st.textos.length > 1 ? el('button', { type: 'button', class: 'boton chico peligro', on: { click: () => { st.textos.splice(i, 1); pintar(); } } }, 'Quitar este texto') : null);
      }));
    };
    const insertar = (marca) => {
      const ta = ultimo.ta && ultimo.ta.isConnected ? ultimo.ta : listaTextos.querySelector('textarea');
      if (!ta) { aviso('Primero escribí o agregá un texto.', true); return; }
      const ini = ta.selectionStart != null ? ta.selectionStart : ta.value.length;
      const fin = ta.selectionEnd != null ? ta.selectionEnd : ini;
      ta.value = ta.value.slice(0, ini) + marca + ta.value.slice(fin);
      ta.focus();
      if (ta.setSelectionRange) ta.setSelectionRange(ini + marca.length, ini + marca.length);
      ta.dispatchEvent(new Event('input'));
    };

    // Imágenes y GIF de la biblioteca, por miniatura
    const selector = (lista, tipo, vacio) => {
      if (!lista.length) return el('p', { class: 'ayuda' }, vacio);
      return el('div', { class: 'grid-medios' }, lista.map((a) => tileMedio(a, tipo, {
        elegido: st[tipo === 'imagen' ? 'imagenes' : 'gifs'].indexOf(a.id) >= 0,
        alElegir: (x, on) => toggleId(st[tipo === 'imagen' ? 'imagenes' : 'gifs'], x.id, on),
      })));
    };

    const filaSinObjetivo = campo('Si no menciona a nadie', enlazar(st, 'texto_sin_objetivo', { maxlength: 200 }),
      'Lo que responde el bot si el comando no trae a quién mencionar.');
    filaSinObjetivo.hidden = !st.pide_objetivo;

    const pintarDinamico = () => {
      const nodos = [];
      if (!editando) {
        nodos.push(el('div', { class: 'ejemplos' },
          el('p', { class: 'ayuda' }, 'Para empezar, tocá un ejemplo (después lo podés cambiar):'),
          el('div', { class: 'botones' }, ejemplos.map((ej) => el('button', { type: 'button', class: 'boton', on: { click: () => {
            Object.assign(st, JSON.parse(JSON.stringify(ej.valor)));
            pintar();
            aviso('Ejemplo cargado. Revisalo y guardá.');
          } } }, ej.etiqueta)))));
      }
      nodos.push(campo('Nombre del comando', enlazar(st, 'nombre', { maxlength: 60, placeholder: 'Ej.: Hola con fotos' })));
      nodos.push(campo('Tipo', segmentos([['respuesta', 'Respuesta'], ['accion', 'Acción']], st.tipo, (v) => { st.tipo = v; pintar(); }),
        'Respuesta: manda un texto y, si elegís, una imagen o GIF al azar. Acción: usa un GIF y necesita a quién mencionar.'));

      const chipsD = el('div', { class: 'chips' }, st.disparos.length
        ? st.disparos.map((d, i) => el('span', { class: 'chip' }, d,
            el('button', { type: 'button', class: 'quitar', 'aria-label': 'Quitar ' + d, on: { click: () => { st.disparos.splice(i, 1); pintar(); } } }, '×')))
        : el('p', { class: 'ayuda' }, 'Todavía no hay palabras.'));
      const nuevo = el('input', { type: 'text', placeholder: 'Ej.: hola', autocapitalize: 'off', spellcheck: false, 'aria-label': 'Nueva palabra para disparar el comando', maxlength: 40 });
      const agregarD = () => {
        const v = nuevo.value.trim().toLowerCase();
        if (!v) return;
        if (/\s/.test(v)) { err.textContent = 'Una palabra por disparo, sin espacios.'; err.hidden = false; return; }
        if (st.disparos.indexOf(v) < 0) st.disparos.push(v);
        pintar();
      };
      nuevo.addEventListener('keydown', (ev) => { if (ev.key === 'Enter') { ev.preventDefault(); agregarD(); } });
      nodos.push(el('div', { class: 'campo' },
        el('span', { class: 'campo-etiqueta' }, 'Palabras que disparan el comando'), chipsD,
        el('div', { class: 'fila-agregar' }, nuevo, el('button', { type: 'button', class: 'boton chico', on: { click: agregarD } }, 'Agregar'))));

      nodos.push(campo('Prefijo', segmentos([['no', 'Sin prefijo (hola)'], ['si', 'Con prefijo (/hola)']], st.con_prefijo ? 'si' : 'no', (v) => { st.con_prefijo = v === 'si'; }),
        'Sin prefijo: la palabra sola dispara el comando.'));

      nodos.push(el('div', { class: 'campo' },
        el('span', { class: 'campo-etiqueta' }, 'Textos'),
        el('p', { class: 'campo-ayuda' }, 'Se elige uno al azar. Podés usar estos comodines:'),
        el('ul', { class: 'lista-simple ayuda' },
          el('li', {}, '{nombre}: quien usa el comando.'),
          el('li', {}, '{objetivo}: a quién menciona (en acciones).'),
          el('li', {}, '{grupo}: nombre del grupo.'),
          el('li', {}, '{bot}: nombre del bot.')),
        el('div', { class: 'insertar' }, COMODINES.map((c) => el('button', { type: 'button', class: 'boton chico', on: { click: () => insertar('{' + c + '}') } }, '{' + c + '}'))),
        listaTextos,
        el('button', { type: 'button', class: 'boton', on: { click: () => { st.textos.push(''); pintar(); } } }, 'Agregar otro texto'),
        avisoPlantilla));

      nodos.push(el('div', { class: 'campo' },
        el('span', { class: 'campo-etiqueta' }, 'Imágenes'),
        el('p', { class: 'campo-ayuda' }, 'Tocá las que quieras usar. Se manda una al azar.'),
        selector(propios.imagenes || [], 'imagen', 'No hay imágenes. Subilas en la pantalla de Comandos propios.')));
      nodos.push(el('div', { class: 'campo' },
        el('span', { class: 'campo-etiqueta' }, 'GIF'),
        el('p', { class: 'campo-ayuda' }, st.tipo === 'accion' ? 'Elegí el GIF de la acción (uno).' : 'Tocá los GIF que quieras usar.'),
        selector(propios.gifs || [], 'gif', 'No hay GIF. Subilos en la pantalla de Comandos propios.')));

      nodos.push(filaSwitch('Pide a quién mencionar', 'Para acciones: el bot pide que se mencione a alguien.', st.pide_objetivo, (v) => {
        st.pide_objetivo = v;
        filaSinObjetivo.hidden = !v;
      }));
      nodos.push(filaSinObjetivo);
      nodos.push(filaSwitch('Solo en grupos', '', st.solo_grupos, (v) => { st.solo_grupos = v; }));
      nodos.push(filaSwitch('Bienvenida', 'Lo manda el bot cuando alguien entra al grupo.', st.al_entrar, (v) => { st.al_entrar = v; }));
      nodos.push(filaSwitch('Despedida', 'Lo manda el bot cuando alguien sale del grupo.', st.al_salir, (v) => { st.al_salir = v; }));
      nodos.push(campo('Espera entre respuestas (segundos)', enlazar(st, 'espera_segundos', { type: 'number', inputmode: 'numeric', min: 0, max: 3600, step: 1 }),
        '0 = 5 segundos. Máximo 3600.'));
      nodos.push(filaSwitch('Activo', 'Apagado, el comando no responde.', st.activo, (v) => { st.activo = v; }));
      dinamico.replaceChildren(...nodos);
      revisarPlantilla();
      pintarTextos();
    };
    function pintar() { pintarDinamico(); }

    const guardarBtn = el('button', { type: 'button', class: 'boton principal' }, editando ? 'Guardar cambios' : 'Crear comando');
    const guardar = async () => {
      err.hidden = true;
      const espera = st.espera_segundos === '' || st.espera_segundos == null ? 0 : Number(st.espera_segundos);
      const textos = st.textos.map((t) => t.trim()).filter((t) => t !== '');
      let problema = '';
      if (!st.nombre.trim()) problema = 'Ponele un nombre al comando.';
      else if (!textos.length) problema = 'Escribí al menos un texto.';
      else if (plantillasMalas().length) problema = 'Hay una plantilla no reconocida: ' + plantillasMalas().join(', ') + '.';
      else if (!(Number.isInteger(espera) && espera >= 0 && espera <= 3600)) problema = 'La espera va de 0 a 3600 segundos.';
      if (problema) { err.textContent = problema; err.hidden = false; return; }
      const cuerpo = {
        nombre: st.nombre.trim(), tipo: st.tipo, disparos: st.disparos.slice(), con_prefijo: !!st.con_prefijo,
        textos, imagenes: st.imagenes.slice(), gifs: st.gifs.slice(), pide_objetivo: !!st.pide_objetivo,
        texto_sin_objetivo: st.pide_objetivo ? String(st.texto_sin_objetivo || '').trim() : '',
        solo_grupos: !!st.solo_grupos, espera_segundos: espera, al_entrar: !!st.al_entrar, al_salir: !!st.al_salir, activo: st.activo !== false,
      };
      guardarBtn.disabled = true;
      try {
        if (editando) await api('PUT', '/propios/comandos/' + encodeURIComponent(st.id), cuerpo);
        else await api('POST', '/propios/comandos', cuerpo);
        aviso('Comando guardado.');
        mostrar('comandos/propios');
      } catch (e) {
        err.textContent = e.message;   // lo escrito queda en el formulario
        err.hidden = false;
        guardarBtn.disabled = false;
      }
    };
    guardarBtn.addEventListener('click', guardar);
    pintar();
    return el('div', { class: 'form-cmd' },
      dinamico,
      err,
      el('div', { class: 'botones' },
        guardarBtn,
        el('button', { type: 'button', class: 'boton', on: { click: () => mostrar('comandos/propios') } }, 'Cancelar')));
  }

  // Exportar e importar (reemplaza toda la configuración de comandos propios)
  function tarjetaCopia() {
    const archivo = el('input', { type: 'file', accept: '.zip,application/zip', 'aria-label': 'Archivo zip para importar' });
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Exportar e importar'),
      el('p', { class: 'ayuda' }, 'Exportar guarda tus comandos, imágenes y GIF en un archivo .zip para pasarlo a otro celular.'),
      el('button', { type: 'button', class: 'boton', on: { click: exportarPropios } }, 'Exportar (descargar .zip)'),
      el('div', { class: 'lista-sep' },
        el('p', { class: 'ayuda' }, 'Importar REEMPLAZA todos los comandos propios, imágenes y GIF actuales por los del archivo. Antes te pregunto.'),
        campo('Archivo .zip', archivo),
        el('button', { type: 'button', class: 'boton peligro', on: { click: () => importarPropios(archivo) } }, 'Importar y reemplazar')));
  }

  async function exportarPropios() {
    try {
      const r = await guardarDelMotor('/propios/exportar', 'boticaria-comandos.zip');
      if (r.ok) aviso(r.mensaje || 'Archivo guardado.');
      else if (r.mensaje) aviso(r.mensaje, true);
    } catch (e) {
      aviso(e.message, true);
    }
  }

  async function importarPropios(input) {
    const f = input.files && input.files[0];
    if (!f) { aviso('Elegí primero el archivo .zip.', true); return; }
    const ok = await confirmar('¿Importar y reemplazar?',
      'Se borran los comandos propios, imágenes y GIF actuales y se cargan los del archivo «' + f.name + '». No se puede deshacer.', 'Reemplazar', true);
    if (!ok) return;
    const fd = new FormData();
    fd.append('archivo', f, f.name);
    try {
      await apiForm('/propios/importar', fd);
      aviso('Importado.');
    } catch (e) {
      aviso(e.message, true);
      return;
    }
    mostrar('comandos/propios');
  }

  // ============ 5d. Mensaje de ayuda (.ayuda) ============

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
    limite_caracteres: 2000,
  };
  const AYUDA_MOSTRAR = [
    ['nombre', 'Nombre del bot', 'Sale el nombre del asistente.'],
    ['version', 'Versión', 'Por ejemplo: Versión: 1.2.0.'],
    ['estado', 'Estado', 'Activo o En pausa.'],
    ['encendido_desde', 'Desde cuándo está encendido', 'La fecha y hora en que se encendió.'],
    ['tiempo_encendido', 'Tiempo encendido', 'Cuánto lleva encendido.'],
    ['cantidad_comandos', 'Cantidad de comandos', 'Cuántos comandos hay en total.'],
  ];
  const AYUDA_ESTILOS = [['titulo', 'Título'], ['categorias', 'Categorías'], ['descripciones', 'Descripciones'], ['informacion', 'Información'], ['pie', 'Pie']];
  const AYUDA_COMODINES = [
    ['{bot}', 'nombre del asistente (o La Boticaria si no tiene)'],
    ['{version}', 'versión del bot'],
    ['{prefijo}', 'el primer prefijo configurado, por ejemplo /'],
    ['{estado}', 'Activo o En pausa'],
    ['{encendido}', 'fecha y hora en que se encendió'],
    ['{tiempo}', 'tiempo encendido, por ejemplo 3 h 12 min'],
    ['{comandos}', 'cantidad de comandos'],
  ];
  const AYUDA_RIESGO = { bajo: 'Riesgo bajo', medio: 'Riesgo medio', alto: 'Riesgo alto' };
  const AYUDA_AVISO_LETRAS = 'En algunos celulares viejos estas letras pueden verse como cuadraditos.';
  const AYUDA_LINEA_MAX = 34;
  const AYUDA_ESPERA_MS = 400;
  const AYUDA_URL_RE = /^https?:\/\/\S+$/;
  const AYUDA_DESC_MIN = 30;
  const AYUDA_DESC_MAX = 160;

  // Estado de la pantalla abierta. cfg: lo que se edita; guardada: lo último que aceptó el bot (JSON);
  // pendiente: configuración a cargar al reconstruir la pantalla (valores recomendados).
  const AY = { cfg: null, guardada: '', pendiente: null, biblioteca: { imagen: [], gif: [] }, datos: null,
    prefijo: '/', timer: null, seq: 0, nodos: {}, ultimo: null, campos: {}, como: true, categoria: '' };

  function copiaJSON(x) { return JSON.parse(JSON.stringify(x)); }
  function largo(s) { return Array.from(String(s == null ? '' : s)).length; }
  function ayudaSucia() { return !!(AY.cfg && JSON.stringify(AY.cfg) !== AY.guardada); }
  function ayudaSoltar() {
    clearTimeout(AY.timer);
    AY.cfg = null; AY.nodos = {}; AY.ultimo = null; AY.campos = {};
    AY.seq++;
  }

  // Mete hijos (nodos, texto o listas anidadas) en un nodo, quitando lo que había
  function anadir(nodo, h) {
    if (h === null || h === undefined || h === false) return;
    if (Array.isArray(h)) { for (const x of h) anadir(nodo, x); return; }
    nodo.appendChild(h instanceof Node ? h : document.createTextNode(String(h)));
  }
  function ponerHijos(nodo, hijos) {
    while (nodo.firstChild) nodo.removeChild(nodo.firstChild);
    anadir(nodo, hijos);
  }

  // Completa los campos que falten con los valores por defecto (también dentro de los objetos)
  function completarAyuda(c) {
    const base = copiaJSON(AYUDA_DEFECTO);
    const salida = c && typeof c === 'object' ? c : {};
    for (const k of Object.keys(base)) {
      if (salida[k] === undefined || salida[k] === null) salida[k] = base[k];
      else if (base[k] && typeof base[k] === 'object' && !Array.isArray(base[k])) {
        for (const s of Object.keys(base[k])) if (salida[k][s] === undefined) salida[k][s] = base[k][s];
      }
    }
    return salida;
  }

  function bloqueOpcion(etiqueta, ayuda, control) {
    return el('div', { class: 'bloque-opcion' },
      el('p', { class: 'campo-etiqueta' }, etiqueta),
      ayuda ? el('p', { class: 'campo-ayuda' }, ayuda) : null,
      control);
  }

  // Campo de texto ligado a obj[clave], con contador. comodin: si admite {bot}, {prefijo}...
  function campoTexto(obj, clave, etiqueta, max, multi, comodin, ayuda) {
    const inp = el(multi ? 'textarea' : 'input', multi ? { rows: 3, 'aria-label': etiqueta } : { type: 'text', 'aria-label': etiqueta });
    inp.value = obj[clave] == null ? '' : String(obj[clave]);
    const cont = el('small', { class: 'contador' });
    const pintarCont = () => {
      const k = largo(inp.value);
      cont.textContent = k + ' de ' + max + ' caracteres' + (k > max ? ' (sobran ' + (k - max) + ')' : '');
      cont.className = 'contador' + (k > max ? ' campo-aviso' : '');
    };
    inp.addEventListener('input', () => { obj[clave] = inp.value; pintarCont(); tocar(); });
    inp.addEventListener('focus', () => { if (comodin) AY.ultimo = inp; });
    if (comodin) AY.campos[clave] = inp;
    pintarCont();
    const lbl = campo(etiqueta, inp, ayuda);
    lbl.appendChild(cont);
    return lbl;
  }

  // Inserta un comodín en el campo donde estaba el cursor (titulo, saludo o pie)
  function insertarComodin(codigo) {
    const inp = AY.ultimo || AY.campos.titulo;
    if (!inp) return;
    const a = inp.selectionStart != null ? inp.selectionStart : inp.value.length;
    const b = inp.selectionEnd != null ? inp.selectionEnd : a;
    inp.value = inp.value.slice(0, a) + codigo + inp.value.slice(b);
    const pos = a + codigo.length;
    inp.focus();
    try { inp.setSelectionRange(pos, pos); } catch (e) { /* algunos navegadores viejos no lo permiten */ }
    const ev = document.createEvent('HTMLEvents');
    ev.initEvent('input', true, true);
    inp.dispatchEvent(ev);
  }

  function selectorEstilo(c, clave, etiqueta) {
    const lista = AY.datos.estilos || [];
    const sel = el('select', { 'aria-label': 'Tipografía de ' + etiqueta.toLowerCase() });
    for (const e of lista) {
      sel.appendChild(el('option', { value: e.id }, e.nombre + ' · ' + e.muestra + ' · ' + (AYUDA_RIESGO[e.riesgo] || 'Riesgo ' + e.riesgo)));
    }
    sel.value = c.estilos[clave];
    const pie = el('span', { class: 'riesgo-linea' });
    const pintar = () => {
      const e = lista.filter((x) => x.id === sel.value)[0];
      if (!e) { ponerHijos(pie, 'Elegí una tipografía de la lista.'); return; }
      ponerHijos(pie, [
        el('span', { class: 'estilo-muestra' }, e.muestra),
        el('span', { class: 'riesgo riesgo-' + e.riesgo }, AYUDA_RIESGO[e.riesgo] || 'Riesgo ' + e.riesgo),
        e.riesgo === 'bajo' ? null : el('span', { class: 'riesgo-linea aviso-letras' }, AYUDA_AVISO_LETRAS),
      ]);
    };
    sel.addEventListener('change', () => { c.estilos[clave] = sel.value; pintar(); tocar(); });
    pintar();
    const lbl = campo(etiqueta, sel);
    lbl.appendChild(pie);
    return lbl;
  }

  function campoLimite(c) {
    const inp = el('input', { type: 'number', inputmode: 'numeric', step: '1', min: '300', max: '4000', 'aria-label': 'Límite de caracteres' });
    inp.value = String(c.limite_caracteres);
    const err = el('small', { class: 'error-campo', hidden: true }, 'Tiene que ser un número entre 300 y 4000.');
    inp.addEventListener('input', () => {
      const t = inp.value.trim();
      const n = t === '' ? NaN : Math.round(Number(t));
      c.limite_caracteres = isNaN(n) ? null : n;
      err.hidden = !(c.limite_caracteres === null || c.limite_caracteres < 300 || c.limite_caracteres > 4000);
      tocar();
    });
    return el('div', {}, inp, err);
  }

  function campoDescMax(c) {
    const inp = el('input', { type: 'number', inputmode: 'numeric', step: '1', min: String(AYUDA_DESC_MIN), max: String(AYUDA_DESC_MAX), 'aria-label': 'Largo máximo de cada descripción' });
    inp.value = String(c.descripcion_max);
    const err = el('small', { class: 'error-campo', hidden: true }, 'Tiene que ser un número entre ' + AYUDA_DESC_MIN + ' y ' + AYUDA_DESC_MAX + '.');
    inp.addEventListener('input', () => {
      const t = inp.value.trim();
      const n = t === '' ? NaN : Math.round(Number(t));
      c.descripcion_max = isNaN(n) ? null : n;
      err.hidden = !(c.descripcion_max === null || c.descripcion_max < AYUDA_DESC_MIN || c.descripcion_max > AYUDA_DESC_MAX);
      tocar();
    });
    return el('div', {}, inp, err);
  }

  // Orden de categorías: lo que el usuario ordenó primero, el resto en el orden de siempre
  function ordenCategorias() {
    const ids = (AY.datos.categorias || []).map((k) => k.id);
    const pref = (AY.cfg.categorias_orden || []).filter((id, i, arr) => ids.indexOf(id) >= 0 && arr.indexOf(id) === i);
    return pref.concat(ids.filter((id) => pref.indexOf(id) < 0));
  }

  function moverCategoria(i, d) {
    const orden = ordenCategorias();
    const j = i + d;
    if (j < 0 || j >= orden.length) return;
    const tmp = orden[i]; orden[i] = orden[j]; orden[j] = tmp;
    AY.cfg.categorias_orden = orden;
    pintarOrden(j, d);
    tocar();
  }

  function pintarOrden(foco, dir) {
    const caja = AY.nodos.orden;
    if (!caja) return;
    const orden = ordenCategorias();
    const porId = {};
    for (const k of AY.datos.categorias || []) porId[k.id] = k;
    ponerHijos(caja, orden.map((id, i) => {
      const k = porId[id];
      return el('div', { class: 'fila-orden' },
        el('div', { class: 'cuerpo' },
          el('div', { class: 'nombre' }, k.nombre),
          el('div', { class: 'desc' }, k.comandos === 1 ? '1 comando' : k.comandos + ' comandos')),
        el('div', { class: 'orden' },
          el('button', { type: 'button', class: 'boton', disabled: i === 0, 'aria-label': 'Subir ' + k.nombre, on: { click: () => moverCategoria(i, -1) } }, 'Subir'),
          el('button', { type: 'button', class: 'boton', disabled: i === orden.length - 1, 'aria-label': 'Bajar ' + k.nombre, on: { click: () => moverCategoria(i, 1) } }, 'Bajar')));
    }));
    if (foco !== undefined) {
      const bs = caja.getElementsByTagName('button');
      const pref = bs[2 * foco + (dir < 0 ? 0 : 1)];
      const otro = bs[2 * foco + (dir < 0 ? 1 : 0)];
      const b = pref && !pref.disabled ? pref : otro;
      if (b && !b.disabled) b.focus();
    }
  }

  // Biblioteca de imágenes o GIF para elegir UNA como banner
  function pintarBiblioteca() {
    const c = AY.cfg;
    const caja = AY.nodos.biblio;
    if (!caja) return;
    if (c.banner.tipo === 'ninguno') {
      ponerHijos(caja, el('p', { class: 'ayuda' }, 'Sin banner: el mensaje sale solo con texto.'));
      return;
    }
    const tipo = c.banner.tipo;
    const lista = AY.biblioteca[tipo] || [];
    const nombre = tipo === 'imagen' ? 'imágenes' : 'GIF';
    if (!lista.length) {
      ponerHijos(caja, [
        el('p', { class: 'vacio' }, 'Todavía no hay ' + nombre + ' en la biblioteca.'),
        el('p', { class: 'ayuda' }, 'Subilos en Comandos propios y volvé acá para elegir uno.'),
        el('button', { type: 'button', class: 'boton principal', on: { click: () => mostrar('comandos/propios') } }, 'Ir a Comandos propios'),
      ]);
      return;
    }
    const hay = lista.some((a) => a.id === c.banner.archivo);
    ponerHijos(caja, [
      el('p', { class: 'ayuda' }, 'Elegí una. Tocá otra para cambiarla.'),
      hay || !c.banner.archivo ? null : el('p', { class: 'campo-aviso' }, 'El archivo elegido ya no está en la biblioteca. Elegí otro.'),
      el('div', { class: 'grid-medios' }, lista.map((a) => tileMedio(a, tipo, {
        elegido: a.id === c.banner.archivo,
        alElegir: (x) => { c.banner.archivo = x.id; pintarBiblioteca(); tocar(); },
      }))),
    ]);
  }

  // Selector de categoría para la vista previa
  function selectorCategoria() {
    const sel = el('select', { 'aria-label': 'Categoría de la vista previa' });
    sel.appendChild(el('option', { value: '' }, 'Vista general'));
    for (const k of AY.datos.categorias || []) sel.appendChild(el('option', { value: k.id }, k.nombre));
    sel.value = AY.categoria;
    sel.addEventListener('change', () => { AY.categoria = sel.value; programarVista(); });
    return sel;
  }

  // Lo que sale en la vista previa: el banner de la biblioteca (imagen o GIF que se reproduce mudo)
  function bannerVista(banner) {
    if (!banner || banner.tipo === 'ninguno' || !banner.archivo) return null;
    const marco = el('div', { class: 'burbuja-banner' }, el('span', { class: 'texto-ayuda' }, 'Cargando banner…'));
    miniatura(banner.archivo).then((url) => {
      let medio;
      if (banner.tipo === 'gif') {
        medio = el('video', { muted: true, autoplay: true, loop: true, playsinline: true, src: url });
        medio.addEventListener('error', () => ponerHijos(marco, el('span', { class: 'texto-ayuda' }, 'No se puede mostrar el GIF.')));
      } else {
        medio = el('img', { src: url, alt: 'Banner de la ayuda' });
      }
      ponerHijos(marco, medio);
    }, () => ponerHijos(marco, el('span', { class: 'texto-ayuda' }, 'No se pudo cargar el banner.')));
    return marco;
  }

  // Texto con el formato de WhatsApp: *negrita*, _cursiva_, ~tachado~, `código`, ```bloque```, "> " cita, enlaces.
  // Solo se crean nodos y textContent (nunca innerHTML).
  function lineaWa(s) {
    const re = /`([^`\n]+)`|\*([^*\n]+)\*|_([^_\n]+)_|~([^~\n]+)~|(https?:\/\/\S+)/g;
    const salida = [];
    let ult = 0;
    let m;
    while ((m = re.exec(s)) !== null) {
      if (m.index > ult) salida.push(s.slice(ult, m.index));
      if (m[1] !== undefined) salida.push(el('code', { class: 'wa-cod' }, m[1]));
      else if (m[2] !== undefined) salida.push(el('strong', {}, m[2]));
      else if (m[3] !== undefined) salida.push(el('em', {}, m[3]));
      else if (m[4] !== undefined) salida.push(el('s', {}, m[4]));
      else salida.push(el('span', { class: 'wa-enlace' }, m[5]));
      ult = re.lastIndex;
    }
    if (ult < s.length) salida.push(s.slice(ult));
    return salida;
  }

  function textoWhatsapp(texto) {
    const partes = String(texto || '').split('```');
    const salida = [];
    for (let i = 0; i < partes.length; i++) {
      if (i % 2 === 1) {
        salida.push(el('pre', { class: 'wa-bloque' }, partes[i].replace(/^\n/, '').replace(/\n$/, '')));
        continue;
      }
      for (const linea of partes[i].split('\n')) {
        if (linea === '') { salida.push(el('div', { class: 'wa-linea' }, ' ')); continue; }
        if (linea.indexOf('> ') === 0) { salida.push(el('div', { class: 'wa-linea wa-cita' }, lineaWa(linea.slice(2)))); continue; }
        salida.push(el('div', { class: 'wa-linea' }, lineaWa(linea)));
      }
    }
    return salida;
  }

  function pintarVista(r) {
    const caja = AY.nodos.resultado;
    if (!caja) return;
    const avisos = [];
    if (r.recortado) {
      avisos.push(el('div', { class: 'caja-ambar', role: 'status' },
        el('p', {}, 'El texto supera el límite y se cortó.'),
        el('p', { class: 'ayuda' }, 'Subí el límite de caracteres o acortá los textos. Quedan completas solo las categorías que entraron.')));
    }
    if (Number(r.linea_mas_larga) > AYUDA_LINEA_MAX) {
      avisos.push(el('div', { class: 'caja-ambar', role: 'status' },
        el('p', {}, 'Hay una línea de ' + r.linea_mas_larga + ' caracteres.'),
        el('p', { class: 'ayuda' }, 'En celulares chicos, las líneas de más de ' + AYUDA_LINEA_MAX + ' caracteres se cortan mal. Acortá el título, la información o los comandos.')));
    }
    const banner = bannerVista(r.banner);
    const texto = el('div', { class: 'burbuja-texto' }, textoWhatsapp(r.texto));
    // como en el bot: con un texto de más de 1000 caracteres, el banner va en un mensaje aparte
    const burbujas = banner && r.texto.length > 1000
      ? [el('div', { class: 'burbuja' }, banner), el('div', { class: 'burbuja', style: 'margin-top: 6px' }, texto)]
      : el('div', { class: 'burbuja' }, banner, texto);
    ponerHijos(caja, [
      el('div', { class: 'burbuja-fondo' }, burbujas),
      el('dl', { class: 'vp-datos' },
        el('dt', {}, 'Caracteres'), el('dd', {}, String(r.caracteres)),
        el('dt', {}, 'Líneas'), el('dd', {}, String(r.lineas)),
        el('dt', {}, 'Línea más larga'), el('dd', {}, String(r.linea_mas_larga))),
      avisos,
    ]);
    caja.classList.remove('vp-cargando');
  }

  function programarVista() {
    clearTimeout(AY.timer);
    AY.timer = setTimeout(pedirVista, AYUDA_ESPERA_MS);
  }

  async function pedirVista() {
    clearTimeout(AY.timer);
    const mio = ++AY.seq;
    const caja = AY.nodos.resultado;
    if (!caja || !AY.cfg) return;
    caja.classList.add('vp-cargando');
    let r = null;
    let err = null;
    try {
      r = await api('POST', '/ayuda/vista', { config: copiaJSON(AY.cfg), categoria: AY.categoria, como_admin: AY.como });
    } catch (e) {
      err = e;
    }
    if (mio !== AY.seq || !AY.cfg) return;
    if (err) {
      caja.classList.remove('vp-cargando');
      ponerHijos(caja, errorCaja(err, pedirVista));
      return;
    }
    pintarVista(r);
  }

  function tocar() { pintarSucio(); programarVista(); }
  function pintarSucio() { if (AY.nodos.sucio) AY.nodos.sucio.hidden = !ayudaSucia(); }

  function enlaceUrlMala(c) {
    return !!c.enlace.activo && (!AYUDA_URL_RE.test(c.enlace.url || '') || largo(c.enlace.url) > 300);
  }

  // Revisión básica antes de guardar (el servidor valida lo demás y su texto se muestra tal cual)
  function validarAyuda() {
    const c = AY.cfg;
    if (!String(c.titulo || '').trim()) return 'El título no puede quedar vacío.';
    if (largo(c.titulo) > 200) return 'El título tiene más de 200 caracteres.';
    if (largo(c.saludo) > 1000) return 'El saludo tiene más de 1000 caracteres.';
    if (largo(c.pie) > 1000) return 'El pie tiene más de 1000 caracteres.';
    const l = c.limite_caracteres;
    if (typeof l !== 'number' || isNaN(l) || l < 300 || l > 4000) return 'El límite de caracteres tiene que estar entre 300 y 4000.';
    const d = c.descripcion_max;
    if (typeof d !== 'number' || isNaN(d) || d < AYUDA_DESC_MIN || d > AYUDA_DESC_MAX) return 'El largo de las descripciones tiene que estar entre ' + AYUDA_DESC_MIN + ' y ' + AYUDA_DESC_MAX + '.';
    if (enlaceUrlMala(c)) return 'La dirección del enlace tiene que empezar con http:// o https:// y no tener espacios.';
    if (c.enlace.activo && largo(c.enlace.texto) > 100) return 'El texto del enlace tiene más de 100 caracteres.';
    if (c.banner.tipo !== 'ninguno' && !c.banner.archivo) {
      return 'Elegí ' + (c.banner.tipo === 'imagen' ? 'una imagen' : 'un GIF') + ' para el banner, o poné «Sin banner».';
    }
    return '';
  }

  async function guardarAyuda(boton) {
    const err = AY.nodos.errorGuardar;
    const malo = validarAyuda();
    if (malo) { err.textContent = malo; err.hidden = false; return; }
    err.hidden = true;
    const enviado = JSON.stringify(AY.cfg);
    boton.disabled = true;
    try {
      await api('PUT', '/ayuda', copiaJSON(AY.cfg));
      AY.guardada = enviado;
      pintarSucio();
      aviso('Mensaje de ayuda guardado.');
    } catch (e) {
      err.textContent = e.message;   // el servidor dice qué no sirve; nada cambia
      err.hidden = false;
    } finally {
      boton.disabled = false;
    }
  }

  // Abre GET /ayuda/vista.html (la versión guardada) en otra pestaña, con la clave en la cabecera
  async function abrirVistaCompleta(ev) {
    const boton = ev && ev.currentTarget;
    const ventana = window.open('about:blank', '_blank');
    if (boton) boton.disabled = true;
    try {
      const url = await blobProtegido('/ayuda/vista.html', 'No se pudo abrir la vista.');
      if (ventana) ventana.location.href = url;
      else aviso('El navegador bloqueó la pestaña nueva. Permití las ventanas emergentes.', true);
      setTimeout(() => URL.revokeObjectURL(url), 60000);
    } catch (e) {
      if (ventana) ventana.close();
      aviso(e.message, true);
    } finally {
      if (boton) boton.disabled = false;
    }
  }

  function valoresRecomendados() {
    confirmar('¿Volver a los valores recomendados?',
      'Se cargan los valores recomendados en esta pantalla y se pierden los cambios que hiciste. No se guardan hasta que toques Guardar.',
      'Cargar recomendados', true).then((ok) => {
      if (!ok) return;
      AY.pendiente = copiaJSON(AYUDA_DEFECTO);
      mostrar(vistaActual, true);
    });
  }

  async function vistaAyuda() {
    const pendiente = AY.pendiente;
    AY.pendiente = null;
    const [datos, aj, biblio] = await Promise.all([api('GET', '/ayuda'), api('GET', '/ajustes'), api('GET', '/propios')]);
    ajustes = aj;
    propios = biblio;
    AY.datos = datos;
    AY.biblioteca = { imagen: biblio.imagenes || [], gif: biblio.gifs || [] };
    AY.prefijo = (aj.prefijos || [])[0] || '/';
    AY.guardada = JSON.stringify(completarAyuda(copiaJSON(datos.config || {})));
    AY.cfg = completarAyuda(pendiente ? copiaJSON(pendiente) : copiaJSON(datos.config || {}));
    AY.nodos = {};
    AY.campos = {};
    AY.ultimo = null;
    const c = AY.cfg;
    const n = AY.nodos;
    const nodos = [];

    if (datos.error_carga) {
      nodos.push(el('section', { class: 'error-caja', role: 'alert' },
        el('p', {}, 'No se pudo leer la configuración guardada: ' + datos.error_carga),
        el('p', { class: 'ayuda' }, 'Se muestran los valores recomendados. Hasta corregir el archivo a mano, Guardar no puede guardar nada.')));
    }
    n.sucio = el('div', { class: 'caja-ambar', role: 'status', hidden: true },
      el('p', {}, 'Hay cambios sin guardar.'),
      el('p', { class: 'ayuda' }, 'Tocá Guardar para que el bot los use. Si salís sin guardar, se pierden.'));
    nodos.push(n.sucio);
    nodos.push(el('p', { class: 'ayuda' }, 'Es lo que responde el bot cuando alguien escribe el comando de ayuda. La vista previa de abajo muestra el resultado antes de guardar.'));

    // 1. Respuesta
    nodos.push(titulo('Respuesta'));
    nodos.push(el('section', { class: 'tarjeta' },
      filaSwitch('Responder a ' + AY.prefijo + 'ayuda',
        'Muestra la lista de comandos. Apagado: no responde nada. También responden help, menu y comandos.',
        c.activo, (v) => { c.activo = v; tocar(); })));

    // 2. Banner
    n.biblio = el('div', {});
    nodos.push(titulo('Banner'));
    nodos.push(el('section', { class: 'tarjeta' },
      el('p', { class: 'ayuda' }, 'Un archivo de la biblioteca que sale arriba del mensaje. El banner y el texto salen juntos; si el texto pasa de 1000 caracteres, va aparte en un segundo mensaje.'),
      segmentos([['ninguno', 'Sin banner'], ['imagen', 'Imagen'], ['gif', 'GIF animado']], c.banner.tipo, (v) => {
        c.banner.tipo = v;
        c.banner.archivo = '';
        pintarBiblioteca();
        tocar();
      }),
      n.biblio));
    pintarBiblioteca();

    // 3. Textos
    nodos.push(titulo('Textos'));
    nodos.push(el('section', { class: 'tarjeta' },
      campoTexto(c, 'titulo', 'Título', 200, false, true, 'Primera línea del mensaje. Máximo 200 caracteres.'),
      campoTexto(c, 'saludo', 'Saludo', 1000, true, true, 'Va debajo del título. Opcional, máximo 1000.'),
      campoTexto(c, 'pie', 'Pie', 1000, true, true, 'Va al final del mensaje. Opcional, máximo 1000.'),
      el('h3', { class: 'comodines-titulo' }, 'Comodines'),
      el('p', { class: 'ayuda' }, 'Tocá un comodín para insertarlo donde está el cursor. Al responder, el bot lo cambia por el dato real:'),
      el('div', { class: 'insertar' }, AYUDA_COMODINES.map((x) => el('button', { type: 'button', class: 'boton chico', 'aria-label': 'Insertar ' + x[0], on: { click: () => insertarComodin(x[0]) } }, x[0]))),
      el('ul', { class: 'lista-simple' }, AYUDA_COMODINES.map((x) => el('li', {}, x[0] + ': ' + x[1])))));

    // 4. Información
    nodos.push(titulo('Información que se muestra'));
    nodos.push(el('section', { class: 'tarjeta' },
      el('p', { class: 'ayuda' }, 'Datos que salen debajo del título. Cada uno se enciende o se apaga.'),
      AYUDA_MOSTRAR.map((x) => filaSwitch(x[1], x[2], c.mostrar[x[0]], (v) => { c.mostrar[x[0]] = v; tocar(); }))));

    // 5. Tipografías
    nodos.push(titulo('Tipografías'));
    nodos.push(el('section', { class: 'tarjeta' },
      el('div', { class: 'caja-ambar', role: 'note' }, el('p', {}, AYUDA_AVISO_LETRAS)),
      el('p', { class: 'ayuda' }, 'Los comandos siempre se muestran tal como se escriben.'),
      AYUDA_ESTILOS.map((x) => selectorEstilo(c, x[0], x[1])),
      bloqueOpcion('Acentos en los títulos', 'Con «Dejar», un título con acentos sin convertir se muestra sin estilo, entero.',
        segmentos([['dejar', 'Dejar'], ['combinar', 'Estilizar siempre']], c.estilos.acentos, (v) => { c.estilos.acentos = v; tocar(); }))));

    // 6. Presentación
    n.orden = el('div', {});
    nodos.push(titulo('Presentación'));
    nodos.push(el('section', { class: 'tarjeta' },
      bloqueOpcion('Formato de los comandos', 'Como código pone cada comando entre comillas invertidas, por ejemplo «/s».',
        segmentos([['normal', 'Normal'], ['monoespaciado', 'Como código']], c.comandos_formato, (v) => { c.comandos_formato = v; tocar(); })),
      bloqueOpcion('Distribución', 'Amplia: el comando y, debajo, su descripción. Compacta: todo en una línea.',
        segmentos([['amplia', 'Amplia'], ['compacta', 'Compacta']], c.distribucion, (v) => { c.distribucion = v; tocar(); })),
      bloqueOpcion('Alias', 'Cuántos nombres alternativos se muestran junto al comando.',
        segmentos([['ninguno', 'Ninguno'], ['uno', 'Uno'], ['todos', 'Todos']], c.alias, (v) => { c.alias = v; tocar(); })),
      bloqueOpcion('Cómo se ven las descripciones', 'Cursiva: en _cursiva_. Normal: sin formato. Cita: con una línea a la izquierda.',
        segmentos([['cursiva', 'Cursiva'], ['normal', 'Normal'], ['cita', 'Cita']], c.descripciones_formato, (v) => { c.descripciones_formato = v; tocar(); })),
      bloqueOpcion('Largo máximo de cada descripción', 'Entre ' + AYUDA_DESC_MIN + ' y ' + AYUDA_DESC_MAX + ' caracteres. Si una descripción es más larga, se corta con «…».', campoDescMax(c)),
      bloqueOpcion('Orden de las categorías', 'Subí o bajá cada categoría. Las que no movés siguen su orden de siempre.', n.orden),
      bloqueOpcion('Categorías ocultas', 'Encendido: la categoría se muestra. Apagado: no aparece en la ayuda.',
        (AY.datos.categorias || []).map((k) => filaSwitch(k.nombre,
          k.comandos === 1 ? '1 comando' : k.comandos + ' comandos',
          c.categorias_ocultas.indexOf(k.id) < 0,
          (v) => { toggleId(c.categorias_ocultas, k.id, !v); tocar(); }))),
      bloqueOpcion('Límite de caracteres', 'Entre 300 y 4000. Si el mensaje es más largo, se corta y el bot avisa.', campoLimite(c))));
    pintarOrden();

    // 7. Enlace
    nodos.push(titulo('Enlace a la página'));
    const urlInp = el('input', { type: 'url', inputmode: 'url', 'aria-label': 'Dirección de la página' });
    urlInp.value = c.enlace.url || '';
    const urlErr = el('small', { class: 'error-campo', hidden: true }, 'Tiene que empezar con http:// o https:// y no tener espacios.');
    const pintarUrl = () => { urlErr.hidden = !enlaceUrlMala(c); };
    urlInp.addEventListener('input', () => { c.enlace.url = urlInp.value; pintarUrl(); tocar(); });
    pintarUrl();
    const cuerpoEnlace = el('div', { hidden: !c.enlace.activo },
      campoTexto(c.enlace, 'texto', 'Texto antes del enlace', 100, false, false, 'Por ejemplo: Guía y descargas:'),
      (function () { const l = campo('Dirección de la página', urlInp, 'Va al final del mensaje.'); l.appendChild(urlErr); return l; })());
    nodos.push(el('section', { class: 'tarjeta' },
      filaSwitch('Mostrar enlace', 'Va al final del mensaje, con la dirección de la guía.', c.enlace.activo, (v) => {
        c.enlace.activo = v;
        cuerpoEnlace.hidden = !v;
        pintarUrl();
        tocar();
      }),
      cuerpoEnlace));

    // 8. Vista previa
    n.resultado = el('div', {}, cargando('Preparando la vista…'));
    nodos.push(titulo('Vista previa'));
    nodos.push(el('section', { class: 'tarjeta vista-previa' },
      el('p', { class: 'ayuda' }, 'Se actualiza sola al cambiar algo, unos segundos después. Es solo una prueba: no guarda nada.'),
      bloqueOpcion('Ver como', 'Administrador muestra también /bot on y /bot off.',
        segmentos([['admin', 'Administrador'], ['usuario', 'Usuario común']], AY.como ? 'admin' : 'usuario', (v) => { AY.como = v === 'admin'; tocar(); })),
      campo('Categoría', selectorCategoria()),
      n.resultado,
      el('button', { type: 'button', class: 'boton', on: { click: abrirVistaCompleta } }, 'Abrir vista completa'),
      el('p', { class: 'ayuda' }, 'Abre la versión guardada en otra pestaña. No muestra lo que cambiaste aquí: para verlo, guardá primero.')));

    // Guardar
    n.errorGuardar = el('p', { class: 'error-form', role: 'alert', hidden: true });
    nodos.push(n.errorGuardar);
    nodos.push(el('div', { class: 'botones' },
      el('button', { type: 'button', class: 'boton principal', on: { click: (ev) => guardarAyuda(ev.currentTarget) } }, 'Guardar'),
      el('button', { type: 'button', class: 'boton', on: { click: valoresRecomendados } }, 'Volver a los valores recomendados')));

    pintarSucio();
    pedirVista();
    return el('div', {}, nodos);
  }

  // ============ 6. IA ============

  async function vistaIA() {
    IA.datos = await api('GET', '/ia');
    IA.nodoSub = el('div', { class: 'ia-sub' });
    pintarSubIA();
    return el('div', {},
      cabeceraIA(),
      segmentos(SUBS, IA.sub, (v) => { IA.sub = v; pintarSubIA(); }),
      IA.nodoSub);
  }

  async function guardarIA(cambios, textoOk) {
    IA.datos = await api('PUT', '/ia', cambios);
    if (textoOk) aviso(textoOk);
    return IA.datos;
  }

  // Recarga los datos de IA y repinta solo las listas (no los formularios)
  async function recargarIA() {
    IA.datos = await api('GET', '/ia');
    if (IA.sub === 'claves') pintarClaves();
    if (IA.sub === 'prompts') { pintarPrompts(); pintarPromptChat(); }
  }

  function cabeceraIA() {
    const d = IA.datos;
    const sw = interruptor(d.activo, 'Asistente de IA encendido', async (v) => {
      await guardarIA({ activo: v }, v ? 'Asistente encendido.' : 'Asistente apagado.');
    });
    const nombre = el('input', { type: 'text', value: d.nombre || '', maxlength: 40, 'aria-label': 'Nombre del asistente' });
    const guardarNombre = el('button', { type: 'button', class: 'boton chico', on: { click: async () => {
      const v = nombre.value.trim();
      if (!v) { aviso('El asistente necesita un nombre.', true); return; }
      try { await guardarIA({ nombre: v }, 'Nombre guardado.'); } catch (e) { aviso(e.message, true); }
    } } }, 'Guardar');
    const prompt = (d.prompts || []).find((p) => p.id === d.prompt_activo || p.texto === d.prompt_activo);
    return el('section', { class: 'tarjeta ia-cabecera' },
      el('div', { class: 'interruptor-fila' },
        el('div', { class: 'cuerpo' },
          el('div', { class: 'nombre' }, 'Asistente de IA'),
          el('div', { class: 'desc ayuda' }, d.activo ? 'Responde cuando lo llaman.' : 'Apagado: el bot no usa IA.')),
        sw),
      campo('Nombre del asistente', el('div', { class: 'fila-campo' }, nombre, guardarNombre)),
      el('p', { class: 'ayuda' }, 'Prompt en uso: ' + (prompt ? prompt.nombre : 'ninguno')));
  }

  function pintarSubIA() {
    if (!IA.nodoSub) return;
    const fabricas = { claves: seccionClaves, prompts: seccionPrompts, memoria: seccionMemoria, probar: seccionProbar };
    IA.nodoSub.replaceChildren(fabricas[IA.sub]());
  }

  function proveedorPorId(id) {
    return ((IA.datos && IA.datos.proveedores) || []).find((p) => p.id === id);
  }

  function nombreClave(c) {
    const p = proveedorPorId(c.proveedor);
    return c.etiqueta || (p ? p.nombre : c.proveedor) || 'clave';
  }

  // ---- claves ----

  function seccionClaves() {
    IA.nodoClaves = el('div', { class: 'lista-claves' });
    pintarClaves();
    return el('div', {},
      titulo('Claves de IA'),
      el('p', { class: 'ayuda' }, 'Se usa primero la clave de arriba. Si falla, pasa a la siguiente.'),
      IA.nodoClaves,
      formAgregarClave(),
      ayudaProveedores());
  }

  function pintarClaves() {
    const cont = IA.nodoClaves;
    if (!cont) return;
    const claves = (IA.datos && IA.datos.claves) || [];
    if (!claves.length) {
      cont.replaceChildren(el('p', { class: 'vacio' }, 'Todavía no hay claves. Agregá una abajo.'));
      return;
    }
    cont.replaceChildren(...claves.map((c, i) => tarjetaClave(c, i, claves.length)));
  }

  function estadoClave(c) {
    if (c.ultimo_error) return { clase: 'rojo', texto: c.ultimo_error };
    if (c.ultimo_uso) return { clase: 'verde', texto: 'Funciona' };
    return { clase: 'ambar', texto: 'Sin probar' };
  }

  function tarjetaClave(c, i, total) {
    const p = proveedorPorId(c.proveedor);
    const est = estadoClave(c);
    const rutaClave = '/ia/claves/' + encodeURIComponent(c.id);
    const btnProbar = el('button', { type: 'button', class: 'boton', on: { click: (ev) => probarClave(c, ev.currentTarget) } }, 'Probar');
    const btnModelo = el('button', { type: 'button', class: 'boton', on: { click: () => elegirModelo(c) } }, 'Elegir modelo');
    const btnEditar = el('button', { type: 'button', class: 'boton', on: { click: () => editarClave(c) } }, 'Editar');
    const btnBorrar = el('button', { type: 'button', class: 'boton peligro', on: { click: () => borrarClave(c) } }, 'Borrar');
    const subir = el('button', { type: 'button', class: 'boton', disabled: i === 0, 'aria-label': 'Subir ' + nombreClave(c), on: { click: () => moverClave(c, i - 1) } }, '↑');
    const bajar = el('button', { type: 'button', class: 'boton', disabled: i === total - 1, 'aria-label': 'Bajar ' + nombreClave(c), on: { click: () => moverClave(c, i + 1) } }, '↓');
    return el('article', { class: 'clave' },
      el('div', { class: 'clave-cab' },
        el('div', { class: 'cuerpo' },
          el('h3', {}, nombreClave(c)),
          el('div', { class: 'desc' }, p ? p.nombre : c.proveedor)),
        el('span', { class: 'etiqueta-prov' }, '#' + (i + 1)),
        el('div', { class: 'orden' }, subir, bajar)),
      el('div', { class: 'clave-dato' }, 'Clave: ', el('code', {}, c.clave || '—')),
      el('div', { class: 'clave-dato' }, 'Modelo: ', el('code', {}, c.modelo || '—')),
      el('div', { class: 'clave-fila' },
        el('span', { class: 'ayuda' }, 'Activa'),
        interruptor(c.activa, 'Activa: ' + nombreClave(c), async (v) => {
          await api('PUT', rutaClave, { activa: v });
          await recargarIA();
        })),
      el('div', { class: 'estado-clave ' + est.clase, role: 'status' },
        el('span', { class: 'punto ' + est.clase, 'aria-hidden': 'true' }),
        el('span', {}, est.texto)),
      el('div', { class: 'botones-clave' }, btnProbar, btnModelo, btnEditar, btnBorrar));
  }

  async function moverClave(c, posicion) {
    try {
      await api('PUT', '/ia/claves/' + encodeURIComponent(c.id), { posicion });
      await recargarIA();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  async function probarClave(c, boton) {
    const textoOriginal = boton.textContent;
    boton.disabled = true;
    boton.textContent = 'Probando…';
    try {
      const r = await api('POST', '/ia/claves/' + encodeURIComponent(c.id) + '/probar');
      if (r && r.ok) aviso('La clave funciona: respondió en ' + r.ms + ' ms.');
      else aviso((r && r.error) || 'La clave no funcionó.', true);
    } catch (e) {
      aviso(e.message, true);
    } finally {
      boton.disabled = false;
      boton.textContent = textoOriginal;
    }
    try { await recargarIA(); } catch (e) { aviso(e.message, true); }
  }

  async function borrarClave(c) {
    const ok = await confirmar('¿Borrar esta clave?', 'Se borra "' + nombreClave(c) + '". No se puede deshacer.', 'Borrar', true);
    if (!ok) return;
    try {
      await api('DELETE', '/ia/claves/' + encodeURIComponent(c.id));
      aviso('Clave borrada.');
      await recargarIA();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  function elegirModelo(c) {
    let todos = [];
    const buscar = el('input', { type: 'search', placeholder: 'Buscar modelo', 'aria-label': 'Buscar modelo', autocapitalize: 'off', spellcheck: false });
    const lista = el('div', { class: 'lista-modelos' }, el('p', { class: 'cargando-linea', role: 'status' }, 'Buscando modelos…'));
    const pintar = () => {
      const q = buscar.value.trim().toLowerCase();
      const sel = todos.filter((m) => !q || m.toLowerCase().includes(q));
      lista.replaceChildren(...(sel.length ? sel : [el('p', { class: 'vacio' }, 'Ningún modelo coincide.')]).map((m) =>
        el('button', { type: 'button', class: 'fila-modelo' + (m === c.modelo ? ' actual' : ''), on: { click: async () => {
          try {
            await api('PUT', '/ia/claves/' + encodeURIComponent(c.id), { modelo: m });
            aviso('Modelo cambiado a ' + m + '.');
            fin(true);
          } catch (e) {
            aviso(e.message, true);
          }
        } } }, m)));
    };
    let fin = () => {};
    buscar.addEventListener('input', () => { if (todos.length) pintar(); });
    const cuerpo = (cerrar) => {
      fin = cerrar;
      api('GET', '/ia/claves/' + encodeURIComponent(c.id) + '/modelos')
        .then((r) => { todos = (r && r.modelos) || []; pintar(); })
        .catch((e) => lista.replaceChildren(el('p', { class: 'error-form', role: 'alert' }, e.message)));
      return el('div', {}, buscar, lista);
    };
    return dialogo({ titulo: 'Elegir modelo', cuerpo, acciones: [] }).then((v) => {
      if (v) recargarIA().catch((e) => aviso(e.message, true));
    });
  }

  function editarClave(c) {
    const p = proveedorPorId(c.proveedor) || {};
    const etiqueta = el('input', { type: 'text', value: c.etiqueta || '', maxlength: 60 });
    const clave = el('input', { type: 'password', placeholder: 'Dejalo vacío para no cambiarla', autocomplete: 'off', autocapitalize: 'off', spellcheck: false });
    const modelo = el('input', { type: 'text', value: c.modelo || '', autocapitalize: 'off', spellcheck: false });
    const url = el('input', { type: 'url', value: c.url_base || '', placeholder: 'https://…/v1', inputmode: 'url' });
    const campos = [
      campo('Etiqueta', etiqueta),
      campo('Clave nueva', clave, 'Actual: ' + (c.clave || 'sin clave') + '. Dejalo vacío para mantenerla.'),
      campo('Modelo', modelo),
    ];
    const esCompatible = c.proveedor === 'compatible' || p.id === 'compatible';
    if (esCompatible) campos.push(campo('URL base', url));
    return dialogo({
      titulo: 'Editar clave',
      cuerpo: el('div', { class: 'form-cuerpo' }, campos),
      acciones: [{ texto: 'Guardar', clase: 'boton principal', alPulsar: async () => {
        const cambios = { etiqueta: etiqueta.value.trim(), modelo: modelo.value.trim() };
        if (clave.value.trim()) cambios.clave = clave.value.trim();
        if (esCompatible) cambios.url_base = url.value.trim();
        await api('PUT', '/ia/claves/' + encodeURIComponent(c.id), cambios);
        aviso('Clave guardada.');
        await recargarIA();
        return true;
      } }],
    });
  }

  function formAgregarClave() {
    const provs = (IA.datos && IA.datos.proveedores) || [];
    const selProv = el('select', { 'aria-label': 'Proveedor' }, provs.map((p) => el('option', { value: p.id }, p.nombre)));
    const etiqueta = el('input', { type: 'text', maxlength: 60, placeholder: 'Opcional, ej.: Principal' });
    const clave = el('input', { type: 'password', autocomplete: 'off', autocapitalize: 'off', spellcheck: false, placeholder: 'Pegá la clave', 'aria-describedby': 'pista-clave' });
    const modelo = el('input', { type: 'text', spellcheck: false, autocapitalize: 'off' });
    const url = el('input', { type: 'url', placeholder: 'https://…/v1', inputmode: 'url' });
    const filaUrl = el('div', { class: 'campo', hidden: true }, campo('URL base', url));
    const pista = el('small', { id: 'pista-clave', class: 'campo-aviso', role: 'status', hidden: true });
    const err = el('p', { class: 'error-form', role: 'alert', hidden: true });
    const enviar = el('button', { type: 'submit', class: 'boton principal' }, 'Guardar clave');
    const btnMostrar = el('button', { type: 'button', class: 'boton chico', 'aria-pressed': 'false' }, 'Mostrar');
    const pegar = el('button', { type: 'button', class: 'boton chico' }, 'Pegar');

    const revisarPrefijo = () => {
      const p = proveedorPorId(selProv.value) || {};
      const v = clave.value.trim();
      const falta = !!(v && p.prefijo_clave && !v.startsWith(p.prefijo_clave));
      pista.textContent = falta ? 'Esta clave no empieza con "' + p.prefijo_clave + '". Revisala; igual se puede guardar.' : '';
      pista.hidden = !falta;
    };
    const aplicarProveedor = () => {
      const p = proveedorPorId(selProv.value) || {};
      if (!modelo.dataset.editado) modelo.value = p.modelo_por_defecto || '';
      filaUrl.hidden = p.id !== 'compatible';
      revisarPrefijo();
    };
    selProv.addEventListener('change', aplicarProveedor);
    modelo.addEventListener('input', () => { modelo.dataset.editado = '1'; });
    clave.addEventListener('input', revisarPrefijo);
    btnMostrar.addEventListener('click', () => {
      const ver = clave.type === 'password';
      clave.type = ver ? 'text' : 'password';
      btnMostrar.textContent = ver ? 'Ocultar' : 'Mostrar';
      btnMostrar.setAttribute('aria-pressed', String(ver));
    });
    pegar.addEventListener('click', async () => {
      try {
        clave.value = ((await navigator.clipboard.readText()) || '').trim();
        clave.focus();
        revisarPrefijo();
      } catch (e) {
        aviso('No pude pegar. Mantené apretado el campo y elegí Pegar.', true);
      }
    });
    const enviarForm = async (ev) => {
      ev.preventDefault();
      err.hidden = true;
      if (!clave.value.trim()) {
        err.textContent = 'Pegá la clave del proveedor.';
        err.hidden = false;
        clave.focus();
        return;
      }
      const cuerpo = {
        proveedor: selProv.value,
        etiqueta: etiqueta.value.trim(),
        clave: clave.value.trim(),
        modelo: modelo.value.trim(),
      };
      if (!filaUrl.hidden) cuerpo.url_base = url.value.trim();
      const textoBoton = enviar.textContent;
      enviar.disabled = true;
      enviar.textContent = 'Guardando…';
      try {
        await api('POST', '/ia/claves', cuerpo);
        clave.value = '';
        etiqueta.value = '';
        revisarPrefijo();
        aviso('Clave guardada. Probala con el botón Probar.');
        await recargarIA();
      } catch (e) {
        err.textContent = e.message;   // lo escrito se conserva
        err.hidden = false;
      } finally {
        enviar.disabled = false;
        enviar.textContent = textoBoton;
      }
    };
    aplicarProveedor();
    return el('form', { class: 'tarjeta', on: { submit: enviarForm } },
      el('h2', {}, 'Agregar clave'),
      el('p', { class: 'ayuda' }, 'Podés cargar varias claves, también del mismo proveedor.'),
      campo('Proveedor', selProv),
      campo('Etiqueta', etiqueta, 'Opcional. Sirve para distinguir las claves.'),
      campo('Clave', el('div', { class: 'fila-campo' }, clave, btnMostrar), null),
      pista,
      el('div', { class: 'botones' }, pegar),
      campo('Modelo', modelo, 'Después de guardar, podés elegir otro con "Elegir modelo".'),
      filaUrl,
      err,
      enviar);
  }

  function enlace(url, texto) {
    if (typeof url === 'string' && /^https?:\/\//.test(url)) {
      return el('a', { href: url, target: '_blank', rel: 'noopener' }, texto);
    }
    return el('span', { class: 'ayuda' }, texto + ': no disponible');
  }

  function notaGratis(p) {
    if (typeof p.gratis === 'string' && p.gratis) return el('span', { class: 'prov-gratis' }, p.gratis);
    if (p.gratis === true) return el('span', { class: 'prov-gratis' }, 'Gratis');
    if (p.gratis === false) return el('span', { class: 'prov-gratis' }, 'De pago');
    return null;
  }

  function ayudaProveedores() {
    const provs = (IA.datos && IA.datos.proveedores) || [];
    return el('details', { class: 'ayuda-prov' },
      el('summary', {}, '¿Dónde consigo una clave?'),
      provs.length
        ? provs.map((p) => el('article', { class: 'prov' },
            el('h3', {}, p.nombre),
            notaGratis(p),
            el('div', { class: 'prov-enlaces' },
              enlace(p.url_crear_clave, 'Crear clave'),
              enlace(p.url_docs, 'Documentación')),
            el('ol', { class: 'pasos-cortos' },
              el('li', {}, 'Entrá al sitio con tu cuenta.'),
              el('li', {}, 'Creá una clave nueva y copiala.'),
              el('li', {}, 'Pegala en "Agregar clave" de arriba.'))))
        : el('p', { class: 'vacio' }, 'No hay proveedores informados.'));
  }

  // ---- prompts ----

  function seccionPrompts() {
    IA.nodoPrompts = el('div', { class: 'lista-prompts' });
    IA.nodoPromptChat = el('div', { class: 'lista-prompt-chat' });
    pintarPrompts();
    pintarPromptChat();
    const cmd = comandoAsistente();
    return el('div', {},
      titulo('Prompts personalizados'),
      el('p', { class: 'ayuda' }, 'El prompt en uso define cómo habla el asistente.'),
      IA.nodoPrompts,
      el('button', { type: 'button', class: 'boton principal', on: { click: () => editarPrompt(null) } }, 'Crear prompt'),
      el('p', { class: 'ayuda lista-sep' }, 'Comodines: escribí {bot}, {nombre}, {fecha} o {hora} y el bot los reemplaza al responder por el nombre del bot, el nombre del asistente, la fecha y la hora.'),
      titulo('Prompt por chat'),
      el('p', { class: 'ayuda' }, 'En un chat, el dueño o un administrador escribe .' + cmd + ' modo <prompt>, con el nombre o el id del prompt, y ese chat usa ese prompt. Los demás chats siguen con el prompt en uso. Con .' + cmd + ' modo general, el chat vuelve al prompt en uso.'),
      IA.nodoPromptChat);
  }

  // Nombre del comando del asistente (su nombre en minúsculas, o mica).
  function comandoAsistente() {
    return ((IA.datos && IA.datos.nombre) || 'Mica').trim().toLowerCase();
  }

  function pintarPromptChat() {
    const cont = IA.nodoPromptChat;
    if (!cont) return;
    const lista = (IA.datos && IA.datos.prompt_por_chat) || [];
    if (!lista.length) {
      cont.replaceChildren(el('p', { class: 'vacio' }, 'Ningún chat tiene prompt propio: todos usan el prompt en uso.'));
      return;
    }
    cont.replaceChildren(...lista.map((a) => filaPromptChat(a)));
  }

  function filaPromptChat(a) {
    const prompts = (IA.datos && IA.datos.prompts) || [];
    const nombreChat = a.nombre || a.chat;
    const cambiar = async (prompt) => {
      try {
        IA.datos = await api('PUT', '/ia/prompt-chat', { chat: a.chat, prompt });
        aviso(prompt ? 'Prompt de ' + nombreChat + ' cambiado.' : nombreChat + ' vuelve al prompt en uso.');
      } catch (e) {
        aviso(e.message, true);
      }
      pintarPromptChat();
    };
    const sel = el('select', { 'aria-label': 'Prompt de ' + nombreChat, on: { change: () => cambiar(sel.value) } },
      prompts.map((p) => el('option', { value: p.id }, p.nombre)));
    sel.value = a.prompt;
    return el('article', { class: 'prompt' },
      el('div', { class: 'prompt-cab' }, el('h3', {}, nombreChat)),
      a.nombre ? el('p', { class: 'ayuda' }, a.chat) : null,
      el('label', { class: 'campo' }, el('span', { class: 'campo-etiqueta' }, 'Prompt'), sel),
      el('div', { class: 'botones-clave' },
        el('button', { type: 'button', class: 'boton peligro', on: { click: () => cambiar('') } }, 'Quitar')));
  }

  function pintarPrompts() {
    const cont = IA.nodoPrompts;
    if (!cont) return;
    const lista = (IA.datos && IA.datos.prompts) || [];
    if (!lista.length) {
      cont.replaceChildren(el('p', { class: 'vacio' }, 'Todavía no hay prompts. Creá uno.'));
      return;
    }
    const activo = IA.datos.prompt_activo;
    cont.replaceChildren(...lista.map((p) => {
      const enUso = p.id === activo || (typeof activo === 'string' && p.texto === activo);
      return el('article', { class: 'prompt' + (enUso ? ' activo' : '') },
        el('div', { class: 'prompt-cab' },
          el('h3', {}, p.nombre),
          enUso ? el('span', { class: 'etiqueta-uso' }, 'EN USO') : null),
        el('p', { class: 'prompt-texto' }, p.texto),
        el('div', { class: 'botones-clave' },
          el('button', { type: 'button', class: 'boton principal', disabled: enUso, on: { click: () => usarPrompt(p) } }, 'Usar este'),
          el('button', { type: 'button', class: 'boton', on: { click: () => editarPrompt(p) } }, 'Editar'),
          el('button', { type: 'button', class: 'boton peligro', on: { click: () => borrarPrompt(p) } }, 'Borrar')));
    }));
  }

  async function usarPrompt(p) {
    try {
      IA.datos = await api('PUT', '/ia', { prompt_activo: p.id });
      aviso('Prompt en uso: ' + p.nombre + '.');
      pintarPrompts();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  function editarPrompt(p) {
    const nombre = el('input', { type: 'text', value: p ? p.nombre : '', maxlength: 60 });
    const texto = el('textarea', { rows: 10, value: p ? p.texto : '' });
    return dialogo({
      titulo: p ? 'Editar prompt' : 'Nuevo prompt',
      cuerpo: el('div', { class: 'form-cuerpo' },
        campo('Nombre', nombre),
        campo('Texto', texto, 'Podés usar {bot}, {nombre}, {fecha} y {hora}.')),
      acciones: [{ texto: 'Guardar', clase: 'boton principal', alPulsar: async () => {
        const cambios = { nombre: nombre.value.trim(), texto: texto.value.trim() };
        if (!cambios.nombre || !cambios.texto) throw new Error('Completá el nombre y el texto del prompt.');
        if (p) await api('PUT', '/ia/prompts/' + encodeURIComponent(p.id), cambios);
        else await api('POST', '/ia/prompts', cambios);
        aviso('Prompt guardado.');
        await recargarIA();
        return true;
      } }],
    });
  }

  async function borrarPrompt(p) {
    const ok = await confirmar('¿Borrar este prompt?', 'Se borra "' + p.nombre + '". No se puede deshacer.', 'Borrar', true);
    if (!ok) return;
    try {
      await api('DELETE', '/ia/prompts/' + encodeURIComponent(p.id));
      aviso('Prompt borrado.');
      await recargarIA();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  // ---- memoria y límites ----

  function seccionMemoria() {
    const d = IA.datos;
    const salida = el('output', { class: 'valor-rango' });
    const mensajes = el('input', { type: 'range', min: 1, max: 30, step: 1, value: d.memoria_mensajes || 10, 'aria-label': 'Mensajes recordados por usuario' });
    const minutos = el('input', { type: 'number', inputmode: 'numeric', min: 1, step: 1, value: d.memoria_minutos || 60 });
    const limite = el('input', { type: 'number', inputmode: 'numeric', min: 0, step: 1, value: d.limite_diario != null ? d.limite_diario : 0 });
    const maxTokens = el('input', { type: 'number', inputmode: 'numeric', min: 1, step: 1, value: d.max_tokens || 300 });
    const temp = el('input', { type: 'range', min: 0, max: 2, step: 0.1, value: d.temperatura != null ? d.temperatura : 0.7, 'aria-label': 'Creatividad (temperatura)' });
    const tempSalida = el('output', { class: 'valor-rango' });
    const pintarSalidas = () => {
      salida.textContent = mensajes.value + (mensajes.value === '1' ? ' mensaje' : ' mensajes');
      tempSalida.textContent = Number(temp.value).toFixed(1);
    };
    mensajes.addEventListener('input', pintarSalidas);
    temp.addEventListener('input', pintarSalidas);
    pintarSalidas();
    const err = el('p', { class: 'error-form', role: 'alert', hidden: true });
    const guardar = el('button', { type: 'button', class: 'boton principal', on: { click: async () => {
      const cambios = {
        memoria_mensajes: Number(mensajes.value),
        memoria_minutos: Number(minutos.value),
        limite_diario: Number(limite.value),
        max_tokens: Number(maxTokens.value),
        temperatura: Number(temp.value),
      };
      const problema = !(cambios.memoria_minutos >= 1) ? 'Los minutos de memoria tienen que ser 1 o más.'
        : !(cambios.limite_diario >= 0) ? 'El límite diario no puede ser negativo (0 = sin límite).'
        : !(cambios.max_tokens >= 1) ? 'El largo máximo tiene que ser 1 o más.'
        : '';
      err.hidden = true;
      if (problema) { err.textContent = problema; err.hidden = false; return; }
      try {
        await guardarIA(cambios, 'Memoria y límites guardados.');
      } catch (e) {
        err.textContent = e.message;   // los valores escritos quedan
        err.hidden = false;
      }
    } } }, 'Guardar');
    return el('div', {},
      titulo('Memoria y límites'),
      el('label', { class: 'campo' },
        el('span', { class: 'campo-etiqueta' }, 'Mensajes recordados por usuario'), salida, mensajes,
        el('small', { class: 'campo-ayuda' }, 'Entre 1 y 30. Por defecto, 10.')),
      campo('Minutos hasta olvidar', minutos, 'Pasado ese tiempo sin hablar, el bot olvida la charla.'),
      campo('Límite diario por usuario', limite, '0 = sin límite.'),
      campo('Largo máximo de la respuesta (tokens)', maxTokens),
      el('label', { class: 'campo' },
        el('span', { class: 'campo-etiqueta' }, 'Creatividad (temperatura)'), tempSalida, temp,
        el('small', { class: 'campo-ayuda' }, '0 = más preciso, 2 = más variado.')),
      err,
      guardar);
  }

  // ---- probar ----

  function seccionProbar() {
    const texto = el('textarea', { rows: 3, placeholder: 'Escribí un mensaje como si fueras un usuario del bot', 'aria-label': 'Mensaje de prueba' });
    const salida = el('div', { class: 'respuesta-caja', role: 'status', 'aria-live': 'polite' },
      el('p', { class: 'ayuda' }, 'La respuesta aparece acá.'));
    const enviar = el('button', { type: 'button', class: 'boton principal' }, 'Probar');
    enviar.addEventListener('click', async () => {
      const t = texto.value.trim();
      if (!t) { aviso('Escribí un mensaje primero.', true); return; }
      enviar.disabled = true;
      salida.replaceChildren(cargando('Pensando…'));
      try {
        const r = await api('POST', '/ia/probar', { texto: t });
        salida.replaceChildren(el('p', {}, (r && r.respuesta) || '(sin respuesta)'));
      } catch (e) {
        salida.replaceChildren(el('p', { class: 'error-form', role: 'alert' }, e.message));
      } finally {
        enviar.disabled = false;
      }
    });
    return el('div', {},
      titulo('Probar el asistente'),
      el('p', { class: 'ayuda' }, 'Usa el prompt en uso y te trata como a un usuario llamado "panel".'),
      campo('Mensaje', texto),
      enviar,
      salida);
  }

  // ============ 7. Más ============

  function vistaMas() {
    const linea = el('p', { class: 'ayuda', role: 'status' }, 'Cargando versión…');
    const cuerpoVersion = el('div', {});
    const nodos = [
      el('section', { class: 'tarjeta' },
        el('h2', {}, 'Ajustes avanzados'),
        el('p', { class: 'ayuda' }, 'Quién puede usar el bot, permitidos, paquete de stickers, prefijos, administradores y registro.'),
        el('button', { type: 'button', class: 'boton', on: { click: () => mostrar('mas/avanzados') } }, 'Abrir ajustes avanzados')),
      tarjetaActualizacion(linea),
      tarjetaRecordatorios(),
      tarjetaCuentaX(),
      tarjetaRespaldo(),
      tarjetaRegistro(),
      el('section', { class: 'tarjeta' },
        el('h2', {}, 'Versión'),
        cuerpoVersion),
    ];
    if (window.Botica) nodos.push(tarjetaHerramientas());
    cargarVersion(cuerpoVersion, linea);
    return el('div', {}, nodos);
  }

  async function vistaAjustesAvanzados() {
    ajustes = await api('GET', '/ajustes');
    return el('div', {},
      tarjetaResponder(),
      tarjetaPaquete(),
      tarjetaPrefijos(),
      tarjetaAdministradores(),
      tarjetaRAG(),
      tarjetaMensajeAyuda(),
      tarjetaRegistro());
  }

  // ---- 7a. Mis notas: notas y archivos que la IA puede leer (personales o públicas) ----

  const RAG = { datos: null, nodo: null };
  const RAG_TIPOS_ARCHIVO = '.txt,.md,.csv,.pdf,.docx,text/plain,text/markdown,text/csv,application/pdf,' +
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document';
  const RAG_QUIEN = [['personal', 'Solo yo'], ['publica', 'Cualquiera']];

  function tarjetaRAG() {
    const nodo = el('div', { class: 'rag' }, el('p', { class: 'ayuda' }, 'Cargando Mis notas…'));
    RAG.nodo = nodo;
    cargarRAG();
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Mis notas'),
      nodo);
  }

  // Trae el estado de Mis notas: si está encendido, las fuentes con su tipo y el total de caracteres
  async function cargarRAG() {
    const nodo = RAG.nodo;
    if (!nodo) return;
    try {
      RAG.datos = await api('GET', '/rag');
      pintarRAG();
    } catch (e) {
      nodo.replaceChildren(el('p', { class: 'error-form' }, e.message));
    }
  }

  // Selector de quién puede usar una nota o archivo: Solo yo (personal) o Cualquiera (publica)
  function selectorQuienRAG() {
    const sel = el('select', { 'aria-label': 'Quién la puede usar' },
      RAG_QUIEN.map(([valor, texto]) => el('option', { value: valor }, texto)));
    sel.value = 'personal';
    return sel;
  }

  function pintarRAG() {
    const d = RAG.datos;
    const interruptorRAG = interruptor(d.activo, 'Mis notas encendido', async (v) => {
      try {
        RAG.datos = await api('PUT', '/rag', { activo: v });
        aviso(v ? 'Mis notas: encendido.' : 'Mis notas: apagado.');
        pintarRAG();
      } catch (e) {
        aviso(e.message, true);
      }
    });
    const avisoTotal = d.aviso ? [el('p', { class: 'error-form', role: 'status' }, d.aviso)] : [];
    RAG.nodo.replaceChildren(
      el('div', { class: 'interruptor-fila' },
        el('div', { class: 'cuerpo' },
          el('div', { class: 'nombre' }, 'Mis notas'),
          el('div', { class: 'desc ayuda' }, d.activo ? 'Encendido' : 'Apagado: la IA no lee nada de acá.')),
        interruptorRAG),
      el('p', { class: 'ayuda' }, 'Personales: solo vos, en tu chat «Yo». Públicas: cualquiera, en cualquier chat.'),
      el('p', { class: 'ayuda' }, 'Para NotebookLM: exportá tus notas (Google Docs, Descargar como .docx o .txt) y subilas acá.'),
      el('p', { class: 'ayuda' }, 'Total: ' + d.total_caracteres.toLocaleString('es-AR') + ' caracteres.'),
      ...avisoTotal,
      el('div', { class: 'lista-sep sub-tarjeta' }, el('h3', {}, 'Subir archivos'), pintarSubirRAG()),
      el('div', { class: 'lista-sep sub-tarjeta' }, el('h3', {}, 'Escribir una nota'), pintarNotaRAG()),
      el('div', { class: 'lista-sep sub-tarjeta' }, el('h3', {}, 'Fuentes'), pintarFuentesRAG()));
  }

  // Subida de archivos, con quién la puede usar
  function pintarSubirRAG() {
    const archivos = el('input', { type: 'file', multiple: true, accept: RAG_TIPOS_ARCHIVO, 'aria-label': 'Archivos para subir' });
    const quien = selectorQuienRAG();
    const subir = el('button', { type: 'button', class: 'boton principal', on: { click: async () => {
      const elegidos = archivos.files ? Array.from(archivos.files) : [];
      if (!elegidos.length) { aviso('Elegí uno o más archivos.', true); return; }
      const fd = new FormData();
      fd.append('tipo', quien.value);
      for (const f of elegidos) fd.append('archivo', f, f.name);
      try {
        const r = await apiForm('/rag/fuentes', fd);
        const errores = (r.errores || []).map((x) => x.archivo + ': ' + x.error);
        aviso(errores.length ? 'Algunos archivos no entraron. ' + errores.join(' ') : 'Archivos subidos.', errores.length > 0);
        await cargarRAG();
      } catch (e) {
        aviso(e.message, true);
      }
    } } }, 'Subir archivos');
    return el('div', {},
      el('p', { class: 'ayuda' }, 'TXT, MD, CSV, PDF o DOCX, de hasta 10 MB cada uno.'),
      campo('Archivos', archivos),
      campo('Quién la puede usar', quien),
      subir);
  }

  // Escribir una nota suelta, con quién la puede usar
  function pintarNotaRAG() {
    const texto = el('textarea', { rows: 3, maxlength: 4000, 'aria-label': 'Texto de la nota' });
    const quien = selectorQuienRAG();
    const guardar = el('button', { type: 'button', class: 'boton principal', on: { click: async () => {
      const t = texto.value.trim();
      if (!t) { aviso('Escribí la nota primero.', true); return; }
      try {
        await api('POST', '/rag/nota', { texto: t, tipo: quien.value });
        aviso('Nota guardada.');
        await cargarRAG();
      } catch (e) {
        aviso(e.message, true);
      }
    } } }, 'Guardar nota');
    return el('div', {}, campo('Nota', texto), campo('Quién la puede usar', quien), guardar);
  }

  // Lista de fuentes con su tipo: cambiar el tipo (pasar a pública pide confirmar) y borrar
  function pintarFuentesRAG() {
    const fuentes = RAG.datos.fuentes;
    if (!fuentes.length) return el('p', { class: 'vacio' }, 'Todavía no hay notas ni archivos.');
    return el('div', { class: 'rag-lista' }, fuentes.map((f) => {
      const publica = f.tipo === 'publica';
      const cambiar = el('button', { type: 'button', class: 'boton chico', on: { click: () => cambiarTipoRAG(f) } },
        publica ? 'Volver a personal' : 'Hacer pública');
      const borrar = el('button', { type: 'button', class: 'boton peligro', on: { click: () => borrarFuenteRAG(f) } }, 'Borrar');
      const cuanto = f.fragmentos + (f.fragmentos === 1 ? ' fragmento' : ' fragmentos');
      return el('div', { class: 'rag-hallazgo' },
        el('div', { class: 'fuente' }, f.nombre),
        el('p', { class: 'ayuda' }, (publica ? 'Pública: cualquiera' : 'Personal: solo vos, en «Yo»') + ' · ' + cuanto + ' · ' + fechaLegible(f.creado)),
        el('div', { class: 'botones-clave' }, cambiar, borrar));
    }));
  }

  async function cambiarTipoRAG(f) {
    const pasaAPublica = f.tipo !== 'publica';
    if (pasaAPublica) {
      const ok = await confirmar('Pasar a pública', 'Cualquiera podrá consultar esta nota en cualquier chat. ¿Seguro?', 'Pasar a pública', true);
      if (!ok) return;
    }
    try {
      RAG.datos = await api('PUT', '/rag/fuentes/' + encodeURIComponent(f.id), { tipo: pasaAPublica ? 'publica' : 'personal' });
      aviso(pasaAPublica ? '«' + f.nombre + '» ahora es pública.' : '«' + f.nombre + '» ahora es personal.');
      pintarRAG();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  async function borrarFuenteRAG(f) {
    const ok = await confirmar('¿Borrar «' + f.nombre + '»?', 'Se quita y no vuelve a responder con ese contenido.', 'Borrar', true);
    if (!ok) return;
    try {
      await api('DELETE', '/rag/fuentes/' + encodeURIComponent(f.id));
      aviso('Fuente borrada.');
      await cargarRAG();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  // ---- 7c. Recordatorios pendientes: se crean por WhatsApp (.recordar); acá se ven y se borran ----

  const RECORDATORIOS = { datos: null, nodo: null };

  function tarjetaRecordatorios() {
    const nodo = el('div', { class: 'recordatorios' }, el('p', { class: 'ayuda' }, 'Cargando recordatorios…'));
    RECORDATORIOS.nodo = nodo;
    cargarRecordatorios();
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Recordatorios'),
      el('p', { class: 'ayuda' }, 'Se crean por WhatsApp con .recordar. Acá podés ver los pendientes y borrarlos.'),
      nodo);
  }

  async function cargarRecordatorios() {
    if (!RECORDATORIOS.nodo) return;
    try {
      RECORDATORIOS.datos = await api('GET', '/recordatorios');
      pintarRecordatorios();
    } catch (e) {
      RECORDATORIOS.nodo.replaceChildren(el('p', { class: 'error-form' }, e.message));
    }
  }

  function pintarRecordatorios() {
    const lista = RECORDATORIOS.datos.recordatorios;
    if (!lista.length) {
      RECORDATORIOS.nodo.replaceChildren(el('p', { class: 'ayuda' }, 'No hay recordatorios pendientes.'));
      return;
    }
    RECORDATORIOS.nodo.replaceChildren(el('div', { class: 'rag-lista' }, lista.map((r) => el('div', { class: 'rag-hallazgo' },
      el('div', {}, el('strong', {}, fechaLegible(r.vence)), ' · ' + r.chat_corto),
      el('div', {}, r.texto),
      el('button', { type: 'button', class: 'boton peligro', on: { click: () => borrarRecordatorio(r) } }, 'Borrar')))));
  }

  async function borrarRecordatorio(r) {
    const ok = await confirmar('¿Borrar este recordatorio?', 'Se quita y no avisa.', 'Borrar', true);
    if (!ok) return;
    try {
      await api('DELETE', '/recordatorios/' + encodeURIComponent(r.id));
      aviso('Recordatorio borrado.');
      await cargarRecordatorios();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  function tarjetaMensajeAyuda() {
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Mensaje de ayuda'),
      el('p', { class: 'ayuda' }, 'Lo que responde el bot al comando .ayuda: banner, textos, tipografías y vista previa.'),
      el('button', { type: 'button', class: 'boton', on: { click: () => mostrar('mas/ayuda') } }, 'Abrir mensaje de ayuda'));
  }

  function tarjetaRegistro() {
    const cuerpo = el('div', {});
    const actualizar = el('button', { type: 'button', class: 'boton chico', on: { click: () => cargarRegistro(cuerpo, actualizar) } }, 'Actualizar');
    cargarRegistro(cuerpo, actualizar);
    return el('section', { class: 'tarjeta' },
      el('div', { class: 'clave-fila' }, el('h2', {}, 'Registro de actividad'), actualizar),
      cuerpo);
  }

  async function cargarRegistro(cont, boton) {
    cont.replaceChildren(cargando('Cargando registro…'));
    if (boton) boton.disabled = true;
    try {
      const r = await api('GET', '/registro?n=100');
      const entradas = (r && r.entradas) || [];
      if (!entradas.length) {
        cont.replaceChildren(el('p', { class: 'vacio' }, 'Todavía no hay actividad registrada.'));
        return;
      }
      cont.replaceChildren(...entradas.map((en) => {
        const meta = [en.hora_corta || en.hora, en.resultado, en.duracion_ms != null ? en.duracion_ms + ' ms' : ''].filter(Boolean).join(' · ');
        return el('div', { class: 'registro-fila' },
          el('div', { class: 'texto' }, el('code', {}, en.comando || '(sin comando)')),
          el('div', { class: 'meta' }, meta));
      }));
    } catch (e) {
      cont.replaceChildren(errorCaja(e, () => cargarRegistro(cont, boton)));
    } finally {
      if (boton) boton.disabled = false;
    }
  }

  // Actualización: usa window.Botica.buscarActualizacion() si la app lo ofrece
  function tarjetaActualizacion(linea) {
    const disponible = !!(window.Botica && typeof window.Botica.buscarActualizacion === 'function');
    const resultado = el('p', { class: 'ayuda', role: 'status' });
    if (!disponible) resultado.textContent = 'Disponible solo en la app.';
    const boton = el('button', { type: 'button', class: 'boton', disabled: !disponible, on: { click: () => {
      try {
        window.Botica.buscarActualizacion();
        resultado.textContent = 'Buscando actualización…';
      } catch (e) {
        resultado.textContent = 'No se pudo buscar la actualización desde la app.';
      }
    } } }, 'Buscar actualización');
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Actualización'),
      linea,
      boton,
      resultado);
  }

  // ---- 7b. Respaldo completo: toda la configuración en un .zip (exportar, revisar, importar) ----

  const RESPALDO_AVISO_CLAVES = 'El archivo va a tener tus claves: no lo compartas.';

  function fechaLegible(iso) {
    if (!iso) return '';
    const d = new Date(iso);
    if (isNaN(d.getTime())) return String(iso);
    return d.toLocaleString('es-AR', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' });
  }

  // Texto de estado de la tarjeta: error en rojo, lo normal en gris
  function pintarEstadoRespaldo(p, texto, esError) {
    p.textContent = texto || '';
    p.className = esError ? 'error-form' : 'ayuda';
  }

  function tarjetaRespaldo() {
    const botones = [];
    const ocupar = (on) => { for (const b of botones) b.disabled = on; };

    // Exportar
    const claves = el('input', { type: 'checkbox' });
    const avisoClaves = el('p', { class: 'campo-aviso', role: 'status', hidden: true }, RESPALDO_AVISO_CLAVES);
    claves.addEventListener('change', () => { avisoClaves.hidden = !claves.checked; });
    const economia = el('input', { type: 'checkbox' });
    const notas = el('input', { type: 'checkbox', checked: true });
    const recordatorios = el('input', { type: 'checkbox' });
    const resExportar = el('p', { class: 'ayuda', role: 'status' });
    const exportar = el('button', { type: 'button', class: 'boton principal' }, 'Exportar respaldo');
    botones.push(exportar);
    exportar.addEventListener('click', async () => {
      ocupar(true);
      pintarEstadoRespaldo(resExportar, 'Guardando el respaldo…', false);
      const ruta = '/respaldo/exportar?claves=' + (claves.checked ? '1' : '0') + '&economia=' + (economia.checked ? '1' : '0') + '&rag=' + (notas.checked ? '1' : '0') + '&recordatorios=' + (recordatorios.checked ? '1' : '0');
      try {
        const r = await guardarDelMotor(ruta, 'boticaria-respaldo.zip');
        if (r.ok) pintarEstadoRespaldo(resExportar, r.mensaje || 'Respaldo guardado.', false);
        else if (r.mensaje) { pintarEstadoRespaldo(resExportar, r.mensaje, true); aviso(r.mensaje, true); }
        else pintarEstadoRespaldo(resExportar, '', false);   // cancelado
      } catch (e) {
        pintarEstadoRespaldo(resExportar, e.message, true);
      } finally {
        ocupar(false);
      }
    });

    // Importar
    const archivo = el('input', { type: 'file', accept: '.zip,application/zip', 'aria-label': 'Respaldo .zip para importar' });
    const revisar = el('button', { type: 'button', class: 'boton' }, 'Revisar respaldo');
    botones.push(revisar);
    const resImportar = el('p', { class: 'ayuda', role: 'status' });
    const zona = el('div', {});
    let analisis = null;   // { archivo: File, datos: respuesta de /respaldo/analizar }
    let botonImportar = null;   // el «Importar y reemplazar» del último análisis (se saca de botones al rehacerlo)

    // Casillas de las partes del respaldo (todas marcadas) y el botón de importar
    function pintarAnalisis(datos) {
      const casillas = (Array.isArray(datos.partes) ? datos.partes : []).map((p) => {
        const input = el('input', { type: 'checkbox', checked: true });
        return {
          id: p.id,
          nombre: p.nombre || p.id,
          input,
          nodo: el('label', { class: 'casilla-fila' }, input,
            el('span', { class: 'cuerpo' },
              el('span', { class: 'nombre' }, p.nombre || p.id),
              p.detalle ? el('span', { class: 'desc' }, p.detalle) : null)),
        };
      });
      // Cada revisión pinta un botón nuevo: el anterior ya no está en pantalla, se saca de la lista
      if (botonImportar) {
        const i = botones.indexOf(botonImportar);
        if (i >= 0) botones.splice(i, 1);
      }
      const importar = el('button', { type: 'button', class: 'boton peligro' }, 'Importar y reemplazar');
      botonImportar = importar;
      botones.push(importar);
      importar.addEventListener('click', () => importarRespaldo(casillas));
      const fecha = fechaLegible(datos.creado);
      let textoCreado = 'Respaldo creado' + (fecha ? ' el ' + fecha : '');
      if (!textoCreado.endsWith('.')) textoCreado += '.';   // «p. m.» ya termina en punto
      return el('div', { class: 'lista-sep' },
        el('p', { class: 'ayuda' }, textoCreado),
        datos.ia_con_claves ? el('p', { class: 'campo-aviso' }, RESPALDO_AVISO_CLAVES) : null,
        el('p', { class: 'ayuda' }, 'Partes del respaldo (se importan las marcadas):'),
        casillas.map((c) => c.nodo),
        importar);
    }

    async function importarRespaldo(casillas) {
      const elegidas = casillas.filter((c) => c.input.checked);
      if (!elegidas.length) { aviso('Marcá al menos una parte.', true); return; }
      const ok = await confirmar('¿Importar el respaldo?',
        'Esto reemplaza la configuración actual de las partes marcadas. ¿Seguir?', 'Importar y reemplazar', true);
      if (!ok) return;
      const fd = new FormData();
      fd.append('archivo', analisis.archivo, analisis.archivo.name);
      fd.append('partes', elegidas.map((c) => c.id).join(','));
      ocupar(true);
      pintarEstadoRespaldo(resImportar, 'Importando…', false);
      try {
        const r = await apiForm('/respaldo/importar', fd);
        const aplicadas = (r && Array.isArray(r.aplicadas)) ? r.aplicadas : [];
        const nombres = elegidas.filter((c) => aplicadas.indexOf(c.id) >= 0).map((c) => c.nombre);
        analisis = null;
        zona.replaceChildren();
        pintarEstadoRespaldo(resImportar, nombres.length
          ? 'Listo: se importó ' + nombres.join(', ') + '.'
          : 'Listo: no se aplicó ninguna parte.', false);
        await recargarTrasRespaldo(aplicadas);
      } catch (e) {
        pintarEstadoRespaldo(resImportar, e.message, true);
      } finally {
        ocupar(false);
      }
    }

    revisar.addEventListener('click', async () => {
      const f = archivo.files && archivo.files[0];
      if (!f) { aviso('Elegí primero el archivo .zip del respaldo.', true); return; }
      const fd = new FormData();
      fd.append('archivo', f, f.name);
      ocupar(true);
      analisis = null;
      zona.replaceChildren();
      pintarEstadoRespaldo(resImportar, 'Revisando el respaldo…', false);
      try {
        const datos = await apiForm('/respaldo/analizar', fd);
        analisis = { archivo: f, datos };
        pintarEstadoRespaldo(resImportar, '', false);
        zona.replaceChildren(pintarAnalisis(datos));
      } catch (e) {
        pintarEstadoRespaldo(resImportar, e.message, true);
      } finally {
        ocupar(false);
      }
    });

    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Respaldo completo'),
      el('p', { class: 'ayuda' }, 'Guarda toda la configuración en un .zip para respaldo o para pasar el bot a otro celular. La sesión de WhatsApp no se guarda: en el otro celular hay que vincular de nuevo.'),
      el('label', { class: 'casilla-fila' }, claves,
        el('span', { class: 'cuerpo' },
          el('span', { class: 'nombre' }, 'Incluir claves de IA'),
          el('span', { class: 'desc' }, 'Por defecto no van.'))),
      avisoClaves,
      el('label', { class: 'casilla-fila' }, economia,
        el('span', { class: 'cuerpo' },
          el('span', { class: 'nombre' }, 'Incluir saldos de los juegos'),
          el('span', { class: 'desc' }, 'Los saldos de las personas de los grupos. Por defecto no van.'))),
      el('label', { class: 'casilla-fila' }, notas,
        el('span', { class: 'cuerpo' },
          el('span', { class: 'nombre' }, 'Incluir mis notas'),
          el('span', { class: 'desc' }, 'Las notas y archivos de «Mis notas», con su tipo (personal o pública) y sus textos.'))),
      el('label', { class: 'casilla-fila' }, recordatorios,
        el('span', { class: 'cuerpo' },
          el('span', { class: 'nombre' }, 'Incluir recordatorios pendientes'),
          el('span', { class: 'desc' }, 'Por defecto no van: en otro celular podrían salir avisos inesperados.'))),
      exportar,
      resExportar,
      el('div', { class: 'lista-sep sub-tarjeta' },
        el('h3', {}, 'Importar un respaldo'),
        el('p', { class: 'ayuda' }, 'Elegí un respaldo .zip, revisá sus partes y después importalo. Solo se reemplazan las partes marcadas.'),
        campo('Archivo .zip', archivo),
        revisar,
        resImportar,
        zona));
  }

  // Vuelve a leer en memoria lo que cambió el respaldo (las pantallas leen de nuevo al abrirse)
  async function recargarTrasRespaldo(aplicadas) {
    const cambio = (parte) => aplicadas.indexOf(parte) >= 0;
    try {
      if (cambio('bot')) {
        ajustes = await api('GET', '/ajustes');
        await refrescarEstado();
      }
      if (cambio('ia')) IA.datos = await api('GET', '/ia');
      if (cambio('propios')) propios = await api('GET', '/propios');
      if (cambio('rag')) await cargarRAG();
      if (cambio('recordatorios')) await cargarRecordatorios();
    } catch (e) {
      aviso(e.message, true);
    }
  }

  async function cargarVersion(cont, linea) {
    cont.replaceChildren(cargando('Cargando versión…'));
    try {
      const v = await api('GET', '/version');
      if (linea) linea.textContent = 'Versión actual: ' + (v.app || (estado && estado.version) || v.nucleo || '—');
      const filas = [
        ['Núcleo', v.nucleo],
        ['WhatsApp (whatsmeow)', v.whatsmeow],
        ['Go', v.go],
        ['Sistema', [v.os, v.arch].filter(Boolean).join(' / ')],
      ];
      if (estado && estado.version) filas.unshift(['App', estado.version]);
      cont.replaceChildren(el('dl', { class: 'version' },
        filas.flatMap(([k, val]) => [el('dt', {}, k), el('dd', {}, val || '—')])));
    } catch (e) {
      if (linea) linea.textContent = 'No se pudo leer la versión.';
      cont.replaceChildren(errorCaja(e, () => cargarVersion(cont, linea)));
    }
  }

  function tarjetaHerramientas() {
    const llamar = (metodo, ok) => {
      try {
        if (window.Botica && typeof window.Botica[metodo] === 'function') {
          window.Botica[metodo]();
          if (ok) aviso(ok);
        } else {
          aviso('Esta función no está disponible en esta versión de la app.', true);
        }
      } catch (e) {
        aviso('No se pudo abrir desde la app.', true);
      }
    };
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Herramientas de la app'),
      el('button', { type: 'button', class: 'boton', on: { click: () => llamar('bateria') } }, 'Optimización de batería'),
      el('button', { type: 'button', class: 'boton', on: { click: () => llamar('compartirRegistro') } }, 'Abrir carpeta de registro'));
  }

  // ---- 7d. Cuenta de X: sesión del navegador integrado, caché y ajustes (motor: /cuenta-x; app: window.Botica) ----

  const CUENTA_X = { nodo: null };

  // Lee el estado del motor (GET /cuenta-x) y de la app (Botica.estadoCuentaX, String JSON).
  // Un 404 del motor significa motor viejo: no es un error, se muestra el aviso.
  async function leerCuentaX() {
    let motor = null;
    let sinMotor = false;
    try {
      motor = await api('GET', '/cuenta-x');
    } catch (e) {
      if (e.status === 404) sinMotor = true; else throw e;
    }
    let app = null;
    if (window.Botica && typeof window.Botica.estadoCuentaX === 'function') {
      try {
        const s = window.Botica.estadoCuentaX();
        app = typeof s === 'string' ? JSON.parse(s) : s;
      } catch (e) {
        app = null;
      }
    }
    return { motor: motor || {}, sinMotor: sinMotor, app: app || {} };
  }

  function tarjetaCuentaX() {
    const nodo = el('div', { class: 'cuenta-x' }, cargando('Cargando cuenta de X…'));
    CUENTA_X.nodo = nodo;
    cargarCuentaX();
    return el('section', { class: 'tarjeta' },
      el('h2', {}, 'Cuentas de X y TikTok'),
      nodo);
  }

  async function cargarCuentaX() {
    const nodo = CUENTA_X.nodo;
    if (!nodo) return;
    try {
      pintarCuentaX(nodo, await leerCuentaX());
    } catch (e) {
      nodo.replaceChildren(errorCaja(e, cargarCuentaX));
    }
  }

  // La app llama esto al volver de NavegadorX: si la tarjeta está en pantalla, se relee
  window.alVolverCuentaX = function () {
    const nodo = CUENTA_X.nodo;
    if (nodo && document.body.contains(nodo)) cargarCuentaX();
  };

  function pintarCuentaX(nodo, d) {
    const m = d.motor;
    const a = d.app;
    const sinMotor = d.sinMotor;
    const hayApp = !!window.Botica;
    const puede = (metodo) => !!(window.Botica && typeof window.Botica[metodo] === 'function');
    const sesion = sinMotor ? !!a.sesion : !!m.sesion;
    const vencida = !sinMotor && !!m.vencida;
    const usuario = (!sinMotor && m.usuario) || a.usuario || '';
    let estado = 'Sin sesión';
    if (vencida) estado = 'La sesión venció';
    else if (sesion) estado = usuario ? 'Sesión iniciada como @' + usuario : 'Sesión iniciada';

    const ejecutar = (metodo, textoOk) => {
      try {
        const r = window.Botica[metodo]();
        if (textoOk) aviso(textoOk);
        return r;
      } catch (e) {
        aviso('No se pudo completar desde la app.', true);
        return false;
      }
    };
    const guardarMotor = async (cambios, textoOk) => {
      const r = await api('POST', '/cuenta-x/ajustes', cambios);
      if (r) d.motor = r;
      aviso(textoOk);
    };

    const filas = [el('div', { class: 'nombre estado-cuenta-x', role: 'status' }, estado)];

    if (sinMotor) {
      filas.push(el('p', { class: 'error-form', role: 'status' }, 'Esta función necesita actualizar el motor.'));
    }

    if (!hayApp) {
      filas.push(el('p', { class: 'ayuda' }, 'Para iniciar sesión, abrí el panel desde la app del celular.'));
    }

    if (hayApp) {
      const botones = [];
      const iniciar = sesion || vencida ? 'Volver a iniciar sesión' : 'Iniciar sesión en X';
      if (puede('abrirNavegadorX')) {
        botones.push(el('button', { type: 'button', class: sesion || vencida ? 'boton' : 'boton principal',
          on: { click: () => ejecutar('abrirNavegadorX') } }, iniciar));
      }
      if (sesion || vencida) {
        if (puede('cerrarSesionX')) {
          botones.push(el('button', { type: 'button', class: 'boton peligro', on: { click: async () => {
            const ok = await confirmar('¿Cerrar la sesión de X?',
              'Se borra la sesión de X de la app. Cerrar acá no cierra la sesión en X: para eso, cerrala también desde X.',
              'Cerrar sesión', true);
            if (!ok) return;
            const cerrada = ejecutar('cerrarSesionX');
            if (cerrada === true) aviso('Sesión de X cerrada.');
            else if (cerrada === false) aviso('No se pudo cerrar la sesión.', true);
            await cargarCuentaX();
          } } }, 'Cerrar sesión'));
        }
      }
      if (puede('borrarCacheNavegador')) {
        botones.push(el('button', { type: 'button', class: 'boton', on: { click: async () => {
          ejecutar('borrarCacheNavegador', 'Caché de X borrada. La sesión sigue iniciada.');
          await cargarCuentaX();
        } } }, 'Borrar caché (ocupa ' + tamano(a.cache_bytes || 0) + ')'));
      }
      if (botones.length) filas.push(el('div', { class: 'botones' }, botones));
    }

    if (hayApp && puede('setAutoLimpieza')) {
      filas.push(filaSwitch('Limpieza automática semanal',
        'Borra la caché cada 7 días. La sesión se conserva.',
        !!a.auto_limpieza,
        async (v) => {
          window.Botica.setAutoLimpieza(v);
          aviso(v ? 'Limpieza automática: encendida.' : 'Limpieza automática: apagada.');
        }));
    }

    if (!sinMotor) {
      const quien = m.quien === 'todos' ? 'todos' : 'admins';
      filas.push(el('div', { class: 'interruptor-fila fila-form' },
        el('div', { class: 'cuerpo' },
          el('div', { class: 'nombre' }, 'Usar la cuenta'),
          el('div', { class: 'desc ayuda' }, 'Quién puede usar la sesión para bajar links de X. Los demás reciben el plan sin sesión.')),
        segmentos([['admins', 'Dueño y admins'], ['todos', 'Todos']], quien, async (v) => {
          try {
            await guardarMotor({ quien: v }, 'Cuenta de X: la usan ' + (v === 'todos' ? 'todos.' : 'el dueño y los admins.'));
          } catch (e) {
            aviso(e.message, true);
            await cargarCuentaX();
          }
        })));
      filas.push(filaSwitch('Plan sin sesión (vxTwitter)',
        'Sin sesión, los links de X se bajan por vxTwitter, un servicio de terceros.',
        !!m.vxtwitter,
        (v) => guardarMotor({ vxtwitter: v }, 'vxTwitter: ' + (v ? 'encendido.' : 'apagado.'))));
      filas.push(filaSwitch('Contenido sensible en grupos',
        'Apagado: en grupos no se manda contenido marcado como sensible.',
        !!m.sensible_grupos,
        (v) => guardarMotor({ sensible_grupos: v }, 'Contenido sensible en grupos: ' + (v ? 'permitido.' : 'no se manda.'))));
    }

    // TikTok: segunda sesión opcional. .ins la usa solo si no pudo bajar el link sin sesión
    if (!sinMotor && hayApp && puede('abrirNavegadorTikTok')) {
      const hayTikTok = !!m.sesion_tiktok;
      const botonesTikTok = [el('button', { type: 'button', class: 'boton',
        on: { click: () => ejecutar('abrirNavegadorTikTok') } }, hayTikTok ? 'Volver a iniciar sesión' : 'Iniciar sesión en TikTok')];
      if (hayTikTok) {
        botonesTikTok.push(el('button', { type: 'button', class: 'boton peligro', on: { click: async () => {
          const ok = await confirmar('¿Cerrar la sesión de TikTok?', 'Se borra la sesión de TikTok de la app. La de X no cambia.', 'Cerrar sesión', true);
          if (!ok) return;
          if (ejecutar('cerrarSesionTikTok') === true) aviso('Sesión de TikTok cerrada.');
          else aviso('No se pudo cerrar la sesión.', true);
          await cargarCuentaX();
        } } }, 'Cerrar sesión'));
      }
      filas.push(el('div', { class: 'nombre lista-sep', role: 'status' }, hayTikTok ? 'TikTok: sesión iniciada' : 'TikTok: sin sesión'),
        el('p', { class: 'ayuda' }, 'El bot la usa solo cuando un link de TikTok no se puede bajar sin sesión. La puede usar quien elegiste en «Usar la cuenta».'),
        el('div', { class: 'botones' }, botonesTikTok));
    }

    filas.push(el('p', { class: 'ayuda lista-sep' },
      'Conviene usar una cuenta secundaria. La app no guarda tu contraseña. Cerrar sesión acá no cierra la sesión en X: para eso, cerrala también desde X.'));

    nodo.replaceChildren(...filas);
  }

  // ============ 8. Navegación y arranque ============

  const VISTAS = { inicio: vistaInicio, comandos: vistaComandos, ia: vistaIA, mas: vistaMas };
  // Pantallas hijas: "padre" es la pestaña que queda marcada; "fn" arma el contenido
  const SUBVISTAS = {
    'comandos/grupo': { padre: 'comandos', titulo: 'Administración de grupo', fn: vistaGrupo },
    'comandos/juegos': { padre: 'comandos', titulo: 'Juegos y economía', fn: vistaJuegos },
    'comandos/avanzadas': { padre: 'comandos', titulo: 'Funciones avanzadas', fn: vistaAvanzadas },
    'comandos/propios': { padre: 'comandos', titulo: 'Comandos propios', fn: vistaPropios },
    'mas/avanzados': { padre: 'mas', titulo: 'Ajustes avanzados', fn: vistaAjustesAvanzados },
    'comandos/ayuda': { padre: 'comandos', titulo: 'Mensaje de ayuda', fn: vistaAyuda },
    'mas/ayuda': { padre: 'mas', volver: 'mas/avanzados', titulo: 'Mensaje de ayuda', fn: vistaAyuda },
  };

  async function mostrar(nombre, sinPreguntar) {
    if (!sinPreguntar && ayudaSucia()) {
      const salir = await confirmar('¿Salir sin guardar?', 'El mensaje de ayuda tiene cambios que todavía no guardaste. Si salís ahora, se pierden.', 'Salir sin guardar', true);
      if (!salir) return;
    }
    ayudaSoltar();
    const mio = ++generacion;
    const sub = SUBVISTAS[nombre];
    const padre = sub ? sub.padre : nombre;
    vistaActual = nombre;
    detenerQR();
    liberarMiniaturas();
    for (const b of document.querySelectorAll('.nav-boton')) {
      if (b.dataset.vista === padre) b.setAttribute('aria-current', 'page');
      else b.removeAttribute('aria-current');
    }
    const cont = $('#vista');
    cont.replaceChildren(cargando());
    cont.classList.add('entra');
    setTimeout(() => { if (mio === generacion) cont.classList.remove('entra'); }, 700);
    try {
      let nodo;
      if (sub) {
        const cuerpo = await sub.fn();
        nodo = el('div', {}, cabeceraSub(sub.titulo, sub.volver || padre), cuerpo);
      } else {
        nodo = await VISTAS[nombre]();
      }
      if (mio !== generacion) return;
      cont.replaceChildren(nodo);
    } catch (e) {
      if (mio !== generacion) return;
      cont.replaceChildren(errorCaja(e, () => mostrar(nombre)));
    }
  }

  function arrancar() {
    tomarClaveDeUrl();
    for (const b of document.querySelectorAll('.nav-boton')) {
      b.addEventListener('click', () => { if (vistaActual !== b.dataset.vista) mostrar(b.dataset.vista); });
    }
    document.addEventListener('visibilitychange', () => {
      if (!document.hidden) { sondear(); refrescarQR(false); }
    });
    setInterval(sondear, SONDEO_MS);
    mostrar('inicio');
    sondear();
  }

  arrancar();
})();
