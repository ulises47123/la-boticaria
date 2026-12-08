<p align="center">
  <img src="app/res/drawable-nodpi/logo.jpg" width="200" alt="La Boticaria">
</p>

# La Boticaria

Bot de WhatsApp para Android. Responde a comandos en el chat (stickers, descargas, juegos, utilidades y más).

## Descargar APK (v1.2.0)

- **ARM64 (recomendado, la mayoría de celulares actuales):** [la-boticaria-nativa-1.2.0-arm64.apk](https://github.com/ulises47123/la-boticaria/raw/main/app/apk/la-boticaria-nativa-1.2.0-arm64.apk)
- **ARM32 (celulares más viejos):** [la-boticaria-nativa-1.2.0-arm32.apk](https://github.com/ulises47123/la-boticaria/raw/main/app/apk/la-boticaria-nativa-1.2.0-arm32.apk)

## Novedades 1.2.0

- Fix en `.buscar` (YouTube): se agrega detección/reintento ante errores transitorios (403/429/red) para evitar fallos al descargar audio.

## Comandos

Usá `.menu` en el chat para ver la lista completa. Algunos ejemplos:

| Comando | Qué hace |
|---|---|
| `.s` | Imagen/video/sticker (respondiendo o con media) a sticker |
| `.buscar <texto>` | Busca una canción en YouTube y la envía como audio |
| `.yt <url o texto>` | Descarga video de YouTube |
| `.yt-m <url o texto>` | Descarga audio de YouTube |
| `.ins <url>` | Descarga de enlace (Instagram/TikTok/etc.) |

## Compilar

- Núcleo (Go): `powershell -ExecutionPolicy Bypass -File nucleo/compilar.ps1`
- APK: `bash app/tools/compilar.sh arm64` (o `arm32` / `todas`) desde `app/`
