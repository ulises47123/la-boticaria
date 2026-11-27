package ar.laboticaria.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Context;
import android.content.res.ColorStateList;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.RadialGradient;
import android.graphics.Shader;
import android.graphics.SweepGradient;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.SeekBar;
import android.widget.TextView;
import android.widget.Toast;

import static ar.laboticaria.app.Idioma.t;

/**
 * La ventana de temas: 3 colores (fondo, detalles, letras), cada uno con una rueda de color y
 * barritas de brillo, tono y saturación; 4 combinaciones hechas (y muchas más con «Máx», agrupadas
 * en oscuras, claras y neón/retro) y 4 cuadritos para guardar las propias.
 */
final class SelectorColores {
    private final Activity a;
    private final Runnable alAplicar, elegirLogo, logoOriginal;
    private final float densidad;

    /** Los colores que se están editando, en HSV: [parte][tono, saturación, brillo]. */
    private final float[][] hsv = new float[4][3];
    private final String[] acabados = {"normal", "normal", "normal"};
    private final TextView[] chipsAcabado = new TextView[Acabado.CODIGOS.length];
    private int parte = 0; // 0 fondo, 1 detalles, 2 letras, 3 color secundario del diseño del fondo

    // diseño del fondo
    private String diseno = "ninguno";
    private int angulo = 90;
    private long semilla = 1;
    private final TextView[] chipsDiseno = new TextView[Diseno.CODIGOS.length];
    private LinearLayout seccionAcabado, filaSemilla;
    private Direccion direccion;
    private android.widget.EditText campoSemilla;
    private boolean escribiendoSemilla;

    private Rueda rueda;
    private SeekBar barraBrillo, barraTono, barraSaturacion, barraBorde;
    private final TextView[] pestanas = new TextView[4];
    private LinearLayout muestra, muestraTarjeta;
    private TextView muestraTitulo, muestraTexto, muestraBoton, avisoContraste;
    private final View[] cuadritosPropios = new View[Tema.CUADRITOS_PROPIOS];
    private boolean moviendo; // las barritas se están acomodando desde el código

    // combinaciones hechas: las de siempre y las de «Máx» (se arman la primera vez que se abre)
    private final java.util.ArrayList<Muestra> muestrasHechas = new java.util.ArrayList<>();
    private ScrollView desliza;
    private TextView botonMas;
    private LinearLayout seccionMas;
    private boolean masAbierto;

    SelectorColores(Activity a, Runnable alAplicar, Runnable elegirLogo, Runnable logoOriginal) {
        this.a = a;
        this.alAplicar = alAplicar;
        this.elegirLogo = elegirLogo;
        this.logoOriginal = logoOriginal;
        this.densidad = a.getResources().getDisplayMetrics().density;
    }

    void mostrar() {
        Tema.Colores actual = Tema.elegido(a);
        cargar(actual != null ? actual : Tema.PREDETERMINADOS[0]);
        muestrasHechas.clear();
        masAbierto = false;

        LinearLayout caja = new LinearLayout(a);
        caja.setOrientation(LinearLayout.VERTICAL);
        caja.setPadding(dp(20), dp(8), dp(20), dp(8));

        caja.addView(texto(t("Elegí el color de cada parte: tocá Fondo, Detalles o Letras y movelo con la rueda o las barritas."), 14, false));

        // Las 3 partes
        LinearLayout filaPartes = new LinearLayout(a);
        filaPartes.setOrientation(LinearLayout.HORIZONTAL);
        String[] nombres = {t("Fondo"), t("Detalles"), t("Letras"), t("Diseño")};
        for (int i = 0; i < 4; i++) {
            final int cual = i;
            TextView p = new TextView(a);
            p.setText(nombres[i]);
            p.setGravity(Gravity.CENTER);
            p.setTextSize(13);
            p.setSingleLine(true);
            p.setPadding(dp(4), dp(10), dp(4), dp(10));
            p.setOnClickListener(v -> elegirParte(cual));
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
            lp.setMargins(dp(3), dp(10), dp(3), 0);
            filaPartes.addView(p, lp);
            pestanas[i] = p;
        }
        caja.addView(filaPartes);

        // Rueda
        rueda = new Rueda(a);
        LinearLayout.LayoutParams lpRueda = new LinearLayout.LayoutParams(dp(220), dp(220));
        lpRueda.gravity = Gravity.CENTER_HORIZONTAL;
        lpRueda.topMargin = dp(12);
        caja.addView(rueda, lpRueda);

        // Barritas
        barraBrillo = barra(caja, t("Brillo"), 100);
        barraTono = barra(caja, t("Tono"), 360);
        barraSaturacion = barra(caja, t("Saturación"), 100);

        // Acabado de la parte elegida: uno solo (o ninguno = normal)
        seccionAcabado = new LinearLayout(a);
        seccionAcabado.setOrientation(LinearLayout.VERTICAL);
        caja.addView(seccionAcabado);
        TextView etiquetaAcabado = texto(t("Acabado"), 13, true);
        etiquetaAcabado.setPadding(0, dp(10), 0, 0);
        seccionAcabado.addView(etiquetaAcabado);
        LinearLayout filaAcabados = null;
        for (int i = 0; i < Acabado.CODIGOS.length; i++) {
            if (i % 3 == 0) {
                filaAcabados = new LinearLayout(a);
                seccionAcabado.addView(filaAcabados);
            }
            final String codigo = Acabado.CODIGOS[i];
            TextView chip = new TextView(a);
            chip.setText(t(Acabado.NOMBRES[i]));
            chip.setGravity(Gravity.CENTER);
            chip.setTextSize(13);
            chip.setPadding(dp(4), dp(8), dp(4), dp(8));
            chip.setOnClickListener(v -> {
                acabados[parte] = codigo;
                refrescar();
            });
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
            lp.setMargins(dp(3), dp(6), dp(3), 0);
            filaAcabados.addView(chip, lp);
            chipsAcabado[i] = chip;
        }

        // Diseño del fondo (usa el color «Diseño» como secundario)
        caja.addView(subtitulo(t("Diseño del fondo")));
        caja.addView(texto(t("El color del diseño se elige en la pestaña «Diseño», arriba."), 13, false));
        LinearLayout filaDisenos = null;
        for (int i = 0; i < Diseno.CODIGOS.length; i++) {
            if (i % 3 == 0) {
                filaDisenos = new LinearLayout(a);
                caja.addView(filaDisenos);
            }
            final String codigo = Diseno.CODIGOS[i];
            TextView chip = new TextView(a);
            chip.setText(t(Diseno.NOMBRES[i]));
            chip.setGravity(Gravity.CENTER);
            chip.setTextSize(13);
            chip.setPadding(dp(4), dp(8), dp(4), dp(8));
            chip.setOnClickListener(v -> {
                diseno = codigo;
                refrescar();
            });
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
            lp.setMargins(dp(3), dp(6), dp(3), 0);
            filaDisenos.addView(chip, lp);
            chipsDiseno[i] = chip;
        }
        // rayas: rueda para elegir de dónde vienen
        direccion = new Direccion(a);
        LinearLayout.LayoutParams lpDireccion = new LinearLayout.LayoutParams(dp(130), dp(130));
        lpDireccion.gravity = Gravity.CENTER_HORIZONTAL;
        lpDireccion.topMargin = dp(10);
        caja.addView(direccion, lpDireccion);
        // gato y calicó: la semilla
        filaSemilla = new LinearLayout(a);
        filaSemilla.setGravity(Gravity.CENTER_VERTICAL);
        filaSemilla.setPadding(0, dp(8), 0, 0);
        TextView etiquetaSemilla = texto(t("Semilla"), 14, true);
        etiquetaSemilla.setPadding(0, 0, dp(8), 0);
        filaSemilla.addView(etiquetaSemilla);
        campoSemilla = new android.widget.EditText(a);
        campoSemilla.setInputType(android.text.InputType.TYPE_CLASS_NUMBER);
        campoSemilla.setSingleLine(true);
        campoSemilla.setFilters(new android.text.InputFilter[]{new android.text.InputFilter.LengthFilter(12)});
        campoSemilla.addTextChangedListener(new android.text.TextWatcher() {
            @Override
            public void beforeTextChanged(CharSequence s, int i, int c, int d) {
            }

            @Override
            public void onTextChanged(CharSequence s, int i, int c, int d) {
            }

            @Override
            public void afterTextChanged(android.text.Editable s) {
                if (escribiendoSemilla) return;
                try {
                    semilla = s.length() == 0 ? 0 : Long.parseLong(s.toString());
                } catch (NumberFormatException e) {
                    return;
                }
                escribiendoSemilla = true;
                refrescar();
                escribiendoSemilla = false;
            }
        });
        filaSemilla.addView(campoSemilla, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));
        filaSemilla.addView(botonChico("🎲", () -> {
            semilla = 1 + (long) (Math.random() * 999999999L);
            refrescar();
        }));
        caja.addView(filaSemilla);

        // Muestra de cómo queda
        muestra = new LinearLayout(a);
        muestra.setOrientation(LinearLayout.VERTICAL);
        muestra.setPadding(dp(12), dp(12), dp(12), dp(12));
        LinearLayout.LayoutParams lpMuestra = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpMuestra.topMargin = dp(14);
        caja.addView(muestra, lpMuestra);
        muestraTarjeta = new LinearLayout(a);
        muestraTarjeta.setOrientation(LinearLayout.VERTICAL);
        muestraTarjeta.setPadding(dp(12), dp(10), dp(12), dp(12));
        muestra.addView(muestraTarjeta);
        muestraTitulo = texto(t("Así se ve"), 16, true);
        muestraTarjeta.addView(muestraTitulo);
        muestraTexto = texto("la boticaria", 13, false);
        muestraTarjeta.addView(muestraTexto);
        muestraBoton = new TextView(a);
        muestraBoton.setText(t("Botón"));
        muestraBoton.setGravity(Gravity.CENTER);
        muestraBoton.setTextSize(15);
        muestraBoton.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        muestraBoton.setPadding(0, dp(10), 0, dp(10));
        LinearLayout.LayoutParams lpBoton = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpBoton.topMargin = dp(8);
        muestraTarjeta.addView(muestraBoton, lpBoton);
        avisoContraste = texto(t("Las letras casi no se ven sobre el fondo."), 13, true);
        avisoContraste.setTextColor(0xFFB3261E);
        caja.addView(avisoContraste);

        // Las combinaciones hechas: 4 a la vista y «Máx» despliega muchas más
        caja.addView(subtitulo(t("Combinaciones hechas")));
        LinearLayout filaHechas = new LinearLayout(a);
        for (int i = 0; i < Tema.PREDETERMINADOS.length; i++) {
            filaHechas.addView(hecha(Tema.PREDETERMINADOS[i], t(Tema.NOMBRES_PREDETERMINADOS[i])), lpHecha());
        }
        caja.addView(filaHechas);
        botonMas = new TextView(a);
        botonMas.setGravity(Gravity.CENTER);
        botonMas.setTextSize(15);
        botonMas.setTextColor(Color.WHITE);
        botonMas.setTypeface(Typeface.create("sans-serif-medium", Typeface.BOLD));
        botonMas.setPadding(dp(12), dp(10), dp(12), dp(10));
        GradientDrawable arcoiris = new GradientDrawable(GradientDrawable.Orientation.LEFT_RIGHT,
                new int[]{0xFF6A1B9A, 0xFFAD1457, 0xFF1565C0, 0xFF00695C});
        arcoiris.setCornerRadius(dp(18));
        botonMas.setBackground(arcoiris);
        botonMas.setText(textoMax());
        botonMas.setOnClickListener(v -> {
            rebotar(botonMas);
            if (masAbierto) cerrarMas(false);
            else abrirMas(true);
        });
        LinearLayout.LayoutParams lpMas = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpMas.setMargins(dp(4), dp(10), dp(4), 0);
        caja.addView(botonMas, lpMas);
        seccionMas = new LinearLayout(a);
        seccionMas.setOrientation(LinearLayout.VERTICAL);
        seccionMas.setVisibility(View.GONE);
        caja.addView(seccionMas);
        // si el tema puesto es uno de «Máx», se abre directamente
        if (actual != null) {
            for (Tema.Colores[] grupo : Tema.MAS) for (Tema.Colores x : grupo) if (parecidos(actual, x)) masAbierto = true;
            if (masAbierto) abrirMas(false);
        }

        caja.addView(subtitulo(t("Tus combinaciones")));
        LinearLayout filaPropias = new LinearLayout(a);
        for (int i = 0; i < Tema.CUADRITOS_PROPIOS; i++) {
            View v = new View(a);
            filaPropias.addView(v, lpCuadrito());
            cuadritosPropios[i] = v;
        }
        caja.addView(filaPropias);
        caja.addView(texto(t("Tocá un cuadrito vacío para guardar ahí los colores que estás viendo. Dejalo apretado para cambiarlo o borrarlo."), 13, false));
        pintarPropios();

        // La imagen de arriba
        caja.addView(subtitulo(t("Imagen de arriba")));
        LinearLayout filaLogo = new LinearLayout(a);
        filaLogo.addView(botonChico(t("Cambiar imagen"), elegirLogo), new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));
        filaLogo.addView(botonChico(t("Volver a la original"), logoOriginal), new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));
        caja.addView(filaLogo);
        // grosor del borde de la foto (el color es siempre el de los detalles)
        final TextView etiquetaBorde = texto(t("Grosor del borde: {0}", Tema.grosorBorde(a)), 13, true);
        etiquetaBorde.setPadding(0, dp(10), 0, 0);
        caja.addView(etiquetaBorde);
        barraBorde = new SeekBar(a);
        barraBorde.setMax(100);
        barraBorde.setProgress(Tema.grosorBorde(a));
        barraBorde.setProgressTintList(ColorStateList.valueOf(0xFF2F8F57));
        barraBorde.setThumbTintList(ColorStateList.valueOf(0xFF2F8F57));
        barraBorde.setOnSeekBarChangeListener(new SeekBar.OnSeekBarChangeListener() {
            @Override
            public void onProgressChanged(SeekBar s, int valor, boolean delUsuario) {
                etiquetaBorde.setText(t("Grosor del borde: {0}", valor));
            }

            @Override
            public void onStartTrackingTouch(SeekBar s) {
            }

            @Override
            public void onStopTrackingTouch(SeekBar s) {
            }
        });
        caja.addView(barraBorde, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(36)));

        desliza = new ScrollView(a);
        desliza.addView(caja);

        new AlertDialog.Builder(a)
                .setTitle(t("Temas de colores"))
                .setView(desliza)
                .setPositiveButton(t("Aplicar"), (d, w) -> {
                    Tema.Colores elegidos = colores();
                    // la combinación original sin tocar = sin tema (así sigue el modo oscuro del sistema)
                    Tema.elegir(a, mismos(elegidos, Tema.PREDETERMINADOS[0]) ? null : elegidos);
                    Tema.guardarGrosorBorde(a, barraBorde.getProgress());
                    alAplicar.run();
                })
                .setNegativeButton(t("Cancelar"), null)
                .show();

        elegirParte(0);
    }

    // ---------- estado ----------

    private void cargar(Tema.Colores c) {
        Color.colorToHSV(c.fondo, hsv[0]);
        Color.colorToHSV(c.detalle, hsv[1]);
        Color.colorToHSV(c.letras, hsv[2]);
        Color.colorToHSV(c.secundario, hsv[3]);
        System.arraycopy(c.acabados, 0, acabados, 0, 3);
        diseno = c.diseno;
        angulo = c.angulo;
        semilla = c.semilla;
    }

    private Tema.Colores colores() {
        return new Tema.Colores(Color.HSVToColor(hsv[0]), Color.HSVToColor(hsv[1]), Color.HSVToColor(hsv[2]), acabados.clone(),
                Color.HSVToColor(hsv[3]), diseno, angulo, semilla);
    }

    private static boolean mismos(Tema.Colores x, Tema.Colores y) {
        return x.fondo == y.fondo && x.detalle == y.detalle && x.letras == y.letras
                && java.util.Arrays.equals(x.acabados, y.acabados) && x.diseno.equals(y.diseno);
    }

    /** Mismo tema, aunque los colores hayan cambiado un poquito al pasar por la rueda (HSV). */
    private static boolean parecidos(Tema.Colores x, Tema.Colores y) {
        return cerca(x.fondo, y.fondo) && cerca(x.detalle, y.detalle) && cerca(x.letras, y.letras)
                && java.util.Arrays.equals(x.acabados, y.acabados) && x.diseno.equals(y.diseno);
    }

    private static boolean cerca(int a, int b) {
        return Math.abs(Color.red(a) - Color.red(b)) <= 2 && Math.abs(Color.green(a) - Color.green(b)) <= 2
                && Math.abs(Color.blue(a) - Color.blue(b)) <= 2;
    }

    private void elegirParte(int cual) {
        parte = cual;
        refrescar();
    }

    /** Vuelve a pintar todo según los colores que se están editando. */
    private void refrescar() {
        float[] h = hsv[parte];
        moviendo = true;
        barraTono.setProgress(Math.round(h[0]));
        barraSaturacion.setProgress(Math.round(h[1] * 100));
        barraBrillo.setProgress(Math.round(h[2] * 100));
        moviendo = false;
        rueda.invalidate();

        Tema.Colores c = colores();
        int detalleOscuro = Tema.mezclar(c.detalle, Color.BLACK, 0.2f);
        for (int i = 0; i < 4; i++) {
            int color = i == 0 ? c.fondo : i == 1 ? c.detalle : i == 2 ? c.letras : c.secundario;
            GradientDrawable g = Tema.forma(color, i == parte ? detalleOscuro : 0x55888888, 12, a);
            g.setStroke(dp(i == parte ? 3 : 1), i == parte ? 0xFF222222 : 0x55888888);
            pestanas[i].setBackground(g);
            pestanas[i].setTextColor(Tema.luminancia(color) < 0.45 ? Color.WHITE : 0xFF111111);
            pestanas[i].setTypeface(Typeface.create("sans-serif-medium", i == parte ? Typeface.BOLD : Typeface.NORMAL));
        }

        // el acabado es de fondo, detalles o letras; el color del diseño no tiene acabado
        seccionAcabado.setVisibility(parte < 3 ? View.VISIBLE : View.GONE);
        for (int i = 0; i < chipsAcabado.length; i++) {
            pintarChip(chipsAcabado[i], parte < 3 && Acabado.CODIGOS[i].equals(acabados[parte]));
        }
        for (int i = 0; i < chipsDiseno.length; i++) pintarChip(chipsDiseno[i], Diseno.CODIGOS[i].equals(diseno));
        direccion.setVisibility("rayas".equals(diseno) ? View.VISIBLE : View.GONE);
        direccion.invalidate();
        filaSemilla.setVisibility("calico".equals(diseno) || "gato".equals(diseno) || "pixel".equals(diseno) ? View.VISIBLE : View.GONE);
        if (!escribiendoSemilla && !String.valueOf(semilla).equals(campoSemilla.getText().toString())) {
            escribiendoSemilla = true;
            campoSemilla.setText(String.valueOf(semilla));
            escribiendoSemilla = false;
        }

        // La muestra se pinta en el recuadro: el fondo con su acabado y diseño, una tarjeta y un botón
        if (c.conDiseno()) {
            muestra.setBackground(new Diseno(c.fondo, acabados[0], c.secundario, c.diseno, c.angulo, c.semilla,
                    densidad, dp(14), 0x55888888, true));
        } else {
            muestra.setBackground("normal".equals(acabados[0]) ? Tema.forma(c.fondo, 0x55888888, 14, a)
                    : new Acabado(c.fondo, acabados[0], dp(14), 0x55888888, densidad));
        }
        muestraTarjeta.setBackground(Tema.forma(Tema.mezclar(c.fondo, c.letras, 0.06f), 0, 12, a));
        Acabado.texto(muestraTitulo, c.letras, acabados[2], true, densidad);
        Acabado.texto(muestraTexto, Tema.mezclar(c.letras, c.fondo, 0.35f), acabados[2], false, densidad);
        if ("normal".equals(acabados[1])) {
            muestraBoton.setLayerType(View.LAYER_TYPE_NONE, null);
            muestraBoton.setBackground(Tema.forma(c.detalle, 0, 14, a));
        } else {
            Acabado boton = new Acabado(c.detalle, acabados[1], dp(14), 0, densidad);
            muestraBoton.setLayerType(boton.necesitaSoftware() ? View.LAYER_TYPE_SOFTWARE : View.LAYER_TYPE_NONE, null);
            muestraBoton.setBackground(boton);
        }
        muestraBoton.setTextColor(Tema.sobre(c.detalle));
        avisoContraste.setVisibility(Tema.contraste(c.fondo, c.letras) < 3 ? View.VISIBLE : View.GONE);
        // el cuadrito de la combinación que se está viendo queda marcado
        for (Muestra m : muestrasHechas) m.marcar(parecidos(c, m.c));
    }

    private void pintarChip(TextView chip, boolean elegido) {
        GradientDrawable g = Tema.forma(elegido ? 0xFF2F8F57 : 0x14888888, 0, 10, a);
        g.setStroke(dp(1), elegido ? 0xFF2F8F57 : 0x66888888);
        chip.setBackground(g);
        chip.setTextColor(elegido ? Color.WHITE : 0xFF555555);
    }

    /** Rueda chiquita para las rayas: la flecha marca de dónde vienen. */
    private final class Direccion extends View {
        private final Paint pincel = new Paint(Paint.ANTI_ALIAS_FLAG);

        Direccion(Context c) {
            super(c);
        }

        @Override
        protected void onDraw(Canvas lienzo) {
            float cx = getWidth() / 2f, cy = getHeight() / 2f, r = Math.min(cx, cy) - dp(6);
            pincel.setStyle(Paint.Style.FILL);
            pincel.setColor(0x14888888);
            lienzo.drawCircle(cx, cy, r, pincel);
            pincel.setStyle(Paint.Style.STROKE);
            pincel.setStrokeWidth(dp(2));
            pincel.setColor(0x66888888);
            lienzo.drawCircle(cx, cy, r, pincel);
            double a = Math.toRadians(angulo);
            float x = cx + (float) Math.cos(a) * r, y = cy + (float) Math.sin(a) * r;
            pincel.setColor(0xFF2F8F57);
            pincel.setStrokeWidth(dp(4));
            pincel.setStrokeCap(Paint.Cap.ROUND);
            lienzo.drawLine(x, y, cx, cy, pincel);
            // punta de flecha en el centro: hacia donde van
            double atras = Math.atan2(y - cy, x - cx);
            for (int s = -1; s <= 1; s += 2) {
                double ala = atras + s * Math.toRadians(30);
                lienzo.drawLine(cx, cy, cx + (float) Math.cos(ala) * dp(14), cy + (float) Math.sin(ala) * dp(14), pincel);
            }
            pincel.setStyle(Paint.Style.FILL);
            lienzo.drawCircle(x, y, dp(9), pincel);
        }

        @Override
        public boolean onTouchEvent(MotionEvent e) {
            if (e.getAction() == MotionEvent.ACTION_DOWN) getParent().requestDisallowInterceptTouchEvent(true);
            double grados = Math.toDegrees(Math.atan2(e.getY() - getHeight() / 2f, e.getX() - getWidth() / 2f));
            angulo = (int) Math.round((grados + 360) % 360);
            refrescar();
            if (e.getAction() == MotionEvent.ACTION_UP) performClick();
            return true;
        }

        @Override
        public boolean performClick() {
            return super.performClick();
        }
    }

    private void cambiar(float tono, float saturacion, float brillo) {
        hsv[parte][0] = Math.max(0, Math.min(359.9f, tono));
        hsv[parte][1] = Math.max(0, Math.min(1, saturacion));
        hsv[parte][2] = Math.max(0, Math.min(1, brillo));
        refrescar();
    }

    // ---------- cuadritos propios ----------

    private void pintarPropios() {
        for (int i = 0; i < Tema.CUADRITOS_PROPIOS; i++) {
            final int n = i;
            final View v = cuadritosPropios[i];
            final Tema.Colores c = Tema.propio(a, i);
            if (c == null) {
                GradientDrawable vacio = Tema.forma(0x14888888, 0, 10, a);
                vacio.setStroke(dp(2), 0x66888888);
                vacio.setColor(0x14888888);
                v.setBackground(vacio);
                v.setContentDescription(t("Cuadrito {0}", n + 1));
                v.setOnClickListener(x -> guardar(n));
                v.setOnLongClickListener(null);
            } else {
                v.setBackground(new Muestra(c));
                v.setContentDescription(t("Cuadrito {0}", n + 1));
                v.setOnClickListener(x -> {
                    cargar(c);
                    refrescar();
                });
                v.setOnLongClickListener(x -> {
                    new AlertDialog.Builder(a)
                            .setTitle(t("Cuadrito {0}", n + 1))
                            .setItems(new String[]{t("Guardar acá lo que estoy viendo"), t("Borrar")}, (d, cual) -> {
                                if (cual == 0) guardar(n);
                                else {
                                    Tema.guardarPropio(a, n, null);
                                    pintarPropios();
                                }
                            })
                            .show();
                    return true;
                });
            }
        }
    }

    private void guardar(int n) {
        Tema.guardarPropio(a, n, colores());
        pintarPropios();
        Toast.makeText(a, t("Guardado en el cuadrito {0}.", n + 1), Toast.LENGTH_SHORT).show();
    }

    // ---------- combinaciones hechas y «Máx» ----------

    /** Un cuadrito de combinación hecha con su nombre abajo. Tocarlo la carga, igual que siempre. */
    private View hecha(final Tema.Colores c, String nombre) {
        LinearLayout celda = new LinearLayout(a);
        celda.setOrientation(LinearLayout.VERTICAL);
        final View cuadro = new View(a);
        Muestra m = new Muestra(c);
        cuadro.setBackground(m);
        muestrasHechas.add(m);
        celda.addView(cuadro, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(56)));
        TextView n = new TextView(a);
        n.setText(nombre);
        n.setTextSize(11);
        n.setGravity(Gravity.CENTER);
        n.setMaxLines(2);
        n.setEllipsize(android.text.TextUtils.TruncateAt.END);
        n.setPadding(0, dp(3), 0, 0);
        celda.addView(n, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        celda.setContentDescription(nombre);
        celda.setOnClickListener(x -> {
            cargar(c);
            refrescar();
            rebotar(cuadro);
        });
        return celda;
    }

    private LinearLayout.LayoutParams lpHecha() {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
        lp.setMargins(dp(4), dp(6), dp(4), dp(2));
        return lp;
    }

    private String textoMax() {
        int total = 0;
        for (Tema.Colores[] grupo : Tema.MAS) total += grupo.length;
        return t("Máx") + "  ·  " + t("{0} temas más", total) + "  ▾";
    }

    private void abrirMas(boolean animar) {
        if (seccionMas.getChildCount() == 0) llenarMas();
        masAbierto = true;
        botonMas.setText(t("Menos") + "  ▴");
        seccionMas.setVisibility(View.VISIBLE);
        seccionMas.setAlpha(1f);
        if (!animar) return;
        // van apareciendo de a una fila, deslizándose un poco hacia arriba
        for (int i = 0; i < seccionMas.getChildCount(); i++) {
            View h = seccionMas.getChildAt(i);
            h.setAlpha(0f);
            h.setTranslationY(dp(16));
            Animar.de(h).alpha(1f).translationY(0f).setStartDelay(Math.min(i * 40L, 480)).setDuration(260).start();
        }
    }

    /** subir: vuelve a mostrar el botón «Máx» (cuando se cierra desde abajo de todo). */
    private void cerrarMas(final boolean subir) {
        masAbierto = false;
        botonMas.setText(textoMax());
        Animar.de(seccionMas).alpha(0f).setDuration(160).withEndAction(() -> {
            seccionMas.setVisibility(View.GONE);
            seccionMas.setAlpha(1f);
            if (subir && desliza != null) desliza.smoothScrollTo(0, Math.max(0, botonMas.getTop() - dp(140)));
        }).start();
    }

    private void llenarMas() {
        for (int g = 0; g < Tema.MAS.length; g++) {
            TextView titulo = texto(t(Tema.GRUPOS_MAS[g]), 13, true);
            titulo.setPadding(dp(4), dp(14), 0, 0);
            seccionMas.addView(titulo);
            LinearLayout fila = null;
            int n = Tema.MAS[g].length;
            for (int i = 0; i < n; i++) {
                if (i % 4 == 0) {
                    fila = new LinearLayout(a);
                    seccionMas.addView(fila);
                }
                fila.addView(hecha(Tema.MAS[g][i], t(Tema.NOMBRES_MAS[g][i])), lpHecha());
            }
            // la última fila se completa con huecos, así los cuadritos no se estiran
            for (int i = n % 4; i > 0 && i < 4; i++) fila.addView(new View(a), lpHecha());
        }
        TextView menos = new TextView(a);
        menos.setText(t("Menos") + "  ▴");
        menos.setGravity(Gravity.CENTER);
        menos.setTextSize(14);
        menos.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        menos.setPadding(dp(12), dp(8), dp(12), dp(8));
        GradientDrawable borde = Tema.forma(0x14888888, 0, 18, a);
        borde.setStroke(dp(1), 0x66888888);
        menos.setBackground(borde);
        menos.setOnClickListener(v -> cerrarMas(true));
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.gravity = Gravity.CENTER_HORIZONTAL;
        lp.topMargin = dp(12);
        seccionMas.addView(menos, lp);
    }

    /** Achica y vuelve con un rebotecito (con Animar: anda aunque el sistema tenga las animaciones apagadas). */
    private static void rebotar(final View v) {
        Animar.de(v).scaleX(0.92f).scaleY(0.92f).setDuration(80).withEndAction(() ->
                Animar.de(v).scaleX(1f).scaleY(1f).setDuration(240)
                        .setInterpolator(new android.view.animation.OvershootInterpolator(3f)).start()).start();
    }

    private LinearLayout.LayoutParams lpCuadrito() {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, dp(56), 1f);
        lp.setMargins(dp(4), dp(6), dp(4), dp(2));
        return lp;
    }

    /**
     * Dibujo de un cuadrito: el fondo (con su diseño o acabado), una franja con el color de detalles
     * y «Aa» con las letras. marcado: es la combinación que se está viendo.
     */
    private final class Muestra extends android.graphics.drawable.Drawable {
        final Tema.Colores c;
        private final Paint pincel = new Paint(Paint.ANTI_ALIAS_FLAG);
        private android.graphics.drawable.Drawable base; // diseño o acabado del fondo; null = color liso
        private boolean armada, marcado;

        Muestra(Tema.Colores c) {
            this.c = c;
        }

        void marcar(boolean si) {
            if (si == marcado) return;
            marcado = si;
            invalidateSelf();
        }

        @Override
        public void draw(Canvas lienzo) {
            android.graphics.Rect r = getBounds();
            float radio = dp(10);
            if (!armada) {
                armada = true;
                if (c.conDiseno()) {
                    base = new Diseno(c.fondo, c.acabados[0], c.secundario, c.diseno, c.angulo, c.semilla, densidad, radio, 0, false);
                } else if (!"normal".equals(c.acabados[0])) {
                    base = new Acabado(c.fondo, c.acabados[0], radio, 0, densidad);
                }
            }
            pincel.setStyle(Paint.Style.FILL);
            if (base != null) {
                base.setBounds(r);
                base.draw(lienzo);
            } else {
                pincel.setColor(c.fondo);
                lienzo.drawRoundRect(r.left, r.top, r.right, r.bottom, radio, radio, pincel);
            }
            pincel.setColor("mate".equals(c.acabados[1]) ? Acabado.mate(c.detalle) : c.detalle);
            float alto = r.height() * 0.28f;
            lienzo.drawRoundRect(r.left + dp(6), r.bottom - alto - dp(6), r.right - dp(6), r.bottom - dp(6), dp(5), dp(5), pincel);
            if ("neon".equals(c.acabados[1])) { // borde claro, como el de los botones neón
                pincel.setStyle(Paint.Style.STROKE);
                pincel.setStrokeWidth(dp(1));
                pincel.setColor(Tema.mezclar(c.detalle, Color.WHITE, 0.55f));
                lienzo.drawRoundRect(r.left + dp(6), r.bottom - alto - dp(6), r.right - dp(6), r.bottom - dp(6), dp(5), dp(5), pincel);
                pincel.setStyle(Paint.Style.FILL);
            }
            pincel.setColor("mate".equals(c.acabados[2]) ? Acabado.mate(c.letras) : c.letras);
            pincel.setTextSize(dp(15));
            pincel.setTypeface(Typeface.create("sans-serif-medium", Typeface.BOLD));
            pincel.setTextAlign(Paint.Align.CENTER);
            if ("neon".equals(c.acabados[2])) pincel.setShadowLayer(dp(5), 0, 0, Acabado.saturar(c.letras));
            lienzo.drawText("Aa", r.exactCenterX(), r.top + r.height() * 0.48f, pincel);
            pincel.clearShadowLayer();
            pincel.setStyle(Paint.Style.STROKE);
            pincel.setStrokeWidth(marcado ? dp(3) : dp(1));
            pincel.setColor(marcado ? 0xFF2F8F57 : 0x55888888);
            float m = marcado ? dp(3) / 2f : 1;
            lienzo.drawRoundRect(r.left + m, r.top + m, r.right - m, r.bottom - m, radio, radio, pincel);
        }

        @Override
        public void setAlpha(int alpha) {
        }

        @Override
        public void setColorFilter(android.graphics.ColorFilter filtro) {
        }

        @Override
        public int getOpacity() {
            return android.graphics.PixelFormat.TRANSLUCENT;
        }
    }

    // ---------- la rueda ----------

    /** Círculo cromático: el ángulo es el tono y la distancia al centro la saturación. */
    private final class Rueda extends View {
        private final Paint pincel = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Paint marca = new Paint(Paint.ANTI_ALIAS_FLAG);

        Rueda(Context c) {
            super(c);
        }

        @Override
        protected void onDraw(Canvas lienzo) {
            float cx = getWidth() / 2f, cy = getHeight() / 2f, r = Math.min(cx, cy) - dp(8);
            int[] tonos = new int[13];
            for (int i = 0; i < tonos.length; i++) tonos[i] = Color.HSVToColor(new float[]{(i * 30) % 360, 1, 1});
            // el pincel tiene que estar opaco: si no, arrastra la transparencia de la capa del brillo
            // del dibujo anterior y con el brillo al máximo la rueda desaparecía (se veía blanca)
            pincel.setColor(Color.BLACK);
            pincel.setShader(new SweepGradient(cx, cy, tonos, null));
            lienzo.drawCircle(cx, cy, r, pincel);
            pincel.setShader(new RadialGradient(cx, cy, r, Color.WHITE, 0x00FFFFFF, Shader.TileMode.CLAMP));
            lienzo.drawCircle(cx, cy, r, pincel);
            // el brillo oscurece toda la rueda
            pincel.setShader(null);
            pincel.setColor(Color.argb(Math.round((1 - hsv[parte][2]) * 255), 0, 0, 0));
            lienzo.drawCircle(cx, cy, r, pincel);

            double angulo = Math.toRadians(hsv[parte][0]);
            float x = cx + (float) Math.cos(angulo) * r * hsv[parte][1];
            float y = cy + (float) Math.sin(angulo) * r * hsv[parte][1];
            marca.setStyle(Paint.Style.FILL);
            marca.setColor(Color.HSVToColor(hsv[parte]));
            lienzo.drawCircle(x, y, dp(11), marca);
            marca.setStyle(Paint.Style.STROKE);
            marca.setStrokeWidth(dp(3));
            marca.setColor(Color.WHITE);
            lienzo.drawCircle(x, y, dp(11), marca);
            marca.setStrokeWidth(dp(1));
            marca.setColor(0xFF222222);
            lienzo.drawCircle(x, y, dp(13), marca);
        }

        @Override
        public boolean onTouchEvent(MotionEvent e) {
            if (e.getAction() == MotionEvent.ACTION_DOWN) getParent().requestDisallowInterceptTouchEvent(true);
            float cx = getWidth() / 2f, cy = getHeight() / 2f, r = Math.min(cx, cy) - dp(8);
            float dx = e.getX() - cx, dy = e.getY() - cy;
            float tono = (float) Math.toDegrees(Math.atan2(dy, dx));
            if (tono < 0) tono += 360;
            float saturacion = (float) Math.min(1, Math.hypot(dx, dy) / r);
            // la rueda solo cambia tono y saturación: el brillo queda como está en su barrita
            cambiar(tono, saturacion, hsv[parte][2]);
            if (e.getAction() == MotionEvent.ACTION_UP) performClick();
            return true;
        }

        @Override
        public boolean performClick() {
            return super.performClick();
        }
    }

    // ---------- ayudas ----------

    private SeekBar barra(LinearLayout caja, String nombre, int maximo) {
        TextView etiqueta = texto(nombre, 13, true);
        etiqueta.setPadding(0, dp(10), 0, 0);
        caja.addView(etiqueta);
        SeekBar b = new SeekBar(a);
        b.setMax(maximo);
        b.setOnSeekBarChangeListener(new SeekBar.OnSeekBarChangeListener() {
            @Override
            public void onProgressChanged(SeekBar s, int valor, boolean delUsuario) {
                if (moviendo || !delUsuario) return;
                cambiar(barraTono.getProgress(), barraSaturacion.getProgress() / 100f, barraBrillo.getProgress() / 100f);
            }

            @Override
            public void onStartTrackingTouch(SeekBar s) {
            }

            @Override
            public void onStopTrackingTouch(SeekBar s) {
            }
        });
        b.setProgressTintList(ColorStateList.valueOf(0xFF2F8F57));
        b.setThumbTintList(ColorStateList.valueOf(0xFF2F8F57));
        caja.addView(b, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(36)));
        return b;
    }

    private Button botonChico(String s, Runnable alTocar) {
        Button b = new Button(a);
        b.setText(s);
        b.setAllCaps(false);
        b.setTextSize(13);
        b.setOnClickListener(v -> alTocar.run());
        return b;
    }

    private TextView subtitulo(String s) {
        TextView t = texto(s, 15, true);
        t.setPadding(0, dp(16), 0, 0);
        return t;
    }

    private TextView texto(String s, int tamano, boolean fuerte) {
        TextView t = new TextView(a);
        t.setText(s);
        t.setTextSize(tamano);
        if (fuerte) t.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        t.setPadding(0, dp(4), 0, 0);
        return t;
    }

    private int dp(int n) {
        return (int) (n * densidad + 0.5f);
    }
}
