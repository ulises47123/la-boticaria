package ar.laboticaria.app;

import static ar.laboticaria.app.Idioma.t;

import android.app.Activity;
import android.app.AppOpsManager;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.PowerManager;
import android.provider.Settings;

import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Lo necesario para que el teléfono no le corte el bot a Termux, en cualquier marca.
 *
 * Primero lo estándar de Android (anda en todos los celulares); encima, los accesos directos que
 * agrega cada fabricante. Cada acción es una lista de pantallas que se prueban en orden: si una no
 * existe en ese celular se pasa a la siguiente, y la última siempre es la info de Termux.
 *
 * Fuentes: judemanutd/AutoStarter, dontkillmyapp.com, Samsung "App management" (developer.samsung.com),
 * KeyMapper y ShizukuPlus (Xiaomi), y el código de Settings/PowerManager de AOSP.
 */
final class Bateria {
    /** El paquete donde vive el bot: desde la 2.0 es esta misma app (com.termux). */
    static final String TERMUX = "com.termux";
    private static final int OP_AUTOINICIO_XIAOMI = 10008;

    private Bateria() {
    }

    // ---------- marca ----------

    private static String marca() {
        return (Build.MANUFACTURER + " " + Build.BRAND).toLowerCase(Locale.ROOT);
    }

    static boolean esXiaomi() {
        String m = marca();
        return m.contains("xiaomi") || m.contains("redmi") || m.contains("poco");
    }

    static boolean esSamsung() {
        return marca().contains("samsung");
    }

    static boolean esHuawei() {
        String m = marca();
        return m.contains("huawei") || m.contains("honor");
    }

    /** Versión de EMUI («EmotionUI_5.1» -> 5), o 0 si no se sabe. */
    static int versionEmui() {
        try {
            Class<?> props = Class.forName("android.os.SystemProperties");
            String v = (String) props.getMethod("get", String.class, String.class).invoke(null, "ro.build.version.emui", "");
            Matcher m = Pattern.compile("_(\\d+)").matcher(v == null ? "" : v);
            return m.find() ? Integer.parseInt(m.group(1)) : 0;
        } catch (Throwable e) {
            return 0;
        }
    }

    /** Huawei con EMUI 5 o anterior (si no se puede leer la versión: Android 7 o anterior). */
    static boolean esEmuiViejo() {
        if (!esHuawei()) return false;
        int emui = versionEmui();
        return emui > 0 ? emui <= 5 : Build.VERSION.SDK_INT < 26;
    }

    /** Qué hay que hacer en la pantalla de «inicio automático» de este celular. */
    // Va Termux y también la boticaria: la app es la que vuelve a encender el bot si el teléfono lo cierra.
    static String ayudaAutoinicio() {
        if (esEmuiViejo()) return t("Se abre «Aplicaciones protegidas» (o la limpieza al bloquear): la boticaria tiene que quedar protegida / en «no cerrar».");
        if (esHuawei()) return t("Se abre «Inicio de aplicaciones»: en la boticaria apagá «Administrar automáticamente» y dejá prendidos los 3 interruptores.");
        return t("Se abre una lista: buscá la boticaria y activala.");
    }

    static String avisoAutoinicio() {
        if (esEmuiViejo()) return t("Dejá la boticaria protegida / en «no cerrar».");
        if (esHuawei()) return t("En la boticaria: apagá «Administrar automáticamente» y prendé los 3 interruptores.");
        return t("Buscá la boticaria y activala.");
    }

    /** Las marcas que, además de la batería, tienen su propio «inicio automático» que frena apps. */
    static boolean tieneAutoinicio() {
        String m = marca();
        for (String x : new String[]{"xiaomi", "redmi", "poco", "oppo", "realme", "oneplus", "vivo", "iqoo",
                "huawei", "honor", "asus", "letv", "meizu", "zte", "nokia", "hmd"}) {
            if (m.contains(x)) return true;
        }
        return false;
    }

    // ---------- qué está hecho (null = no se puede saber en este celular) ----------

    /** Termux sin ahorro de batería. */
    static Boolean bateriaLibre(Context c) {
        if (Build.VERSION.SDK_INT < 23) return true; // antes de Android 6 no existía ese ahorro
        try {
            PowerManager pm = (PowerManager) c.getSystemService(Context.POWER_SERVICE);
            boolean libre = pm.isIgnoringBatteryOptimizations(TERMUX);
            if (esXiaomi()) {
                // En Xiaomi la opción «Sin restricciones» se guarda en su propia lista
                Boolean xiaomi = sinRestriccionesXiaomi(c);
                if (xiaomi != null) return xiaomi;
            }
            Boolean fondo = puedeAndarDeFondo(c);
            return libre && (fondo == null || fondo);
        } catch (Exception e) {
            return null;
        }
    }

    /** Android 9+: «Restringida» en el uso de batería corta todo lo que corre de fondo. */
    private static Boolean puedeAndarDeFondo(Context c) {
        if (Build.VERSION.SDK_INT < 28) return null;
        try {
            AppOpsManager ops = (AppOpsManager) c.getSystemService(Context.APP_OPS_SERVICE);
            int uid = c.getPackageManager().getApplicationInfo(TERMUX, 0).uid;
            int modo = Build.VERSION.SDK_INT >= 29
                    ? ops.unsafeCheckOpNoThrow("android:run_any_in_background", uid, TERMUX)
                    : ops.checkOpNoThrow("android:run_any_in_background", uid, TERMUX);
            return modo != AppOpsManager.MODE_IGNORED && modo != AppOpsManager.MODE_ERRORED;
        } catch (Exception e) {
            return null;
        }
    }

    private static Boolean sinRestriccionesXiaomi(Context c) {
        try {
            String lista = Settings.System.getString(c.getContentResolver(), "MILLET_NO_RESTRICT_APP");
            if (lista == null) return null;
            for (String p : lista.split(",")) {
                if (TERMUX.equals(p.trim())) return true;
            }
            return false;
        } catch (Exception e) {
            return null;
        }
    }

    /** Solo Xiaomi deja ver el «Inicio automático» (es un permiso propio, el 10008). */
    static Boolean autoinicio(Context c) {
        if (!esXiaomi()) return null;
        try {
            AppOpsManager ops = (AppOpsManager) c.getSystemService(Context.APP_OPS_SERVICE);
            int uid = c.getPackageManager().getApplicationInfo(TERMUX, 0).uid;
            Method m = AppOpsManager.class.getMethod("checkOpNoThrow", int.class, int.class, String.class);
            int modo = (Integer) m.invoke(ops, OP_AUTOINICIO_XIAOMI, uid, TERMUX);
            if (modo == AppOpsManager.MODE_ALLOWED) return true;
            if (modo == AppOpsManager.MODE_IGNORED) return false;
            return null;
        } catch (Throwable e) {
            return null;
        }
    }

    // ---------- abrir la pantalla justa ----------

    private static Uri paquete() {
        return Uri.parse("package:" + TERMUX);
    }

    private static Intent componente(String paquete, String clase) {
        return new Intent().setComponent(new ComponentName(paquete, clase));
    }

    private static Intent infoDeTermux() {
        return new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, paquete());
    }

    /** Pantallas para sacarle el ahorro de batería a Termux, de la más directa a la más general. */
    static List<Intent> pantallasBateria(Context c) {
        List<Intent> l = new ArrayList<>();
        Boolean libre = bateriaLibre(c);
        // El pedido estándar: en casi todos los celulares es un cartel con «Permitir».
        // En Xiaomi (HyperOS) abre la batería de Termux, donde se elige «Sin restricciones».
        // Si ya está permitido no muestra nada, por eso solo va si todavía falta.
        if (Build.VERSION.SDK_INT >= 23 && !Boolean.TRUE.equals(libre)) {
            l.add(new Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, paquete()));
        }
        if (esXiaomi()) {
            l.add(componente("com.miui.securitycenter", "com.miui.powercenter.legacypowerrank.PowerDetailActivity")
                    .setData(paquete()).putExtra("package_name", TERMUX).putExtra("package_label", "la boticaria"));
            l.add(componente("com.miui.powerkeeper", "com.miui.powerkeeper.ui.HiddenAppsConfigActivity")
                    .putExtra("package_name", TERMUX).putExtra("package_label", "la boticaria"));
        }
        // Android 9+: «Uso de batería de la app» → Sin restricciones
        l.add(new Intent("android.settings.VIEW_ADVANCED_POWER_USAGE_DETAIL", paquete()));
        l.add(infoDeTermux());
        return l;
    }

    /** Pantallas del «inicio automático» de cada marca (son listas: hay que buscar Termux). */
    static List<Intent> pantallasAutoinicio() {
        List<Intent> l = new ArrayList<>();
        String m = marca();
        if (esXiaomi()) {
            l.add(new Intent("miui.intent.action.OP_AUTO_START").addCategory(Intent.CATEGORY_DEFAULT));
            l.add(componente("com.miui.securitycenter", "com.miui.permcenter.autostart.AutoStartManagementActivity"));
            l.add(new Intent("miui.intent.action.APP_PERM_EDITOR").putExtra("extra_pkgname", TERMUX));
        }
        if (m.contains("oppo") || m.contains("realme") || m.contains("oneplus")) {
            l.add(componente("com.coloros.safecenter", "com.coloros.safecenter.permission.startup.StartupAppListActivity"));
            l.add(componente("com.oppo.safe", "com.oppo.safe.permission.startup.StartupAppListActivity"));
            l.add(componente("com.coloros.safecenter", "com.coloros.safecenter.startupapp.StartupAppListActivity"));
            l.add(componente("com.oneplus.security", "com.oneplus.security.chainlaunch.view.ChainLaunchAppListActivity"));
        }
        if (m.contains("vivo") || m.contains("iqoo")) {
            l.add(componente("com.vivo.permissionmanager", "com.vivo.permissionmanager.activity.BgStartUpManagerActivity"));
            l.add(componente("com.iqoo.secure", "com.iqoo.secure.ui.phoneoptimize.AddWhiteListActivity"));
            l.add(componente("com.iqoo.secure", "com.iqoo.secure.ui.phoneoptimize.BgStartUpManager"));
        }
        if (esHuawei()) {
            if (esEmuiViejo()) {
                // EMUI 5 y anteriores (Android 7): la lista de «inicio» existe pero se abre y se cierra
                // sola (parpadea), y como no da error nunca se probaba la siguiente. Lo que sirve ahí
                // es «Aplicaciones protegidas»; si no está, el Administrador del teléfono entero.
                l.add(componente("com.huawei.systemmanager", "com.huawei.systemmanager.optimize.process.ProtectActivity"));
                l.add(componente("com.huawei.systemmanager", "com.huawei.systemmanager.mainscreen.MainScreenActivity"));
            } else {
                l.add(componente("com.huawei.systemmanager", "com.huawei.systemmanager.startupmgr.ui.StartupNormalAppListActivity"));
                l.add(componente("com.huawei.systemmanager", "com.huawei.systemmanager.appcontrol.activity.StartupAppControlActivity"));
                l.add(componente("com.huawei.systemmanager", "com.huawei.systemmanager.optimize.process.ProtectActivity"));
            }
        }
        if (m.contains("asus")) {
            l.add(componente("com.asus.mobilemanager", "com.asus.mobilemanager.autostart.AutoStartActivity"));
            l.add(componente("com.asus.mobilemanager", "com.asus.mobilemanager.powersaver.PowerSaverSettings"));
        }
        if (m.contains("letv")) {
            l.add(componente("com.letv.android.letvsafe", "com.letv.android.letvsafe.AutobootManageActivity"));
        }
        if (m.contains("meizu")) {
            l.add(new Intent("com.meizu.safe.security.SHOW_APPSEC").addCategory(Intent.CATEGORY_DEFAULT).putExtra("packageName", TERMUX));
        }
        if (m.contains("nokia") || m.contains("hmd")) {
            l.add(componente("com.evenwell.powersaving.g3", "com.evenwell.powersaving.g3.exception.PowerSaverExceptionActivity"));
        }
        if (m.contains("zte")) {
            l.add(componente("com.zte.heartyservice", "com.zte.heartyservice.autorun.AppAutoRunManager"));
        }
        l.add(infoDeTermux());
        return l;
    }

    /** Samsung: la lista «Apps que nunca entran en suspensión» (deeplink oficial de Samsung). */
    static List<Intent> pantallasSamsung() {
        List<Intent> l = new ArrayList<>();
        l.add(new Intent("com.samsung.android.sm.ACTION_OPEN_CHECKABLE_LISTACTIVITY")
                .setPackage("com.samsung.android.lool").putExtra("activity_type", 2));
        l.add(componente("com.samsung.android.lool", "com.samsung.android.sm.ui.battery.BatteryActivity"));
        l.add(infoDeTermux());
        return l;
    }

    /** Abre la primera pantalla que exista en este celular. false si no se pudo abrir ninguna. */
    static boolean abrirPrimera(Activity pantalla, List<Intent> opciones) {
        for (Intent i : opciones) {
            try {
                pantalla.startActivity(i);
                return true;
            } catch (Exception noEstaEnEsteCelular) {
                // ActivityNotFoundException o SecurityException: se prueba la siguiente
            }
        }
        return false;
    }
}
