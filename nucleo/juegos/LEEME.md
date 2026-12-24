# Paquete `juegos`

Juegos, economía y comandos de grupo de La Boticaria, portados de Go desde el bot JS
(`la-boticaria-termux`) y el de escritorio (`bot-stickers`). Solo usa la biblioteca estándar.
No se conecta a WhatsApp: el bot le pasa el contexto de cada mensaje y recibe el texto a mandar
y, si hace falta, la acción de grupo que tiene que ejecutar.

## Archivos

| Archivo | Contenido |
|---------|-----------|
| `catalogo.go` | **Tabla única de comandos** (`catalogo`), `Info`, `Lista()`. Para agregar o cambiar un comando, se edita acá. |
| `motor.go` | `Motor`, `Abrir`, `Ejecutar`, `Resolver`, `Saldo`, `SaldoEn`, `Importar`, `PonerAzar`, `Avisos`, persistencia. |
| `ajustes.go` | Parámetros de balance (`ajustes.json`): carga, validación, valores por defecto. |
| `banco.go` | `saldo`, `depositar`, `retirar`, `pagar`, `top` (ranking), `economia` (info). |
| `recompensas.go` | `diario`, `trabajar`, `crimen`. |
| `azar.go` | `caraocruz`, `ruleta`. |
| `robo.go` | `robar`. |
| `grupo.go` | `kill` y `admitir` (validan permisos y devuelven la acción) y textos de resultado. |
| `interacciones.go` | `matar`, `abrazar`, `besar`, `golpear`, `saludar`, `acariciar`, `huir`, `felicitar`. |
| `texto.go` | Formato de WhatsApp (`negrita`, `cita`, `codigo`...), `plata` (miles con punto), `tiempo`, `cantidadDe`. |

## API

```go
m, err := juegos.Abrir(carpeta)        // carpeta = <datos>/juegos
r, err := m.Ejecutar(ctx, id, args)    // id = Info.ID (o un alias); args sin el comando
id, ok := m.Resolver("/bal")           // alias -> ID (sin barra, sin mayúsculas)
total := m.Saldo(usuarioID)            // mano + banco, sumando todos los grupos
mano, banco := m.SaldoEn(grupo, u)     // de un grupo concreto
n, err := m.Importar("economia.json")  // saldos de una boticaria anterior
avisos := m.Avisos()                   // valores ignorados, economía dañada
m.PonerAzar(func() float64 { ... })    // fuente de azar (en [0,1)); por defecto math/rand
```

### Contexto (entrada)

`ChatID, UsuarioID, Nombre`, `EsGrupo, EsAdmin, EsDueno`, `Objetivo, NombreObjetivo` (persona
mencionada o a la que se responde), `Menciones`, `Participantes` (IDs del grupo), `Ahora`
(reloj; si es cero se usa `time.Now()`).

Campos agregados al diseño original, porque sin ellos el motor no puede decidir los comandos de grupo:

- `Admins []string`: IDs de los administradores del grupo.
- `Bot string`: ID del propio bot.
- `BotEsAdmin bool`: el bot es admin (si no, no puede sacar ni admitir a nadie).

### Respuesta (salida)

- `Texto`: lo que se manda. Si `Accion` está vacía, es la respuesta completa.
- `Menciones`: IDs a mencionar (el texto muestra `@numero`, nunca el número suelto).
- `Foto`: ID cuya foto de perfil va con el texto (solo `economia`).
- `Accion` y `Objetivo`: si `Accion` no está vacía, el bot ejecuta la acción real:
  - `"expulsar"`: `Texto` es el aviso de **éxito**. El bot lo manda solo si `groupParticipantsUpdate(..., 'remove')` devolvió 200. Si falla, el bot manda `TextoExpulsionFallida`.
  - `"admitir"`: `Objetivo` es el número escrito, o `""` para aprobar todas las solicitudes pendientes. `Texto` va vacío: el bot arma el resultado con `TextoAdmision`, `TextoAgregado` o `TextoSinPendientes`. Si se escribió un nombre (sin número), el bot lo busca en su registro de nombres (como el escritorio); el motor no lo resuelve.
  - `"cerrar"`, `"abrir"`, `"promover"`, `"degradar"` (con `Objetivo`), `"todos"` y `"eliminar"`: módulo de administración (`administracion.go`; las ejecuta `bot/administracion_grupo.go`). `Texto` es el aviso de éxito; `todos` y `eliminar` no llevan.

Los comandos de grupo **no hacen nada por sí mismos**. Validan `EsAdmin` o `EsDueno`, que el bot sea admin
y que el objetivo esté en el grupo y no sea el bot ni un admin.

### Errores

- `ErrDesconocido`: el ID no existe en el catálogo.
- Un error de `Ejecutar` con economía significa que no se pudo guardar. Antes de devolverlo, la memoria se recarga desde el archivo, así que no queda distinta del disco.

## Catálogo

`Categoria`: `juegos`, `economia`, `grupo`, `avanzadas`. Las `avanzadas` vienen apagadas siempre.
Los comandos de economía (`economia` y `juegos`) vienen apagados por defecto, como en el escritorio (`JUEGOS = false`).

Las "avanzadas" son las que mueven monedas de otra persona (`robar`) o sacan gente del grupo (`kill`).
`admitir` queda en `grupo` y encendido, como en el escritorio. Los de administración (`cerrar`, `abrir`, `promover`,
`degradar`, `todos`, `eliminar`) también: solo los usan admins del grupo, el dueño y los administradores del bot.

## Persistencia

- `<carpeta>/economia.json`: mismo formato que la boticaria: `{grupo: {persona: {mano, banco, esperas: {diario|trabajar|crimen|robar: ms}}}}`.
  Se escribe de forma atómica (archivo temporal, `fsync`, renombrado). Un archivo dañado se guarda como `economia.json.roto-<ms>` y se empieza de cero (aviso).
- `<carpeta>/ajustes.json`: se crea con los valores por defecto la primera vez. Las esperas van en **minutos**.
  Un valor que no es número, está fuera de rango, no es entero (cuando debe serlo) o rompe un par `min <= max` se **ignora** y se usa el valor por defecto; cada caso queda en `Avisos()`. Un JSON roto usa todos los valores por defecto.
- `Importar` reemplaza las cuentas del mismo grupo y persona, deja las demás, y pone en 0 los saldos negativos (con aviso).

## Ajustes (`ajustes.json`)

| Sección | Clave | Por defecto | Rango |
|---------|-------|-------------|-------|
| `diario` | `premio`, `esperaMinutos` | 500, 1440 | 1..1.000.000 ; 0..525.600 |
| `trabajar` | `min`, `max`, `esperaMinutos` | 60, 220, 30 | 1..1.000.000 ; min <= max |
| `crimen` | `acierto`, `min`, `max`, `multaMin`, `multaMax`, `esperaMinutos` | 0.55, 200, 600, 100, 300, 60 | prob. 0..1 ; montos 1..1.000.000 (multa desde 0) |
| `robar` | `acierto`, `parteMin`, `parteMax`, `multaMin`, `multaMax`, `esperaMinutos` | 0.4, 0.1, 0.3, 80, 250, 120 | prob./parte 0..1 ; parteMin <= parteMax |
| `caraocruz` | `probabilidadCara` | 0.5 | 0..1 |
| `ruleta` | `ganaColorVeces`, `ganaNumeroVeces` | 1, 35 | 1..100 (ganancia = apuesta × valor) |
| `ranking` | `porPagina` | 10 | 1..50 |

## Pruebas

`go test ./juegos/` cubre: cada comando con azar fijo, esperas y límites con reloj inyectado,
saldos que nunca quedan negativos (1000 comandos al azar), transferencias, permisos y textos de rechazo,
alias, catálogo sin alias repetidos, persistencia y recarga, importación del formato viejo, ajustes
editados a mano, economía dañada y concurrencia (100 pagos en paralelo sin perder monedas).
