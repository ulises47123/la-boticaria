package ar.laboticaria.nativa;

import android.content.Context;
import android.content.SharedPreferences;

import java.security.SecureRandom;

/**
 * Preferencias privadas de la app: si el usuario quiere el motor encendido y el token que el motor
 * pide en cada petición (cabecera X-Clave). El token se genera una sola vez y no sale de la app:
 * el panel lo recibe en la URL, y el puente JS nunca lo expone.
 */
final class Ajustes {
    private static final String ARCHIVO = "ajustes";
    private static final String QUIERE = "quiereEncendido";
    private static final String TOKEN = "token";

    private Ajustes() {
    }

    static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(ARCHIVO, Context.MODE_PRIVATE);
    }

    /** Por defecto está encendido (la primera vez que se abre la app). */
    static boolean quiereEncendido(Context c) {
        return prefs(c).getBoolean(QUIERE, true);
    }

    /** commit() y no apply(): el servicio tiene que ver el cambio al instante. */
    static void quiereEncendido(Context c, boolean encendido) {
        prefs(c).edit().putBoolean(QUIERE, encendido).commit();
    }

    /** 32 caracteres hexadecimales al azar (16 bytes), creados la primera vez. */
    static synchronized String token(Context c) {
        SharedPreferences p = prefs(c);
        String token = p.getString(TOKEN, null);
        if (token == null) {
            byte[] azar = new byte[16];
            new SecureRandom().nextBytes(azar);
            StringBuilder s = new StringBuilder(32);
            for (byte b : azar) {
                s.append(Character.forDigit((b >> 4) & 0xF, 16));
                s.append(Character.forDigit(b & 0xF, 16));
            }
            token = s.toString();
            p.edit().putString(TOKEN, token).commit();
        }
        return token;
    }
}
