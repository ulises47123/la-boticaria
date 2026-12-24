# Núcleo de La Boticaria

Servidor local en Go que envuelve whatsmeow y el bot de stickers. Escucha solo en 127.0.0.1 y
no se conecta a WhatsApp hasta que alguien lo pida por HTTP.

Módulo: `laboticaria/nucleo`.

## Paquetes

- `main.go`: flags, conversor de medios y arranque del servidor.
- `fechas/`: lo común de los lectores de fechas en español (normalizar, meses, días, calendario).
- `recordatorios/`: lector de fechas, almacén y planificador de los recordatorios.
- `wa/`: cliente whatsmeow (sesión en sesion.db), vinculación por QR o código, y envíos
  (`envio.go`: texto con id y edición, sticker, sticker con sonido, audio, audio normal,
  documento, imagen, video, circular).
- `medios/`: conversiones con ffmpeg: sticker de imagen, sticker animado, sticker con sonido,
  sticker de texto, sticker a imagen, video circular, miniatura, dimensiones y lector de
  dimensiones WebP (`DimensionesWebP`).
- `bot/`: interpreta `/s`, `/sa`, `/imagen`, `/circular`, `/buscar`, `/youtube`, `/youtube-m`
  y `/ins` y arma las respuestas. Depende solo de las interfaces `Enviador`, `Conversor` y
  `Descargas`, así que se prueba con dobles. `descargas.go` tiene los comandos de descarga,
  `progreso.go` el mensaje de progreso editable y `pedidos.go` los límites.
- `propios/`: comandos que crea el usuario (respuestas con texto, imagen y GIF al azar; acciones con GIF)
  y su biblioteca de imágenes y GIF (`propios/LEEME.md`). Se abre en `<datos>/propios`.
- `juegos/`: economía, juegos de azar, interacciones con GIF y comandos de grupo (`juegos/LEEME.md`).
  Se abre en `<datos>/juegos`.
- `ayuda/`: genera el mensaje de `.ayuda` (texto, banner de la biblioteca de propios y la lista de comandos
  que responden ahora). Configuración en `<datos>/ayuda/ayuda.json` (`ayuda/LEEME.md`). El comando está en
  `bot/ayuda.go`; las rutas `/ayuda` en `api/ayuda.go`.
- `respaldo/`: respaldo completo de la configuración en un zip (bot, IA, `.ayuda`, juegos, economía y
  comandos propios): exportar, analizar e importar en dos fases con deshacer (`respaldo/LEEME.md`,
  `CONTRATO-1.3.md`). Las rutas están en `api/respaldo.go`.
- `api/`: servidor HTTP de control (autenticación por clave, Host, ajustes, panel). Las rutas de
  propios y juegos están en `api/propios.go` y `api/juegos.go` (detalle en `CONTRATO-1.2.md`).
- `panel/`: sirve los archivos de `panel/web` embebidos (`//go:embed`) en `/panel/`.
- `entorno/`: modo Android. Descomprime `libpython.zip.so` y `libffmpeg.zip.so` (con enlaces
  simbólicos) y arma rutas y variables para yt-dlp y ffmpeg.
- `red/`: resolvedor DNS (necesario en Android).
- `descargas/`: yt-dlp + ffmpeg (Buscar, VideoYoutube, Enlace) y gallery-dl para TikTok (`galeria.go`).
  Enlazado al bot por `main.go`.

## Flags

| Flag | Por defecto | Uso |
|------|-------------|-----|
| `-datos` | `datos` | Carpeta de `sesion.db` y `config.json`. |
| `-puerto` | `8791` | Puerto en 127.0.0.1. |
| `-ffmpeg` | vacío | Ruta a ffmpeg. Si está vacía se busca `ffmpeg` en el PATH. Si no hay, el bot arranca y responde que las conversiones no están disponibles. |
| `-temp` | vacío | Carpeta temporal de las conversiones (vacío = la del sistema). |
| `-fuente` | vacío | Archivo .ttf para los stickers de texto. |
| `-ytdlp` | vacío | Comando base de yt-dlp. Admite varias partes separadas por `\|`, p. ej. `/ruta/libpython.so\|/ruta/yt-dlp` en Android. Si está vacío se busca `yt-dlp` en el PATH. |
| `-gallery-dl` | vacío | Comando base de gallery-dl, para los enlaces de TikTok. Admite varias partes separadas por `\|`. Si está vacío se busca `gallery-dl` en el PATH; si no hay, los enlaces de TikTok usan solo yt-dlp. En Android lo arma `entorno.Preparar` (ver «Modo Android»). |
| `-js` | vacío | Valor para `--js-runtimes` de yt-dlp, p. ej. `node` o `quickjs:/ruta/libqjs.so`. |
| `-entorno` | — | Variable de entorno `CLAVE=valor`. Repetible. Va a yt-dlp, ffmpeg y las conversiones. |
| `-android-nativas` | vacío | Carpeta de bibliotecas nativas de la app (modo Android). Si se pone, se prepara el entorno con `entorno.Preparar`. Los flags `-ffmpeg`, `-ytdlp`, `-js` y `-entorno` explícitos ganan a los de la preparación. |
| `-android-base` | `<datos>\base` | Carpeta donde se descomprimen python y ffmpeg (`python\`, `ffmpeg\`, `tmp\`). |
| `-cuenta-x` | vacío | Carpeta de la cuenta de X (`cookies.txt`, `usuario.txt`) que escribe la app. Con sesión, gallery-dl y yt-dlp reciben `--cookies` solo para links de X. Ver `CONTRATO-CUENTA-X.md`. |
| `-clave` | vacío | Clave de acceso. Ver «Autenticación». Vacío = sin autenticación (modo PC). |
| `-version-app` | `1.4.0` | Versión de la app que lanza el núcleo. Se devuelve en `/estado.version` y `/version.app`. |

En modo Android, `-temp` por defecto es `<android-base>\temp`.

Sin yt-dlp (ni en `-ytdlp` ni en el PATH) o sin ffmpeg, los comandos de descarga responden
"Las descargas no están disponibles en esta versión."; el resto del bot sigue igual.

## Comando de ayuda

`.ayuda` (alias `help`, `menu`, `comandos`; también `/` y `!`), categoría básicos, encendible en `/ajustes`
como los demás. `.ayuda <categoría>` muestra solo esa categoría (`juegos`, `economía`, `grupo`, `avanzadas`,
`propios`). Responde con un único mensaje: texto, o imagen/GIF de la biblioteca con el texto como pie.
Reacción solo ✅. Lista solo lo que responde en ese chat (`bot/ayuda.go`). `ayuda`, `help` y `menu` están
reservados: un comando propio no puede usarlos como disparo (`comandos` también). Texto por defecto en
`CONTRATO-1.2.md`, parte 3.

## Comandos de descarga

Mismos nombres y alias que `comandos.js` de la versión de escritorio. Prefijos `/`, `.` y `!`.

| Comando | Alias | Qué hace |
|---------|-------|----------|
| `/buscar <texto o enlace>` | `play`, `musica`, `música` | Carátula (sin pie), texto `*título*` y `_artista · m:ss_`, y después el mp3 como audio (como documento si pesa más de 16 MB). |
| `/youtube-m <texto o enlace>` | `yt-m`, `ytm` | Igual que `/buscar` (usa `descargas.Buscar`). |
| `/youtube <texto o enlace>` | `yt` | Video de YouTube con pie `*título*` y duración, y miniatura. |
| `/ins <enlace>` | `insta`, `instagram`, `ig`, `tiktok`, `tt`, `descargar` | Video o fotos de cualquier página (`descargas.Contenido`). Las fotos van en orden, con el pie en la primera. |
| `/ins s <enlace>` | igual (también `/ins sticker <enlace>`) | Igual, pero todas las fotos como sticker. El video sigue como video. |
| `/circular <enlace>` | | Baja el video (YouTube o página) y lo manda como circular. |

- Progreso: un mensaje que se edita (`🔎 *Buscando…*`, `⬇️ *Descargando*: N%`, `⚙️ *Convirtiendo…*`,
  `📤 *Enviando…*`, `✅ *Listo*`, `❌ *No se pudo bajar*`). Se edita como máximo cada 3 s.
- Límites: 3 pedidos en espera por usuario y 40 en total. El mismo pedido (chat + tipo + texto)
  no se hace dos veces mientras está en curso.
- Errores de descargas (`descargas.ErrorUsuario`): al chat va solo su `Texto`. Su `Detalle` (salida de
  yt-dlp, gallery-dl o ffmpeg) va al log y al registro (campo `detalle` de `/registro`), nunca al chat.
  Los demás errores dicen "*No se pudo bajar.*" y su detalle solo va al log.
- Enlaces de TikTok (`/ins`, `/circular`): con gallery-dl (video, o fotos con música armadas en un video);
  si falla, cae a yt-dlp. Los videos de `/ins` (TikTok, Instagram, etc.) se reducen como en el escritorio:
  si el lado mayor pasa de 720 px o los fps de 30, se recodifican a 720 de lado máximo y 30 fps
  (libx264 main, yuv420p, veryfast, crf 24, AAC 128k, faststart). Los videos de YouTube no se reducen.
- Fotos de `/ins`: hasta 10 (`descargas.FotosMaximas`); si hay más, al final va "Mandé 10 de N fotos.".
  Con `ComoSticker` (transparencia o animada) o con `s` delante, se hacen sticker (animado si `Animada`);
  si la conversión falla o no hay conversor, van como imagen. Un sticker no lleva pie: el título va como
  texto aparte, justo después.

## Arranque y apagado

- Al arrancar, si hay una sesión guardada (`sesion.db`) conecta sola, salvo que exista
  `<datos>\apagado`. `POST /desconectar` crea ese archivo; `POST /conectar`, `/vincular` y
  `/vincular-qr` lo borran. Así «Apagar» sobrevive a los reinicios.
- Sin sesión guardada no se conecta hasta `POST /vincular` o `POST /vincular-qr`.

## Autenticación

- Con `-clave <token>`, todas las rutas salvo `GET /panel/*` piden la clave en la cabecera
  `X-Clave` o en la cookie `clave`. Si falta o no coincide: `401 {"error": "..."}` (comparación
  en tiempo constante).
- `GET /panel/?clave=<token>` con la clave correcta pone la cookie `clave` (HttpOnly,
  SameSite=Strict, Path=/). Con otra clave, la página se sirve igual pero sin cookie.
- Rechaza cualquier `Host` que no sea `127.0.0.1` o `localhost` (`403`; protección contra DNS
  rebinding). No envía cabeceras CORS.
- Los errores siempre son `{"error": "texto en español"}` con su código HTTP.

## Ajustes del bot (`<datos>\config.json`)

`GET /ajustes` y `PUT /ajustes` usan este JSON (en PUT, los campos ausentes no cambian):

```
{ "responder": "todos" | "solo_yo" | "lista",
  "permitidos": ["...@s.whatsapp.net", "...@g.us"],
  "prefijos": ["/", ".", "!"],
  "paquete_nombre": "...", "paquete_autor": "...",
  "comandos": { "sticker": true, "sticker_sonido": false, "diario": true, ... },
  "juegos_activos": false, "avanzadas_activas": false,
  "lista_comandos": [ {id, nombre, descripcion, ejemplo, categoria, por_defecto} ] }   (solo lectura)
```

- `responder`: `todos` = cualquier chat y remitente; `solo_yo` = solo el chat con uno mismo
  (por defecto en PC); `lista` = solo los JIDs de `permitidos`. Por defecto en la app Android: `todos`.
- Un comando apagado (`comandos.<id>: false`) se ignora en silencio: sin respuesta y sin registro.
- Comandos de juegos: un comando de juegos sin valor en `comandos` usa su valor por defecto (la mayoría
  apagados; `admitir` encendido). `juegos_activos` apaga de golpe las categorías `juegos` y `economia`;
  `avanzadas_activas` habilita `kill` y `robar`. Los dos maestros están en `false` por defecto.
- `lista_comandos` sale de la tabla `bot.ListaComandos`: `sticker`, `sticker_sonido`, `imagen`,
  `circular`, `buscar`, `youtube`, `youtube-m`, `ins`.
- Un `config.json` del formato viejo (solo `permitidos`) se migra: `lista` si tenía chats, si no `solo_yo`.
- `POST /permitidos` sigue funcionando y guarda la configuración completa.

## Endpoints (127.0.0.1)

- `GET /`: redirige a `/panel/` (requiere clave si la hay).
- `GET /panel/`: panel web (no pide clave).
- `GET /estado`: `estado` (`desconectado`, `esperando_qr`, `esperando_codigo` o `conectado`),
  `renovaciones_qr`, `cuenta` (nombre o número de la cuenta vinculada; vacío si no hay),
  `version`, `preparando` (true mientras se prepara el entorno Android) y `error_preparacion`
  (solo si la preparación falló).
- `POST /conectar`: reconecta con la sesión guardada (no vincula nada nuevo).
- `POST /vincular`, `POST /vincular-qr`: vinculan una cuenta. Requieren acción explícita.
- `POST /cerrar-sesion`: desvincula la cuenta en WhatsApp (Logout) y borra la sesión local; queda
  desconectado y listo para vincular. Si WhatsApp no confirma la baja, no borra nada y responde 502.
- `GET /qr.png`, `GET /qr.txt`: QR de vinculación.
- `GET /ajustes`, `PUT /ajustes`: ver «Ajustes del bot».
- `GET /permitidos`, `POST /permitidos`: chats permitidos (compatibilidad; ver ajustes).
- `GET /registro?n=100`: log de comandos (sin contenido de mensajes). Cada entrada trae `hora` (ISO),
  `hora_corta` (HH:MM:SS, hora local), `comando`, `resultado`, `duracion_ms` y, si fue un error de descarga,
  `detalle` (técnico, nunca se manda al chat).
- `POST /desconectar`: corta la conexión y deja el apagado marcado.
- `GET /version`: versiones del núcleo, de la app, de whatsmeow, Go y plataforma.
- `GET /propios`, `POST /propios/archivos?tipo=`, `GET|DELETE /propios/archivos/{id}`,
  `POST|PUT|DELETE /propios/comandos[/{id}]`, `GET /propios/exportar`, `POST /propios/importar`,
  `GET /juegos`, `PUT /juegos/ajustes`: ver `CONTRATO-1.2.md`.
- `GET /respaldo/exportar?claves=0|1&economia=0|1` (zip), `POST /respaldo/analizar` y `POST /respaldo/importar`
  (multipart: `archivo` y `partes`, ids separados por coma): respaldo completo, ver `CONTRATO-1.3.md`.
- `GET /ayuda`, `PUT /ayuda`, `POST /ayuda/vista`, `GET /ayuda/vista.html`: configuración de `.ayuda`
  (`CONTRATO-1.2.md`, parte 3).

## Modo Android

Lo lanza la app con `-android-nativas <lib>` y `-android-base <dir>` (y `-clave`, `-version-app`).
El servidor escucha antes de preparar nada; `/estado.preparando` es true mientras
`entorno.Preparar` descomprime python y ffmpeg (la primera vez tarda unos segundos; después no
vuelve a extraer si el ZIP no cambió: marca en `python\.marca` y `ffmpeg\.marca`). La extracción
va a una carpeta temporal que se renombra al final.

En `<lib>` deben estar `libnucleo.so`, `libpython.so`, `libffmpeg.so`, `libffprobe.so`,
`libqjs.so`, `libytdlp.so`, `libpython.zip.so` y `libffmpeg.zip.so`.

`libgallerydl.so` es opcional: es el paquete gallery-dl (un ZIP con `gallery_dl` y sus dependencias, ~1,4 MB)
que empaqueta `app\tools\compilar.sh` desde `nucleo\build\android\gallerydl.zip`. Si está, `entorno.Preparar`
devuelve `GalleryDL = {<lib>/libpython.so, "-m", "gallery_dl"}` y agrega `PYTHONPATH=<lib>/libgallerydl.so` a
las variables (Python importa desde un ZIP aunque no termine en .zip). Comprobado en el celular desde la
shell (`PYTHONPATH=<zip> python -m gallery_dl --version` y `python yt-dlp --version`, ambos bien).
Sin el archivo, los TikTok usan solo yt-dlp.

## Cómo actualizar la app sin perder la sesión

La sesión de WhatsApp está en `<filesDir>/datos/sesion.db`. Para no perderla:
- Instalar por encima con `adb install -r`, con el mismo keystore de `app\tools\firma.keystore` (lo hace `app\tools\compilar.sh`).
  Nunca `pm clear`, nunca desinstalar, nunca `-d`, nunca cambiar la firma.
- Al arrancar, el núcleo conecta solo con la sesión guardada, salvo que exista `<datos>\apagado`. Por eso
  no hay que tocar nada después de instalar: debe volver a `conectado` solo.
- `POST /cerrar-sesion` desvincula la cuenta en WhatsApp: no usarlo para actualizar.

## Compilar

Desde esta carpeta, con el Go del proyecto:

```
powershell -ExecutionPolicy Bypass -File compilar.ps1
```

Produce `build\nucleo-nuevo.exe` (Windows) y `build\android\arm64-v8a\libnucleo.so` (Android
arm64, sin cgo). La versión se fija con `-ldflags "-X main.versionApp=1.4.0"`. `build\nucleo.exe`
no se sobrescribe desde el script: si se usa en otra prueba, hay que parar el proceso antes de
copiar.

El arm de 32 bits (`build\android\armeabi-v7a\libnucleo.so`) no está en el script; se compila a mano con
`GOOS=android GOARCH=arm GOARM=7 CGO_ENABLED=1 CC=<ndk>\...\armv7a-linux-androideabi24-clang.cmd`, con
`-trimpath -ldflags "-s -w -X main.versionApp=1.4.0"`.

## Cómo subir de versión

La única fuente es `main.go`: `var versionApp = "1.4.0"`. De ahí sale todo:
- `GET /version` → `nucleo` (vía `api.Opciones.VersionNucleo`, que `main.go` llena con `versionApp`).
- `GET /version` → `app` y `GET /estado` → `version` (el flag `-version-app`, que por defecto es `versionApp`).

Para subir de versión: cambiar la constante en `main.go`, poner el mismo número en `compilar.ps1`
(`$version`) y compilar de nuevo con `-X main.versionApp=<nueva>`. No hay otra constante que tocar.

## Vinculación por QR

`wa/qr.go` y `wa/cliente.go` llaman a `ConnectContext` con `context.Background()`. El contexto de
ConnectContext es la vida de la conexión en whatsmeow (bucle de nodos, keepalive, reconexión):
un contexto con timeout que se cancelara al volver de la función cortaba el stream de vinculación
y el QR nunca llegaba. El log registra Connected, Disconnected, LoggedOut, StreamReplaced,
PairSuccess y ConnectFailure (con su razón).

## Probar

Las pruebas de `medios` y las de integración de `bot` usan ffmpeg. Se saltan si no hay ffmpeg:

```
set FFMPEG_PRUEBA=C:\Users\Usuario\Desktop\bot-stickers\node_modules\ffmpeg-static\ffmpeg.exe
go test -count=1 ./bot/ ./medios/
```

`entorno/` prueba la extracción de un ZIP armado en el propio test (archivo normal, ejecutable,
enlace simbólico y un `../fuera` que debe rechazarse). Si Windows no deja crear enlaces, esas
pruebas se saltan.

`bot/integracion_test.go` usa el conversor real y un enviador de registro: no hay red ni WhatsApp.

Descargas reales (se saltan sin las variables):

```
set YTDLP_PRUEBA=C:\Users\Usuario\Desktop\bot-stickers\bin\yt-dlp.exe
set FFMPEG_PRUEBA=C:\Users\Usuario\Desktop\bot-stickers\node_modules\ffmpeg-static\ffmpeg.exe
go test -count=1 -run TestIntegracionBuscarReal ./bot/
```

`descargas/` tiene sus propias pruebas (también con yt-dlp y ffmpeg reales).

TikTok con gallery-dl (se saltan sin las variables):

```
set GALLERYDL_PRUEBA=C:\Users\Usuario\Desktop\bot-stickers\.venv\Scripts\gallery-dl.exe
set TIKTOK_PRUEBA=https://vt.tiktok.com/ZSswDpBPP/
go test -count=1 -run "TestIntegracionTikTokGallery|TestIntegracionTikTokCircularEIns" ./descargas/ ./bot/
```

`reduccion_test.go` (descargas) genera un video 1920x1080 con lavfi y comprueba la reducción
(necesita `FFMPEG_PRUEBA`). `bot/tiktok_integracion_test.go` comprueba `.circular <enlace>` (circular 480x480)
y `/ins <enlace>` (video de lado mayor ≤ 720) con un enviador doble.

## Sticker con sonido

Igual que el bot de escritorio (`enviar-medios.js`): el mensaje es `audioStickerMessage` con un
`stickerMessage` que lleva el audio ogg/opus (sin PTT, con duración real). El `sound-sha256` del
EXIF del webp es el sha256 en base64 del mismo ogg que se sube.

## Novedades 1.2.0

- Reacciones al mensaje del pedido (`ajustes.reacciones`): ⏳ si tarda más de 1,5 s; 📤 al empezar a
  mandar el resultado de una descarga; ✅ o ❌ al terminar. Una sola reacción visible a la vez.
- Prefijos configurables (`ajustes.prefijos`, 1 a 8, de 1 a 3 caracteres, sin letras, dígitos, espacios ni `@`).
- Nombre del asistente en `lista_comandos` (`"<Nombre> (IA)"`, ejemplo `/<nombre> ...`).
- `/s` y `/sa` con enlace (en el mensaje o citado): imagen directa, o video de la página (con descargas).
  Las descargas directas no llegan a redes locales (127.0.0.0/8, 10/8, 172.16/12, 192.168/16, 169.254/16,
  ::1, fc00::/7, fe80::/10), ni por nombre ni por redirección.
- `/bot on` y `/bot off` (dueño y `ajustes.administradores`): pausa todos los comandos. Estado en
  `/estado.pausado` y `/ajustes.pausado`.
- `/estado.fase` y `/estado.progreso` para la barra de carga de WhatsApp.
- Comandos propios (`propios/`): se resuelven después de los comandos fijos y de juegos. Con prefijo reaccionan
  solo con ✅ o ❌; sin prefijo, sin reacción. Menciones reales (`@{1}` quien escribe, `@{2}` el objetivo).
  Bienvenidas y despedidas por cambios de participantes del grupo (evento `GroupInfo` de whatsmeow).
  Un GIF se manda como video MP4 con `gifPlayback`. Imágenes WEBP de la biblioteca salen como PNG.
- Juegos (`juegos/`): economía por grupo, ruleta, cara o cruz, interacciones con GIF (primero un comando propio
  de tipo `accion` con ese disparo; si no, un GIF de nekos.best, convertido a MP4 con ffmpeg, con tope de 10 s
  y, si falla, solo el texto), `/economia` con foto de perfil, y `kill` / `admitir` con las acciones de grupo
  de whatsmeow (`GetGroupInfo`, `UpdateGroupParticipants` con remove/add, `GetGroupRequestParticipants`,
  `UpdateGroupRequestParticipants` con approve).
- Conversión de GIF a MP4 para la biblioteca: `medios.Herramientas.GifAMP4` (sin audio, ≤ 480 px, ≤ 15 s, yuv420p, H.264).

Los campos nuevos están en `CONTRATO-1.2.md`.

## Prompt por chat (`/mica modo`)

Cada chat puede usar un prompt distinto del prompt en uso. Lo manejan el dueño de la cuenta y los
administradores (`ajustes.administradores`); los demás reciben "Solo los administradores pueden cambiar el modo.".

- `/mica modo` (o `.<nombre del asistente> modo`): dice qué prompt usa el chat y lista los prompts (nombre e id).
- `/mica modo <nombre o id>`: asigna ese prompt a este chat. El nombre no distingue mayúsculas ni tildes.
- `/mica modo normal` o `/mica modo general`: quita la asignación; el chat vuelve al prompt en uso.

Ojo: si la pregunta empieza con la palabra `modo` (`/mica modo de vida`), se toma como comando.
Si el prompt asignado se borra, el chat vuelve solo al prompt en uso.

Datos en `ia.json`: `promptPorChat` (clave: JID del chat sin dispositivo; valor: `prompt` y `nombre` del chat).
La API del panel tiene `GET /ia` (campo `prompt_por_chat`: `[{chat, nombre, prompt}]`) y
`PUT /ia/prompt-chat` con `{chat, prompt}` (prompt vacío lo quita; 400 si el chat no es válido o el prompt no existe).

Prompts de ejemplo nuevos: **Coqueta** (`coqueta`) y **Agresiva** (`agresiva`). Se agregan una sola vez
(`ejemplos13` en `ia.json`): si la persona los borra, no vuelven.

## Recordatorios (`.recordar`)

Crear: `.recordar <cuándo> <qué>` (alias `recordame`, `recordatorio`) o pidiéndoselo a la IA. Solo el dueño y los
administradores; los demás reciben «Los recordatorios solo los puede crear el dueño o un administrador.». Ver:
`.recordatorios` (lista numerada del chat; el dueño ve todos). Borrar: `.borrar <número>` (número de esa lista; el
creador o el dueño). Un `recordame …` a la IA se crea directo si el lector entiende la fecha.

- Lector de fechas (`recordatorios/lector.go`, sin IA, hora de la zona del celular). Las reglas y los formatos son los de
  `CONTRATO-RECORDATORIOS.md`. Lo común con «Mis notas» (normalizar, meses, días, calendario) está en `fechas/`.
- Almacén y planificador (`recordatorios/servicio.go`): `<datos>\recordatorios.json` con guardado atómico; un solo
  `time.Timer` apuntado al próximo vencimiento. Envía solo con WhatsApp conectado (al reconectar, `wa` llama a
  `AlConectar`). Atraso hasta 12 h (se marca «(atrasado, era para las H)»), reintentos a 30 s, 2 min y 10 min.
- Límites: 10 por persona, 30 por chat, 300 en total; texto de hasta 300 caracteres; entre 1 minuto y 1 año a futuro.
- En grupos se menciona (mención real, ``) solo a quien lo creó. `` va como texto.
- API (X-Clave): `GET /recordatorios`, `DELETE /recordatorios/{id}`. Respaldo: parte `recordatorios`, desmarcada por
  defecto (`/respaldo/exportar?recordatorios=1`).

## Herramientas de la IA (`/mica` y `/<asistente>`)

La IA puede pedir una acción cuando se lo piden con palabras (`/mica haceme un sticker de esto`,
`/mica poneme la canción de X`, `/mica bajá este link https://...`, `/mica anotá que el viernes hay reunión`).
Herramientas (`ia/herramientas.go`): `crear_nota(texto)`, `musica(busqueda, otras?)`, `sticker(link?)`,
`sticker_sonido(link?)`, `imagen()`, `descargar(link)`, `recordatorio(cuando, texto)`.

- La IA no ve los enlaces ni los archivos del mensaje: recibe variables (`{link1}`, `{imagen}`, `{video}`,
  `{sticker}`) y el bot las cambia por lo que hay al ejecutar (`bot/variables.go`). Las notas van como están escritas.
- Canciones descritas (una película, una escena): la IA propone nombres y busca uno; si no está segura, pregunta.
  Para contestarle hay que volver a escribir `/mica ...`.

- Una acción por mensaje y una sola vuelta: si la IA también escribió texto, se manda primero el texto y después
  se ejecuta la acción con los mismos comandos de `/nota`, `/buscar`, `/s`, `/sa`, `/imagen` e `/ins` (`bot/herramientas_ia.go`).
- Permisos (los decide el bot y los vuelve a validar al ejecutar): `crear_nota` solo el dueño; `musica`, los stickers e `imagen`
  cualquiera, con el comando encendido; `descargar` el dueño o un administrador, con `/ins` encendido.
- `descargar` solo baja un enlace que esté en el mensaje o en el citado. Los stickers necesitan una imagen, un video
  o un enlace.
- Sin usar la IA ni el cupo: bajar un enlace, hacer un sticker (con o sin sonido) y crear un recordatorio cuando el
  pedido es claro.
- Cómo se pide: tool calling nativo (formato OpenAI). Si el proveedor o el modelo rechazan `tools` (400/422), se
  reintenta una vez sin tools con la línea `ACCION: {...}` en el sistema; el modelo que no acepta tools se recuerda
  en memoria por clave y modelo. La línea ACCION nunca se muestra ni entra en la memoria de la charla.
- El razonamiento va siempre en bajo (`esfuerzoRazonamiento` en `ia/cliente.go`; no hay ajuste en el panel): `reasoning.effort`
  en OpenRouter y `reasoning_effort` en el resto. Si el modelo lo rechaza, se repite sin ese campo y se recuerda.
- Cuenta como una consulta normal de la IA. Cada uso queda en el log como `[bot] mica: herramienta <nombre>`.
- Recordatorios: la IA también tiene `recordatorio(cuando, texto)`; ver la sección «Recordatorios».
