// Formato de texto de WhatsApp. Referencia: https://faq.whatsapp.com/539178204879377
//
//   *texto*       negrita
//   _texto_       cursiva
//   ~texto~       tachado
//   `texto`       código en línea
//   ```texto```   monoespaciado (bloque)
//   - texto       lista con viñetas (también "* texto"); el espacio es obligatorio
//   1. texto      lista numerada; el espacio después del punto es obligatorio
//   > texto       cita; el espacio es obligatorio
//
// Reglas que WhatsApp no documenta pero aplica:
//   - La marca tiene que estar pegada al texto: "*hola*" funciona, "* hola *" no.
//   - Por fuera de la marca tiene que haber un espacio, un signo o el borde del renglón: "a*b*c" no se formatea.
//   - Se pueden combinar: *_negrita y cursiva_*.
//   - Listas y citas solo valen al principio del renglón.
//   - No hay forma de "escapar" una marca: si el texto trae * _ ~ ` hay que quitarlos (ver `plano`).

const MARCAS = /[*_~`]/g

/** Quita las marcas de formato de un texto ajeno (títulos, nombres) para que no rompa el mensaje. */
export function plano(texto) {
  return String(texto ?? '').replace(MARCAS, '').replace(/\s+/g, ' ').trim()
}

const envolver = (marca) => (texto) => {
  const t = plano(texto)
  return t ? `${marca}${t}${marca}` : ''
}

export const negrita = envolver('*')
export const cursiva = envolver('_')
export const tachado = envolver('~')
export const codigo = envolver('`')

/** Bloque monoespaciado; conserva los saltos de renglón. */
export function bloque(texto) {
  const t = String(texto ?? '').replace(/`/g, "'").trim()
  return t ? '```' + t + '```' : ''
}

const renglones = (texto) => String(texto ?? '').split('\n')

export const lista = (items) => items.map((i) => `- ${plano(i)}`).join('\n')
export const numerada = (items) => items.map((i, n) => `${n + 1}. ${plano(i)}`).join('\n')
export const cita = (texto) => renglones(texto).map((l) => `> ${l}`).join('\n')
