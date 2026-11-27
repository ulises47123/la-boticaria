package ar.laboticaria.app;

import static ar.laboticaria.app.Idioma.t;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.webkit.JavascriptInterface;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Toast;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;

/**
 * El panel de control: una página (assets/panel) que se muestra dentro de la app. La página no
 * habla directo con el bot: le pide las cosas a esta pantalla («Botica.pedir»), que las manda al
 * guardián con la clave. Así la clave nunca queda en la página.
 */
public class PanelActivity extends Activity {
    private static final int ELEGIR_ARCHIVO = 7;
    private WebView web;
    private Motor motor;
    private ValueCallback<Uri[]> alElegir;
    // archivos .boticaria (exportar e importar): lo que espera mientras está abierto el selector
    private static final int GUARDAR_ARCHIVO = 8, ABRIR_ARCHIVO = 9;
    private static final int MAX_ARCHIVO = 33 * 1024 * 1024; // 32 MB y un poco de margen
    private String idGuardar, idAbrir, rutaAbrir;
    private byte[] datosGuardar;

    @SuppressLint({"SetJavaScriptEnabled", "AddJavascriptInterface"})
    @Override
    protected void onCreate(Bundle guardado) {
        super.onCreate(guardado);
        motor = Motor.elegir(this);
        Idioma.iniciar(this);
        Tema.Paleta paleta = Tema.paleta(this);
        Tema.ventana(this, paleta, false);
        web = new WebView(this);
        if (paleta.propio) web.setBackgroundColor(paleta.fondo); // sin destello blanco al abrir
        setContentView(web);

        WebSettings ajustes = web.getSettings();
        ajustes.setJavaScriptEnabled(true);
        ajustes.setDomStorageEnabled(true);
        ajustes.setAllowFileAccess(true); // solo para leer la página que viene adentro de la app
        ajustes.setAllowContentAccess(false);
        ajustes.setAllowFileAccessFromFileURLs(false);
        ajustes.setAllowUniversalAccessFromFileURLs(false);
        ajustes.setMixedContentMode(WebSettings.MIXED_CONTENT_COMPATIBILITY_MODE); // miniaturas del buscador
        ajustes.setTextZoom(100);

        web.addJavascriptInterface(new Puente(), "Botica");
        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView vista, WebResourceRequest pedido) {
                return !pedido.getUrl().toString().startsWith("file:///android_asset/panel/");
            }

            @SuppressWarnings("deprecation")
            @Override
            public boolean shouldOverrideUrlLoading(WebView vista, String url) {
                return !url.startsWith("file:///android_asset/panel/");
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView vista, ValueCallback<Uri[]> callback, FileChooserParams parametros) {
                if (alElegir != null) alElegir.onReceiveValue(null);
                alElegir = callback;
                Intent i = new Intent(Intent.ACTION_GET_CONTENT);
                i.addCategory(Intent.CATEGORY_OPENABLE);
                // la galería del bot también acepta videos (capas animadas de los efectos)
                boolean conVideos = false;
                String[] tipos = parametros == null ? null : parametros.getAcceptTypes();
                if (tipos != null) for (String t : tipos) if (t != null && t.contains("video")) conVideos = true;
                if (conVideos) {
                    i.setType("*/*");
                    i.putExtra(Intent.EXTRA_MIME_TYPES, new String[]{"image/*", "video/*"});
                } else {
                    i.setType("image/*");
                }
                try {
                    startActivityForResult(Intent.createChooser(i, conVideos ? t("Elegí una imagen o un video") : t("Elegí una imagen")), ELEGIR_ARCHIVO);
                    return true;
                } catch (ActivityNotFoundException e) {
                    alElegir = null;
                    Toast.makeText(PanelActivity.this, t("No encontré una app para elegir imágenes."), Toast.LENGTH_LONG).show();
                    return false;
                }
            }
        });
        web.loadUrl("file:///android_asset/panel/index.html");
    }

    @Override
    protected void onActivityResult(int pedido, int resultado, Intent datos) {
        super.onActivityResult(pedido, resultado, datos);
        if (pedido == GUARDAR_ARCHIVO || pedido == ABRIR_ARCHIVO) {
            terminarArchivo(pedido, resultado == RESULT_OK && datos != null ? datos.getData() : null);
            return;
        }
        if (pedido != ELEGIR_ARCHIVO || alElegir == null) return;
        alElegir.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(resultado, datos));
        alElegir = null;
    }

    // ---------- archivos .boticaria ----------

    /** Le contesta a la página igual que «pedir»: boticaRespuesta(id, estado, texto). */
    private void contestar(String id, int estado, String texto) {
        final String js = "window.boticaRespuesta && window.boticaRespuesta(" + JSONObject.quote(id) + "," + estado + ","
                + JSONObject.quote(texto == null ? "" : texto) + ")";
        runOnUiThread(() -> {
            if (!isFinishing() && !isDestroyed()) web.evaluateJavascript(js, null);
        });
    }

    private static String error(String codigo, String mensaje) {
        try {
            return new JSONObject().put("error", codigo).put("mensaje", mensaje).toString();
        } catch (Exception e) {
            return "";
        }
    }

    private static final String CANCELADO = "{\"cancelado\":true}";

    /** Volvió el selector de archivos: se guarda o se lee en un hilo aparte (pueden ser varios MB). */
    private void terminarArchivo(int pedido, final Uri uri) {
        if (pedido == GUARDAR_ARCHIVO) {
            final String id = idGuardar;
            final byte[] datos = datosGuardar;
            idGuardar = null;
            datosGuardar = null;
            if (id == null) return;
            if (uri == null || datos == null) {
                contestar(id, 200, CANCELADO);
                return;
            }
            new Thread(() -> {
                try (OutputStream out = getContentResolver().openOutputStream(uri, "w")) {
                    if (out == null) throw new IOException("sin salida");
                    out.write(datos);
                    out.flush();
                    contestar(id, 200, new JSONObject().put("ok", true).put("bytes", datos.length).put("nombre", nombreDe(uri)).toString());
                } catch (Exception e) {
                    contestar(id, 500, error("guardar", t("No se pudo guardar el archivo.")));
                }
            }).start();
            return;
        }
        final String id = idAbrir, ruta = rutaAbrir;
        idAbrir = null;
        rutaAbrir = null;
        if (id == null) return;
        if (uri == null) {
            contestar(id, 200, CANCELADO);
            return;
        }
        new Thread(() -> {
            String texto;
            try {
                texto = new String(leerArchivo(uri), "UTF-8");
            } catch (ArchivoGrande e) {
                contestar(id, 413, error("grande", t("El archivo es demasiado pesado (máximo 32 MB).")));
                return;
            } catch (Exception e) {
                contestar(id, 400, error("leer", t("No se pudo leer el archivo.")));
                return;
            }
            try {
                if (ruta == null || ruta.isEmpty()) {
                    contestar(id, 200, new JSONObject().put("nombre", nombreDe(uri)).put("contenido", texto).toString());
                } else {
                    // directo al guardián: el archivo no pasa por la página
                    Motor.Respuesta r = motor.pedirTexto("POST", ruta, texto, 180000);
                    contestar(id, r.codigo, r.texto);
                }
            } catch (Exception e) {
                contestar(id, 0, "");
            }
        }).start();
    }

    private static final class ArchivoGrande extends IOException {
    }

    private byte[] leerArchivo(Uri uri) throws IOException {
        try (InputStream in = getContentResolver().openInputStream(uri)) {
            if (in == null) throw new IOException("sin entrada");
            ByteArrayOutputStream bos = new ByteArrayOutputStream();
            byte[] buf = new byte[65536];
            int n;
            while ((n = in.read(buf)) > 0) {
                if (bos.size() + n > MAX_ARCHIVO) throw new ArchivoGrande();
                bos.write(buf, 0, n);
            }
            return bos.toByteArray();
        }
    }

    /** El nombre que se ve del archivo (o "" si el proveedor no lo dice). */
    private String nombreDe(Uri uri) {
        try (android.database.Cursor c = getContentResolver().query(uri, new String[]{android.provider.OpenableColumns.DISPLAY_NAME}, null, null, null)) {
            if (c != null && c.moveToFirst()) {
                String n = c.getString(0);
                return n == null ? "" : n;
            }
        } catch (Exception ignorado) {
        }
        return "";
    }

    private static boolean rutaValida(String ruta) {
        return ruta == null || ruta.isEmpty() || (ruta.startsWith("/") && !ruta.contains(".."));
    }

    @Override
    public void onBackPressed() {
        // primero le pregunta al panel (puede estar en una sección o con un cartel abierto)
        web.evaluateJavascript("(window.boticaAtras && window.boticaAtras()) ? 'si' : 'no'", valor -> {
            if (valor == null || !valor.contains("si")) finish();
        });
    }

    @Override
    protected void onDestroy() {
        if (isFinishing()) {
            // Si el guardián se arrancó solo para el panel (bot apagado), se lo apaga al salir para
            // que no quede gastando batería. Si mientras tanto se encendió el bot, no se toca.
            final Motor m = motor;
            new Thread(() -> {
                try {
                    if (Motor.soloPanel(m.estado())) m.apagar();
                } catch (Exception ignorado) {
                }
            }).start();
        }
        if (web != null) {
            web.removeJavascriptInterface("Botica");
            web.destroy();
        }
        super.onDestroy();
    }

    /** Lo único que la página puede pedirle a la app. */
    private final class Puente {
        @JavascriptInterface
        public void pedir(final String id, final String metodo, final String ruta, final String cuerpo) {
            if (!"GET".equals(metodo) && !"POST".equals(metodo) && !"PUT".equals(metodo)) return;
            if (ruta == null || !ruta.startsWith("/") || ruta.contains("..")) return;
            new Thread(() -> {
                int estado = 0;
                String texto = "";
                try {
                    // un comando de la consola (panel → Avanzado) puede tardar hasta 10 minutos
                    int espera = ruta.startsWith("/consola/ejecutar") ? 660000 : 90000;
                    Motor.Respuesta r = motor.pedirTexto(metodo, ruta, cuerpo, espera);
                    estado = r.codigo;
                    texto = r.texto;
                } catch (Exception e) {
                    estado = 0;
                }
                final String js = "window.boticaRespuesta && window.boticaRespuesta(" + JSONObject.quote(id) + "," + estado + "," + JSONObject.quote(texto) + ")";
                runOnUiThread(() -> {
                    if (!isFinishing() && !isDestroyed()) web.evaluateJavascript(js, null);
                });
            }).start();
        }

        @JavascriptInterface
        public void cerrar() {
            runOnUiThread(PanelActivity.this::finish);
        }

        /** es, en_US, en_GB, de o pirata. */
        @JavascriptInterface
        public String idioma() {
            return Idioma.codigo();
        }

        /** {"fondo","detalle","letras","acabados":{...}} o "" si se usa el tema original. */
        @JavascriptInterface
        public String tema() {
            return Tema.paraPanel(PanelActivity.this);
        }

        /** El fondo con diseño ya dibujado (data URL), o "" si no tiene diseño. */
        @JavascriptInterface
        public String fondoImagen() {
            return Tema.fondoImagen(PanelActivity.this);
        }

        /**
         * Guarda un archivo donde elija la persona (selector del sistema). Con «ruta», lo que se guarda
         * es la respuesta del guardián a POST ruta con «cuerpo» (así un .boticaria de muchos MB no pasa
         * por la página); sin ruta, se guarda «cuerpo» tal cual. Contesta por boticaRespuesta(id, …):
         * {"ok":true,"bytes","nombre"}, {"cancelado":true} o el error del guardián.
         */
        @JavascriptInterface
        public void guardarArchivo(final String id, final String nombre, final String ruta, final String cuerpo) {
            if (!rutaValida(ruta)) return;
            new Thread(() -> {
                byte[] datos;
                try {
                    if (ruta == null || ruta.isEmpty()) {
                        datos = (cuerpo == null ? "" : cuerpo).getBytes("UTF-8");
                    } else {
                        Motor.Respuesta r = motor.pedirTexto("POST", ruta, cuerpo, 180000);
                        if (r.codigo != 200) {
                            contestar(id, r.codigo, r.texto);
                            return;
                        }
                        datos = r.texto.getBytes("UTF-8");
                    }
                } catch (Throwable e) { // también si no alcanza la memoria
                    contestar(id, 0, "");
                    return;
                }
                final byte[] listos = datos;
                runOnUiThread(() -> {
                    if (idGuardar != null) contestar(idGuardar, 200, CANCELADO);
                    idGuardar = id;
                    datosGuardar = listos;
                    Intent i = new Intent(Intent.ACTION_CREATE_DOCUMENT);
                    i.addCategory(Intent.CATEGORY_OPENABLE);
                    i.setType("application/octet-stream"); // así no le agrega ".json" al nombre
                    i.putExtra(Intent.EXTRA_TITLE, nombre == null || nombre.trim().isEmpty() ? "la-boticaria.boticaria" : nombre.replaceAll("[\\\\/:*?\"<>|]", "-"));
                    try {
                        startActivityForResult(i, GUARDAR_ARCHIVO);
                    } catch (ActivityNotFoundException e) {
                        idGuardar = null;
                        datosGuardar = null;
                        contestar(id, 500, error("selector", t("No encontré una app para guardar archivos.")));
                    }
                });
            }).start();
        }

        /**
         * Elige un archivo con el selector del sistema. Con «ruta», el archivo se manda entero al
         * guardián (POST ruta) y se contesta lo que diga; sin ruta, {"nombre","contenido"}. Si se
         * cancela, {"cancelado":true}.
         */
        @JavascriptInterface
        public void elegirArchivo(final String id, final String ruta) {
            if (!rutaValida(ruta)) return;
            runOnUiThread(() -> {
                if (idAbrir != null) contestar(idAbrir, 200, CANCELADO);
                idAbrir = id;
                rutaAbrir = ruta;
                Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT);
                i.addCategory(Intent.CATEGORY_OPENABLE);
                i.setType("*/*"); // un .boticaria no tiene un tipo que Android conozca
                try {
                    startActivityForResult(i, ABRIR_ARCHIVO);
                } catch (ActivityNotFoundException e) {
                    idAbrir = null;
                    rutaAbrir = null;
                    contestar(id, 500, error("selector", t("No encontré una app para elegir archivos.")));
                }
            });
        }

        /**
         * Los colores de la app, para llevarlos en un .boticaria: {"elegido": texto o null (el
         * original), "propios": [4 textos o null]}. Los textos son los que entiende Tema.Colores.leer.
         */
        @JavascriptInterface
        public String temaParaExportar() {
            try {
                Tema.Colores elegido = Tema.elegido(PanelActivity.this);
                JSONArray propios = new JSONArray();
                for (int i = 0; i < Tema.CUADRITOS_PROPIOS; i++) {
                    Tema.Colores p = Tema.propio(PanelActivity.this, i);
                    propios.put(p == null ? JSONObject.NULL : p.guardar());
                }
                return new JSONObject().put("elegido", elegido == null ? JSONObject.NULL : elegido.guardar()).put("propios", propios).toString();
            } catch (Exception e) {
                return "";
            }
        }

        /**
         * Pone los colores que trae un .boticaria. Los propios solo ocupan los cuadritos vacíos (no se
         * pisan los que ya armó la persona). true si quedó puesto.
         */
        @JavascriptInterface
        public boolean importarTema(String json) {
            try {
                JSONObject j = new JSONObject(json);
                Object e = j.opt("elegido");
                Tema.Colores elegido = e instanceof String ? Tema.Colores.leer((String) e) : null;
                if (e instanceof String && elegido == null) return false; // dañado: no se toca nada
                JSONArray propios = j.optJSONArray("propios");
                for (int i = 0, libre = 0; propios != null && i < propios.length(); i++) {
                    Tema.Colores p = propios.opt(i) instanceof String ? Tema.Colores.leer(propios.optString(i)) : null;
                    if (p == null || yaEsta(p)) continue;
                    while (libre < Tema.CUADRITOS_PROPIOS && Tema.propio(PanelActivity.this, libre) != null) libre++;
                    if (libre >= Tema.CUADRITOS_PROPIOS) break;
                    Tema.guardarPropio(PanelActivity.this, libre, p);
                }
                Tema.elegir(PanelActivity.this, elegido);
                runOnUiThread(() -> {
                    if (!isFinishing() && !isDestroyed()) Tema.ventana(PanelActivity.this, Tema.paleta(PanelActivity.this), false);
                });
                return true;
            } catch (Exception ex) {
                return false;
            }
        }

        private boolean yaEsta(Tema.Colores c) {
            for (int i = 0; i < Tema.CUADRITOS_PROPIOS; i++) {
                Tema.Colores x = Tema.propio(PanelActivity.this, i);
                if (x != null && x.guardar().equals(c.guardar())) return true;
            }
            return false;
        }

        /** ¿Esta versión de la app trae la terminal completa (la TermuxActivity, en la app unida con Termux)? */
        @JavascriptInterface
        public boolean hayTerminal() {
            return claseTerminal() != null;
        }

        /** Abre la terminal completa de Termux (panel → Avanzado → «Terminal completa»). */
        @JavascriptInterface
        public void abrirTerminal() {
            runOnUiThread(() -> {
                Class<?> clase = claseTerminal();
                if (clase == null) {
                    Toast.makeText(PanelActivity.this, t("La terminal completa todavía no está en esta versión de la app."), Toast.LENGTH_LONG).show();
                    return;
                }
                try {
                    startActivity(new Intent(PanelActivity.this, clase));
                } catch (Exception e) {
                    Toast.makeText(PanelActivity.this, t("No se pudo abrir la terminal."), Toast.LENGTH_LONG).show();
                }
            });
        }

        /** Por nombre: así compila aunque la TermuxActivity no esté en esta versión. */
        private Class<?> claseTerminal() {
            try {
                return Class.forName("com.termux.app.TermuxActivity");
            } catch (Throwable e) {
                return null;
            }
        }
    }
}
