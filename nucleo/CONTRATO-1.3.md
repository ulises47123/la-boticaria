# Contrato 1.3: respaldo completo de la configuración

Versión 1.3.0. Exportar e importar en un .zip TODA la configuración del bot, para respaldo o para
pasarlo a otro celular. Decidido con la junta (12/12/2026).

## Qué entra y qué no

| Parte (`id`) | Origen en `<datos>` | En el zip | Por defecto al exportar |
|---|---|---|---|
| `bot` | `config.json` (bot.Config completa: responder, permitidos, prefijos, paquete, comandos, reacciones, administradores, pausado, juegos_activos, avanzadas_activas) | `bot/config.json` | siempre |
| `ia` | `ia.json` (activo, nombre, prompts, prompts por chat, límites, temperatura; claves solo si se piden) | `ia/ia.json` | siempre (claves: NO) |
| `ayuda` | `ayuda/ayuda.json` | `ayuda/ayuda.json` | siempre |
| `juegos` | `juegos/ajustes.json` | `juegos/ajustes.json` | siempre (si el motor de juegos existe) |
| `economia` | `juegos/economia.json` (saldos de las personas de los grupos) | `juegos/economia.json` | NO (casilla) |
| `propios` | `propios/` (comandos.json, archivos.json, imágenes y GIF) | `propios/...` con el mismo formato que `/propios/exportar` | siempre (si el almacén existe) |
| `rag` ("Mis notas") | `rag/rag.db` vía `rag.Base.Exportar` (todas las bases, fuentes y textos) | `rag/rag.json`, `rag/fuentes.json`, `rag/textos/<id>.txt` | siempre (`rag=0` la deja afuera) |

NUNCA entran: la base de vectores (`rag.db`: se reconstruye al importar), `sesion.db` (ni nada de la sesión de WhatsApp), `nucleo.log`, la memoria de
conversaciones de la IA (solo RAM), el archivo de apagado, temporales. Un zip ajeno que traiga
cualquier otra entrada se rechaza entero.

## Formato del zip

```
manifiesto.json
bot/config.json
ia/ia.json
ayuda/ayuda.json
juegos/ajustes.json
juegos/economia.json            (opcional)
propios/comandos.json
propios/archivos.json
propios/imagenes/<32hex>.(jpg|png|webp)
propios/gifs/<32hex>.(gif|mp4)
rag/rag.json                    (opcional, con la parte rag)
rag/fuentes.json
rag/textos/<id hex>.txt
```

`manifiesto.json`:

```json
{
  "formato": 2,
  "app": "1.3.0",
  "creado": "2026-12-12T15:04:05-03:00",
  "partes": ["bot", "ia", "ayuda", "juegos", "propios", "rag"],
  "ia_con_claves": false
}
```

- `formato` mayor que 2: se rechaza ("Este respaldo es de una versión más nueva de la app").
- Zip SIN `manifiesto.json` pero con `comandos.json` en la raíz: es el zip viejo de comandos propios
  (formato 1). Se acepta y su única parte es `propios`.
- Cada parte listada en `partes` debe tener sus archivos; una parte sin listar no puede traer archivos.

## Rutas HTTP (todas con `X-Clave`, como el resto)

### `GET /respaldo/exportar?claves=0|1&economia=0|1`

Devuelve `application/zip`, `Content-Disposition: attachment; filename="boticaria-respaldo-AAAA-MM-DD.zip"`,
`Cache-Control: no-store`. `claves=1` incluye las claves de IA; si no, `ia.json` va con `claves: []`.
`economia=1` agrega `juegos/economia.json`. `rag=0|1` (por defecto 1) agrega «Mis notas». Error: JSON `{ "error": "..." }` con 500.

### `POST /respaldo/analizar` (multipart, campo `archivo`)

No cambia nada. Valida el zip completo (mismas reglas que importar) y responde 200:

```json
{
  "formato": 2,
  "app": "1.3.0",
  "creado": "2026-12-12T15:04:05-03:00",
  "ia_con_claves": false,
  "partes": [
    { "id": "bot", "nombre": "Ajustes del bot", "detalle": "3 administradores, 2 chats permitidos" },
    { "id": "ia", "nombre": "Asistente de IA", "detalle": "5 prompts, sin claves" },
    { "id": "ayuda", "nombre": "Mensaje de .ayuda", "detalle": "" },
    { "id": "juegos", "nombre": "Ajustes de juegos", "detalle": "" },
    { "id": "propios", "nombre": "Comandos propios", "detalle": "12 comandos, 30 archivos" },
    { "id": "rag", "nombre": "Mis notas", "detalle": "2 fuentes" }
  ]
}
```

Solo lista las partes que trae el zip. Zip inválido: 400 `{ "error": "texto para la persona" }`.

### `POST /respaldo/importar` (multipart: `archivo` + campo de texto `partes`, ids separados por coma)

Aplica SOLO las partes pedidas que estén en el zip (pedir una que no está: 400). En dos fases:

1. Validar y preparar todo (parsear, normalizar, validar cada parte con las reglas de su módulo,
   descomprimir propios a un temporal) sin tocar nada.
2. Aplicar en este orden: bot, ia, ayuda, juegos, economia, propios, rag. Antes de aplicar cada una se
   guarda una copia de lo actual en memoria; si una falla, se restauran las ya aplicadas y se
   responde 500 `{ "error": "...", "aplicadas": [] }`.

Éxito: 200 `{ "aplicadas": ["bot", "ia", ...] }`. Los cambios rigen al instante (sin reiniciar).

Reglas de cada parte al importar:
- `ia` sin claves (`ia_con_claves: false`): se reemplaza todo MENOS las claves, que quedan las del celular.
  Con claves: se reemplazan también las claves.
- `bot`: reemplaza la configuración completa (incluido `pausado`).
- `propios`: igual que `POST /propios/importar` (reemplaza comandos y biblioteca).
- `rag`: reemplaza todas las bases de «Mis notas» (y sus asignaciones por chat) con `ImportarRespaldo`,
  que revisa, reindexa y, si falla, no cambia nada. Al fallar, el respaldo deshace lo aplicado antes
  (la copia de lo actual se toma con `Exportar`). Sin el módulo en este celular: 409.
- `juegos` / `economia`: si el motor de juegos no existe en este celular, 409 al pedirlas.

Límites: el zip entero hasta 200 MB; cada JSON hasta 4 MB; los archivos de propios con los límites
que ya tiene `propios`. Nombres de entrada por lista cerrada (sin `..`, sin rutas absolutas, sin
enlaces). Un solo import a la vez (otro simultáneo: 409).

## App Android (puente `Botica`)

El WebView no descarga enlaces `blob:`. Para guardar archivos del motor:

- `Botica.guardarDelMotor(ruta, nombreSugerido)`: abre «Guardar como» (ACTION_CREATE_DOCUMENT,
  `application/zip`), y si la persona elige destino, la app baja `http://127.0.0.1:8791<ruta>` con su
  `X-Clave` y lo escribe ahí. `ruta` debe empezar con `/respaldo/exportar` o `/propios/exportar`
  (cualquier otra se ignora). Al terminar llama `window.alGuardarDelMotor(ok, mensaje)` en el panel.
- El panel usa `Botica.guardarDelMotor` si existe; si no (navegador de PC), la descarga por blob de siempre.
