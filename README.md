<p align="center">
  <img src="app/res/drawable-nodpi/logo.jpg" width="200" alt="La Boticaria">
</p>

# La Boticaria

Bot de WhatsApp para Android. Responde a comandos en el chat (stickers, descargas, juegos, utilidades y más).

## Descargar APK (v1.5.1)

- **ARM64 (recomendado, la mayoría de celulares actuales):** [la-boticaria-nativa-1.5.1-arm64.apk](https://github.com/ulises47123/la-boticaria/releases/download/nativa-1.5.1/la-boticaria-nativa-1.5.1-arm64.apk)
- **ARM32 (celulares más viejos):** [la-boticaria-nativa-1.5.1-arm32.apk](https://github.com/ulises47123/la-boticaria/releases/download/nativa-1.5.1/la-boticaria-nativa-1.5.1-arm32.apk)

Guía y descargas: https://ulises47123.github.io/la-boticaria-web/ · Todas las versiones: [Releases](https://github.com/ulises47123/la-boticaria/releases)

## Novedades 1.5.1

- **`/sa -f`:** sticker animado con sonido y sin fondo. Si el video tiene un fondo de un solo color (verde, azul, blanco, negro, gris…), lo saca y recorta al ras del objeto. Se puede combinar: `-f -c` (en círculo) y `-l -f` (busca el fondo dentro del rectángulo dibujado).
- **`.ayuda` más larga:** el límite de fábrica pasa de 1000 a 2000 caracteres (quien tenía el 1000 de antes pasa solo; si después elegís otro valor, se respeta). Con banner y un texto largo, el banner llega primero y el texto en un mensaje aparte.

## Novedades 1.5.0

- **`/sa -c` y `/sa -l`:** en círculo, o solo lo de adentro del rectángulo dibujado en el video.
- **`.z` y `.zz`:** juntan una imagen con un audio, una nota de voz o un video. `.z 0:40 1:10` elige el tramo del audio; sin tiempo, se saca el silencio del principio.
- **`.a`:** saca el audio en MP3.
- **`/s -b` y `/s -s`:** texto en una hoja de carpeta, y una foto rectangular partida en dos stickers.
- **`.canal`:** lo que se pide en un chat se publica también en tu canal.
- **Administración de grupos:** `.cerrar`, `.abrir`, `.promover`, `.degradar`, `.todos` y `.eliminar`.
- **`.alarma`:** hace sonar el celular del bot como un despertador.
- **`.ins` mejorado:** hasta 10 enlaces por mensaje, convierte el video que le mandes, publicaciones con varios videos, nuevo orden de métodos para TikTok y X, y aviso cuando el link está roto.
- **«Continuar con Google»** ya no queda en blanco al iniciar sesión en el navegador de cuentas.
- La IA elige las herramientas sin ver tus enlaces ni archivos; espera por etapas cuando hay muchos pedidos; hasta 200 imágenes en comandos propios; se puede volver a vincular sin reiniciar la app.

## Novedades 1.4.0

- **Cuenta de X (Twitter):** en el panel, pestaña Más, tarjeta «Cuenta de X». Iniciás sesión una vez con tu cuenta en un navegador integrado y `.ins` baja fotos y videos de X que piden iniciar sesión (por ejemplo, los marcados como sensibles). La app no guarda tu contraseña: solo la sesión, en una carpeta privada que no entra en ningún respaldo.
- **Borrar caché** del navegador con un botón (la sesión se conserva) y **limpieza automática semanal**.
- Por defecto, la sesión de X la usan solo el dueño y los administradores; se puede cambiar a «Todos».
- Sin sesión, los links de X se bajan por vxTwitter (se puede apagar). El contenido marcado como sensible no se manda en grupos, salvo que lo actives.
- Si la sesión de X se cierra, el bot te avisa una sola vez en tu chat «Yo».
- La app pesa lo mismo: usa el navegador que ya trae Android.

## Novedades 1.3.3

- **Recordatorios:** `.recordar en 20 minutos sacar la pizza`, `.recordar mañana 9:00 comprar pan` o pedíselo a la IA (`.soledad recordame el viernes a las 10 que tengo dentista`). `.recordatorios` lista y `.borrar <n>` borra. Solo dueño y administradores; el aviso llega al mismo chat.
- El bot usa la zona horaria del celular (antes la hora podía salir corrida).

## Novedades 1.3.2

- **Mis notas simple:** activado por defecto y sin asignar nada. Cada nota es Personal (solo vos, en tu chat «Yo») o Pública (cualquier chat). Si son cortas, la IA las lee enteras y dice de qué nota sacó la respuesta. `.nota <texto>` / `.nota publica <texto>`.
- **La IA usa las funciones del bot:** pedile con palabras que anote algo, ponga una canción, haga un sticker o baje un link (`.soledad bajame este video <link>`).
- Los enlaces share.google vuelven a funcionar.

## Novedades 1.3.0

- **Respaldo completo:** toda la configuración en un .zip (sin la sesión de WhatsApp), para respaldo o para pasar el bot a otro celular.
- **Cuenta de TikTok (opcional):** en la misma tarjeta que la de X. `.ins` la usa solo si un link de TikTok no se pudo bajar sin sesión.
- **Publicaciones con varios videos o con videos y fotos:** `.ins` manda todo, cada video en su mensaje (hasta 5 videos y 10 fotos en X e Instagram), y avisa si algo quedó afuera.
- **Descargas `.ins` mejoradas:** enlaces cortos (share.google, Facebook, vt.tiktok), fotos y carruseles como foto o sticker (`.ins s` fuerza sticker), planes B y C si un método falla, y videos pesados en menor calidad, comprimidos o como documento.
- **Prompt por chat:** `.<asistente> modo <prompt>` elige la personalidad de la IA en cada chat. Prompts nuevos: Coqueta y Agresiva.
- **Mis notas (RAG):** cargás notas y documentos (TXT, MD, CSV, PDF, DOCX, notas de NotebookLM) y la IA responde con esa información (simplificado en la 1.3.2).
- Ya no reacciona a comandos que no existen.

## Comandos

Usá `.menu` en el chat para ver la lista completa. Algunos ejemplos:

| Comando | Qué hace |
|---|---|
| `.s` | Imagen/video/sticker (respondiendo o con media) a sticker |
| `.s -b <texto>` | El texto escrito en una hoja de carpeta, como sticker (o respondiendo a un mensaje) |
| `.s -s` | Parte una foto rectangular en dos stickers (con la foto o respondiendo a una) |
| `.sa` | Sticker animado con el sonido de un video |
| `.sa -c` / `.sa -l` / `.sa -f` | El mismo en círculo / recortado por dentro del rectángulo dibujado en el video / sin el fondo de un solo color y recortado al ras (se pueden combinar) |
| `.a` | Saca el audio de un video o un audio en MP3 |
| `.z` | Guarda una foto, un video, un audio o una nota de voz para juntarlos (`.z borrar` empieza de nuevo). Con un audio, `.z 0:40` lo usa desde ahí y `.z 0:40 1:10` solo ese tramo; sin tiempo, `.zz` saca el silencio del principio |
| `.zz` | Une lo guardado: imagen y audio (video), imagen y nota de voz (sticker con sonido; más de 40 s, video) o imagen y video (la imagen de miniatura) |
| `.buscar <texto>` | Busca una canción en YouTube y la envía como audio |
| `.yt <url o texto>` | Descarga video de YouTube |
| `.yt-m <url o texto>` | Descarga audio de YouTube |
| `.ins <url>` | Descarga de enlace (Instagram/TikTok/Facebook/X, fotos y videos) |
| `.ins <url> <url>…` | Hasta 10 enlaces por mensaje: cada video va en su mensaje, con @ de quien lo pidió, título corto y duración |
| `.ins` (junto con un video o respondiendo a uno) | Convierte el video o GIF a un MP4 que WhatsApp reproduce (hasta 100 MB) |
| `.recordar <cuándo> <qué>` | Crea un recordatorio (`.recordatorios` lista, `.borrar <n>` borra) |
| `.alarma <cuándo> [nombre]` | Hace sonar el celular del bot como un despertador (`.alarmas` lista, `.alarma borrar <n>` quita). Solo el dueño |
| `.nota <texto>` | Agrega una nota personal (`.nota publica <texto>`: pública) |

Administración de grupos (solo admins; el bot tiene que ser admin del grupo):

| Comando | Qué hace |
|---|---|
| `.cerrar` / `.abrir` | Solo escriben los admins / escriben todos |
| `.promover @persona` / `.degradar @persona` | Da o quita el admin |
| `.todos <aviso>` | Menciona a todos (no hace falta que el bot sea admin) |
| `.eliminar` | Respondiendo a un mensaje, lo borra para todos |
| `.kill @persona` | Saca a alguien (se enciende en Funciones avanzadas) |
| `.admitir` | Acepta las solicitudes para entrar |

Canal (solo el dueño y los administradores del bot; el número del bot tiene que ser administrador del canal):

| Comando | Qué hace |
|---|---|
| `.canal <enlace>` | En ese grupo o chat privado, lo que **cualquiera** pida **se publica en el canal** (lo ve quien lo siga) y llega al chat entre 40 segundos y 5 minutos después |
| `.canal off` | Lo apaga. No frena lo que ya estaba esperando: eso llega igual |
| `.canal` | Dice si el chat tiene un canal activado |

## Graphify (mapa del código)

El repo trae la skill de [graphify](https://github.com/safishamsi/graphify) en `.claude/skills/graphify/` para Claude Code. En cada PC, una sola vez:

```bash
uv tool install graphifyy
graphify install
```

Después, dentro de Claude Code abierto en este repo, escribir `/graphify .`. El grafo queda en `graphify-out/`, que no se sube al repo. Para actualizarlo tras cambiar código: `graphify update .`

## Compilar

- Núcleo (Go): `powershell -ExecutionPolicy Bypass -File nucleo/compilar.ps1`
- APK: `bash app/tools/compilar.sh arm64` (o `arm32` / `todas`) desde `app/`
