package ar.laboticaria.nativa;

import android.content.Context;
import android.webkit.CookieManager;

import java.io.File;
import java.io.IOException;
import java.util.List;
import java.util.Locale;

/**
 * Sesión de TikTok: la persona la inicia en NavegadorX (extra SITIO = TIKTOK) y se exporta a
 * tiktok-cookies.txt, en la misma carpeta que la de X. El motor la usa solo para links de TikTok que
 * no pudo bajar sin sesión. Nunca se loguean valores de cookies.
 */
final class CuentaTikTok {
    static final String INICIO = "https://www.tiktok.com/login";
    private static final String ARCHIVO = "tiktok-cookies.txt";
    private static final String ORIGEN = "https://www.tiktok.com";
    private static final String DOMINIO = ".tiktok.com";
    private static final String COOKIE_SESION = "sessionid";

    private CuentaTikTok() {
    }

    static boolean esDeTikTok(String host) {
        if (host == null) return false;
        String h = (host.startsWith(".") ? host.substring(1) : host).toLowerCase(Locale.ROOT);
        return h.equals("tiktok.com") || h.endsWith(".tiktok.com");
    }

    /** Hosts que puede abrir la pantalla de inicio de sesión. */
    static boolean hostPermitido(String host) {
        String h = host.toLowerCase(Locale.ROOT);
        return esDeTikTok(h)
                || h.equals("tiktokv.com") || h.endsWith(".tiktokv.com")
                || h.equals("appleid.apple.com")
                || h.equals("accounts.google.com")
                || h.equals("facebook.com") || h.endsWith(".facebook.com");
    }

    /** Llamado por NavegadorX al tocar Listo, en un hilo propio. true si quedó la sesión guardada. */
    static boolean guardarSesion(Context c) {
        try {
            Thread.sleep(600); // flush() es asíncrono: se espera a que Chromium escriba la base
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        long ahora = System.currentTimeMillis();
        List<String> lineas = CuentaX.leerBaseWebView(c, ahora, CuentaTikTok::esDeTikTok);
        if (!CuentaX.tieneCookie(lineas, COOKIE_SESION)) {
            lineas = CuentaX.cookiesDelGestor(ahora, ORIGEN, DOMINIO);
        }
        if (!CuentaX.tieneCookie(lineas, COOKIE_SESION)) {
            Registro.linea(c, "Cuenta de TikTok: no se encontró la sesión.");
            return false;
        }
        try {
            CuentaX.escribirCookies(c, ARCHIVO, lineas);
        } catch (IOException e) {
            Registro.linea(c, "Cuenta de TikTok: no pude guardar la sesión (" + e.getClass().getSimpleName() + ").");
            return false;
        }
        Registro.linea(c, "Cuenta de TikTok: sesión guardada.");
        return true;
    }

    /** Borra el archivo del motor y vence las cookies de TikTok del navegador. No toca las de X ni las del panel. */
    static boolean cerrarSesion(Context c) {
        CookieManager cm = CookieManager.getInstance();
        String todas = cm.getCookie(ORIGEN);
        if (todas != null) {
            for (String par : todas.split(";")) {
                int i = par.indexOf('=');
                if (i <= 0) continue;
                String vencida = par.substring(0, i).trim() + "=; Path=/; Max-Age=0; Secure";
                cm.setCookie(ORIGEN, vencida + "; Domain=" + DOMINIO);
                cm.setCookie(ORIGEN, vencida);
            }
            cm.flush();
        }
        File f = new File(CuentaX.carpeta(c), ARCHIVO);
        boolean listo = !f.exists() || f.delete();
        Registro.linea(c, listo ? "Cuenta de TikTok: sesión cerrada." : "Cuenta de TikTok: no pude borrar la sesión.");
        return listo;
    }
}
