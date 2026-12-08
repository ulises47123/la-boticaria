package ar.laboticaria.nativa;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageInfo;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import android.view.ViewGroup;
import android.widget.CheckBox;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
import android.widget.Toast;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.SocketTimeoutException;
import java.net.URL;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.atomic.AtomicBoolean;

/**
 * Actualizaciones desde GitHub Releases. Consulta la última versión publicada, compara con la que
 * corre (Version.NOMBRE), descarga el APK de la arquitectura del celular, verifica el paquete y lo
 * entrega al instalador del sistema. La firma la verifica Android: la actualización conserva datos
 * y la sesión de WhatsApp porque es la misma firma.
 *
 * Al abrir la app avisa como mucho una vez, en segundo plano, y en silencio si no hay conexión.
 * El botón del panel (puente «Botica.buscarActualizacion») siempre muestra un resultado.
 */
final class Actualizaciones {
    /** Repositorio de GitHub con las versiones publicadas («dueño/repo»). Si se muda, cambiar solo esto. */
    static final String REPOSITORIO = "ulises47123/la-boticaria";

    static final String NOMBRE_APK = "la-boticaria.apk";
    /** La lista (no solo «latest»): el repo también tiene releases de la app vieja. */
    private static final String URL_LISTA = "https://api.github.com/repos/" + REPOSITORIO + "/releases?per_page=30";
    private static final String ARCHIVO = "actualizaciones";
    private static final String K_DISPONIBLE = "versionDisponible";
    private static final String K_OMITIDA = "omitida";
    private static final String CANCELADA = "Descarga cancelada.";

    private Actualizaciones() {
    }

    /** Un error con el motivo en español, para mostrarlo tal cual. */
    static final class ErrorActualizacion extends Exception {
        ErrorActualizacion(String mensaje) {
            super(mensaje);
        }
    }

    /** Lo que dice GitHub sobre la última versión, ya interpretado. */
    static final class Resultado {
        final String version;       // sin la «v» inicial
        final String nombreApk;     // null si la versión no trae APK para esta arquitectura
        final String url;           // null si no hay APK
        final String arquitectura;  // «arm64» o «arm32»
        final boolean hayNueva;     // mayor que la versión que corre ahora

        Resultado(String version, String nombreApk, String url, String arquitectura, boolean hayNueva) {
            this.version = version;
            this.nombreApk = nombreApk;
            this.url = url;
            this.arquitectura = arquitectura;
            this.hayNueva = hayNueva;
        }
    }

    interface Progreso {
        /** Porcentaje 0-100, o -1 si no se sabe el tamaño. */
        void al(int porcentaje);
    }

    // ---------- puntos de entrada ----------

    /** Al abrir la app: comprueba en segundo plano y avisa solo si hay una versión que no se omitió. */
    static void alAbrir(final Activity a) {
        new Thread(() -> {
            try {
                Resultado r = consultar(a);
                if (!r.hayNueva) return;
                String omitida = prefs(a).getString(K_OMITIDA, null);
                if (omitida != null && Versiones.comparar(r.version, omitida) <= 0) return;
                ui(a, () -> cartel(a, r, true));
            } catch (ErrorActualizacion | RuntimeException e) {
                // sin conexión o GitHub caído: al abrir la app no se molesta a nadie
            }
        }, "actualizacion-aviso").start();
    }

    /** Botón «Actualización» del panel: siempre muestra un resultado y no mira «No volver a mostrar». */
    static void buscarAhora(final Activity a) {
        new Thread(() -> {
            try {
                final Resultado r = consultar(a);
                ui(a, () -> {
                    if (r.hayNueva) {
                        cartel(a, r, false);
                    } else {
                        aviso(a, "Actualización", "Ya tenés la última versión (" + Version.NOMBRE + ").");
                    }
                });
            } catch (ErrorActualizacion e) {
                final String motivo = e.getMessage();
                ui(a, () -> aviso(a, "Actualización", "No se pudo comprobar. " + motivo));
            } catch (RuntimeException e) {
                ui(a, () -> aviso(a, "Actualización", "No se pudo comprobar por un error inesperado."));
            }
        }, "actualizacion-manual").start();
    }

    /** Última versión conocida (la de la última consulta) o "". */
    static String versionDisponible(Context c) {
        return prefs(c).getString(K_DISPONIBLE, "");
    }

    // ---------- consulta a GitHub ----------

    /**
     * Busca, entre los releases publicados (sin borradores ni prereleases), el asset de esta app con
     * la versión más alta para la arquitectura del celular. La versión sale del NOMBRE del asset
     * (la-boticaria-nativa-<versión>-<arq>.apk), no del tag.
     */
    static Resultado consultar(Context c) throws ErrorActualizacion {
        HttpURLConnection con = null;
        try {
            con = (HttpURLConnection) new URL(URL_LISTA).openConnection();
            con.setConnectTimeout(8000);
            con.setReadTimeout(10000);
            con.setUseCaches(false);
            con.setRequestProperty("Accept", "application/vnd.github+json");
            con.setRequestProperty("User-Agent", "la-boticaria");
            int codigo = con.getResponseCode();
            if (codigo == 404) {
                throw new ErrorActualizacion("GitHub no encontró las versiones publicadas (error 404).");
            }
            if (codigo == 403 || codigo == 429) {
                throw new ErrorActualizacion("GitHub limitó las consultas por ahora (error " + codigo + "). Probá más tarde.");
            }
            if (codigo != 200) {
                throw new ErrorActualizacion("GitHub respondió con error " + codigo + ".");
            }

            JSONArray releases = new JSONArray(leer(con.getInputStream()));
            String arq = arquitectura(c);
            List<String> nombres = new ArrayList<>();
            List<String> urls = new ArrayList<>();
            List<Boolean> validos = new ArrayList<>();
            for (int r = 0; r < releases.length(); r++) {
                JSONObject rel = releases.optJSONObject(r);
                if (rel == null) continue;
                boolean descartable = rel.optBoolean("draft", false) || rel.optBoolean("prerelease", false);
                JSONArray assets = rel.optJSONArray("assets");
                if (assets == null) continue;
                for (int i = 0; i < assets.length(); i++) {
                    JSONObject o = assets.optJSONObject(i);
                    if (o == null) continue;
                    nombres.add(o.optString("name", ""));
                    urls.add(o.optString("browser_download_url", ""));
                    validos.add(!descartable);
                }
            }
            int idx = Versiones.elegirMejor(arq, nombres, validos);
            if (idx < 0) {
                // ningún release trae un APK de esta app: no hay nada que ofrecer
                return new Resultado(null, null, null, arq, false);
            }
            String version = Versiones.versionDeAsset(arq, nombres.get(idx));
            String url = urls.get(idx);
            if (!url.startsWith("https://")) {
                throw new ErrorActualizacion("El enlace de descarga publicado no es HTTPS.");
            }

            prefs(c).edit().putString(K_DISPONIBLE, version).commit();
            return new Resultado(version, nombres.get(idx), url, arq,
                    Versiones.comparar(version, Version.NOMBRE) > 0);
        } catch (SocketTimeoutException e) {
            throw new ErrorActualizacion("Se agotó el tiempo esperando a GitHub. Revisá la conexión.");
        } catch (IOException e) {
            throw new ErrorActualizacion("No hay conexión con GitHub. Revisá la conexión a internet.");
        } catch (JSONException e) {
            throw new ErrorActualizacion("La respuesta de GitHub no tiene el formato esperado.");
        } finally {
            if (con != null) con.disconnect();
        }
    }

    /** «arm64» o «arm32» según la biblioteca nativa de la app instalada (o la CPU si no se sabe). */
    static String arquitectura(Context c) {
        String dir = c.getApplicationInfo().nativeLibraryDir;
        if (dir != null) {
            if (dir.endsWith("/arm64")) return "arm64";
            if (dir.endsWith("/arm")) return "arm32";
        }
        String[] abis = Build.SUPPORTED_ABIS;
        if (abis != null && abis.length > 0 && abis[0].startsWith("arm64")) return "arm64";
        return "arm32";
    }

    private static String leer(InputStream in) throws IOException {
        ByteArrayOutputStream bos = new ByteArrayOutputStream();
        try (InputStream entrada = in) {
            byte[] b = new byte[4096];
            int n;
            while ((n = entrada.read(b)) != -1) {
                bos.write(b, 0, n);
                if (bos.size() > 1024 * 1024) throw new IOException("respuesta demasiado grande");
            }
        }
        return bos.toString("UTF-8");
    }

    // ---------- cartel y descarga ----------

    private static void cartel(final Activity a, final Resultado r, boolean automatico) {
        int m = dp(a, 20);
        LinearLayout caja = new LinearLayout(a);
        caja.setOrientation(LinearLayout.VERTICAL);
        caja.setPadding(m, m / 2, m, 0);

        TextView pregunta = new TextView(a);
        pregunta.setText("Hay una versión nueva de la boticaria (" + r.version + "). ¿Querés descargarla e instalarla?");
        pregunta.setTextSize(16);
        caja.addView(pregunta);

        TextView conserva = new TextView(a);
        conserva.setText("Se conservan tus datos y la sesión de WhatsApp: es la misma firma, la actualización va por encima.");
        conserva.setTextSize(14);
        conserva.setPadding(0, dp(a, 12), 0, 0);
        caja.addView(conserva);

        final CheckBox casilla = automatico ? new CheckBox(a) : null;
        if (casilla != null) {
            casilla.setText("No volver a mostrar");
            caja.addView(casilla, new LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        }

        new AlertDialog.Builder(a)
                .setTitle("Actualización")
                .setView(caja)
                .setPositiveButton("Descargar e instalar", (d, which) -> descargarEInstalar(a, r))
                .setNegativeButton("Omitir", null)
                .setOnDismissListener(d -> {
                    // Vale para cualquier forma de cerrar (botón o atrás): solo se guarda si se marcó
                    if (casilla != null && casilla.isChecked()) {
                        prefs(a).edit().putString(K_OMITIDA, r.version).commit();
                    }
                })
                .show();
    }

    static void descargarEInstalar(final Activity a, final Resultado r) {
        if (r.url == null) {
            aviso(a, "Actualización", "La versión " + r.version + " no trae un APK para este celular ("
                    + r.arquitectura + "). Avisá a quien mantiene la app.");
            return;
        }
        if (Build.VERSION.SDK_INT >= 26 && !a.getPackageManager().canRequestPackageInstalls()) {
            new AlertDialog.Builder(a)
                    .setTitle("Permitir la instalación")
                    .setMessage("Para instalar la actualización, Android tiene que permitir que la boticaria instale apps. "
                            + "En la pantalla que se abre, activá «Permitir desde esta fuente» para la boticaria, "
                            + "volvé acá y tocá Descargar e instalar otra vez.")
                    .setPositiveButton("Abrir ajustes", (d, which) -> abrirAjustesDeInstalar(a))
                    .setNegativeButton("Ahora no", null)
                    .show();
            return;
        }
        descargar(a, r);
    }

    private static void abrirAjustesDeInstalar(Activity a) {
        Intent i = new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:" + a.getPackageName()));
        try {
            a.startActivity(i);
        } catch (ActivityNotFoundException e) {
            aviso(a, "Actualización", "Buscá en Ajustes, Aplicaciones, la boticaria, «Instalar apps desconocidas», y activalo.");
        }
    }

    private static void descargar(final Activity a, final Resultado r) {
        final AtomicBoolean cancelar = new AtomicBoolean(false);
        int m = dp(a, 20);
        LinearLayout caja = new LinearLayout(a);
        caja.setOrientation(LinearLayout.VERTICAL);
        caja.setPadding(m, m / 2, m, 0);
        final TextView estado = new TextView(a);
        estado.setText("Conectando…");
        caja.addView(estado);
        final ProgressBar barra = new ProgressBar(a, null, android.R.attr.progressBarStyleHorizontal);
        barra.setMax(100);
        caja.addView(barra, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(a, 8)));

        final AlertDialog progreso = new AlertDialog.Builder(a)
                .setTitle("Descargando la versión " + r.version)
                .setView(caja)
                .setCancelable(false)
                .setNegativeButton("Cancelar", (d, which) -> cancelar.set(true))
                .show();

        new Thread(() -> {
            File carpeta = ActualizacionProveedor.carpeta(a);
            File destino = new File(carpeta, NOMBRE_APK);
            File parcial = new File(carpeta, NOMBRE_APK + ".parte");
            try {
                borrarArchivos(carpeta);
                if (!carpeta.isDirectory() && !carpeta.mkdirs()) {
                    throw new ErrorActualizacion("No pude crear la carpeta de la descarga.");
                }
                bajar(r.url, parcial, cancelar, p -> ui(a, () -> {
                    if (p < 0) {
                        barra.setIndeterminate(true);
                        estado.setText("Descargando…");
                    } else {
                        barra.setIndeterminate(false);
                        barra.setProgress(p);
                        estado.setText("Descargando… " + p + " %");
                    }
                }));
                if (cancelar.get()) throw new ErrorActualizacion(CANCELADA);
                verificar(a, parcial);
                if (!parcial.renameTo(destino)) {
                    throw new ErrorActualizacion("No pude preparar el archivo de la actualización.");
                }
                ui(a, () -> {
                    progreso.dismiss();
                    instalar(a);
                });
            } catch (ErrorActualizacion e) {
                parcial.delete();
                final boolean cancelada = cancelar.get();
                final String motivo = e.getMessage();
                ui(a, () -> {
                    progreso.dismiss();
                    if (!cancelada) aviso(a, "No se pudo actualizar", motivo);
                });
            } catch (RuntimeException e) {
                parcial.delete();
                ui(a, () -> {
                    progreso.dismiss();
                    aviso(a, "No se pudo actualizar", "Hubo un error inesperado. Probá de nuevo.");
                });
            }
        }, "actualizacion-descarga").start();
    }

    /** Baja el APK a un archivo, con progreso. Cancelable. Solo HTTPS. */
    private static void bajar(String url, File destino, AtomicBoolean cancelar, Progreso progreso)
            throws ErrorActualizacion {
        if (url == null || !url.startsWith("https://")) {
            throw new ErrorActualizacion("El enlace de descarga no es seguro (no es HTTPS).");
        }
        HttpURLConnection con = null;
        try {
            con = (HttpURLConnection) new URL(url).openConnection();
            con.setConnectTimeout(15000);
            con.setReadTimeout(30000);
            con.setUseCaches(false);
            con.setInstanceFollowRedirects(true);
            con.setRequestProperty("User-Agent", "la-boticaria");
            int codigo = con.getResponseCode();
            if (codigo != 200) {
                throw new ErrorActualizacion("No se pudo descargar la actualización (error " + codigo + ").");
            }
            long total = con.getContentLengthLong();
            long leidos = 0;
            int ultimo = -2;
            try (InputStream in = con.getInputStream(); OutputStream out = new FileOutputStream(destino)) {
                byte[] b = new byte[64 * 1024];
                int n;
                while ((n = in.read(b)) != -1) {
                    if (cancelar.get()) throw new ErrorActualizacion(CANCELADA);
                    out.write(b, 0, n);
                    leidos += n;
                    if (total > 0) {
                        int pct = (int) (leidos * 100 / total);
                        if (pct != ultimo) {
                            ultimo = pct;
                            progreso.al(pct);
                        }
                    } else if (ultimo != -1) {
                        ultimo = -1;
                        progreso.al(-1);
                    }
                }
            }
            if (total > 0 && leidos != total) {
                throw new ErrorActualizacion("La descarga se cortó (" + leidos + " de " + total + " bytes). Probá de nuevo.");
            }
            if (leidos == 0) {
                throw new ErrorActualizacion("La descarga llegó vacía. Probá de nuevo.");
            }
        } catch (SocketTimeoutException e) {
            throw new ErrorActualizacion("La descarga tardó demasiado. Revisá la conexión y probá de nuevo.");
        } catch (IOException e) {
            throw new ErrorActualizacion("Se cortó la conexión durante la descarga. Probá de nuevo.");
        } finally {
            if (con != null) con.disconnect();
        }
    }

    /** Antes de instalar: que sea un APK y que sea de este mismo paquete. La firma la mira Android. */
    private static void verificar(Context c, File f) throws ErrorActualizacion {
        byte[] cabecera = new byte[4];
        try (DataInputStream in = new DataInputStream(new FileInputStream(f))) {
            in.readFully(cabecera);
        } catch (IOException e) {
            throw new ErrorActualizacion("No pude leer el archivo descargado.");
        }
        // Un APK es un ZIP: empieza con «PK» 03 04
        if (cabecera[0] != 'P' || cabecera[1] != 'K' || cabecera[2] != 3 || cabecera[3] != 4) {
            throw new ErrorActualizacion("El archivo descargado no es un APK.");
        }
        PackageInfo info = c.getPackageManager().getPackageArchiveInfo(f.getAbsolutePath(), 0);
        if (info == null) {
            throw new ErrorActualizacion("No pude leer el APK descargado.");
        }
        if (!c.getPackageName().equals(info.packageName)) {
            throw new ErrorActualizacion("El APK descargado es de otra app (" + info.packageName + "). No lo instalo.");
        }
    }

    /** Abre el instalador del sistema con el APK servido por ActualizacionProveedor. */
    private static void instalar(Activity a) {
        Uri uri = ActualizacionProveedor.uri();
        Intent i = new Intent(Intent.ACTION_VIEW)
                .setDataAndType(uri, "application/vnd.android.package-archive")
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        // ClipData hace que el permiso temporal llegue también al instalador
        i.setClipData(ClipData.newUri(a.getContentResolver(), "actualizacion", uri));
        Toast.makeText(a, "Se abre el instalador de Android: tocá Actualizar. Tus datos y la sesión de WhatsApp se conservan.",
                Toast.LENGTH_LONG).show();
        try {
            a.startActivity(i);
        } catch (ActivityNotFoundException e) {
            aviso(a, "No se pudo instalar", "No encontré el instalador de Android en este celular.");
        }
    }

    // ---------- utilidades ----------

    private static void borrarArchivos(File carpeta) {
        File[] hijos = carpeta.listFiles();
        if (hijos == null) return;
        for (File f : hijos) {
            //noinspection ResultOfMethodCallIgnored
            f.delete();
        }
    }

    /** Ejecuta en el hilo de la interfaz, solo si la pantalla sigue viva. */
    private static void ui(final Activity a, final Runnable accion) {
        a.runOnUiThread(() -> {
            if (!a.isFinishing() && !a.isDestroyed()) accion.run();
        });
    }

    private static void aviso(Activity a, String titulo, String texto) {
        new AlertDialog.Builder(a)
                .setTitle(titulo)
                .setMessage(texto)
                .setPositiveButton("Cerrar", null)
                .show();
    }

    private static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(ARCHIVO, Context.MODE_PRIVATE);
    }

    private static int dp(Context c, int v) {
        return Math.round(v * c.getResources().getDisplayMetrics().density);
    }
}
