# la boticaria 1.5.1 (carcasa nativa)

Carcasa Android en Java puro (sin AndroidX, Gradle ni Kotlin) que lanza el motor nativo
`libnucleo.so` y muestra su panel web en un WebView.

- `applicationId`: `ar.laboticaria.nativa` · versión en `VERSION` (1.5.1 / 151; es el único lugar)
- minSdk 24, targetSdk 34. Dos APK: `arm64-v8a` y `armeabi-v7a` (32 bits)

## Estructura

```
AndroidManifest.xml        sin versión: la pone compilar.sh desde VERSION
VERSION                    línea 1: versionName, línea 2: versionCode (y -version-app del motor)
src/ar/laboticaria/nativa/
  PrincipalActivity.java   pantalla de carga + WebView del panel + puente JS «Botica» + selector de archivos
  MotorService.java        lanza libnucleo.so, lo vigila, wake lock, wifi lock, notificación fija
  Ajustes.java             preferencias (encendido o no) y el token (X-Clave)
  Registro.java            nucleo.log (se añade, rota a 2 MB)
  RegistroProveedor.java   entrega nucleo.log a otra app (para compartir), sin FileProvider
  Actualizaciones.java     búsqueda de versiones nuevas en GitHub, cartel, descarga e instalación
  ActualizacionProveedor.java  entrega el APK descargado al instalador (permiso temporal, no exportado)
  Versiones.java           lógica pura: comparar versiones y elegir el asset (la usa tools/pruebas)
  Bateria.java             pedido de exclusión de ahorro de batería
  Arranque.java            BOOT_COMPLETED / MY_PACKAGE_REPLACED
  Vigilante.java           JobService cada 15 min: reenciende el motor si debe estar encendido
  Alarmas.java             pasa datos/alarmas.json (.alarma) al reloj de Android (setAlarmClock)
  AlarmaReceptor.java      recibe la hora y arranca AlarmaServicio
  AlarmaServicio.java      sonido de alarma en bucle al máximo, vibración y notificación con «Apagar»
  AlarmaActivity.java      pantalla completa con el botón «APAGAR»
  PlanAlarmas.java         lógica pura: qué programar y cancelar (la usa tools/pruebas)
res/                       íconos, colores (tema oscuro Neón), red (solo 127.0.0.1 en claro)
tools/compilar.sh          compila, empaqueta las bibliotecas nativas, alinea y firma
tools/firma.keystore       misma firma que app-bot-android
tools/pruebas/             prueba en la PC (sin Android) de comparación de versiones y elección del asset
apk/                       salida: la-boticaria-nativa-1.5.1-arm64.apk y la-boticaria-nativa-1.5.1-arm32.apk
```

## Cómo compilar

Desde Git Bash, en `app/`:

```
bash tools/compilar.sh           # arm64 (por defecto)
bash tools/compilar.sh arm32     # 32 bits
bash tools/compilar.sh todas     # las dos
```

Usa el JDK 17 de `app-mando-facil\.tools\jdk` y el SDK de `C:\Users\Usuario\Android\sdk`
(build-tools 34.0.0, platform android-34). El script borra `build/` al empezar y verifica antes
de compilar que las bibliotecas existan y sean del tipo (ELF 32 o 64 bits, máquina correcta).

Bibliotecas por arquitectura (origen en `boticaria-v2`):
- `nucleo\build\android\arm64-v8a\libnucleo.so` y `nucleo\build\android\armeabi-v7a\libnucleo.so`
- `terceros\youtubedl-android\0.18.1\{library,ffmpeg}\jni\<abi>\`
- `nucleo\build\android\gallerydl.zip` (igual para todas) y `library\res\raw\ytdlp`

Aviso (no detiene): si `libnucleo.so` de armeabi-v7a es más viejo que el de arm64.

### libnucleo.so de 32 bits (antes de compilar arm32)

Lo genera `nucleo\compilar.ps1`. A mano, desde `boticaria-v2\nucleo` (con la versión de `app\VERSION`):

```
GOOS=android GOARCH=arm GOARM=7 CGO_ENABLED=1 CC=<NDK>\toolchains\llvm\prebuilt\windows-x86_64\bin\armv7a-linux-androideabi24-clang.cmd go build -trimpath -ldflags "-s -w -X main.versionApp=1.5.1" -o build\android\armeabi-v7a\libnucleo.so .
```

Con `<NDK>` = `C:\Users\Usuario\Android\sdk\ndk\28.2.13676358`. Go: `C:\Users\Usuario\tools\go\bin\go.exe`.

## Actualizaciones (GitHub Releases)

- Repositorio: constante `Actualizaciones.REPOSITORIO` (`ulises47123/la-boticaria`). Si se muda, cambiar solo ahí.
- Se consulta la LISTA de releases (`/releases?per_page=30`), no solo «latest»: el repo también tiene
  releases de la app vieja (Termux, `la-boticaria-arm64.apk`, v2.x) que NO se consideran.
- Solo cuentan assets con el nombre `la-boticaria-nativa-<versión>-<arm64|arm32>.apk`
  (prefijo en `Versiones.PREFIJO_APK`). La versión sale del NOMBRE del asset, no del tag.
  Se ignoran borradores y prereleases. Se elige la versión más alta para la arquitectura del celular.
- Arquitectura: la de la biblioteca nativa de la app instalada (`nativeLibraryDir`).
- Al abrir la app (una vez por apertura, en segundo plano, en silencio sin internet): si hay una versión
  mayor que la que corre y no fue omitida, cartel «Hay una versión nueva…» con «Descargar e instalar»,
  «Omitir» y «No volver a mostrar». «No volver a mostrar» guarda SOLO esa versión; una posterior avisa igual.
  «Omitir» sin casilla: el cartel vuelve a salir la próxima vez.
- Puente JS: `Botica.buscarActualizacion()` (siempre muestra resultado; ignora «No volver a mostrar»)
  y `Botica.versionDisponible()` (la última versión conocida o "").
- Descarga a `cache/actualizacion/` con barra de progreso y botón Cancelar; solo HTTPS. Antes de instalar
  se verifica que sea un APK (cabecera ZIP) y que su paquete sea `ar.laboticaria.nativa`. La firma
  la verifica Android. Instalación con el instalador del sistema (`ActualizacionProveedor`, no exportado).
- Si Android no permite instalar de esta fuente, se abre el ajuste «Instalar apps desconocidas» para la app.
- La actualización conserva datos y la sesión de WhatsApp (misma firma). No desinstalar ni `pm clear`.

Prueba en la PC (sin Android):

```
javac -encoding UTF-8 -d <tmp> src/ar/laboticaria/nativa/Versiones.java tools/pruebas/ProbarActualizacion.java
java -cp <tmp> ProbarActualizacion tools/pruebas/releases-ejemplo.json
```

El JSON de ejemplo mezcla la v2.1.0 vieja, un borrador, una prerelease y la 1.2.0 nueva.

## Actualizar en el celular sin perder la sesión

- Instalar por encima: `adb -s <serie> install -r apk\la-boticaria-nativa-1.5.1-arm64.apk` (o `-arm32`). Mismo keystore.
- Nunca `pm clear`, nunca desinstalar, nunca `install -d`, nunca cambiar la firma: la sesión de WhatsApp
  (`datos\sesion.db`) quedaría sin efecto y habría que volver a vincular.
- Después de instalar, abrir la app (`am start`) y esperar: el núcleo conecta solo con la sesión guardada.
- No tocar «Desvincular», «Apagar» ni los botones de vinculación del panel.

## Contrato con el motor

- Bibliotecas en `lib/<abi>` (sin recomprimir: `libpython.zip.so`, `libffmpeg.zip.so`, `libytdlp.so`,
  `libgallerydl.so`). `libgallerydl.so` es el ZIP de gallery-dl (se usa con PYTHONPATH, ver `nucleo\LEEME.md`).
- Ejecutable: `<nativeLibraryDir>/libnucleo.so`, con los argumentos:
  `-datos <filesDir>/datos -puerto 8791 -temp <cacheDir>/nucleo -android-nativas <nativeLibraryDir>
  -android-base <noBackupFilesDir>/motor -clave <token> -version-app <VERSION>`
- El token son 32 hex al azar, creados una vez y guardados en SharedPreferences privadas.
- HTTP solo en `127.0.0.1:8791`, con cabecera `X-Clave`. `GET /estado` devuelve
  `{estado, preparando?, error_preparacion?, cuenta?, version?}`.
- Panel: `http://127.0.0.1:8791/panel/?clave=<token>`. El WebView solo navega dentro de
  `http://127.0.0.1:8791/`; el resto de los enlaces se abre en el navegador.
- Salida del motor: se añade a `<filesDir>/datos/nucleo.log`.

## Subir archivos desde el panel

El `<input type="file">` del panel abre el selector del sistema (`onShowFileChooser`): acepta los tipos
del atributo `accept` (imágenes, GIF, `.zip` para importar respaldos) y selección múltiple si el input la pide.
`.zip` se mapea a `application/zip` aunque el mapa del sistema no lo traiga. Volver atrás cancela.
No pide permisos de almacenamiento.

## Puente JS `Botica`

`version()`, `bateria()`, `compartirRegistro()`, `apagar()`, `encender()`, `buscarActualizacion()`,
`versionDisponible()`, `guardarDelMotor(ruta, nombreSugerido)`. El token no se expone.

`guardarDelMotor` (respaldo completo y comandos propios): abre «Guardar como» (ACTION_CREATE_DOCUMENT,
`application/zip`, nombre saneado y terminado en .zip). Si la persona elige destino, baja
`http://127.0.0.1:8791<ruta>` con `X-Clave` en un hilo propio y escribe el zip con `openOutputStream(uri, "wt")`.
`ruta` solo puede ser `/respaldo/exportar` o `/propios/exportar` (con `?...` opcional); sin `..`, sin `://`,
sin caracteres de control. Cualquier otra se ignora. Si falla (HTTP o IOException) borra el documento a medio
escribir. Al terminar llama `window.alGuardarDelMotor(ok, mensaje)` con `evaluateJavascript`: `ok=true` y
«Archivo guardado.»; cancelado = `(false, "")`; error = `(false, motivo en español)`. Un solo guardado a la vez.
El panel lo usa si existe; en un navegador de PC sigue la descarga normal.

## Pendiente de probar en el celular

Todo lo de Android sin probar en un dispositivo real: servicio en primer plano, reinicio, Vigilante,
ahorro de batería, selector de archivos, cartel de actualización, descarga e instalación (incluido el
permiso «instalar apps desconocidas»), y la versión de 32 bits.
