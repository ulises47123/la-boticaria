<p align="center">
  <img src="docs/logo.png" width="150" alt="Logo de la boticaria">
</p>

<h1 align="center">la boticaria</h1>

<p align="center">
  Bot de WhatsApp que anda en el celular, sin PC, con un <b>panel de control</b> para configurarlo sin saber programar.<br>
  Stickers, música, videos, juegos, una IA que contesta y comandos propios. Hecha por <b>ulises213</b>.
</p>

<p align="center">
  <a href="https://github.com/ulises47123/la-boticaria/releases/latest/download/la-boticaria-universal.apk">
    <img src="https://img.shields.io/badge/Descargar-APK%202.1-B4FF39?style=for-the-badge&logo=android&logoColor=0B1200&labelColor=0E1017" alt="Descargar APK" height="44">
  </a>
</p>

<p align="center">
  <a href="https://github.com/ulises47123/la-boticaria/releases/latest">Todas las versiones</a> ·
  <a href="#cómo-se-instala">Cómo se instala</a> ·
  <a href="#qué-hace">Qué hace</a> ·
  <a href="#herramienta-por-línea-de-comando">Línea de comando (Termux)</a>
</p>

<p align="center">
  <img src="docs/capturas/principal.jpg" width="240" alt="Pantalla principal">
  <img src="docs/capturas/guia-2.jpg" width="240" alt="Guía de la primera vez">
  <img src="docs/capturas/editor-previa.jpg" width="240" alt="Editor de comandos con vista previa">
</p>

## Versiones

| Versión | Para quién | Cómo se instala |
|---|---|---|
| **App para Android** (esta) | Cualquiera: todo con botones, Termux viene adentro | Bajá el APK de abajo |
| **[Herramienta por línea de comando](https://github.com/ulises47123/boticaria-cli)** | Los que ya usan Termux y prefieren la terminal | Un comando en Termux: ver abajo |

## Descargar

El botón de arriba baja la versión **universal**, que anda en cualquier celular (125 MB). En
[Releases](https://github.com/ulises47123/la-boticaria/releases/latest) también están:

| Archivo | Para qué celular |
|---|---|
| [`la-boticaria-universal.apk`](https://github.com/ulises47123/la-boticaria/releases/latest/download/la-boticaria-universal.apk) | Cualquiera. Si no sabés cuál bajar, bajá esta. |
| [`la-boticaria-arm64.apk`](https://github.com/ulises47123/la-boticaria/releases/latest/download/la-boticaria-arm64.apk) | 64 bits (casi todos los nuevos). Más liviana: 39 MB. |
| [`la-boticaria-arm32.apk`](https://github.com/ulises47123/la-boticaria/releases/latest/download/la-boticaria-arm32.apk) | Celulares viejos de 32 bits. |

Si Android dice que **no se puede instalar**, casi siempre es una de estas tres cosas: hay un
Termux oficial instalado (ver el aviso de abajo), el celular es de 32 bits y se bajó la arm64, o
Play Protect la frenó («Más detalles → Instalar de todas formas»).

## Cómo se instala

1. Bajá el APK y abrilo. Si el celular pregunta, dale permiso para instalar apps de esa fuente.
2. Abrí **la boticaria**: la primera vez te muestra una guía cortita.
3. Tocá **Instalar**. La app prepara todo sola (varios minutos con internet, una sola vez).
4. Escribí tu número, tocá **Pedir código** y ponelo en WhatsApp → Dispositivos vinculados.
5. Completá **Que no se apague**, así el celular no corta el bot.

Es **una sola app**: la boticaria y [Termux](https://github.com/termux/termux-app) vienen unidas
en el mismo APK. No hace falta abrir otra app ni pegar comandos.

> **AVISO antes de instalar**
>
> 1. Hay que **desinstalar el Termux oficial** (usa el mismo nombre de paquete, `com.termux`, con
>    otra firma, y Android no deja tener los dos). Desinstalarlo **borra todo lo que tenía adentro**,
>    incluido el bot viejo y su sesión de WhatsApp. Si hay algo que guardar, copialo antes.
> 2. Hay que **desinstalar la boticaria vieja** (`ar.laboticaria.app`, la 1.x): si no, quedan dos
>    íconos y dos apps peleando por el mismo bot.
> 3. Después de instalar la 2.x hay que **volver a vincular WhatsApp** (la sesión vieja estaba dentro
>    del Termux que se desinstaló).

## Herramienta por línea de comando

La misma boticaria, sin app: corre en el **Termux oficial** y se maneja desde la terminal, con un
menú (`boticaria`) y el mismo panel de control abierto en el navegador. Repo:
**[ulises47123/boticaria-cli](https://github.com/ulises47123/boticaria-cli)**.

En Termux (de [F-Droid](https://f-droid.org/packages/com.termux/)), pegá:

```
curl -fsSL https://raw.githubusercontent.com/ulises47123/boticaria-cli/main/instalar | bash
```

Cuando termina, escribí `boticaria`. Después, el comando `instalar` actualiza todo.

> Usa el Termux oficial, así que no puede estar en el mismo celular que esta app 2.x (las dos son
> `com.termux`). Elegí una de las dos.

## Qué hace

**En WhatsApp** (escribí `/ayuda` en cualquier chat para ver la lista):

- **Stickers** con fotos, videos y textos (`/s`), y con sonido (`/sa`). Si el video tiene barras
  negras, las recorta solo.
- **Música y videos**: `/play` (busca la canción), `/youtube`, `/tiktok`, `/descargar` (Instagram
  y otras páginas).
- **Conversiones**: `/imagen` (sticker → imagen) y `/circular` (video → mensaje circular).
- **IA con nombre propio**: `/mica` contesta lo que le preguntes, con tonos (`/mica enojada`,
  `/mica loca`) y un límite de preguntas por día. El nombre se cambia desde el panel.
- **Grupos**: `/kill` y `/admitir` para los administradores, y juegos con monedas.
- **Imágenes**: `/bf` busca imágenes y GIF, `/foto` muestra la foto de perfil.
- **Comandos propios**: respuestas, efectos para fotos e interacciones con GIF (`/abrazar @alguien`).

**En la app y el panel de control:**

<p align="center">
  <img src="docs/capturas/panel.jpg" width="200" alt="Inicio del panel">
  <img src="docs/capturas/editor-tipo.jpg" width="200" alt="Qué pasa cuando alguien usa el comando">
  <img src="docs/capturas/presentacion.jpg" width="200" alt="Presentación del bot">
  <img src="docs/capturas/consola.jpg" width="200" alt="Consola de Termux">
</p>

- Prender y apagar comandos, crear los tuyos con **vista previa del chat**, elegir grupos,
  dueños y administradores.
- **Presentación del bot**: su nombre y un saludo con imagen o GIF arriba de `/ayuda`.
- **Exportar e importar** comandos, efectos y respuestas en un archivo `.boticaria`.
- **Consola de Termux** para los que saben (Avanzado).

<p align="center">
  <img src="docs/capturas/menu.jpg" width="200" alt="Menú de la tuerca">
  <img src="docs/capturas/colores.jpg" width="200" alt="Colores">
  <img src="docs/capturas/guia-1.jpg" width="200" alt="Guía">
</p>

- **Colores**: 5 combinaciones hechas, 27 temas más (Dracula, Nord, Synthwave…) y todo
  personalizable: fondo, detalles, letras, acabados y diseños.
- Idiomas: español, inglés, alemán y pirata.

## Licencia

Todo el proyecto es **código libre bajo GPLv3** (ver `LICENSE.md`), **incluida la parte de la
boticaria** (`app/src/main/java/ar/laboticaria/app/`, `app/src/main/assets/panel/`,
`boticaria-bot/`): al unirse con Termux, que es GPLv3, el APK entero se distribuye bajo GPLv3.
Copyright de la parte de la boticaria: ulises213, 2026. Los módulos `terminal-emulator` y
`terminal-view` de Termux son Apache 2.0. El README original de Termux está en
`README-termux-original.md`.

## Cómo está armado

| Parte | Qué es |
|---|---|
| `app/src/main/java/ar/laboticaria/app/` | La boticaria: pantalla principal (`PrincipalActivity`, la que abre el ícono), panel (`PanelActivity`), colores, idiomas, batería, Vigilante. |
| `MotorInterno.java` | Cómo la app maneja el bot: lo desarma en `~/la-boticaria`, corre `instalar.sh` e `iniciar.sh` en segundo plano con `TermuxService` (el de Termux, que es nuestro) y lo apaga por el guardián (`POST /apagar`) o, si no contesta, con `pkill`. |
| `app/src/main/assets/panel/` | El panel de control (página web dentro de la app). |
| `boticaria-bot/` | El bot y el guardián (`capa/guardian.mjs`), `instalar.sh` e `iniciar.sh`. Va dentro del APK como `assets/bot.tgz`. |
| `app/src/main/java/com/termux/` y `termux-shared/` | Termux, recortado (ver abajo). |

- El paquete es **`com.termux`** y el targetSdk es **28**, como en Termux: así sirven los programas y
  los paquetes oficiales (`pkg install …`). No subir el targetSdk (con 29 o más Android no deja
  ejecutar programas de la carpeta de datos).
- Datos del bot (no se tocan al actualizar): `~/.laboticaria/` (sesión de WhatsApp, clave,
  `config.json`, historial…). El código del bot: `~/la-boticaria/`. Registros:
  `~/la-boticaria/actualizacion.log` (instalación) y `~/la-boticaria/bot.log` (el bot andando).
- **Actualización sola:** cada compilación pone una versión nueva en `assets/version.txt`. Si el bot
  que está andando es de otra versión, la app lo reinstala sola, con la barrita de avance.
- La notificación fija de Termux («la boticaria») y su wake lock son lo que mantienen vivo al bot
  con la pantalla apagada. Tocarla abre la boticaria. «Exit» apaga todo (el Vigilante lo vuelve a
  encender a los 15 minutos si el bot estaba encendido).

### Qué se le sacó a Termux

Plugins y extras (Termux:API, :Boot, :Float, :Styling, :Tasker, :Widget, `sharedUserId`,
`RunCommandService` para apps externas), las varias sesiones (cajón lateral, lista y atajos: queda
una sola terminal) y las pantallas de ajustes (`SettingsActivity`, `HelpActivity`). Quedan el
bootstrap, `TermuxService`, `TermuxInstaller`, `termux.properties`, las teclas extra y `libtermux`.

## Compilar (Windows)

Necesita internet la primera vez (Gradle baja dependencias y los programas básicos de Termux).

```
set JAVA_HOME=C:\Users\Usuario\Music\proyectos\app-mando-facil\.tools\jdk
set ANDROID_HOME=C:\Users\Usuario\Android\sdk
gradlew.bat assembleDebug
```

- JDK 17, Gradle 9.2.1 (wrapper), AGP 8.13.2, compileSdk 36, NDK 28.2.13676358.
- La tarea `:app:prepararBot` corre sola antes de cada compilación: arma `assets/bot.tgz` con
  `boticaria-bot/` (sin `node_modules`, datos ni pruebas) y `assets/version.txt`.
- Firma: `local.properties` (no va a git) tiene `sdk.dir` y
  `boticaria.keystore=C\:/…/tools/firma.keystore` (alias `laboticaria`, claves `android`), o la
  variable `BOTICARIA_KEYSTORE`. Sin eso se firma con la clave de prueba pública de Termux.
- Salen los APK en `app/build/outputs/apk/debug/` (uno por procesador y uno `universal`). Para el
  teléfono alcanza el `arm64-v8a`. Las copias para instalar quedan en `apk/`.

## Probar el bot en la PC

Desde `boticaria-bot/`, con `npm install --cpu=wasm32 --omit=dev --legacy-peer-deps` y
`BOT_FFMPEG` apuntando a un ffmpeg:

```
node capa/guardian.mjs --probar        # carga el bot sin conectarse
cd bot && node prueba.js               # stickers, /bf, formato
cd bot && node prueba-panel.js         # permisos, /bot, comandos propios, respuestas, interacciones
```
