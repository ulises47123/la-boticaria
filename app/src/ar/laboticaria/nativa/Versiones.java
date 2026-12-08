package ar.laboticaria.nativa;

import java.util.List;
import java.util.Locale;

/**
 * Lógica pura de actualizaciones (sin Android): comparar versiones y elegir el APK de una
 * arquitectura. La usa Actualizaciones y la prueba de tools/pruebas (corre en la PC).
 */
public final class Versiones {
    private Versiones() {
    }

    /** "v1.10.0" -> "1.10.0" (quita espacios y la "v" inicial). */
    public static String limpiar(String version) {
        if (version == null) return "";
        String v = version.trim();
        if (v.startsWith("v") || v.startsWith("V")) v = v.substring(1);
        return v.trim();
    }

    /**
     * Partes numéricas: "1.10.0" -> {1, 10, 0}. Cada parte toma sus dígitos iniciales ("0-beta" -> 0)
     * y el análisis para en la primera parte sin dígitos. null si no empieza con un número.
     */
    public static int[] partes(String version) {
        String[] seg = limpiar(version).split("\\.");
        int[] out = new int[seg.length];
        int n = 0;
        for (int i = 0; i < seg.length; i++) {
            String s = seg[i];
            int k = 0;
            while (k < s.length() && k < 9 && Character.isDigit(s.charAt(k))) k++;
            if (k == 0) break;
            out[n++] = Integer.parseInt(s.substring(0, k));
        }
        if (n == 0) return null;
        int[] res = new int[n];
        System.arraycopy(out, 0, res, 0, n);
        return res;
    }

    /** true si la versión tiene un número válido al principio. */
    public static boolean valida(String version) {
        return partes(version) != null;
    }

    /** Compara numéricamente: 1.10.0 > 1.9.0. Las partes que faltan valen 0. Devuelve -1, 0 o 1. */
    public static int comparar(String a, String b) {
        int[] pa = partes(a);
        int[] pb = partes(b);
        if (pa == null || pb == null) throw new IllegalArgumentException("versión inválida: " + a + " / " + b);
        int largo = Math.max(pa.length, pb.length);
        for (int i = 0; i < largo; i++) {
            int x = i < pa.length ? pa[i] : 0;
            int y = i < pb.length ? pb[i] : 0;
            if (x != y) return x < y ? -1 : 1;
        }
        return 0;
    }

    /** Prefijo de los APK de ESTA app en GitHub Releases: la-boticaria-nativa-<versión>-<arq>.apk */
    public static final String PREFIJO_APK = "la-boticaria-nativa-";

    /**
     * Versión que dice el nombre de un asset de esta app para la arquitectura dada, o null si el
     * nombre no sigue el patrón la-boticaria-nativa-<versión>-<arq>.apk con una versión X.Y.Z válida.
     * Ejemplo: "la-boticaria-nativa-1.2.0-arm64.apk", "arm64" -> "1.2.0".
     */
    public static String versionDeAsset(String arquitectura, String nombre) {
        if (arquitectura == null || nombre == null) return null;
        String sufijo = "-" + arquitectura + ".apk";
        if (!nombre.startsWith(PREFIJO_APK) || !nombre.endsWith(sufijo)) return null;
        String v = nombre.substring(PREFIJO_APK.length(), nombre.length() - sufijo.length());
        if (!v.matches("[0-9]+(\\.[0-9]+)*")) return null;
        return v;
    }

    /**
     * Índice del asset de esta app con la versión más alta para la arquitectura. valido[i] es false
     * para los assets de releases borrador o prerelease (se ignoran). -1 si no hay ninguno.
     * No mira el nombre de ningún otro paquete (por ejemplo la app vieja con assets «la-boticaria-arm64.apk»).
     */
    public static int elegirMejor(String arquitectura, List<String> nombres, List<Boolean> valido) {
        int mejor = -1;
        String mejorVersion = null;
        for (int i = 0; i < nombres.size(); i++) {
            if (valido != null && !Boolean.TRUE.equals(valido.get(i))) continue;
            String v = versionDeAsset(arquitectura, nombres.get(i));
            if (v == null) continue;
            if (mejorVersion == null || comparar(v, mejorVersion) > 0) {
                mejor = i;
                mejorVersion = v;
            }
        }
        return mejor;
    }
}
