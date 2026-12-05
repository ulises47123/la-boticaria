# la boticaria 2.1 (con Termux adentro)

Bot de WhatsApp que anda en el teléfono, sin PC, con un **panel de control** para configurarlo sin
saber programar. Hecha por **ulises213**.

Desde la 2.0 es **una sola app**: la boticaria y [Termux](https://github.com/termux/termux-app)
quedaron unidas en el mismo APK. La app trae adentro los programas básicos de Termux, instala y
enciende el bot sola (sin abrir otra app, sin pegar comandos, sin «allow-external-apps») y tiene
una terminal completa en el panel → **Avanzado → Terminal**.

## Descargar

La app está en **[Releases](../../releases/latest)**:

- `la-boticaria-2.1-universal.apk`: anda en cualquier celular. Si no sabés cuál bajar, bajá esta.
- `la-boticaria-2.1-arm64.apk`: más liviana, para celulares de 64 bits (casi todos los nuevos).
- `la-boticaria-2.1-arm32.apk`: para celulares viejos de 32 bits.

Si Android dice que no se puede instalar, casi siempre es una de estas tres cosas: hay un Termux
oficial instalado (ver el aviso de abajo), el celular es de 32 bits y se bajó la arm64, o Play
Protect la frenó («Más detalles → Instalar de todas formas»).

> **AVISO antes de instalar**
>
> 1. Hay que **desinstalar el Termux oficial** (usa el mismo nombre de paquete, `com.termux`, con
>    otra firma, y Android no deja tener los dos). Desinstalarlo **borra todo lo que tenía adentro**,
>    incluido el bot viejo y su sesión de WhatsApp. Si hay algo que guardar, copialo antes.
> 2. Hay que **desinstalar la boticaria vieja** (`ar.laboticaria.app`, la 1.x): si no, quedan dos
>    íconos y dos apps peleando por el mismo bot.
> 3. Después de instalar la 2.0 hay que **volver a vincular WhatsApp** (la sesión vieja estaba dentro
>    del Termux que se desinstaló).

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

## Pasos del usuario en el teléfono

1. Desinstalar el Termux oficial y la boticaria vieja (ver el aviso de arriba).
2. Instalar el APK de [Releases](../../releases/latest), abrir **la boticaria** y tocar **Instalar**. Primero sale
   un cartel con los programas básicos (menos de un minuto) y después la barrita del bot (la primera
   vez, varios minutos con internet). Cuando termina, el bot se enciende solo.
3. Vincular WhatsApp con el código, como siempre, y completar «Que no se apague».
