<p align="center">
  <img src="app/res/drawable-nodpi/logo.jpg" width="200" alt="La Boticaria">
</p>

# La Boticaria

Bot de WhatsApp para Android. Responde a comandos en el chat (stickers, descargas, juegos, utilidades y más).

## Descargar APK (v1.3.3)

- **ARM64 (recomendado, la mayoría de celulares actuales):** [la-boticaria-nativa-1.3.3-arm64.apk](https://github.com/ulises47123/la-boticaria/releases/download/nativa-1.3.3/la-boticaria-nativa-1.3.3-arm64.apk)
- **ARM32 (celulares más viejos):** [la-boticaria-nativa-1.3.3-arm32.apk](https://github.com/ulises47123/la-boticaria/releases/download/nativa-1.3.3/la-boticaria-nativa-1.3.3-arm32.apk)

Guía y descargas: https://ulises47123.github.io/la-boticaria-web/ · Todas las versiones: [Releases](https://github.com/ulises47123/la-boticaria/releases)

## Novedades 1.3.3

- **Recordatorios:** `.recordar en 20 minutos sacar la pizza`, `.recordar mañana 9:00 comprar pan` o pedíselo a la IA (`.soledad recordame el viernes a las 10 que tengo dentista`). `.recordatorios` lista y `.borrar <n>` borra. Solo dueño y administradores; el aviso llega al mismo chat.
- El bot usa la zona horaria del celular (antes la hora podía salir corrida).

## Novedades 1.3.2

- **Mis notas simple:** activado por defecto y sin asignar nada. Cada nota es Personal (solo vos, en tu chat «Yo») o Pública (cualquier chat). Si son cortas, la IA las lee enteras y dice de qué nota sacó la respuesta. `.nota <texto>` / `.nota publica <texto>`.
- **La IA usa las funciones del bot:** pedile con palabras que anote algo, ponga una canción, haga un sticker o baje un link (`.soledad bajame este video <link>`).
- Los enlaces share.google vuelven a funcionar.

## Novedades 1.3.0

- **Respaldo completo:** toda la configuración en un .zip (sin la sesión de WhatsApp), para respaldo o para pasar el bot a otro celular.
- **Descargas `.ins` mejoradas:** enlaces cortos (share.google, Facebook, vt.tiktok), fotos y carruseles como foto o sticker (`.ins s` fuerza sticker), planes B y C si un método falla, y videos pesados en menor calidad, comprimidos o como documento.
- **Prompt por chat:** `.<asistente> modo <prompt>` elige la personalidad de la IA en cada chat. Prompts nuevos: Coqueta y Agresiva.
- **Mis notas (RAG):** cargás notas y documentos (TXT, MD, CSV, PDF, DOCX, notas de NotebookLM) y la IA responde con esa información (simplificado en la 1.3.2).
- Ya no reacciona a comandos que no existen.

## Comandos

Usá `.menu` en el chat para ver la lista completa. Algunos ejemplos:

| Comando | Qué hace |
|---|---|
| `.s` | Imagen/video/sticker (respondiendo o con media) a sticker |
| `.buscar <texto>` | Busca una canción en YouTube y la envía como audio |
| `.yt <url o texto>` | Descarga video de YouTube |
| `.yt-m <url o texto>` | Descarga audio de YouTube |
| `.ins <url>` | Descarga de enlace (Instagram/TikTok/Facebook/X, fotos y videos) |
| `.recordar <cuándo> <qué>` | Crea un recordatorio (`.recordatorios` lista, `.borrar <n>` borra) |
| `.nota <texto>` | Agrega una nota personal (`.nota publica <texto>`: pública) |

## Compilar

- Núcleo (Go): `powershell -ExecutionPolicy Bypass -File nucleo/compilar.ps1`
- APK: `bash app/tools/compilar.sh arm64` (o `arm32` / `todas`) desde `app/`
