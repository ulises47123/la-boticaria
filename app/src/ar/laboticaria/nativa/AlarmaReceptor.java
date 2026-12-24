package ar.laboticaria.nativa;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.os.Build;

/** Lo llama el reloj de Android a la hora de una alarma: arranca el servicio que la hace sonar. */
public class AlarmaReceptor extends BroadcastReceiver {
    @Override
    public void onReceive(Context c, Intent intent) {
        String id = intent.getStringExtra(Alarmas.EXTRA_ID);
        if (id == null) return;
        Alarmas.marcarSonada(c, id);
        Intent i = new Intent(c, AlarmaServicio.class)
                .putExtra(Alarmas.EXTRA_TEXTO, intent.getStringExtra(Alarmas.EXTRA_TEXTO));
        try {
            if (Build.VERSION.SDK_INT >= 26) c.startForegroundService(i);
            else c.startService(i);
        } catch (RuntimeException e) {
            Registro.linea(c, "No pude hacer sonar la alarma: " + e);
        }
    }
}
