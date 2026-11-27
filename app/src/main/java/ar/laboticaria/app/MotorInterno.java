package ar.laboticaria.app;

import static ar.laboticaria.app.Idioma.t;

import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;

import com.termux.app.TermuxInstaller;
import com.termux.app.TermuxService;
import com.termux.shared.shell.command.ExecutionCommand.Runner;
import com.termux.shared.termux.TermuxConstants;
import com.termux.shared.termux.TermuxConstants.TERMUX_APP.TERMUX_SERVICE;

import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;

/**
 * Desde la 2.0 la boticaria y Termux son la misma app (paquete com.termux, el mismo usuario de
 * Linux). Este motor ya no le pide nada a otra app (RUN_COMMAND, allow-external-apps, pegar el
 * instalador): escribe el bot directo en ~/la-boticaria y le pide a TermuxService, que es nuestro,
 * que corra los scripts en segundo plano. TermuxService tiene su notificación fija y el wake lock,
 * que es lo que mantiene vivo al bot con la pantalla apagada.
 */
final class MotorInterno extends Motor {
    private static final String BASH = TermuxConstants.TERMUX_BIN_PREFIX_DIR_PATH + "/bash";
    private static final String CASA = TermuxConstants.TERMUX_HOME_DIR_PATH;
    private static final String CARPETA = CASA + "/la-boticaria";
    /** Lo que escribe instalar.sh para la barrita, y el código con que terminó la instalación. */
    private static final String AVANCE = CARPETA + "/.avance";
    private static final String RESULTADO = CARPETA + "/.resultado";
    private static final String REGISTRO = CARPETA + "/actualizacion.log";
    /** La clave que guarda el guardián (ver capa/guardian.mjs, ARCHIVO_CLAVE). */
    private static final String ARCHIVO_CLAVE = CASA + "/.laboticaria/clave";
    /** Una instalación con «pkg upgrade» la primera vez puede tardar bastante. */
    private static final long INSTALAR_MAXIMO_MS = 40 * 60 * 1000L;

    /** Hay una instalación en curso (en este proceso). */
    private static volatile boolean instalando;

    MotorInterno(Context c) {
        super(c);
    }

    @Override
    String descripcion() {
        return t("El bot corre dentro de esta app (con Termux adentro), en este teléfono.");
    }

    @Override
    String queFalta() {
        return null; // todo lo que hace falta viene en el APK
    }

    @Override
    String permiso() {
        return null; // ya no hace falta el permiso RUN_COMMAND: es la misma app
    }

    /** Si ya están los programas básicos (bash, apt…). Si no, hay que instalarlos con una Activity. */
    static boolean hayBootstrap() {
        return TermuxInstaller.isBootstrapInstalled();
    }

    /** Si el bot ya está desarmado en ~/la-boticaria (no dice si quedó bien instalado). */
    static boolean hayBot() {
        return new File(CARPETA, "iniciar.sh").isFile() && new File(CARPETA, "node_modules").isDirectory();
    }

    /** La versión del bot que está en ~/la-boticaria ("" si no hay). */
    static String versionInstalada() {
        try (InputStream in = new java.io.FileInputStream(new File(CARPETA, "VERSION"))) {
            return new String(leerTodo(in), "UTF-8").trim();
        } catch (IOException e) {
            return "";
        }
    }

    /**
     * La clave: la que ya tiene el guardián (mismo usuario, se puede leer directo) o, si todavía no
     * hay, la de la app. Así no hay «clave vieja» aunque se borren los datos de un solo lado.
     */
    @Override
    String clave() {
        try (InputStream in = new java.io.FileInputStream(ARCHIVO_CLAVE)) {
            String delGuardian = new String(leerTodo(in), "UTF-8").trim();
            if (delGuardian.matches("[A-Za-z0-9]{16,64}")) {
                if (!delGuardian.equals(ajustes(app).getString("clave", null)))
                    ajustes(app).edit().putString("clave", delGuardian).apply();
                return delGuardian;
            }
        } catch (IOException ignorado) {
            // todavía no se encendió nunca: se usa (y se crea) la de la app
        }
        return super.clave();
    }

    // ---------- correr cosas en TermuxService ----------

    /** Le pide a TermuxService que corra bash con estos argumentos, en segundo plano. */
    private boolean correr(String nombre, String... argumentos) {
        try {
            Intent i = new Intent(app, TermuxService.class);
            i.setAction(TERMUX_SERVICE.ACTION_SERVICE_EXECUTE);
            i.setData(new Uri.Builder().scheme(TERMUX_SERVICE.URI_SCHEME_SERVICE_EXECUTE).path(BASH).build());
            i.putExtra(TERMUX_SERVICE.EXTRA_ARGUMENTS, argumentos);
            i.putExtra(TERMUX_SERVICE.EXTRA_WORKDIR, CASA);
            i.putExtra(TERMUX_SERVICE.EXTRA_RUNNER, Runner.APP_SHELL.getName());
            i.putExtra(TERMUX_SERVICE.EXTRA_SHELL_NAME, nombre);
            i.putExtra(TERMUX_SERVICE.EXTRA_COMMAND_LABEL, "la boticaria: " + nombre);
            iniciarServicio(i);
            return true;
        } catch (Exception e) {
            return false;
        }
    }

    private void iniciarServicio(Intent i) {
        // TermuxService se pone en primer plano solo (notificación fija) apenas arranca
        if (Build.VERSION.SDK_INT >= 26) app.startForegroundService(i);
        else app.startService(i);
    }

    /** Que el teléfono no duerma el procesador con la pantalla apagada (lo suelta el guardián al apagar). */
    private void pedirWakeLock() {
        try {
            iniciarServicio(new Intent(app, TermuxService.class).setAction(TERMUX_SERVICE.ACTION_WAKE_LOCK));
        } catch (Exception ignorado) {
        }
    }

    /**
     * Enciende el guardián. La salida va a ~/la-boticaria/bot.log (se rota a los 5 MB) y no a la
     * memoria de TermuxService, porque el bot puede andar días.
     */
    private boolean iniciar(String... extra) {
        if (!new File(CARPETA, "iniciar.sh").isFile()) return false;
        StringBuilder args = new StringBuilder();
        for (String e : extra) args.append(' ').append(e);
        String comando = "cd ~/la-boticaria || exit 1;"
                + " if [ -f bot.log ] && [ \"$(wc -c < bot.log)\" -gt 5000000 ]; then mv -f bot.log bot.log.1; fi;"
                + " exec bash iniciar.sh \"$0\"" + args + " >> bot.log 2>&1";
        return correr("la-boticaria", "-c", comando, clave());
    }

    @Override
    boolean encender() {
        pedirWakeLock();
        return iniciar();
    }

    @Override
    boolean encenderPanel() {
        return iniciar("--solo-panel");
    }

    /** Apaga por el guardián (POST /apagar); si no contesta, mata el proceso. */
    @Override
    JSONObject apagar() throws Exception {
        try {
            return super.apagar();
        } catch (Exception e) {
            correr("la-boticaria-apagar", "-c", "pkill -f capa/guardian.mjs; termux-wake-unlock 2>/dev/null; true");
            return new JSONObject().put("apagado", true);
        }
    }

    // ---------- instalar y actualizar ----------

    /** Sin Activity no se pueden instalar los programas básicos; con eso listo, es lo mismo que actualizar. */
    @Override
    boolean instalar() {
        return actualizar();
    }

    /**
     * Desarma el bot que viene en el APK en ~/la-boticaria (pisando solo el código: la sesión de
     * WhatsApp, la configuración y las monedas están en ~/.laboticaria y en economia.json) y corre
     * instalar.sh en segundo plano. Un hilo mira el avance para la barrita y, cuando termina bien,
     * enciende el bot nuevo. Si falla, deja en {@link #problemaActualizando} lo último del registro.
     */
    @Override
    boolean actualizar() {
        if (instalando) return true;
        if (!hayBootstrap()) return false;
        File carpeta = new File(CARPETA);
        if (!carpeta.isDirectory() && !carpeta.mkdirs()) return false;
        File paquete = new File(carpeta, ".nuevo.tgz");
        try (InputStream in = app.getAssets().open("bot.tgz"); OutputStream out = new FileOutputStream(paquete)) {
            byte[] buf = new byte[65536];
            int n;
            while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
        } catch (IOException e) {
            return false;
        }
        new File(AVANCE).delete();
        new File(RESULTADO).delete();
        avance = 10;
        problemaActualizando = null;
        String comando = "cd ~/la-boticaria || exit 1; {"
                + " echo \"Instalando: $(date)\";"
                + " tar xzf .nuevo.tgz && rm -f .nuevo.tgz"
                + " && BOTICARIA_AVANCE_ARCHIVO=\"$PWD/.avance\" bash instalar.sh;"
                + " } > actualizacion.log 2>&1 </dev/null; echo $? > .resultado";
        if (!correr("la-boticaria-instalar", "-c", comando)) return false;
        instalando = true;
        new Thread(this::seguirInstalacion, "boticaria-instalar").start();
        return true;
    }

    private void seguirInstalacion() {
        long hasta = System.currentTimeMillis() + INSTALAR_MAXIMO_MS;
        try {
            while (System.currentTimeMillis() < hasta) {
                Thread.sleep(700);
                String va = leer(AVANCE);
                if (!va.isEmpty()) {
                    try {
                        avance = Math.max(avance, Math.min(99, Integer.parseInt(va)));
                    } catch (NumberFormatException ignorado) {
                    }
                }
                String fin = leer(RESULTADO);
                if (fin.isEmpty()) continue;
                if ("0".equals(fin)) {
                    avance = 95;
                    pedirWakeLock();
                    if (!iniciar()) problemaActualizando = t("Se instaló, pero no pude encenderlo.");
                } else {
                    String ultimo = ultimasLineas(REGISTRO, 20);
                    problemaActualizando = ultimo.isEmpty() ? t("La instalación se cortó.") : ultimo;
                }
                return;
            }
            problemaActualizando = t("La instalación tardó demasiado.") + "\n" + ultimasLineas(REGISTRO, 10);
        } catch (InterruptedException ignorado) {
        } finally {
            instalando = false;
        }
    }

    private static String leer(String ruta) {
        try (InputStream in = new java.io.FileInputStream(ruta)) {
            return new String(leerTodo(in), "UTF-8").trim();
        } catch (IOException e) {
            return "";
        }
    }

    private static String ultimasLineas(String ruta, int cuantas) {
        String todo = leer(ruta);
        if (todo.isEmpty()) return "";
        String[] lineas = todo.split("\n");
        StringBuilder s = new StringBuilder();
        for (int i = Math.max(0, lineas.length - cuantas); i < lineas.length; i++) s.append(lineas[i]).append('\n');
        return s.toString().trim();
    }

    @Override
    String comandoInstalar() {
        return null; // ya no se pega nada en ninguna terminal
    }

    @Override
    void mostrarInstalacion(Activity pantalla) {
        // la instalación se ve en la barrita de la pantalla principal
    }
}
