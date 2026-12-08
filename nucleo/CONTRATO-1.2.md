# Contrato del núcleo 1.2.0: campos nuevos de /estado y /ajustes

Para el agente que actualiza el panel (`panel\web\`). Solo son los campos nuevos o cambiados;
todo lo demás sigue igual. Errores: `400 {"error": "texto en español"}`. Host 127.0.0.1 y clave como antes.

## GET /estado (campos nuevos)

```json
{
  "estado": "conectado",
  "fase": "sincronizando",
  "progreso": 40,
  "pausado": false,
  "preparando": false,
  "renovaciones_qr": 0,
  "cuenta": "Nombre",
  "version": "1.2.0"
}
```

- `fase`: string, uno de: `"preparando"`, `"conectando"`, `"sincronizando"`, `"listo"`,
  `"desconectado"`, `"esperando_qr"`, `"esperando_codigo"`.
  - `preparando` solo cuando el entorno Android se está preparando (igual que `preparando: true`).
  - `conectando`: se pidió la conexión con la sesión guardada y WhatsApp todavía no respondió.
  - `sincronizando`: conectado y WhatsApp todavía manda lo pendiente o el historial.
  - `listo`: sincronización terminada (o plazo de 20 s sin señal clara desde la conexión).
- `progreso`: entero. `0` a `100` cuando se sabe cuánto falta (historial), `-1` cuando es indeterminado.
  `listo` devuelve `100`. Para `desconectado`, `esperando_*` y `conectando` devuelve `-1`.
  `preparando` devuelve `-1`.
- `pausado`: boolean. `true` = el bot ignora todos los comandos salvo `/bot on` (ver abajo).

Barra sugerida: `progreso >= 0 ? progreso : indeterminada`; `fase === "listo"` oculta la barra.

## GET /ajustes (campos nuevos)

```json
{
  "reacciones": {"activas": true, "espera": "⏳", "enviando": "📤", "listo": "✅", "error": "❌"},
  "administradores": ["5491155550001@s.whatsapp.net"],
  "pausado": false,
  "prefijos": ["/", ".", "!"],
  "lista_comandos": [
    {"id": "mica", "nombre": "Ulises (IA)", "descripcion": "Responde una pregunta corta con inteligencia artificial.", "ejemplo": "/ulises ¿qué hora es?"}
  ]
}
```

- `reacciones`: objeto. `activas` boolean; `espera`, `enviando`, `listo`, `error`: un emoji cada uno
  (1 a 8 caracteres, sin espacios, letras ni dígitos). Valores por defecto como en el ejemplo.
- `administradores`: array de strings. Son JID normalizados (`numero@s.whatsapp.net`). Pueden usar
  `/bot on` y `/bot off`, además del dueño (la cuenta vinculada, siempre cuenta como administrador).
- `pausado`: boolean. Mismo valor que `/estado.pausado`.
- `prefijos`: array de 1 a 8 strings de 1 a 3 caracteres, sin letras, dígitos, espacios ni `@`.
- `lista_comandos`: la entrada `id: "mica"` muestra el nombre de la IA: `nombre` = `"<Nombre> (IA)"` y
  `ejemplo` = `"/<nombre en minúsculas> ¿qué hora es?"`. Cambia en cuanto cambia el nombre del asistente.
  Los ejemplos usan el primer prefijo configurado.

## PUT /ajustes (campos nuevos; cambios parciales)

```json
{"pausado": true}
{"administradores": ["+54 9 11 5555-0001", "5491155550002@s.whatsapp.net"]}
{"prefijos": ["/", "#", "¿"]}
{"reacciones": {"espera": "⌛", "activas": false}}
```

- `pausado`: boolean. Se guarda en `config.json` (sobrevive reinicios).
- `administradores`: lista que reemplaza la anterior. Acepta números (con o sin `+`, espacios o guiones)
  o JID. Se responde con la lista normalizada. Un valor inválido → `400`, no cambia nada.
- `prefijos`: lista que reemplaza la anterior. Vacía → `400` ("hace falta al menos uno"). Los repetidos se quitan.
- `reacciones`: objeto parcial; solo cambian los campos que vienen. Un emoji vacío o con espacio → `400`.

La respuesta del PUT es el `GET /ajustes` completo ya actualizado.

## Relación con el bot de WhatsApp

- `/bot on` (también `/boton`, `/bot encender`, `/bot activar`, `/bot prender`, `/bot seguir`) y
  `/bot off` (también `/botoff`, `/bot apagar`, `/bot pausar`, `/bot pausa`, `/bot desactivar`) cambian
  `pausado` y lo guardan. Los pueden usar el dueño y los administradores. Los demás, en silencio.
- Con `pausado: true`, ningún comando responde a nadie (incluido el dueño) hasta `/bot on`.

---

# Parte 2: comandos propios, juegos y economía (1.2.0)

Igual que arriba: errores `400/404/503 {"error": "texto en español"}`; host 127.0.0.1 y clave como antes.
Los JSON usan minúsculas y guion bajo. Los ejemplos son respuestas reales de la prueba del 07/12.
Si la carpeta `propios` o `juegos` no se pudo abrir, sus rutas responden `503`.

## Ajustes: campos nuevos (`GET /ajustes`, `PUT /ajustes`)

```json
{"juegos_activos": true, "avanzadas_activas": false,
 "comandos": {"diario": true, "kill": false, "sticker": true, "admitir": true, "...": "..."},
 "lista_comandos": [{"id": "felicitar", "nombre": "Felicitar", "descripcion": "Felicitar a alguien.",
   "ejemplo": "/felicitar @persona", "categoria": "juegos", "por_defecto": false}]}
```

- `juegos_activos` (bool, por defecto `false`): interruptor maestro de las categorías `juegos` y `economia`.
- `avanzadas_activas` (bool, por defecto `false`): sin esto no funciona ningún comando `avanzadas` (`kill`, `robar`).
- `comandos`: ahora trae también los comandos de juegos. Valor = encendido individual (ausente = el valor
  por defecto de cada comando). Un comando de juegos encendido solo funciona si su categoría también está activa.
- `lista_comandos[].categoria`: `basicos` (los fijos), `juegos`, `economia`, `grupo` o `avanzadas`.
  `lista_comandos[].por_defecto`: bool. Los de juegos vienen apagados, salvo `admitir` (grupo).
- `PUT /ajustes` acepta `{"juegos_activos": true}`, `{"avanzadas_activas": true}` y `comandos` con ids de juegos.

Valores por defecto de los juegos apagados: `saldo`, `diario`, `trabajar`, `crimen`, `caraocruz`, `ruleta`,
`depositar`, `retirar`, `pagar`, `top`, `economia`, `matar`, `abrazar`, `besar`, `golpear`, `saludar`,
`acariciar`, `huir`, `felicitar`, `robar`, `kill`. Encendido: `admitir`.

## GET /propios

```json
{"limites": {"max_imagenes": 50, "max_gifs": 50, "max_comandos": 100, "max_bytes_imagen": 5242880, "max_bytes_gif": 8388608},
 "imagenes": [{"id": "1a0beac6f159de4ee3c0be6f5d39e4b9", "nombre": "img1.png", "tipo": "imagen", "formato": "png",
               "bytes": 2687, "ancho": 320, "alto": 240, "subido": "2026-12-07T19:56:18-03:00"}],
 "gifs": [{"id": "ff4c947e523f59a66e13013cbbba1d4f", "nombre": "anim.gif", "tipo": "gif", "formato": "gif",
           "bytes": 98438, "ancho": 400, "alto": 200, "subido": "2026-12-07T19:56:18-03:00"}],
 "comandos": [{"id": "8487919174be1242799026416aecc3c8", "nombre": "Hola con fotos", "tipo": "respuesta",
   "disparos": ["hola"], "con_prefijo": false, "al_entrar": false, "al_salir": false,
   "textos": ["¡Hola {nombre}, bienvenido! 👋", "Buenas {nombre}, ¿qué tal?"],
   "imagenes": ["1a0beac6f159de4ee3c0be6f5d39e4b9", "634d52530d88a0ae29d7ed1c4b805a33"], "gifs": [],
   "pide_objetivo": false, "texto_sin_objetivo": "", "solo_grupos": false, "espera_segundos": 1, "activo": true}],
 "error_carga": "..."}
```

- `error_carga`: solo si `comandos.json` o `archivos.json` tienen un JSON roto. Mientras esté, no se escribe nada
  (las rutas de escritura responden 400 con el motivo).
- `tipo` de un comando: `respuesta` (manda texto e imagen/GIF al azar) o `accion` (pide objetivo y usa un GIF).
- `espera_segundos`: 0 = 5 s. Máximo 3600.
- Plantillas: `{nombre}`, `{objetivo}`, `{grupo}`, `{bot}`. Cualquier otra llave se rechaza.

## POST /propios/archivos?tipo=imagen|gif

Multipart (`Content-Type: multipart/form-data`), campo `archivo` (repetible, máximo 10 por petición).
Tope del cuerpo: 10 × el tamaño máximo del tipo + 1 MB.

```json
{"agregados": [{"id": "1a0beac6f159de4ee3c0be6f5d39e4b9", "nombre": "img1.png", "tipo": "imagen", "formato": "png",
                "bytes": 2687, "ancho": 320, "alto": 240, "subido": "2026-12-07T19:56:18-03:00"}],
 "errores": [{"nombre": "falso.jpg", "error": "«falso.jpg» no es una imagen JPEG, PNG o WEBP. Puede ser otro tipo de archivo con la extensión cambiada."}]}
```

- Un archivo que falla no cancela los demás: va a `errores`. Responde 200 aunque haya errores.
- `tipo` inválido o sin `archivo` → 400.
- GIF: se acepta GIF o MP4 corto. Los GIF se convierten a MP4 mudo (≤ 480 px, ≤ 15 s) al subirlos.

## GET /propios/archivos/{id}

El archivo para la miniatura. `Content-Type` según el formato (`image/jpeg`, `image/png`, `image/webp`,
`image/gif`, `video/mp4`), `Cache-Control: private, max-age=3600`.
- Imagen: la imagen.
- GIF: el MP4 que se manda por WhatsApp (reproduce en bucle). Con `?original=1`, el GIF original.
- 404 si no existe; 404 también si el MP4 todavía no está listo.

## DELETE /propios/archivos/{id}

`200 {"borrado": "<id>"}`. Quita también el archivo de los comandos que lo usaban.

## POST /propios/comandos (201) · PUT /propios/comandos/{id} (200) · DELETE /propios/comandos/{id} (200)

Cuerpo JSON como un comando de `GET /propios` (sin `id` al crear). Respuesta: el comando guardado.
Ejemplo (copiado de la prueba): `{"nombre":"Hola con fotos","disparos":["hola"],"textos":["¡Hola {nombre}, bienvenido! 👋","Buenas {nombre}, ¿qué tal?"],"imagenes":["<id1>","<id2>"],"activo":true,"espera_segundos":1}`
→ `201` con el comando (`tipo: "respuesta"` por defecto).
- 400 con el motivo en español si no es válido (sin nombre, disparo reservado, plantilla desconocida...).
- PUT y DELETE de un id que no existe → 404.
- Palabras reservadas (no sirven como disparo): los comandos fijos (`s`, `sa`, `imagen`, `bot`, `mica`...), los
  ids y alias de juegos (`saldo`, `kill`, `kick`, `admitir`...). Excepción: las interacciones con GIF
  (`abrazar`, `besar`, `matar`...) sí sirven como disparo de un comando `accion`; ese comando es el GIF que se
  usa para esa interacción.

## GET /propios/exportar

Descarga `boticaria-comandos-<AAAA-MM-DD>.zip` (`Content-Type: application/zip`,
`Content-Disposition: attachment`). Contenido de la prueba: `comandos.json`, `archivos.json`,
`imagenes/<id>.png|jpg`, `gifs/<id>.gif` y `gifs/<id>.mp4`.

## POST /propios/importar

Multipart, campo `archivo` (el zip). **Reemplaza toda la configuración** de propios. Si algo no cuadra,
no cambia nada y responde 400. Responde 200 con el mismo cuerpo que `GET /propios`.

## GET /juegos

```json
{"lista": [{"id": "saldo", "nombre": "Saldo", "descripcion": "Ver cuántas monedas tenés, o las de otra persona.",
            "ejemplo": "/saldo @persona", "alias": ["balance", "bal", "coins", "monedas"], "categoria": "economia",
            "por_defecto": false, "solo_grupos": true, "solo_admins": false, "encendido": false}],
 "ajustes": {"_nota": "...", "caraocruz": {"probabilidadCara": 0.5}, "crimen": {"acierto": 0.55, "esperaMinutos": 60, "...": "..."},
             "diario": {"esperaMinutos": 1440, "premio": 500}, "ranking": {"porPagina": 10}, "robar": {"...": "..."}},
 "avisos": []}
```

- `lista`: los 22 comandos de juegos. `encendido` ya tiene en cuenta los interruptores maestros
  (`juegos_activos`, `avanzadas_activas`) y el valor individual.
- `categoria`: `juegos`, `economia`, `grupo` o `avanzadas`. `kill` y `robar` son `avanzadas`.
- `ajustes`: el contenido de `juegos/ajustes.json` (parámetros de balance, en el formato del archivo).
- `avisos`: valores que se ignoraron al cargar (vacío si todo está bien).

## PUT /juegos/ajustes

Cuerpo JSON con el formato de `ajustes.json` (secciones `diario`, `trabajar`, `crimen`, `robar`, `caraocruz`,
`ruleta`, `ranking`; ver `GET /juegos`). Valida todo:

- Un valor fuera de rango (por ejemplo `{"diario":{"premio":0}}`) → 400:
  `{"error": "valores no válidos: ajustes.json: diario.premio = 0 está fuera de rango (1 a 1000000); se usa 500"}`
  y no cambia nada.
- Si está bien → 200 con el mismo cuerpo que `GET /juegos`, ya aplicado y guardado en `ajustes.json`.

Ejemplo válido: `{"diario":{"premio":750,"esperaMinutos":1440}}`.

## Pruebas de la 1.2.0 (07/12, carpeta nueva, puerto 8796, sin WhatsApp)

Todas las rutas anteriores se probaron con `curl` contra `nucleo-nuevo.exe`: subida de 2 imágenes y 1 GIF,
error de subida inválida, GIF como imagen (error), comando `hola` con imágenes, miniatura del GIF (`video/mp4`) y
del original (`image/gif`), exportar, importar, `GET /juegos`, `PUT /juegos/ajustes` (inválido y válido) y
`PUT /ajustes` con `juegos_activos`.


---

# Parte 3: Ayuda (`.ayuda`, 1.2.0)

Igual que arriba: errores `400 {"error": "texto en español"}`; `503` si la ayuda no se pudo abrir. Host 127.0.0.1 y clave como antes. Los ejemplos son respuestas reales de la prueba del 07/12 (núcleo nuevo, carpeta de datos nueva, sin WhatsApp).

## Comando `.ayuda` (resumen)

- Alias: `help`, `menu`, `comandos` (con `/`, `.` o `!`). Categoría `basicos`. Se apaga como los demás en `comandos.ayuda` de `/ajustes`.
- `.ayuda <categoría>` muestra solo esa categoría: `juegos`, `economia` o `economía`, `grupo`, `avanzadas`, `propios` (id o nombre visible, sin mayúsculas ni acentos).
- Un solo mensaje. Con banner `imagen` o `gif`, va el archivo de la biblioteca de `propios` con el texto como pie. Si el archivo ya no existe o WhatsApp lo rechaza, va solo el texto.
- Reacción: solo ✅ (sin ⏳). Con la ayuda apagada (`activo: false`) no responde nada. Con el bot en pausa, tampoco.
- Lista de comandos: solo lo que responde en ese chat y ahora. Los fijos encendidos; la IA (nombre del asistente en minúsculas, alias `mica`) si está encendida; `bot on` y `bot off` solo para el dueño o un administrador; juegos, economía, grupo y avanzadas según sus interruptores; comandos propios activos con prefijo.
- `lista_comandos` de `GET /ajustes` incluye el comando fijo `{"id": "ayuda", "nombre": "Ayuda", "categoria": "basicos", "por_defecto": true, ...}`. Los comandos propios que usan `ayuda`, `help`, `menu` o `comandos` como disparo no responden (son palabras reservadas).

## GET /ayuda

Respuesta real (configuración por defecto, categorías con los comandos que hay en un grupo para el dueño):

```json
{
  "categorias": [
    {
      "id": "basicos",
      "nombre": "Básicos",
      "comandos": 12
    },
    {
      "id": "juegos",
      "nombre": "Juegos",
      "comandos": 0
    },
    {
      "id": "economia",
      "nombre": "Economía",
      "comandos": 0
    },
    {
      "id": "grupo",
      "nombre": "Grupo",
      "comandos": 1
    },
    {
      "id": "avanzadas",
      "nombre": "Avanzadas",
      "comandos": 0
    },
    {
      "id": "propios",
      "nombre": "Comandos de este bot",
      "comandos": 0
    }
  ],
  "config": {
    "activo": true,
    "banner": {
      "tipo": "ninguno",
      "archivo": ""
    },
    "titulo": "Ayuda de {bot}",
    "saludo": "",
    "pie": "",
    "mostrar": {
      "nombre": false,
      "version": true,
      "estado": false,
      "encendido_desde": false,
      "tiempo_encendido": true,
      "cantidad_comandos": false
    },
    "estilos": {
      "titulo": "sans_negrita",
      "categorias": "normal",
      "descripciones": "normal",
      "informacion": "normal",
      "pie": "normal",
      "acentos": "dejar"
    },
    "comandos_formato": "normal",
    "distribucion": "amplia",
    "alias": "uno",
    "categorias_orden": [],
    "categorias_ocultas": [],
    "enlace": {
      "activo": true,
      "url": "https://ulises47123.github.io/la-boticaria-web/",
      "texto": "Guía y descargas:"
    },
    "limite_caracteres": 1000
  },
  "estilos": [
    {
      "id": "normal",
      "nombre": "Normal (sin estilo)",
      "uso_sugerido": "Cuerpo del texto, comandos y descripciones. Es la base de todo lo demas.",
      "riesgo": "bajo",
      "muestra": "Ayuda"
    },
    {
      "id": "versalitas",
      "nombre": "Versalitas",
      "uso_sugerido": "Etiquetas y encabezados cortos de seccion (p. ej. CATEGORIA). Sin q ni x.",
      "riesgo": "medio",
      "muestra": "ᴀʏᴜᴅᴀ"
    },
    {
      "id": "sans_negrita",
      "nombre": "Negrita sans",
      "uso_sugerido": "Titulo principal del mensaje (una o dos veces como mucho).",
      "riesgo": "medio",
      "muestra": "𝗔𝘆𝘂𝗱𝗮"
    },
    {
      "id": "cursiva",
      "nombre": "Cursiva matematica",
      "uso_sugerido": "Palabras sueltas de enfasis en descripciones. Preferir la _cursiva_ nativa de WhatsApp.",
      "riesgo": "medio",
      "muestra": "𝐴𝑦𝑢𝑑𝑎"
    },
    {
      "id": "doble_trazo",
      "nombre": "Doble trazo",
      "uso_sugerido": "Nombre del bot o titulo de una sola linea. Tiene huecos que caen en Letterlike Symbols.",
      "riesgo": "medio",
      "muestra": "𝔸𝕪𝕦𝕕𝕒"
    },
    {
      "id": "circulado",
      "nombre": "Circulado",
      "uso_sugerido": "Vinetas o categorias de una palabra. Ocupa mas ancho: no usar en descripciones largas.",
      "riesgo": "medio",
      "muestra": "Ⓐⓨⓤⓓⓐ"
    }
  ]
}
```

- `config`: la configuración guardada en `ayuda.json` (ver "Valores permitidos").
- `estilos`: los 6 estilos de `estilos.json`, en orden. `muestra` es "Ayuda" escrito con el estilo.
- `categorias`: las 6 categorías en orden, con `comandos` = cantidad que aparecería para el dueño en un grupo (el máximo posible).
- `error_carga` (solo si está): motivo por el que `ayuda.json` no se pudo leer. Los valores por defecto siguen funcionando, y `PUT` no guarda nada hasta corregir el archivo a mano.

## PUT /ayuda

Cuerpo: la configuración completa (los campos que faltan toman el valor por defecto). Respuesta `200` = `GET /ayuda` ya actualizado. Valida todo y no cambia nada si algo no sirve.

Errores reales:

```json
{"error": "configuración de ayuda inválida: limite_caracteres debe estar entre 300 y 4000 (es 10)"}
{"error": "configuración de ayuda inválida: estilos.titulo: estilo desconocido \"fantasma\""}
{"error": "banner.archivo noexiste no existe en la biblioteca de comandos propios"}
{"error": "banner.archivo 395ded4f6636c1ec8c5d9d543d67fe6b es un imagen y el banner es de tipo gif"}
```

Ejemplo válido: `{"titulo": "Mi ayuda", "estilos": {"titulo": "normal"}, "enlace": {"activo": false}}` → `200`, y los demás campos quedan con su valor por defecto.

## POST /ayuda/vista

Genera el mensaje sin guardar nada (para probar cambios antes de guardar). Cuerpo opcional:

```json
{"config": {"...": "..."}, "categoria": "", "como_admin": true}
```

- `config`: configuración a probar. Si falta, se usa la guardada. Se valida igual que PUT (`400` con el motivo).
- `categoria`: `""` para la vista general o el nombre de una categoría.
- `como_admin`: `true` (por defecto) muestra `/bot on` y `/bot off`. Siempre se arma como si fuera un grupo.

Respuesta real con la configuración por defecto (sin cuerpo):

```json
{
  "banner": {
    "archivo": "",
    "tipo": "ninguno"
  },
  "caracteres": 912,
  "categorias": [
    "basicos"
  ],
  "linea_mas_larga": 34,
  "lineas": 31,
  "recortado": false,
  "texto": "*𝗔𝘆𝘂𝗱𝗮 𝗱𝗲 𝗟𝗮 𝗕𝗼𝘁𝗶𝗰𝗮𝗿𝗶𝗮*\n\nVersión: 1.2.0\nTiempo encendido: recién encendido\n\n*Básicos*\n/s · /sticker\n_Hace un sticker con una foto, un video o un texto._\n/sa · /con-sonido\n_Hace un sticker animado con el sonido de un video._\n/imagen · /toimg\n_Pasa un sticker a imagen PNG (respondiendo a un sticker)._\n/circular · /ptv\n_Convierte un video en circular: uno tuyo, uno citado o de un enlace._\n/buscar · /play\n_Busca una canción y la manda como audio._\n/youtube · /yt\n_Baja un video de YouTube, por nombre o enlace._\n/youtube-m · /ytm\n_Baja el audio de YouTube como mp3._\n/ins · /tiktok\n_Baja el video de Instagram, TikTok u otra página._\n/ayuda · /help\n_Muestra esta lista. Con el nombre de una categoría, solo esa._\n/bot on · /boton\n_Enciende el bot: vuelve a responder._\n/bot off · /botoff\n_Apaga el bot: no responde a nadie hasta que lo prendas._\n\nGuía y descargas:\nhttps://ulises47123.github.io/la-boticaria-web/"
}
```

- `texto`: el mensaje tal como lo recibiría WhatsApp (negrita con `*...*`). `caracteres`, `lineas` y `linea_mas_larga`: ancho de la línea más larga de comando, título e información (sin contar marcas combinantes). No cuenta descripciones, saludo, pie, enlace ni URL.
- `recortado`: `true` si hubo que cortar por el límite de caracteres. `categorias`: las que entraron completas.
- `banner`: `{"tipo": "ninguno", "archivo": ""}` o el banner de la configuración (`tipo` = `imagen` o `gif`).

## GET /ayuda/vista.html?categoria=...&tema=claro

Página HTML (`Content-Type: text/html; charset=utf-8`) con la configuración guardada, para un iframe del panel o el navegador del celular. Sin recursos externos. El banner apunta a `/propios/archivos/{id}`: una imagen se muestra como `<img>` y un GIF como `<video>` (la API sirve el MP4). Con `tema=claro` (o `?tema=claro` en la URL) usa colores claros. "Leer más" se oculta al desplegarlo (JS mínimo en la página).

Ejemplo guardado en la prueba: `investigacion\ayuda\vista\real-imagen.html` y `real-gif.html`.

## Valores permitidos de `config`

| Campo | Tipo | Por defecto | Valores permitidos |
|-------|------|-------------|--------------------|
| `activo` | bool | `true` | `false` apaga `.ayuda` (no responde nada). |
| `banner` | `{tipo, archivo}` | `{"ninguno", ""}` | `tipo`: `ninguno`, `imagen`, `gif`. Si no es `ninguno`, `archivo` es el id de la biblioteca (`/propios`) y debe ser del tipo: `imagen` para `imagen`, GIF para `gif`. |
| `titulo` | texto | `"Ayuda de {bot}"` | No vacío, máx. 200. Comodines. |
| `saludo` | texto | `""` | Máx. 1000. Comodines. |
| `pie` | texto | `""` | Máx. 1000. Comodines. |
| `mostrar` | bools | `version`, `tiempo_encendido` en `true`; el resto `false` | `nombre`, `version`, `estado`, `encendido_desde`, `tiempo_encendido`, `cantidad_comandos`. |
| `estilos` | objeto | `titulo: sans_negrita`, `categorias: normal`, `descripciones: normal`, `informacion: normal`, `pie: normal`, `acentos: dejar` | `titulo`, `categorias`, `descripciones`, `informacion`, `pie`: id de la lista de estilos (abajo). `acentos`: `dejar` o `combinar`. |
| `comandos_formato` | texto | `"normal"` | `normal`, `monoespaciado` (el comando entre acentos graves). |
| `distribucion` | texto | `"amplia"` | `amplia` (comando, y la descripción debajo), `compacta` (`comando — descripción`). |
| `descripcion_max` | entero | `70` | 30 a 160 caracteres visibles. La descripción se recorta en límite de palabra con `…`. |
| `descripciones_formato` | texto | `"cursiva"` | `cursiva` (`_así_`), `normal` o `cita` (`> `). |
| `alias` | texto | `"uno"` | `ninguno`, `uno`, `todos`. |
| `categorias_orden` | lista | `[]` | Ids de categoría, sin repetir; van primero. |
| `categorias_ocultas` | lista | `[]` | Ids de categoría que no aparecen. |
| `enlace` | objeto | `{"activo": true, "url": "https://ulises47123.github.io/la-boticaria-web/", "texto": "Guía y descargas:"}` | `activo` bool; `url` http o https sin espacios (máx. 300) si está activo; `texto` máx. 100. |
| `limite_caracteres` | entero | `1000` | 300 a 4000. |

- Comodines en `titulo`, `saludo` y `pie`: `{bot}` (nombre del asistente, o "La Boticaria"), `{version}`, `{prefijo}` (el primero configurado), `{estado}` ("Activo" o "En pausa"), `{encendido}` (`07/12 19:40`), `{tiempo}` (`3 h 12 min`), `{comandos}` (cantidad). Cualquier otro `{algo}` es un error.
- Ids de categoría: `basicos`, `juegos`, `economia`, `grupo`, `avanzadas`, `propios`. Nombres visibles: Básicos, Juegos, Economía, Grupo, Avanzadas, Comandos de este bot.

## Lista de estilos (`estilos.json`)

| id | Nombre | Riesgo | Muestra de "Ayuda" |
|----|--------|--------|--------------------|
| `normal` | Normal (sin estilo) | bajo | Ayuda |
| `versalitas` | Versalitas | medio | ᴀʏᴜᴅᴀ |
| `sans_negrita` | Negrita sans | medio | 𝗔𝘆𝘂𝗱𝗮 |
| `cursiva` | Cursiva matematica | medio | 𝐴𝑦𝑢𝑑𝑎 |
| `doble_trazo` | Doble trazo | medio | 𝔸𝕪𝕦𝕕𝕒 |
| `circulado` | Circulado | medio | Ⓐⓨⓤⓓⓐ |

Un título con letras mezcladas (acentos sin convertir junto a letras convertidas) se muestra sin estilo Unicode, entero. Con `acentos: "combinar"` se estiliza siempre.

## Pruebas de la 1.2.0 (07/12, núcleo nuevo en el puerto 8797, carpeta de datos nueva, sin WhatsApp)

Con `curl`: `GET /ayuda`; `POST /ayuda/vista` sin cuerpo; subida de una imagen PNG y un GIF; `PUT /ayuda` con banner `imagen` (`200`); `PUT` con banner `gif` y el id de la imagen (`400`); `PUT` con banner inexistente (`400`); `PUT` con `limite_caracteres: 10` (`400`); `POST /ayuda/vista` con banner y con `estilos.titulo` inválido (`400`); `GET /ayuda/vista.html` con imagen y con GIF (`<img>` y `<video>`).

En `bot/`: el texto del comando con banner de imagen, de GIF, con banner borrado (solo texto y anotado en el registro), con la ayuda apagada (silencio), con el bot en pausa, con un chat no permitido, `ayuda juegos` con juegos apagados (vista general), admin y no admin (`/bot on` y `/bot off`), y la lista contra el despachador: cada comando que aparece en el texto responde, y los apagados no aparecen ni responden.

## Cambios de última hora

Tres novedades de la presentación de `.ayuda` (después de la prueba en el Xiaomi, Android 15, 1080 px). Quien
lea esta parte debe tomarlas en cuenta por encima de lo anterior.

1. **Descripciones de una sola línea.** Cada descripción es una línea lógica: no se parte a mano, no lleva
   sangría ni saltos; WhatsApp la acomoda al ancho de la pantalla. Se recorta a `descripcion_max` caracteres
   (por defecto `70`, entre `30` y `160`) en límite de palabra, con `…`. El límite de 34 caracteres queda solo
   para comando, título e información.
2. **`descripciones_formato`** (nuevo, por defecto `"cursiva"`): `cursiva` pone la descripción entre guiones
   bajos (`_así_`); si la descripción tiene `_` o `*`, esos caracteres se quitan. `normal` sin marcas. `cita`
   con `> ` al inicio. Si `estilos.descripciones` es un estilo Unicode distinto de `normal`, se aplica ese estilo
   y no la cursiva. Valores permitidos: `cursiva`, `normal`, `cita`.
3. **Estilos: 6.** Se quitó `script` (se veía desparejo en el celular). Una configuración guardada con `script`
   pasa a `normal` sin error. `circulado` ocupa casi el doble de ancho: si el texto tiene más de 12 letras, se
   muestra sin estilo (todo o nada).

Además:

- `linea_mas_larga` de `POST /ayuda/vista` mide solo comando, título e información. No cuenta descripciones,
  saludo, pie, enlace ni URL. Con alias `todos`, una línea de comando se arma hasta 30 caracteres y los alias que
  no caben se omiten.
- El tiempo encendido menor a un minuto se muestra como `recién encendido` (antes `0 min`).

Ejemplo de `POST /ayuda/vista` sin cuerpo: el de arriba ya refleja estos cambios (la respuesta real, con el
bot de prueba que tiene solo la categoría Básicos).
