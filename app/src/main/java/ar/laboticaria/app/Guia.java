package ar.laboticaria.app;

import static ar.laboticaria.app.Idioma.t;

import android.animation.ValueAnimator;
import android.app.Activity;
import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.PorterDuff;
import android.graphics.PorterDuffXfermode;
import android.graphics.RectF;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.ViewParent;
import android.view.animation.DecelerateInterpolator;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

import java.util.List;

/**
 * Guía de primera vez (coach marks) sobre la pantalla principal. Oscurece todo, hace un agujero
 * redondeado con borde lima alrededor de la vista del paso y muestra una tarjeta con el texto y
 * los botones. Estilo neón: tarjeta oscura, acentos lima y cian. Todo a mano, sin XML.
 */
final class Guia {
    private static final String CLAVE_VISTA = "guia_vista";
    private static final int OSCURO = 0xD90A0C12;
    private static final int LIMA = 0xFFB4FF39;
    private static final int TINTA_LIMA = 0xFF0B1200;
    private static final int SUPERFICIE = 0xFF151926;
    private static final int BORDE = 0xFF2D3652;
    private static final int CIAN = 0xFF00E5FF;
    private static final int BLANCO = 0xFFF4F7FF;
    private static final int GRIS = 0xFFA6B2D1;

    /** Un paso: título, texto y la vista a resaltar (puede ser null: sin agujero, solo la tarjeta centrada). */
    static final class Paso {
        final String titulo, texto;
        final View objetivo;

        Paso(String titulo, String texto, View objetivo) {
            this.titulo = titulo;
            this.texto = texto;
            this.objetivo = objetivo;
        }
    }

    private final Context contexto;
    private final FrameLayout raiz;
    private final ScrollView rueda;
    private final List<Paso> pasos;
    private final boolean animado;
    private final Runnable alTerminar;
    private final float densidad;
    private final float radioHueco;

    private final Capa capa;
    private final LinearLayout tarjeta;
    private final TextView contador, titulo, texto;
    private final Button saltar, atras, siguiente;

    private RectF hueco;              // lo que se dibuja ahora (puede ser null)
    private ValueAnimator animHueco;
    private int actual = -1;
    private int ronda;                // cada paso nuevo invalida los posteos pendientes
    private boolean cerrada;
    private boolean tarjetaEntro;
    private int ultimoAncho, ultimoAlto;
    private View.OnLayoutChangeListener alCambiarTamano;

    private Guia(Activity a, FrameLayout raiz, ScrollView rueda, List<Paso> pasos, boolean animado, Runnable alTerminar) {
        this.contexto = a;
        this.raiz = raiz;
        this.rueda = rueda;
        this.pasos = pasos;
        this.animado = animado;
        this.alTerminar = alTerminar;
        this.densidad = a.getResources().getDisplayMetrics().density;
        this.radioHueco = dp(16);

        capa = new Capa(a);

        tarjeta = new LinearLayout(a);
        tarjeta.setOrientation(LinearLayout.VERTICAL);
        GradientDrawable fondoTarjeta = new GradientDrawable();
        fondoTarjeta.setColor(SUPERFICIE);
        fondoTarjeta.setCornerRadius(dp(14));
        fondoTarjeta.setStroke(dp(1), BORDE);
        tarjeta.setBackground(fondoTarjeta);
        tarjeta.setPadding(dp(20), dp(18), dp(20), dp(16));
        tarjeta.setElevation(dp(12));

        contador = new TextView(a);
        contador.setTypeface(Typeface.MONOSPACE);
        contador.setTextSize(13);
        contador.setTextColor(CIAN);
        tarjeta.addView(contador);

        titulo = new TextView(a);
        titulo.setTypeface(Typeface.DEFAULT_BOLD);
        titulo.setTextSize(19);
        titulo.setTextColor(BLANCO);
        tarjeta.addView(titulo, conMargenArriba(dp(6)));

        texto = new TextView(a);
        texto.setTextSize(15);
        texto.setTextColor(GRIS);
        texto.setLineSpacing(dp(3), 1f);
        tarjeta.addView(texto, conMargenArriba(dp(8)));

        // Fila de botones: a la izquierda «Saltar» y «Atrás», a la derecha el principal.
        LinearLayout fila = new LinearLayout(a);
        fila.setOrientation(LinearLayout.HORIZONTAL);
        fila.setGravity(Gravity.CENTER_VERTICAL);

        saltar = botonSecundario(a, t("Saltar"));
        fila.addView(saltar);

        atras = botonSecundario(a, t("Atrás"));
        LinearLayout.LayoutParams lpAtras = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpAtras.leftMargin = dp(4);
        fila.addView(atras, lpAtras);

        View espacio = new View(a);
        fila.addView(espacio, new LinearLayout.LayoutParams(0, 0, 1f));

        siguiente = new Button(a);
        siguiente.setAllCaps(false);
        siguiente.setTypeface(Typeface.DEFAULT_BOLD);
        siguiente.setTextSize(15);
        siguiente.setTextColor(TINTA_LIMA);
        siguiente.setStateListAnimator(null);
        GradientDrawable fondoBoton = new GradientDrawable();
        fondoBoton.setColor(LIMA);
        fondoBoton.setCornerRadius(dp(12));
        siguiente.setBackground(fondoBoton);
        siguiente.setPadding(dp(18), dp(10), dp(18), dp(10));
        siguiente.setMinWidth(0);
        siguiente.setMinimumWidth(0);
        fila.addView(siguiente);

        LinearLayout.LayoutParams lpFila = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpFila.topMargin = dp(18);
        tarjeta.addView(fila, lpFila);

        FrameLayout.LayoutParams lpTarjeta = new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpTarjeta.leftMargin = dp(16);
        lpTarjeta.rightMargin = dp(16);
        capa.addView(tarjeta, lpTarjeta);

        saltar.setOnClickListener(v -> cerrar());
        atras.setOnClickListener(v -> {
            if (actual > 0) mostrarPaso(actual - 1);
        });
        siguiente.setOnClickListener(v -> {
            if (actual >= pasos.size() - 1) cerrar();
            else mostrarPaso(actual + 1);
        });
    }

    /** ¿Ya se mostró la guía alguna vez? */
    static boolean yaVista(Context c) {
        return Motor.ajustes(c).getBoolean(CLAVE_VISTA, false);
    }

    static void marcarVista(Context c) {
        Motor.ajustes(c).edit().putBoolean(CLAVE_VISTA, true).apply();
    }

    /** Muestra la guía encima de todo. animado=false: sin animaciones (se respeta la opción de accesibilidad). */
    static Guia mostrar(Activity a, FrameLayout raiz, ScrollView rueda, List<Paso> pasos, boolean animado, Runnable alTerminar) {
        Guia g = new Guia(a, raiz, rueda, pasos, animado, alTerminar);
        if (pasos == null || pasos.isEmpty()) {
            // Nada que mostrar: se cuenta como vista y no se deja nada en pantalla.
            g.cerrada = true;
            marcarVista(a);
            if (alTerminar != null) alTerminar.run();
            return g;
        }
        g.empezar();
        return g;
    }

    boolean abierta() {
        return !cerrada;
    }

    /** Cierra (como «Saltar»): marca vista, saca la capa y llama alTerminar. Seguro de llamar dos veces. */
    void cerrar() {
        if (cerrada) return;
        cerrada = true;
        marcarVista(contexto);
        ronda++;
        if (animHueco != null) animHueco.cancel();
        raiz.removeOnLayoutChangeListener(alCambiarTamano);
        Runnable quitar = () -> {
            if (capa.getParent() == raiz) raiz.removeView(capa);
            if (alTerminar != null) alTerminar.run();
        };
        if (animado) Animar.de(capa).alpha(0f).setDuration(180).withEndAction(quitar).start();
        else quitar.run();
    }

    private void empezar() {
        raiz.addView(capa, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        if (animado) {
            capa.setAlpha(0f);
            Animar.de(capa).alpha(1f).setDuration(220).start();
            tarjeta.setAlpha(0f);
            tarjeta.setTranslationY(dp(12));
        }
        // Rotación o cambio de tamaño: se recalcula el paso actual. Si todavía no hay medidas,
        // el primer layout dispara el primer paso.
        alCambiarTamano = (v, izq, arr, der, aba, izqV, arrV, derV, abaV) -> {
            int ancho = raiz.getWidth(), alto = raiz.getHeight();
            if (ancho == ultimoAncho && alto == ultimoAlto) return;
            ultimoAncho = ancho;
            ultimoAlto = alto;
            if (ancho > 0 && alto > 0 && !cerrada) mostrarPaso(Math.max(actual, 0));
        };
        raiz.addOnLayoutChangeListener(alCambiarTamano);
        ultimoAncho = raiz.getWidth();
        ultimoAlto = raiz.getHeight();
        if (ultimoAncho > 0 && ultimoAlto > 0) mostrarPaso(0);
    }

    /** Pone textos y botones del paso, mueve la lista y, al terminar el scroll, dibuja el agujero. */
    private void mostrarPaso(int i) {
        actual = i;
        Paso p = pasos.get(i);
        int n = pasos.size();
        contador.setText(t("{0} / {1}", i + 1, n));
        titulo.setText(p.titulo);
        texto.setText(p.texto);
        saltar.setVisibility(i == n - 1 ? View.GONE : View.VISIBLE);
        atras.setVisibility(i == 0 ? View.GONE : View.VISIBLE);
        siguiente.setText(i == n - 1 ? t("¡Empezar!") : t("Siguiente"));

        final int r = ++ronda;
        desplazar(p.objetivo);
        // Se espera a que el scroll termine (smoothScrollTo tarda unos 250 ms) antes de medir.
        capa.postDelayed(() -> {
            if (r == ronda && !cerrada) colocar(p);
        }, animado ? 300 : 0);
    }

    /** Lleva el objetivo a un cuarto de la pantalla, si está dentro de la lista. */
    private void desplazar(View objetivo) {
        if (rueda == null || rueda.getChildCount() == 0 || !valido(objetivo) || !dentroDe(objetivo, rueda)) return;
        int[] loc = new int[2], locRaiz = new int[2];
        objetivo.getLocationInWindow(loc);
        raiz.getLocationInWindow(locRaiz);
        int deseado = locRaiz[1] + (int) (raiz.getHeight() * 0.25f);
        int destino = rueda.getScrollY() + (loc[1] - deseado);
        int maximo = Math.max(0, rueda.getChildAt(0).getHeight() - rueda.getHeight());
        destino = Math.max(0, Math.min(destino, maximo));
        if (destino == rueda.getScrollY()) return;
        if (animado) rueda.smoothScrollTo(rueda.getScrollX(), destino);
        else rueda.scrollTo(rueda.getScrollX(), destino);
    }

    /** Mide el objetivo (ya desplazado), dibuja el agujero y ubica la tarjeta. */
    private void colocar(Paso p) {
        int ancho = capa.getWidth(), alto = capa.getHeight();
        if (ancho == 0 || alto == 0) return;

        RectF nuevo = null;
        if (valido(p.objetivo)) {
            int[] o = new int[2], l = new int[2];
            capa.getLocationInWindow(o);
            p.objetivo.getLocationInWindow(l);
            float pad = dp(8);
            float izq = l[0] - o[0] - pad, arr = l[1] - o[1] - pad;
            nuevo = new RectF(izq, arr, izq + p.objetivo.getWidth() + 2 * pad, arr + p.objetivo.getHeight() + 2 * pad);
        }
        animarHueco(nuevo);

        if (animado && !tarjetaEntro) {
            tarjetaEntro = true;
            Animar.de(tarjeta).alpha(1f).translationY(0f).setDuration(260).start();
        }

        // Debajo del agujero si está en la mitad de arriba de la pantalla; si no, encima.
        int margen = dp(16);
        tarjeta.measure(View.MeasureSpec.makeMeasureSpec(ancho - 2 * margen, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED));
        int altoTarjeta = tarjeta.getMeasuredHeight();
        int arriba;
        if (nuevo == null) arriba = (alto - altoTarjeta) / 2;
        else if (nuevo.centerY() < alto / 2f) arriba = Math.round(nuevo.bottom) + margen;
        else arriba = Math.round(nuevo.top) - margen - altoTarjeta;
        arriba = Math.max(margen, Math.min(arriba, alto - altoTarjeta - margen));
        FrameLayout.LayoutParams lp = (FrameLayout.LayoutParams) tarjeta.getLayoutParams();
        if (lp.topMargin != arriba) {
            lp.topMargin = arriba;
            tarjeta.setLayoutParams(lp);
        }
    }

    /** Anima el agujero desde el rectángulo anterior hasta el nuevo (o lo pone de una si no hay animación). */
    private void animarHueco(RectF nuevo) {
        if (animHueco != null) {
            animHueco.cancel();
            animHueco = null;
        }
        if (!animado || hueco == null || nuevo == null) {
            hueco = nuevo;
            capa.invalidate();
            return;
        }
        final RectF desde = new RectF(hueco);
        final RectF hasta = nuevo;
        hueco = new RectF(desde);
        ValueAnimator va = ValueAnimator.ofFloat(0f, 1f);
        va.setDuration(280);
        va.setInterpolator(new DecelerateInterpolator());
        va.addUpdateListener(an -> {
            float f = (float) an.getAnimatedValue();
            hueco.set(desde.left + (hasta.left - desde.left) * f,
                    desde.top + (hasta.top - desde.top) * f,
                    desde.right + (hasta.right - desde.right) * f,
                    desde.bottom + (hasta.bottom - desde.bottom) * f);
            capa.invalidate();
        });
        va.start();
        animHueco = va;
    }

    /** La vista existe, es visible y tiene tamaño: se puede medir. */
    private static boolean valido(View v) {
        if (v == null || !v.isAttachedToWindow() || v.getWidth() == 0 || v.getHeight() == 0) return false;
        for (View x = v; x != null; ) {
            if (x.getVisibility() != View.VISIBLE) return false;
            ViewParent padre = x.getParent();
            x = padre instanceof View ? (View) padre : null;
        }
        return true;
    }

    private static boolean dentroDe(View v, View ancestro) {
        for (ViewParent p = v.getParent(); p != null; p = p.getParent()) {
            if (p == ancestro) return true;
        }
        return false;
    }

    private Button botonSecundario(Context c, String rotulo) {
        Button b = new Button(c);
        b.setText(rotulo);
        b.setAllCaps(false);
        b.setBackgroundColor(0x00000000);
        b.setTextSize(15);
        b.setTextColor(GRIS);
        b.setStateListAnimator(null);
        // sin el ancho mínimo de Android: con «Saltar», «Atrás» y «Siguiente» no entraba en la fila
        b.setMinWidth(0);
        b.setMinimumWidth(0);
        b.setPadding(dp(10), dp(10), dp(10), dp(10));
        return b;
    }

    private LinearLayout.LayoutParams conMargenArriba(int arriba) {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = arriba;
        return lp;
    }

    private int dp(int n) {
        return (int) (n * densidad + 0.5f);
    }

    /** Capa a pantalla completa: oscurece, recorta el agujero y consume todos los toques. */
    private final class Capa extends FrameLayout {
        private final Paint borrar = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Paint halo = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Paint halo2 = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Paint linea = new Paint(Paint.ANTI_ALIAS_FLAG);

        Capa(Context c) {
            super(c);
            setWillNotDraw(false);
            setClickable(true);
            borrar.setStyle(Paint.Style.FILL);
            borrar.setXfermode(new PorterDuffXfermode(PorterDuff.Mode.CLEAR));
            halo.setStyle(Paint.Style.STROKE);
            halo.setColor(0x28B4FF39);
            halo.setStrokeWidth(dp(12));
            halo2.setStyle(Paint.Style.STROKE);
            halo2.setColor(0x5AB4FF39);
            halo2.setStrokeWidth(dp(6));
            linea.setStyle(Paint.Style.STROKE);
            linea.setColor(LIMA);
            linea.setStrokeWidth(dp(2));
        }

        @Override
        protected void onDraw(Canvas c) {
            // Se pinta el velo en una capa aparte y se borra el agujero: así queda transparente de verdad.
            int capas = c.saveLayer(0, 0, getWidth(), getHeight(), null);
            c.drawColor(OSCURO);
            RectF h = hueco;
            if (h != null) c.drawRoundRect(h, radioHueco, radioHueco, borrar);
            c.restoreToCount(capas);
            if (h != null) {
                c.drawRoundRect(h, radioHueco, radioHueco, halo);
                c.drawRoundRect(h, radioHueco, radioHueco, halo2);
                c.drawRoundRect(h, radioHueco, radioHueco, linea);
            }
        }
    }
}
