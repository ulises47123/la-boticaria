package ar.laboticaria.nativa;

import android.content.Context;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;

/**
 * El registro del motor: <filesDir>/datos/nucleo.log. Todo lo que escribe el motor (salida y
 * errores) se AÑADE al final. Rotación simple: al llegar a 2 MB el archivo pasa a nucleo.log.1
 * (reemplazando el anterior) y se empieza uno nuevo.
 */
final class Registro {
    static final String NOMBRE = "nucleo.log";
    static final long MAX_BYTES = 2L * 1024 * 1024;

    private Registro() {
    }

    static File archivo(Context c) {
        File carpeta = new File(c.getFilesDir(), "datos");
        carpeta.mkdirs();
        return new File(carpeta, NOMBRE);
    }

    /** Agrega bytes (los primeros n de b) al registro. Lo llaman varios hilos: va sincronizado. */
    static synchronized void escribir(Context c, byte[] b, int n) {
        try {
            File f = archivo(c);
            if (f.length() + n > MAX_BYTES) rotar(f);
            try (FileOutputStream out = new FileOutputStream(f, true)) {
                out.write(b, 0, n);
            }
        } catch (IOException ignorado) {
            // si no se puede escribir el registro, el motor sigue igual
        }
    }

    /** Agrega una línea con la hora (para lo que escribe la propia app). */
    static void linea(Context c, String texto) {
        String hora = new SimpleDateFormat("yyyy-MM-dd HH:mm:ss", Locale.US).format(new Date());
        byte[] b = ("[" + hora + "] [app] " + texto + "\n").getBytes(java.nio.charset.StandardCharsets.UTF_8);
        escribir(c, b, b.length);
    }

    private static void rotar(File f) {
        File anterior = new File(f.getParentFile(), NOMBRE + ".1");
        //noinspection ResultOfMethodCallIgnored
        anterior.delete();
        //noinspection ResultOfMethodCallIgnored
        f.renameTo(anterior);
    }
}
