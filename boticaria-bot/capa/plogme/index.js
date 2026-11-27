// El bot hace `import makeWASocket, {...} from 'plogme'`. Este archivo se pone en ese lugar:
// entrega todo lo de la librería real ("plogme-real") sin cambios, salvo la función que abre la
// conexión, a la que le agrega dos cosas sin tocar el código del bot:
//   1. Vinculación con código: cuando WhatsApp pide vincular (donde la PC muestra el QR), pide el
//      código de 8 caracteres para el número que el usuario escribió en la app.
//   2. Estado: le avisa al guardián (capa/guardian.mjs) si está conectando, conectado,
//      reconectando o si WhatsApp cerró la sesión, para que la app lo muestre.
import crearConexionReal, { DisconnectReason } from 'plogme-real'

export * from 'plogme-real'

/** Le manda un aviso al guardián. Si el bot corre suelto (sin guardián) no hace nada. */
function avisar(aviso) {
  try {
    if (process.send) process.send(aviso)
  } catch {}
}

let codigoPedido = false // en toda la vida del proceso se pide un solo código
let ultima = null

// El guardián puede pedir que se cierre la sesión (desaparece de "Dispositivos vinculados")
process.on('message', (pedido) => {
  if (pedido?.tipo === 'cerrar_sesion') {
    Promise.resolve()
      .then(() => ultima?.logout())
      .catch(() => {})
      .finally(() => avisar({ tipo: 'sesion_cerrada', estado: 'pedido' }))
  }
})

function crearConexion(opciones) {
  const conexion = crearConexionReal(opciones)
  ultima = conexion
  const numero = String(process.env.BOT_NUMERO || '').replace(/\D/g, '')
  let pedidoAca = false
  avisar({ tipo: 'conectando' })

  conexion.ev.on('connection.update', ({ connection, lastDisconnect, qr }) => {
    if (qr && !pedidoAca) {
      pedidoAca = true
      if (codigoPedido) {
        // Ya se había pedido un código en una conexión anterior y no se usó: venció
        avisar({ tipo: 'codigo_vencido' })
      } else if (!numero) {
        avisar({ tipo: 'falta_numero' })
      } else {
        codigoPedido = true
        conexion
          .requestPairingCode(numero)
          .then((codigo) => avisar({ tipo: 'codigo', codigo }))
          .catch((e) => avisar({ tipo: 'error_codigo', detalle: String(e?.message || e) }))
      }
    }
    if (connection === 'open') {
      avisar({ tipo: 'conectado', numero: String(conexion.user?.id || '').split(/[:@]/)[0] })
    }
    if (connection === 'close') {
      const estado = lastDisconnect?.error?.output?.statusCode
      const cerrada = [DisconnectReason.loggedOut, 405, DisconnectReason.multideviceMismatch].includes(estado)
      avisar({ tipo: cerrada ? 'sesion_cerrada' : 'desconectado', estado: estado ?? null })
    }
  })
  return conexion
}

export { crearConexion as makeWASocket }
export default crearConexion
