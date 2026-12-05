package ar.laboticaria.app;

import com.termux.R; // la app unida con Termux: los recursos son de com.termux

import android.app.Activity;
import android.content.Context;
import android.content.SharedPreferences;
import android.content.res.ColorStateList;
import android.graphics.Color;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.RippleDrawable;
import android.graphics.drawable.StateListDrawable;
import android.os.Build;
import android.view.View;
import android.view.Window;

import org.json.JSONObject;

/**
 * Temas de colores (pedido de Terius): se eligen 3 colores (fondo, detalles y letras) y el resto
 * se saca de esos tres. Sin tema elegido, la app queda como siempre (incluido el modo oscuro del
 * sistema). El panel web usa las mismas cuentas, así todo combina.
 */
final class Tema {
    private Tema() {
    }

    /** Una combinación de los 3 colores. */
    static final class Colores {
        final int fondo, detalle, letras;
        /** Acabado de cada parte (fondo, detalles, letras): normal, neon, metal, madera, mate, pelaje. */
        final String[] acabados;
        /** Diseño del fondo: color secundario, cuál (ver Diseno.CODIGOS), dirección de las rayas y semilla del calicó. */
        final int secundario;
        final String diseno;
        final int angulo;
        final long semilla;

        Colores(int fondo, int detalle, int letras) {
            this(fondo, detalle, letras, null);
        }

        Colores(int fondo, int detalle, int letras, String[] acabados) {
            this(fondo, detalle, letras, acabados, Tema.mezclar(fondo | 0xFF000000, detalle | 0xFF000000, 0.35f), "ninguno", 90, 1);
        }

        Colores(int fondo, int detalle, int letras, String[] acabados, int secundario, String diseno, int angulo, long semilla) {
            this.secundario = secundario | 0xFF000000;
            this.diseno = Diseno.valido(diseno) ? diseno : "ninguno";
            this.angulo = ((angulo % 360) + 360) % 360;
            this.semilla = semilla;
            this.fondo = fondo | 0xFF000000;
            this.detalle = detalle | 0xFF000000;
            this.letras = letras | 0xFF000000;
            this.acabados = new String[]{"normal", "normal", "normal"};
            if (acabados != null) {
                for (int i = 0; i < 3 && i < acabados.length; i++) {
                    if (Acabado.valido(acabados[i])) this.acabados[i] = acabados[i];
                }
            }
        }

        boolean conAcabados() {
            for (String a : acabados) if (!"normal".equals(a)) return true;
            return false;
        }

        String guardar() {
            return hex(fondo) + "," + hex(detalle) + "," + hex(letras) + "|" + acabados[0] + "," + acabados[1] + "," + acabados[2]
                    + "|" + hex(secundario) + "," + diseno + "," + angulo + "," + semilla;
        }

        boolean conDiseno() {
            return !"ninguno".equals(diseno);
        }

        static Colores leer(String s) {
            if (s == null) return null;
            String[] partes = s.split("\\|");
            String[] p = partes[0].split(",");
            if (p.length != 3) return null;
            try {
                int f = Color.parseColor(p[0]), d = Color.parseColor(p[1]), l = Color.parseColor(p[2]);
                String[] ac = partes.length > 1 ? partes[1].split(",") : null;
                String[] di = partes.length > 2 ? partes[2].split(",") : null;
                if (di == null || di.length != 4) return new Colores(f, d, l, ac);
                return new Colores(f, d, l, ac, Color.parseColor(di[0]), di[1], Integer.parseInt(di[2]), Long.parseLong(di[3]));
            } catch (Exception e) {
                return null;
            }
        }
    }

    /**
     * Las combinaciones que ya vienen hechas. La primera es la de la app (estilo neón, desde la 1.7);
     * la verde de antes quedó como «Clásico».
     */
    static final String[] NOMBRES_PREDETERMINADOS = {"Neón", "Clásico", "Morado", "Noche", "Océano"};
    static final Colores[] PREDETERMINADOS = {
            new Colores(0x0E1017, 0xB4FF39, 0xF4F7FF),
            new Colores(0xF1F6F2, 0x2F8F57, 0x12261F),
            new Colores(0xF3EEFA, 0x7B3FBF, 0x24123A),
            new Colores(0x14101C, 0xA673F0, 0xEDE6F7),
            new Colores(0xEAF3FA, 0x1F6FB2, 0x0F2233),
    };
    /**
     * Los de «Máx»: muchos más, agrupados, inspirados en paletas conocidas de editores y terminales
     * (Dracula, Nord, Gruvbox, Catppuccin…) y en estéticas neón y retro. Todas las letras tienen
     * contraste de 4,5 o más sobre su fondo (pauta WCAG AA).
     */
    static final String[] GRUPOS_MAS = {"Oscuros", "Claros", "Neón y retro"};
    static final String[][] NOMBRES_MAS = {
            {"Dracula", "Nord", "Gruvbox", "Catppuccin", "Tokyo Night", "Rosé Pine",
                    "One Dark", "Monokai", "GitHub Dark", "Everforest", "Kanagawa", "Solarized Dark"},
            {"Solarized Light", "Catppuccin Latte", "GitHub Light", "Rosé Pine Dawn", "Gruvbox Light", "Ayu Light"},
            {"Synthwave '84", "Vaporwave", "Cyberpunk", "Matrix", "Ámbar CRT", "Game Boy", "Neón Miami", "Retro 70", "Arcade"},
    };
    static final Colores[][] MAS = {
            { // oscuros
                    tema(0x282A36, 0xBD93F9, 0xF8F8F2, "normal", "normal", "normal", 0x6272A4, "estrellas", 90, 1),
                    tema(0x2E3440, 0x88C0D0, 0xECEFF4, "mate", "normal", "normal", 0x3B4252, "ninguno", 90, 1),
                    tema(0x282828, 0xFABD2F, 0xEBDBB2, "normal", "mate", "normal", 0x32302F, "rayas", 90, 1),
                    tema(0x1E1E2E, 0xCBA6F7, 0xCDD6F4, "normal", "normal", "normal", 0x313244, "gato", 90, 7),
                    tema(0x1A1B26, 0x7AA2F7, 0xC0CAF5, "normal", "normal", "normal", 0x414868, "estrellas", 90, 1),
                    tema(0x191724, 0xEBBCBA, 0xE0DEF4, "normal", "normal", "normal", 0x524F67, "corazones", 90, 1),
                    tema(0x282C34, 0x61AFEF, 0xABB2BF, "normal", "normal", "normal", 0x3E4451, "ninguno", 90, 1),
                    tema(0x272822, 0xA6E22E, 0xF8F8F2, "normal", "normal", "normal", 0x3E3D32, "ninguno", 90, 1),
                    tema(0x0D1117, 0x2F81F7, 0xE6EDF3, "normal", "normal", "normal", 0x161B22, "ninguno", 90, 1),
                    tema(0x2D353B, 0xA7C080, 0xD3C6AA, "mate", "normal", "normal", 0x343F44, "ninguno", 90, 1),
                    tema(0x1F1F28, 0x7E9CD8, 0xDCD7BA, "normal", "normal", "normal", 0x223249, "rayas", 135, 1),
                    tema(0x002B36, 0x2AA198, 0x93A1A1, "normal", "normal", "normal", 0x073642, "ninguno", 90, 1),
            },
            { // claros
                    tema(0xFDF6E3, 0x268BD2, 0x44565D, "normal", "normal", "normal", 0xEEE8D5, "ninguno", 90, 1),
                    tema(0xEFF1F5, 0x8839EF, 0x444759, "normal", "normal", "normal", 0xDCE0E8, "gato", 90, 3),
                    tema(0xFFFFFF, 0x0969DA, 0x1F2328, "normal", "normal", "normal", 0xF6F8FA, "ninguno", 90, 1),
                    tema(0xFAF4ED, 0xB4637A, 0x575279, "normal", "normal", "normal", 0xE9D4D0, "corazones", 90, 1),
                    tema(0xFBF1C7, 0xAF3A03, 0x3C3836, "normal", "madera", "normal", 0xEBDBB2, "ninguno", 90, 1),
                    tema(0xFAFAFA, 0xF2840F, 0x464B51, "normal", "normal", "normal", 0xF0F0F0, "ninguno", 90, 1),
            },
            { // neón y retro
                    tema(0x262335, 0xFF7EDB, 0xF4EEE4, "normal", "neon", "neon", 0xF97E72, "cuadricula", 90, 1),
                    tema(0x1F0F3A, 0x01CDFE, 0xFF71CE, "normal", "neon", "normal", 0xB967FF, "cuadricula", 90, 1),
                    tema(0x0B0B12, 0xFCEE0A, 0x00F0FF, "normal", "neon", "neon", 0x1E1D0A, "rayas", 45, 1),
                    tema(0x0D0208, 0x00FF41, 0x00FF41, "normal", "neon", "neon", 0x00FF41, "crt", 90, 1),
                    tema(0x140C00, 0xFFB000, 0xFFB000, "normal", "normal", "neon", 0xFFB000, "crt", 90, 1),
                    tema(0x9BBC0F, 0x306230, 0x0F380F, "normal", "mate", "normal", 0x8BAC0F, "pixel", 90, 1989),
                    tema(0x0B0B1A, 0xFF2A6D, 0x05D9E8, "normal", "neon", "normal", 0x7A1A45, "estrellas", 90, 1),
                    tema(0xF4E4C1, 0xC8601A, 0x4A2C17, "normal", "normal", "normal", 0xEBCB8B, "rayas", 90, 1),
                    tema(0x0B0B2B, 0xFFD300, 0xFFFFFF, "normal", "neon", "normal", 0x1F1F55, "pixel", 90, 1980),
            },
    };

    private static Colores tema(int fondo, int detalle, int letras, String acFondo, String acDetalle, String acLetras,
                                int secundario, String diseno, int angulo, long semilla) {
        return new Colores(fondo, detalle, letras, new String[]{acFondo, acDetalle, acLetras}, secundario, diseno, angulo, semilla);
    }

    static final int CUADRITOS_PROPIOS = 4;

    private static SharedPreferences prefs(Context c) {
        return Motor.ajustes(c);
    }

    /** El tema elegido, o null si se usa el original (que sigue el modo claro/oscuro del sistema). */
    static Colores elegido(Context c) {
        return Colores.leer(prefs(c).getString("tema", null));
    }

    static void elegir(Context c, Colores colores) {
        SharedPreferences.Editor e = prefs(c).edit();
        if (colores == null) e.remove("tema");
        else e.putString("tema", colores.guardar());
        e.apply();
    }

    static Colores propio(Context c, int i) {
        return Colores.leer(prefs(c).getString("tema_propio_" + i, null));
    }

    static void guardarPropio(Context c, int i, Colores colores) {
        SharedPreferences.Editor e = prefs(c).edit();
        if (colores == null) e.remove("tema_propio_" + i);
        else e.putString("tema_propio_" + i, colores.guardar());
        e.apply();
    }

    /** Lo que se le pasa al panel web: {"fondo","detalle","letras"} o "" sin tema. */
    static String paraPanel(Context c) {
        Colores t = elegido(c);
        if (t == null) return "";
        try {
            return new JSONObject().put("fondo", hex(t.fondo)).put("detalle", hex(t.detalle)).put("letras", hex(t.letras))
                    .put("acabados", new JSONObject().put("fondo", t.acabados[0]).put("detalle", t.acabados[1]).put("letras", t.acabados[2]))
                    .toString();
        } catch (Exception e) {
            return "";
        }
    }

    // ---------- los colores que usa la pantalla ----------

    /** Todos los colores ya calculados. Sin tema, salen de los recursos (con su versión nocturna). */
    static final class Paleta {
        int fondo, tarjeta, borde, texto, suave, detalle, cabecera, apagar, rojo, sobreDetalle, sobreApagar;
        boolean propio;
        String acabadoFondo = "normal", acabadoDetalle = "normal", acabadoLetras = "normal";
        Colores colores; // null sin tema
    }

    /** El fondo de pantalla completo: color, acabado y diseño. animado: corazones y rayas se mueven. */
    static Drawable fondo(Context c, Colores t, boolean animado) {
        float d = c.getResources().getDisplayMetrics().density;
        if (t.conDiseno()) {
            return new Diseno(t.fondo, t.acabados[0], t.secundario, t.diseno, t.angulo, t.semilla, d, 0, 0, animado);
        }
        return "normal".equals(t.acabados[0]) ? new android.graphics.drawable.ColorDrawable(t.fondo)
                : new Acabado(t.fondo, t.acabados[0], 0, 0, d);
    }

    /**
     * Para el panel web: el fondo con diseño ya dibujado, como imagen (data URL). "" si no hay
     * diseño (el panel se arregla solo con los colores). Se dibuja a la mitad de resolución.
     */
    static String fondoImagen(Context c) {
        Colores t = elegido(c);
        if (t == null || !t.conDiseno()) return "";
        try {
            android.util.DisplayMetrics m = c.getResources().getDisplayMetrics();
            int ancho = Math.max(1, m.widthPixels / 2), alto = Math.max(1, m.heightPixels / 2);
            Diseno dibujo = new Diseno(t.fondo, t.acabados[0], t.secundario, t.diseno, t.angulo, t.semilla, m.density / 2, 0, 0, false);
            dibujo.setBounds(0, 0, ancho, alto);
            android.graphics.Bitmap b = android.graphics.Bitmap.createBitmap(ancho, alto, android.graphics.Bitmap.Config.ARGB_8888);
            dibujo.draw(new android.graphics.Canvas(b));
            java.io.ByteArrayOutputStream salida = new java.io.ByteArrayOutputStream();
            b.compress(android.graphics.Bitmap.CompressFormat.JPEG, 85, salida);
            b.recycle();
            return "data:image/jpeg;base64," + android.util.Base64.encodeToString(salida.toByteArray(), android.util.Base64.NO_WRAP);
        } catch (Throwable e) {
            return "";
        }
    }

    @SuppressWarnings("deprecation")
    static Paleta paleta(Context c) {
        Paleta p = new Paleta();
        Colores t = elegido(c);
        if (t == null) {
            p.fondo = c.getResources().getColor(R.color.fondo);
            p.tarjeta = c.getResources().getColor(R.color.tarjeta);
            p.borde = c.getResources().getColor(R.color.borde);
            p.texto = c.getResources().getColor(R.color.texto);
            p.suave = c.getResources().getColor(R.color.texto_suave);
            p.detalle = c.getResources().getColor(R.color.verde);
            p.cabecera = c.getResources().getColor(R.color.verde_oscuro);
            p.apagar = c.getResources().getColor(R.color.apagar);
            p.rojo = c.getResources().getColor(R.color.rojo);
            p.sobreDetalle = c.getResources().getColor(R.color.sobre_verde);
            p.sobreApagar = c.getResources().getColor(R.color.rosa);
            return p;
        }
        p.propio = true;
        p.colores = t;
        p.acabadoFondo = t.acabados[0];
        p.acabadoDetalle = t.acabados[1];
        p.acabadoLetras = t.acabados[2];
        p.fondo = t.fondo;
        p.texto = t.letras;
        p.detalle = t.detalle;
        p.tarjeta = mezclar(t.fondo, t.letras, 0.06f);
        p.borde = mezclar(t.fondo, t.letras, 0.18f);
        p.suave = mezclar(t.letras, t.fondo, 0.35f);
        p.cabecera = mezclar(t.detalle, Color.BLACK, 0.45f);
        p.apagar = mezclar(t.letras, t.fondo, 0.45f);
        p.rojo = esOscuro(t.fondo) ? 0xFFE5675F : 0xFFB3261E;
        p.sobreDetalle = sobre(t.detalle);
        p.sobreApagar = sobre(p.apagar);
        return p;
    }

    /** Pinta la ventana (fondo, barra de arriba y de abajo). */
    static void ventana(Activity a, Paleta p, boolean animado) {
        Window w = a.getWindow();
        if (!p.propio) return;
        w.setBackgroundDrawable(fondo(a, p.colores, animado));
        w.setStatusBarColor(p.cabecera);
        w.setNavigationBarColor(p.fondo);
        if (Build.VERSION.SDK_INT >= 26) {
            int banderas = w.getDecorView().getSystemUiVisibility();
            if (esOscuro(p.fondo)) banderas &= ~View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
            else banderas |= View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
            w.getDecorView().setSystemUiVisibility(banderas);
        }
    }

    static Drawable tarjeta(Context c, Paleta p) {
        if (!p.propio) return c.getResources().getDrawable(R.drawable.tarjeta);
        return forma(p.tarjeta, 0, 16, c);
    }

    /** tipo: 0 principal (color de detalles), 1 secundario (tarjeta con borde), 2 apagar. */
    static Drawable boton(Context c, Paleta p, int tipo) {
        if (!p.propio) {
            return c.getResources().getDrawable(tipo == 0 ? R.drawable.boton_principal
                    : tipo == 1 ? R.drawable.boton_secundario : R.drawable.boton_apagar);
        }
        int color = tipo == 0 ? p.detalle : tipo == 1 ? p.tarjeta : p.apagar;
        StateListDrawable estados = new StateListDrawable();
        estados.addState(new int[]{-android.R.attr.state_enabled}, forma(0x809AA5A2, 0, 18, c));
        if (tipo == 0 && !"normal".equals(p.acabadoDetalle)) {
            estados.addState(new int[]{}, new Acabado(color, p.acabadoDetalle, 18 * c.getResources().getDisplayMetrics().density, 0,
                    c.getResources().getDisplayMetrics().density));
        } else {
            estados.addState(new int[]{}, forma(color, tipo == 1 ? p.borde : 0, 18, c));
        }
        int onda = (tipo == 1 ? p.texto : Color.WHITE) & 0x00FFFFFF | 0x40000000;
        return new RippleDrawable(ColorStateList.valueOf(onda), estados, null);
    }

    /** Color (y acabado, si hay tema) de un texto: fuerte = título, si no texto suave. */
    static void texto(android.widget.TextView t, Context c, Paleta p, boolean fuerte) {
        int color = fuerte ? p.texto : p.suave;
        if (!p.propio) {
            t.setTextColor(color);
            return;
        }
        Acabado.texto(t, color, p.acabadoLetras, fuerte, c.getResources().getDisplayMetrics().density);
    }

    // ---------- la imagen de arriba ----------

    static java.io.File archivoLogo(Context c) {
        return new java.io.File(c.getFilesDir(), "logo_propio.png");
    }

    /** Pone la imagen elegida por el usuario, o la original si no eligió ninguna. */
    static void ponerLogo(android.widget.ImageView v, Context c) {
        java.io.File f = archivoLogo(c);
        if (f.isFile()) {
            android.graphics.Bitmap b = android.graphics.BitmapFactory.decodeFile(f.getAbsolutePath());
            if (b != null) {
                v.setImageBitmap(b);
                return;
            }
        }
        v.setImageResource(R.drawable.logo);
    }

    /** Lee la foto elegida, achicada para que el lado corto tenga como mucho ~1600 px. null si no se pudo. */
    static android.graphics.Bitmap cargarFoto(Context c, android.net.Uri uri) {
        try {
            android.graphics.BitmapFactory.Options o = new android.graphics.BitmapFactory.Options();
            o.inJustDecodeBounds = true;
            try (java.io.InputStream in = c.getContentResolver().openInputStream(uri)) {
                android.graphics.BitmapFactory.decodeStream(in, null, o);
            }
            if (o.outWidth <= 0 || o.outHeight <= 0) return null;
            int escala = 1;
            while (Math.min(o.outWidth, o.outHeight) / (escala * 2) >= 1600) escala *= 2;
            o = new android.graphics.BitmapFactory.Options();
            o.inSampleSize = escala;
            android.graphics.Bitmap b;
            try (java.io.InputStream in = c.getContentResolver().openInputStream(uri)) {
                b = android.graphics.BitmapFactory.decodeStream(in, null, o);
            }
            return b;
        } catch (Throwable e) {
            return null;
        }
    }

    /** Guarda el recorte (cuadrado) como imagen de arriba. */
    static boolean guardarLogo(Context c, android.graphics.Bitmap recorte) {
        try (java.io.FileOutputStream out = new java.io.FileOutputStream(archivoLogo(c))) {
            return recorte.compress(android.graphics.Bitmap.CompressFormat.PNG, 100, out);
        } catch (Exception e) {
            return false;
        }
    }

    /** Grosor del borde de la foto de arriba, de 0 (sin borde) a 100. */
    static int grosorBorde(Context c) {
        return Math.max(0, Math.min(100, prefs(c).getInt("grosor_borde", 20)));
    }

    static void guardarGrosorBorde(Context c, int valor) {
        prefs(c).edit().putInt("grosor_borde", Math.max(0, Math.min(100, valor))).apply();
    }

    static void logoOriginal(Context c) {
        //noinspection ResultOfMethodCallIgnored
        archivoLogo(c).delete();
    }

    static int textoBoton(Paleta p, int tipo) {
        return tipo == 0 ? p.sobreDetalle : tipo == 1 ? p.texto : p.sobreApagar;
    }

    static GradientDrawable forma(int color, int borde, int radioDp, Context c) {
        float d = c.getResources().getDisplayMetrics().density;
        GradientDrawable g = new GradientDrawable();
        g.setColor(color);
        g.setCornerRadius(radioDp * d);
        if (borde != 0) g.setStroke(Math.max(1, (int) d), borde);
        return g;
    }

    // ---------- cuentas de color ----------

    static int mezclar(int a, int b, float p) {
        int r = Math.round(Color.red(a) * (1 - p) + Color.red(b) * p);
        int g = Math.round(Color.green(a) * (1 - p) + Color.green(b) * p);
        int bl = Math.round(Color.blue(a) * (1 - p) + Color.blue(b) * p);
        return Color.rgb(r, g, bl);
    }

    /** Luminancia relativa (0 negro, 1 blanco), como en las pautas de accesibilidad. */
    static double luminancia(int c) {
        return 0.2126 * lineal(Color.red(c)) + 0.7152 * lineal(Color.green(c)) + 0.0722 * lineal(Color.blue(c));
    }

    private static double lineal(int v) {
        double s = v / 255.0;
        return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
    }

    static boolean esOscuro(int c) {
        return luminancia(c) < 0.4;
    }

    /** Contraste entre dos colores (1 = iguales, 21 = negro sobre blanco). */
    static double contraste(int a, int b) {
        double la = luminancia(a), lb = luminancia(b);
        return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05);
    }

    /**
     * Color de las letras encima de un color lleno (botones): blanco si se lee bien, si no casi negro.
     * Con colores pastel (Dracula, Nord…) el blanco casi no se ve aunque el color sea medio oscuro.
     * idiomas.js (--sobre-verde) usa la misma cuenta.
     */
    static int sobre(int color) {
        double blanco = contraste(color, Color.WHITE), negro = contraste(color, 0xFF111111);
        return blanco >= 3.5 || blanco >= negro ? Color.WHITE : 0xFF111111;
    }

    static String hex(int c) {
        return String.format("#%06X", c & 0xFFFFFF);
    }
}
