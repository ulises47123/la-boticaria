package ar.laboticaria.nativa;

import android.app.Activity;
import android.content.Context;
import android.content.SharedPreferences;
import android.database.Cursor;
import android.database.sqlite.SQLiteDatabase;
import android.webkit.CookieManager;
import android.webkit.WebStorage;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.OutputStreamWriter;
import java.io.Writer;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.function.Predicate;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Cuenta de X: la sesión que la persona inicia en NavegadorX se exporta a cookies.txt (formato
 * Netscape) para que el motor la use con gallery-dl y yt-dlp. Acá también están el estado, la
 * limpieza de caché y el cierre de sesión que usa el puente «Botica».
 * Nunca se loguean valores de cookies.
 */
final class CuentaX {
    /** Carpeta compartida con el motor: <getNoBackupFilesDir()>/cuenta-x */
    static final String CARPETA = "cuenta-x";
    static final String ARCHIVO_COOKIES = "cookies.txt";
    static final String ARCHIVO_USUARIO = "usuario.txt";
    static final String PREFS = "cuenta_x";
    private static final String CLAVE_AUTO = "auto_limpieza";
    private static final String CLAVE_ULTIMA = "ultima_limpieza";
    private static final long DIA_MS = 24L * 60 * 60 * 1000;
    private static final long DIAS_LIMPIEZA = 7;
    private static final long DIAS_COOKIE = 30;
    /** Segundos entre 1601-01-01 (base de expires_utc de Chromium) y 1970-01-01. */
    private static final long OFFSET_CHROMIUM_S = 11644473600L;
    private static final String ORIGEN_X = "https://x.com";
    private static final String DOMINIO_X = ".x.com";
    private static final Pattern HANDLE = Pattern.compile("[A-Za-z0-9_]{1,15}");
    private static final Pattern ID_TWID = Pattern.compile("u=(\\d+)");
    private static final Pattern CONTROL = Pattern.compile("[\\t\\r\\n]");

    private CuentaX() {
    }

    // ---------- carpetas y preferencias ----------

    /** La carpeta compartida con el motor (se crea si falta). */
    static File carpeta(Context c) {
        File f = new File(c.getNoBackupFilesDir(), CARPETA);
        f.mkdirs();
        return f;
    }

    static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    static boolean haySesion(Context c) {
        File f = new File(carpeta(c), ARCHIVO_COOKIES);
        return f.isFile() && f.length() > 0;
    }

    /** El @usuario guardado (sin la arroba) o "id 123", o "" si no hay. */
    static String usuarioGuardado(Context c) {
        File f = new File(carpeta(c), ARCHIVO_USUARIO);
        if (!f.isFile()) return "";
        try (BufferedReader r = new BufferedReader(new InputStreamReader(new FileInputStream(f), StandardCharsets.UTF_8))) {
            String linea = r.readLine();
            return linea == null ? "" : linea.trim();
        } catch (IOException e) {
            return "";
        }
    }

    static boolean autoLimpieza(Context c) {
        return prefs(c).getBoolean(CLAVE_AUTO, true);
    }

    static void setAutoLimpieza(Context c, boolean encendida) {
        prefs(c).edit().putBoolean(CLAVE_AUTO, encendida).apply();
    }

    /** Estado para el panel: {"sesion","usuario","cache_bytes","auto_limpieza","ultima_limpieza"}. */
    static String estadoJson(Context c) {
        JSONObject o = new JSONObject();
        try {
            o.put("sesion", haySesion(c));
            o.put("usuario", usuarioGuardado(c));
            o.put("cache_bytes", tamanoCache(c));
            o.put("auto_limpieza", autoLimpieza(c));
            o.put("ultima_limpieza", prefs(c).getLong(CLAVE_ULTIMA, 0L));
        } catch (JSONException e) {
            // solo pasa con números no válidos: no ocurre acá
        }
        return o.toString();
    }

    // ---------- exportar la sesión ----------

    /**
     * Llamado por NavegadorX al cerrar, en un hilo propio. perfilHref es el href del link de perfil
     * leído de la página (puede ser ""). Devuelve true si quedó cookies.txt con sesión.
     */
    static boolean guardarSesion(Context c, String perfilHref) {
        try {
            // flush() es asíncrono: se da un momento para que Chromium escriba la base
            Thread.sleep(600);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        long ahora = System.currentTimeMillis();
        List<String> lineas = leerBaseWebView(c, ahora, CuentaX::esDeX);
        if (!tieneAuth(lineas)) {
            lineas = cookiesDelGestor(ahora, ORIGEN_X, DOMINIO_X);
        }
        if (!tieneAuth(lineas)) {
            borrarCookies(c);
            Registro.linea(c, "Cuenta de X: no se encontró la sesión.");
            return false;
        }
        try {
            escribirCookies(c, ARCHIVO_COOKIES, lineas);
        } catch (IOException e) {
            Registro.linea(c, "Cuenta de X: no pude guardar la sesión (" + e.getClass().getSimpleName() + ").");
            return false;
        }
        String usuario = usuarioDesde(perfilHref, lineas);
        try {
            escribirUsuario(c, usuario);
        } catch (IOException e) {
            Registro.linea(c, "Cuenta de X: no pude guardar el usuario.");
        }
        Registro.linea(c, "Cuenta de X: sesión guardada.");
        return true;
    }

    /** Método A: lee la base de cookies del WebView en solo lectura. deSitio elige de qué hosts son. */
    static List<String> leerBaseWebView(Context c, long ahora, Predicate<String> deSitio) {
        List<String> out = new ArrayList<>();
        String[] rutas = {"app_webview/Default/Cookies", "app_webview/Cookies"};
        for (String ruta : rutas) {
            File f = new File(c.getDataDir(), ruta);
            if (!f.isFile()) continue;
            try (SQLiteDatabase db = SQLiteDatabase.openDatabase(f.getAbsolutePath(), null, SQLiteDatabase.OPEN_READONLY)) {
                boolean httpOnly = tieneColumna(db, "is_httponly");
                String sql = "SELECT host_key, name, value, path, expires_utc, is_secure, "
                        + (httpOnly ? "is_httponly" : "0") + " FROM cookies";
                try (Cursor cur = db.rawQuery(sql, null)) {
                    while (cur.moveToNext()) {
                        String host = cur.getString(0);
                        if (!deSitio.test(host)) continue;
                        String nombre = nuevoTexto(cur.getString(1));
                        String valor = nuevoTexto(cur.getString(2));
                        String path = cur.getString(3);
                        if (path == null || path.isEmpty()) path = "/";
                        String linea = linea(host, path, cur.getInt(5) != 0, cur.getInt(6) != 0,
                                expiracionUnix(cur.getLong(4), ahora), nombre, valor);
                        if (linea != null) out.add(linea);
                    }
                }
            } catch (RuntimeException e) {
                // solo el tipo de error: el mensaje podría traer rutas o datos
                Registro.linea(c, "Cuenta de X: no pude leer las cookies del navegador (" + e.getClass().getSimpleName() + ").");
                out.clear();
            }
            if (!out.isEmpty()) break;
        }
        return out;
    }

    /** Método B: CookieManager (no ve las HttpOnly, por eso va de segundo). */
    static List<String> cookiesDelGestor(long ahora, String origen, String dominio) {
        List<String> out = new ArrayList<>();
        String todas = CookieManager.getInstance().getCookie(origen);
        if (todas == null || todas.isEmpty()) return out;
        long exp = ahora / 1000L + DIAS_COOKIE * 86400L;
        for (String par : todas.split(";")) {
            int i = par.indexOf('=');
            if (i <= 0) continue;
            String linea = linea(dominio, "/", true, false, exp,
                    par.substring(0, i).trim(), par.substring(i + 1).trim());
            if (linea != null) out.add(linea);
        }
        return out;
    }

    private static boolean tieneColumna(SQLiteDatabase db, String columna) {
        try (Cursor c = db.rawQuery("PRAGMA table_info(cookies)", null)) {
            while (c.moveToNext()) {
                if (columna.equals(c.getString(1))) return true;
            }
        }
        return false;
    }

    /** true para x.com, twitter.com y sus subdominios (no box.com ni fakex.com). */
    static boolean esDeX(String host) {
        if (host == null) return false;
        String h = host.startsWith(".") ? host.substring(1) : host;
        h = h.toLowerCase(Locale.ROOT);
        return h.equals("x.com") || h.endsWith(".x.com") || h.equals("twitter.com") || h.endsWith(".twitter.com");
    }

    /** Expiración Unix; las de sesión (0) o vencidas en el pasado quedan con 30 días. */
    static long expiracionUnix(long expiresUtc, long ahora) {
        if (expiresUtc > 0) {
            long s = expiresUtc / 1000000L - OFFSET_CHROMIUM_S;
            if (s > 0) return s;
        }
        return ahora / 1000L + DIAS_COOKIE * 86400L;
    }

    /** Una línea Netscape (7 campos separados por TAB), o null si algún campo no es válido. */
    private static String linea(String dominio, String path, boolean seguro, boolean soloHttp,
                                long expiraUnix, String nombre, String valor) {
        if (dominio == null || dominio.isEmpty() || nombre == null || nombre.isEmpty()) return null;
        if (CONTROL.matcher(dominio + path + nombre + valor).find()) return null;
        boolean subdominios = dominio.startsWith(".");
        return (soloHttp ? "#HttpOnly_" : "") + dominio + "\t"
                + (subdominios ? "TRUE" : "FALSE") + "\t"
                + path + "\t"
                + (seguro ? "TRUE" : "FALSE") + "\t"
                + expiraUnix + "\t"
                + nombre + "\t"
                + (valor == null ? "" : valor);
    }

    private static String nuevoTexto(String s) {
        return s == null ? "" : s;
    }

    private static boolean tieneAuth(List<String> lineas) {
        return tieneCookie(lineas, "auth_token");
    }

    static boolean tieneCookie(List<String> lineas, String nombre) {
        for (String l : lineas) {
            String[] f = l.split("\t", -1);
            if (f.length >= 7 && nombre.equals(f[5]) && !f[6].isEmpty()) return true;
        }
        return false;
    }

    /** Usuario: el handle del link de perfil si es válido; si no, "id <número>" desde twid; o "". */
    private static String usuarioDesde(String perfilHref, List<String> lineas) {
        String href = perfilHref == null ? "" : perfilHref.trim();
        href = href.substring(href.lastIndexOf('/') + 1);
        if (HANDLE.matcher(href).matches()) return href;
        for (String l : lineas) {
            String[] f = l.split("\t", -1);
            if (f.length >= 7 && "twid".equals(f[5])) {
                String valor = f[6].replace("%3D", "=").replace("%3d", "=");
                Matcher m = ID_TWID.matcher(valor);
                if (m.find()) return "id " + m.group(1);
            }
        }
        return "";
    }

    /** Escribe a un .tmp y lo renombra, con permisos privados. */
    static void escribirCookies(Context c, String archivo, List<String> lineas) throws IOException {
        File dir = carpeta(c);
        File tmp = new File(dir, archivo + ".tmp");
        File fin = new File(dir, archivo);
        try (Writer w = new OutputStreamWriter(new FileOutputStream(tmp), StandardCharsets.UTF_8)) {
            w.write("# Netscape HTTP Cookie File\n");
            for (String l : lineas) {
                w.write(l);
                w.write("\n");
            }
        }
        tmp.setReadable(true, true);
        tmp.setWritable(true, true);
        if (!tmp.renameTo(fin)) {
            fin.delete();
            if (!tmp.renameTo(fin)) throw new IOException("no se pudo renombrar");
        }
    }

    private static void escribirUsuario(Context c, String usuario) throws IOException {
        File dir = carpeta(c);
        File fin = new File(dir, ARCHIVO_USUARIO);
        if (usuario.isEmpty()) {
            fin.delete();
            return;
        }
        File tmp = new File(dir, ARCHIVO_USUARIO + ".tmp");
        try (Writer w = new OutputStreamWriter(new FileOutputStream(tmp), StandardCharsets.UTF_8)) {
            w.write(usuario);
            w.write("\n");
        }
        tmp.setReadable(true, true);
        tmp.setWritable(true, true);
        if (!tmp.renameTo(fin)) {
            fin.delete();
            if (!tmp.renameTo(fin)) throw new IOException("no se pudo renombrar");
        }
    }

    private static void borrarCookies(Context c) {
        File dir = carpeta(c);
        new File(dir, ARCHIVO_COOKIES).delete();
        new File(dir, ARCHIVO_COOKIES + ".tmp").delete();
    }

    // ---------- caché del navegador (conserva la sesión) ----------

    /** Carpetas de caché del WebView. NO incluye Cookies ni Local Storage. */
    private static File[] carpetasCache(Context c) {
        File datos = c.getDataDir();
        File cache = c.getCacheDir();
        return new File[]{
                new File(cache, "WebView"),
                new File(cache, "org.chromium.android_webview"),
                new File(datos, "app_webview/Default/Cache"),
                new File(datos, "app_webview/Default/Code Cache"),
                new File(datos, "app_webview/Default/GPUCache"),
                new File(datos, "app_webview/Cache"),
                new File(datos, "app_webview/Code Cache"),
                new File(datos, "app_webview/GPUCache")
        };
    }

    static long tamanoCache(Context c) {
        long total = 0;
        for (File f : carpetasCache(c)) total += tamano(f);
        return total;
    }

    private static long tamano(File f) {
        if (!f.exists()) return 0;
        if (f.isFile()) return f.length();
        long total = 0;
        File[] hijos = f.listFiles();
        if (hijos != null) {
            for (File h : hijos) total += tamano(h);
        }
        return total;
    }

    /** Vacía las carpetas de caché y devuelve los bytes que quedan. Guarda la fecha de limpieza. */
    static long borrarCache(Context c) {
        for (File carpeta : carpetasCache(c)) {
            File[] hijos = carpeta.listFiles();
            if (hijos == null) continue;
            for (File h : hijos) borrarRecursivo(h);
        }
        prefs(c).edit().putLong(CLAVE_ULTIMA, System.currentTimeMillis()).apply();
        return tamanoCache(c);
    }

    private static void borrarRecursivo(File f) {
        if (f.isDirectory()) {
            File[] hijos = f.listFiles();
            if (hijos != null) {
                for (File h : hijos) borrarRecursivo(h);
            }
        }
        f.delete();
    }

    /**
     * Limpieza automática: si está activa y pasaron 7 días o más desde la última, borra la caché en
     * un hilo. La primera vez (nunca) solo guarda la fecha de hoy.
     */
    static void revisarLimpiezaAuto(Context c) {
        SharedPreferences p = prefs(c);
        if (!p.getBoolean(CLAVE_AUTO, true)) return;
        long ahora = System.currentTimeMillis();
        long ultima = p.getLong(CLAVE_ULTIMA, 0L);
        if (ultima == 0L) {
            p.edit().putLong(CLAVE_ULTIMA, ahora).apply();
            return;
        }
        if (ahora - ultima < DIAS_LIMPIEZA * DIA_MS) return;
        final Context app = c.getApplicationContext();
        new Thread(() -> borrarCache(app), "cuenta-x-limpieza").start();
    }

    // ---------- cerrar sesión ----------

    /**
     * Borra las cookies y el almacenamiento web, vuelve a poner la cookie de clave del panel (la
     * borra removeAllCookies) y quita cookies.txt y usuario.txt. Espera a la UI con timeout.
     */
    static boolean cerrarSesion(Activity a) {
        final String token = Ajustes.token(a);
        final String origenPanel = "http://127.0.0.1:" + MotorService.PUERTO;
        final CountDownLatch fin = new CountDownLatch(1);
        a.runOnUiThread(() -> {
            try {
                CookieManager cm = CookieManager.getInstance();
                cm.removeAllCookies(hecho -> {
                    // el panel usa esta cookie para la API: se restaura enseguida
                    cm.setCookie(origenPanel, "clave=" + token + "; Path=/; HttpOnly; SameSite=Strict");
                    cm.flush();
                    fin.countDown();
                });
                for (String o : new String[] {"https://x.com", "https://twitter.com", "https://mobile.x.com", "https://mobile.twitter.com"}) WebStorage.getInstance().deleteOrigin(o);
            } catch (RuntimeException e) {
                fin.countDown();
            }
        });
        boolean listo = false;
        try {
            listo = fin.await(3, TimeUnit.SECONDS);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        borrarCookies(a);
        new File(carpeta(a), ARCHIVO_USUARIO).delete();
        Registro.linea(a, "Cuenta de X: sesión cerrada.");
        return listo;
    }
}
