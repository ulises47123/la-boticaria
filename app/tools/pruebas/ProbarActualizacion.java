import ar.laboticaria.nativa.Versiones;

import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Prueba en la PC (sin Android) de la lógica de actualizaciones: comparación de versiones y elección
 * del asset a partir de un JSON de la API de releases. Usa la misma clase Versiones que la app.
 *
 * Compilar y ejecutar desde app/ (ver LEEME.md):
 *   javac -encoding UTF-8 -d <tmp> src/ar/laboticaria/nativa/Versiones.java tools/pruebas/ProbarActualizacion.java
 *   java -cp <tmp> ProbarActualizacion tools/pruebas/releases-ejemplo.json
 */
public class ProbarActualizacion {
    static int fallos = 0;
    static int pruebas = 0;

    public static void main(String[] args) throws Exception {
        String json = new String(Files.readAllBytes(Paths.get(args.length > 0 ? args[0] : "tools/pruebas/releases-ejemplo.json")),
                StandardCharsets.UTF_8);

        // ---- comparación de versiones ----
        afirmar("1.10.0 > 1.9.0", Versiones.comparar("1.10.0", "1.9.0") == 1);
        afirmar("1.9.0 < 1.10.0", Versiones.comparar("1.9.0", "1.10.0") == -1);
        afirmar("v1.2.0 == 1.2.0", Versiones.comparar("v1.2.0", "1.2.0") == 0);
        afirmar("V2.0 == 2.0.0", Versiones.comparar("V2.0", "2.0.0") == 0);
        afirmar("1.2.1 > 1.2.0", Versiones.comparar("1.2.1", "1.2.0") == 1);
        afirmar("2.1.0 > 1.2.0 (la app vieja sería mayor: por eso filtra por nombre)", Versiones.comparar("2.1.0", "1.2.0") == 1);
        afirmar("1.2.0-beta vale como 1.2.0", Versiones.comparar("1.2.0-beta", "1.2.0") == 0);
        afirmar("versión sin número no es válida", !Versiones.valida("abc"));

        // ---- nombre del asset ----
        afirmar("versión del asset arm64", "1.2.0".equals(Versiones.versionDeAsset("arm64", "la-boticaria-nativa-1.2.0-arm64.apk")));
        afirmar("asset de la app vieja no cuenta", Versiones.versionDeAsset("arm64", "la-boticaria-arm64.apk") == null);
        afirmar("asset universal no cuenta", Versiones.versionDeAsset("arm64", "la-boticaria-universal.apk") == null);
        afirmar(".sha256 no cuenta", Versiones.versionDeAsset("arm64", "la-boticaria-nativa-1.2.0-arm64.apk.sha256") == null);
        afirmar("arm32 no sirve para arm64", Versiones.versionDeAsset("arm64", "la-boticaria-nativa-1.2.0-arm32.apk") == null);

        // ---- JSON de ejemplo: v2.1.0 (vieja) + 1.2.0 + borrador 1.3.0 + prerelease 1.4.0-beta ----
        Object raiz = new Parser(json).valor();
        List<Object> releases = lista(raiz);
        String arm64 = elegir(releases, "arm64");
        afirmar("arm64 elige la-boticaria-nativa-1.2.0-arm64.apk (no borrador, no prerelease, no vieja 2.1.0)",
                "la-boticaria-nativa-1.2.0-arm64.apk".equals(arm64));
        String arm32 = elegir(releases, "arm32");
        afirmar("arm32 elige la versión más alta disponible (1.2.0)",
                "la-boticaria-nativa-1.2.0-arm32.apk".equals(arm32));

        // ---- solo la versión vieja publicada: no hay nada que ofrecer ----
        String soloViejo = "[{\"tag_name\":\"v2.1.0\",\"draft\":false,\"prerelease\":false,\"assets\":["
                + "{\"name\":\"la-boticaria-universal.apk\",\"browser_download_url\":\"https://x/a.apk\"},"
                + "{\"name\":\"la-boticaria-arm64.apk\",\"browser_download_url\":\"https://x/b.apk\"}]}]";
        afirmar("sin assets de esta app: ninguno (-> «Ya tenés la última versión»)",
                elegir(lista(new Parser(soloViejo).valor()), "arm64") == null);

        // ---- el más alto gana aunque venga después en la lista ----
        String desordenado = "[{\"tag_name\":\"v1.1.0\",\"draft\":false,\"prerelease\":false,\"assets\":["
                + "{\"name\":\"la-boticaria-nativa-1.1.0-arm64.apk\",\"browser_download_url\":\"https://x/1.apk\"}]},"
                + "{\"tag_name\":\"v1.10.0\",\"draft\":false,\"prerelease\":false,\"assets\":["
                + "{\"name\":\"la-boticaria-nativa-1.10.0-arm64.apk\",\"browser_download_url\":\"https://x/2.apk\"}]},"
                + "{\"tag_name\":\"v1.9.0\",\"draft\":false,\"prerelease\":false,\"assets\":["
                + "{\"name\":\"la-boticaria-nativa-1.9.0-arm64.apk\",\"browser_download_url\":\"https://x/3.apk\"}]}]";
        afirmar("1.10.0 gana a 1.9.0 y 1.1.0 (numérico, no texto)",
                "la-boticaria-nativa-1.10.0-arm64.apk".equals(elegir(lista(new Parser(desordenado).valor()), "arm64")));

        System.out.println();
        System.out.println("Pruebas: " + pruebas + "  fallidas: " + fallos);
        if (fallos > 0) System.exit(1);
    }

    /** Mismo criterio que Actualizaciones.consultar: se descartan borradores y prereleases. */
    static String elegir(List<Object> releases, String arq) {
        List<String> nombres = new ArrayList<>();
        List<Boolean> validos = new ArrayList<>();
        for (Object o : releases) {
            Map<String, Object> rel = mapa(o);
            boolean descartable = Boolean.TRUE.equals(rel.get("draft")) || Boolean.TRUE.equals(rel.get("prerelease"));
            for (Object a : lista(rel.get("assets"))) {
                Map<String, Object> asset = mapa(a);
                nombres.add((String) asset.get("name"));
                validos.add(!descartable);
            }
        }
        int idx = Versiones.elegirMejor(arq, nombres, validos);
        return idx < 0 ? null : nombres.get(idx);
    }

    static void afirmar(String que, boolean ok) {
        pruebas++;
        if (!ok) fallos++;
        System.out.println((ok ? "OK    " : "FALLA ") + que);
    }

    @SuppressWarnings("unchecked")
    static Map<String, Object> mapa(Object o) {
        return (Map<String, Object>) o;
    }

    @SuppressWarnings("unchecked")
    static List<Object> lista(Object o) {
        return o == null ? new ArrayList<>() : (List<Object>) o;
    }

    /** Lector JSON mínimo (solo para esta prueba): objetos, arreglos, cadenas, booleanos, null, números. */
    static final class Parser {
        private final String s;
        private int i = 0;

        Parser(String s) {
            this.s = s;
        }

        Object valor() {
            espacios();
            char c = s.charAt(i);
            if (c == '{') return objeto();
            if (c == '[') return arreglo();
            if (c == '"') return cadena();
            if (s.startsWith("true", i)) { i += 4; return Boolean.TRUE; }
            if (s.startsWith("false", i)) { i += 5; return Boolean.FALSE; }
            if (s.startsWith("null", i)) { i += 4; return null; }
            int ini = i;
            while (i < s.length() && "+-0123456789.eE".indexOf(s.charAt(i)) >= 0) i++;
            if (ini == i) throw new IllegalStateException("JSON inválido en " + i);
            return Double.valueOf(s.substring(ini, i));
        }

        private Map<String, Object> objeto() {
            Map<String, Object> m = new LinkedHashMap<>();
            i++;
            espacios();
            if (s.charAt(i) == '}') { i++; return m; }
            while (true) {
                espacios();
                String k = cadena();
                espacios();
                i++; // ':'
                m.put(k, valor());
                espacios();
                char c = s.charAt(i++);
                if (c == '}') return m;
            }
        }

        private List<Object> arreglo() {
            List<Object> l = new ArrayList<>();
            i++;
            espacios();
            if (s.charAt(i) == ']') { i++; return l; }
            while (true) {
                l.add(valor());
                espacios();
                char c = s.charAt(i++);
                if (c == ']') return l;
            }
        }

        private String cadena() {
            StringBuilder b = new StringBuilder();
            i++; // comilla de apertura
            while (true) {
                char c = s.charAt(i++);
                if (c == '"') return b.toString();
                if (c == '\\') {
                    char e = s.charAt(i++);
                    switch (e) {
                        case 'n': b.append('\n'); break;
                        case 't': b.append('\t'); break;
                        case 'u': b.append((char) Integer.parseInt(s.substring(i, i + 4), 16)); i += 4; break;
                        default: b.append(e);
                    }
                } else {
                    b.append(c);
                }
            }
        }

        private void espacios() {
            while (i < s.length() && Character.isWhitespace(s.charAt(i))) i++;
        }
    }
}
