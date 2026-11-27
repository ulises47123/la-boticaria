#!/data/data/com.termux/files/usr/bin/bash
# Instala (o actualiza) el bot de "la boticaria". Uso: bash instalar.sh
#
# Desde la 2.0 la app y Termux son la misma app: la app desarma el bot en ~/la-boticaria y corre
# este instalador en segundo plano (sin ventanas ni preguntas). Cuando termina bien, la app enciende
# el bot. Los datos (~/.laboticaria: sesión de WhatsApp, configuración, historial) no se tocan.
#
# Avance para la barrita de la app: se escribe en $BOTICARIA_AVANCE_ARCHIVO (si está).
cd "$(dirname "$0")" || exit 1

avance() { [ -n "${BOTICARIA_AVANCE_ARCHIVO:-}" ] && echo "$1" > "$BOTICARIA_AVANCE_ARCHIVO"; true; }

# Sin preguntas: apt/dpkg eligen solos y se quedan con los archivos de configuración que ya hay
export DEBIAN_FRONTEND=noninteractive
OPCIONES="-o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold"

avance 25
echo
echo "== 1 de 3: programas (Node, ffmpeg, yt-dlp) =="
if ! node -v >/dev/null 2>&1 || ! ffmpeg -version >/dev/null 2>&1 || ! command -v yt-dlp >/dev/null 2>&1; then
  # Los paquetes hay que actualizarlos ANTES de instalar: si no, los programas nuevos quedan con
  # bibliotecas viejas ("CANNOT LINK EXECUTABLE ffmpeg", "cannot get content of python-yt-dlp").
  echo "Actualizando los paquetes (la primera vez puede tardar varios minutos)..."
  # termina lo que haya quedado a medio instalar de un intento anterior
  yes | dpkg --configure -a >/dev/null 2>&1 || true
  apt-get $OPCIONES -f install -y </dev/null || true
  pkg upgrade -y $OPCIONES </dev/null || true
  # coreutils, tar y curl vienen con el bootstrap; se piden igual por si faltan.
  # procps trae pkill (para apagar la versión anterior).
  pkg install -y $OPCIONES coreutils tar curl procps nodejs-lts ffmpeg </dev/null || true
  # yt-dlp no es obligatorio: si el paquete falla se prueba con pip
  if ! command -v yt-dlp >/dev/null 2>&1; then
    pkg install -y $OPCIONES python-yt-dlp </dev/null || true
  fi
  if ! command -v yt-dlp >/dev/null 2>&1 && command -v pip >/dev/null 2>&1; then
    pip install -U yt-dlp </dev/null || true
  fi
fi
exigir() { # exigir <nombre> <comando de prueba...>
  local nombre="$1"; shift
  if ! "$@" >/dev/null 2>&1; then
    echo
    echo "ERROR: $nombre no arranca. Revisá que haya internet y tocá «Reintentar» en la app."
    echo "(Si sigue igual: panel → Avanzado → Terminal, escribí  pkg upgrade -y  y probá de nuevo.)"
    exit 1
  fi
}
exigir Node node -v
exigir ffmpeg ffmpeg -version
node -e 'if (+process.versions.node.split(".")[0] < 20) { console.error("Hace falta Node 20 o más nuevo. En la terminal: pkg upgrade nodejs-lts"); process.exit(1) }' || exit 1
command -v yt-dlp >/dev/null 2>&1 || echo "AVISO: no se pudo instalar yt-dlp. Los comandos de YouTube y de videos no van a andar."

set -e

avance 50
echo
echo "== 2 de 3: librerías del bot (necesita internet) =="
# --cpu=wasm32: instala la versión de "sharp" que funciona en el teléfono
# --legacy-peer-deps: no intenta instalar extras que acá no hacen falta
npm install --cpu=wasm32 --omit=dev --legacy-peer-deps --no-audit --no-fund </dev/null

avance 75
echo
echo "== 3 de 3: prueba (sin conectarse a WhatsApp) =="
mkdir -p "$HOME/.laboticaria" && chmod 700 "$HOME/.laboticaria"
node capa/guardian.mjs --probar </dev/null
chmod +x iniciar.sh

# Si había una versión anterior encendida, se la apaga: la app enciende la nueva cuando esto termina
pkill -f "capa/guardian.mjs" 2>/dev/null || true
sleep 1

avance 90
echo
echo "Instalado."
