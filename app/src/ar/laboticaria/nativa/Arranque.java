package ar.laboticaria.nativa;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/**
 * Al prender el teléfono o al actualizar la app: si el usuario dejó el motor encendido, lo vuelve
 * a encender y programa el Vigilante. Las alarmas se reprograman aunque el motor quede apagado.
 */
public class Arranque extends BroadcastReceiver {
    @Override
    public void onReceive(Context c, Intent intent) {
        String accion = intent == null ? null : intent.getAction();
        if (!Intent.ACTION_BOOT_COMPLETED.equals(accion) && !Intent.ACTION_MY_PACKAGE_REPLACED.equals(accion)) return;
        // Android borra las alarmas al apagar el teléfono o actualizar la app: se vuelven a programar siempre.
        Alarmas.sincronizar(c);
        if (!Ajustes.quiereEncendido(c)) return;
        Vigilante.programar(c);
        MotorService.arrancar(c);
    }
}
