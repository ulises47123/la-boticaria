package ar.laboticaria.app;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.BitmapShader;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.Shader;
import android.graphics.drawable.Drawable;
import android.widget.ImageView;

/**
 * La foto de arriba: redonda y con el borde dibujado ENCIMA de la foto, como un marco
 * (pedido de Terius: antes el borde quedaba por debajo y la foto lo tapaba).
 */
final class LogoRedondo extends ImageView {
    private final Paint aro = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Path circulo = new Path();
    private float grosor;
    private Drawable acabado; // si los detalles tienen acabado (neón, metal...), el aro lo usa
    private int anchoShader = -1;

    LogoRedondo(Context c) {
        super(c);
        setScaleType(ScaleType.CENTER_CROP);
        aro.setStyle(Paint.Style.STROKE);
    }

    /** grosor en px (0 = sin borde). acabado puede ser null (color liso). */
    void borde(float grosor, int color, Drawable acabado) {
        this.grosor = grosor;
        this.acabado = acabado;
        aro.setColor(color);
        aro.setShader(null);
        anchoShader = -1;
        invalidate();
    }

    @Override
    protected void onDraw(Canvas lienzo) {
        float w = getWidth(), h = getHeight();
        float r = Math.min(w, h) / 2f;
        circulo.reset();
        circulo.addCircle(w / 2f, h / 2f, r, Path.Direction.CW);
        lienzo.save();
        lienzo.clipPath(circulo);
        super.onDraw(lienzo);
        lienzo.restore();
        if (grosor <= 0) return;
        if (acabado != null && anchoShader != getWidth()) {
            Bitmap b = Bitmap.createBitmap(Math.max(1, getWidth()), Math.max(1, getHeight()), Bitmap.Config.ARGB_8888);
            acabado.setBounds(0, 0, getWidth(), getHeight());
            acabado.draw(new Canvas(b));
            aro.setShader(new BitmapShader(b, Shader.TileMode.CLAMP, Shader.TileMode.CLAMP));
            anchoShader = getWidth();
        }
        aro.setStrokeWidth(grosor);
        lienzo.drawCircle(w / 2f, h / 2f, r - grosor / 2f, aro);
    }
}
