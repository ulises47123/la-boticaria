package ar.laboticaria.app;

import android.app.Activity;
import android.app.Dialog;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Matrix;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.RectF;
import android.graphics.Typeface;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.ScaleGestureDetector;
import android.view.View;
import android.view.ViewGroup;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.TextView;

import static ar.laboticaria.app.Idioma.t;

/**
 * Elegir qué parte de la foto va arriba, como la foto de perfil de WhatsApp: se ve un círculo,
 * la foto se mueve con un dedo y se agranda o achica con dos. «Listo» entrega el círculo recortado.
 */
final class RecorteFoto {
    interface AlTerminar {
        void listo(Bitmap recorte);
    }

    private final Activity a;
    private final Bitmap foto;
    private final AlTerminar alTerminar;

    RecorteFoto(Activity a, Bitmap foto, AlTerminar alTerminar) {
        this.a = a;
        this.foto = foto;
        this.alTerminar = alTerminar;
    }

    void mostrar() {
        final Dialog ventana = new Dialog(a, android.R.style.Theme_Black_NoTitleBar_Fullscreen);
        FrameLayout raiz = new FrameLayout(a);
        raiz.setBackgroundColor(Color.BLACK);
        final Lienzo lienzo = new Lienzo();
        raiz.addView(lienzo, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        TextView ayuda = new TextView(a);
        ayuda.setText(t("Mové y agrandá la foto con los dedos"));
        ayuda.setTextColor(0xDDFFFFFF);
        ayuda.setTextSize(15);
        ayuda.setGravity(Gravity.CENTER);
        ayuda.setPadding(dp(16), dp(24), dp(16), dp(16));
        raiz.addView(ayuda, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, Gravity.TOP));

        LinearLayout abajo = new LinearLayout(a);
        abajo.setBackgroundColor(0xCC000000);
        abajo.addView(boton(t("Cancelar"), v -> ventana.dismiss()), new LinearLayout.LayoutParams(0, dp(60), 1f));
        abajo.addView(boton(t("Listo"), v -> {
            Bitmap r = lienzo.recortar(512);
            ventana.dismiss();
            alTerminar.listo(r);
        }), new LinearLayout.LayoutParams(0, dp(60), 1f));
        raiz.addView(abajo, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, Gravity.BOTTOM));

        ventana.setContentView(raiz);
        ventana.show();
    }

    private TextView boton(String s, View.OnClickListener alTocar) {
        TextView b = new TextView(a);
        b.setText(s);
        b.setTextColor(Color.WHITE);
        b.setTextSize(17);
        b.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        b.setGravity(Gravity.CENTER);
        b.setOnClickListener(alTocar);
        b.setBackgroundResource(android.R.drawable.list_selector_background);
        return b;
    }

    private int dp(int n) {
        return (int) (n * a.getResources().getDisplayMetrics().density + 0.5f);
    }

    /** La foto con el círculo encima. */
    private final class Lienzo extends View {
        private final Matrix matriz = new Matrix();
        private final Paint pincel = new Paint(Paint.FILTER_BITMAP_FLAG | Paint.ANTI_ALIAS_FLAG);
        private final Paint sombra = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Paint aro = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final ScaleGestureDetector pinza;
        private float ultimoX, ultimoY;
        private boolean listo;
        private float minimo = 1f;

        Lienzo() {
            super(a);
            sombra.setColor(0xAA000000);
            aro.setStyle(Paint.Style.STROKE);
            aro.setColor(Color.WHITE);
            aro.setStrokeWidth(dp(2));
            pinza = new ScaleGestureDetector(a, new ScaleGestureDetector.SimpleOnScaleGestureListener() {
                @Override
                public boolean onScale(ScaleGestureDetector d) {
                    float actual = escala();
                    float f = d.getScaleFactor();
                    if (actual * f < minimo) f = minimo / actual;
                    if (actual * f > minimo * 8) f = minimo * 8 / actual;
                    matriz.postScale(f, f, d.getFocusX(), d.getFocusY());
                    acomodar();
                    invalidate();
                    return true;
                }
            });
        }

        /** El círculo: centrado, casi tan ancho como la pantalla. */
        private RectF circulo() {
            float lado = Math.min(getWidth(), getHeight()) * 0.82f;
            float cx = getWidth() / 2f, cy = getHeight() / 2f;
            return new RectF(cx - lado / 2, cy - lado / 2, cx + lado / 2, cy + lado / 2);
        }

        private float escala() {
            float[] v = new float[9];
            matriz.getValues(v);
            return v[Matrix.MSCALE_X];
        }

        /** Que la foto siempre tape todo el círculo. */
        private void acomodar() {
            RectF c = circulo();
            RectF f = new RectF(0, 0, foto.getWidth(), foto.getHeight());
            matriz.mapRect(f);
            float dx = 0, dy = 0;
            if (f.left > c.left) dx = c.left - f.left;
            if (f.right < c.right) dx = c.right - f.right;
            if (f.top > c.top) dy = c.top - f.top;
            if (f.bottom < c.bottom) dy = c.bottom - f.bottom;
            matriz.postTranslate(dx, dy);
        }

        @Override
        protected void onDraw(Canvas lienzo) {
            RectF c = circulo();
            if (!listo && getWidth() > 0) {
                // al empezar: la foto centrada, tapando justo el círculo
                minimo = Math.max(c.width() / foto.getWidth(), c.height() / foto.getHeight());
                matriz.setScale(minimo, minimo);
                matriz.postTranslate(c.centerX() - foto.getWidth() * minimo / 2, c.centerY() - foto.getHeight() * minimo / 2);
                listo = true;
            }
            lienzo.drawBitmap(foto, matriz, pincel);
            Path afuera = new Path();
            afuera.setFillType(Path.FillType.EVEN_ODD);
            afuera.addRect(0, 0, getWidth(), getHeight(), Path.Direction.CW);
            afuera.addOval(c, Path.Direction.CW);
            lienzo.drawPath(afuera, sombra);
            lienzo.drawOval(c, aro);
        }

        @Override
        public boolean onTouchEvent(MotionEvent e) {
            pinza.onTouchEvent(e);
            switch (e.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    ultimoX = e.getX();
                    ultimoY = e.getY();
                    break;
                case MotionEvent.ACTION_POINTER_UP:
                case MotionEvent.ACTION_POINTER_DOWN:
                    // al sumar o sacar un dedo se toma de nuevo el punto, para que la foto no salte
                    int queda = e.getActionMasked() == MotionEvent.ACTION_POINTER_UP && e.getActionIndex() == 0 ? 1 : 0;
                    ultimoX = e.getX(queda);
                    ultimoY = e.getY(queda);
                    break;
                case MotionEvent.ACTION_MOVE:
                    if (!pinza.isInProgress() && e.getPointerCount() == 1) {
                        matriz.postTranslate(e.getX() - ultimoX, e.getY() - ultimoY);
                        acomodar();
                        invalidate();
                    }
                    ultimoX = e.getX();
                    ultimoY = e.getY();
                    break;
                case MotionEvent.ACTION_UP:
                    performClick();
                    break;
                default:
                    break;
            }
            return true;
        }

        @Override
        public boolean performClick() {
            return super.performClick();
        }

        /** Lo que está dentro del círculo, en un cuadrado de «lado» px. */
        Bitmap recortar(int lado) {
            RectF c = circulo();
            Bitmap salida = Bitmap.createBitmap(lado, lado, Bitmap.Config.ARGB_8888);
            Canvas lienzo = new Canvas(salida);
            Matrix m = new Matrix(matriz);
            m.postTranslate(-c.left, -c.top);
            m.postScale(lado / c.width(), lado / c.height());
            lienzo.drawBitmap(foto, m, pincel);
            return salida;
        }
    }
}
