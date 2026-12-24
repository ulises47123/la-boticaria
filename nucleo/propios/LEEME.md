# Paquete propios

Comandos que crea el usuario desde el panel ("Comandos propios"), con su biblioteca de imágenes
y de GIF. Solo usa la biblioteca estándar de Go.

## Dónde se guarda

`<datos>/propios/`:

- `comandos.json`: los comandos. Legible, con sangría. Se puede editar a mano y se vuelve a leer con `Recargar()`.
- `archivos.json`: la lista de la biblioteca (ID, nombre, tipo, formato, tamaño, dimensiones, fecha).
- `imagenes/<id>.jpg|png|webp`: las imágenes.
- `gifs/<id>.gif`: el GIF original (no hace falta si se subió un MP4).
- `gifs/<id>.mp4`: el video que se manda por WhatsApp como GIF.

Los archivos en disco llevan el ID generado; el nombre original solo se guarda como etiqueta.

Si `comandos.json` o `archivos.json` tienen un error de JSON, `Abrir` y `Recargar` devuelven el error, el
almacén sigue respondiendo con lo último que se leyó bien, y no se escribe nada hasta corregir el
archivo y llamar a `Recargar()`. Así no se pisa lo que el usuario editó a mano.

La primera vez, `Abrir` crea tres comandos de ejemplo desactivados: "Saludo" (hola/buenas, bienvenida),
"Despedida" (chau/adiós, salida del grupo) y "Abrazar" (acción que pide objetivo).

## API

```go
type Limites struct{ MaxImagenes, MaxGifs, MaxComandos int; MaxBytesImagen, MaxBytesGif int64 } // 200, 50, 100, 5 MB, 8 MB
type Archivo struct{ ID, Nombre, Tipo, Formato string; Bytes int64; Ancho, Alto int; Subido string }
type Comando struct{ /* ver tipos.go; campos JSON: id, nombre, tipo, disparos, conPrefijo, alEntrar, alSalir,
    textos, imagenes, gifs, pideObjetivo, textoSinObjetivo, soloGrupos, esperaSegundos, activo */ }
type Pedido struct{ Texto string; ConPrefijo bool; Palabra, ChatID, UsuarioID, Nombre, Objetivo, NombreObjetivo, Grupo, Bot string; EsGrupo bool; Evento string }
type Respuesta struct{ Texto string; Menciones []string; Ruta, Tipo string }

func Abrir(carpeta string, convertirGif func(ctx context.Context, origen, destinoMP4 string) error) (*Almacen, error)
func (a *Almacen) Limites() Limites
func (a *Almacen) Archivos(tipo string) []Archivo        // "imagen", "gif" o "" para todos; los más nuevos primero
func (a *Almacen) Agregar(ctx context.Context, tipo, nombreOriginal string, contenido io.Reader) (Archivo, error)
func (a *Almacen) Borrar(id string) error                 // también lo saca de los comandos
func (a *Almacen) Ruta(id string) (string, bool)          // archivo para la miniatura en el panel
func (a *Almacen) Comandos() []Comando
func (a *Almacen) Guardar(c Comando) (Comando, error)     // ID vacío = crear
func (a *Almacen) BorrarComando(id string) error
func (a *Almacen) Resolver(p Pedido) (Respuesta, bool)
func (a *Almacen) Palabras() []string                     // disparos activos, normalizados, sin repetir
func (a *Almacen) Reservar(nombres []string)              // palabras fijas del bot
func (a *Almacen) Recargar() error
func (a *Almacen) Exportar(w io.Writer) error             // zip con comandos.json, archivos.json y los archivos
func (a *Almacen) Importar(r io.Reader) error             // reemplaza todo por el zip
```

## Cómo se usa desde el bot

1. Al arrancar: `a, err := propios.Abrir(dirDatos+"/propios", convertirGif)` y `a.Reservar(comandosFijos)`.
   Si `err != nil`, avisar en el log; el almacén igual sirve.
2. Por cada mensaje: `r, ok := a.Resolver(Pedido{...})`. Si `ok`, mandar según `r.Tipo`:
   - `texto`: solo `r.Texto`.
   - `imagen`: la imagen `r.Ruta` con `r.Texto` como pie.
   - `gif`: el video `r.Ruta` con `gifPlayback`, y `r.Texto` como pie.
3. Menciones: en `r.Texto`, `@{1}` es `r.Menciones[0]` (quien escribe) y `@{2}` es `r.Menciones[1]`
   (el objetivo). El bot reemplaza cada `@{n}` por `@` + número, y pasa `r.Menciones` como lista de menciones.
   Si el texto no usa una mención, el bot puede ignorarla.
4. Eventos de grupo: `Pedido{Evento: "entrar"|"salir", UsuarioID, Nombre, Grupo, ChatID, EsGrupo: true}`.
   Para `{nombre}` en una bienvenida es el que entra.
5. Un GIF necesita `convertirGif` (ffmpeg). Sin él, `Agregar` de un GIF da error claro; un MP4 corto sí se acepta.

## Reglas de disparo

- Sin distinguir mayúsculas ni tildes (`hóla` = `hola`). Los signos no cuentan (`hola!` = `hola`).
- Sin prefijo (`ConPrefijo: false`): dispara si el mensaje **es** la palabra o **empieza** con ella seguida de
  espacio ("hola", "hola a todos"). No dispara si el mensaje tiene más de 60 caracteres.
- Con prefijo (`ConPrefijo: true`): solo si el mensaje empieza con "/" (o si `Pedido.ConPrefijo` es true).
  Un mensaje con "/" también dispara los comandos sin prefijo.
- Si varios comandos encajan, gana el disparo más largo ("buenos días" gana a "buenos").
- Dos comandos activos no pueden tener el mismo disparo, ni un disparo reservado (`Reservar`).
  Los desactivados sí pueden repetir.
- `Pedido.Palabra` opcional: si viene, solo se consideran comandos con ese disparo.

## Plantillas

`{nombre}` (quien escribe), `{objetivo}` (a quien menciona o responde), `{grupo}`, `{bot}`. Cualquier otra
llave `{algo}` se rechaza al guardar. Cada texto puede tener hasta 500 caracteres.

- Si el comando pide objetivo (`PideObjetivo`) y no hay: responde `TextoSinObjetivo` (solo texto).
- Si no pide objetivo pero el texto usa `{objetivo}` y no hay: esa variante se descarta. Si no queda ninguna, se usa `TextoSinObjetivo`.

## Elección y antirrepetición

- Un texto y un medio se eligen al azar. Una acción prefiere el GIF; una respuesta, la imagen.
- `EsperaSegundos`: por chat y comando. `0` quiere decir 5 (el valor por defecto).
- Bienvenidas y despedidas: como máximo una por grupo cada 10 segundos.

## Exportar e importar

El zip solo puede tener `comandos.json`, `archivos.json`, `imagenes/<id>.jpg|png|webp` y
`gifs/<id>.gif|mp4`. Cualquier otra entrada se rechaza (también rutas con `..`). Cada archivo se revisa
por su contenido real y contra los cupos y tamaños. Si algo no cuadra, no se cambia nada. Importar
**reemplaza** toda la configuración actual.

## Pendiente

- No se revisa la duración de los MP4 subidos (solo tamaño y que sea un MP4 real).
- Las dimensiones de WEBP no se leen (la biblioteca estándar no decodifica WEBP): quedan en 0.
- La conversión GIF a MP4 la conecta el bot (ffmpeg); el paquete solo llama a `convertirGif`.
- Un comando que se queda sin texto ni medio (por ejemplo, al borrar su única imagen) no responde.
