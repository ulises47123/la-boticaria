package ar.laboticaria.app;

import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.ColorFilter;
import android.graphics.LinearGradient;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.PixelFormat;
import android.graphics.RadialGradient;
import android.graphics.Rect;
import android.graphics.Shader;
import android.graphics.drawable.Drawable;
import android.os.SystemClock;

import java.util.Random;

/**
 * Fondo con diseño (pedido de Terius): el color principal es el fondo y el secundario el del
 * diseño. Corazones flotantes, estrellas, rayas (con dirección), pelaje de gato atigrado y gato
 * calicó, que sale de una «semilla»: el mismo número da siempre el mismo calicó. Para los temas
 * neón y retro: cuadrícula synthwave (con horizonte y sol), pantalla CRT (líneas de barrido) y
 * píxeles tipo Game Boy (también salen de la semilla).
 *
 * Lo quieto se dibuja una sola vez en un bitmap; lo que se mueve (corazones y rayas) se dibuja
 * encima unas 20 veces por segundo, y se frena cuando la pantalla no se ve.
 */
final class Diseno extends Drawable implements Runnable {
    static final String[] CODIGOS = {"ninguno", "corazones", "estrellas", "rayas", "gato", "calico", "cuadricula", "crt", "pixel"};
    static final String[] NOMBRES = {"Ninguno", "Corazones", "Estrellas", "Rayas", "Gato", "Calicó", "Cuadrícula", "Pantalla CRT", "Píxeles"};
    private static final long CUADRO_MS = 50;

    private final int fondo, secundario;
    private final String acabado, tipo;
    private final int angulo;
    private final long semilla;
    private final float densidad, radio;
    private final int borde;
    private final boolean animado;
    private final Paint pincel = new Paint(Paint.ANTI_ALIAS_FLAG);
    private Bitmap quieto;
    private int anchoQuieto = -1, altoQuieto = -1;
    private boolean corriendo;
    private final long inicio = SystemClock.uptimeMillis();

    Diseno(int fondo, String acabado, int secundario, String tipo, int angulo, long semilla,
           float densidad, float radio, int borde, boolean animado) {
        this.fondo = fondo;
        this.acabado = acabado == null ? "normal" : acabado;
        this.secundario = secundario;
        this.tipo = tipo == null ? "ninguno" : tipo;
        this.angulo = angulo;
        this.semilla = semilla;
        this.densidad = densidad;
        this.radio = radio;
        this.borde = borde;
        this.animado = animado && ("corazones".equals(tipo) || "rayas".equals(tipo) || "cuadricula".equals(tipo) || "crt".equals(tipo));
    }

    static boolean valido(String s) {
        for (String c : CODIGOS) if (c.equals(s)) return true;
        return false;
    }

    // ---------- dibujo ----------

    @Override
    public void draw(Canvas lienzo) {
        Rect r = getBounds();
        if (r.isEmpty()) return;
        if (quieto == null || anchoQuieto != r.width() || altoQuieto != r.height()) {
            quieto = Bitmap.createBitmap(r.width(), r.height(), Bitmap.Config.ARGB_8888);
            anchoQuieto = r.width();
            altoQuieto = r.height();
            Canvas c = new Canvas(quieto);
            Acabado base = new Acabado(fondo, acabado, radio, 0, densidad);
            base.setBounds(0, 0, r.width(), r.height());
            base.draw(c);
            if (radio > 0) { // la muestra del selector: el diseño respeta las esquinas redondeadas
                Path forma = new Path();
                forma.addRoundRect(0, 0, r.width(), r.height(), radio, radio, Path.Direction.CW);
                c.clipPath(forma);
            }
            dibujarQuieto(c, r.width(), r.height());
            if (borde != 0) {
                Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);
                p.setStyle(Paint.Style.STROKE);
                p.setStrokeWidth(Math.max(1, densidad));
                p.setColor(borde);
                c.drawRoundRect(densidad / 2, densidad / 2, r.width() - densidad / 2, r.height() - densidad / 2, radio, radio, p);
            }
        }
        lienzo.drawBitmap(quieto, r.left, r.top, null);
        float t = (animado ? SystemClock.uptimeMillis() - inicio : 0) / 1000f;
        lienzo.save();
        lienzo.translate(r.left, r.top);
        if (radio > 0) {
            Path forma = new Path();
            forma.addRoundRect(0, 0, r.width(), r.height(), radio, radio, Path.Direction.CW);
            lienzo.clipPath(forma);
        }
        if ("corazones".equals(tipo)) corazones(lienzo, r.width(), r.height(), t);
        else if ("rayas".equals(tipo)) rayas(lienzo, r.width(), r.height(), t);
        else if ("cuadricula".equals(tipo)) cuadricula(lienzo, r.width(), r.height(), t);
        else if ("crt".equals(tipo)) barrido(lienzo, r.width(), r.height(), t);
        lienzo.restore();
        if (animado && !corriendo && isVisible()) {
            corriendo = true;
            scheduleSelf(this, SystemClock.uptimeMillis() + CUADRO_MS);
        }
    }

    /** Un cuadro de la animación. */
    @Override
    public void run() {
        corriendo = false;
        invalidateSelf();
    }

    @Override
    public boolean setVisible(boolean visible, boolean reiniciar) {
        boolean cambio = super.setVisible(visible, reiniciar);
        if (!visible) {
            unscheduleSelf(this);
            corriendo = false;
        } else if (animado) {
            invalidateSelf();
        }
        return cambio;
    }

    private void dibujarQuieto(Canvas c, int ancho, int alto) {
        switch (tipo) {
            case "estrellas":
                estrellas(c, ancho, alto);
                break;
            case "gato":
                gato(c, ancho, alto);
                break;
            case "calico":
                calico(c, ancho, alto);
                break;
            case "cuadricula":
                horizonte(c, ancho, alto);
                break;
            case "crt":
                crt(c, ancho, alto);
                break;
            case "pixel":
                pixeles(c, ancho, alto);
                break;
            default:
                break;
        }
    }

    // ---------- corazones flotantes ----------

    private void corazones(Canvas c, int ancho, int alto, float t) {
        Random azar = new Random(7);
        int cuantos = Math.max(8, (int) (ancho * alto / (densidad * densidad * 5200)));
        pincel.setStyle(Paint.Style.FILL);
        for (int i = 0; i < cuantos; i++) {
            float tam = densidad * (10 + azar.nextFloat() * 18);
            float velocidad = densidad * (10 + azar.nextFloat() * 18); // px por segundo
            float x0 = azar.nextFloat() * ancho;
            float recorrido = alto + tam * 3;
            float y = alto + tam - ((azar.nextFloat() * recorrido + t * velocidad) % recorrido);
            float x = x0 + (float) Math.sin(t * 0.8f + i) * densidad * 10;
            pincel.setColor(conAlfa(secundario, 90 + azar.nextInt(120)));
            corazon(c, x, y, tam, (float) Math.sin(t * 0.6f + i * 1.7f) * 12);
        }
    }

    private void corazon(Canvas c, float x, float y, float tam, float giro) {
        Path p = new Path();
        float s = tam / 2;
        p.moveTo(0, s * 0.9f);
        p.cubicTo(-s * 1.6f, -s * 0.2f, -s * 0.7f, -s * 1.3f, 0, -s * 0.45f);
        p.cubicTo(s * 0.7f, -s * 1.3f, s * 1.6f, -s * 0.2f, 0, s * 0.9f);
        p.close();
        c.save();
        c.translate(x, y);
        c.rotate(giro);
        c.drawPath(p, pincel);
        c.restore();
    }

    // ---------- estrellas ----------

    private void estrellas(Canvas c, int ancho, int alto) {
        Random azar = new Random(11);
        int cuantas = Math.max(12, (int) (ancho * alto / (densidad * densidad * 2600)));
        pincel.setStyle(Paint.Style.FILL);
        for (int i = 0; i < cuantas; i++) {
            float x = azar.nextFloat() * ancho, y = azar.nextFloat() * alto;
            float tam = densidad * (azar.nextInt(5) == 0 ? 14 + azar.nextFloat() * 12 : 4 + azar.nextFloat() * 7);
            pincel.setColor(conAlfa(secundario, 110 + azar.nextInt(140)));
            if (tam < densidad * 6) {
                c.drawCircle(x, y, tam / 3, pincel); // estrellitas lejanas: puntitos
                continue;
            }
            Path p = new Path();
            float giro = azar.nextFloat() * 72;
            for (int k = 0; k < 10; k++) {
                double a = Math.toRadians(giro + k * 36 - 90);
                float rr = k % 2 == 0 ? tam : tam * 0.42f;
                float px = x + (float) Math.cos(a) * rr, py = y + (float) Math.sin(a) * rr;
                if (k == 0) p.moveTo(px, py);
                else p.lineTo(px, py);
            }
            p.close();
            c.drawPath(p, pincel);
        }
    }

    // ---------- rayas (vienen desde la dirección elegida) ----------

    private void rayas(Canvas c, int ancho, int alto, float t) {
        float paso = densidad * 34, grosor = densidad * 13;
        double a = Math.toRadians(angulo);
        // las rayas son perpendiculares a la dirección y avanzan alejándose de donde vienen
        float dx = (float) Math.cos(a), dy = (float) Math.sin(a);
        float diag = (float) Math.hypot(ancho, alto);
        float corrimiento = (t * densidad * 14) % paso;
        c.save();
        c.translate(ancho / 2f, alto / 2f);
        c.rotate((float) Math.toDegrees(Math.atan2(dy, dx)));
        pincel.setStyle(Paint.Style.FILL);
        pincel.setColor(conAlfa(secundario, 200));
        // en este sistema la dirección es el eje x: las rayas se mueven hacia -x (alejándose del origen)
        for (float x = -diag / 2 - corrimiento; x < diag / 2 + paso; x += paso) {
            c.drawRect(x, -diag / 2, x + grosor, diag / 2, pincel);
        }
        c.restore();
    }

    // ---------- cuadrícula synthwave ----------

    /** Dónde queda el horizonte (fracción del alto). */
    private static final float HORIZONTE = 0.62f;

    /** Lo quieto: el resplandor del horizonte y un sol rayado, suaves para que las letras se lean. */
    private void horizonte(Canvas c, int ancho, int alto) {
        float y0 = alto * HORIZONTE;
        Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);
        // resplandor que sube desde el horizonte
        p.setShader(new LinearGradient(0, y0 - alto * 0.4f, 0, y0, conAlfa(secundario, 0), conAlfa(secundario, 55), Shader.TileMode.CLAMP));
        c.drawRect(0, y0 - alto * 0.4f, ancho, y0, p);
        // el sol: medio círculo con franjas que lo cortan abajo
        float radioSol = Math.min(ancho, alto) * 0.26f, cx = ancho / 2f;
        int arriba = Tema.mezclar(secundario, Color.WHITE, 0.3f);
        p.setShader(new LinearGradient(0, y0 - radioSol, 0, y0, conAlfa(arriba, 40), conAlfa(secundario, 35), Shader.TileMode.CLAMP));
        Path sol = new Path();
        sol.addCircle(cx, y0, radioSol, Path.Direction.CW);
        Path cortes = new Path();
        cortes.addRect(0, y0, ancho, alto, Path.Direction.CW); // solo la mitad de arriba
        float y = y0 - radioSol * 0.45f, hueco = densidad * 2; // franjas cada vez más gruesas hacia abajo
        while (y < y0) {
            cortes.addRect(0, y, ancho, y + hueco, Path.Direction.CW);
            y += hueco + densidad * 5;
            hueco += densidad * 1.2f;
        }
        sol.op(cortes, Path.Op.DIFFERENCE);
        c.drawPath(sol, p);
        p.setShader(null);
        // el piso, un poco más oscuro, y la línea del horizonte
        p.setColor(0x26000000);
        c.drawRect(0, y0, ancho, alto, p);
        p.setColor(conAlfa(secundario, 200));
        p.setStrokeWidth(Math.max(1, densidad * 1.5f));
        c.drawLine(0, y0, ancho, y0, p);
    }

    /** Lo que se mueve: las líneas del piso vienen hacia uno. */
    private void cuadricula(Canvas c, int ancho, int alto, float t) {
        float y0 = alto * HORIZONTE, cx = ancho / 2f, piso = alto - y0;
        pincel.setStyle(Paint.Style.STROKE);
        pincel.setStrokeWidth(Math.max(1, densidad));
        // líneas que salen del punto de fuga
        float paso = densidad * 46;
        int lados = (int) (ancho / (paso * 1.4f)) + 2;
        pincel.setColor(conAlfa(secundario, 120));
        for (int i = -lados; i <= lados; i++) {
            c.drawLine(cx + i * paso * 0.12f, y0, cx + i * paso * 1.4f, alto, pincel);
        }
        // líneas horizontales con perspectiva
        int filas = 9;
        float avance = (t * 0.35f) % 1f;
        for (int k = 0; k < filas; k++) {
            float d = (k + avance) / filas; // 0 en el horizonte, 1 abajo
            float y = y0 + piso * d * d;
            pincel.setColor(conAlfa(secundario, (int) (50 + 170 * d)));
            c.drawLine(0, y, ancho, y, pincel);
        }
        pincel.setStyle(Paint.Style.FILL);
    }

    // ---------- pantalla CRT ----------

    /** Líneas de barrido finas, un resplandor de fósforo en el medio y las esquinas oscuras. */
    private void crt(Canvas c, int ancho, int alto) {
        Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);
        float cx = ancho / 2f, cy = alto / 2f, rr = (float) Math.hypot(cx, cy);
        p.setShader(new RadialGradient(cx, cy, rr, conAlfa(secundario, 34), conAlfa(secundario, 0), Shader.TileMode.CLAMP));
        c.drawRect(0, 0, ancho, alto, p);
        p.setShader(null);
        float paso = Math.max(2, densidad * 3);
        p.setStrokeWidth(Math.max(1, densidad));
        p.setColor(0x38000000);
        for (float y = 0; y < alto; y += paso) c.drawLine(0, y, ancho, y, p);
        p.setColor(conAlfa(secundario, 18));
        for (float y = paso / 2; y < alto; y += paso) c.drawLine(0, y, ancho, y, p);
        p.setShader(new RadialGradient(cx, cy, rr, new int[]{0, 0, 0x70000000}, new float[]{0f, 0.6f, 1f}, Shader.TileMode.CLAMP));
        c.drawRect(0, 0, ancho, alto, p);
    }

    /** La franja de luz que baja despacio por la pantalla. */
    private void barrido(Canvas c, int ancho, int alto, float t) {
        float banda = densidad * 90, recorrido = alto + banda;
        float y = (t * densidad * 45) % recorrido - banda;
        pincel.setStyle(Paint.Style.FILL);
        pincel.setShader(new LinearGradient(0, y, 0, y + banda,
                new int[]{conAlfa(secundario, 0), conAlfa(secundario, 26), conAlfa(secundario, 0)}, null, Shader.TileMode.CLAMP));
        c.drawRect(0, y, ancho, y + banda, pincel);
        pincel.setShader(null);
    }

    // ---------- píxeles (Game Boy) ----------

    /** Bloques grandes que se juntan hacia abajo (degradé tramado), estrellitas en cruz y la grilla del LCD. */
    private void pixeles(Canvas c, int ancho, int alto) {
        Random azar = new Random(semilla * 7 + 5);
        float lado = densidad * 10;
        int columnas = (int) Math.ceil(ancho / lado), filas = (int) Math.ceil(alto / lado);
        Paint p = new Paint();
        int oscuro = Tema.mezclar(secundario, Color.BLACK, 0.18f);
        for (int f = 0; f < filas; f++) {
            float prob = (float) Math.pow(f / (float) Math.max(1, filas - 1), 1.6) * 0.8f;
            for (int k = 0; k < columnas; k++) {
                if (azar.nextFloat() >= prob) continue;
                float x = k * lado, y = f * lado;
                p.setColor(azar.nextFloat() < prob * 0.35f ? oscuro : secundario);
                c.drawRect(x, y, x + lado, y + lado, p);
            }
        }
        // estrellitas en cruz, en la mitad de arriba
        p.setColor(secundario);
        int estrellas = Math.max(3, columnas * filas / 90);
        float m = lado / 2;
        for (int i = 0; i < estrellas; i++) {
            float x = azar.nextInt(Math.max(1, columnas)) * lado, y = azar.nextInt(Math.max(1, filas / 2)) * lado;
            c.drawRect(x, y, x + m, y + m, p);
            c.drawRect(x - m, y, x, y + m, p);
            c.drawRect(x + m, y, x + lado, y + m, p);
            c.drawRect(x, y - m, x + m, y, p);
            c.drawRect(x, y + m, x + m, y + lado, p);
        }
        // la grilla de puntitos de la pantalla
        float fino = Math.max(2, densidad * 2.5f), linea = Math.max(1, densidad * 0.5f);
        p.setColor(0x10000000);
        for (float y = 0; y < alto; y += fino) c.drawRect(0, y, ancho, y + linea, p);
        for (float x = 0; x < ancho; x += fino) c.drawRect(x, 0, x + linea, alto, p);
    }

    // ---------- gato atigrado ----------

    private void gato(Canvas c, int ancho, int alto) {
        Ruido ruido = new Ruido(semilla ^ 0x5EEDL);
        int escala = 4; // se calcula en chiquito y se agranda: queda suave y es rápido
        int w = Math.max(1, ancho / escala), h = Math.max(1, alto / escala);
        int[] px = new int[w * h];
        float unidad = densidad / escala;
        int oscuro = Tema.mezclar(secundario, Color.BLACK, 0.15f);
        for (int y = 0; y < h; y++) {
            for (int x = 0; x < w; x++) {
                // rayas verticales onduladas como las de un gato común
                float nx = x / (unidad * 60f), ny = y / (unidad * 60f);
                float onda = ruido.valor(nx * 0.7f, ny * 0.7f) * 3.2f + ruido.valor(nx * 2.3f, ny * 2.3f) * 0.8f;
                float franja = (float) Math.sin((x / (unidad * 22f)) + onda * 2.4f);
                float grosor = 0.25f + ruido.valor(nx * 1.5f + 9, ny * 1.5f) * 0.35f;
                int color;
                if (franja > 1 - grosor) color = oscuro;
                else if (franja > 1 - grosor - 0.18f) color = Tema.mezclar(fondo, secundario, 0.55f);
                else color = Tema.mezclar(fondo, secundario, ruido.valor(nx * 4, ny * 4) * 0.12f);
                px[y * w + x] = color;
            }
        }
        pegar(c, px, w, h, ancho, alto);
        pelitos(c, ancho, alto, 0x30);
    }

    // ---------- gato calicó ----------

    private void calico(Canvas c, int ancho, int alto) {
        Ruido naranja = new Ruido(semilla);
        Ruido negro = new Ruido(semilla * 31 + 17);
        int escala = 4;
        int w = Math.max(1, ancho / escala), h = Math.max(1, alto / escala);
        int[] px = new int[w * h];
        float unidad = densidad / escala;
        int oscuro = Tema.mezclar(secundario, Color.BLACK, 0.78f);
        for (int y = 0; y < h; y++) {
            for (int x = 0; x < w; x++) {
                float nx = x / (unidad * 110f), ny = y / (unidad * 110f);
                float a = naranja.valor(nx, ny) * 0.75f + naranja.valor(nx * 3, ny * 3) * 0.25f;
                float b = negro.valor(nx + 50, ny) * 0.75f + negro.valor(nx * 3 + 50, ny * 3) * 0.25f;
                int color = fondo;
                if (a > 0.58f) color = a > 0.61f ? secundario : Tema.mezclar(fondo, secundario, 0.6f);
                if (b > 0.64f) color = b > 0.67f ? oscuro : Tema.mezclar(color, oscuro, 0.6f);
                px[y * w + x] = color;
            }
        }
        pegar(c, px, w, h, ancho, alto);
        pelitos(c, ancho, alto, 0x22);
    }

    private void pegar(Canvas c, int[] px, int w, int h, int ancho, int alto) {
        Bitmap chico = Bitmap.createBitmap(px, w, h, Bitmap.Config.ARGB_8888);
        Paint suave = new Paint(Paint.FILTER_BITMAP_FLAG);
        c.drawBitmap(chico, null, new Rect(0, 0, ancho, alto), suave);
        chico.recycle();
    }

    /** Pelitos finos encima, para que parezca pelaje. */
    private void pelitos(Canvas c, int ancho, int alto, int alfa) {
        Random azar = new Random(semilla + 3);
        Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);
        p.setStyle(Paint.Style.STROKE);
        p.setStrokeCap(Paint.Cap.ROUND);
        int pelos = (int) Math.min(7000, ancho * alto / (8 * densidad * densidad));
        for (int i = 0; i < pelos; i++) {
            float x = azar.nextFloat() * ancho, y = azar.nextFloat() * alto;
            double a = Math.toRadians(75 + azar.nextFloat() * 30);
            float largo = densidad * (3 + azar.nextFloat() * 4);
            p.setStrokeWidth(densidad * 0.6f);
            p.setColor((azar.nextBoolean() ? 0xFFFFFF : 0x000000) | (alfa << 24));
            c.drawLine(x, y, x + (float) Math.cos(a) * largo, y + (float) Math.sin(a) * largo, p);
        }
    }

    /** Ruido suave (value noise) que sale de una semilla: misma semilla, mismo dibujo. */
    private static final class Ruido {
        private final int[] tabla = new int[512];
        private final float[] valores = new float[256];

        Ruido(long semilla) {
            Random azar = new Random(semilla);
            int[] p = new int[256];
            for (int i = 0; i < 256; i++) {
                p[i] = i;
                valores[i] = azar.nextFloat();
            }
            for (int i = 255; i > 0; i--) {
                int j = azar.nextInt(i + 1);
                int x = p[i];
                p[i] = p[j];
                p[j] = x;
            }
            for (int i = 0; i < 512; i++) tabla[i] = p[i & 255];
        }

        float valor(float x, float y) {
            int xi = (int) Math.floor(x), yi = (int) Math.floor(y);
            float fx = x - xi, fy = y - yi;
            float u = fx * fx * (3 - 2 * fx), v = fy * fy * (3 - 2 * fy);
            float a = punto(xi, yi), b = punto(xi + 1, yi), c = punto(xi, yi + 1), d = punto(xi + 1, yi + 1);
            return (a + (b - a) * u) + ((c + (d - c) * u) - (a + (b - a) * u)) * v;
        }

        private float punto(int x, int y) {
            return valores[tabla[(tabla[x & 255] + y) & 255]];
        }
    }

    private static int conAlfa(int color, int alfa) {
        return (color & 0xFFFFFF) | (Math.max(0, Math.min(255, alfa)) << 24);
    }

    @Override
    public void setAlpha(int alfa) {
    }

    @Override
    public void setColorFilter(ColorFilter filtro) {
    }

    @Override
    public int getOpacity() {
        return radio > 0 ? PixelFormat.TRANSLUCENT : PixelFormat.OPAQUE;
    }
}
