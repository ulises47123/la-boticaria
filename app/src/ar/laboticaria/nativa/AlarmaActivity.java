package ar.laboticaria.nativa;

import android.app.Activity;
import android.os.Build;
import android.os.Bundle;
import android.view.Gravity;
import android.view.WindowManager;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;

/** Pantalla completa mientras suena una alarma, también con el teléfono bloqueado: un botón grande para apagarla. */
public class AlarmaActivity extends Activity {
    private final Runnable cerrar = this::finish;
    private TextView nombre;

    @Override
    @SuppressWarnings("deprecation")
    protected void onCreate(Bundle guardado) {
        super.onCreate(guardado);
        if (Build.VERSION.SDK_INT >= 27) {
            setShowWhenLocked(true);
            setTurnScreenOn(true);
        } else {
            getWindow().addFlags(WindowManager.LayoutParams.FLAG_SHOW_WHEN_LOCKED
                    | WindowManager.LayoutParams.FLAG_TURN_SCREEN_ON);
        }
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);

        LinearLayout vista = new LinearLayout(this);
        vista.setOrientation(LinearLayout.VERTICAL);
        vista.setGravity(Gravity.CENTER);
        vista.setBackgroundColor(getColor(R.color.fondo));
        int margen = (int) (32 * getResources().getDisplayMetrics().density);
        vista.setPadding(margen, margen, margen, margen);

        TextView icono = new TextView(this);
        icono.setText("⏰");
        icono.setTextSize(72);
        icono.setGravity(Gravity.CENTER);
        vista.addView(icono);

        nombre = new TextView(this);
        nombre.setTextColor(getColor(R.color.texto));
        nombre.setTextSize(28);
        nombre.setGravity(Gravity.CENTER);
        nombre.setPadding(0, margen / 2, 0, margen);
        vista.addView(nombre);

        Button apagar = new Button(this);
        apagar.setText("APAGAR");
        apagar.setTextSize(28);
        apagar.setTextColor(getColor(R.color.acento_texto));
        apagar.setBackgroundColor(getColor(R.color.acento));
        apagar.setOnClickListener(v -> {
            AlarmaServicio.apagar(this);
            finish();
        });
        vista.addView(apagar, new LinearLayout.LayoutParams(LinearLayout.LayoutParams.MATCH_PARENT, margen * 4));
        setContentView(vista);
    }

    @Override
    protected void onResume() {
        super.onResume();
        AlarmaServicio.alCallar = cerrar;
        String texto = AlarmaServicio.sonando;
        if (texto == null) finish();
        else nombre.setText(texto);
    }

    @Override
    protected void onDestroy() {
        if (AlarmaServicio.alCallar == cerrar) AlarmaServicio.alCallar = null;
        super.onDestroy();
    }
}
