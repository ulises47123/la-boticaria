package ar.laboticaria.app;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/**
 * Al prender el teléfono (o al actualizar la app): vuelve a programar el Vigilante y, si el bot
 * estaba encendido, lo enciende sin tener que abrir la app.
 *
 * En Huawei, Xiaomi y otras marcas esto solo llega si la boticaria tiene permitido el «inicio
 * automático» (además de Termux).
 */
public class Arranque extends BroadcastReceiver {
    @Override
    public void onReceive(Context c, Intent intent) {
        String accion = intent == null ? null : intent.getAction();
        if (!Intent.ACTION_BOOT_COMPLETED.equals(accion) && !Intent.ACTION_MY_PACKAGE_REPLACED.equals(accion)) return;
        final Context app = c.getApplicationContext();
        if (!Vigilante.quiereEncendido(app)) return;
        Vigilante.programar(app);
        if (!Intent.ACTION_BOOT_COMPLETED.equals(accion)) return;
        final PendingResult pendiente = goAsync();
        new Thread(() -> {
            try {
                Vigilante.revisar(app);
            } catch (Throwable ignorado) {
            } finally {
                pendiente.finish();
            }
        }).start();
    }
}
