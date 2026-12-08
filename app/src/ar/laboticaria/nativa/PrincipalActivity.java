package ar.laboticaria.nativa;

import android.Manifest;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Outline;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.SystemClock;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.ViewOutlineProvider;
import android.webkit.JavascriptInterface;
import android.webkit.MimeTypeMap;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
import android.widget.Toast;

import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * La única pantalla. Mientras el motor no está listo muestra una pantalla de carga nativa (consulta
 * /estado cada segundo). Cuando está listo carga el panel del motor en un WebView a pantalla
 * completa. El WebView solo navega dentro del motor; el resto de los enlaces va al navegador.
 */
public class PrincipalActivity extends Activity {
    /** Todo lo que sirve el motor. El panel vive en /panel/ y necesita la clave en la URL. */
    private static final String BASE = "http://127.0.0.1:" + MotorService.PUERTO;
    private static final long MS_SIN_RESPUESTA_AVISO = 60_000L;
    /** Código del pedido al selector de archivos (el <input type="file"> del panel). */
    private static final int CODIGO_SELECTOR = 42;

    /** Lo que espera el WebView con la elección del selector de archivos (null = cancelado). */
    private ValueCallback<Uri[]> selectorPendiente;

    private FrameLayout raiz;
    private LinearLayout pantallaCarga;
    private TextView titulo, detalle, error;
    private ProgressBar girando;
    private Button encender;
    private WebView web;

    private volatile boolean visible;
    private Thread sonda;
    private long desdeReanudar;
    /** Ya se le pidió al WebView el panel (y no falló desde entonces). */
    private boolean pidioPanel;
    /** La última carga del panel falló: no mostrar la página de error del WebView. */
    private boolean fallo;

    @Override
    protected void onCreate(Bundle guardado) {
        super.onCreate(guardado);
        construirPantalla();

        // Android 13+: sin este permiso el motor corre igual, pero la notificación fija no se ve.
        if (Build.VERSION.SDK_INT >= 33
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 1);
        }
        if (Ajustes.quiereEncendido(this)) {
            Vigilante.programar(this);
            MotorService.arrancar(this);
        }
        mostrarCarga("Buscando la boticaria…", "", null, false);
        if (guardado == null) Actualizaciones.alAbrir(this); // una vez por apertura, en segundo plano
    }

    @Override
    @SuppressWarnings("deprecation")
    protected void onActivityResult(int codigo, int resultado, Intent datos) {
        super.onActivityResult(codigo, resultado, datos);
        if (codigo != CODIGO_SELECTOR) return;
        ValueCallback<Uri[]> espera = selectorPendiente;
        selectorPendiente = null;
        if (espera == null) return;
        Uri[] elegidos = null;
        if (resultado == RESULT_OK && datos != null) {
            ClipData varios = datos.getClipData();
            if (varios != null) {
                List<Uri> lista = new ArrayList<>();
                for (int i = 0; i < varios.getItemCount(); i++) {
                    Uri u = varios.getItemAt(i).getUri();
                    if (u != null) lista.add(u);
                }
                if (!lista.isEmpty()) elegidos = lista.toArray(new Uri[0]);
            } else if (datos.getData() != null) {
                elegidos = new Uri[]{datos.getData()};
            }
        }
        espera.onReceiveValue(elegidos); // null: el usuario volvió atrás o no eligió nada
    }

    /** Abre el selector de archivos del sistema para el <input type="file"> del panel. */
    private boolean abrirSelector(ValueCallback<Uri[]> callback, WebChromeClient.FileChooserParams params) {
        if (selectorPendiente != null) selectorPendiente.onReceiveValue(null);
        selectorPendiente = callback;
        boolean varios = params != null
                && params.getMode() == WebChromeClient.FileChooserParams.MODE_OPEN_MULTIPLE;
        String[] tipos = tiposAceptados(params);

        Intent pedido = new Intent(Intent.ACTION_GET_CONTENT).addCategory(Intent.CATEGORY_OPENABLE);
        if (tipos.length == 1) {
            pedido.setType(tipos[0]);
        } else {
            pedido.setType("*/*");
            if (tipos.length > 1) pedido.putExtra(Intent.EXTRA_MIME_TYPES, tipos);
        }
        pedido.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, varios);
        try {
            startActivityForResult(Intent.createChooser(pedido, "Elegir archivo"), CODIGO_SELECTOR);
        } catch (ActivityNotFoundException e) {
            selectorPendiente = null;
            callback.onReceiveValue(null);
            Toast.makeText(this, "No encontré un selector de archivos en este celular.", Toast.LENGTH_LONG).show();
        }
        return true;
    }

    /** Tipos del atributo accept del input ("image/*", ".gif", ...). Vacío = cualquier archivo. */
    private static String[] tiposAceptados(WebChromeClient.FileChooserParams params) {
        List<String> tipos = new ArrayList<>();
        if (params != null && params.getAcceptTypes() != null) {
            for (String bruto : params.getAcceptTypes()) {
                if (bruto == null) continue;
                for (String parte : bruto.split(",")) {
                    String t = parte.trim().toLowerCase(Locale.ROOT);
                    if (t.startsWith(".")) {
                        String mime = MimeTypeMap.getSingleton().getMimeTypeFromExtension(t.substring(1));
                        if (mime != null && !tipos.contains(mime)) tipos.add(mime);
                    } else if (t.contains("/") && !tipos.contains(t)) {
                        tipos.add(t);
                    }
                }
            }
        }
        return tipos.toArray(new String[0]);
    }

    @Override
    protected void onResume() {
        super.onResume();
        visible = true;
        desdeReanudar = SystemClock.elapsedRealtime();
        if (Ajustes.quiereEncendido(this) && !MotorService.corriendo) {
            MotorService.arrancar(this); // si el sistema lo cerró, esto lo vuelve a levantar
        }
        iniciarSonda();
    }

    @Override
    protected void onPause() {
        visible = false;
        super.onPause();
    }

    @Override
    public void onBackPressed() {
        if (web.getVisibility() == View.VISIBLE && web.canGoBack()) {
            web.goBack();
        } else {
            super.onBackPressed(); // sale de la pantalla; el motor sigue andando en segundo plano
        }
    }

    @Override
    protected void onDestroy() {
        if (selectorPendiente != null) {
            selectorPendiente.onReceiveValue(null);
            selectorPendiente = null;
        }
        web.removeJavascriptInterface("Botica");
        web.destroy();
        super.onDestroy();
    }

    // ---------- construcción de la pantalla ----------

    @SuppressWarnings("deprecation")
    private void construirPantalla() {
        int m = dp(24);

        raiz = new FrameLayout(this);
        raiz.setBackgroundColor(getColor(R.color.fondo));

        web = new WebView(this);
        web.setVisibility(View.GONE);
        raiz.addView(web, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        pantallaCarga = new LinearLayout(this);
        pantallaCarga.setOrientation(LinearLayout.VERTICAL);
        pantallaCarga.setGravity(Gravity.CENTER);
        pantallaCarga.setPadding(m, m, m, m);

        ImageView logo = new ImageView(this);
        logo.setImageResource(R.drawable.logo);
        logo.setScaleType(ImageView.ScaleType.CENTER_CROP);
        logo.setOutlineProvider(new ViewOutlineProvider() {
            @Override
            public void getOutline(View v, Outline o) {
                o.setOval(0, 0, v.getWidth(), v.getHeight());
            }
        });
        logo.setClipToOutline(true);
        pantallaCarga.addView(logo, new LinearLayout.LayoutParams(dp(112), dp(112)));

        pantallaCarga.addView(texto("la boticaria", 26, true, R.color.texto), margen(dp(12)));
        titulo = texto("", 20, true, R.color.texto);
        titulo.setGravity(Gravity.CENTER);
        pantallaCarga.addView(titulo, margen(dp(20)));
        detalle = texto("", 15, false, R.color.texto_suave);
        detalle.setGravity(Gravity.CENTER);
        pantallaCarga.addView(detalle, margen(dp(8)));

        girando = new ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal);
        girando.setIndeterminate(true);
        girando.setIndeterminateTintList(android.content.res.ColorStateList.valueOf(getColor(R.color.acento)));
        pantallaCarga.addView(girando, new LinearLayout.LayoutParams(dp(220), dp(6)));

        error = texto("", 14, false, R.color.error);
        error.setGravity(Gravity.CENTER);
        pantallaCarga.addView(error, margen(dp(14)));

        encender = new Button(this);
        encender.setText("Encender");
        encender.setAllCaps(false);
        encender.setTextColor(getColor(R.color.acento_texto));
        encender.setTextSize(18);
        encender.setBackgroundResource(R.drawable.fondo_boton);
        encender.setMinHeight(dp(56));
        encender.setVisibility(View.GONE);
        encender.setOnClickListener(v -> encenderDesdeAqui());
        pantallaCarga.addView(encender, botonAncho(dp(22)));

        raiz.addView(pantallaCarga, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        setContentView(raiz);

        WebSettings ajustes = web.getSettings();
        ajustes.setJavaScriptEnabled(true);
        ajustes.setDomStorageEnabled(true);
        ajustes.setAllowFileAccess(false);
        ajustes.setAllowContentAccess(false);
        ajustes.setSupportZoom(false);
        ajustes.setBuiltInZoomControls(false);
        ajustes.setDisplayZoomControls(false);

        web.addJavascriptInterface(new Botica(), "Botica");
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView vista, ValueCallback<Uri[]> callback,
                                             WebChromeClient.FileChooserParams params) {
                return abrirSelector(callback, params);
            }
        });
        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView vista, WebResourceRequest pedido) {
                return fueraDeLaBoticaVa(pedido.getUrl().toString());
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView vista, String url) {
                return fueraDeLaBoticaVa(url);
            }

            @Override
            public void onPageFinished(WebView vista, String url) {
                if (!fallo && url != null && url.startsWith(BASE)) mostrarWeb();
            }

            @Override
            public void onReceivedError(WebView vista, WebResourceRequest pedido, WebResourceError e) {
                if (!pedido.isForMainFrame()) return;
                fallo = true;
                pidioPanel = false; // el sondeo lo vuelve a cargar cuando el motor conteste
                mostrarCarga("Se cortó la conexión con la boticaria", "Reintentando…", null, false);
            }
        });
    }

    private TextView texto(String s, int sp, boolean negrita, int color) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(sp);
        t.setTextColor(getColor(color));
        if (negrita) t.setTypeface(t.getTypeface(), android.graphics.Typeface.BOLD);
        t.setGravity(Gravity.CENTER);
        return t;
    }

    /** Un texto o control centrado con un margen arriba. */
    private LinearLayout.LayoutParams margen(int arriba) {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = arriba;
        lp.gravity = Gravity.CENTER_HORIZONTAL;
        return lp;
    }

    /** El botón de Encender: ancho completo, con margen arriba. */
    private LinearLayout.LayoutParams botonAncho(int arriba) {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = arriba;
        return lp;
    }

    private int dp(int v) {
        return Math.round(v * getResources().getDisplayMetrics().density);
    }

    // ---------- qué se ve ----------

    /** Muestra la pantalla de carga (y oculta el panel). */
    private void mostrarCarga(String t, String d, String err, boolean conBotonEncender) {
        pantallaCarga.setVisibility(View.VISIBLE);
        web.setVisibility(View.GONE);
        titulo.setText(t);
        detalle.setText(d);
        detalle.setVisibility(d.isEmpty() ? View.GONE : View.VISIBLE);
        error.setText(err == null ? "" : err);
        error.setVisibility(err == null || err.isEmpty() ? View.GONE : View.VISIBLE);
        girando.setVisibility(conBotonEncender ? View.GONE : View.VISIBLE);
        encender.setVisibility(conBotonEncender ? View.VISIBLE : View.GONE);
    }

    private void mostrarWeb() {
        pantallaCarga.setVisibility(View.GONE);
        web.setVisibility(View.VISIBLE);
    }

    /**
     * Decide qué mostrar según la respuesta de /estado (null si el motor no contesta) y si
     * corresponde cargar el panel. Corre en el hilo de la interfaz.
     */
    private void aplicar(JSONObject r) {
        if (isFinishing() || isDestroyed()) return;
        if (!Ajustes.quiereEncendido(this)) {
            pidioPanel = false;
            mostrarCarga("La boticaria está apagada", "Tocá Encender para volver a prenderla.", null, true);
            return;
        }
        if (web.getVisibility() == View.VISIBLE) return; // ya se ve el panel

        if (r == null) {
            boolean largo = SystemClock.elapsedRealtime() - desdeReanudar > MS_SIN_RESPUESTA_AVISO;
            mostrarCarga("Arrancando la boticaria…",
                    largo ? "Todavía no contesta. Si pasan varios minutos, cerrá la app y volvé a abrirla." : "",
                    null, false);
            return;
        }
        String problema = r.optString("error_preparacion", "");
        if (r.optBoolean("preparando", false)) {
            mostrarCarga("Preparando la boticaria…", "La primera vez tarda entre 20 y 40 segundos.",
                    problema, false);
            return;
        }
        if (!pidioPanel) {
            pidioPanel = true;
            fallo = false;
            mostrarCarga("Abriendo el panel…", "", problema, false);
            web.loadUrl(BASE + "/panel/?clave=" + Ajustes.token(this));
        }
    }

    private void encenderDesdeAqui() {
        Ajustes.quiereEncendido(this, true);
        Vigilante.programar(this);
        MotorService.arrancar(this);
        pidioPanel = false;
        desdeReanudar = SystemClock.elapsedRealtime();
        mostrarCarga("Arrancando la boticaria…", "", null, false);
    }

    // ---------- sondeo de /estado ----------

    private synchronized void iniciarSonda() {
        if (sonda != null && sonda.isAlive()) return;
        sonda = new Thread(() -> {
            while (visible) {
                final JSONObject r = Ajustes.quiereEncendido(this) ? consultarEstado() : null;
                runOnUiThread(() -> aplicar(r));
                try {
                    Thread.sleep(1000);
                } catch (InterruptedException e) {
                    return;
                }
            }
        }, "sonda-estado");
        sonda.start();
    }

    /** GET /estado con la clave. null si no contesta o contesta algo que no es JSON. */
    private JSONObject consultarEstado() {
        HttpURLConnection con = null;
        try {
            con = (HttpURLConnection) new URL(BASE + "/estado").openConnection();
            con.setConnectTimeout(1500);
            con.setReadTimeout(3000);
            con.setUseCaches(false);
            con.setRequestProperty("X-Clave", Ajustes.token(this));
            if (con.getResponseCode() != 200) return null;
            ByteArrayOutputStream bos = new ByteArrayOutputStream();
            try (InputStream in = con.getInputStream()) {
                byte[] b = new byte[2048];
                int n;
                while ((n = in.read(b)) != -1) bos.write(b, 0, n);
            }
            return new JSONObject(bos.toString("UTF-8"));
        } catch (Exception e) {
            return null;
        } finally {
            if (con != null) con.disconnect();
        }
    }

    // ---------- enlaces ----------

    /** Lo que no es del motor se abre en el navegador. true = el WebView no lo carga. */
    private boolean fueraDeLaBoticaVa(String url) {
        if (url.equals(BASE) || url.startsWith(BASE + "/")) return false;
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
        } catch (ActivityNotFoundException e) {
            Toast.makeText(this, "No encontré una app para abrir ese enlace.", Toast.LENGTH_LONG).show();
        }
        return true;
    }

    /** Comparte nucleo.log (a través de RegistroProveedor, con permiso temporal de lectura). */
    private void compartirRegistro() {
        Uri uri = Uri.parse("content://" + RegistroProveedor.AUTORIDAD + RegistroProveedor.RUTA);
        Intent envio = new Intent(Intent.ACTION_SEND)
                .setType("text/plain")
                .putExtra(Intent.EXTRA_STREAM, uri)
                .putExtra(Intent.EXTRA_SUBJECT, "Registro de la boticaria")
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        // ClipData hace que el permiso temporal llegue también a la app que se elija
        envio.setClipData(ClipData.newUri(getContentResolver(), "registro", uri));
        try {
            startActivity(Intent.createChooser(envio, "Compartir el registro"));
        } catch (ActivityNotFoundException e) {
            Toast.makeText(this, "No encontré una app para compartir.", Toast.LENGTH_LONG).show();
        }
    }

    /**
     * Lo único que el panel puede pedirle a la app. El token NO se expone: el motor lo recibe solo
     * desde Java.
     */
    private final class Botica {
        @JavascriptInterface
        public String version() {
            return MotorService.VERSION_APP;
        }

        @JavascriptInterface
        public void bateria() {
            runOnUiThread(() -> Bateria.pedirSinAhorro(PrincipalActivity.this));
        }

        @JavascriptInterface
        public void compartirRegistro() {
            runOnUiThread(PrincipalActivity.this::compartirRegistro);
        }

        @JavascriptInterface
        public void apagar() {
            Ajustes.quiereEncendido(PrincipalActivity.this, false);
            stopService(new Intent(PrincipalActivity.this, MotorService.class));
            runOnUiThread(() -> aplicar(null));
        }

        @JavascriptInterface
        public void encender() {
            runOnUiThread(PrincipalActivity.this::encenderDesdeAqui);
        }

        /** Búsqueda manual: siempre muestra un resultado (hilo propio, no bloquea el WebView). */
        @JavascriptInterface
        public void buscarActualizacion() {
            Actualizaciones.buscarAhora(PrincipalActivity.this);
        }

        /** Última versión conocida (de la última consulta a GitHub), o "". */
        @JavascriptInterface
        public String versionDisponible() {
            return Actualizaciones.versionDisponible(PrincipalActivity.this);
        }
    }
}
