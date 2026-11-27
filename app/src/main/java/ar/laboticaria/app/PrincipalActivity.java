package ar.laboticaria.app;

import com.termux.R; // la app unida con Termux: los recursos son de com.termux

import static ar.laboticaria.app.Idioma.t;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Outline;
import android.graphics.Typeface;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.provider.Settings;
import android.text.InputFilter;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.ViewOutlineProvider;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import org.json.JSONObject;

/**
 * La única pantalla: un botón para encender o apagar el bot y, debajo, lo que haga falta según
 * el estado real (instalar, vincular con el código, o nada si ya está conectado).
 */
public class PrincipalActivity extends Activity {
    private static final int PEDIR_PERMISO = 1;
    private static final long CADA_MS = 1500;

    private Motor motor;
    private final Handler reloj = new Handler();
    private boolean visible;
    private boolean ocupado;          // hay una acción en curso: no pisar lo que se muestra
    private boolean mostrarInstalar;  // se intentó encender y no arrancó
    private boolean actualizando;     // se está instalando (o reemplazando) el bot con el de esta app
    private boolean primeraVez;       // es la primera instalación (para los textos)
    private boolean actualizacionFallida;
    private long actualizandoDesde;
    private static final long ACTUALIZAR_MAXIMO_MS = 45 * 60 * 1000; // la primera vez actualiza todos los paquetes
    private Runnable trasPermiso;
    private JSONObject estado;

    private static String pasosInstalar() {
        return t("Se hace una sola vez y necesita internet. Todo pasa adentro de esta app.\n\n"
                + "1. Tocá «Instalar».\n"
                + "2. Primero se preparan los programas básicos (un cartel, menos de un minuto).\n"
                + "3. Después se instala el bot: la barrita muestra el avance. La primera vez puede tardar "
                + "varios minutos; podés dejar la app en segundo plano.\n"
                + "4. Cuando termina, el bot se enciende solo.");
    }

    private TextView titulo, detalle, codigo, vence, ayudaArranque, estadoBateria, estadoAutoinicio, textoAvance;
    private ProgressBar barra;
    private LinearLayout cajaAvance;
    private Button boton, pedir, botonReinstalar;
    private EditText numero;
    private LinearLayout pasoInstalar, pasoNumero, pasoCodigo, pasoListo, pasoBateria, filaAutoinicio, filaSamsung, pasoPanel;
    private ImageView logo;
    private LinearLayout pasoAviso;
    private Tema.Paleta paleta;
    private android.graphics.drawable.Drawable fondoEncender, fondoApagar;
    private Boolean encendidoVisto; // para no cambiar el fondo del botón cada vez que se consulta
    private String tituloAntes;
    private static final int ELEGIR_LOGO = 2;

    @Override
    protected void onCreate(Bundle guardado) {
        super.onCreate(guardado);
        motor = Motor.elegir(this);
        Idioma.iniciar(this);
        paleta = Tema.paleta(this);
        Tema.ventana(this, paleta, !sinAnimaciones());

        LinearLayout caja = new LinearLayout(this);
        caja.setOrientation(LinearLayout.VERTICAL);
        caja.setGravity(Gravity.CENTER_HORIZONTAL);
        int m = dp(20);
        caja.setPadding(m, dp(28), m, m);
        ScrollView rueda = new ScrollView(this);
        rueda.setFillViewport(true);
        rueda.addView(caja);
        // el menú de idioma y colores queda fijo arriba a la derecha, encima de todo
        FrameLayout raiz = new FrameLayout(this);
        raiz.addView(rueda);
        raiz.addView(menuEsquina(), new FrameLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT, Gravity.TOP | Gravity.END));
        setContentView(raiz);

        // Encabezado
        LogoRedondo foto = new LogoRedondo(this);
        logo = foto;
        Tema.ponerLogo(logo, this);
        // borde (pedido de Terius): un aro del color de los detalles, con su acabado, dibujado ENCIMA
        // de la foto. Grosor elegido en el menú de colores: 0 = sin borde, 100 = 20 dp
        float anillo = Tema.grosorBorde(this) / 100f * 20 * getResources().getDisplayMetrics().density;
        foto.borde(anillo, paleta.detalle, paleta.propio && !"normal".equals(paleta.acabadoDetalle)
                ? new Acabado(paleta.detalle, paleta.acabadoDetalle, 0, 0, getResources().getDisplayMetrics().density) : null);
        logo.setOutlineProvider(new ViewOutlineProvider() {
            @Override
            public void getOutline(View v, Outline o) {
                o.setOval(0, 0, v.getWidth(), v.getHeight());
            }
        });
        logo.setClipToOutline(true);
        caja.addView(logo, new LinearLayout.LayoutParams(dp(112), dp(112)));
        TextView nombre = texto("la boticaria", 28, true);
        nombre.setGravity(Gravity.CENTER);
        nombre.setPadding(0, dp(12), 0, 0);
        caja.addView(nombre);

        // Estado
        titulo = texto(t("Buscando el bot…"), 20, true);
        titulo.setGravity(Gravity.CENTER);
        titulo.setPadding(0, dp(18), 0, 0);
        caja.addView(titulo);
        detalle = texto("", 15, false);
        detalle.setGravity(Gravity.CENTER);
        caja.addView(detalle);

        // Barrita de la actualización
        cajaAvance = new LinearLayout(this);
        cajaAvance.setOrientation(LinearLayout.VERTICAL);
        cajaAvance.setPadding(0, dp(14), 0, 0);
        barra = new ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal);
        barra.setMax(100);
        barra.setProgressTintList(android.content.res.ColorStateList.valueOf(paleta.detalle));
        cajaAvance.addView(barra, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, dp(14)));
        textoAvance = texto("", 14, false);
        textoAvance.setGravity(Gravity.CENTER);
        cajaAvance.addView(textoAvance);
        caja.addView(cajaAvance);

        // El botón
        boton = new Button(this, null, 0, R.style.BotonGrande);
        boton.setText(t("Encender"));
        boton.setOnClickListener(v -> alTocarBoton());
        fondoEncender = Tema.boton(this, paleta, 0);
        fondoApagar = Tema.boton(this, paleta, 2);
        animarToque(boton);
        LinearLayout.LayoutParams lpBoton = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lpBoton.topMargin = dp(20);
        caja.addView(boton, lpBoton);

        // Panel de control (comandos, efectos, permisos, grupos...)
        pasoPanel = tarjeta();
        pasoPanel.addView(texto(t("Panel de control"), 17, true));
        pasoPanel.addView(texto(t("Cambiá los comandos, creá los tuyos, armá efectos para fotos, elegí quién puede usar el bot y en qué grupos."), 15, false));
        pasoPanel.addView(texto(t("Funciona aunque el bot esté apagado: lo que cambies se usa cuando lo enciendas."), 13, false));
        pasoPanel.addView(boton(t("Abrir el panel"), true, v -> abrirPanel()));
        caja.addView(pasoPanel);

        // Instalar (la primera vez, o si no arranca)
        pasoInstalar = tarjeta();
        pasoInstalar.addView(texto(t("Cómo se instala"), 17, true));
        pasoInstalar.addView(texto(pasosInstalar(), 15, false));
        botonReinstalar = boton(t("Instalar de nuevo"), false, v -> instalar());
        pasoInstalar.addView(botonReinstalar);
        ayudaArranque = texto(t("Si no arranca, revisá que haya internet y tocá «Instalar de nuevo». "
                + "Lo que pasó queda en ~/la-boticaria/actualizacion.log (panel → Avanzado → Terminal)."), 14, false);
        pasoInstalar.addView(ayudaArranque);
        caja.addView(pasoInstalar);

        // Vincular: pedir el código
        pasoNumero = tarjeta();
        pasoNumero.addView(texto(t("Conectá tu WhatsApp"), 17, true));
        pasoNumero.addView(texto(t("Escribí tu número de WhatsApp. Puede ser con espacios, guiones o con +.\n"
                + "Ejemplo: 388 412-3456"), 15, false));
        numero = new EditText(this);
        numero.setHint(t("Tu número"));
        numero.setInputType(InputType.TYPE_CLASS_PHONE);
        numero.setSingleLine(true);
        numero.setTextSize(20);
        numero.setFilters(new InputFilter[]{new InputFilter.LengthFilter(30)});
        numero.setText(Motor.ajustes(this).getString("numero", ""));
        pasoNumero.addView(numero);
        pedir = boton(t("Pedir código"), true, v -> pedirCodigo());
        pasoNumero.addView(pedir);
        caja.addView(pasoNumero);

        // Vincular: escribir el código en WhatsApp
        pasoCodigo = tarjeta();
        pasoCodigo.addView(texto(t("Tu código"), 17, true));
        codigo = texto("", 36, true);
        codigo.setGravity(Gravity.CENTER);
        codigo.setTypeface(Typeface.MONOSPACE, Typeface.BOLD);
        codigo.setTextIsSelectable(true);
        codigo.setPadding(0, dp(8), 0, 0);
        pasoCodigo.addView(codigo);
        vence = texto("", 15, false);
        vence.setGravity(Gravity.CENTER);
        pasoCodigo.addView(vence);
        pasoCodigo.addView(texto(t("En WhatsApp:\n"
                + "1. Tocá los tres puntitos (⋮) → «Dispositivos vinculados».\n"
                + "2. «Vincular un dispositivo».\n"
                + "3. Abajo: «Vincular con el número de teléfono».\n"
                + "4. Escribí el código de arriba."), 15, false));
        pasoCodigo.addView(boton(t("Abrir WhatsApp"), true, v -> abrir("com.whatsapp")));
        pasoCodigo.addView(boton(t("Copiar código"), false, v -> copiar(codigo.getText().toString().replace("-", ""), t("Código copiado"))));
        pasoCodigo.addView(boton(t("Cancelar"), false, v -> enSegundoPlano(() -> motor.cancelar())));
        caja.addView(pasoCodigo);

        // Conectado
        pasoListo = tarjeta();
        pasoListo.addView(texto(t("Cómo se usa"), 17, true));
        pasoListo.addView(texto(t("Escribí /ayuda en cualquier chat de WhatsApp para ver los comandos.\n\n"
                + "Para que no se apague solo, completá «Que no se apague», acá abajo."), 15, false));
        pasoListo.addView(boton(t("Cerrar sesión de WhatsApp"), false, v -> confirmarCerrarSesion()));
        caja.addView(pasoListo);

        // Que el teléfono no le corte el bot a Termux (sirve para cualquier marca)
        pasoBateria = tarjeta();
        pasoBateria.addView(texto(t("Que no se apague"), 17, true));
        pasoBateria.addView(texto(t("El celular apaga las apps para ahorrar batería. Hacé estos pasos una sola vez "
                + "para que no apague a la boticaria, que es donde vive el bot."), 15, false));
        estadoBateria = fila(pasoBateria, t("1. Batería sin límites"),
                t("Si aparece un cartel, tocá «Permitir». Si se abre una pantalla, elegí «Sin restricciones»."),
                t("Arreglar"), v -> abrirAjuste(Bateria.pantallasBateria(this), t("Elegí «Sin restricciones» o «Permitir».")));
        filaAutoinicio = new LinearLayout(this);
        filaAutoinicio.setOrientation(LinearLayout.VERTICAL);
        pasoBateria.addView(filaAutoinicio);
        estadoAutoinicio = fila(filaAutoinicio, t("2. Inicio automático"),
                Bateria.ayudaAutoinicio(),
                t("Abrir"), v -> abrirAjuste(Bateria.pantallasAutoinicio(), Bateria.avisoAutoinicio()));
        filaSamsung = new LinearLayout(this);
        filaSamsung.setOrientation(LinearLayout.VERTICAL);
        pasoBateria.addView(filaSamsung);
        fila(filaSamsung, t("Samsung: que nunca se duerma"),
                t("Tocá «+» o «Agregar», elegí la boticaria y confirmá."),
                t("Abrir"), v -> abrirAjuste(Bateria.pantallasSamsung(), t("Agregá la boticaria a la lista.")));
        fila(pasoBateria, t("Candado en recientes"),
                t("Abrí las apps recientes (el botón ▢ o deslizando desde abajo), mantené apretada la boticaria "
                        + "y tocá el candado. Si tu celular no tiene candado, no pasa nada."),
                null, null);
        fila(pasoBateria, t("Si igual se apaga"),
                t("Si el celular cierra el bot igual, la boticaria lo vuelve a encender sola: lo revisa cada "
                        + "15 minutos y también al prender el teléfono. Si lo apagás vos, queda apagado."),
                null, null);
        caja.addView(pasoBateria);

        // Aviso fijo: un solo bot a la vez
        pasoAviso = tarjeta();
        pasoAviso.addView(texto(t("Un solo bot por WhatsApp"), 15, true));
        pasoAviso.addView(texto(t("Si tu WhatsApp ya tiene otro bot prendido (por ejemplo en una computadora), apagalo. "
                + "Si no, cada comando se contesta dos veces."), 14, false));
        caja.addView(pasoAviso);
        ver(pasoAviso, !oculta("aviso"));

        TextView donde = texto(motor.descripcion(), 13, false);
        donde.setGravity(Gravity.CENTER);
        donde.setPadding(0, dp(14), 0, 0);
        caja.addView(donde);

        TextView autor = texto(t("la boticaria {0} · hecha por ulises213", versionApp()), 13, false);
        autor.setGravity(Gravity.CENTER);
        autor.setPadding(0, dp(4), 0, dp(8));
        caja.addView(autor);

        // Broma pedida por Terius para Z: un puntito casi invisible debajo del autor
        TextView sorpresa = texto("•", 13, false);
        sorpresa.setGravity(Gravity.CENTER);
        sorpresa.setAlpha(0.12f);
        sorpresa.setPadding(0, 0, 0, dp(12));
        sorpresa.setOnClickListener(v -> {
            ImageView imagen = new ImageView(this);
            imagen.setImageResource(R.drawable.solicitud);
            imagen.setAdjustViewBounds(true);
            imagen.setPadding(dp(8), dp(8), dp(8), 0);
            new AlertDialog.Builder(this)
                    .setTitle(t("Sorpresa"))
                    .setView(imagen)
                    .setPositiveButton(t("Cerrar"), null)
                    .show();
        });
        caja.addView(sorpresa);

        // por si Android borró el vigilante (pasa al forzar la detención de la app)
        if (Vigilante.quiereEncendido(this)) Vigilante.programar(this);
        mostrar();
        if (guardado == null) entrada(caja);
    }

    // ---------- animaciones ----------

    /** Al abrir: el logo aparece con un rebote y lo demás sube en cascada. */
    private void entrada(LinearLayout caja) {
        if (sinAnimaciones()) return;
        int orden = 0;
        for (int i = 0; i < caja.getChildCount(); i++) {
            View v = caja.getChildAt(i);
            if (v.getVisibility() != View.VISIBLE) continue;
            v.setAlpha(0f);
            if (v == logo) {
                v.setScaleX(0.6f);
                v.setScaleY(0.6f);
                Animar.de(v).alpha(1f).scaleX(1f).scaleY(1f).setDuration(420)
                        .setInterpolator(new android.view.animation.OvershootInterpolator(1.6f)).start();
            } else {
                v.setTranslationY(dp(18));
                Animar.de(v).alpha(1f).translationY(0).setStartDelay(60L + 45L * orden).setDuration(280)
                        .setInterpolator(new android.view.animation.DecelerateInterpolator()).start();
            }
            orden++;
        }
    }

    /** Los botones se achican un poquito al apretarlos y vuelven con rebote. */
    private void animarToque(View v) {
        if (sinAnimaciones()) return;
        v.setOnTouchListener((x, e) -> {
            switch (e.getActionMasked()) {
                case android.view.MotionEvent.ACTION_DOWN:
                    Animar.de(x).scaleX(0.92f).scaleY(0.92f).setDuration(90).setStartDelay(0)
                            .setInterpolator(new android.view.animation.DecelerateInterpolator()).start();
                    break;
                case android.view.MotionEvent.ACTION_UP:
                case android.view.MotionEvent.ACTION_CANCEL:
                    Animar.de(x).scaleX(1f).scaleY(1f).setDuration(260).setStartDelay(0)
                            .setInterpolator(new android.view.animation.OvershootInterpolator(3f)).start();
                    break;
                default:
                    break;
            }
            return false; // el toque sigue su camino (el clic funciona igual)
        });
    }

    /**
     * Antes se apagaban si el teléfono tenía las animaciones del sistema desactivadas, pero Terius
     * las tiene así y quiere verlas: ahora van siempre (con Animar, que no depende de ese ajuste).
     */
    private boolean sinAnimaciones() {
        return false;
    }

    // ---------- menú de la esquina: idioma y colores ----------

    /**
     * Un botón arriba a la derecha; al tocarlo se despliegan Idioma y Colores de derecha a izquierda
     * y, debajo, un botón por sección para ocultarla o mostrarla (pedido de Terius).
     */
    private View menuEsquina() {
        LinearLayout menu = new LinearLayout(this);
        menu.setOrientation(LinearLayout.VERTICAL);
        menu.setGravity(Gravity.END);
        LinearLayout fila = new LinearLayout(this);
        fila.setOrientation(LinearLayout.HORIZONTAL);
        fila.setGravity(Gravity.CENTER_VERTICAL);
        fila.setPadding(dp(8), dp(10), dp(10), dp(4));
        menu.addView(fila);

        final TextView idioma = chipEsquina("🌐 " + t("Idioma") + " · " + Idioma.CORTOS[Idioma.actual()]);
        final TextView colores = chipEsquina("🎨 " + t("Colores"));
        final TextView abrir = chipEsquina("⚙");
        abrir.setTextSize(20);
        abrir.setMinWidth(dp(46));
        abrir.setMinHeight(dp(46));
        abrir.setContentDescription(t("Idioma") + " / " + t("Colores"));
        fila.addView(colores);
        fila.addView(idioma);
        fila.addView(abrir);
        // las secciones que se pueden ocultar, una debajo de la otra, pegadas a la derecha
        final String[][] secciones = {
                {"uso", t("Cómo se usa")},
                {"bateria", t("Que no se apague")},
                {"aviso", t("Un solo bot por WhatsApp")},
        };
        final View[] interruptores = new View[secciones.length];
        for (int i = 0; i < secciones.length; i++) {
            final String clave = secciones[i][0], nombre = secciones[i][1];
            final TextView b = chipEsquina("");
            pintarInterruptor(b, nombre, !oculta(clave));
            b.setOnClickListener(v -> {
                boolean ocultar = !oculta(clave);
                Motor.ajustes(this).edit().putBoolean("ocultar_" + clave, ocultar).apply();
                pintarInterruptor(b, nombre, !ocultar);
                if ("aviso".equals(clave)) ver(pasoAviso, !ocultar);
                else mostrar();
            });
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            lp.setMargins(0, dp(6), dp(10), 0);
            menu.addView(b, lp);
            interruptores[i] = b;
        }
        // del más cercano al botón al más lejano
        final View[] opciones = {idioma, colores, interruptores[0], interruptores[1], interruptores[2]};
        for (View o : opciones) o.setVisibility(View.GONE);

        abrir.setOnClickListener(v -> {
            boolean abriendo = idioma.getVisibility() != View.VISIBLE;
            Animar.de(abrir).rotation(abriendo ? 90f : 0f).setDuration(220).start();
            for (int i = 0; i < opciones.length; i++) {
                final View o = opciones[i];
                float alfaFinal = o.getTag() instanceof Float ? (Float) o.getTag() : 1f;
                if (abriendo) {
                    o.setVisibility(View.VISIBLE);
                    if (sinAnimaciones()) {
                        o.setAlpha(alfaFinal);
                        continue;
                    }
                    o.setAlpha(0f);
                    o.setTranslationX(dp(40));
                    o.setScaleX(0.7f);
                    Animar.de(o).alpha(alfaFinal).translationX(0).scaleX(1f).setStartDelay(55L * i).setDuration(220)
                            .setInterpolator(new android.view.animation.OvershootInterpolator(1.4f)).withEndAction(null).start();
                } else if (sinAnimaciones()) {
                    o.setVisibility(View.GONE);
                } else {
                    Animar.de(o).alpha(0f).translationX(dp(40)).setStartDelay(40L * (opciones.length - 1 - i)).setDuration(160)
                            .withEndAction(() -> o.setVisibility(View.GONE)).start();
                }
            }
        });
        idioma.setOnClickListener(v -> elegirIdioma());
        colores.setOnClickListener(v -> new SelectorColores(this, this::reiniciarPantalla,
                this::elegirLogo, () -> {
                    Tema.logoOriginal(this);
                    Tema.ponerLogo(logo, this);
                    girarLogo();
                }).mostrar());
        for (View o : new View[]{idioma, colores, abrir}) animarToque(o);
        for (View o : interruptores) animarToque(o);
        return menu;
    }

    /** Si el usuario ocultó esa sección desde el menú de la esquina. */
    private boolean oculta(String clave) {
        return Motor.ajustes(this).getBoolean("ocultar_" + clave, false);
    }

    private void pintarInterruptor(TextView b, String nombre, boolean visible) {
        b.setText((visible ? "👁  " : "🙈  ") + nombre);
        b.setTag(visible ? 1f : 0.6f); // opacidad final al desplegar: lo oculto se ve más apagado
        if (b.getVisibility() == View.VISIBLE) Animar.de(b).alpha((Float) b.getTag()).setStartDelay(0).setDuration(150).start();
    }

    private TextView chipEsquina(String s) {
        TextView c = new TextView(this);
        c.setText(s);
        c.setTextSize(14);
        c.setGravity(Gravity.CENTER);
        c.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        c.setTextColor(paleta.texto);
        c.setPadding(dp(14), dp(10), dp(14), dp(10));
        c.setBackground(Tema.boton(this, paleta, 1));
        c.setElevation(dp(3));
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.leftMargin = dp(6);
        c.setLayoutParams(lp);
        return c;
    }

    /** Español, inglés EE. UU., inglés Reino Unido, alemán y, casi escondido, el pirata. */
    private void elegirIdioma() {
        LinearLayout lista = new LinearLayout(this);
        lista.setOrientation(LinearLayout.VERTICAL);
        lista.setPadding(dp(16), dp(8), dp(16), dp(4));
        final AlertDialog[] ventana = new AlertDialog[1];
        for (int i = 0; i < 4; i++) {
            final String codigo = Idioma.CODIGOS[i];
            TextView op = new TextView(this);
            op.setText((i == Idioma.actual() ? "●  " : "○  ") + Idioma.NOMBRES[i]);
            op.setTextSize(18);
            op.setPadding(dp(8), dp(14), dp(8), dp(14));
            op.setOnClickListener(v -> {
                ventana[0].dismiss();
                cambiarIdioma(codigo);
            });
            lista.addView(op);
        }
        // el pirata: una calaverita casi invisible abajo a la derecha
        TextView pirata = new TextView(this);
        pirata.setText(Idioma.actual() == 4 ? "☠ Pirata" : "☠");
        pirata.setTextSize(16);
        pirata.setGravity(Gravity.END);
        pirata.setAlpha(Idioma.actual() == 4 ? 0.9f : 0.13f);
        pirata.setPadding(dp(8), dp(6), dp(8), dp(6));
        pirata.setOnClickListener(v -> {
            ventana[0].dismiss();
            cambiarIdioma("pirata");
        });
        lista.addView(pirata);
        ventana[0] = new AlertDialog.Builder(this).setTitle("🌐 " + t("Idioma")).setView(lista)
                .setNegativeButton(t("Cancelar"), null).show();
    }

    private void cambiarIdioma(String codigo) {
        Idioma.elegir(this, codigo);
        reiniciarPantalla();
    }

    /** Vuelve a armar la pantalla (idioma o colores nuevos) con un fundido. */
    private void reiniciarPantalla() {
        startActivity(new Intent(this, PrincipalActivity.class).addFlags(Intent.FLAG_ACTIVITY_NO_ANIMATION));
        finish();
        overridePendingTransition(android.R.anim.fade_in, android.R.anim.fade_out);
    }

    // ---------- la imagen de arriba ----------

    private void elegirLogo() {
        Intent i = new Intent(Intent.ACTION_GET_CONTENT);
        i.setType("image/*");
        i.addCategory(Intent.CATEGORY_OPENABLE);
        try {
            startActivityForResult(Intent.createChooser(i, t("Elegí una imagen")), ELEGIR_LOGO);
        } catch (Exception e) {
            Toast.makeText(this, t("No encontré una app para elegir imágenes."), Toast.LENGTH_LONG).show();
        }
    }

    @Override
    protected void onActivityResult(int pedido, int resultado, Intent datos) {
        super.onActivityResult(pedido, resultado, datos);
        if (pedido != ELEGIR_LOGO || resultado != RESULT_OK || datos == null || datos.getData() == null) return;
        final Uri uri = datos.getData();
        new Thread(() -> {
            final android.graphics.Bitmap foto = Tema.cargarFoto(this, uri);
            runOnUiThread(() -> {
                if (isFinishing() || isDestroyed()) return;
                if (foto == null) {
                    Toast.makeText(this, t("No se pudo usar esa imagen."), Toast.LENGTH_LONG).show();
                    return;
                }
                // como la foto de perfil de WhatsApp: se elige qué parte va en el círculo
                new RecorteFoto(this, foto, recorte -> {
                    if (!Tema.guardarLogo(this, recorte)) {
                        Toast.makeText(this, t("No se pudo usar esa imagen."), Toast.LENGTH_LONG).show();
                        return;
                    }
                    Tema.ponerLogo(logo, this);
                    girarLogo();
                    Toast.makeText(this, t("Imagen cambiada."), Toast.LENGTH_SHORT).show();
                }).mostrar();
            });
        }).start();
    }

    private void girarLogo() {
        if (sinAnimaciones()) return;
        logo.setRotationY(90f);
        Animar.de(logo).rotationY(0f).setDuration(380).setInterpolator(new android.view.animation.DecelerateInterpolator()).start();
    }

    @Override
    protected void onStart() {
        super.onStart();
        visible = true;
        consultar();
    }

    @Override
    protected void onResume() {
        super.onResume();
        revisarBateria(); // al volver de los ajustes se ve al toque si quedó hecho
    }

    @Override
    protected void onStop() {
        visible = false;
        reloj.removeCallbacksAndMessages(null);
        super.onStop();
    }

    // ---------- estado ----------

    private void consultar() {
        reloj.removeCallbacksAndMessages(null);
        if (!visible) return;
        new Thread(() -> {
            final JSONObject e = motor.estado();
            runOnUiThread(() -> {
                if (!visible) return;
                if (!ocupado) {
                    estado = e;
                    mostrar();
                }
                reloj.postDelayed(this::consultar, CADA_MS);
            });
        }).start();
    }

    private void mostrar() {
        // vivo: el guardián contesta. Si está en modo «solo panel», el bot sigue apagado.
        boolean vivo = estado != null && !Motor.claveVieja(estado);
        boolean encendido = vivo && !Motor.soloPanel(estado);
        String e = encendido ? estado.optString("estado") : "apagado";
        String error = encendido && !estado.isNull("error") ? estado.optString("error", "") : "";
        String num = encendido && !estado.isNull("numero") ? estado.optString("numero") : "";
        if (vivo) {
            mostrarInstalar = false;
            Motor.ajustes(this).edit().putBoolean("instalado", true).apply();
        }
        // Quien ya tenía el bot andando antes de esta versión: se lo cuida igual que si lo hubiera
        // encendido ahora (el Vigilante lo vuelve a encender si el teléfono cierra Termux)
        if (encendido && !Vigilante.yaSeSabe(this)) Vigilante.anotar(this, true);
        String falta = motor.queFalta();
        boolean instalado = estaInstalado();

        // Actualización: si el bot que anda es de otra versión, se reemplaza solo por el de esta app
        if (encendido && !motor.desactualizado(estado)) {
            if (actualizando) Toast.makeText(this, t("Listo: el bot quedó actualizado."), Toast.LENGTH_LONG).show();
            actualizando = false;
            actualizacionFallida = false;
            Motor.ajustes(this).edit().putString("versionInstalada", motor.versionEmpaquetada()).apply();
        } else if (encendido && !actualizando && !actualizacionFallida && !ocupado) {
            actualizar();
        }
        if (actualizando && System.currentTimeMillis() - actualizandoDesde > ACTUALIZAR_MAXIMO_MS) {
            actualizando = false;
            actualizacionFallida = true;
            mostrarInstalar = true;
        }
        if (actualizando && Motor.problemaActualizando != null) {
            final String problema = Motor.problemaActualizando;
            Motor.problemaActualizando = null;
            actualizando = false;
            actualizacionFallida = true;
            mostrarInstalar = true;
            new AlertDialog.Builder(this)
                    .setTitle(primeraVez ? t("No se pudo instalar") : t("No se pudo actualizar"))
                    .setMessage(primeraVez
                            ? t("Revisá que haya internet y tocá «Reintentar».\n\nLo último que pasó:\n{0}", problema)
                            : t("El bot viejo sigue andando. Revisá que haya internet y tocá «Reintentar».\n\nLo último que pasó:\n{0}", problema))
                    .setPositiveButton(t("Reintentar"), (d, w) -> {
                        actualizacionFallida = false;
                        if (primeraVez) instalar();
                        else actualizar();
                    })
                    .setNegativeButton(t("Cerrar"), null)
                    .show();
        }
        ver(cajaAvance, actualizando);
        if (actualizando) {
            int va = Math.max(Motor.avance, 2);
            barra.setProgress(va);
            String paso = va < 15 ? t("Preparando la versión nueva") : va < 25 ? t("Preparando") : va < 50 ? t("Revisando los programas") : va < 75 ? t("Instalando las librerías") : va < 90 ? t("Probando que ande") : t("Encendiendo el bot nuevo");
            textoAvance.setText(paso + " · " + va + " %");
        }

        boolean verInstalar = false, verNumero = false, verCodigo = false, verListo = false;
        switch (actualizando ? "actualizando" : e) {
            case "actualizando":
                if (primeraVez) {
                    titulo.setText(t("Instalando el bot…"));
                    detalle.setText(t("Necesita internet. La primera vez puede tardar varios minutos; podés dejar la app en segundo plano."));
                } else {
                    titulo.setText(t("Actualizando el bot…"));
                    detalle.setText(t("Se está poniendo la versión nueva. Tarda uno o dos minutos y necesita internet. "
                            + "No hace falta vincular de nuevo."));
                }
                break;
            case "apagado":
                if (falta != null) {
                    titulo.setText(t("Falta Termux"));
                    detalle.setText(falta);
                } else if (!instalado) {
                    // Primera vez: directo a instalar. No se prueba encender, porque en un Termux
                    // nuevo eso solo llena el teléfono de avisos de error («allow-external-apps»).
                    titulo.setText(t("Primero hay que instalarlo"));
                    detalle.setText(t("Seguí los pasos de abajo."));
                    verInstalar = true;
                } else if (mostrarInstalar) {
                    titulo.setText(t("No arrancó"));
                    detalle.setText(t("Mirá la ayuda de abajo."));
                    verInstalar = true;
                } else {
                    titulo.setText(t("Apagado"));
                    detalle.setText(t("Tocá «Encender» para prender el bot. El panel de control se puede usar igual."));
                }
                break;
            case "sin_vincular":
                titulo.setText(t("Falta vincular WhatsApp"));
                detalle.setText(error.isEmpty() ? t("Se hace una sola vez, con un código.") : error);
                verNumero = true;
                break;
            case "sesion_cerrada":
                titulo.setText(t("WhatsApp cerró la sesión"));
                detalle.setText(t("Hay que vincular de nuevo."));
                verNumero = true;
                break;
            case "pidiendo_codigo":
                titulo.setText(t("Pidiendo el código…"));
                detalle.setText(t("Tarda unos segundos."));
                break;
            case "esperando_codigo": {
                titulo.setText(t("Escribí el código en WhatsApp"));
                detalle.setText(t("Esta pantalla avisa sola cuando quede vinculado."));
                codigo.setText(estado.optString("codigo", ""));
                int s = estado.optInt("segundos", 0);
                vence.setText(t("Vence en {0}", (s / 60) + ":" + String.format("%02d", s % 60)));
                verCodigo = true;
                break;
            }
            case "conectando":
                titulo.setText(t("Conectando…"));
                detalle.setText(t("Entrando a WhatsApp."));
                break;
            case "conectado":
                titulo.setText(t("Conectado"));
                detalle.setText(num.isEmpty() ? t("El bot está andando.") : t("El bot está andando en el +{0}.", num));
                verListo = true;
                break;
            case "reconectando":
                titulo.setText(t("Reconectando…"));
                detalle.setText(t("Se cortó la conexión con WhatsApp. Vuelve solo cuando haya internet."));
                break;
            default:
                titulo.setText(t("Hay un problema"));
                detalle.setText(error.isEmpty() ? t("El bot no pudo arrancar.") : error);
                break;
        }
        if (actualizacionFallida && !encendido) {
            detalle.setText(t("No se pudo instalar. Revisá que haya internet y tocá «Instalar de nuevo» acá abajo."));
        }
        boton.setText(encendido ? t("Apagar") : instalado ? t("Encender") : t("Instalar"));
        if (encendidoVisto == null || encendidoVisto != encendido) {
            encendidoVisto = encendido;
            android.graphics.drawable.Drawable fondo = encendido ? fondoApagar : fondoEncender;
            boton.setLayerType(fondo instanceof Acabado || (paleta.propio && "neon".equals(paleta.acabadoDetalle) && !encendido)
                    ? View.LAYER_TYPE_SOFTWARE : View.LAYER_TYPE_NONE, null);
            boton.setBackground(fondo);
            boton.setTextColor(Tema.textoBoton(paleta, encendido ? 2 : 0));
        }
        // si el título cambió, aparece con un fundido corto
        if (!titulo.getText().toString().equals(tituloAntes) && tituloAntes != null && !sinAnimaciones()) {
            titulo.setAlpha(0.2f);
            Animar.de(titulo).alpha(1f).setDuration(260).start();
            detalle.setAlpha(0.2f);
            Animar.de(detalle).alpha(1f).setDuration(320).start();
        }
        tituloAntes = titulo.getText().toString();
        boton.setEnabled(falta == null || encendido);
        // la ayuda de «no arrancó» y el botón para reinstalar solo tienen sentido si ya se instaló
        ver(botonReinstalar, instalado);
        ver(ayudaArranque, instalado);
        ver(pasoInstalar, verInstalar);
        ver(pasoNumero, verNumero);
        ver(pasoCodigo, verCodigo);
        ver(pasoListo, verListo && !oculta("uso"));
        // el panel ya no necesita el bot encendido: alcanza con que esté instalado
        ver(pasoPanel, instalado && falta == null && !Motor.claveVieja(estado) && !actualizando
                && !(encendido && motor.desactualizado(estado)));
        // recién tiene sentido cuando el bot ya está instalado en Termux
        ver(pasoBateria, instalado && falta == null && !oculta("bateria"));
    }

    // ---------- que no se apague ----------

    /** Marca cada paso como hecho o pendiente. Lo que el celular no deja saber queda sin marca. */
    private void revisarBateria() {
        if (estadoBateria == null || motor.queFalta() != null) return;
        marcar(estadoBateria, Bateria.bateriaLibre(this));
        ver(filaAutoinicio, Bateria.tieneAutoinicio());
        marcar(estadoAutoinicio, Bateria.autoinicio(this));
        ver(filaSamsung, Bateria.esSamsung());
    }

    private void marcar(TextView estado, Boolean hecho) {
        if (estado.getTag() instanceof View[]) {
            for (View v : (View[]) estado.getTag()) ver(v, !Boolean.TRUE.equals(hecho));
        }
        if (hecho == null) {
            estado.setText("");
            ver(estado, false);
            return;
        }
        ver(estado, true);
        estado.setText(hecho ? t("✓ Listo") : t("✗ Falta"));
        estado.setTextColor(hecho ? paleta.detalle : paleta.rojo);
    }

    private void abrirAjuste(java.util.List<Intent> pantallas, String queHacer) {
        if (Bateria.abrirPrimera(this, pantallas)) {
            Toast.makeText(this, queHacer, Toast.LENGTH_LONG).show();
        } else {
            aviso(t("No encontré esa pantalla"), t("Hacelo a mano: Ajustes → Aplicaciones → la boticaria → Batería → «Sin restricciones»."));
        }
    }

    /** Un paso de la lista: título con su marca (✓/✗), explicación y, si hace falta, un botón. */
    private TextView fila(LinearLayout donde, String titulo, String ayuda, String textoBoton, View.OnClickListener alTocar) {
        LinearLayout cabeza = new LinearLayout(this);
        cabeza.setOrientation(LinearLayout.HORIZONTAL);
        cabeza.setGravity(Gravity.CENTER_VERTICAL);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = dp(16);
        cabeza.setLayoutParams(lp);
        TextView t = texto(titulo, 16, true);
        t.setLayoutParams(new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));
        cabeza.addView(t);
        TextView estado = texto("", 15, true);
        estado.setLayoutParams(new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        ver(estado, false);
        cabeza.addView(estado);
        donde.addView(cabeza);
        TextView explicacion = texto(ayuda, 14, false);
        donde.addView(explicacion);
        if (textoBoton != null) {
            Button b = boton(textoBoton, false, alTocar);
            donde.addView(b);
            // cuando el paso ya está hecho se esconden la explicación y el botón: queda solo lo que falta
            estado.setTag(new View[]{explicacion, b});
        }
        return estado;
    }

    // ---------- el botón ----------

    /**
     * Abre el panel de control. Si el bot está apagado, antes arranca el guardián en modo «solo
     * panel» (sin WhatsApp), así se puede configurar todo sin encender el bot.
     */
    private void abrirPanel() {
        if (estado != null && !Motor.claveVieja(estado)) {
            startActivity(new Intent(this, PanelActivity.class));
            return;
        }
        if (!motor.versionEmpaquetada().equals(Motor.ajustes(this).getString("versionInstalada", ""))) {
            // el bot de Termux es de antes de esta función: primero se actualiza (queda encendido)
            Toast.makeText(this, t("Primero se actualiza el bot. Después vas a poder abrir el panel aunque esté apagado."), Toast.LENGTH_LONG).show();
            actualizar();
            return;
        }
        conPermiso(() -> {
            titulo.setText(t("Abriendo el panel…"));
            detalle.setText(t("Se prepara sin encender el bot. Tarda unos segundos."));
            boton.setEnabled(false);
            ocupado = true;
            new Thread(() -> {
                final JSONObject e = motor.abrirPanelYEsperar();
                runOnUiThread(() -> {
                    ocupado = false;
                    if (isFinishing() || isDestroyed()) return;
                    estado = e;
                    mostrar();
                    if (e != null && !Motor.claveVieja(e)) {
                        startActivity(new Intent(this, PanelActivity.class));
                    } else {
                        aviso(t("No se pudo abrir el panel"), t("El bot no contestó. Esperá unos segundos y probá de nuevo."));
                    }
                });
            }).start();
        });
    }

    private void alTocarBoton() {
        boolean encendido = estado != null && !Motor.claveVieja(estado) && !Motor.soloPanel(estado);
        if (encendido) {
            new AlertDialog.Builder(this)
                    .setTitle(t("¿Apagar el bot?"))
                    .setMessage(t("Deja de contestar los comandos hasta que lo enciendas de nuevo. No se pierde la vinculación."))
                    .setPositiveButton(t("Apagar"), (d, w) -> {
                        Vigilante.anotar(this, false); // apagado a propósito: que no lo reencienda
                        titulo.setText(t("Apagando…"));
                        detalle.setText("");
                        enSegundoPlano(() -> {
                            motor.apagar();
                            Thread.sleep(900);
                            return null;
                        });
                    })
                    .setNegativeButton(t("Cancelar"), null)
                    .show();
            return;
        }
        if (!estaInstalado()) {
            instalar();
            return;
        }
        if (!motor.versionEmpaquetada().equals(Motor.ajustes(this).getString("versionInstalada", ""))) {
            // el bot de Termux es de una versión anterior: se actualiza (y queda encendido)
            actualizar();
            return;
        }
        conPermiso(() -> {
            Vigilante.anotar(this, true); // encendido a propósito: si el teléfono lo cierra, se reenciende
            titulo.setText(t("Encendiendo…"));
            detalle.setText("");
            boton.setEnabled(false);
            ocupado = true;
            new Thread(() -> {
                final JSONObject e = motor.encenderYEsperar();
                runOnUiThread(() -> {
                    ocupado = false;
                    if (isFinishing() || isDestroyed()) return;
                    estado = e;
                    if (e == null || Motor.claveVieja(e)) mostrarInstalar = true;
                    mostrar();
                });
            }).start();
        });
    }

    /** Corre la acción, pidiendo antes el permiso que necesite el motor. */
    private void conPermiso(Runnable accion) {
        String falta = motor.queFalta();
        if (falta != null) {
            aviso(t("No se puede todavía"), falta);
            return;
        }
        String permiso = motor.permiso();
        if (permiso != null && Build.VERSION.SDK_INT >= 23) {
            trasPermiso = accion;
            requestPermissions(new String[]{permiso}, PEDIR_PERMISO);
            return;
        }
        accion.run();
    }

    @Override
    public void onRequestPermissionsResult(int pedido, String[] permisos, int[] resultados) {
        if (pedido != PEDIR_PERMISO) return;
        Runnable accion = trasPermiso;
        trasPermiso = null;
        if (resultados.length > 0 && resultados[0] == PackageManager.PERMISSION_GRANTED) {
            if (accion != null) accion.run();
        } else {
            mostrarInstalar = true;
            actualizacionFallida = true;
            mostrar();
            aviso(t("Sin ese permiso no puedo encenderlo desde acá"),
                    t("Probá de nuevo con «Instalar de nuevo»."));
        }
    }

    // ---------- actualizar ----------

    /** Pone el bot que viene en esta app en ~/la-boticaria y corre su instalador en segundo plano (MotorInterno). */
    private void actualizar() {
        if (trasPermiso != null) return; // ya se está pidiendo el permiso
        conPermiso(() -> {
            Motor.avance = 0;
            Motor.problemaActualizando = null;
            if (motor.actualizar()) {
                actualizando = true;
                actualizandoDesde = System.currentTimeMillis();
            } else {
                actualizacionFallida = true;
                mostrarInstalar = true;
            }
            mostrar();
        });
    }

    private String versionApp() {
        try {
            return getPackageManager().getPackageInfo(getPackageName(), 0).versionName;
        } catch (Exception e) {
            return "";
        }
    }

    // ---------- instalar ----------

    /**
     * Instala todo sin salir de la app: primero los programas básicos de Termux (el «bootstrap», que
     * viene dentro del APK; muestra su propio cartel) y después el bot, como una actualización.
     */
    private void instalar() {
        primeraVez = !estaInstalado();
        if (MotorInterno.hayBootstrap()) {
            actualizar();
            return;
        }
        titulo.setText(t("Preparando los programas básicos…"));
        detalle.setText(t("Se hace una sola vez. Tarda menos de un minuto."));
        com.termux.app.TermuxInstaller.setupBootstrapIfNeeded(this, () -> {
            if (isFinishing() || isDestroyed()) return;
            if (MotorInterno.hayBootstrap()) {
                actualizar();
            } else {
                actualizacionFallida = true;
                mostrarInstalar = true;
                mostrar();
            }
        });
    }

    /** Si alguna vez se vio el bot andando en este teléfono (o sea, ya se instaló). */
    private boolean estaInstalado() {
        return Motor.ajustes(this).getBoolean("instalado", false);
    }

    // ---------- vincular ----------

    /** Acomoda el número como lo hayan escrito y pregunta si es ese antes de pedir el código. */
    private void pedirCodigo() {
        final String limpio = Numero.normalizar(numero.getText().toString());
        if (limpio == null) {
            numero.setError(t("Falta el número completo. Ejemplo: 388 412-3456"));
            return;
        }
        new AlertDialog.Builder(this)
                .setTitle(t("¿Es tu número?"))
                .setMessage(Numero.paraMostrar(limpio))
                .setPositiveButton(t("Sí, pedir código"), (d, w) -> pedirCodigo(limpio))
                .setNegativeButton(t("No, corregir"), null)
                .show();
    }

    private void pedirCodigo(final String limpio) {
        numero.setText(Numero.paraMostrar(limpio));
        Motor.ajustes(this).edit().putString("numero", limpio).apply();
        pedir.setEnabled(false);
        pedir.setText(t("Pidiendo el código…"));
        ocupado = true;
        new Thread(() -> {
            String problema = null;
            try {
                JSONObject r = motor.vincular(limpio);
                if (r.has("error") && !r.isNull("error") && r.has("mensaje")) problema = r.optString("mensaje");
            } catch (Exception e) {
                problema = t("El bot no responde. Fijate que siga encendido.");
            }
            final String error = problema;
            final JSONObject e = motor.estado();
            runOnUiThread(() -> {
                ocupado = false;
                if (isFinishing() || isDestroyed()) return;
                pedir.setEnabled(true);
                pedir.setText(t("Pedir código"));
                estado = e;
                mostrar();
                if (error != null) aviso(t("No se pudo pedir el código"), error);
            });
        }).start();
    }

    private void confirmarCerrarSesion() {
        new AlertDialog.Builder(this)
                .setTitle(t("¿Cerrar la sesión de WhatsApp?"))
                .setMessage(t("El bot deja de estar vinculado a tu WhatsApp. Para volver a usarlo hay que pedir un código nuevo."))
                .setPositiveButton(t("Cerrar sesión"), (d, w) -> {
                    titulo.setText(t("Cerrando sesión…"));
                    enSegundoPlano(() -> motor.cerrarSesion());
                })
                .setNegativeButton(t("Cancelar"), null)
                .show();
    }

    // ---------- ayudas ----------

    private interface Tarea {
        Object hacer() throws Exception;
    }

    /** Hace algo con el motor sin trabar la pantalla y después vuelve a leer el estado. */
    private void enSegundoPlano(final Tarea tarea) {
        ocupado = true;
        new Thread(() -> {
            try {
                tarea.hacer();
            } catch (Exception ignorado) {
            }
            final JSONObject e = motor.estado();
            runOnUiThread(() -> {
                ocupado = false;
                if (isFinishing() || isDestroyed()) return;
                estado = e;
                mostrar();
            });
        }).start();
    }

    private boolean abrir(String paquete) {
        Intent i = getPackageManager().getLaunchIntentForPackage(paquete);
        if (i == null) {
            aviso(t("No la encontré"), t("Esa app no está instalada en este teléfono."));
            return false;
        }
        try {
            startActivity(i);
            return true;
        } catch (Exception e) {
            return false;
        }
    }

    private void copiar(String texto, String listo) {
        ClipboardManager portapapeles = (ClipboardManager) getSystemService(CLIPBOARD_SERVICE);
        if (portapapeles == null) return;
        try {
            portapapeles.setPrimaryClip(ClipData.newPlainText("la boticaria", texto));
            Toast.makeText(this, listo, Toast.LENGTH_LONG).show();
        } catch (Exception e) {
            aviso(t("No se pudo copiar"), t("El teléfono no dejó copiar el texto."));
        }
    }

    private void aviso(String t, String m) {
        if (isFinishing()) return;
        new AlertDialog.Builder(this).setTitle(t).setMessage(m).setPositiveButton(t("Entendido"), null).show();
    }

    private void ver(View v, boolean si) {
        boolean aparece = si && v.getVisibility() != View.VISIBLE;
        v.setVisibility(si ? View.VISIBLE : View.GONE);
        // las tarjetas que aparecen lo hacen subiendo y fundiéndose
        if (aparece && v instanceof LinearLayout && v.isAttachedToWindow() && !sinAnimaciones()) {
            v.setAlpha(0f);
            v.setTranslationY(dp(14));
            Animar.de(v).alpha(1f).translationY(0).setStartDelay(0).setDuration(260)
                    .setInterpolator(new android.view.animation.DecelerateInterpolator()).start();
        }
    }

    private int dp(int n) {
        return (int) (n * getResources().getDisplayMetrics().density + 0.5f);
    }

    private LinearLayout tarjeta() {
        LinearLayout t = new LinearLayout(this);
        t.setOrientation(LinearLayout.VERTICAL);
        t.setBackground(Tema.tarjeta(this, paleta));
        int m = dp(16);
        t.setPadding(m, m, m, m);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = dp(14);
        t.setLayoutParams(lp);
        return t;
    }

    private Button boton(String texto, boolean principal, View.OnClickListener alTocar) {
        Button b = new Button(this, null, 0, principal ? R.style.BotonPrincipal : R.style.BotonSecundario);
        b.setText(texto);
        b.setOnClickListener(alTocar);
        if (paleta.propio) {
            android.graphics.drawable.Drawable fondo = Tema.boton(this, paleta, principal ? 0 : 1);
            if (fondo instanceof android.graphics.drawable.RippleDrawable && principal && "neon".equals(paleta.acabadoDetalle)) {
                b.setLayerType(View.LAYER_TYPE_SOFTWARE, null); // el resplandor neón se dibuja en software
            }
            b.setBackground(fondo);
            b.setTextColor(Tema.textoBoton(paleta, principal ? 0 : 1));
        }
        animarToque(b);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = dp(8);
        b.setLayoutParams(lp);
        return b;
    }

    private TextView texto(String s, int tamano, boolean fuerte) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(tamano);
        Tema.texto(t, this, paleta, fuerte);
        if (fuerte) t.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        t.setLineSpacing(0, 1.15f);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = fuerte ? 0 : dp(6);
        t.setLayoutParams(lp);
        return t;
    }
}
