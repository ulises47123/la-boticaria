package ar.laboticaria.app;

import android.app.job.JobInfo;
import android.app.job.JobParameters;
import android.app.job.JobScheduler;
import android.app.job.JobService;
import android.content.ComponentName;
import android.content.Context;

/**
 * Vuelve a encender el bot si el teléfono cerró Termux (pasa mucho en Huawei, Xiaomi y otras marcas
 * que cortan las apps de fondo). Android lo despierta cada 15 minutos (lo mínimo que permite) y
 * también al prender el teléfono (ver Arranque).
 *
 * Solo enciende si el usuario lo dejó encendido: si lo apagó desde la app, no lo toca.
 */
public class Vigilante extends JobService {
    private static final int ID = 8766;
    private static final long CADA_MS = 15 * 60 * 1000L;
    private static final String QUIERE = "quiereEncendido";

    /** Que Android lo despierte cada 15 minutos (sobrevive reinicios). */
    static void programar(Context c) {
        try {
            JobScheduler js = (JobScheduler) c.getSystemService(Context.JOB_SCHEDULER_SERVICE);
            if (js == null) return;
            for (JobInfo j : js.getAllPendingJobs()) {
                if (j.getId() == ID) return; // ya está programado
            }
            js.schedule(new JobInfo.Builder(ID, new ComponentName(c, Vigilante.class))
                    .setPeriodic(CADA_MS)
                    .setPersisted(true)
                    .build());
        } catch (Exception ignorado) {
            // sin el vigilante la app anda igual; solo no reenciende sola
        }
    }

    static boolean quiereEncendido(Context c) {
        return Motor.ajustes(c).getBoolean(QUIERE, false);
    }

    static boolean yaSeSabe(Context c) {
        return Motor.ajustes(c).contains(QUIERE);
    }

    /** Lo que eligió el usuario: true al encender, false al apagar desde la app. */
    static void anotar(Context c, boolean encendido) {
        Motor.ajustes(c).edit().putBoolean(QUIERE, encendido).apply();
        if (encendido) programar(c);
    }

    /** Si el bot tendría que estar andando y el guardián no contesta, lo enciende. No usar en la pantalla. */
    static void revisar(Context c) {
        if (!quiereEncendido(c)) return;
        // (si justo se está actualizando y lo enciende antes que el instalador, la app ve la versión
        // vieja andando y actualiza de nuevo: se arregla sola)
        Motor motor = Motor.elegir(c);
        if (motor.queFalta() != null || motor.permiso() != null) return;
        if (motor.estado() != null) return; // está andando (o atendiendo al panel)
        motor.encender();
    }

    @Override
    public boolean onStartJob(final JobParameters parametros) {
        new Thread(() -> {
            try {
                revisar(getApplicationContext());
            } catch (Throwable ignorado) {
            }
            jobFinished(parametros, false);
        }).start();
        return true;
    }

    @Override
    public boolean onStopJob(JobParameters parametros) {
        return false; // la próxima vuelta llega sola en 15 minutos
    }
}
