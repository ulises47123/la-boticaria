package ar.laboticaria.nativa;

import android.annotation.SuppressLint;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ApplicationInfo;
import android.content.pm.ServiceInfo;
import android.graphics.drawable.Icon;
import android.net.wifi.WifiManager;
import android.os.Build;
import android.os.FileObserver;
import android.os.IBinder;
import android.os.PowerManager;
import android.os.SystemClock;

import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.concurrent.TimeUnit;

/**
 * Lanza el motor (libnucleo.so, ejecutable empaquetado como biblioteca nativa) y lo mantiene vivo.
 *
 * Tipo de servicio en primer plano: "specialUse". El motor es un servidor local de larga duración
 * que no encaja en ninguno de los tipos estándar (no reproduce, no es navegación ni transferencia
 * de datos). "dataSync" tiene un límite de tiempo en Android 15 y describiría mal lo que hace.
 *
 * Qué hace:
 *  - ejecuta <nativeLibraryDir>/libnucleo.so con los argumentos del contrato; su salida se añade a
 *    <filesDir>/datos/nucleo.log (ver Registro);
 *  - si el proceso muere y el usuario no lo apagó, lo vuelve a lanzar esperando 2, 5, 15 y 60 s
 *    (la espera vuelve a 2 s tras 5 minutos seguidos andando);
 *  - mantiene un wake lock parcial y un wifi lock mientras vive, y una notificación fija.
 */
public class MotorService extends Service {
    static final int PUERTO = 8791;
    /** Versión de la app: la genera tools/compilar.sh desde app/VERSION (también se pasa al motor). */
    static final String VERSION_APP = Version.NOMBRE;
    static final String ACCION_APAGAR = "ar.laboticaria.nativa.APAGAR";

    /** true mientras el servicio existe en este proceso (lo usa el Vigilante). */
    static volatile boolean corriendo;

    private static final int NOTIFICACION_ID = 1;
    private static final String CANAL = "motor";
    private static final int[] ESPERAS_S = {2, 5, 15, 60};
    private static final long ESTABLE_MS = 5 * 60 * 1000L;

    private volatile boolean detenido;
    private volatile Process proceso;
    private Thread vigia;
    private PowerManager.WakeLock wake;
    private WifiManager.WifiLock wifi;
    private FileObserver alarmas; // hay que conservar la referencia para que siga mirando

    /** Arranca el servicio desde cualquier contexto. Si Android no lo deja, lo deja registrado. */
    static void arrancar(Context c) {
        Intent i = new Intent(c, MotorService.class);
        try {
            if (Build.VERSION.SDK_INT >= 26) c.startForegroundService(i);
            else c.startService(i);
        } catch (RuntimeException e) {
            Registro.linea(c, "No pude arrancar el servicio: " + e);
        }
    }

    @Override
    public void onCreate() {
        super.onCreate();
        corriendo = true;
        crearCanal();
        PowerManager pm = (PowerManager) getSystemService(Context.POWER_SERVICE);
        wake = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "ar.laboticaria.nativa:motor");
        wake.setReferenceCounted(false);
        wake.acquire();
        WifiManager wm = (WifiManager) getApplicationContext().getSystemService(Context.WIFI_SERVICE);
        wifi = wm.createWifiLock(WifiManager.WIFI_MODE_FULL_HIGH_PERF, "ar.laboticaria.nativa:motor");
        wifi.setReferenceCounted(false);
        wifi.acquire();
        vigilarAlarmas();
    }

    /** Cada vez que el motor cambia alarmas.json (.alarma desde WhatsApp) se vuelve a programar el reloj. */
    @SuppressWarnings("deprecation")
    private void vigilarAlarmas() {
        File datos = Alarmas.carpeta(this);
        datos.mkdirs();
        final Context app = getApplicationContext();
        alarmas = new FileObserver(datos.getAbsolutePath(), FileObserver.MOVED_TO) {
            @Override
            public void onEvent(int evento, String nombre) {
                if (Alarmas.ARCHIVO.equals(nombre)) Alarmas.sincronizar(app);
            }
        };
        alarmas.startWatching();
        Alarmas.sincronizar(app);
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int inicio) {
        if (intent != null && ACCION_APAGAR.equals(intent.getAction())) {
            Ajustes.quiereEncendido(this, false);
            stopSelf();
            return START_NOT_STICKY;
        }
        // Android exige llamar a startForeground poco después de startForegroundService: primero eso.
        ponerEnPrimerPlano();
        if (!Ajustes.quiereEncendido(this)) {
            stopSelf();
            return START_NOT_STICKY;
        }
        if (vigia == null || !vigia.isAlive()) {
            vigia = new Thread(this::vigilar, "motor-vigia");
            vigia.start();
        }
        return START_STICKY;
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public void onDestroy() {
        detenido = true;
        corriendo = false;
        if (alarmas != null) alarmas.stopWatching();
        Process p = proceso;
        if (p != null) {
            p.destroy();
            try {
                if (!p.waitFor(3, TimeUnit.SECONDS)) p.destroyForcibly();
            } catch (InterruptedException e) {
                p.destroyForcibly();
                Thread.currentThread().interrupt();
            }
        }
        if (vigia != null) vigia.interrupt();
        if (wake != null && wake.isHeld()) wake.release();
        if (wifi != null && wifi.isHeld()) wifi.release();
        Registro.linea(this, "Servicio apagado.");
        super.onDestroy();
    }

    // ---------- vigilancia del proceso ----------

    /** Lanza el motor y, cada vez que muere, lo vuelve a lanzar con la espera creciente. */
    private void vigilar() {
        int intento = 0;
        while (!detenido) {
            long t0 = SystemClock.elapsedRealtime();
            Process p = lanzar();
            if (p != null) {
                proceso = p;
                // si onDestroy llegó mientras se lanzaba, el motor no puede quedar andando
                if (detenido) {
                    p.destroy();
                    return;
                }
                try {
                    p.waitFor();
                } catch (InterruptedException e) {
                    return; // onDestroy
                }
                proceso = null;
                Registro.linea(this, "El motor terminó (código " + p.exitValue() + ").");
            }
            if (detenido || !Ajustes.quiereEncendido(this)) return;

            if (SystemClock.elapsedRealtime() - t0 >= ESTABLE_MS) intento = 0;
            int espera = ESPERAS_S[Math.min(intento, ESPERAS_S.length - 1)];
            intento++;
            Registro.linea(this, "Lo vuelvo a lanzar en " + espera + " s.");
            try {
                Thread.sleep(espera * 1000L);
            } catch (InterruptedException e) {
                return; // onDestroy
            }
        }
    }

    /** Arranca libnucleo.so con los argumentos del contrato. null si no se pudo. */
    private Process lanzar() {
        ApplicationInfo info = getApplicationInfo();
        File ejecutable = new File(info.nativeLibraryDir, "libnucleo.so");
        if (!ejecutable.isFile()) {
            Registro.linea(this, "No encuentro el motor en " + ejecutable.getAbsolutePath());
            return null;
        }
        File datos = new File(getFilesDir(), "datos");
        datos.mkdirs();
        File temp = new File(getCacheDir(), "nucleo");
        temp.mkdirs();
        File base = new File(getNoBackupFilesDir(), "motor");
        base.mkdirs();
        File cuentaX = CuentaX.carpeta(this); // cookies.txt de la cuenta de X (lo escribe la app)

        List<String> comando = new ArrayList<>(Arrays.asList(
                ejecutable.getAbsolutePath(),
                "-datos", datos.getAbsolutePath(),
                "-puerto", String.valueOf(PUERTO),
                "-temp", temp.getAbsolutePath(),
                "-android-nativas", info.nativeLibraryDir,
                "-android-base", base.getAbsolutePath(),
                "-cuenta-x", cuentaX.getAbsolutePath(),
                "-clave", Ajustes.token(this),
                "-version-app", VERSION_APP));
        try {
            Process p = new ProcessBuilder(comando)
                    .directory(getFilesDir())
                    .redirectErrorStream(true)
                    .start();
            Registro.linea(this, "Motor lanzado en 127.0.0.1:" + PUERTO + ".");
            final InputStream salida = p.getInputStream();
            Thread copia = new Thread(() -> copiarSalida(salida), "motor-salida");
            copia.setDaemon(true);
            copia.start();
            return p;
        } catch (IOException e) {
            Registro.linea(this, "No pude lanzar el motor: " + e);
            return null;
        }
    }

    /** Pasa lo que escribe el motor al registro hasta que el motor cierra su salida. */
    private void copiarSalida(InputStream in) {
        byte[] buf = new byte[8192];
        try {
            int n;
            while ((n = in.read(buf)) != -1) {
                Registro.escribir(this, buf, n);
            }
        } catch (IOException ignorado) {
            // el motor murió: el hilo de vigilancia se encarga de relanzarlo
        } finally {
            try {
                in.close();
            } catch (IOException ignorado) {
            }
        }
    }

    // ---------- notificación fija ----------

    private void crearCanal() {
        if (Build.VERSION.SDK_INT < 26) return;
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        NotificationChannel canal = new NotificationChannel(CANAL, "Motor de la boticaria", NotificationManager.IMPORTANCE_LOW);
        canal.setDescription("Muestra que la boticaria está encendida.");
        canal.setShowBadge(false);
        nm.createNotificationChannel(canal);
    }

    private void ponerEnPrimerPlano() {
        Notification n = notificacion();
        if (Build.VERSION.SDK_INT >= 34) {
            startForeground(NOTIFICACION_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE);
        } else {
            startForeground(NOTIFICACION_ID, n);
        }
    }

    @SuppressWarnings("deprecation")
    @SuppressLint("NewApi")
    private Notification notificacion() {
        PendingIntent abrir = PendingIntent.getActivity(this, 0,
                new Intent(this, PrincipalActivity.class).setFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP),
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        PendingIntent apagar = PendingIntent.getService(this, 1,
                new Intent(this, MotorService.class).setAction(ACCION_APAGAR),
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);

        Notification.Builder b = Build.VERSION.SDK_INT >= 26
                ? new Notification.Builder(this, CANAL)
                : new Notification.Builder(this).setPriority(Notification.PRIORITY_LOW);
        b.setSmallIcon(R.drawable.ic_notificacion)
                .setContentTitle("la boticaria está encendida")
                .setContentText("Atiende en segundo plano. Tocá para abrirla.")
                .setContentIntent(abrir)
                .setCategory(Notification.CATEGORY_SERVICE)
                .setOngoing(true)
                .setOnlyAlertOnce(true);
        if (Build.VERSION.SDK_INT >= 23) {
            b.addAction(new Notification.Action.Builder(
                    Icon.createWithResource(this, android.R.drawable.ic_menu_view), "Abrir", abrir).build());
            b.addAction(new Notification.Action.Builder(
                    Icon.createWithResource(this, android.R.drawable.ic_menu_close_clear_cancel), "Apagar", apagar).build());
        }
        return b.build();
    }
}
