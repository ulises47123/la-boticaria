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
import android.provider.DocumentsContract;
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

import org.json.JSONException;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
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
    /** Código del pedido «Guardar como» para un archivo del motor (Botica.guardarDelMotor). */
    private static final int CODIGO_GUARDAR = 43;
    /** Rutas del motor que se pueden guardar con «Guardar como». Cualquier otra se ignora. */
    private static final String[] RUTAS_GUARDABLES = {"/respaldo/exportar", "/propios/exportar"};

    /** Lo que espera el WebView con la elección del selector de archivos (null = cancelado). */
    private ValueCallback<Uri[]> selectorPendiente;
    /** Ruta del motor que se va a guardar mientras el usuario elige el destino (null = ninguna). */
    private String rutaParaGuardar;
    /** Hay una descarga del motor en curso (se escribe el archivo en segundo plano). */
    private boolean guardandoDelMotor;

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
        // Si Android recreó la Activity con «Guardar como» abierto, se recupera la ruta pedida
        if (guardado != null) rutaParaGuardar = guardado.getString("rutaParaGuardar");
        construirPantalla();
        CuentaX.revisarLimpiezaAuto(this); // limpieza de caché semanal (si está activa)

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
    protected void onSaveInstanceState(Bundle estado) {
        super.onSaveInstanceState(estado);
        estado.putString("rutaParaGuardar", rutaParaGuardar);
    }

    @Override
    @SuppressWarnings("deprecation")
    protected void onActivityResult(int codigo, int resultado, Intent datos) {
        super.onActivityResult(codigo, resultado, datos);
        if (codigo == CODIGO_GUARDAR) {
            resultadoGuardarDelMotor(resultado, datos);
            return;
        }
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

    /** Abre «Guardar como» (hilo de la interfaz). Si ya hay una descarga o un pedido, no abre otro. */
    private void abrirGuardarDelMotor(String ruta, String nombre) {
        if (rutaParaGuardar != null || guardandoDelMotor) {
            alGuardarDelMotor(false, "Ya hay un archivo guardándose. Esperá a que termine.");
            return;
        }
        Intent pedido = new Intent(Intent.ACTION_CREATE_DOCUMENT)
                .addCategory(Intent.CATEGORY_OPENABLE)
                .setType("application/zip")
                .putExtra(Intent.EXTRA_TITLE, nombre);
        rutaParaGuardar = ruta;
        try {
            startActivityForResult(pedido, CODIGO_GUARDAR);
        } catch (ActivityNotFoundException e) {
            rutaParaGuardar = null;
            alGuardarDelMotor(false, "No encontré dónde guardar el archivo en este celular.");
        }
    }

    /**
     * Llega la elección de «Guardar como». Sin destino (cancelado) avisa sin mensaje; con destino baja
     * la ruta del motor en un hilo propio y escribe el archivo ahí.
     */
    private void resultadoGuardarDelMotor(int resultado, Intent datos) {
        final String ruta = rutaParaGuardar;
        rutaParaGuardar = null;
        final Uri destino = resultado == RESULT_OK && datos != null ? datos.getData() : null;
        if (ruta == null || destino == null) {
            alGuardarDelMotor(false, "");
            return;
        }
        guardandoDelMotor = true;
        new Thread(() -> {
            String error = null;
            try {
                copiarDelMotor(ruta, destino);
            } catch (ErrorDelMotor e) {
                error = e.getMessage();
            } catch (IOException | RuntimeException e) {
                error = "Se cortó la conexión con la boticaria. Probá de nuevo.";
            }
            if (error != null) borrarDocumento(destino); // no dejar un archivo a medio escribir
            final String fin = error;
            runOnUiThread(() -> terminarGuardarDelMotor(fin));
        }, "guardar-motor").start();
    }

    /** Baja ruta (con X-Clave) desde el motor y la escribe en destino. Lanza error si algo falla. */
    private void copiarDelMotor(String ruta, Uri destino) throws IOException, ErrorDelMotor {
        HttpURLConnection con = (HttpURLConnection) new URL(BASE + ruta).openConnection();
        try {
            con.setConnectTimeout(5000);
            con.setReadTimeout(60000);
            con.setUseCaches(false);
            con.setRequestProperty("X-Clave", Ajustes.token(this));
            int codigo = con.getResponseCode();
            if (codigo != 200) throw new ErrorDelMotor(motivoHttp(con, codigo));
            long total = con.getContentLengthLong();
            long copiados = 0;
            try (InputStream in = con.getInputStream();
                 OutputStream out = getContentResolver().openOutputStream(destino, "wt")) {
                if (out == null) throw new IOException("El destino no se puede abrir.");
                byte[] bloque = new byte[64 * 1024];
                int n;
                while ((n = in.read(bloque)) != -1) {
                    out.write(bloque, 0, n);
                    copiados += n;
                }
            }
            if (total > 0 && copiados != total) throw new ErrorDelMotor("La copia se cortó. Probá de nuevo.");
            if (copiados == 0) throw new ErrorDelMotor("La boticaria no devolvió datos. Probá de nuevo.");
        } finally {
            con.disconnect();
        }
    }

    /** El motor responde { "error": "..." } cuando falla: se muestra ese texto, o el código. */
    private static String motivoHttp(HttpURLConnection con, int codigo) {
        try (InputStream err = con.getErrorStream()) {
            if (err != null) {
                ByteArrayOutputStream bos = new ByteArrayOutputStream();
                byte[] b = new byte[1024];
                int n;
                while (bos.size() < 16 * 1024 && (n = err.read(b)) != -1) bos.write(b, 0, n);
                String error = new JSONObject(bos.toString("UTF-8")).optString("error", "");
                if (!error.isEmpty()) return error;
            }
        } catch (IOException | JSONException e) {
            // sin detalle legible: sale el código
        }
        return "La boticaria respondió con error " + codigo + ".";
    }

    /** Termina la descarga: avisa al panel (hilo de la interfaz). error == null: salió bien. */
    private void terminarGuardarDelMotor(String error) {
        guardandoDelMotor = false;
        if (error == null) alGuardarDelMotor(true, "Archivo guardado.");
        else alGuardarDelMotor(false, error);
    }

    /** Llama a window.alGuardarDelMotor(ok, mensaje) en el panel. Hilo de la interfaz. */
    private void alGuardarDelMotor(boolean ok, String mensaje) {
        if (web == null || isFinishing() || isDestroyed()) return;
        web.evaluateJavascript("window.alGuardarDelMotor && window.alGuardarDelMotor(" + ok + ", "
                + JSONObject.quote(mensaje) + ")", null);
    }

    /** Borra un documento que se creó en «Guardar como» y quedó a medias. Si no se puede, se deja. */
    private void borrarDocumento(Uri documento) {
        try {
            DocumentsContract.deleteDocument(getContentResolver(), documento);
        } catch (Exception e) {
            // no se pudo borrar: queda el archivo vacío o incompleto en el destino elegido
        }
    }

    /** Solo las rutas de respaldo y de comandos propios, sin «..», sin esquema ni caracteres de control. */
    static boolean rutaGuardableValida(String ruta) {
        if (ruta == null || ruta.contains("..") || ruta.contains("://")) return false;
        for (char c : ruta.toCharArray()) {
            if (c < 0x20 || c == 0x7f) return false;
        }
        for (String base : RUTAS_GUARDABLES) {
            if (ruta.equals(base) || ruta.startsWith(base + "?")) return true;
        }
        return false;
    }

    /** Nombre seguro para «Guardar como»: solo letras, números, puntos, guiones y espacios; termina en .zip. */
    static String nombreGuardable(String sugerido) {
        String s = sugerido == null ? "" : sugerido.replaceAll("[^A-Za-z0-9._ -]", "_").trim();
        s = s.replaceAll("^[. ]+", "");
        if (s.length() > 80) s = s.substring(0, 80);
        if (s.isEmpty()) s = "respaldo";
        if (!s.toLowerCase(Locale.ROOT).endsWith(".zip")) s = s + ".zip";
        return s;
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
                        if (mime == null && t.equals(".zip")) mime = "application/zip"; // por si el mapa del sistema no lo trae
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
        Alarmas.sincronizar(this);
        // Si está sonando una alarma (por ejemplo, sin permiso de notificaciones), mostrar cómo apagarla.
        if (AlarmaServicio.sonando != null) startActivity(new Intent(this, AlarmaActivity.class));
        visible = true;
        desdeReanudar = SystemClock.elapsedRealtime();
        if (Ajustes.quiereEncendido(this) && !MotorService.corriendo) {
            MotorService.arrancar(this); // si el sistema lo cerró, esto lo vuelve a levantar
        }
        iniciarSonda();
        // Al volver de la pantalla de X, el panel puede refrescar el estado de la cuenta
        if (web != null) web.evaluateJavascript("window.alVolverCuentaX && alVolverCuentaX()", null);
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

    /** Un error de la descarga del motor con el motivo en español, para mostrarlo tal cual. */
    private static final class ErrorDelMotor extends Exception {
        ErrorDelMotor(String mensaje) {
            super(mensaje);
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

        /**
         * Abre «Guardar como» y, si la persona elige destino, escribe ahí lo que devuelve el motor
         * en ruta (solo /respaldo/exportar o /propios/exportar). Termina con window.alGuardarDelMotor.
         * Llega en otro hilo: el Intent se lanza en el de la interfaz.
         */
        @JavascriptInterface
        public void guardarDelMotor(String ruta, String nombreSugerido) {
            if (!rutaGuardableValida(ruta)) return;
            final String nombre = nombreGuardable(nombreSugerido);
            runOnUiThread(() -> abrirGuardarDelMotor(ruta, nombre));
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

        /** Abre la pantalla de inicio de sesión en X (NavegadorX). */
        @JavascriptInterface
        public void abrirNavegadorX() {
            runOnUiThread(() -> startActivity(new Intent(PrincipalActivity.this, NavegadorX.class)));
        }

        /** Abre la misma pantalla para iniciar sesión en TikTok. */
        @JavascriptInterface
        public void abrirNavegadorTikTok() {
            runOnUiThread(() -> startActivity(new Intent(PrincipalActivity.this, NavegadorX.class)
                    .putExtra(NavegadorX.SITIO, NavegadorX.TIKTOK)));
        }

        /** Quita la sesión de TikTok de la app (la de X no se toca). */
        @JavascriptInterface
        public boolean cerrarSesionTikTok() {
            return CuentaTikTok.cerrarSesion(PrincipalActivity.this);
        }

        /** {"sesion","usuario","cache_bytes","auto_limpieza","ultima_limpieza"} */
        @JavascriptInterface
        public String estadoCuentaX() {
            return CuentaX.estadoJson(PrincipalActivity.this);
        }

        /** Borra cookies y datos web, restaura la clave del panel y quita cookies.txt. */
        @JavascriptInterface
        public boolean cerrarSesionX() {
            return CuentaX.cerrarSesion(PrincipalActivity.this);
        }

        /** Borra la caché del navegador (conserva la sesión). Devuelve los bytes que quedan. */
        @JavascriptInterface
        public long borrarCacheNavegador() {
            return CuentaX.borrarCache(PrincipalActivity.this);
        }

        @JavascriptInterface
        public void setAutoLimpieza(boolean encendida) {
            CuentaX.setAutoLimpieza(PrincipalActivity.this, encendida);
        }
    }
}
