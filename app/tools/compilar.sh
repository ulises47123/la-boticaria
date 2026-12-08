#!/usr/bin/env bash
# Compila la boticaria (carcasa nativa) sin Android Studio ni Gradle.
# Uso: bash tools/compilar.sh [arm64|arm32|todas]     (por defecto: arm64)
# La versión sale de app/VERSION (línea 1: nombre, línea 2: código). Salidas:
#   apk/la-boticaria-nativa-<versión>-arm64.apk  y/o  apk/la-boticaria-nativa-<versión>-arm32.apk
# Se puede repetir: borra build/ al empezar.
set -euo pipefail
RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$RAIZ"

ARQ_PEDIDA="${1:-arm64}"
case "$ARQ_PEDIDA" in
  arm64|arm32|todas) ;;
  *) echo "Uso: bash tools/compilar.sh [arm64|arm32|todas]"; exit 2 ;;
esac

JDK="${JAVA_HOME_APP:-/c/Users/Usuario/Music/proyectos/app-mando-facil/.tools/jdk}"
SDK="${ANDROID_HOME:-/c/Users/Usuario/Android/sdk}"
HERR="$SDK/build-tools/34.0.0"
PLATAFORMA="$SDK/platforms/android-34/android.jar"
SDK_MINIMO=24
SDK_OBJETIVO=34
CLAVE=tools/firma.keystore
ALIAS=laboticaria
CLAVE_FIRMA=android   # la misma firma que app-bot-android (si cambia, hay que desinstalar antes de actualizar)

# ---- versión: un solo lugar (app/VERSION) ----
VERSION_NOMBRE="$(sed -n 1p VERSION | tr -d ' \t\r')"
VERSION_CODIGO="$(sed -n 2p VERSION | tr -d ' \t\r')"
[[ "$VERSION_NOMBRE" =~ ^[0-9]+(\.[0-9]+)*$ ]] || { echo "ERROR: VERSION (línea 1) debe ser X.Y.Z, no '$VERSION_NOMBRE'"; exit 1; }
[[ "$VERSION_CODIGO" =~ ^[0-9]+$ ]] || { echo "ERROR: VERSION (línea 2) debe ser un número entero, no '$VERSION_CODIGO'"; exit 1; }

# Origen de las bibliotecas nativas (rutas del proyecto boticaria-v2)
BOTICA=/c/Users/Usuario/Music/proyectos/boticaria-v2
YT=$BOTICA/terceros/youtubedl-android/0.18.1
GALLERYDL=$BOTICA/nucleo/build/android/gallerydl.zip   # paquete gallery_dl (ZIP), igual para todas las arquitecturas
NUCLEO64=$BOTICA/nucleo/build/android/arm64-v8a/libnucleo.so
NUCLEO32=$BOTICA/nucleo/build/android/armeabi-v7a/libnucleo.so

# Define las listas de bibliotecas de una arquitectura: $1 = arm64 | arm32
configurar_arquitectura() {
  case "$1" in
    arm64) ABI=arm64-v8a;   ETIQUETA=arm64; NUCLEO=$NUCLEO64; MAQUINA=b700 ;;  # EM_AARCH64 = 0xb7
    arm32) ABI=armeabi-v7a; ETIQUETA=arm32; NUCLEO=$NUCLEO32; MAQUINA=2800 ;;  # EM_ARM = 0x28
  esac
  YT_LIB="$YT/library/jni/$ABI"
  YT_FF="$YT/ffmpeg/jni/$ABI"
  APK_SALIDA="apk/la-boticaria-nativa-$VERSION_NOMBRE-$ETIQUETA.apk"   # mismo patrón que busca el actualizador (Versiones.PREFIJO_APK)
  # Ya comprimidas: se guardan sin recomprimir (jar uf0)
  SIN_COMPRIMIR=(
    "$YT_LIB/libpython.zip.so|libpython.zip.so"
    "$YT_FF/libffmpeg.zip.so|libffmpeg.zip.so"
    "$YT/library/res/raw/ytdlp|libytdlp.so"
    "$GALLERYDL|libgallerydl.so"
  )
  # Se comprimen normal
  COMPRIMIDAS=(
    "$NUCLEO|libnucleo.so"
    "$YT_LIB/libpython.so|libpython.so"
    "$YT_LIB/libqjs.so|libqjs.so"
    "$YT_FF/libffmpeg.so|libffmpeg.so"
    "$YT_FF/libffprobe.so|libffprobe.so"
  )
}

# Comprueba las entradas de una arquitectura: falta algo -> se dice cuál y se detiene.
verificar_entradas() {
  configurar_arquitectura "$1"
  local par origen magia clase maquina
  for par in "${SIN_COMPRIMIR[@]}" "${COMPRIMIDAS[@]}"; do
    origen="${par%%|*}"
    [ -f "$origen" ] || { echo "ERROR: falta la biblioteca nativa ($ETIQUETA): $origen"; exit 1; }
  done
  for par in "${COMPRIMIDAS[@]}"; do
    origen="${par%%|*}"
    magia="$(head -c 4 "$origen" | od -An -tx1 | tr -d ' \n')"
    [ "$magia" = "7f454c46" ] || { echo "ERROR: $origen no es un ejecutable ELF (cabecera $magia)"; exit 1; }
    # EI_CLASS: 01 = 32 bits, 02 = 64 bits
    clase="$(od -An -tx1 -j 4 -N 1 "$origen" | tr -d ' \n')"
    if [ "$ETIQUETA" = arm64 ] && [ "$clase" != 02 ]; then echo "ERROR: $origen no es de 64 bits"; exit 1; fi
    if [ "$ETIQUETA" = arm32 ] && [ "$clase" != 01 ]; then echo "ERROR: $origen no es de 32 bits"; exit 1; fi
    # e_machine (little endian, en el byte 18)
    maquina="$(od -An -tx1 -j 18 -N 2 "$origen" | tr -d ' \n')"
    [ "$maquina" = "$MAQUINA" ] || { echo "ERROR: $origen no es para $ABI (e_machine $maquina)"; exit 1; }
  done
  # Aviso (no detiene): libnucleo.so de 32 bits más viejo que el de 64 bits. La versión dentro del
  # binario no se puede comprobar con grep (el texto aparece por otras razones): ver LEEME.md.
  if [ "$ETIQUETA" = arm32 ] && [ "$NUCLEO32" -ot "$NUCLEO64" ]; then
    echo "AVISO: libnucleo.so de armeabi-v7a es más viejo que el de arm64 (recompilarlo, ver LEEME.md)."
  fi
}

# Rutas en formato Windows para las herramientas que no son de Git Bash
win() { if command -v cygpath >/dev/null 2>&1; then cygpath -m "$1"; else echo "$1"; fi; }
PLATAFORMA_W="$(win "$PLATAFORMA")"
LAMBDAS_JAR="$(win "$HERR/core-lambda-stubs.jar")"
D8_JAR="$(win "$HERR/lib/d8.jar")"
FIRMADOR_JAR="$(win "$HERR/lib/apksigner.jar")"

# ---- comprobaciones previas: falta algo, se dice cuál ----
for f in "$JDK/bin/javac" "$JDK/bin/jar" "$JDK/bin/java" "$HERR/aapt2" "$HERR/aapt" "$HERR/zipalign" \
         "$HERR/lib/d8.jar" "$HERR/lib/apksigner.jar" "$HERR/core-lambda-stubs.jar" "$PLATAFORMA" "$CLAVE"; do
  [ -e "$f" ] || [ -e "$f.exe" ] || { echo "ERROR: falta $f"; exit 1; }
done
[ -f "$GALLERYDL" ] || { echo "ERROR: falta $GALLERYDL"; exit 1; }
[ -f "$YT/library/res/raw/ytdlp" ] || { echo "ERROR: falta $YT/library/res/raw/ytdlp"; exit 1; }
if [ "$ARQ_PEDIDA" = todas ]; then ARQS=(arm64 arm32); else ARQS=("$ARQ_PEDIDA"); fi
for a in "${ARQS[@]}"; do verificar_entradas "$a"; done

# ---- 1 a 3: recursos, Java y dex (son iguales para todas las arquitecturas) ----
rm -rf build
mkdir -p build/gen/ar/laboticaria/nativa build/clases build/dex "$(dirname "$APK_SALIDA")"

echo "1/6 Versión y recursos (versión $VERSION_NOMBRE, código $VERSION_CODIGO)"
cat > build/gen/ar/laboticaria/nativa/Version.java <<EOF
package ar.laboticaria.nativa;

/** Generado por tools/compilar.sh desde app/VERSION. No editar a mano. */
final class Version {
    static final String NOMBRE = "$VERSION_NOMBRE";
    static final int CODIGO = $VERSION_CODIGO;

    private Version() {
    }
}
EOF
"$HERR/aapt2" compile --dir res -o build/recursos.zip
"$HERR/aapt2" link -o build/sin-codigo.apk -I "$PLATAFORMA_W" \
  --manifest AndroidManifest.xml --java build/gen \
  --min-sdk-version $SDK_MINIMO --target-sdk-version $SDK_OBJETIVO \
  --version-code "$VERSION_CODIGO" --version-name "$VERSION_NOMBRE" \
  build/recursos.zip

echo "2/6 Código Java"
find src build/gen -name '*.java' > build/fuentes.txt
"$JDK/bin/javac" -encoding UTF-8 -source 8 -target 8 -Xlint:-options -Xlint:-deprecation \
  -bootclasspath "$PLATAFORMA_W" -classpath "$LAMBDAS_JAR" -d build/clases @build/fuentes.txt
"$JDK/bin/jar" cf build/clases.jar -C build/clases .

echo "3/6 Formato de Android (dex)"
"$JDK/bin/java" -cp "$D8_JAR" com.android.tools.r8.D8 --release --min-api $SDK_MINIMO \
  --lib "$PLATAFORMA_W" --output build/dex build/clases.jar

# ---- 4 a 6: por cada arquitectura pedida ----
for ARQ in "${ARQS[@]}"; do
  configurar_arquitectura "$ARQ"
  echo
  echo "== $ARQ ($ABI) =="
  D="build/$ETIQUETA"
  mkdir -p "$D/nativas/lib/$ABI"

  echo "4/6 Bibliotecas nativas (lib/$ABI)"
  for par in "${COMPRIMIDAS[@]}" "${SIN_COMPRIMIR[@]}"; do
    cp "${par%%|*}" "$D/nativas/lib/$ABI/${par##*|}"
  done
  ls -l "$D/nativas/lib/$ABI"

  echo "5/6 Empaquetado y alineado"
  cp build/sin-codigo.apk "$D/sin-firma.apk"
  cp build/dex/classes.dex "$D/classes.dex"
  (cd "$D" && "$HERR/aapt" add sin-firma.apk classes.dex >/dev/null)
  rm -f "$D/classes.dex"
  for par in "${COMPRIMIDAS[@]}"; do
    "$JDK/bin/jar" uf "$D/sin-firma.apk" -C "$D/nativas" "lib/$ABI/${par##*|}"
  done
  for par in "${SIN_COMPRIMIR[@]}"; do
    "$JDK/bin/jar" uf0 "$D/sin-firma.apk" -C "$D/nativas" "lib/$ABI/${par##*|}"
  done
  "$HERR/zipalign" -f -p 4 "$D/sin-firma.apk" "$D/alineado.apk"

  echo "6/6 Firma (v2 y v3)"
  "$JDK/bin/java" -jar "$FIRMADOR_JAR" sign --ks "$CLAVE" --ks-pass "pass:$CLAVE_FIRMA" --key-pass "pass:$CLAVE_FIRMA" \
    --ks-key-alias "$ALIAS" --v1-signing-enabled false --v2-signing-enabled true --v3-signing-enabled true \
    --out "$APK_SALIDA" "$D/alineado.apk"
  "$JDK/bin/java" -jar "$FIRMADOR_JAR" verify "$APK_SALIDA"
  rm -f "$APK_SALIDA.idsig"
  echo "Listo: $(win "$RAIZ/$APK_SALIDA")  ($(du -k "$APK_SALIDA" | cut -f1) KB)"
done
