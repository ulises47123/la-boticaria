# la boticaria (fork de Termux)

Fork recortado de [termux-app](https://github.com/termux/termux-app) (commit
`8629e632fcb95da272221be327db653fb24befe9`) para juntar Termux y **la boticaria** en un solo APK.
El primer commit de este repo es el código oficial sin tocar; los siguientes son los cambios.

Licencia: GPLv3 (ver `LICENSE.md`; `terminal-emulator` y `terminal-view` son Apache 2.0). El
README original de Termux quedó en `README-termux-original.md`.

## Qué es igual que Termux

- Paquete / applicationId **`com.termux`** (y `TERMUX_PACKAGE_NAME` en termux-shared): así sirven
  los bootstraps y los paquetes oficiales (`pkg install …`), que tienen `/data/data/com.termux`
  escrito adentro.
- **targetSdk 28** (como el oficial). No subirlo: con 29 o más Android no deja ejecutar binarios
  de la carpeta de datos y se rompe todo.
- Bootstrap, `TermuxInstaller`, `TermuxService`, `termux.properties` (con sus valores por defecto),
  teclas extra y la biblioteca nativa `libtermux` (JNI).

**Ojo:** como el paquete es `com.termux`, no se puede instalar al lado del Termux oficial (firma
distinta). Hay que desinstalar Termux antes, y eso borra lo que tenía adentro.

## Qué se sacó

- **Nombre e ícono:** se llama «la boticaria» y usa el ícono de la app de la boticaria.
- **Plugins y extras:** `RunCommandService` (comandos desde apps externas), `android:sharedUserId`
  (lo que dejaba que Termux:API, :Boot, :Float, :Styling, :Tasker y :Widget compartieran el uid),
  las preferencias de esos plugins en termux-shared, el menú «Style» (Termux:Styling) y el aviso
  de plugins instalados/actualizados en `SystemEventReceiver` (ahora solo atiende el arranque del
  teléfono).
- **Varias sesiones:** sin cajón lateral, sin lista de sesiones, sin botón ni atajos de teclado
  para crear, cambiar o renombrar sesiones, y sin los accesos directos «New session» del ícono.
  Hay una sola terminal. Si el shell termina bien, la pantalla se cierra; al volver se abre otro.
  La tecla extra `DRAWER` (si alguien la pone en `termux.properties`) ahora abre el menú.
- **Ajustes:** `SettingsActivity`, todos sus fragments y XML de preferencias, y `HelpActivity`
  (se abría desde el cajón y el menú).

Quedó adentro, aunque diga «plugin»: `TermuxPluginUtils` (lo usa `TermuxService` para informar
errores y resultados de los comandos) y las constantes de `TermuxConstants`.

## Compilar (Windows)

Necesita internet la primera vez (Gradle baja dependencias y los bootstrap zips de GitHub).

```
set JAVA_HOME=C:\Users\Usuario\Music\proyectos\app-mando-facil\.tools\jdk
set ANDROID_HOME=C:\Users\Usuario\Android\sdk
gradlew.bat assembleDebug
```

- JDK 17, Gradle 9.2.1 (el wrapper), AGP 8.13.2, compileSdk 36, NDK **28.2.13676358**
  (`gradle.properties`; el oficial pide 29).
- `local.properties` (no va a git) tiene `sdk.dir` y la firma:
  `boticaria.keystore=C\:/…/app-bot-android-copia-terius-20261127/tools/firma.keystore`
  (alias `laboticaria`, claves `android`). También se puede pasar con la variable
  `BOTICARIA_KEYSTORE`. Sin eso, el debug se firma con la clave pública de prueba de Termux.
- APKs: `app/build/outputs/apk/debug/la-boticaria_apt-android-7-debug_<abi>.apk` (uno por
  arquitectura y uno `universal`). Para el teléfono alcanza `arm64-v8a`.
