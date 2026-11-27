package ar.laboticaria.app;

import android.animation.TimeInterpolator;
import android.os.SystemClock;
import android.view.View;
import android.view.animation.LinearInterpolator;

import java.util.WeakHashMap;

/**
 * Animaciones propias, cuadro por cuadro. Se usan en vez de view.animate() porque en muchos
 * celulares las animaciones del sistema están apagadas (opciones de desarrollador o «quitar
 * animaciones») y ahí Android las saltea: Terius no veía ninguna en la pantalla principal.
 * Se usa igual que view.animate(): Animar.de(v).alpha(1f).setDuration(200).start().
 */
final class Animar implements Runnable {
    private static final WeakHashMap<View, Animar> EN_CURSO = new WeakHashMap<>();
    private static final TimeInterpolator LINEAL = new LinearInterpolator();

    private final View v;
    private long duracion = 300, demora = 0, inicio;
    private TimeInterpolator curva = new android.view.animation.DecelerateInterpolator();
    private Runnable alTerminar;
    private boolean cancelada;
    // propiedad: [desde, hasta]; NaN = no se toca
    private float aAlfa = Float.NaN, aEscX = Float.NaN, aEscY = Float.NaN, aMovX = Float.NaN, aMovY = Float.NaN,
            aGiro = Float.NaN, aGiroY = Float.NaN;
    private float dAlfa, dEscX, dEscY, dMovX, dMovY, dGiro, dGiroY;

    private Animar(View v) {
        this.v = v;
    }

    static Animar de(View v) {
        return new Animar(v);
    }

    Animar alpha(float a) {
        aAlfa = a;
        return this;
    }

    Animar scaleX(float a) {
        aEscX = a;
        return this;
    }

    Animar scaleY(float a) {
        aEscY = a;
        return this;
    }

    Animar translationX(float a) {
        aMovX = a;
        return this;
    }

    Animar translationY(float a) {
        aMovY = a;
        return this;
    }

    Animar rotation(float a) {
        aGiro = a;
        return this;
    }

    Animar rotationY(float a) {
        aGiroY = a;
        return this;
    }

    Animar setDuration(long ms) {
        duracion = Math.max(1, ms);
        return this;
    }

    Animar setStartDelay(long ms) {
        demora = Math.max(0, ms);
        return this;
    }

    Animar setInterpolator(TimeInterpolator c) {
        curva = c == null ? LINEAL : c;
        return this;
    }

    Animar withEndAction(Runnable r) {
        alTerminar = r;
        return this;
    }

    /** Arranca; si la vista ya tenía una animación en curso, esa se corta donde está. */
    void start() {
        Animar anterior = EN_CURSO.put(v, this);
        if (anterior != null) anterior.cancelada = true;
        inicio = SystemClock.uptimeMillis() + demora;
        if (demora > 0) v.postOnAnimationDelayed(this::tomarInicio, demora);
        else tomarInicio();
    }

    /** Los valores de partida se leen recién cuando arranca (después de la demora). */
    private void tomarInicio() {
        if (cancelada) return;
        dAlfa = v.getAlpha();
        dEscX = v.getScaleX();
        dEscY = v.getScaleY();
        dMovX = v.getTranslationX();
        dMovY = v.getTranslationY();
        dGiro = v.getRotation();
        dGiroY = v.getRotationY();
        inicio = SystemClock.uptimeMillis();
        run();
    }

    @Override
    public void run() {
        if (cancelada) return;
        float f = Math.min(1f, (SystemClock.uptimeMillis() - inicio) / (float) duracion);
        float c = curva.getInterpolation(f);
        if (!Float.isNaN(aAlfa)) v.setAlpha(Math.max(0f, Math.min(1f, dAlfa + (aAlfa - dAlfa) * c)));
        if (!Float.isNaN(aEscX)) v.setScaleX(dEscX + (aEscX - dEscX) * c);
        if (!Float.isNaN(aEscY)) v.setScaleY(dEscY + (aEscY - dEscY) * c);
        if (!Float.isNaN(aMovX)) v.setTranslationX(dMovX + (aMovX - dMovX) * c);
        if (!Float.isNaN(aMovY)) v.setTranslationY(dMovY + (aMovY - dMovY) * c);
        if (!Float.isNaN(aGiro)) v.setRotation(dGiro + (aGiro - dGiro) * c);
        if (!Float.isNaN(aGiroY)) v.setRotationY(dGiroY + (aGiroY - dGiroY) * c);
        if (f < 1f) {
            v.postOnAnimation(this);
            return;
        }
        if (EN_CURSO.get(v) == this) EN_CURSO.remove(v);
        if (alTerminar != null) alTerminar.run();
    }
}
