#!/data/data/com.termux/files/usr/bin/bash
# Instala el bot de "la boticaria" dentro de Termux. Uso: bash instalar.sh [clave]
# (La app lo copia con el botón «Instalar» y se pega en Termux.)
cd "$(dirname "$0")" || exit 1

# Avance para la barrita de la app (solo cuando la app actualiza sola; al pegarlo a mano no hace nada)
avance() { [ -n "${BOTICARIA_AVANCE:-}" ] && curl -s -m 3 "$BOTICARIA_AVANCE/paso/$1" >/dev/null 2>&1; true; }
fallo() {
  if [ -n "${BOTICARIA_AVANCE:-}" ]; then
    tail -n 20 actualizacion.log 2>/dev/null | curl -s -m 5 --data-binary @- "$BOTICARIA_AVANCE/error" >/dev/null 2>&1
  fi
}
trap 'codigo=$?; [ $codigo -ne 0 ] && fallo; exit $codigo' EXIT

# Primero que nada: dejar que la app le pida cosas a Termux (encender y apagar el bot).
# Va antes de instalar porque, si algo de abajo falla, sin esto la app solo muestra
# "RunCommandService requires allow-external-apps" y no hay forma de seguir desde la app.
mkdir -p "$HOME/.termux"
PROPIEDADES="$HOME/.termux/termux.properties"
touch "$PROPIEDADES"
if grep -q '^[[:space:]]*allow-external-apps' "$PROPIEDADES"; then
  sed -i 's/^[[:space:]]*allow-external-apps.*/allow-external-apps = true/' "$PROPIEDADES"
else
  echo 'allow-external-apps = true' >> "$PROPIEDADES"
fi
termux-reload-settings 2>/dev/null || true

avance 25
echo
echo "== 1 de 4: programas (Node, ffmpeg, yt-dlp) =="
if ! node -v >/dev/null 2>&1 || ! ffmpeg -version >/dev/null 2>&1 || ! command -v yt-dlp >/dev/null 2>&1; then
  # Termux hay que actualizarlo ANTES de instalar: si no, los programas nuevos quedan con
  # bibliotecas viejas ("CANNOT LINK EXECUTABLE ffmpeg", "cannot get content of python-yt-dlp").
  echo "Actualizando Termux (la primera vez puede tardar varios minutos)..."
  export DEBIAN_FRONTEND=noninteractive
  OPCIONES="-o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold"
  # termina lo que haya quedado a medio instalar de un intento anterior
  yes | dpkg --configure -a >/dev/null 2>&1 || true
  apt-get $OPCIONES -f install -y || true
  pkg upgrade -y $OPCIONES || true
  # coreutils, tar y curl vienen con Termux; se piden igual por si faltan, porque sin
  # esas herramientas la actualización automática falla sin avisar
  pkg install -y $OPCIONES coreutils tar curl nodejs-lts ffmpeg || true
  # yt-dlp no es obligatorio: si el paquete falla se prueba con pip
  if ! command -v yt-dlp >/dev/null 2>&1; then
    pkg install -y $OPCIONES python-yt-dlp || true
  fi
  if ! command -v yt-dlp >/dev/null 2>&1 && command -v pip >/dev/null 2>&1; then
    pip install -U yt-dlp || true
  fi
fi
exigir() { # exigir <nombre> <comando de prueba...>
  local nombre="$1"; shift
  if ! "$@" >/dev/null 2>&1; then
    echo
    echo "ERROR: $nombre no arranca. Escribí esto en Termux, dale Enter y cuando termine"
    echo "volvé a pegar el instalador de la app:"
    echo
    echo "  pkg upgrade -y"
    exit 1
  fi
}
exigir Node node -v
exigir ffmpeg ffmpeg -version
node -e 'if (+process.versions.node.split(".")[0] < 20) { console.error("Hace falta Node 20 o más nuevo. Corré: pkg upgrade nodejs-lts"); process.exit(1) }' || exit 1
command -v yt-dlp >/dev/null 2>&1 || echo "AVISO: no se pudo instalar yt-dlp. Los comandos de YouTube y de videos no van a andar."

set -e

avance 50
echo
echo "== 2 de 4: librerías del bot (necesita internet) =="
# --cpu=wasm32: instala la versión de "sharp" que funciona en el teléfono
# --legacy-peer-deps: no intenta instalar extras que acá no hacen falta
npm install --cpu=wasm32 --omit=dev --legacy-peer-deps --no-audit --no-fund

avance 75
echo
echo "== 3 de 4: prueba (sin conectarse a WhatsApp) =="
mkdir -p "$HOME/.laboticaria" && chmod 700 "$HOME/.laboticaria"
node capa/guardian.mjs --probar

echo
echo "== 4 de 4: permisos =="
chmod +x iniciar.sh
# (allow-external-apps ya se activó al principio; se recarga por las dudas)
termux-reload-settings 2>/dev/null || true
echo "Si la app muestra «RunCommandService requires allow-external-apps»:"
echo "cerrá Termux (botón Exit en su notificación), abrilo de nuevo y volvé a la app."

# Si había una versión anterior encendida, se la apaga para que arranque la nueva
pkill -f "capa/guardian.mjs" 2>/dev/null || true
sleep 1

avance 90
trap - EXIT
echo
echo "Instalado. Encendiendo..."
exec ./iniciar.sh "$@"
