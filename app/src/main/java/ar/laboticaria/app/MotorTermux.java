package ar.laboticaria.app;

import static ar.laboticaria.app.Idioma.t;

import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Build;

import java.io.IOException;
import java.io.InputStream;

/** El bot corre dentro de Termux (carpeta ~/la-boticaria). La app lo instala y lo enciende con RUN_COMMAND. */
final class MotorTermux extends Motor {
    static final String TERMUX = "com.termux";
    private static final String PERMISO = "com.termux.permission.RUN_COMMAND";
    private static final String BASH = "/data/data/com.termux/files/usr/bin/bash";
    private static final String CASA = "/data/data/com.termux/files/home";
    private static final String CARPETA = CASA + "/la-boticaria";

    MotorTermux(Context c) {
        super(c);
    }

    @Override
    String descripcion() {
        return t("El bot corre dentro de Termux, en este teléfono.");
    }

    @Override
    String queFalta() {
        try {
            app.getPackageManager().getPackageInfo(TERMUX, 0);
            return null;
        } catch (PackageManager.NameNotFoundException e) {
            return t("Falta la app Termux en este teléfono. Instalala (desde F-Droid o GitHub) y volvé.");
        }
    }

    @Override
    String permiso() {
        if (Build.VERSION.SDK_INT < 23 || queFalta() != null) return null;
        return app.checkSelfPermission(PERMISO) == PackageManager.PERMISSION_GRANTED ? null : PERMISO;
    }

    /** Le pide a Termux que corra algo. "aLaVista": en una ventana de Termux, para ver el avance. */
    private boolean correr(String programa, String[] argumentos, String carpeta, boolean aLaVista) {
        if (queFalta() != null || permiso() != null) return false;
        try {
            Intent i = new Intent();
            i.setClassName(TERMUX, "com.termux.app.RunCommandService");
            i.setAction("com.termux.RUN_COMMAND");
            i.putExtra("com.termux.RUN_COMMAND_PATH", programa);
            i.putExtra("com.termux.RUN_COMMAND_ARGUMENTS", argumentos);
            i.putExtra("com.termux.RUN_COMMAND_WORKDIR", carpeta);
            i.putExtra("com.termux.RUN_COMMAND_BACKGROUND", !aLaVista);
            i.putExtra("com.termux.RUN_COMMAND_SESSION_ACTION", "0");
            if (Build.VERSION.SDK_INT >= 26) app.startForegroundService(i);
            else app.startService(i);
            return true;
        } catch (Exception e) {
            return false;
        }
    }

    @Override
    boolean encender() {
        return correr(CARPETA + "/iniciar.sh", new String[]{clave()}, CARPETA, false);
    }

    @Override
    boolean encenderPanel() {
        return correr(CARPETA + "/iniciar.sh", new String[]{clave(), "--solo-panel"}, CARPETA, false);
    }

    @Override
    boolean instalar() {
        try {
            return correr(BASH, new String[]{"-c", comandoInstalar()}, CASA, true);
        } catch (IOException e) {
            return false;
        }
    }

    /**
     * Actualizar: el mismo instalador, pedido a Termux en segundo plano (sin pegar nada). Las
     * instalaciones viejas ya tienen activado «allow-external-apps», que es lo que hace falta.
     *
     * El bot no viaja dentro del pedido (es grande y Termux lo descarta en silencio): la app lo
     * ofrece una sola vez en 127.0.0.1, con una contraseña de un solo uso, y el comando que se le
     * pasa a Termux solo lo baja de ahí. El instalador apaga el bot viejo, deja la sesión, la
     * configuración y las monedas como estaban, y enciende el nuevo.
     */
    @Override
    boolean actualizar() {
        final byte[] paquete;
        try (InputStream in = app.getAssets().open("bot.b64")) {
            paquete = android.util.Base64.decode(new String(leerTodo(in), "US-ASCII").trim(), android.util.Base64.DEFAULT);
        } catch (Exception e) {
            return false;
        }
        final java.net.ServerSocket servidor;
        try {
            servidor = new java.net.ServerSocket(0, 4, java.net.InetAddress.getByName("127.0.0.1"));
            servidor.setSoTimeout(15 * 60 * 1000); // si Termux no avisa nada en 15 minutos, se cierra
        } catch (IOException e) {
            return false;
        }
        byte[] azar = new byte[16];
        new java.security.SecureRandom().nextBytes(azar);
        StringBuilder t = new StringBuilder();
        for (byte b : azar) t.append(String.format("%02x", b & 0xFF));
        final String contrasena = t.toString();
        avance = 5;
        problemaActualizando = null;
        // Atiende tres pedidos de Termux: bajar el bot, avisar el avance (para la barrita) y avisar un error.
        new Thread(() -> {
            try {
                for (int pedidos = 0; pedidos < 40; pedidos++) {
                    try (java.net.Socket cliente = servidor.accept()) {
                        cliente.setSoTimeout(15000);
                        java.io.InputStream entrada = cliente.getInputStream();
                        String pedido = renglon(entrada);
                        int largo = 0;
                        for (String cabecera = renglon(entrada); cabecera != null && !cabecera.isEmpty(); cabecera = renglon(entrada)) {
                            if (cabecera.toLowerCase(java.util.Locale.ROOT).startsWith("content-length:")) {
                                try {
                                    largo = Math.min(20000, Integer.parseInt(cabecera.substring(15).trim()));
                                } catch (NumberFormatException ignorado) {
                                }
                            }
                        }
                        java.io.OutputStream salida = cliente.getOutputStream();
                        String base = "/" + contrasena + "/";
                        String ruta = pedido == null ? "" : pedido.replaceFirst("^[A-Z]+ ", "").replaceFirst(" HTTP/.*$", "");
                        if (!ruta.startsWith(base)) {
                            salida.write("HTTP/1.0 404 Not Found\r\nContent-Length: 0\r\n\r\n".getBytes("US-ASCII"));
                            continue;
                        }
                        String que = ruta.substring(base.length());
                        if (que.equals("bot")) {
                            salida.write(("HTTP/1.0 200 OK\r\nContent-Type: application/gzip\r\nContent-Length: " + paquete.length + "\r\n\r\n").getBytes("US-ASCII"));
                            salida.write(paquete);
                            avance = 15;
                        } else if (que.startsWith("paso/")) {
                            try {
                                avance = Math.max(avance, Math.min(99, Integer.parseInt(que.substring(5))));
                            } catch (NumberFormatException ignorado) {
                            }
                            salida.write("HTTP/1.0 200 OK\r\nContent-Length: 0\r\n\r\n".getBytes("US-ASCII"));
                        } else if (que.equals("error")) {
                            byte[] cuerpo = new byte[largo];
                            int leidos = 0;
                            while (leidos < largo) {
                                int n = entrada.read(cuerpo, leidos, largo - leidos);
                                if (n < 0) break;
                                leidos += n;
                            }
                            String texto = new String(cuerpo, 0, leidos, "UTF-8").trim();
                            problemaActualizando = texto.isEmpty() ? t("La actualización se cortó.") : texto;
                            salida.write("HTTP/1.0 200 OK\r\nContent-Length: 0\r\n\r\n".getBytes("US-ASCII"));
                            return;
                        }
                        salida.flush();
                        if (avance >= 90) return; // ya está encendiendo el nuevo: lo que falta se ve en el estado
                    }
                }
            } catch (IOException ignorado) {
            } finally {
                try {
                    servidor.close();
                } catch (IOException ignorado) {
                }
            }
        }).start();
        String direccion = "http://127.0.0.1:" + servidor.getLocalPort() + "/" + contrasena;
        String comando = "mkdir -p ~/la-boticaria && cd ~/la-boticaria && {"
                + " echo \"Actualizando: $(date)\";"
                + " (curl -sf --max-time 120 -o .nuevo.tgz " + direccion + "/bot"
                + " || node -e \"fetch(process.argv[1]).then(r=>r.ok?r.arrayBuffer():Promise.reject(r.status)).then(b=>require('fs').writeFileSync('.nuevo.tgz',Buffer.from(b))).catch(e=>{console.error(e);process.exit(1)})\" " + direccion + "/bot)"
                + " && tar xzf .nuevo.tgz && rm -f .nuevo.tgz && BOTICARIA_AVANCE=" + direccion + " bash instalar.sh " + clave()
                + " || { tail -n 20 actualizacion.log | curl -s -m 5 --data-binary @- " + direccion + "/error; };"
                + " } > actualizacion.log 2>&1";
        if (correr(BASH, new String[]{"-c", comando}, CASA, false)) return true;
        try {
            servidor.close();
        } catch (IOException ignorado) {
        }
        return false;
    }

    /** Un renglón de un pedido HTTP (sin el fin de renglón), o null si se cortó. */
    private static String renglon(java.io.InputStream in) throws IOException {
        StringBuilder s = new StringBuilder();
        for (int c = in.read(); c >= 0; c = in.read()) {
            if (c == '\n') return s.toString();
            if (c != '\r' && s.length() < 4000) s.append((char) c);
        }
        return s.length() > 0 ? s.toString() : null;
    }

    /** Un solo comando: desarma el bot que viene dentro de la app y corre su instalador. */
    @Override
    String comandoInstalar() throws IOException {
        String carga;
        try (InputStream in = app.getAssets().open("bot.b64")) {
            carga = new String(leerTodo(in), "US-ASCII").trim();
        }
        return "mkdir -p ~/la-boticaria && cd ~/la-boticaria && echo " + carga
                + " | base64 -d | tar xz && bash instalar.sh " + clave();
    }

    @Override
    void mostrarInstalacion(Activity pantalla) {
        Intent i = pantalla.getPackageManager().getLaunchIntentForPackage(TERMUX);
        if (i == null) return;
        try {
            pantalla.startActivity(i);
        } catch (Exception ignorado) {
        }
    }
}
