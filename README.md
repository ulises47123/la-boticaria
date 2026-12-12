<p align="center">
  <img src="app/res/drawable-nodpi/logo.jpg" width="200" alt="La Boticaria">
</p>

# La Boticaria

Bot de WhatsApp para Android. Responde a comandos en el chat (stickers, descargas, juegos, utilidades y más).

## Descargar APK (v1.3.0)

- **ARM64 (recomendado, la mayoría de celulares actuales):** [la-boticaria-nativa-1.3.0-arm64.apk](https://github.com/ulises47123/la-boticaria/releases/download/nativa-1.3.0/la-boticaria-nativa-1.3.0-arm64.apk)
- **ARM32 (celulares más viejos):** [la-boticaria-nativa-1.3.0-arm32.apk](https://github.com/ulises47123/la-boticaria/releases/download/nativa-1.3.0/la-boticaria-nativa-1.3.0-arm32.apk)

Guía y descargas: https://ulises47123.github.io/la-boticaria-web/ · Todas las versiones: [Releases](https://github.com/ulises47123/la-boticaria/releases)

## Novedades 1.3.0

- **Respaldo completo:** toda la configuración en un .zip (sin la sesión de WhatsApp), para respaldo o para pasar el bot a otro celular.
- **Descargas `.ins` mejoradas:** enlaces cortos (share.google, Facebook, vt.tiktok), fotos y carruseles como foto o sticker (`.ins s` fuerza sticker), planes B y C si un método falla, y videos pesados en menor calidad, comprimidos o como documento.
- **Prompt por chat:** `.<asistente> modo <prompt>` elige la personalidad de la IA en cada chat. Prompts nuevos: Coqueta y Agresiva.
- **Mis notas (RAG):** en Ajustes avanzados, apagado por defecto. Cargás notas y documentos (TXT, MD, CSV, PDF, DOCX, notas de NotebookLM) y la IA responde con esa información. Una base distinta por chat (`.<asistente> base <nombre>`) y `.nota <texto>` para anotar desde WhatsApp.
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
| `.nota <texto>` | Agrega una nota a la base del chat (Mis notas) |

## Compilar

- Núcleo (Go): `powershell -ExecutionPolicy Bypass -File nucleo/compilar.ps1`
- APK: `bash app/tools/compilar.sh arm64` (o `arm32` / `todas`) desde `app/`
