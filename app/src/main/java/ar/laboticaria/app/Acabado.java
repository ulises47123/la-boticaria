package ar.laboticaria.app;

import android.graphics.Bitmap;
import android.graphics.BitmapShader;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.ColorFilter;
import android.graphics.LinearGradient;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.PixelFormat;
import android.graphics.RadialGradient;
import android.graphics.Rect;
import android.graphics.RectF;
import android.graphics.Shader;
import android.graphics.drawable.Drawable;
import android.widget.TextView;

import java.util.Random;

/**
 * Acabados de los colores (pedido de Terius): neón, metálico, madera, mate y pelaje.
 * Se dibujan con cuentas (sin imágenes), así la app no pesa más.
 */
final class Acabado extends Drawable {
    static final String[] CODIGOS = {"normal", "neon", "metal", "madera", "mate", "pelaje"};
    static final String[] NOMBRES = {"Normal", "Neón", "Metálico", "Madera", "Mate", "Pelaje"};

    private final int color, borde;
    private final String tipo;
    private final float radio, densidad;
    private final Paint pincel = new Paint(Paint.ANTI_ALIAS_FLAG);
    private Bitmap textura; // se dibuja una vez por tamaño
    private int anchoTextura = -1, altoTextura = -1;

    /** radio en px (0 = rectángulo). borde: color del borde o 0. */
    Acabado(int color, String tipo, float radio, int borde, float densidad) {
        this.color = color;
        this.tipo = tipo == null ? "normal" : tipo;
        this.radio = radio;
        this.borde = borde;
        this.densidad = densidad;
    }

    static boolean valido(String s) {
        for (String c : CODIGOS) if (c.equals(s)) return true;
        return false;
    }

    /** El neón necesita dibujar la sombra en software. */
    boolean necesitaSoftware() {
        return "neon".equals(tipo);
    }

    @Override
    public void draw(Canvas lienzo) {
        Rect r = getBounds();
        if (r.isEmpty()) return;
        if (textura == null || anchoTextura != r.width() || altoTextura != r.height()) {
            textura = Bitmap.createBitmap(r.width(), r.height(), Bitmap.Config.ARGB_8888);
            anchoTextura = r.width();
            altoTextura = r.height();
            dibujar(new Canvas(textura), r.width(), r.height());
        }
        lienzo.drawBitmap(textura, r.left, r.top, null);
    }

    private void dibujar(Canvas c, int ancho, int alto) {
        float g = "neon".equals(tipo) && radio > 0 ? 5 * densidad : 0; // margen para el resplandor
        RectF caja = new RectF(g, g, ancho - g, alto - g);
        Path forma = new Path();
        forma.addRoundRect(caja, radio, radio, Path.Direction.CW);

        pincel.reset();
        pincel.setAntiAlias(true);
        if ("neon".equals(tipo) && radio > 0) {
            // resplandor alrededor (los botones)
            pincel.setColor(color);
            pincel.setShadowLayer(g, 0, 0, Tema.mezclar(color, Color.WHITE, 0.25f));
            c.drawPath(forma, pincel);
            pincel.clearShadowLayer();
        }

        c.save();
        c.clipPath(forma);
        Random azar = new Random(color * 31L + tipo.hashCode());
        switch (tipo) {
            case "neon": {
                c.drawColor(color);
                float cx = ancho / 2f, cy = alto / 2f;
                float rr = (float) Math.hypot(cx, cy);
                if (radio > 0) {
                    pincel.setShader(new RadialGradient(cx, cy, rr, 0x55FFFFFF, 0x00FFFFFF, Shader.TileMode.CLAMP));
                } else {
                    // fondo: el color brilla desde los bordes de la pantalla
                    int brillo = Tema.mezclar(saturar(color), Color.WHITE, 0.15f);
                    pincel.setShader(new RadialGradient(cx, cy, rr, new int[]{0x00000000, 0x00000000, (brillo & 0xFFFFFF) | 0x99000000},
                            new float[]{0f, 0.55f, 1f}, Shader.TileMode.CLAMP));
                }
                c.drawRect(0, 0, ancho, alto, pincel);
                pincel.setShader(null);
                break;
            }
            case "metal": {
                int claro = Tema.mezclar(color, Color.WHITE, 0.45f), oscuro = Tema.mezclar(color, Color.BLACK, 0.3f);
                pincel.setShader(new LinearGradient(0, 0, ancho, alto,
                        new int[]{claro, color, oscuro, Tema.mezclar(color, Color.WHITE, 0.3f), color, oscuro},
                        new float[]{0f, 0.25f, 0.45f, 0.6f, 0.8f, 1f}, Shader.TileMode.CLAMP));
                c.drawRect(0, 0, ancho, alto, pincel);
                pincel.setShader(null);
                // cepillado: rayitas horizontales finas
                pincel.setStrokeWidth(Math.max(1, densidad * 0.6f));
                for (float y = 0; y < alto; y += densidad * 1.5f) {
                    pincel.setColor(azar.nextBoolean() ? 0x14FFFFFF : 0x12000000);
                    c.drawLine(0, y, ancho, y, pincel);
                }
                break;
            }
            case "madera": {
                c.drawColor(color);
                pincel.setStyle(Paint.Style.STROKE);
                int vetas = Math.max(6, (int) (alto / (5 * densidad)));
                float paso = (float) alto / vetas;
                for (int i = 0; i < vetas * 2; i++) {
                    float y0 = i * paso / 2f + azar.nextFloat() * paso;
                    float amplitud = paso * (0.2f + azar.nextFloat() * 0.6f);
                    float onda = ancho / (1.5f + azar.nextFloat() * 3);
                    float fase = azar.nextFloat() * 6.28f;
                    Path veta = new Path();
                    veta.moveTo(0, y0);
                    for (float x = 0; x <= ancho; x += 4 * densidad) {
                        veta.lineTo(x, y0 + (float) Math.sin(x / onda * 6.28f + fase) * amplitud);
                    }
                    pincel.setStrokeWidth(densidad * (0.5f + azar.nextFloat() * 1.6f));
                    pincel.setColor(azar.nextInt(3) == 0 ? 0x22FFFFFF : 0x30000000 + (azar.nextInt(0x20) << 24));
                    c.drawPath(veta, pincel);
                }
                pincel.setStyle(Paint.Style.FILL);
                // algún nudo
                for (int i = 0; i < Math.max(1, ancho * alto / (90000 * densidad * densidad)); i++) {
                    float x = azar.nextFloat() * ancho, y = azar.nextFloat() * alto;
                    pincel.setShader(new RadialGradient(x, y, 7 * densidad, 0x50000000, 0x00000000, Shader.TileMode.CLAMP));
                    c.drawOval(x - 9 * densidad, y - 5 * densidad, x + 9 * densidad, y + 5 * densidad, pincel);
                }
                pincel.setShader(null);
                break;
            }
            case "mate":
                c.drawColor(mate(color));
                break;
            case "pelaje": {
                c.drawColor(color);
                pincel.setStyle(Paint.Style.STROKE);
                pincel.setStrokeCap(Paint.Cap.ROUND);
                int pelos = (int) Math.min(9000, ancho * alto / (5 * densidad * densidad));
                int claro = Tema.mezclar(color, Color.WHITE, 0.3f), oscuro = Tema.mezclar(color, Color.BLACK, 0.3f);
                for (int i = 0; i < pelos; i++) {
                    float x = azar.nextFloat() * ancho, y = azar.nextFloat() * alto;
                    double angulo = Math.toRadians(70 + azar.nextFloat() * 40); // casi todos para abajo, como peinado
                    float largo = densidad * (3 + azar.nextFloat() * 5);
                    pincel.setStrokeWidth(densidad * (0.4f + azar.nextFloat() * 0.6f));
                    pincel.setColor(((azar.nextBoolean() ? claro : oscuro) & 0xFFFFFF) | (0x50 + azar.nextInt(0x50)) << 24);
                    c.drawLine(x, y, x + (float) Math.cos(angulo) * largo, y + (float) Math.sin(angulo) * largo, pincel);
                }
                pincel.setStyle(Paint.Style.FILL);
                break;
            }
            default:
                c.drawColor(color);
        }
        c.restore();

        if (borde != 0) {
            pincel.reset();
            pincel.setAntiAlias(true);
            pincel.setStyle(Paint.Style.STROKE);
            pincel.setStrokeWidth(Math.max(1, densidad));
            pincel.setColor(borde);
            RectF b = new RectF(caja);
            b.inset(densidad / 2, densidad / 2);
            c.drawRoundRect(b, radio, radio, pincel);
        } else if ("neon".equals(tipo) && radio > 0) {
            pincel.reset();
            pincel.setAntiAlias(true);
            pincel.setStyle(Paint.Style.STROKE);
            pincel.setStrokeWidth(densidad * 1.5f);
            pincel.setColor(Tema.mezclar(color, Color.WHITE, 0.55f));
            RectF b = new RectF(caja);
            b.inset(densidad, densidad);
            c.drawRoundRect(b, radio, radio, pincel);
        }
    }

    // ---------- letras ----------

    /** Le pone el acabado a un texto. Las texturas solo van en títulos, para que lo chico se lea. */
    static void texto(TextView t, int color, String tipo, boolean titulo, float densidad) {
        t.getPaint().setShader(null);
        t.setShadowLayer(0, 0, 0, 0);
        t.setTextColor(color);
        if (tipo == null) return;
        switch (tipo) {
            case "neon":
                t.setShadowLayer(titulo ? 9 * densidad : 6 * densidad, 0, 0, saturar(color));
                break;
            case "mate":
                t.setTextColor(mate(color));
                break;
            case "metal":
                if (titulo) {
                    float a = t.getTextSize() * 1.2f;
                    t.getPaint().setShader(new LinearGradient(0, 0, 0, a,
                            new int[]{Tema.mezclar(color, Color.WHITE, 0.55f), color, Tema.mezclar(color, Color.BLACK, 0.35f), Tema.mezclar(color, Color.WHITE, 0.3f)},
                            new float[]{0f, 0.45f, 0.55f, 1f}, Shader.TileMode.MIRROR));
                }
                break;
            case "madera":
                if (titulo) {
                    int lado = (int) (64 * densidad);
                    Bitmap b = Bitmap.createBitmap(lado, lado, Bitmap.Config.ARGB_8888);
                    Acabado veta = new Acabado(color, "madera", 0, 0, densidad);
                    veta.setBounds(0, 0, lado, lado);
                    veta.draw(new Canvas(b));
                    t.getPaint().setShader(new BitmapShader(b, Shader.TileMode.REPEAT, Shader.TileMode.REPEAT));
                }
                break;
            case "pelaje":
                if (titulo) t.setShadowLayer(2.5f * densidad, 0, densidad, Tema.mezclar(color, Color.BLACK, 0.35f) & 0xFFFFFF | 0xCC000000);
                break;
            default:
                break;
        }
        t.invalidate();
    }

    // ---------- cuentas ----------

    static int mate(int c) {
        float[] h = new float[3];
        Color.colorToHSV(c, h);
        h[1] *= 0.75f;
        h[2] = h[2] * 0.92f + 0.03f;
        return Color.HSVToColor(h);
    }

    static int saturar(int c) {
        float[] h = new float[3];
        Color.colorToHSV(c, h);
        h[1] = Math.min(1, h[1] * 1.2f + 0.1f);
        h[2] = Math.min(1, h[2] + 0.15f);
        return Color.HSVToColor(h);
    }

    @Override
    public void setAlpha(int alfa) {
    }

    @Override
    public void setColorFilter(ColorFilter filtro) {
    }

    @Override
    public int getOpacity() {
        return PixelFormat.TRANSLUCENT;
    }
}
