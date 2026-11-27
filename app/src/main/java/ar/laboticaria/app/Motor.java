package ar.laboticaria.app;

import android.app.Activity;
import android.content.Context;
import android.content.SharedPreferences;

import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.security.SecureRandom;

/**
 * El "motor" es lo que hace correr al bot en el teléfono. La pantalla solo conoce esta clase:
 * no sabe si el bot corre dentro de Termux o empaquetado dentro de la app.
 *
 * En todos los casos el bot lo maneja el mismo guardián (termux/capa/guardian.mjs), que atiende
 * en 127.0.0.1 con una clave; por eso consultar el estado, vincular y apagar se resuelven acá.
 * Cada motor solo tiene que decir cómo se instala y cómo se enciende.
 */
abstract class Motor {
    private static final String DIRECCION = "http://127.0.0.1:8766";
    protected final Context app;

    /** Cuánto va de la actualización (0 a 100), para la barrita de la pantalla. */
    static volatile int avance;
    /** Si la actualización falló: lo último que escribió el instalador. null si no falló. */
    static volatile String problemaActualizando;

    protected Motor(Context c) {
        app = c.getApplicationContext();
    }

    /** El motor que usa esta versión. El día que el bot venga dentro del APK, se elige acá. */
    static Motor elegir(Context c) {
        return new MotorTermux(c);
    }

    // ---------- lo propio de cada motor ----------

    /** null si está todo para poder encender; si no, qué falta, dicho para el usuario. */
    abstract String queFalta();

    /** Permiso de Android que hay que pedir antes de encender o instalar (o null). */
    abstract String permiso();

    /** Pide que arranque. true si el pedido salió; que el bot quede encendido se ve con estado(). */
    abstract boolean encender();

    /** Pide que arranque solo lo necesario para el panel de control, sin encender el bot. */
    abstract boolean encenderPanel();

    /** Instala el bot sin que el usuario escriba nada. false si este motor no puede hacerlo solo. */
    abstract boolean instalar();

    /** Para instalar a mano: el comando que hay que pegar (o null si no aplica). */
    abstract String comandoInstalar() throws IOException;

    /** Muestra la ventana donde se ve la instalación, si la hay. */
    abstract void mostrarInstalacion(Activity pantalla);

    /**
     * Reemplaza el bot instalado por el que viene en esta app, sin que el usuario tenga que pegar
     * nada (sirve para los que ya tenían una versión vieja andando). Conserva la vinculación de
     * WhatsApp, la configuración y las monedas. false si no se pudo pedir.
     */
    abstract boolean actualizar();

    /** Explicación corta de dónde corre, para mostrar en la pantalla. */
    abstract String descripcion();

    // ---------- lo común: hablar con el guardián ----------

    static SharedPreferences ajustes(Context c) {
        return c.getSharedPreferences("ajustes", Context.MODE_PRIVATE);
    }

    /** La clave la inventa la app una sola vez y se la pasa al guardián al instalar o encender. */
    String clave() {
        SharedPreferences ajustes = ajustes(app);
        String clave = ajustes.getString("clave", null);
        if (clave == null) {
            byte[] azar = new byte[16];
            new SecureRandom().nextBytes(azar);
            StringBuilder s = new StringBuilder();
            for (byte b : azar) s.append(String.format("%02x", b & 0xFF));
            clave = s.toString();
            ajustes.edit().putString("clave", clave).apply();
        }
        return clave;
    }

    /**
     * Estado del bot, o null si está apagado. Si está encendido con otra clave (pasa si se
     * reinstaló la app) devuelve un estado con "error" = "clave".
     */
    JSONObject estado() {
        try {
            JSONObject r = pedir("GET", "/estado", null, 1500, 4000);
            return r.optBoolean("bot") || claveVieja(r) ? r : null;
        } catch (Exception e) {
            return null;
        }
    }

    /** La versión del bot que viene dentro de esta app (la escribe el compilador). */
    String versionEmpaquetada() {
        try (InputStream in = app.getAssets().open("version.txt")) {
            return new String(leerTodo(in), "UTF-8").trim();
        } catch (IOException e) {
            return "";
        }
    }

    /** Si el bot que está andando es de otra versión que el de esta app (las viejas no la dicen). */
    boolean desactualizado(JSONObject estado) {
        if (estado == null || claveVieja(estado)) return false;
        String empaquetada = versionEmpaquetada();
        return !empaquetada.isEmpty() && !empaquetada.equals(estado.optString("version", ""));
    }

    static boolean claveVieja(JSONObject estado) {
        return estado != null && "clave".equals(estado.optString("error"));
    }

    /** El guardián está andando solo para el panel: el bot está apagado. */
    static boolean soloPanel(JSONObject estado) {
        return estado != null && !claveVieja(estado) && estado.optBoolean("soloPanel", false);
    }

    /** Enciende y espera hasta que el guardián conteste. null si no arrancó. */
    JSONObject encenderYEsperar() {
        JSONObject r = estado();
        if (soloPanel(r)) {
            // el guardián ya está andando para el panel: solo falta prender el bot
            try {
                return pedir("POST", "/encender", new JSONObject(), 3000, 8000);
            } catch (Exception e) {
                return r;
            }
        }
        if ((r != null && !claveVieja(r)) || !encender()) return r;
        return esperarGuardian(r);
    }

    /**
     * Deja listo el panel de control sin encender el bot: si el guardián no está andando, lo
     * arranca en modo «solo panel». null si no contestó.
     */
    JSONObject abrirPanelYEsperar() {
        JSONObject r = estado();
        if ((r != null && !claveVieja(r)) || !encenderPanel()) return r;
        return esperarGuardian(r);
    }

    private JSONObject esperarGuardian(JSONObject r) {
        for (int i = 0; i < 25; i++) {
            try {
                Thread.sleep(600);
            } catch (InterruptedException e) {
                return r;
            }
            r = estado();
            if (r != null && !claveVieja(r)) break;
        }
        return r;
    }

    JSONObject vincular(String numero) throws Exception {
        return pedir("POST", "/vincular", new JSONObject().put("numero", numero), 3000, 20000);
    }

    JSONObject cancelar() throws Exception {
        return pedir("POST", "/cancelar", new JSONObject(), 3000, 10000);
    }

    JSONObject cerrarSesion() throws Exception {
        return pedir("POST", "/cerrar-sesion", new JSONObject(), 3000, 20000);
    }

    JSONObject apagar() throws Exception {
        return pedir("POST", "/apagar", new JSONObject(), 3000, 8000);
    }

    /** Si el guardián contesta con un error devuelve igual el JSON (trae "error" y "mensaje"). */
    private JSONObject pedir(String metodo, String ruta, JSONObject cuerpo, int msConectar, int msLeer) throws Exception {
        Respuesta r = pedirTexto(metodo, ruta, cuerpo == null ? null : cuerpo.toString(), msConectar, msLeer);
        try {
            return new JSONObject(r.texto);
        } catch (Exception e) {
            throw new IOException("Respuesta rara");
        }
    }

    /** Respuesta cruda del guardián (la usa el panel). */
    static final class Respuesta {
        final int codigo;
        final String texto;

        Respuesta(int codigo, String texto) {
            this.codigo = codigo;
            this.texto = texto;
        }
    }

    Respuesta pedirTexto(String metodo, String ruta, String cuerpo, int msLeer) throws Exception {
        return pedirTexto(metodo, ruta, cuerpo, 3000, msLeer);
    }

    private Respuesta pedirTexto(String metodo, String ruta, String cuerpo, int msConectar, int msLeer) throws Exception {
        HttpURLConnection con = (HttpURLConnection) new URL(DIRECCION + ruta).openConnection();
        try {
            con.setRequestMethod(metodo);
            con.setConnectTimeout(msConectar);
            con.setReadTimeout(msLeer);
            con.setUseCaches(false);
            con.setRequestProperty("X-Clave", clave());
            if (cuerpo != null && !cuerpo.isEmpty() && !"GET".equals(metodo)) {
                byte[] datos = cuerpo.getBytes("UTF-8");
                con.setDoOutput(true);
                con.setRequestProperty("Content-Type", "application/json");
                con.setFixedLengthStreamingMode(datos.length);
                try (OutputStream out = con.getOutputStream()) {
                    out.write(datos);
                }
            }
            int codigo = con.getResponseCode();
            InputStream in = codigo >= 400 ? con.getErrorStream() : con.getInputStream();
            String texto = in == null ? "" : new String(leerTodo(in), "UTF-8");
            return new Respuesta(codigo, texto);
        } finally {
            con.disconnect();
        }
    }

    static byte[] leerTodo(InputStream in) throws IOException {
        ByteArrayOutputStream bos = new ByteArrayOutputStream();
        byte[] buf = new byte[16384];
        int n;
        while ((n = in.read(buf)) > 0) bos.write(buf, 0, n);
        return bos.toByteArray();
    }
}
