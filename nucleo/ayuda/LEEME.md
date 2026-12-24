# Paquete `ayuda`

Genera el mensaje del comando `.ayuda` del bot de La Boticaria. Solo usa la biblioteca estándar.
No conoce WhatsApp ni el resto del bot: quien llama le pasa la configuración, los datos del momento
y la lista de comandos encendidos, y recibe el texto (y el banner, si lo hay) para mandar.

Módulo: `laboticaria/nucleo`. Ruta: `nucleo/ayuda`.

## Archivos

| Archivo | Contenido |
|---------|-----------|
| `estilos.go` | Estilos Unicode (`estilos.json`, embebido con `go:embed`), `Estilizar`, `EstilizarAcentos`, `Estilos`. |
| `configuracion.go` | `Configuracion`, `Predeterminada`, `Validar`, `Abrir`, `Config`, `Guardar`, `Recargar`, `ErrorCarga`, `ayuda.json`. |
| `generar.go` | `Datos`, `Comando`, `Mensaje`, `Generar`, `Categorias`, `NombreCategoria`, `IDCategoria`. |
| `vista.go` | `VistaPrevia`: página HTML que imita un chat de WhatsApp. |
| `cmd/vistaprevia/main.go` | Programa que escribe páginas de ejemplo, banners y un `index.html`. |
| `*_test.go` | Pruebas del paquete. |

## Uso desde el bot

```go
a, err := ayuda.Abrir(dirDatos + "/ayuda") // crea ayuda.json con valores por defecto si no existe
if err != nil {
    // log: el almacén sigue sirviendo con los valores por defecto
}

m := ayuda.Generar(a.Config(), ayuda.Datos{
    NombreBot:      "La Boticaria",
    Version:        "1.2",
    Estado:         "en línea",
    EncendidoDesde: inicio,     // time.Time; cero = no se muestra
    Ahora:          time.Now(), // cero = time.Now()
    Prefijo:        ".",        // el primero configurado; vacío = "."
    Comandos:       encendidos, // SOLO los comandos encendidos
    Categoria:      argumento,  // "" en `.ayuda`; "juegos" en `.ayuda juegos`
})

if m.Texto == "" {
    // no responder (configuración con activo = false)
}
// Un solo mensaje:
// - m.Banner.Tipo == "ninguno": enviar m.Texto como texto.
// - m.Banner.Tipo "imagen" o "gif": enviar el archivo de la biblioteca propios con id
//   m.Banner.Archivo y m.Texto como pie de foto (caption).
```

`Generar` no abre archivos: el banner es solo un id. Quien llama resuelve el id contra la biblioteca de
`propios`.

En el núcleo: `bot/ayuda.go` arma `Datos` y la lista de comandos que responden ahora (`ComandosAyuda`,
`DatosAyuda`) y manda el mensaje (`enviarAyuda`); `api/ayuda.go` tiene las rutas `/ayuda` (ver
`CONTRATO-1.2.md`, parte 3). `main.go` abre `<datos>\ayuda` con `Abrir`.

## API

```go
// estilos.go
type EstiloInfo struct{ ID, Nombre, UsoSugerido, Riesgo, Muestra string }
func Estilos() []EstiloInfo                                   // 6 estilos en orden; Muestra = "Ayuda" estilizado
func Estilizar(texto, idEstilo string) string                 // = EstilizarAcentos(texto, idEstilo, "dejar")
func EstilizarAcentos(texto, idEstilo, acentos string) string // acentos: "dejar" | "combinar"

// generar.go
type Comando struct{ Nombre string; Alias []string; Descripcion, Categoria, Uso string }
type Datos struct{
    NombreBot string; Version, Estado string
    EncendidoDesde, Ahora time.Time
    Prefijo string; Comandos []Comando; Categoria string
}
type Mensaje struct {
    Texto         string
    Banner        Banner
    Recortado     bool
    Categorias    []string // categorías que aparecen completas, en orden
    LineaMasLarga int      // ancho de la línea más larga de comando, título e información
}
func Generar(cfg Configuracion, d Datos) Mensaje
func Categorias() []string           // "basicos", "juegos", "economia", "grupo", "avanzadas", "propios"
func NombreCategoria(id string) string // "" si no existe
func IDCategoria(texto string) string  // id o nombre visible, sin acentos ni mayúsculas ("Economía" -> "economia"); "" si no existe

// configuracion.go
var ErrConfiguracion error
type Banner struct{ Tipo, Archivo string }
type Mostrar struct{ Nombre, Version, Estado, EncendidoDesde, TiempoEncendido, CantidadComandos bool }
type EstilosConf struct{ Titulo, Categorias, Descripciones, Informacion, Pie, Acentos string }
type Enlace struct{ Activo bool; URL, Texto string }
type Configuracion struct{ /* ver campos y etiquetas JSON abajo */ }
func Predeterminada() Configuracion
func Validar(c Configuracion) error
type Almacen struct{ /* privado */ }
func Abrir(dir string) (*Almacen, error)
func (a *Almacen) Config() Configuracion   // copia
func (a *Almacen) Guardar(c Configuracion) error
func (a *Almacen) Recargar() error
func (a *Almacen) ErrorCarga() error       // error con el que se abrió ayuda.json; nil si está bien

// vista.go
func VistaPrevia(m Mensaje, bannerURL string) []byte      // una burbuja, con "Leer más"
type Burbuja struct{ Etiqueta string; M Mensaje; BannerURL string }
type Seccion struct{ Rotulo, Nota string; Datos bool; Burbujas []Burbuja }
func PaginaPrueba(titulo string, secciones []Seccion) []byte // HTML único, todo desplegado, para un celular
```

## ayuda.json

Ruta: `<dir>/ayuda.json`, con las claves tal cual (minúsculas y guion bajo). Los campos que faltan
toman el valor por defecto; las claves desconocidas se ignoran.

| Clave | Tipo | Por defecto | Valores |
|-------|------|-------------|---------|
| `activo` | bool | `true` | |
| `banner` | `{tipo, archivo}` | `{"ninguno", ""}` | tipo: `ninguno`, `imagen`, `gif`. Si el tipo no es ninguno, `archivo` es obligatorio (id, `[A-Za-z0-9_.-]{1,80}`). |
| `titulo` | texto | `Ayuda de {bot}` | no vacío, máx. 200 |
| `saludo` | texto | vacío | máx. 1000 |
| `pie` | texto | vacío | máx. 1000 |
| `mostrar` | bools | `version`, `tiempo_encendido` en `true`; `nombre` (el título ya trae el nombre), `estado`, `encendido_desde`, `cantidad_comandos` en `false` | |
| `estilos` | objeto | `titulo: sans_negrita`, `categorias: normal` (negrita de WhatsApp), `descripciones: normal`, `informacion: normal`, `pie: normal`, `acentos: dejar` | estilos: id de `estilos.json`; acentos: `dejar` o `combinar` |
| `comandos_formato` | texto | `normal` | `normal`, `monoespaciado` (solo el comando entre acentos graves) |
| `distribucion` | texto | `amplia` | `amplia` (comando, y la descripción debajo), `compacta` (`comando — descripción`) |
| `descripcion_max` | entero | `70` | 30 a 160. Largo máximo de la descripción (caracteres visibles), en límite de palabra. |
| `descripciones_formato` | texto | `cursiva` | `cursiva` (`_así_`), `normal`, `cita` (`> `). |
| `alias` | texto | `uno` | `ninguno`, `uno`, `todos` |
| `categorias_orden` | lista | `[]` | ids de categoría, sin repetir; van primero |
| `categorias_ocultas` | lista | `[]` | ids de categoría que no aparecen |
| `enlace` | objeto | `{activo: true, url: "https://ulises47123.github.io/la-boticaria-web/", texto: "Guía y descargas:"}` | url http/https sin espacios si `activo` |
| `limite_caracteres` | entero | `2000` | 300 a 4000 |
| `version_config` | entero | `2` | Interno. Un archivo sin versión con `limite_caracteres` 1000 (el valor de fábrica viejo) pasa a 2000 una sola vez. |

Comodines en `titulo`, `saludo` y `pie`: `{bot}`, `{version}`, `{prefijo}`, `{estado}`,
`{encendido}` (`07/12 19:40`), `{tiempo}` (`3 h 12 min`), `{comandos}` (cantidad). Cualquier otro
`{algo}` se rechaza al validar.

Errores:

- `Validar` y `Guardar` devuelven un error que envuelve `ErrConfiguracion` y nombra cada campo
  incorrecto. `Guardar` no cambia nada si algo no es válido.
- `Abrir` con `ayuda.json` roto (JSON mal formado o valores inválidos): devuelve el almacén con los
  valores por defecto **y** el error. Mientras el archivo esté roto, `Guardar` se niega a escribir
  para no pisar lo que el usuario editó a mano; se corrige el archivo y se llama a `Recargar()`.
- `Generar` no falla: un valor inválido se reemplaza por su valor por defecto. `Generar` con
  `Configuracion{}` (vacía) no responde: `Activo` vale `false`. Usar `Predeterminada()` como base.

## Presentación (reglas que cumple y prueba)

Dos clases de línea, con reglas distintas:

- **Comando, título e información**: hasta 34 caracteres (sin contar marcas combinantes). Las palabras no se
  cortan; si una palabra normal no cabe, se recorta con `…`. Una línea de comando con alias se arma hasta
  30 caracteres: los alias que no caben se omiten (en orden). Un comando sin alias puede llegar a 34.
- **Descripción**: UNA sola línea lógica. Nunca se parte a mano, no lleva sangría ni saltos. WhatsApp la
  acomoda al ancho de cada pantalla. Se recorta a `descripcion_max` caracteres visibles (por defecto 70,
  entre 30 y 160) en el último límite de palabra, con `…`.
- **Saludo, pie y enlace**: cada línea del texto queda como una línea lógica (sin partir); las líneas en
  blanco repetidas se colapsan. El enlace va al final, en sus propias líneas (texto y URL), sin estilo.

Formato de la descripción (`descripciones_formato`):

- `cursiva` (por defecto): `_así_`, que WhatsApp muestra en cursiva. Si la descripción tiene `_` o `*`, esos
  caracteres se quitan para que el formato no se rompa.
- `normal`: sin marcas.
- `cita`: la línea empieza con `> `.
- Si `estilos.descripciones` es un estilo Unicode distinto de `normal`, se aplica ese estilo y no la cursiva.

Distribución:

- `amplia`: línea 1 = comando (y alias); línea 2 = descripción con su formato. Sin línea en blanco entre
  comandos de una misma categoría.
- `compacta`: `comando — descripción` en la misma línea lógica.

Otras reglas:

- Ninguna línea nueva empieza con sangría.
- Estilos: 6 (`normal`, `versalitas`, `sans_negrita`, `cursiva`, `doble_trazo`, `circulado`). `script` se
  quitó (se ve desparejo en el celular): una configuración guardada con `script` se abre como `normal` sin
  error. `circulado` ocupa casi el doble de ancho: si el texto tiene más de 12 letras, se muestra sin estilo
  (todo o nada).
- Tiempo encendido menor a un minuto: `recién encendido` (no `0 min`).
- `linea_mas_larga` (campo `LineaMasLarga`) mide solo comando, título e información. No cuenta descripciones,
  saludo, pie, enlace ni URL.
- Nunca se estilizan comandos, URL, menciones (`@...`) ni marcadores de formato.
- Vista general (`Categoria` vacía): las categorías en orden entran completas mientras haya espacio; las que
  no entran van en una línea cada una: `/ayuda juegos — 12 comandos`.
- Con `Categoria` dada: esa categoría completa; si no cabe, se corta por comando entero y `Recortado` vale `true`.
- Títulos (el del mensaje, los de categoría y «Más categorías») de todo o nada: si después de estilizar queda
  una letra sin convertir mezclada con letras convertidas, el título entero sale sin estilo Unicode. Con
  `combinar` siempre se estiliza.
- `Categoria` acepta el id o el nombre visible sin acentos (`IDCategoria`).
- Tiempo: `45 min`, `3 h 12 min`, `2 d 4 h`. Encendido desde: `07/12 19:40`.
- `Mensaje.Texto` vacío = no responder. Con banner, `Texto` es el pie de la imagen o GIF.

## Vista previa

`VistaPrevia(m, bannerURL)` devuelve HTML autónomo (CSS incluido, sin recursos externos salvo `bannerURL`):
fondo de chat oscuro, burbuja de como máximo 264 px (`min(80%, 264px)`) con texto de 16 px: unos 30
caracteres por línea en una pantalla de 360 px. Hora abajo a la derecha, `white-space: pre-wrap`, y `Leer más`
a partir de 25 líneas. El corte nunca cae antes de una descripción: va con su comando. Interpreta `*negrita*`,
`_cursiva_`, `~tachado~`, `` `código` ``, bloques con ```, citas (`> `) y enlaces. Escapa todo el HTML del texto.

`PaginaPrueba(titulo, secciones)` arma una sola página para mandar a un celular: mismos estilos y conversor,
con todo el texto desplegado (sin "Leer más"), cada sección con un rótulo grande fuera de la burbuja. El banner
va como `data:` URI (el llamador lo arma). Es autónoma: sin recursos externos.

Programa de ejemplo:

```
go run ./ayuda/cmd/vistaprevia -destino <carpeta> [-pagina <archivo.html>]
```

Escribe `banner.png` (800x400), `banner.gif` (animado), páginas `01-...html` a `09-...html` y `index.html`.
Con `-pagina` escribe además el HTML único de prueba (banner incrustado, datos del navegador por JS) para
mandar a un celular: `investigacion\ayuda\prueba-ayuda.html`. Usa una lista de comandos de demostración.

## Pruebas

```
go vet ./ayuda/...
go test -count=1 ./ayuda/...
```

Cubren: títulos mezclados (sin estilo) y de todo o nada, IDCategoria, la vista con JS y tema claro, estilos
(letras, dígitos, acentos en `dejar` y `combinar`, signos y emojis, circulado con más de 12 letras), validación
con todos los campos (incluidos `descripcion_max` y `descripciones_formato`), JSON roto y valores inválidos,
migración de `script`, merge de campos faltantes, reglas de presentación en varias combinaciones, una
descripción en una sola línea sin sangría, recorte en límite de palabra, formatos de descripción, alias que
no caben, `linea_mas_larga`, recorte por comando entero, tiempo encendido, comodines, escape de HTML en la vista
previa y el formato de la vista previa.

## Pendiente o no verificado

- No se probó en un celular con WhatsApp real. Hay que mandar `investigacion\ayuda\prueba-ayuda.html` a un
  celular y revisar: cuadraditos o signos raros en letras estilizadas, y si las descripciones en cursiva se
  acomodan bien. Las capturas de Chromium a 360 px no reemplazan al cliente de WhatsApp.
- Los pies de foto o GIF de WhatsApp tienen un límite cercano a 1024 caracteres (no confirmado): con banner, si el texto
  pasa de 1000 se manda el banner solo y después el texto en otro mensaje.
- Los acentos en `versalitas` quedan sin convertir (`dejar`): un título con mezcla se muestra entero sin estilo
  (`Básicos`, no `ʙáꜱɪᴄᴏꜱ`). `combinar` estiliza siempre con la marca combinante.
- No se valida el contenido de `saludo` y `pie` (texto libre); solo el largo y los comodines.
- `mostrar.nombre` repite el nombre del bot si el título ya lo lleva (`Ayuda de {bot}`).
- El texto de demostración de `investigacion\ayuda\vista` usa una lista de comandos de prueba, no la del bot.
