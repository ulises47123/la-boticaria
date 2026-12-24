# Planes de respaldo de `/ins` (1.3.0)

Decidido con la junta el 12/12/2026 a partir de pruebas reales en el Samsung A30:
TikTok, video de Facebook y video de X funcionaban; fallaban una publicación de Facebook con foto
(`facebook.com/share/p/...`) y un enlace `share.google/...` (Google Imágenes que apunta a un TikTok).

## API

- `func (d *Descargador) Contenido(ctx context.Context, url string, avance Avance) (*Resultado, error)`
  (tipos en `resultado.go`). Es lo que usa `/ins`.
- `Enlace` sigue existiendo para `/circular` (solo video): llama a `Contenido` y, si no hay video, responde
  `ErrorUsuario{"Ese enlace tiene fotos, no un video."}`.

## Paso 0: resolver el enlace (sin descargar el contenido)

1. `google.com/imgres?...&imgrefurl=<página>` (también `/url?q=`): se usa el parámetro, sin red. Si además
   trae `imgurl` y la página no da nada, `imgurl` es un último recurso de imagen directa.
2. Hosts acortadores o de compartir: `share.google`, `facebook.com/share/...`, `fb.watch`, `vt.tiktok.com`,
   `vm.tiktok.com`, `pin.it`, `t.co`, `bit.ly`, `tinyurl.com`, `goo.gl`, `on.soundcloud.com`, `youtu.be` no
   (yt-dlp ya lo entiende). Se siguen las redirecciones con `net/http` (máximo 10 saltos, 10 s en total,
   solo http/https, nunca direcciones locales: usar `esDireccionLocal`). Sin dependencias nuevas.
   El resultado vuelve a pasar por la regla 1 (share.google termina en google.com/imgres).
3. Si resolver falla o tarda: se sigue con el enlace original (y se anota en el registro).
4. Se limpian parámetros de rastreo que molestan a gallery-dl (`rdid`, `share_url`, `mibextid`, `s`, `t` de X
   no hace falta tocar; quitar solo `rdid`, `share_url`, `mibextid`).

## Orden para TikTok y X (reemplaza la tabla de abajo para esos dos sitios)

- TikTok: yt-dlp → gallery-dl → yt-dlp con sesión → gallery-dl con sesión. La sesión es `tiktok-cookies.txt`, en la
  carpeta de `-cuenta-x`; la usan los mismos que la de X.
- X: yt-dlp → gallery-dl (los dos con la sesión, si hay) → vxTwitter → imagen de la publicación con sus datos.
- Ninguno usa la vista previa. Si todo falla y no hay otra causa conocida, el aviso es «Ese link está roto o incompleto».

## Varios videos, fotos y planes trabados

- Un status de X o un `/p/` de Instagram baja hasta 5 videos (150 MB en total). Si salió por yt-dlp, gallery-dl busca
  aparte las fotos (60 s como máximo). En los demás enlaces yt-dlp baja uno solo y el bot avisa cuántos había.
- Un plan que no escribe nada en su carpeta durante 2 minutos se corta y sigue el próximo. El tope total sigue en 10.
- Una sola foto con música dura toda la música; con varias, de 2 a 8 s por foto.

## Plan de extracción (cada fallo se anota en el registro con el plan y el detalle técnico)

| Orden | TikTok | Resto |
|---|---|---|
| A | gallery-dl (video, o fotos + música → video; fotos sin música → Fotos) | yt-dlp (video) |
| B | yt-dlp | gallery-dl (video, fotos, carrusel; fotos + audio → video) |
| C | vista previa de la página | vista previa de la página |
| D | imagen directa (`imgurl` de Google o URL que ya es una imagen) | idem |

- Si la URL resuelta ya es un archivo (`Content-Type: image/*` o `video/*`), se baja directo antes del plan A.
- Pasar de un plan al siguiente solo si el error NO es definitivo: cancelación del usuario (ctx) corta todo;
  "supera el límite de minutos" corta todo (no tiene sentido otro plan). "No video found", "Unsupported URL",
  "no encontré", 403/404 de la página, gallery-dl sin archivos → siguiente plan.
- Vista previa: GET de la página (tope 2 MB leídos, 15 s, User-Agent `facebookexternalhit/1.1`), se buscan
  `og:video` / `og:video:secure_url` / `og:video:url` primero y `og:image` después (regex sobre `<meta>`,
  entidades HTML decodificadas con `html.UnescapeString`). Se baja ese archivo con los mismos topes.
- Si todos fallan: el error más específico (`masEspecifico`), con texto claro para la persona.

## Fotos

- Hasta `FotosMaximas` (10). Las demás se cuentan en `Omitidas` (el bot avisa "Mandé 10 de N fotos.").
- Fotos + audio (presentación) → video con `galeriaFotos` (ya existe), no Fotos.
- `ComoSticker = true` si la imagen tiene transparencia o es animada. Detección leyendo el encabezado:
  PNG con canal alfa (color type 4 o 6) o con chunk `tRNS`; WebP `VP8L` con bit de alfa o `VP8X` con bandera
  de alfa; GIF siempre como sticker si es animado (más de un cuadro) — un GIF de un solo cuadro es foto.
  `Animada = true` para GIF de varios cuadros y WebP `VP8X` con bandera de animación.
- Si una foto pesa más de 5 MB o tiene un lado mayor a 4096 px, se reconvierte con ffmpeg a JPEG con el lado
  mayor en 2560 px (salvo las que van como sticker).

## Video pesado (escalera; topes en Limites)

- `MegasVideoMax` por defecto pasa a **64** (lo que WhatsApp reproduce como video) y aparece
  `MegasDocumentoVideoMax` = **100** (tope del documento, por la RAM del celular: el envío carga el archivo entero).
- A: yt-dlp ya pide de entrada una calidad que suele entrar: formatos hasta 720p, preferir el que tenga
  tamaño conocido por debajo de `MegasVideoMax`, y `--max-filesize` = `MegasDocumentoVideoMax`.
  (Revisar `argumentosYtdlp` y mantener lo que ya hace bien; no romper /youtube ni /buscar.)
- Después de `aMp4Compatible`: si pesa ≤ `MegasVideoMax` → video.
- B: si pesa más, comprimir a un tamaño objetivo de `MegasVideoMax − 4` MB en una sola pasada:
  bitrate de video = (objetivo en bits / duración) − 128 kbps de audio, con `-maxrate` 1,5× y `-bufsize` 2×;
  si el bitrate da menos de 700 kbps, bajar a 480p; menos de 400 kbps, 360p. H.264 perfil main, yuv420p,
  AAC 128k, faststart, dimensiones pares. Tiempo máximo de la compresión: 5 minutos (contexto propio).
  Si entra → video.
- C: si la compresión falla, se pasa de tiempo o no entra: el MP4 compatible original como documento
  (`ComoDocumento = true`) si pesa ≤ `MegasDocumentoVideoMax`.
- D: si tampoco: `ErrorUsuario` "El video pesa X MB: es demasiado grande para mandarlo por WhatsApp."
- Avisar el paso en el progreso: etapa "convirtiendo" mientras comprime.

## Pie (Titulo)

Limpiar títulos de Facebook e Instagram que llegan como
`"2.9K reactions · 172 shares | EVERYBODY WANTS... | Choty"`: quitar al principio los contadores
(`N reactions`, `N reacciones`, `N views`, `N reproducciones`, `N shares`, `N veces compartido`, `N comments`,
`N comentarios`, separados por `·`) y el `|` que les sigue; quitar `| Facebook` / `| Instagram` del final.
Decodificar entidades HTML. Si queda vacío, usar el nombre del sitio.

## Bot (`/ins`)

- `/ins <enlace>` usa `Contenido`. `/ins s <enlace>` (o `/ins sticker <enlace>`) fuerza sticker para todas las
  fotos (el video sigue como video).
- Video → como hoy (`enviarVideo`, documento si `ComoDocumento`).
- Fotos → en orden: sticker si `ComoSticker` o forzado (animado con `StickerAnimado` si `Animada`, si no
  `StickerDeImagen`); si la conversión a sticker falla, se manda como foto. Las fotos llevan el pie solo en la
  primera. Si `Omitidas > 0`: texto final "Mandé 10 de N fotos." (N = 10 + Omitidas).
- Reacción y mensaje de progreso como hoy ("Listo" al final). El error, como hoy.
