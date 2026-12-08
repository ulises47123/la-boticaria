package ar.laboticaria.nativa;

import android.app.job.JobInfo;
import android.app.job.JobParameters;
import android.app.job.JobScheduler;
import android.app.job.JobService;
import android.content.ComponentName;
import android.content.Context;

/**
 * Cada 15 minutos (el mínimo que permite Android) revisa si el motor debería estar encendido y no
 * lo está; si es así, lo vuelve a arrancar. Si el usuario lo apagó desde la app, no hace nada.
 */
public class Vigilante extends JobService {
    private static final int ID = 0x6269; // cualquier número fijo de esta app
    private static final long CADA_MS = 15 * 60 * 1000L;

    /** Programa la revisión periódica (sobrevive a los reinicios porque es persistente). */
    static void programar(Context c) {
        try {
            JobScheduler js = (JobScheduler) c.getSystemService(Context.JOB_SCHEDULER_SERVICE);
            if (js == null) return;
            for (JobInfo j : js.getAllPendingJobs()) {
                if (j.getId() == ID) return;
            }
            js.schedule(new JobInfo.Builder(ID, new ComponentName(c, Vigilante.class))
                    .setPeriodic(CADA_MS)
                    .setPersisted(true) // necesita RECEIVE_BOOT_COMPLETED
                    .build());
        } catch (RuntimeException ignorado) {
            // sin el vigilante la app anda igual; solo no vuelve a encender sola
        }
    }

    @Override
    public boolean onStartJob(final JobParameters parametros) {
        new Thread(() -> {
            try {
                Context app = getApplicationContext();
                if (Ajustes.quiereEncendido(app) && !MotorService.corriendo) {
                    Registro.linea(app, "El vigilante ve el motor apagado y lo vuelve a encender.");
                    MotorService.arrancar(app);
                }
            } catch (RuntimeException ignorado) {
                // la próxima vuelta lo intenta de nuevo
            } finally {
                jobFinished(parametros, false);
            }
        }).start();
        return true;
    }

    @Override
    public boolean onStopJob(JobParameters parametros) {
        return false; // la próxima vuelta llega sola
    }
}
