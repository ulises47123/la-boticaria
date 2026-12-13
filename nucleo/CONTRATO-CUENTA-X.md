# Cuenta de X y navegador integrado (propuesta para 1.4.0)

Evaluación del 13/12/2026. Junta Haiku de 4 perspectivas (ligereza, seguridad, estabilidad, simplicidad):
**4 de 4 votos por la opción A.** Investigación previa: Seal (`referencias\seal`), docs de gallery-dl y yt-dlp,
FxTwitter, vxTwitter y librerías Go para X.

## Diagnóstico con el link de prueba

`https://x.com/i/status/2132177572494750082` es una **foto** (personaje anime con un corazón, 1832x2958) de una
cuenta que X oculta a quien no tiene sesión. Marca `possibly_sensitive: false`.

| Camino | Resultado sin sesión |
|---|---|
| yt-dlp 2026.08.19 | `No video could be found in this tweet` (yt-dlp solo baja videos de X) |
| gallery-dl 1.32.22 | `AbortExtraction: 'Unavailable'` |
| Vista previa (`og:image`) | etiqueta vacía (por eso salía algo parecido a una captura) |
| Embed oficial `cdn.syndication.twimg.com` | `TweetTombstone` |
| api.fxtwitter.com | 404 |
| api.vxtwitter.com (tercero) | entrega `pbs.twimg.com/media/HZcEMi3WYAAW1fz.jpg` (foto original, 274 KB) |

Conclusión: hace falta sesión. gallery-dl y yt-dlp **ya no aceptan usuario y contraseña para X**: solo cookies
(`auth_token` y `ct0`) en un `cookies.txt` formato Netscape (`--cookies`). La rueda existente es esa. No se
programa un extractor propio.

## Opciones evaluadas

- **A (elegida):** pantalla nueva con el WebView del sistema. La persona inicia sesión a mano una vez y la app
  exporta las cookies de x.com a `cookies.txt` para gallery-dl y yt-dlp. Suma 0 MB de librerías.
- B, descartada: navegador headless (Chromium, Playwright o GeckoView). Suma de decenas a cientos de MB y aceptar
  pantallas de forma automática choca con los términos de X.
- C, descartada: librería Go con usuario y contraseña. Habría que guardar la contraseña y su README advierte
  bloqueos de cuenta. `n0madic/twitter-scraper` está archivada.
- D, solo como respaldo: vxTwitter o FxTwitter sin sesión. Son de terceros, sin garantía, y reciben la URL.
- E, solo como respaldo: pegar un `cookies.txt` exportado desde la PC. Usa el mismo camino `--cookies` que A.

## Diseño

### App (Java, sin librerías nuevas)
- `NavegadorX` es una Activity nueva con WebView: JavaScript, DOM storage y cookies activados. Usa el user agent
  por defecto (se reenvía a yt-dlp con `--add-header`). **Solo navega x.com, twitter.com y los dominios de login
  de X.** El resto se abre en el navegador del sistema.
- Botón «Listo»: `CookieManager.flush()` y lectura de la base `app_webview/Default/Cookies` en solo lectura. Es
  la idea de Seal, sin copiar su código porque Seal es GPL. Hay que leer la base porque `CookieManager.getCookie`
  no devuelve cookies HttpOnly y `auth_token` es HttpOnly.
  - Se toman solo los hosts `.x.com` y `.twitter.com`.
  - `expires_utc` está en microsegundos desde 1601. Se convierte a Unix así: `expires_utc/1e6 − 11644473600`.
    Las cookies de sesión (0) quedan con 30 días.
  - HttpOnly se escribe con el prefijo `#HttpOnly_`. `includeSubdomains` sale del dato real.
  - Si la lectura falla, por ejemplo porque Chromium cambió el esquema, la tarjeta ofrece la opción E.
- El archivo se guarda en `getNoBackupFilesDir()/cuenta-x/cookies.txt` con permisos privados. Android no lo
  respalda, el zip de «Respaldo completo» no lo incluye y nunca se imprime en el registro.
  El cifrado con Keystore se descartó: el motor necesita el archivo en claro y corre con el mismo usuario.
- Para obtener `@usuario`, el WebView carga `x.com/settings/account` o lee la cookie `twid` (`u=<id>`).
- `Botica` (puente JS) suma `abrirNavegadorX()`, `estadoCuentaX()`, `cerrarSesionX()`,
  `borrarCacheNavegador()` y `tamanoCacheNavegador()`.
- Cerrar sesión: `removeAllCookies`, `WebStorage.deleteAllData()`, borrar `cookies.txt` y avisar al motor.
  Borrar los datos locales no revoca la sesión en X: la tarjeta recomienda cerrarla también desde X.
- Borrar caché: `clearCache(true)`, `WebStorage.deleteAllData()` y borrar `app_webview/Default/Cache` y
  `Code Cache`. **Conserva la sesión.**

### Motor (Go)
- `Descargador` suma el campo `CookiesX` (ruta). `main.go` lo completa con un flag nuevo, `-cookies-x`, que
  pasa `MotorService`.
- `--cookies <ruta>` se agrega **solo** cuando el host es x.com, twitter.com o t.co resuelto: en `argsGalleryDl`
  (`galeria.go`) y en `argumentosYtdlp` (`argumentos.go`).
- Orden de planes para X: **gallery-dl** con cookies (fotos y videos) → yt-dlp con cookies → vxTwitter
  (interruptor, prendido por defecto, solo para la URL pública) → vista previa → imagen directa.
- Sesión vencida: si gallery-dl o yt-dlp responden 401, `login required`, `Could not authenticate` o
  `Unavailable` *teniendo cookies*, el motor marca `vencida`, no reintenta ese link más de una vez y avisa al
  dueño en «Yo» **una sola vez** por vencimiento.
- Quién puede usar la cuenta: por defecto **dueño y administradores**. Se puede cambiar a «todos» en la tarjeta.
  Para el resto, los links de X siguen por los planes sin sesión.
- Contenido marcado sensible (`possibly_sensitive`): en grupos no se manda si el interruptor «Permitir
  contenido sensible en grupos» está apagado (lo está por defecto). En «Yo» y en privados del dueño, sí.
- API (`servidor.go`, con clave): `GET /cuenta-x` (estado, @usuario, vencimiento, tamaño de caché) y
  `POST /cuenta-x/ajustes` (quién la usa, vxTwitter, sensible en grupos, limpieza automática). Las cookies
  nunca pasan por la API, el panel ni el log.

### Panel: tarjeta «Cuenta de X» en Ajustes (sin emojis)
- Estado: «Sesión iniciada como @usuario» / «Sin sesión» / «La sesión venció».
- Botones: «Iniciar sesión en X», «Cerrar sesión», «Borrar caché (ocupa N MB)».
- Interruptores: «Limpieza automática semanal» (prendido; borra solo caché), «Usar la cuenta: dueño y admins /
  todos», «Plan sin sesión (vxTwitter)», «Contenido sensible en grupos».
- Texto chico: «Conviene usar una cuenta secundaria. La app no guarda tu contraseña.»
- Mensajes del bot:
  - Sin sesión: «Este link de X pide iniciar sesión. El dueño puede hacerlo en Ajustes > Cuenta de X.»
  - Vencida (solo al dueño): «Se cerró la sesión de X. Volvé a iniciarla en Ajustes > Cuenta de X.»

## Criterios de aceptación

1. **Liviana:** la APK crece menos de 50 KB comparada con la 1.3.3 (arm64: 60,75 MB). Después de cerrar la
   pantalla de login, la RAM del proceso (`dumpsys meminfo`) vuelve a ±2 MB de la base.
2. **Link de prueba:** con sesión, `.ins https://x.com/i/status/2132177572494750082` en «Yo» del A30 manda la foto
   original (1832x2958) como foto, no como captura, en menos de 30 s. El registro muestra que la bajó gallery-dl
   con cookies.
3. **Batería de X:** con sesión, 10 de 10 links (foto suelta, carrusel, video y GIF, públicos y ocultos sin
   sesión) salen por gallery-dl o yt-dlp, sin caer a vxTwitter.
4. **Sin sesión:** el mismo link de prueba sale por vxTwitter si el interruptor está prendido. Si está apagado,
   el bot contesta el texto fijo en menos de 5 s. Nunca manda una `og:image` vacía.
5. **Iniciar sesión:** como mucho 3 toques desde Ajustes (sin contar escribir los datos en X). La tarjeta
   muestra «Sesión iniciada como @usuario» en menos de 60 s.
6. **Cerrar sesión:** en menos de 2 s, `adb shell run-as ... ls` no muestra `cookies.txt`, la tarjeta dice «Sin
   sesión» y la descarga siguiente no lleva `--cookies` en el registro.
7. **Borrar caché:** el tamaño baja a menos de 1 MB y el link de prueba sigue funcionando, porque la sesión se
   conserva. La limpieza automática se verifica adelantando la fecha guardada de la última limpieza.
8. **Secretos:** `grep -E "auth_token|ct0"` da 0 coincidencias en el registro, en el zip de respaldo y en las
   respuestas de la API, tras una corrida completa.
9. **Permisos:** con «dueño y admins», un no admin del grupo de prueba no usa la cuenta. Su link de X sigue por
   el plan sin sesión.
10. **Vencimiento:** con cookies inválidas a propósito, el dueño recibe el aviso una sola vez en menos de 60 s y
    el link no se reintenta en bucle.
11. **No rompe nada:** pasan los tests de `nucleo\descargas`, y TikTok, YouTube, Facebook e Instagram siguen
    iguales (sin `--cookies`). El bot sigue vinculado.

## Reglas para quien lo programe
- Subagentes Haiku. **No desvincular el bot** (ni Apagar/Desvincular ni `/cerrar-sesion`).
- Actualizar el A30 con `adb install -r`.
- Probar solo en «Yo» y en el grupo de prueba.
- El login en X lo hace el dueño con sus manos en el celular, nunca el agente.

## Interfaces fijas (para programar en paralelo; no cambiar nombres)

### Carpeta compartida app ↔ motor
`<getNoBackupFilesDir()>/cuenta-x/` (la app la crea):
- `cookies.txt`: Netscape. Existe solo si hay sesión. Lo escribe solo la app (archivo temporal + rename).
- `usuario.txt`: el @usuario sin la arroba (puede faltar).
- El motor recibe la carpeta con el flag nuevo **`-cuenta-x <carpeta>`**, que `MotorService` pasa.
  En cada descarga mira si `cookies.txt` existe y no está vacío, así que no hace falta reiniciar el motor.

### Motor
- Interfaz `Contenido` del bot sin cambios. El bot decide si la persona puede usar la cuenta y lo marca en el
  contexto con `descargas.ConCuentaX(ctx)`. `descargas` lo lee con `usaCuentaX(ctx)`.
- `Resultado` suma el campo `Sensible bool` (dato `possibly_sensitive` o `sensitive`, si se puede obtener).
- Guarda la configuración en config.json bajo `cuenta_x`:
  `{"quien":"admins"|"todos","vxtwitter":true,"sensible_grupos":false}` (estos son los valores por defecto).
- Sesión vencida: archivo `<datos>/cuenta-x-vencida.json` con `{"mtime": <mtime de cookies.txt al marcar>}`.
  `vencida` = el archivo existe y el mtime coincide. Cuando la app escribe cookies nuevas, el mtime cambia y la
  sesión deja de figurar vencida.
- API (con clave, como el resto):
  - `GET /cuenta-x` → `{"sesion":bool,"usuario":"","vencida":bool,"quien":"admins","vxtwitter":true,"sensible_grupos":false}`
  - `POST /cuenta-x/ajustes` con cuerpo parcial `{"quien"?, "vxtwitter"?, "sensible_grupos"?}` → la misma respuesta que GET.

### App: puente `Botica` (devuelve String JSON o tipos simples)
- `abrirNavegadorX()`: abre la Activity `NavegadorX`.
- `estadoCuentaX()` → `{"sesion":bool,"usuario":"","cache_bytes":n,"auto_limpieza":bool,"ultima_limpieza":ms}`
- `cerrarSesionX()` → `true` / `false`
- `borrarCacheNavegador()` → bytes que quedan (long)
- `setAutoLimpieza(boolean)`
- Al volver de `NavegadorX`, `PrincipalActivity.onResume` llama
  `evaluateJavascript("window.alVolverCuentaX && alVolverCuentaX()")`.
- Limpieza automática: si está activa y pasaron 7 días o más, al abrir la app se borran solo las carpetas de
  caché del WebView. Las preferencias se guardan en SharedPreferences de la app.
