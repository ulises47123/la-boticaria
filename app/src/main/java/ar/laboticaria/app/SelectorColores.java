package ar.laboticaria.app;

import android.app.Activity;
import android.app.Dialog;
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
import android.text.TextUtils;
import android.util.DisplayMetrics;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.SeekBar;
import android.widget.TextView;
import android.widget.Toast;

import static ar.laboticaria.app.Idioma.t;

/**
 * La ventana de temas: arriba una vista previa fija; después las combinaciones hechas y las propias
 * (cuadritos); y abajo, desplegable, la personalización de cada parte (rueda, barritas, acabados y
 * diseño del fondo). Al final, la imagen de arriba y los botones Cancelar y Aplicar.
 */
final class SelectorColores {
    private final Activity a;
    private final Runnable alAplicar, elegirLogo, logoOriginal;
    private final float densidad;

    /** Colores de la ventana: los del tema en uso, o los neón si no hay tema. */
    private Tema.Paleta pal;
    /** El color de detalles que se está editando: tiñe las barritas, los chips, el botón Aplicar y el borde de la hecha elegida. */
    private int detalleActual;
    private int tintado; // último color de detalles con el que se tiñeron las barritas
    private SeekBar[] barritas;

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
    private String[] nombresPartes;
    private final Muestra[] muestrasHechas = new Muestra[Tema.PREDETERMINADOS.length];
    private final View[] tarjetasHechas = new View[Tema.PREDETERMINADOS.length];
    private final TextView[] nombresHechas = new TextView[Tema.PREDETERMINADOS.length];
    // «Máx»: los temas de más (Tema.MAS), agrupados; se arman la primera vez que se abren
    private final java.util.ArrayList<Muestra> muestrasMas = new java.util.ArrayList<>();
    private final java.util.ArrayList<View> tarjetasMas = new java.util.ArrayList<>();
    private final java.util.ArrayList<TextView> nombresMas = new java.util.ArrayList<>();
    private LinearLayout seccionMas;
    private TextView botonMas;
    private boolean masAbierto;
    private LinearLayout muestra, muestraTarjeta, seccionPersonalizar;
    private TextView muestraTitulo, muestraTexto, muestraBoton, avisoContraste, flechaPersonalizar;
    private Button botonAplicar;
    private boolean personalizarAbierto;
    private final View[] cuadritosPropios = new View[Tema.CUADRITOS_PROPIOS];
    private boolean moviendo; // las barritas se están acomodando desde el código

    SelectorColores(Activity a, Runnable alAplicar, Runnable elegirLogo, Runnable logoOriginal) {
        this.a = a;
        this.alAplicar = alAplicar;
        this.elegirLogo = elegirLogo;
        this.logoOriginal = logoOriginal;
        this.densidad = a.getResources().getDisplayMetrics().density;
    }

    void mostrar() {
        Tema.Colores actual = Tema.elegido(a);
        pal = paleta();
        cargar(actual != null ? actual : Tema.PREDETERMINADOS[0]);
        // se despliega sola si el tema no es una de las hechas (así se ve lo que se está personalizando)
        personalizarAbierto = actual != null && !esPreset(actual);

        final Dialog ventana = new Dialog(a);
        ventana.requestWindowFeature(Window.FEATURE_NO_TITLE);

        LinearLayout raiz = new LinearLayout(a);
        raiz.setOrientation(LinearLayout.VERTICAL);
        raiz.setPadding(dp(16), dp(16), dp(16), dp(16));

        TextView titulo = new TextView(a);
        titulo.setText(t("Colores"));
        titulo.setTextSize(20);
        titulo.setTextColor(pal.texto);
        titulo.setTypeface(Typeface.create("sans-serif-medium", Typeface.BOLD));
        titulo.setPadding(dp(4), 0, 0, dp(10));
        raiz.addView(titulo);

        // la vista previa queda fija arriba, fuera de lo que se desplaza
        raiz.addView(armarVistaPrevia(), new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout caja = new LinearLayout(a);
        caja.setOrientation(LinearLayout.VERTICAL);
        caja.setPadding(0, dp(4), dp(6), dp(8));
        ScrollView desliza = new ScrollView(a);
        desliza.addView(caja);
        raiz.addView(desliza, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f));

        caja.addView(texto(t("Tocá una combinación para probarla. Abajo podés personalizar cada parte."), 13, false));

        // 1. Las combinaciones hechas: lo más fácil, primero
        caja.addView(subtitulo(t("Combinaciones hechas")));
        LinearLayout filaHechas = fila();
        for (int i = 0; i < Tema.PREDETERMINADOS.length; i++) {
            final Tema.Colores c = Tema.PREDETERMINADOS[i];
            final String nombre = t(Tema.NOMBRES_PREDETERMINADOS[i]);
            LinearLayout columna = new LinearLayout(a);
            columna.setOrientation(LinearLayout.VERTICAL);
            columna.setGravity(Gravity.CENTER_HORIZONTAL);
            Muestra m = new Muestra(c);
            View v = new View(a);
            v.setBackground(m);
            v.setContentDescription(nombre);
            v.setOnClickListener(x -> {
                cargar(c);
                refrescar();
            });
            columna.addView(v, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(56)));
            TextView etiqueta = new TextView(a);
            etiqueta.setText(nombre);
            etiqueta.setTextSize(12);
            etiqueta.setGravity(Gravity.CENTER);
            etiqueta.setSingleLine(true);
            etiqueta.setEllipsize(TextUtils.TruncateAt.END);
            etiqueta.setPadding(0, dp(4), 0, 0);
            columna.addView(etiqueta, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
            filaHechas.addView(columna, lpColumna());
            muestrasHechas[i] = m;
            tarjetasHechas[i] = v;
            nombresHechas[i] = etiqueta;
        }
        caja.addView(filaHechas);

        // «Máx»: muchos temas más (oscuros, claros, neón y retro), plegados
        botonMas = new TextView(a);
        botonMas.setGravity(Gravity.CENTER);
        botonMas.setTextSize(14);
        botonMas.setTextColor(pal.texto);
        botonMas.setTypeface(Typeface.create("sans-serif-medium", Typeface.BOLD));
        botonMas.setMinHeight(dp(44));
        botonMas.setPadding(dp(12), dp(8), dp(12), dp(8));
        botonMas.setBackground(Tema.forma(pal.fondo, pal.borde, 12, a));
        botonMas.setOnClickListener(v -> {
            masAbierto = !masAbierto;
            pintarMas();
        });
        LinearLayout.LayoutParams lpMas = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpMas.setMargins(dp(3), dp(10), dp(3), 0);
        caja.addView(botonMas, lpMas);
        seccionMas = new LinearLayout(a);
        seccionMas.setOrientation(LinearLayout.VERTICAL);
        caja.addView(seccionMas);
        // si el tema puesto es uno de «Máx», se ve abierto
        if (actual != null) for (Tema.Colores[] grupo : Tema.MAS) for (Tema.Colores x : grupo) if (parecidos(actual, x)) masAbierto = true;
        pintarMas();

        // 2. Tus combinaciones: cuadritos para guardar las propias
        caja.addView(subtitulo(t("Tus combinaciones")));
        LinearLayout filaPropias = fila();
        for (int i = 0; i < Tema.CUADRITOS_PROPIOS; i++) {
            View v = new View(a);
            filaPropias.addView(v, lpCuadrito());
            cuadritosPropios[i] = v;
        }
        caja.addView(filaPropias);
        caja.addView(texto(t("Tocá un cuadrito vacío para guardar ahí los colores que estás viendo. Dejalo apretado para cambiarlo o borrarlo."), 13, false));
        pintarPropios();

        // 3. Personalizar: un encabezado que se despliega y cierra
        LinearLayout encabezado = new LinearLayout(a);
        encabezado.setOrientation(LinearLayout.HORIZONTAL);
        encabezado.setGravity(Gravity.CENTER_VERTICAL);
        encabezado.setPadding(dp(14), dp(12), dp(14), dp(12));
        encabezado.setBackground(Tema.forma(pal.fondo, pal.borde, 12, a));
        TextView tituloPersonalizar = new TextView(a);
        tituloPersonalizar.setText(t("Personalizar"));
        tituloPersonalizar.setTextSize(16);
        tituloPersonalizar.setTextColor(pal.texto);
        tituloPersonalizar.setTypeface(Typeface.create("sans-serif-medium", Typeface.BOLD));
        encabezado.addView(tituloPersonalizar, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));
        flechaPersonalizar = new TextView(a);
        flechaPersonalizar.setTextSize(16);
        flechaPersonalizar.setTextColor(pal.suave);
        encabezado.addView(flechaPersonalizar);
        encabezado.setOnClickListener(v -> alternarPersonalizar());
        LinearLayout.LayoutParams lpEncabezado = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpEncabezado.topMargin = dp(18);
        caja.addView(encabezado, lpEncabezado);

        seccionPersonalizar = new LinearLayout(a);
        seccionPersonalizar.setOrientation(LinearLayout.VERTICAL);
        caja.addView(seccionPersonalizar);
        armarPersonalizar(seccionPersonalizar);
        pintarPersonalizar();

        // 4. La imagen de arriba
        caja.addView(subtitulo(t("Imagen de arriba")));
        LinearLayout filaLogo = fila();
        filaLogo.addView(botonForma(t("Cambiar imagen"), pal.fondo, pal.borde, pal.texto, 12, elegirLogo), lpFila());
        filaLogo.addView(botonForma(t("Volver a la original"), pal.fondo, pal.borde, pal.texto, 12, logoOriginal), lpFila());
        caja.addView(filaLogo);
        // grosor del borde de la foto (el color es siempre el de los detalles)
        final TextView etiquetaBorde = etiqueta(t("Grosor del borde: {0}", Tema.grosorBorde(a)));
        caja.addView(etiquetaBorde);
        barraBorde = new SeekBar(a);
        barraBorde.setMax(100);
        barraBorde.setProgress(Tema.grosorBorde(a));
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

        // 5. Abajo, fuera del desplazamiento: Cancelar y Aplicar
        LinearLayout abajo = fila();
        abajo.setGravity(Gravity.CENTER_VERTICAL);
        abajo.setPadding(0, dp(12), 0, 0);
        abajo.addView(botonForma(t("Cancelar"), Color.TRANSPARENT, 0, pal.suave, 12, ventana::dismiss), lpFila());
        botonAplicar = botonForma(t("Aplicar"), 0xFF2F8F57, 0, 0xFF111111, 12, () -> {
            Tema.Colores elegidos = colores();
            // la combinación original sin tocar = sin tema (así sigue el modo oscuro del sistema)
            Tema.elegir(a, mismos(elegidos, Tema.PREDETERMINADOS[0]) ? null : elegidos);
            Tema.guardarGrosorBorde(a, barraBorde.getProgress());
            alAplicar.run();
            ventana.dismiss();
        });
        abajo.addView(botonAplicar, lpFila());
        raiz.addView(abajo, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        // la ventana: tarjeta redondeada con borde, casi toda la pantalla de alto y ancho menos 16 dp de margen
        Window w = ventana.getWindow();
        w.setBackgroundDrawable(Tema.forma(pal.tarjeta, pal.borde, 20, a));
        DisplayMetrics m = a.getResources().getDisplayMetrics();
        w.setLayout(m.widthPixels - dp(32), (int) (m.heightPixels * 0.9f));
        ventana.setContentView(raiz);

        barritas = new SeekBar[]{barraBrillo, barraTono, barraSaturacion, barraBorde};
        elegirParte(0);
        ventana.show();
    }

    // ---------- armado de la pantalla ----------

    /** Mini pantalla con el fondo, el nombre, una línea de texto y un botón: se actualiza sola al mover los colores. */
    private View armarVistaPrevia() {
        LinearLayout marco = new LinearLayout(a);
        marco.setOrientation(LinearLayout.VERTICAL);
        marco.setPadding(dp(8), dp(8), dp(8), dp(8));
        marco.setBackground(Tema.forma(pal.fondo, pal.borde, 16, a));

        muestra = new LinearLayout(a);
        muestra.setOrientation(LinearLayout.VERTICAL);
        muestra.setPadding(dp(10), dp(10), dp(10), dp(10));
        marco.addView(muestra, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        muestraTarjeta = new LinearLayout(a);
        muestraTarjeta.setOrientation(LinearLayout.VERTICAL);
        muestraTarjeta.setPadding(dp(12), dp(10), dp(12), dp(12));
        muestra.addView(muestraTarjeta);
        muestraTitulo = texto("la boticaria", 16, true);
        muestraTarjeta.addView(muestraTitulo);
        muestraTexto = texto(t("Así se ve"), 13, false);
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
        avisoContraste.setTextColor(pal.rojo);
        marco.addView(avisoContraste);
        return marco;
    }

    /** Todo lo que se despliega: partes, rueda, barritas, acabado y diseño del fondo. */
    private void armarPersonalizar(LinearLayout s) {
        // las 4 partes, en partes iguales y sin cortarse
        LinearLayout filaPartes = fila();
        String[] nombres = {t("Fondo"), t("Detalles"), t("Letras"), t("Diseño")};
        nombresPartes = nombres;
        for (int i = 0; i < 4; i++) {
            final int cual = i;
            TextView p = new TextView(a);
            p.setText(nombres[i]);
            p.setGravity(Gravity.CENTER);
            p.setTextSize(13);
            p.setSingleLine(true);
            p.setEllipsize(TextUtils.TruncateAt.END);
            p.setMinHeight(dp(44));
            p.setPadding(dp(2), 0, dp(2), 0);
            p.setOnClickListener(v -> elegirParte(cual));
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
            lp.setMargins(dp(3), dp(4), dp(3), 0);
            filaPartes.addView(p, lp);
            pestanas[i] = p;
        }
        s.addView(filaPartes);

        // rueda chica, centrada
        rueda = new Rueda(a);
        LinearLayout.LayoutParams lpRueda = new LinearLayout.LayoutParams(dp(200), dp(200));
        lpRueda.gravity = Gravity.CENTER_HORIZONTAL;
        lpRueda.topMargin = dp(12);
        s.addView(rueda, lpRueda);

        barraBrillo = barra(s, t("Brillo"), 100);
        barraTono = barra(s, t("Tono"), 360);
        barraSaturacion = barra(s, t("Saturación"), 100);

        // acabado de la parte elegida: uno solo (o ninguno = normal)
        seccionAcabado = new LinearLayout(a);
        seccionAcabado.setOrientation(LinearLayout.VERTICAL);
        s.addView(seccionAcabado);
        seccionAcabado.addView(etiqueta(t("Acabado")));
        LinearLayout filaAcabados = null;
        for (int i = 0; i < Acabado.CODIGOS.length; i++) {
            if (i % 3 == 0) {
                filaAcabados = fila();
                seccionAcabado.addView(filaAcabados);
            }
            final String codigo = Acabado.CODIGOS[i];
            TextView chip = chip(t(Acabado.NOMBRES[i]), () -> {
                acabados[parte] = codigo;
                refrescar();
            });
            filaAcabados.addView(chip, lpFila());
            chipsAcabado[i] = chip;
        }

        // diseño del fondo (usa el color «Diseño» como secundario)
        s.addView(etiqueta(t("Diseño del fondo")));
        s.addView(texto(t("El color del diseño se elige en la pestaña «Diseño», arriba."), 13, false));
        LinearLayout filaDisenos = null;
        for (int i = 0; i < Diseno.CODIGOS.length; i++) {
            if (i % 3 == 0) {
                filaDisenos = fila();
                s.addView(filaDisenos);
            }
            final String codigo = Diseno.CODIGOS[i];
            TextView chip = chip(t(Diseno.NOMBRES[i]), () -> {
                diseno = codigo;
                refrescar();
            });
            filaDisenos.addView(chip, lpFila());
            chipsDiseno[i] = chip;
        }
        // rayas: rueda para elegir de dónde vienen
        direccion = new Direccion(a);
        LinearLayout.LayoutParams lpDireccion = new LinearLayout.LayoutParams(dp(130), dp(130));
        lpDireccion.gravity = Gravity.CENTER_HORIZONTAL;
        lpDireccion.topMargin = dp(10);
        s.addView(direccion, lpDireccion);
        // gato y calicó: la semilla
        filaSemilla = new LinearLayout(a);
        filaSemilla.setOrientation(LinearLayout.HORIZONTAL);
        filaSemilla.setGravity(Gravity.CENTER_VERTICAL);
        filaSemilla.setPadding(0, dp(8), 0, 0);
        TextView etiquetaSemilla = texto(t("Semilla"), 14, true);
        etiquetaSemilla.setPadding(0, 0, dp(8), 0);
        filaSemilla.addView(etiquetaSemilla);
        campoSemilla = new android.widget.EditText(a);
        campoSemilla.setInputType(android.text.InputType.TYPE_CLASS_NUMBER);
        campoSemilla.setSingleLine(true);
        campoSemilla.setTextColor(pal.texto);
        campoSemilla.setTextSize(14);
        campoSemilla.setMinHeight(dp(44));
        campoSemilla.setPadding(dp(10), 0, dp(10), 0);
        campoSemilla.setBackground(Tema.forma(pal.fondo, pal.borde, 10, a));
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
        LinearLayout.LayoutParams lpDado = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpDado.leftMargin = dp(6);
        filaSemilla.addView(botonForma("🎲", pal.fondo, pal.borde, pal.texto, 10, () -> {
            semilla = 1 + (long) (Math.random() * 999999999L);
            refrescar();
        }), lpDado);
        s.addView(filaSemilla);
    }

    /** Abre o cierra «Máx»; la primera vez arma las tarjetas (5 por fila, con su nombre). */
    private void pintarMas() {
        if (masAbierto && seccionMas.getChildCount() == 0) {
            for (int g = 0; g < Tema.MAS.length; g++) {
                seccionMas.addView(subtitulo(t(Tema.GRUPOS_MAS[g])));
                LinearLayout filaMas = null;
                for (int i = 0; i < Tema.MAS[g].length; i++) {
                    if (i % 5 == 0) {
                        filaMas = fila();
                        seccionMas.addView(filaMas);
                    }
                    final Tema.Colores c = Tema.MAS[g][i];
                    final String nombre = Tema.NOMBRES_MAS[g][i];
                    LinearLayout columna = new LinearLayout(a);
                    columna.setOrientation(LinearLayout.VERTICAL);
                    columna.setGravity(Gravity.CENTER_HORIZONTAL);
                    Muestra m = new Muestra(c);
                    View v = new View(a);
                    v.setBackground(m);
                    v.setContentDescription(nombre);
                    v.setOnClickListener(x -> {
                        cargar(c);
                        refrescar();
                    });
                    columna.addView(v, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(56)));
                    TextView etiqueta = new TextView(a);
                    etiqueta.setText(nombre);
                    etiqueta.setTextSize(11);
                    etiqueta.setGravity(Gravity.CENTER);
                    etiqueta.setMaxLines(2);
                    etiqueta.setEllipsize(TextUtils.TruncateAt.END);
                    etiqueta.setPadding(0, dp(4), 0, 0);
                    columna.addView(etiqueta, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
                    filaMas.addView(columna, lpColumna());
                    muestrasMas.add(m);
                    tarjetasMas.add(v);
                    nombresMas.add(etiqueta);
                }
                // la última fila de cada grupo, completa con lugares vacíos para que no se estiren
                for (int i = Tema.MAS[g].length % 5; i > 0 && i < 5; i++) filaMas.addView(new View(a), lpColumna());
            }
            if (rueda != null) refrescar();
        }
        seccionMas.setVisibility(masAbierto ? View.VISIBLE : View.GONE);
        int total = 0;
        for (Tema.Colores[] grupo : Tema.MAS) total += grupo.length;
        botonMas.setText(masAbierto ? t("Menos") + "  ▴" : t("Máx") + "  ·  " + t("{0} temas más", total) + "  ▾");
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

    private void alternarPersonalizar() {
        personalizarAbierto = !personalizarAbierto;
        pintarPersonalizar();
    }

    private void pintarPersonalizar() {
        seccionPersonalizar.setVisibility(personalizarAbierto ? View.VISIBLE : View.GONE);
        flechaPersonalizar.setText(personalizarAbierto ? "▾" : "▸");
    }

    // ---------- estado ----------

    /** Los colores de la ventana: los del tema en uso; sin tema, los neón de la app. */
    private Tema.Paleta paleta() {
        Tema.Paleta p = Tema.paleta(a);
        if (!p.propio) {
            p.fondo = 0xFF0E1017;
            p.tarjeta = 0xFF151926;
            p.borde = 0xFF2D3652;
            p.texto = 0xFFF4F7FF;
            p.suave = 0xFFA9B2CC;
            p.rojo = 0xFFFF6B6B;
        }
        return p;
    }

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

    /** Si el tema es una de las combinaciones hechas (así no se despliega «Personalizar»). */
    private static boolean esPreset(Tema.Colores c) {
        for (Tema.Colores p : Tema.PREDETERMINADOS) if (mismos(c, p)) return true;
        return false;
    }

    private void elegirParte(int cual) {
        parte = cual;
        refrescar();
    }

    /** Vuelve a pintar todo según los colores que se están editando (sin armar la pantalla de nuevo). */
    private void refrescar() {
        float[] h = hsv[parte];
        moviendo = true;
        barraTono.setProgress(Math.round(h[0]));
        barraSaturacion.setProgress(Math.round(h[1] * 100));
        barraBrillo.setProgress(Math.round(h[2] * 100));
        moviendo = false;
        rueda.invalidate();

        Tema.Colores c = colores();
        detalleActual = c.detalle;
        if (c.detalle != tintado) {
            // cambió el color de detalles: se tiñen las barritas y el botón Aplicar
            tintado = c.detalle;
            ColorStateList tinta = ColorStateList.valueOf(c.detalle);
            for (SeekBar b : barritas) {
                b.setProgressTintList(tinta);
                b.setThumbTintList(tinta);
            }
            botonAplicar.setBackground(Tema.forma(c.detalle, 0, 12, a));
            botonAplicar.setTextColor(sobre(c.detalle));
        }

        // las 4 partes: la elegida se llena con el color de detalles
        for (int i = 0; i < 4; i++) {
            boolean elegida = i == parte;
            pestanas[i].setBackground(Tema.forma(elegida ? c.detalle : pal.fondo, elegida ? c.detalle : pal.borde, 12, a));
            pestanas[i].setTextColor(elegida ? sobre(c.detalle) : pal.texto);
            // un puntito con el color de cada parte, así se ven los 4 colores de un vistazo
            int colorParte = Color.HSVToColor(hsv[i]);
            if (elegida && Tema.contraste(colorParte, c.detalle) < 1.5) colorParte = sobre(c.detalle);
            android.text.SpannableString rotulo = new android.text.SpannableString("● " + nombresPartes[i]);
            rotulo.setSpan(new android.text.style.ForegroundColorSpan(colorParte), 0, 1, android.text.Spannable.SPAN_EXCLUSIVE_EXCLUSIVE);
            pestanas[i].setText(rotulo);
            pestanas[i].setTypeface(Typeface.create("sans-serif-medium", elegida ? Typeface.BOLD : Typeface.NORMAL));
        }

        // las combinaciones hechas: la que coincide con lo que se ve queda marcada
        for (int i = 0; i < muestrasHechas.length; i++) {
            boolean elegida = mismos(c, Tema.PREDETERMINADOS[i]);
            muestrasHechas[i].elegido = elegida;
            tarjetasHechas[i].invalidate();
            nombresHechas[i].setTextColor(elegida ? pal.texto : pal.suave);
            nombresHechas[i].setTypeface(Typeface.create("sans-serif-medium", elegida ? Typeface.BOLD : Typeface.NORMAL));
        }

        for (int i = 0; i < muestrasMas.size(); i++) {
            boolean elegida = parecidos(c, muestrasMas.get(i).c);
            muestrasMas.get(i).elegido = elegida;
            tarjetasMas.get(i).invalidate();
            nombresMas.get(i).setTextColor(elegida ? pal.texto : pal.suave);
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
        muestraBoton.setTextColor(sobre(c.detalle));
        avisoContraste.setVisibility(Tema.contraste(c.fondo, c.letras) < 3 ? View.VISIBLE : View.GONE);
    }

    /** Chip de opción: lleno con el color de detalles si está elegido; si no, con el fondo de la ventana. */
    private void pintarChip(TextView chip, boolean elegido) {
        chip.setBackground(Tema.forma(elegido ? detalleActual : pal.fondo, elegido ? detalleActual : pal.borde, 10, a));
        chip.setTextColor(elegido ? sobre(detalleActual) : pal.suave);
        chip.setTypeface(Typeface.create("sans-serif-medium", elegido ? Typeface.BOLD : Typeface.NORMAL));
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
            pincel.setColor(detalleActual);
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
                    menuCuadrito(n);
                    return true;
                });
            }
        }
    }

    /** Lo que se puede hacer con un cuadrito ya guardado: volver a guardar ahí o borrarlo. */
    private void menuCuadrito(final int n) {
        final Dialog menu = new Dialog(a);
        menu.requestWindowFeature(Window.FEATURE_NO_TITLE);
        LinearLayout l = new LinearLayout(a);
        l.setOrientation(LinearLayout.VERTICAL);
        l.setPadding(dp(16), dp(16), dp(16), dp(16));
        l.addView(texto(t("Cuadrito {0}", n + 1), 16, true));
        LinearLayout.LayoutParams lpGuardar = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpGuardar.topMargin = dp(10);
        l.addView(botonForma(t("Guardar acá lo que estoy viendo"), pal.fondo, pal.borde, pal.texto, 12, () -> {
            menu.dismiss();
            guardar(n);
        }), lpGuardar);
        LinearLayout.LayoutParams lpBorrar = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpBorrar.topMargin = dp(8);
        l.addView(botonForma(t("Borrar"), pal.fondo, pal.borde, pal.rojo, 12, () -> {
            menu.dismiss();
            Tema.guardarPropio(a, n, null);
            pintarPropios();
        }), lpBorrar);
        Window w = menu.getWindow();
        w.setBackgroundDrawable(Tema.forma(pal.tarjeta, pal.borde, 20, a));
        DisplayMetrics m = a.getResources().getDisplayMetrics();
        w.setLayout(Math.min(m.widthPixels - dp(48), dp(320)), ViewGroup.LayoutParams.WRAP_CONTENT);
        menu.setContentView(l);
        menu.show();
    }

    private void guardar(int n) {
        Tema.guardarPropio(a, n, colores());
        pintarPropios();
        Toast.makeText(a, t("Guardado en el cuadrito {0}.", n + 1), Toast.LENGTH_SHORT).show();
    }

    private LinearLayout.LayoutParams lpCuadrito() {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, dp(56), 1f);
        lp.setMargins(dp(4), dp(6), dp(4), dp(2));
        return lp;
    }

    private LinearLayout.LayoutParams lpColumna() {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
        lp.setMargins(dp(3), dp(6), dp(3), dp(2));
        return lp;
    }

    /** Dibujo de un cuadrito: el fondo, una franja con el color de detalles y «Aa» con las letras. Si está elegido, borde de detalles. */
    private final class Muestra extends android.graphics.drawable.Drawable {
        private final Tema.Colores c;
        private final Paint pincel = new Paint(Paint.ANTI_ALIAS_FLAG);
        boolean elegido;

        Muestra(Tema.Colores c) {
            this.c = c;
        }

        @Override
        public void draw(Canvas lienzo) {
            android.graphics.Rect r = getBounds();
            float radio = dp(10);
            pincel.setStyle(Paint.Style.FILL);
            pincel.setColor(c.fondo);
            lienzo.drawRoundRect(r.left, r.top, r.right, r.bottom, radio, radio, pincel);
            pincel.setColor(c.detalle);
            float alto = r.height() * 0.28f;
            lienzo.drawRoundRect(r.left + dp(6), r.bottom - alto - dp(6), r.right - dp(6), r.bottom - dp(6), dp(5), dp(5), pincel);
            pincel.setColor(c.letras);
            pincel.setTextSize(dp(15));
            pincel.setTypeface(Typeface.create("sans-serif-medium", Typeface.BOLD));
            pincel.setTextAlign(Paint.Align.CENTER);
            lienzo.drawText("Aa", r.exactCenterX(), r.top + r.height() * 0.48f, pincel);
            pincel.setStyle(Paint.Style.STROKE);
            if (elegido) {
                pincel.setStrokeWidth(dp(2));
                pincel.setColor(detalleActual);
                lienzo.drawRoundRect(r.left + dp(1), r.top + dp(1), r.right - dp(1), r.bottom - dp(1), radio, radio, pincel);
            } else {
                pincel.setStrokeWidth(dp(1));
                pincel.setColor(0x55888888);
                lienzo.drawRoundRect(r.left + 1, r.top + 1, r.right - 1, r.bottom - 1, radio, radio, pincel);
            }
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

    private SeekBar barra(LinearLayout padre, String nombre, int maximo) {
        padre.addView(etiqueta(nombre));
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
        padre.addView(b, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(36)));
        return b;
    }

    /** Botón con forma propia (sin el gris de Material), sin mayúsculas, de 44 dp de alto como mínimo. */
    private Button botonForma(String s, int fondo, int borde, int color, int radioDp, Runnable alTocar) {
        Button b = new Button(a);
        b.setText(s);
        b.setAllCaps(false);
        b.setTextSize(14);
        b.setTextColor(color);
        b.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        b.setStateListAnimator(null);
        b.setMinHeight(dp(44));
        b.setPadding(dp(12), dp(8), dp(12), dp(8));
        b.setBackground(Tema.forma(fondo, borde, radioDp, a));
        b.setOnClickListener(v -> alTocar.run());
        return b;
    }

    /** Opción en forma de chip (acabado o diseño): una sola línea, que no se corta. */
    private TextView chip(String s, Runnable alTocar) {
        TextView chip = new TextView(a);
        chip.setText(s);
        chip.setGravity(Gravity.CENTER);
        chip.setTextSize(14);
        chip.setSingleLine(true);
        chip.setEllipsize(TextUtils.TruncateAt.END);
        chip.setMinHeight(dp(40));
        chip.setPadding(dp(4), 0, dp(4), 0);
        chip.setOnClickListener(v -> alTocar.run());
        return chip;
    }

    private LinearLayout fila() {
        LinearLayout f = new LinearLayout(a);
        f.setOrientation(LinearLayout.HORIZONTAL);
        // sin alinear por la línea del texto: un botón de dos renglones no queda corrido ni cortado
        f.setBaselineAligned(false);
        return f;
    }

    /** Un lugar de una fila que se reparte en partes iguales. */
    private LinearLayout.LayoutParams lpFila() {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
        lp.setMargins(dp(3), dp(6), dp(3), 0);
        return lp;
    }

    /** Color de letra sobre un color: blanco o casi negro, según cuál se lea mejor. */
    private static int sobre(int color) {
        return Tema.luminancia(color) < 0.5 ? Color.WHITE : 0xFF111111;
    }

    private TextView subtitulo(String s) {
        TextView t = texto(s, 16, true);
        t.setPadding(0, dp(18), 0, dp(4));
        return t;
    }

    private TextView etiqueta(String s) {
        TextView t = texto(s, 14, true);
        t.setPadding(0, dp(12), 0, 0);
        return t;
    }

    private TextView texto(String s, int tamano, boolean fuerte) {
        TextView t = new TextView(a);
        t.setText(s);
        t.setTextSize(tamano);
        t.setTextColor(fuerte ? pal.texto : pal.suave);
        if (fuerte) t.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        t.setPadding(0, dp(4), 0, 0);
        return t;
    }

    private int dp(int n) {
        return (int) (n * densidad + 0.5f);
    }
}
