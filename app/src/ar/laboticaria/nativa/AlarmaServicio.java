package ar.laboticaria.nativa;

import android.annotation.SuppressLint;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.graphics.drawable.Icon;
import android.media.AudioAttributes;
import android.media.AudioManager;
import android.media.MediaPlayer;
import android.media.RingtoneManager;
import android.net.Uri;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.os.Vibrator;

/**
 * Hace sonar la alarma como un despertador: el sonido de alarma del teléfono en bucle, con el volumen de
 * alarma al máximo, y vibración, hasta que se toca «Apagar» o pasan 10 minutos.
 */
public class AlarmaServicio extends Service {
    static final String ACCION_APAGAR = "ar.laboticaria.nativa.APAGAR_ALARMA";

    private static final int NOTIFICACION_ID = 2;
    private static final String CANAL = "alarma";
    private static final long MAXIMO_MS = 10 * 60 * 1000L;

    /** Lo que está sonando (null = nada). Lo leen las pantallas de la app. */
    static volatile String sonando;
    /** La pantalla de la alarma se anota acá para cerrarse cuando deja de sonar. */
    static volatile Runnable alCallar;

    private final Handler reloj = new Handler(Looper.getMainLooper());
    private MediaPlayer reproductor;
    private Vibrator vibrador;
    private PowerManager.WakeLock wake;
    private int volumenAnterior = -1;

    static void apagar(Context c) {
        c.stopService(new Intent(c, AlarmaServicio.class));
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int inicio) {
        if (intent != null && ACCION_APAGAR.equals(intent.getAction())) {
            stopSelf();
            return START_NOT_STICKY;
        }
        String texto = intent == null ? null : intent.getStringExtra(Alarmas.EXTRA_TEXTO);
        if (texto == null || texto.isEmpty()) texto = "Alarma";
        // Dos alarmas a la vez: un solo sonido y los dos nombres.
        boolean yaSonaba = sonando != null;
        sonando = yaSonaba ? sonando + " · " + texto : texto;
        ponerEnPrimerPlano(sonando);
        if (!yaSonaba) sonar();
        reloj.removeCallbacksAndMessages(null);
        reloj.postDelayed(this::stopSelf, MAXIMO_MS);
        return START_NOT_STICKY;
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public void onDestroy() {
        reloj.removeCallbacksAndMessages(null);
        sonando = null;
        if (reproductor != null) {
            reproductor.release();
            reproductor = null;
        }
        if (vibrador != null) vibrador.cancel();
        if (volumenAnterior >= 0) ponerVolumen(volumenAnterior);
        if (wake != null && wake.isHeld()) wake.release();
        Runnable r = alCallar;
        if (r != null) r.run();
        super.onDestroy();
    }

    @SuppressWarnings("deprecation")
    private void sonar() {
        PowerManager pm = (PowerManager) getSystemService(Context.POWER_SERVICE);
        wake = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "ar.laboticaria.nativa:alarma");
        wake.acquire(MAXIMO_MS + 5000);

        AudioManager audio = (AudioManager) getSystemService(Context.AUDIO_SERVICE);
        volumenAnterior = audio.getStreamVolume(AudioManager.STREAM_ALARM);
        ponerVolumen(audio.getStreamMaxVolume(AudioManager.STREAM_ALARM));

        AudioAttributes deAlarma = new AudioAttributes.Builder()
                .setUsage(AudioAttributes.USAGE_ALARM)
                .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION)
                .build();
        // El de alarma; si el teléfono no tiene uno, el de llamada o el de avisos.
        int[] tipos = {RingtoneManager.TYPE_ALARM, RingtoneManager.TYPE_RINGTONE, RingtoneManager.TYPE_NOTIFICATION};
        for (int tipo : tipos) {
            Uri sonido = RingtoneManager.getDefaultUri(tipo);
            if (sonido == null) continue;
            MediaPlayer m = new MediaPlayer();
            try {
                m.setAudioAttributes(deAlarma);
                m.setDataSource(this, sonido);
                m.setLooping(true);
                m.prepare();
                m.start();
                reproductor = m;
                break;
            } catch (Exception e) {
                m.release();
                Registro.linea(this, "No pude usar el sonido " + sonido + ": " + e);
            }
        }

        vibrador = (Vibrator) getSystemService(Context.VIBRATOR_SERVICE);
        if (vibrador != null) vibrador.vibrate(new long[]{0, 800, 600}, 0, deAlarma);
    }

    private void ponerVolumen(int volumen) {
        try {
            AudioManager audio = (AudioManager) getSystemService(Context.AUDIO_SERVICE);
            audio.setStreamVolume(AudioManager.STREAM_ALARM, volumen, 0);
        } catch (SecurityException ignorado) {
            // con «No molestar» puede no dejar: suena con el volumen que tenga
        }
    }

    @SuppressWarnings("deprecation")
    @SuppressLint("NewApi")
    private void ponerEnPrimerPlano(String texto) {
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationChannel canal = new NotificationChannel(CANAL, "Alarma", NotificationManager.IMPORTANCE_HIGH);
            canal.setDescription("La alarma que suena a la hora pedida.");
            canal.setSound(null, null); // el sonido lo pone el servicio
            ((NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE)).createNotificationChannel(canal);
        }
        PendingIntent pantalla = PendingIntent.getActivity(this, 2,
                new Intent(this, AlarmaActivity.class).setFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        PendingIntent apagar = PendingIntent.getService(this, 3,
                new Intent(this, AlarmaServicio.class).setAction(ACCION_APAGAR),
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);

        Notification.Builder b = Build.VERSION.SDK_INT >= 26
                ? new Notification.Builder(this, CANAL)
                : new Notification.Builder(this).setPriority(Notification.PRIORITY_MAX);
        b.setSmallIcon(R.drawable.ic_notificacion)
                .setContentTitle("⏰ " + texto)
                .setContentText("Tocá «Apagar» para callarla.")
                .setContentIntent(pantalla)
                .setFullScreenIntent(pantalla, true)
                .setCategory(Notification.CATEGORY_ALARM)
                .setVisibility(Notification.VISIBILITY_PUBLIC)
                .setOngoing(true)
                .addAction(new Notification.Action.Builder(
                        Icon.createWithResource(this, android.R.drawable.ic_menu_close_clear_cancel),
                        "Apagar", apagar).build());
        if (Build.VERSION.SDK_INT >= 29) {
            startForeground(NOTIFICACION_ID, b.build(), ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK);
        } else {
            startForeground(NOTIFICACION_ID, b.build());
        }
    }
}
