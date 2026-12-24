package ar.laboticaria.nativa;

import android.app.AlarmManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.net.Uri;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileNotFoundException;
import java.io.IOException;
import java.io.InputStream;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Set;

/**
 * Pasa las alarmas de <filesDir>/datos/alarmas.json (lo escribe el motor con .alarma) al reloj de Android con
 * setAlarmClock: suenan a la hora exacta aunque el teléfono esté dormido o el motor apagado.
 */
final class Alarmas {
    static final String ARCHIVO = "alarmas.json";
    static final String EXTRA_ID = "id";
    static final String EXTRA_TEXTO = "texto";

    private static final String PREFS = "alarmas";
    private static final String PROGRAMADAS = "programadas";
    private static final String SONADAS = "sonadas";

    private Alarmas() {
    }

    static File carpeta(Context c) {
        return new File(c.getFilesDir(), "datos");
    }

    /** Deja el reloj de Android igual que el archivo. Se puede llamar las veces que haga falta. */
    static synchronized void sincronizar(Context c) {
        Map<String, Long> horas = new LinkedHashMap<>();
        Map<String, String> textos = new LinkedHashMap<>();
        try {
            JSONArray lista = new JSONObject(leer(new File(carpeta(c), ARCHIVO))).getJSONArray("alarmas");
            for (int i = 0; i < lista.length(); i++) {
                JSONObject a = lista.getJSONObject(i);
                horas.put(a.getString("id"), a.getLong("vence_ms"));
                textos.put(a.getString("id"), a.optString("texto", "Alarma"));
            }
        } catch (FileNotFoundException e) {
            // todavía no se puso ninguna
        } catch (IOException | JSONException e) {
            Registro.linea(c, "No pude leer las alarmas: " + e);
            return; // se deja lo que ya estaba programado
        }

        SharedPreferences p = prefs(c);
        Set<String> sonadas = new HashSet<>(p.getStringSet(SONADAS, new HashSet<String>()));
        PlanAlarmas plan = PlanAlarmas.armar(horas, p.getStringSet(PROGRAMADAS, new HashSet<String>()),
                sonadas, System.currentTimeMillis());
        AlarmManager am = (AlarmManager) c.getSystemService(Context.ALARM_SERVICE);
        for (String id : plan.cancelar) {
            am.cancel(disparo(c, id, ""));
        }
        PendingIntent abrir = PendingIntent.getActivity(c, 0, new Intent(c, PrincipalActivity.class),
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        for (Map.Entry<String, Long> a : plan.programar.entrySet()) {
            try {
                am.setAlarmClock(new AlarmManager.AlarmClockInfo(a.getValue(), abrir),
                        disparo(c, a.getKey(), textos.get(a.getKey())));
            } catch (SecurityException e) {
                Registro.linea(c, "Android no deja programar alarmas exactas: " + e);
            }
        }
        sonadas.retainAll(horas.keySet());
        p.edit()
                .putStringSet(PROGRAMADAS, new HashSet<>(plan.programar.keySet()))
                .putStringSet(SONADAS, sonadas)
                .commit();
    }

    /** La alarma ya sonó: no se vuelve a programar aunque siga en el archivo. */
    static synchronized void marcarSonada(Context c, String id) {
        SharedPreferences p = prefs(c);
        Set<String> sonadas = new HashSet<>(p.getStringSet(SONADAS, new HashSet<String>()));
        sonadas.add(id);
        p.edit().putStringSet(SONADAS, sonadas).commit();
    }

    private static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    /** El id va en la dirección para que cada alarma tenga su propio PendingIntent. */
    private static PendingIntent disparo(Context c, String id, String texto) {
        Intent i = new Intent(c, AlarmaReceptor.class)
                .setData(Uri.parse("boticaria-alarma:" + id))
                .putExtra(EXTRA_ID, id)
                .putExtra(EXTRA_TEXTO, texto);
        return PendingIntent.getBroadcast(c, 0, i,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    private static String leer(File f) throws IOException {
        try (InputStream in = new FileInputStream(f)) {
            ByteArrayOutputStream salida = new ByteArrayOutputStream();
            byte[] buf = new byte[4096];
            int n;
            while ((n = in.read(buf)) != -1) salida.write(buf, 0, n);
            return salida.toString("UTF-8");
        }
    }
}
