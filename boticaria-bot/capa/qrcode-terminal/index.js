// El bot llama a qrcode.generate(qr) para dibujar el QR en la ventana. En el teléfono no hay
// dónde escanearlo: la vinculación se hace con el código de 8 caracteres (capa/plogme).
export function generate() {
  console.log('(En el teléfono no se usa QR: el código de vinculación aparece en la app.)')
}
export default { generate }
