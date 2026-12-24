package ar.laboticaria.nativa;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.graphics.Typeface;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.view.Gravity;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;

import java.util.Locale;

/**
 * Pantalla para iniciar sesión en X con el WebView del sistema. Solo navega por los dominios de X
 * y su login; el resto se abre en el navegador. Al tocar Listo guarda la sesión para el motor
 * (CuentaX.guardarSesion). Sin puente JS: la página de X no ve nada de la app.
 * Con el extra SITIO = TIKTOK hace lo mismo para TikTok (CuentaTikTok).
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

    private WebView web;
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
        barra.addView(titulo, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));

        Button listo = new Button(this);
        listo.setText("Listo");
        listo.setAllCaps(false);
        listo.setTextColor(getColor(R.color.acento_texto));
        listo.setBackgroundResource(R.drawable.fondo_boton);
        listo.setOnClickListener(v -> listo(false));
        barra.addView(listo, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        raiz.addView(barra, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        web = new WebView(this);
        raiz.addView(web, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f));
        setContentView(raiz);

        configurarWeb();
        web.loadUrl(tiktok ? CuentaTikTok.INICIO : INICIO);
    }

    @SuppressWarnings("deprecation")
    private void configurarWeb() {
        CookieManager cookies = CookieManager.getInstance();
        cookies.setAcceptCookie(true);
        cookies.setAcceptThirdPartyCookies(web, true);

        WebSettings ajustes = web.getSettings();
        ajustes.setJavaScriptEnabled(true);
        ajustes.setDomStorageEnabled(true);
        ajustes.setDatabaseEnabled(true);
        // Sin «; wv»: X no tiene por qué tratar distinto a un WebView
        ajustes.setUserAgentString(ajustes.getUserAgentString().replace("; wv", ""));

        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView vista, WebResourceRequest pedido) {
                return fueraDeXVa(pedido.getUrl());
            }
        });
    }

    /** true = el WebView no carga la URL (se abre afuera o se descarta). */
    private boolean fueraDeXVa(Uri url) {
        String esquema = url.getScheme() == null ? "" : url.getScheme().toLowerCase(Locale.ROOT);
        if (esquema.equals("about") || esquema.equals("blob") || esquema.equals("data")) return false;
        if ((esquema.equals("http") || esquema.equals("https")) && hostPermitido(url.getHost())) return false;
        // TikTok insiste en abrir su propia app (snssdk…://): se descarta para no perder el inicio de sesión
        if (tiktok && !esquema.equals("http") && !esquema.equals("https")) return true;
        abrirAfuera(url.toString());
        return true;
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
        if (web.canGoBack()) {
            web.goBack();
        } else {
            // Sin historial: se guarda y se sale, como Listo (sin quedar atrapada si no hay sesión)
            listo(true);
        }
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
            if (usado[0]) return;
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
        super.onPause();
    }

    @Override
    protected void onResume() {
        super.onResume();
        web.onResume();
    }

    @Override
    protected void onDestroy() {
        handler.removeCallbacksAndMessages(null);
        web.destroy();
        super.onDestroy();
    }

    private int dp(int v) {
        return Math.round(v * getResources().getDisplayMetrics().density);
    }
}
