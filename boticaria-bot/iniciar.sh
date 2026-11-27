#!/data/data/com.termux/files/usr/bin/bash
# Enciende el bot. Uso: bash ~/la-boticaria/iniciar.sh [clave] [--solo-panel]
# --solo-panel: solo atiende al panel de control; el bot queda apagado hasta que se lo encienda.
cd "$(dirname "$0")"
# Que el teléfono no duerma a Termux con la pantalla apagada (se suelta al apagar el bot).
# En modo solo panel no hace falta: lo pide el guardián recién cuando se enciende el bot.
case " $* " in
  *" --solo-panel "*) ;;
  *) termux-wake-lock 2>/dev/null || true ;;
esac
exec node capa/guardian.mjs "$@"
