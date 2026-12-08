package ar.laboticaria.nativa;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.PowerManager;
import android.provider.Settings;
import android.widget.Toast;

/**
 * Pide que la app quede sin ahorro de batería: si no, Android puede cortar el motor con la pantalla
 * apagada. Usa el cartel estándar (REQUEST_IGNORE_BATTERY_OPTIMIZATIONS) y, si no existe, la lista.
 */
final class Bateria {
    private Bateria() {
    }

    static boolean sinAhorro(Context c) {
        if (Build.VERSION.SDK_INT < 23) return true;
        PowerManager pm = (PowerManager) c.getSystemService(Context.POWER_SERVICE);
        return pm.isIgnoringBatteryOptimizations(c.getPackageName());
    }

    static void pedirSinAhorro(Activity a) {
        if (sinAhorro(a)) {
            Toast.makeText(a, "La boticaria ya está sin ahorro de batería.", Toast.LENGTH_SHORT).show();
            return;
        }
        try {
            a.startActivity(new Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS,
                    Uri.parse("package:" + a.getPackageName())));
            return;
        } catch (ActivityNotFoundException ignorado) {
            // este celular no tiene el cartel: se abre la lista general
        }
        try {
            a.startActivity(new Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS));
        } catch (ActivityNotFoundException e) {
            Toast.makeText(a, "No encontré la pantalla de batería de este celular.", Toast.LENGTH_LONG).show();
        }
    }
}
