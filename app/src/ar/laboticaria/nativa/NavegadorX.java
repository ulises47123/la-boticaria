package ar.laboticaria.nativa;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.Typeface;
import android.net.Uri;
import android.net.http.SslError;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.Message;
import android.text.TextUtils;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.SslErrorHandler;
import android.webkit.WebBackForwardList;
import android.webkit.WebChromeClient;
import android.webkit.WebHistoryItem;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * Pantalla para iniciar sesión en X con el WebView del sistema. Solo navega por los dominios de X
 * y su login; el resto se abre en el navegador. Al tocar Listo guarda la sesión para el motor
 * (CuentaX.guardarSesion). Sin puente JS: la página de X no ve nada de la app.
 * Con el extra SITIO = TIKTOK hace lo mismo para TikTok (CuentaTikTok).
 *
 * Las ventanas emergentes (window.open, p. ej. "Continuar con Google") son WebViews hijas
 * superpuestas a la principal, que sigue viva detrás: así la página final puede avisarle con
 * window.opener y cerrarse. Las hijas usan los mismos ajustes y el mismo filtro de hosts.
 */
public class NavegadorX extends Activity {
    static final String SITIO = "sitio";
    static final String TIKTOK = "tiktok";
    private static final String INICIO = "https://x.com/i/flow/login";
    /** Lee el href del link de perfil (para saber el @usuario). "" si no está en la página. */
    private static final String JS_PERFIL =
            "(function(){var a=document.querySelector('a[data-testid=\"AppTabBar_Profile_Link\"]');"
                    + "return a?(a.getAttribute('href')||''):'';})()";
    private static final long ESPERA_JS_MS = 1500;
    private static final String AVISO_SIN_SESION =
            "No se encontró la sesión. Iniciá sesión y tocá Listo.";
    private static final String AVISO_FALLA_GOOGLE =
            "No se pudo completar con Google. Probá entrar con usuario, correo o teléfono.";
    private static final String AVISO_FALLA_VENTANA =
            "No se pudo cargar la ventana. Probá entrar con usuario, correo o teléfono.";
    /** Ventanas emergentes anidadas como máximo (login + algo que abra el login). */
    private static final int MAX_EMERGENTES = 3;

    private WebView web;
    /** Donde se apilan la principal (abajo) y las emergentes. */
    private FrameLayout lienzo;
    /** Dominio de la emergente de arriba (oculto si no hay ninguna). */
    private TextView dominio;
    /** Emergentes abiertas; la última es la que se ve. */
    private final List<Emergente> emergentes = new ArrayList<>();
    /** Ya quitadas de la pantalla, pendientes de destroy (fuera de sus propios callbacks). */
    private final List<WebView> porDestruir = new ArrayList<>();
    private boolean destruida;
    private Handler handler;
    /** Hay un Listo en curso (para no guardar dos veces). */
    private boolean enCurso;
    private boolean tiktok;

    @Override
    protected void onCreate(Bundle guardado) {
        super.onCreate(guardado);
        handler = new Handler(Looper.getMainLooper());
        tiktok = TIKTOK.equals(getIntent().getStringExtra(SITIO));

        LinearLayout raiz = new LinearLayout(this);
        raiz.setOrientation(LinearLayout.VERTICAL);
        raiz.setBackgroundColor(getColor(R.color.fondo));

        int m = dp(12);
        LinearLayout barra = new LinearLayout(this);
        barra.setOrientation(LinearLayout.HORIZONTAL);
        barra.setGravity(Gravity.CENTER_VERTICAL);
        barra.setPadding(m, m, m, m);

        TextView titulo = new TextView(this);
        titulo.setText(tiktok ? "Cuenta de TikTok" : "Cuenta de X");
        titulo.setTextSize(20);
        titulo.setTextColor(getColor(R.color.texto));
        titulo.setTypeface(titulo.getTypeface(), Typeface.BOLD);

        dominio = new TextView(this);
        dominio.setTextSize(13);
        dominio.setTextColor(getColor(R.color.texto));
        dominio.setSingleLine(true);
        dominio.setEllipsize(TextUtils.TruncateAt.START); // que siempre se vea el final del dominio
        dominio.setVisibility(View.GONE);

        LinearLayout textos = new LinearLayout(this);
        textos.setOrientation(LinearLayout.VERTICAL);
        textos.addView(titulo);
        textos.addView(dominio);
        barra.addView(textos, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));

        Button listo = new Button(this);
        listo.setText("Listo");
        listo.setAllCaps(false);
        listo.setTextColor(getColor(R.color.acento_texto));
        listo.setBackgroundResource(R.drawable.fondo_boton);
        listo.setOnClickListener(v -> listo(false));
        barra.addView(listo, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        raiz.addView(barra, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        web = new WebView(this);
        lienzo = new FrameLayout(this);
        lienzo.addView(web, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        raiz.addView(lienzo, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f));
        setContentView(raiz);

        configurarWeb(web);
        web.loadUrl(tiktok ? CuentaTikTok.INICIO : INICIO);
    }

    /** Ajustes comunes a la principal y a las emergentes. */
    @SuppressWarnings("deprecation")
    private void configurarWeb(WebView nueva) {
        CookieManager cookies = CookieManager.getInstance();
        cookies.setAcceptCookie(true);
        cookies.setAcceptThirdPartyCookies(nueva, true);

        WebSettings ajustes = nueva.getSettings();
        ajustes.setJavaScriptEnabled(true);
        ajustes.setDomStorageEnabled(true);
        ajustes.setDatabaseEnabled(true);
        // Sin «; wv»: X no tiene por qué tratar distinto a un WebView
        ajustes.setUserAgentString(ajustes.getUserAgentString().replace("; wv", ""));
        // window.open abre una ventana aparte (onCreateWindow). Las que no nacen de un toque las
        // sigue bloqueando el WebView (JavaScriptCanOpenWindowsAutomatically queda en false)
        ajustes.setSupportMultipleWindows(true);

        nueva.setWebViewClient(new Cliente());
        nueva.setWebChromeClient(new Ventanas());
    }

    private final class Cliente extends WebViewClient {
        @Override
        public boolean shouldOverrideUrlLoading(WebView vista, WebResourceRequest pedido) {
            if (destruida) return true;
            Uri url = pedido.getUrl();
            // El filtro es para la página que ve la persona. Un marco interno (p. ej. los de Google)
            // no se manda al navegador; si no es web, se descarta
            if (!pedido.isForMainFrame()) {
                if (esWeb(url) || esInterno(url)) return false;
                registrar("descartado en un marco " + sitio(url));
                return true;
            }
            if (!fueraDeXVa(url)) return false;
            cerrarSiVacia(vista);
            return true;
        }

        @Override
        public void onPageStarted(WebView vista, String url, Bitmap icono) {
            Emergente e = emergenteDe(vista);
            if (e == null || url == null) return;
            Uri u = Uri.parse(url);
            // La primera carga de una ventana nueva no siempre pasa por shouldOverrideUrlLoading
            if (!e.conContenido && esWeb(u) && !hostPermitido(u.getHost())) {
                vista.stopLoading();
                fueraDeXVa(u);
                cerrarSiVacia(vista);
                return;
            }
            anotarSitio(e, u);
        }

        @Override
        public void onPageCommitVisible(WebView vista, String url) {
            Emergente e = emergenteDe(vista);
            if (e == null || url == null) return;
            Uri u = Uri.parse(url);
            if (esWeb(u)) e.conContenido = true;
            anotarSitio(e, u);
        }

        // Los errores HTTP no se tocan: si Google rechaza el inicio, tiene que verse su mensaje
        @Override
        public void onReceivedError(WebView vista, WebResourceRequest pedido, WebResourceError error) {
            if (!pedido.isForMainFrame() || !esWeb(pedido.getUrl())) return;
            fallo(vista, pedido.getUrl(), "error " + error.getErrorCode());
        }

        @Override
        public void onReceivedSslError(WebView vista, SslErrorHandler respuesta, SslError error) {
            respuesta.cancel(); // nunca se ignora un certificado inválido
            Uri url = Uri.parse(error.getUrl());
            // Solo si es la página de la emergente (o aún no mostró nada) y no un recurso suelto
            Emergente e = emergenteDe(vista);
            if (e != null && (!e.conContenido || e.sitio.equals(sitio(url)))) fallo(vista, url, "certificado");
        }
    }

    private final class Ventanas extends WebChromeClient {
        @Override
        public boolean onCreateWindow(WebView origen, boolean dialogo, boolean porToque, Message resultado) {
            if (destruida || isFinishing()) return false;
            // Sin toque solo se acepta si la pide una página del propio inicio de sesión
            Uri actual = origen.getUrl() == null ? null : Uri.parse(origen.getUrl());
            if (!porToque && (actual == null || !hostPermitido(actual.getHost()))) {
                registrar("ventana emergente rechazada (sin toque)");
                return false;
            }
            // Las que estén por encima de quien la pide se reemplazan
            cerrarDesde(emergentes.indexOf(emergenteDe(origen)) + 1);
            if (emergentes.size() >= MAX_EMERGENTES) {
                registrar("ventana emergente rechazada (demasiadas)");
                return false;
            }
            WebView hija = new WebView(NavegadorX.this);
            configurarWeb(hija);
            Emergente e = new Emergente(hija);
            emergentes.add(e);
            lienzo.addView(hija, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
            hija.requestFocus();
            mostrarDominio();
            registrar("ventana emergente abierta (" + (porToque ? "con" : "sin") + " toque)");
            ((WebView.WebViewTransport) resultado.obj).setWebView(hija);
            resultado.sendToTarget();
            return true;
        }

        @Override
        public void onCloseWindow(WebView ventana) {
            Emergente e = emergenteDe(ventana);
            if (e == null) return;
            registrar("la página cerró la ventana emergente");
            cerrarDesde(emergentes.indexOf(e));
        }
    }

    private static final class Emergente {
        final WebView vista;
        /** Ya mostró alguna página web permitida (si no, al descartarle una carga queda vacía). */
        boolean conContenido;
        /** Esquema y host de su página, p. ej. "https://accounts.google.com". "" si aún no hay. */
        String sitio = "";
        String texto = "";

        Emergente(WebView vista) {
            this.vista = vista;
        }
    }

    private Emergente emergenteDe(WebView vista) {
        for (Emergente e : emergentes) {
            if (e.vista == vista) return e;
        }
        return null;
    }

    private void anotarSitio(Emergente e, Uri url) {
        if (!esWeb(url) || url.getHost() == null) return;
        String nuevo = sitio(url);
        if (nuevo.equals(e.sitio)) return;
        e.sitio = nuevo;
        e.texto = "http".equalsIgnoreCase(url.getScheme()) ? "Sin cifrar: " + url.getHost() : url.getHost();
        registrar("ventana emergente en " + nuevo);
        mostrarDominio();
    }

    private void mostrarDominio() {
        if (emergentes.isEmpty()) {
            dominio.setVisibility(View.GONE);
            return;
        }
        String texto = emergentes.get(emergentes.size() - 1).texto;
        dominio.setText(texto.isEmpty() ? "Cargando…" : texto);
        dominio.setVisibility(View.VISIBLE);
    }

    /** Cierra la emergente si se quedó sin nada que mostrar. */
    private void cerrarSiVacia(WebView vista) {
        Emergente e = emergenteDe(vista);
        if (e != null && !e.conContenido) cerrarDesde(emergentes.indexOf(e));
    }

    private void fallo(WebView vista, Uri url, String motivo) {
        Emergente e = emergenteDe(vista);
        if (destruida || e == null) return;
        registrar("la ventana emergente no cargó " + sitio(url) + " (" + motivo + ")");
        String host = url.getHost() == null ? "" : url.getHost().toLowerCase(Locale.ROOT);
        boolean google = host.startsWith("accounts.google.") || e.sitio.contains("://accounts.google.");
        Toast.makeText(this, google ? AVISO_FALLA_GOOGLE : AVISO_FALLA_VENTANA, Toast.LENGTH_LONG).show();
        cerrarDesde(emergentes.indexOf(e));
    }

    /** Cierra las emergentes desde la posición dada hasta la de arriba. */
    private void cerrarDesde(int posicion) {
        if (posicion < 0 || posicion >= emergentes.size()) return;
        while (emergentes.size() > posicion) {
            WebView vista = emergentes.remove(emergentes.size() - 1).vista;
            vista.stopLoading();
            lienzo.removeView(vista);
            porDestruir.add(vista);
            registrar("ventana emergente cerrada");
        }
        // Puede llamarse desde un callback de la propia vista: se destruye después
        handler.post(this::destruirCerradas);
        (emergentes.isEmpty() ? web : emergentes.get(emergentes.size() - 1).vista).requestFocus();
        mostrarDominio();
    }

    private void destruirCerradas() {
        for (WebView vista : porDestruir) vista.destroy();
        porDestruir.clear();
    }

    /** true = el WebView no carga la URL (se abre afuera o se descarta). */
    private boolean fueraDeXVa(Uri url) {
        if (esInterno(url)) return false;
        if (esWeb(url) && hostPermitido(url.getHost())) return false;
        // TikTok insiste en abrir su propia app (snssdk…://): se descarta para no perder el inicio de sesión
        if (tiktok && !esWeb(url)) {
            registrar("descartado " + sitio(url));
            return true;
        }
        registrar("abierto afuera " + sitio(url));
        abrirAfuera(url.toString());
        return true;
    }

    private static String esquema(Uri url) {
        return url.getScheme() == null ? "" : url.getScheme().toLowerCase(Locale.ROOT);
    }

    private static boolean esWeb(Uri url) {
        String e = esquema(url);
        return e.equals("http") || e.equals("https");
    }

    private static boolean esInterno(Uri url) {
        String e = esquema(url);
        return e.equals("about") || e.equals("blob") || e.equals("data");
    }

    /** Lo único de una URL que va al registro: esquema y host. */
    private static String sitio(Uri url) {
        String host = url.isHierarchical() ? url.getHost() : null;
        return esquema(url) + (host == null ? ":" : "://" + host.toLowerCase(Locale.ROOT));
    }

    private void registrar(String texto) {
        Registro.linea(this, "Navegador " + (tiktok ? "TikTok" : "X") + ": " + texto + ".");
    }

    private boolean hostPermitido(String host) {
        if (host == null) return false;
        if (tiktok) return CuentaTikTok.hostPermitido(host);
        String h = host.toLowerCase(Locale.ROOT);
        return h.equals("x.com") || h.endsWith(".x.com")
                || h.equals("twitter.com") || h.endsWith(".twitter.com")
                || h.equals("twimg.com") || h.endsWith(".twimg.com")
                || h.equals("appleid.apple.com")
                || h.equals("accounts.google.com");
    }

    private void abrirAfuera(String url) {
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
        } catch (ActivityNotFoundException e) {
            Toast.makeText(this, "No encontré una app para abrir ese enlace.", Toast.LENGTH_LONG).show();
        }
    }

    @Override
    public void onBackPressed() {
        if (!emergentes.isEmpty()) {
            WebView arriba = emergentes.get(emergentes.size() - 1).vista;
            if (puedeRetroceder(arriba)) {
                arriba.goBack();
            } else {
                cerrarDesde(emergentes.size() - 1);
            }
        } else if (web.canGoBack()) {
            web.goBack();
        } else {
            // Sin historial: se guarda y se sale, como Listo (sin quedar atrapada si no hay sesión)
            listo(true);
        }
    }

    /** Retroceder a la página en blanco con la que nace una emergente la dejaría vacía. */
    private static boolean puedeRetroceder(WebView vista) {
        if (!vista.canGoBack()) return false;
        WebBackForwardList historial = vista.copyBackForwardList();
        WebHistoryItem anterior = historial.getItemAtIndex(historial.getCurrentIndex() - 1);
        return anterior != null && !"about:blank".equals(anterior.getUrl());
    }

    /**
     * Listo: flush de cookies, lee el perfil de la página (si se puede, con tope de espera) y
     * guarda la sesión en segundo plano. salirSiFalla: si no hay sesión, igual se cierra.
     */
    private void listo(boolean salirSiFalla) {
        if (enCurso) return;
        enCurso = true;
        CookieManager.getInstance().flush();
        final boolean[] usado = {false};
        final Runnable tope = () -> {
            if (usado[0]) return;
            usado[0] = true;
            terminar("", salirSiFalla);
        };
        handler.postDelayed(tope, ESPERA_JS_MS);
        web.evaluateJavascript(JS_PERFIL, valor -> {
            if (usado[0] || destruida) return;
            usado[0] = true;
            handler.removeCallbacks(tope);
            terminar(hrefDe(valor), salirSiFalla);
        });
    }

    /** evaluateJavascript devuelve un JSON: "\"/usuario\"", null o "\"\"". */
    private static String hrefDe(String valor) {
        if (valor == null || valor.length() < 2 || !valor.startsWith("\"") || !valor.endsWith("\"")) return "";
        return valor.substring(1, valor.length() - 1);
    }

    private void terminar(String perfilHref, boolean salirSiFalla) {
        final Context app = getApplicationContext();
        new Thread(() -> {
            final boolean ok = tiktok ? CuentaTikTok.guardarSesion(app) : CuentaX.guardarSesion(app, perfilHref);
            runOnUiThread(() -> {
                if (destruida) return;
                if (ok) {
                    finish();
                    return;
                }
                Toast.makeText(this, AVISO_SIN_SESION, Toast.LENGTH_LONG).show();
                if (salirSiFalla) {
                    finish();
                } else {
                    enCurso = false; // se puede volver a tocar Listo después de iniciar sesión
                }
            });
        }, "cuenta-x-guardar").start();
    }

    @Override
    protected void onPause() {
        web.onPause();
        for (Emergente e : emergentes) e.vista.onPause();
        super.onPause();
    }

    @Override
    protected void onResume() {
        super.onResume();
        web.onResume();
        for (Emergente e : emergentes) e.vista.onResume();
    }

    @Override
    protected void onDestroy() {
        destruida = true;
        handler.removeCallbacksAndMessages(null);
        // Primero las emergentes (de arriba abajo) y al final la principal, ya fuera de la pantalla
        for (int i = emergentes.size() - 1; i >= 0; i--) porDestruir.add(emergentes.get(i).vista);
        emergentes.clear();
        porDestruir.add(web);
        lienzo.removeAllViews();
        destruirCerradas();
        super.onDestroy();
    }

    private int dp(int v) {
        return Math.round(v * getResources().getDisplayMetrics().density);
    }
}
