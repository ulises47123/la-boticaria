package ar.laboticaria.app;

import android.content.Context;

import java.util.HashMap;

/**
 * Idiomas de la app (pedido de Terius): español, inglés EE. UU., inglés Reino Unido, alemán y uno
 * semi oculto, «pirata», que es español escrito como si fuera un pirata.
 *
 * El texto en español es la clave: t("Encender") devuelve la traducción del idioma elegido, o el
 * mismo español si falta. Las partes que cambian van como {0}, {1}...
 */
final class Idioma {
    private Idioma() {
    }

    static final String[] CODIGOS = {"es", "en_US", "en_GB", "de", "pirata"};
    static final String[] NOMBRES = {"Español", "English (US)", "English (UK)", "Deutsch", "Pirata"};
    static final String[] CORTOS = {"ES", "EN", "EN", "DE", "☠"};

    /** 0 español, 1 inglés EE. UU., 2 inglés Reino Unido, 3 alemán, 4 pirata. */
    private static int actual = 0;

    /** Lee el idioma guardado. Se llama al abrir cada pantalla. */
    static void iniciar(Context c) {
        actual = indice(Motor.ajustes(c).getString("idioma", "es"));
    }

    static void elegir(Context c, String codigo) {
        Motor.ajustes(c).edit().putString("idioma", codigo).apply();
        actual = indice(codigo);
    }

    static String codigo() {
        return CODIGOS[actual];
    }

    static int actual() {
        return actual;
    }

    private static int indice(String codigo) {
        for (int i = 0; i < CODIGOS.length; i++) if (CODIGOS[i].equals(codigo)) return i;
        return 0;
    }

    static String t(String es, Object... valores) {
        String s = es;
        if (actual > 0) {
            String[] fila = TEXTOS.get(es);
            if (fila != null && fila[actual - 1] != null) s = fila[actual - 1];
        }
        for (int i = 0; i < valores.length; i++) s = s.replace("{" + i + "}", String.valueOf(valores[i]));
        return s;
    }

    private static final HashMap<String, String[]> TEXTOS = new HashMap<>();

    /** español, inglés EE. UU., inglés Reino Unido, alemán, pirata */
    private static void d(String es, String us, String uk, String de, String pirata) {
        TEXTOS.put(es, new String[]{us, uk, de, pirata});
    }

    static {
        // ---------- estilo neón y guía de la primera vez ----------
        d("Tocá este botón y la app instala todo sola, sin abrir otra app. Tarda unos minutos y necesita internet. Se hace una sola vez.", "Tap this button and the app installs everything by itself, without opening another app. It takes a few minutes and needs internet. It's done only once.", "Tap this button and the app installs everything by itself, without opening another app. It takes a few minutes and needs internet. It's done only once.", "Tippe auf diesen Knopf, und die App installiert alles selbst, ohne eine andere App zu öffnen. Das dauert ein paar Minuten und braucht Internet. Es passiert nur einmal.", "Tocá este botón y el barco se arma solo, sin abrir otro barco. Tarda unos minutos y necesita viento (internet). Se hace una sola vez.");
        d("Cuando termina, el bot se enciende solo. Acá vas a ver en qué está. Te va a pedir tu número para vincular WhatsApp con un código.", "When it's done, the bot turns on by itself. Here you'll see what it's doing. It will ask for your number to link WhatsApp with a code.", "When it's done, the bot switches on by itself. Here you'll see what it's doing. It will ask for your number to link WhatsApp with a code.", "Wenn es fertig ist, schaltet sich der Bot selbst ein. Hier siehst du, was er macht. Er fragt nach deiner Nummer, um WhatsApp mit einem Code zu verknüpfen.", "Cuando termina, el barco zarpa solo. Acá vas a ver en qué anda. Te va a pedir tu número para amarrar WhatsApp con un código.");
        d("2. Vincular WhatsApp", "2. Link WhatsApp", "2. Link WhatsApp", "2. WhatsApp verknüpfen", "2. Amarrar WhatsApp");
        d("Personalizar", "Customize", "Customise", "Anpassen", "Pintar el barco a mano");
        d("Tocá una combinación para probarla. Abajo podés personalizar cada parte.", "Tap a combination to try it. Below you can customize each part.", "Tap a combination to try it. Below you can customise each part.", "Tippe auf eine Kombination, um sie auszuprobieren. Unten kannst du jeden Teil anpassen.", "Tocá una combinación para probarla. Abajo podés pintar cada parte del barco.");
        d("Mostrar en la pantalla", "Show on screen", "Show on screen", "Auf dem Bildschirm zeigen", "Mostrar en cubierta");
        d("Clásico", "Classic", "Classic", "Klassisch", "Clásico de puerto");
        d("Guía", "Guide", "Guide", "Anleitung", "Mapa del tesoro");
        d("Saltar", "Skip", "Skip", "Überspringen", "Saltar por la borda");
        d("Siguiente", "Next", "Next", "Weiter", "Siguiente isla");
        d("Atrás", "Back", "Back", "Zurück", "Virar atrás");
        d("¡Empezar!", "Let's go!", "Let's go!", "Los geht's!", "¡A navegar!");
        d("{0} / {1}", "{0} / {1}", "{0} / {1}", "{0} / {1}", "{0} / {1}");
        d("ACTIVO", "ACTIVE", "ACTIVE", "AKTIV", "A TODA VELA");
        d("APAGADO", "OFF", "OFF", "AUS", "EN PUERTO");
        d("FALTA VINCULAR", "NOT LINKED", "NOT LINKED", "NICHT VERKNÜPFT", "SIN AMARRAR");
        d("CONECTANDO", "CONNECTING", "CONNECTING", "VERBINDET", "ZARPANDO");
        d("PROBLEMA", "PROBLEM", "PROBLEM", "PROBLEM", "¡TORMENTA!");
        d("¡Hola! Soy la boticaria", "Hi! I'm la boticaria", "Hi! I'm la boticaria", "Hallo! Ich bin la boticaria", "¡Ahoy! Soy la boticaria");
        d("Un bot para tus grupos de WhatsApp: stickers, música, juegos y más. Te muestro rápido qué hay que hacer. Es una sola vez.", "A bot for your WhatsApp groups: stickers, music, games and more. Let me quickly show you what to do. It's a one-time thing.", "A bot for your WhatsApp groups: stickers, music, games and more. Let me quickly show you what to do. It's a one-off.", "Ein Bot für deine WhatsApp-Gruppen: Sticker, Musik, Spiele und mehr. Ich zeig dir kurz, was zu tun ist. Das passiert nur einmal.", "Un barco para tus grupos de WhatsApp: stickers, música, juegos y más. Te muestro rápido el mapa. Es una sola vez, marinero.");
        d("1. Instalar", "1. Install", "1. Install", "1. Installieren", "1. Botar el barco");
        d("Tocá este botón. Se abre Termux (una pantalla negra), pegás un texto y esperás unos minutos. Se hace una sola vez y necesita internet.", "Tap this button. Termux opens (a black screen), you paste some text and wait a few minutes. It's done only once and needs internet.", "Tap this button. Termux opens (a black screen), you paste some text and wait a few minutes. It's done only once and needs internet.", "Tippe auf diesen Knopf. Termux öffnet sich (ein schwarzer Bildschirm), du fügst einen Text ein und wartest ein paar Minuten. Das passiert nur einmal und braucht Internet.", "Tocá este botón. Se abre Termux (el mar negro), pegás un texto y esperás unos minutos. Se hace una sola vez y necesita viento (internet).");
        d("2. Encender y vincular", "2. Turn on and link", "2. Switch on and link", "2. Einschalten und verknüpfen", "2. Izar velas y amarrar");
        d("Cuando termine, volvé y tocá «Encender». Acá vas a ver en qué está el bot. Te va a pedir tu número para vincular WhatsApp con un código.", "When it's done, come back and tap \"Turn on\". Here you'll see what the bot is doing. It will ask for your number to link WhatsApp with a code.", "When it's done, come back and tap \"Switch on\". Here you'll see what the bot is doing. It will ask for your number to link WhatsApp with a code.", "Wenn es fertig ist, komm zurück und tippe auf „Einschalten“. Hier siehst du, was der Bot gerade macht. Er fragt nach deiner Nummer, um WhatsApp mit einem Code zu verknüpfen.", "Cuando termine, volvé y tocá «¡Izar velas!». Acá vas a ver en qué anda el barco. Te va a pedir tu número para amarrar WhatsApp con un código.");
        d("3. Que no se apague", "3. Keep it running", "3. Keep it running", "3. Damit er nicht ausgeht", "3. Que no se hunda");
        d("Después aparecen unos pasos para que el celular no cierre el bot. Hacelos una vez y la boticaria queda prendida sola.", "Then some steps show up so the phone doesn't close the bot. Do them once and la boticaria stays on by itself.", "Then some steps show up so the phone doesn't close the bot. Do them once and la boticaria stays on by itself.", "Danach erscheinen ein paar Schritte, damit das Handy den Bot nicht schließt. Mach sie einmal, und la boticaria bleibt von selbst an.", "Después aparecen unos pasos para que el celular no hunda el barco. Hacelos una vez y la boticaria navega sola.");
        d("4. Panel y colores", "4. Panel and colors", "4. Panel and colours", "4. Panel und Farben", "4. Timón y banderas");
        d("Con el panel de control cambiás comandos, stickers y permisos. Con ⚙ elegís el idioma, los colores y podés volver a ver esta guía.", "In the control panel you change commands, stickers and permissions. With ⚙ you pick the language and colors, and you can see this guide again.", "In the control panel you change commands, stickers and permissions. With ⚙ you pick the language and colours, and you can see this guide again.", "Im Kontrollpanel änderst du Befehle, Sticker und Berechtigungen. Mit ⚙ wählst du Sprache und Farben und kannst diese Anleitung nochmal ansehen.", "Con el timón (el panel) cambiás comandos, stickers y permisos. Con ⚙ elegís idioma, banderas y podés volver a ver este mapa.");

        // ---------- encabezado y estado ----------
        d("Buscando el bot…", "Looking for the bot…", "Looking for the bot…", "Bot wird gesucht…",
                "Buscando el barco en el horizonte…");
        d("Encender", "Turn on", "Switch on", "Einschalten", "¡Izar velas!");
        d("Apagar", "Turn off", "Switch off", "Ausschalten", "Arriar velas");
        d("Instalar", "Install", "Install", "Installieren", "Botar el barco");
        d("Actualizando el bot…", "Updating the bot…", "Updating the bot…", "Bot wird aktualisiert…",
                "Reparando el casco del barco…");
        d("Se está poniendo la versión nueva. Tarda uno o dos minutos y necesita internet. No hace falta vincular de nuevo.",
                "Installing the new version. It takes a minute or two and needs internet. You don't need to link again.",
                "Installing the new version. It takes a minute or two and needs an internet connection. You don't need to link again.",
                "Die neue Version wird installiert. Das dauert ein, zwei Minuten und braucht Internet. Du musst nicht neu verknüpfen.",
                "¡Arrr! Le estamos poniendo velas nuevas al barco. Tarda uno o dos minutos y necesita viento (internet). No hace falta volver a amarrarlo.");
        d("Falta Termux", "Termux is missing", "Termux is missing", "Termux fehlt", "¡Falta Termux, marinero!");
        d("Primero hay que instalarlo", "First you need to install it", "First you need to install it",
                "Zuerst musst du es installieren", "Primero hay que botar el barco");
        d("Seguí los pasos de abajo.", "Follow the steps below.", "Follow the steps below.",
                "Folge den Schritten unten.", "Seguí el mapa del tesoro de abajo.");
        d("No arrancó", "It didn't start", "It didn't start", "Es ist nicht gestartet", "¡El barco no zarpó!");
        d("Mirá la ayuda de abajo.", "Check the help below.", "Have a look at the help below.",
                "Schau dir die Hilfe unten an.", "Mirá la bitácora de abajo, grumete.");
        d("Apagado", "Off", "Off", "Aus", "Anclado en el puerto");
        d("Tocá «Encender» para prender el bot. El panel de control se puede usar igual.",
                "Tap \"Turn on\" to start the bot. You can still use the control panel.",
                "Tap \"Switch on\" to start the bot. You can still use the control panel.",
                "Tippe auf „Einschalten“, um den Bot zu starten. Das Kontrollzentrum kannst du trotzdem benutzen.",
                "Tocá «¡Izar velas!» para que el barco zarpe. El timón (el panel) se puede usar igual.");
        d("Falta vincular WhatsApp", "WhatsApp isn't linked yet", "WhatsApp isn't linked yet",
                "WhatsApp ist noch nicht verknüpft", "Falta amarrar el barco a WhatsApp");
        d("Se hace una sola vez, con un código.", "You only do this once, with a code.",
                "You only do this once, with a code.", "Das machst du nur einmal, mit einem Code.",
                "Se hace una sola vez, con un código secreto. ¡Arrr!");
        d("WhatsApp cerró la sesión", "WhatsApp logged out", "WhatsApp logged out",
                "WhatsApp hat dich abgemeldet", "¡WhatsApp cortó las amarras!");
        d("Hay que vincular de nuevo.", "You need to link it again.", "You need to link it again.",
                "Du musst es neu verknüpfen.", "Hay que amarrarlo de nuevo, camarada.");
        d("Pidiendo el código…", "Requesting the code…", "Requesting the code…", "Code wird angefordert…",
                "Pidiendo el código secreto…");
        d("Tarda unos segundos.", "It takes a few seconds.", "It takes a few seconds.", "Das dauert ein paar Sekunden.",
                "Tarda unos segundos, no desesperes, marinero.");
        d("Escribí el código en WhatsApp", "Enter the code in WhatsApp", "Enter the code in WhatsApp",
                "Gib den Code in WhatsApp ein", "Escribí el código secreto en WhatsApp");
        d("Esta pantalla avisa sola cuando quede vinculado.", "This screen will let you know when it's linked.",
                "This screen will let you know once it's linked.", "Dieser Bildschirm sagt dir Bescheid, sobald es verknüpft ist.",
                "El vigía de esta pantalla grita «¡Tierra!» cuando quede amarrado.");
        d("Vence en {0}", "Expires in {0}", "Expires in {0}", "Läuft ab in {0}", "Se hunde en {0}");
        d("Conectando…", "Connecting…", "Connecting…", "Verbinde…", "Abordando…");
        d("Entrando a WhatsApp.", "Signing in to WhatsApp.", "Signing in to WhatsApp.", "Melde mich bei WhatsApp an.",
                "¡Al abordaje de WhatsApp!");
        d("Conectado", "Connected", "Connected", "Verbunden", "¡A toda vela!");
        d("El bot está andando.", "The bot is running.", "The bot is running.", "Der Bot läuft.",
                "El barco navega a toda vela.");
        d("El bot está andando en el +{0}.", "The bot is running on +{0}.", "The bot is running on +{0}.",
                "Der Bot läuft auf +{0}.", "El barco navega a toda vela con el +{0}.");
        d("Reconectando…", "Reconnecting…", "Reconnecting…", "Verbinde neu…", "Volviendo a abordar…");
        d("Se cortó la conexión con WhatsApp. Vuelve solo cuando haya internet.",
                "The connection to WhatsApp dropped. It will come back by itself when there's internet.",
                "The connection to WhatsApp dropped. It will come back on its own once there's internet.",
                "Die Verbindung zu WhatsApp ist abgebrochen. Sie kommt von selbst zurück, sobald es Internet gibt.",
                "¡Se cortaron las amarras con WhatsApp! Vuelve solo cuando sople el viento (internet).");
        d("Hay un problema", "There's a problem", "There's a problem", "Es gibt ein Problem", "¡Por mil demonios, hay un problema!");
        d("El bot no pudo arrancar.", "The bot couldn't start.", "The bot couldn't start.",
                "Der Bot konnte nicht starten.", "El barco no pudo zarpar.");
        d("No se pudo instalar. Revisá que haya internet y tocá «Instalar de nuevo» acá abajo.",
                "It couldn't update by itself. Tap \"Install again\" below and follow the steps.",
                "It couldn't update on its own. Tap \"Install again\" below and follow the steps.",
                "Das automatische Update hat nicht geklappt. Tippe unten auf „Neu installieren“ und folge den Schritten.",
                "No se pudo reparar solo. Tocá «Botar de nuevo» acá abajo y seguí el mapa.");
        d("Listo: el bot quedó actualizado.", "Done: the bot is up to date.", "Done: the bot is up to date.",
                "Fertig: der Bot ist aktuell.", "¡Arrr! El barco quedó como nuevo.");
        d("No se pudo actualizar", "Couldn't update", "Couldn't update", "Update fehlgeschlagen", "No se pudo reparar el barco");
        d("El bot viejo sigue andando. Revisá que haya internet y tocá «Reintentar».\n\nLo último que pasó:\n{0}",
                "The old bot is still running. Check your internet and tap \"Retry\".\n\nWhat happened last:\n{0}",
                "The old bot is still running. Check your internet connection and tap \"Retry\".\n\nWhat happened last:\n{0}",
                "Der alte Bot läuft weiter. Prüf dein Internet und tippe auf „Nochmal“.\n\nZuletzt passiert:\n{0}",
                "El barco viejo sigue navegando. Fijate que sople el viento (internet) y tocá «Otra vez».\n\nLo último en la bitácora:\n{0}");
        d("Reintentar", "Retry", "Retry", "Nochmal", "Otra vez");
        d("Bajando la versión nueva", "Downloading the new version", "Downloading the new version",
                "Lade die neue Version", "Subiendo el tesoro a bordo");
        d("Preparando", "Getting ready", "Getting ready", "Vorbereiten", "Preparando los cañones");
        d("Revisando los programas", "Checking the programs", "Checking the programmes", "Prüfe die Programme",
                "Revisando la bodega");
        d("Instalando las librerías", "Installing the libraries", "Installing the libraries", "Installiere die Bibliotheken",
                "Cargando los barriles");
        d("Probando que ande", "Testing that it works", "Testing that it works", "Teste, ob es läuft",
                "Probando que flote");
        d("Encendiendo el bot nuevo", "Starting the new bot", "Starting the new bot", "Starte den neuen Bot",
                "Izando las velas nuevas");

        // ---------- panel de control ----------
        d("Panel de control", "Control panel", "Control panel", "Kontrollzentrum", "El timón");
        d("Cambiá los comandos, creá los tuyos, armá efectos para fotos, elegí quién puede usar el bot y en qué grupos.",
                "Change the commands, create your own, make photo effects, and choose who can use the bot and in which groups.",
                "Change the commands, create your own, make photo effects, and choose who can use the bot and in which groups.",
                "Ändere die Befehle, erstelle eigene, bau Foto-Effekte und leg fest, wer den Bot benutzen darf und in welchen Gruppen.",
                "Cambiá las órdenes, inventá las tuyas, armá hechizos para fotos y elegí qué tripulantes pueden usar el barco y en qué islas (grupos).");
        d("Funciona aunque el bot esté apagado: lo que cambies se usa cuando lo enciendas.",
                "It works even when the bot is off: your changes apply when you turn it on.",
                "It works even when the bot is off: your changes apply when you switch it on.",
                "Funktioniert auch, wenn der Bot aus ist: Deine Änderungen gelten, sobald du ihn einschaltest.",
                "Anda aunque el barco esté anclado: lo que cambies se usa cuando zarpe.");
        d("Abrir el panel", "Open the panel", "Open the panel", "Kontrollzentrum öffnen", "Tomar el timón");
        d("Primero se actualiza el bot. Después vas a poder abrir el panel aunque esté apagado.",
                "The bot will update first. After that you can open the panel even when it's off.",
                "The bot will update first. After that you can open the panel even when it's off.",
                "Zuerst wird der Bot aktualisiert. Danach kannst du das Kontrollzentrum auch öffnen, wenn er aus ist.",
                "Primero se repara el barco. Después vas a poder tomar el timón aunque esté anclado.");
        d("Abriendo el panel…", "Opening the panel…", "Opening the panel…", "Kontrollzentrum wird geöffnet…",
                "Agarrando el timón…");
        d("Se prepara sin encender el bot. Tarda unos segundos.",
                "Getting it ready without turning on the bot. It takes a few seconds.",
                "Getting it ready without switching on the bot. It takes a few seconds.",
                "Wird vorbereitet, ohne den Bot einzuschalten. Das dauert ein paar Sekunden.",
                "Se prepara sin levar anclas. Tarda unos segundos.");
        d("No se pudo abrir el panel", "Couldn't open the panel", "Couldn't open the panel",
                "Kontrollzentrum konnte nicht geöffnet werden", "¡El timón está trabado!");
        d("El bot no contestó. Esperá unos segundos y probá de nuevo.",
                "Termux didn't respond. Open Termux once, come back and try again.",
                "Termux didn't respond. Open Termux once, come back and try again.",
                "Termux hat nicht geantwortet. Öffne Termux einmal, komm zurück und versuch es nochmal.",
                "Termux no contestó. Abrí Termux una vez, volvé a cubierta y probá de nuevo.");

        // ---------- instalar ----------
        d("Cómo se instala", "How to install", "How to install", "So wird es installiert", "Cómo se bota el barco");
        d("Instalar de nuevo", "Install again", "Install again", "Neu installieren", "Botar de nuevo");
        d("Se hace una sola vez. Necesita internet.\n\n"
                        + "1. Tocá «Instalar». Se abre Termux (una pantalla negra).\n"
                        + "2. Esperá a que aparezca el signo $ (la primera vez tarda un poquito).\n"
                        + "3. Dejá el dedo apretado sobre la pantalla negra y tocá «Paste» (Pegar).\n"
                        + "4. Tocá Enter ↵ en el teclado.\n"
                        + "5. Esperá unos minutos sin cerrar Termux. Cuando diga «Podés volver a la app», volvé acá.",
                "You only do this once. It needs internet.\n\n"
                        + "1. Tap \"Install\". Termux opens (a black screen).\n"
                        + "2. Wait for the $ sign to appear (the first time takes a little while).\n"
                        + "3. Press and hold on the black screen and tap \"Paste\".\n"
                        + "4. Tap Enter ↵ on the keyboard.\n"
                        + "5. Wait a few minutes without closing Termux. When it says «Podés volver a la app», come back here.",
                "You only do this once. It needs an internet connection.\n\n"
                        + "1. Tap \"Install\". Termux opens (a black screen).\n"
                        + "2. Wait for the $ sign to appear (the first time takes a little while).\n"
                        + "3. Press and hold on the black screen and tap \"Paste\".\n"
                        + "4. Tap Enter ↵ on the keyboard.\n"
                        + "5. Wait a few minutes without closing Termux. When it says «Podés volver a la app», come back here.",
                "Das machst du nur einmal. Du brauchst Internet.\n\n"
                        + "1. Tippe auf „Installieren“. Termux geht auf (ein schwarzer Bildschirm).\n"
                        + "2. Warte, bis das $-Zeichen erscheint (beim ersten Mal dauert es etwas).\n"
                        + "3. Halte den Finger auf den schwarzen Bildschirm gedrückt und tippe auf „Paste“ (Einfügen).\n"
                        + "4. Tippe auf der Tastatur auf Enter ↵.\n"
                        + "5. Warte ein paar Minuten, ohne Termux zu schließen. Wenn dort «Podés volver a la app» steht, komm hierher zurück.",
                "Se hace una sola vez. Necesita viento (internet).\n\n"
                        + "1. Tocá «Botar el barco». Se abre Termux (una pantalla negra como la noche en alta mar).\n"
                        + "2. Esperá a que aparezca el signo $ (la primera vez tarda un poquito, paciencia de pirata).\n"
                        + "3. Dejá el dedo apretado sobre la pantalla negra y tocá «Paste» (Pegar).\n"
                        + "4. Tocá Enter ↵ en el teclado.\n"
                        + "5. Esperá unos minutos sin cerrar Termux. Cuando diga «Podés volver a la app», volvé a cubierta.");
        d("¿Te salió un aviso de Termux que dice «allow-external-apps»?\nBajá las notificaciones, en Termux tocá «Exit», y después tocá «Encender» acá.",
                "Did Termux show a message saying \"allow-external-apps\"?\nPull down the notifications, tap \"Exit\" on Termux, then tap \"Turn on\" here.",
                "Did Termux show a message saying \"allow-external-apps\"?\nPull down the notifications, tap \"Exit\" on Termux, then tap \"Switch on\" here.",
                "Hat Termux eine Meldung mit „allow-external-apps“ gezeigt?\nZieh die Benachrichtigungen runter, tippe bei Termux auf „Exit“ und dann hier auf „Einschalten“.",
                "¿Te salió una botella de Termux con un mensaje que dice «allow-external-apps»?\nBajá las notificaciones, en Termux tocá «Exit», y después tocá «¡Izar velas!» acá.");
        d("Instalar", "Install", "Install", "Installieren", "Botar el barco");
        d("Abrir Termux", "Open Termux", "Open Termux", "Termux öffnen", "Abrir Termux");
        d("Listo. Ahora en Termux: dedo apretado → «Paste» → Enter.",
                "Done. Now in Termux: press and hold → \"Paste\" → Enter.",
                "Done. Now in Termux: press and hold → \"Paste\" → Enter.",
                "Fertig. Jetzt in Termux: Finger gedrückt halten → „Paste“ → Enter.",
                "¡Hecho! Ahora en Termux: dedo apretado → «Paste» → Enter.");
        d("No se pudo preparar", "Couldn't get it ready", "Couldn't get it ready", "Konnte nicht vorbereitet werden",
                "No se pudo preparar el barco");
        d("Falta el instalador dentro de la app. Hay que compilarla de nuevo.",
                "The installer is missing from the app. It has to be built again.",
                "The installer is missing from the app. It has to be built again.",
                "Der Installer fehlt in der App. Sie muss neu gebaut werden.",
                "Falta el mapa dentro de la app. Hay que volver a construirla.");

        // ---------- vincular ----------
        d("Conectá tu WhatsApp", "Connect your WhatsApp", "Connect your WhatsApp", "Verbinde dein WhatsApp",
                "Amarrá tu WhatsApp al barco");
        d("Escribí tu número de WhatsApp. Puede ser con espacios, guiones o con +.\nEjemplo: 388 412-3456",
                "Type your WhatsApp number. Spaces, dashes or + are fine.\nExample: 388 412-3456",
                "Type your WhatsApp number. Spaces, hyphens or + are fine.\nExample: 388 412-3456",
                "Gib deine WhatsApp-Nummer ein. Leerzeichen, Bindestriche oder + sind okay.\nBeispiel: 388 412-3456",
                "Escribí tu número de WhatsApp. Puede ser con espacios, guiones o con +.\nEjemplo de un viejo lobo de mar: 388 412-3456");
        d("Tu número", "Your number", "Your number", "Deine Nummer", "Tu número, marinero");
        d("Pedir código", "Get code", "Get code", "Code anfordern", "Pedir código secreto");
        d("Tu código", "Your code", "Your code", "Dein Code", "Tu código secreto");
        d("En WhatsApp:\n"
                        + "1. Tocá los tres puntitos (⋮) → «Dispositivos vinculados».\n"
                        + "2. «Vincular un dispositivo».\n"
                        + "3. Abajo: «Vincular con el número de teléfono».\n"
                        + "4. Escribí el código de arriba.",
                "In WhatsApp:\n"
                        + "1. Tap the three dots (⋮) → \"Linked devices\".\n"
                        + "2. \"Link a device\".\n"
                        + "3. At the bottom: \"Link with phone number instead\".\n"
                        + "4. Type the code above.",
                "In WhatsApp:\n"
                        + "1. Tap the three dots (⋮) → \"Linked devices\".\n"
                        + "2. \"Link a device\".\n"
                        + "3. At the bottom: \"Link with phone number instead\".\n"
                        + "4. Type the code above.",
                "In WhatsApp:\n"
                        + "1. Tippe auf die drei Punkte (⋮) → „Verknüpfte Geräte“.\n"
                        + "2. „Gerät hinzufügen“.\n"
                        + "3. Unten: „Stattdessen mit Telefonnummer verknüpfen“.\n"
                        + "4. Gib den Code von oben ein.",
                "En WhatsApp, grumete:\n"
                        + "1. Tocá los tres puntitos (⋮) → «Dispositivos vinculados».\n"
                        + "2. «Vincular un dispositivo».\n"
                        + "3. Abajo: «Vincular con el número de teléfono».\n"
                        + "4. Escribí el código secreto de arriba. ¡Arrr!");
        d("Abrir WhatsApp", "Open WhatsApp", "Open WhatsApp", "WhatsApp öffnen", "Abrir WhatsApp");
        d("Copiar código", "Copy code", "Copy code", "Code kopieren", "Copiar código secreto");
        d("Código copiado", "Code copied", "Code copied", "Code kopiert", "¡Código guardado en el cofre!");
        d("Cancelar", "Cancel", "Cancel", "Abbrechen", "Mejor no");
        d("Falta el número completo. Ejemplo: 388 412-3456", "The full number is missing. Example: 388 412-3456",
                "The full number is missing. Example: 388 412-3456", "Die vollständige Nummer fehlt. Beispiel: 388 412-3456",
                "¡Falta el número completo, marinero! Ejemplo: 388 412-3456");
        d("¿Es tu número?", "Is this your number?", "Is this your number?", "Ist das deine Nummer?", "¿Es tu número, camarada?");
        d("Sí, pedir código", "Yes, get code", "Yes, get code", "Ja, Code anfordern", "¡Sí, arrr!");
        d("No, corregir", "No, fix it", "No, correct it", "Nein, korrigieren", "No, corregir el rumbo");
        d("El bot no responde. Fijate que siga encendido.", "The bot isn't responding. Check that it's still on.",
                "The bot isn't responding. Check that it's still on.", "Der Bot antwortet nicht. Schau, ob er noch an ist.",
                "El barco no responde. Fijate que siga navegando.");
        d("No se pudo pedir el código", "Couldn't get the code", "Couldn't get the code", "Code konnte nicht angefordert werden",
                "No se pudo conseguir el código secreto");

        // ---------- conectado ----------
        d("Cómo se usa", "How to use it", "How to use it", "So benutzt du ihn", "Cómo se navega");
        d("Escribí /ayuda en cualquier chat de WhatsApp para ver los comandos.\n\nPara que no se apague solo, completá «Que no se apague», acá abajo.",
                "Type /ayuda in any WhatsApp chat to see the commands.\n\nSo it doesn't turn off by itself, complete \"Keep it running\" below.",
                "Type /ayuda in any WhatsApp chat to see the commands.\n\nSo it doesn't switch off on its own, complete \"Keep it running\" below.",
                "Schreib /ayuda in einen beliebigen WhatsApp-Chat, um die Befehle zu sehen.\n\nDamit er nicht von selbst ausgeht, erledige unten „Damit er nicht ausgeht“.",
                "Escribí /ayuda en cualquier chat de WhatsApp para ver las órdenes del capitán.\n\nPara que el barco no se hunda solo, completá «Que no se hunda», acá abajo.");
        d("Cerrar sesión de WhatsApp", "Log out of WhatsApp", "Log out of WhatsApp", "Von WhatsApp abmelden",
                "Soltar las amarras de WhatsApp");
        d("¿Cerrar la sesión de WhatsApp?", "Log out of WhatsApp?", "Log out of WhatsApp?", "Von WhatsApp abmelden?",
                "¿Soltar las amarras de WhatsApp?");
        d("El bot deja de estar vinculado a tu WhatsApp. Para volver a usarlo hay que pedir un código nuevo.",
                "The bot will no longer be linked to your WhatsApp. To use it again you'll need a new code.",
                "The bot will no longer be linked to your WhatsApp. To use it again you'll need a new code.",
                "Der Bot ist dann nicht mehr mit deinem WhatsApp verknüpft. Um ihn wieder zu nutzen, brauchst du einen neuen Code.",
                "El barco queda a la deriva, sin amarras a tu WhatsApp. Para volver a usarlo hay que pedir otro código secreto.");
        d("Cerrar sesión", "Log out", "Log out", "Abmelden", "Soltar amarras");
        d("Cerrando sesión…", "Logging out…", "Logging out…", "Melde ab…", "Soltando amarras…");

        // ---------- que no se apague ----------
        d("Que no se apague", "Keep it running", "Keep it running", "Damit er nicht ausgeht", "Que no se hunda");
        d("El celular apaga las apps para ahorrar batería. Hacé estos pasos una sola vez para que no apague a Termux, que es donde vive el bot.",
                "Your phone closes apps to save battery. Do these steps once so it doesn't close Termux, which is where the bot lives.",
                "Your mobile closes apps to save battery. Do these steps once so it doesn't close Termux, which is where the bot lives.",
                "Dein Handy beendet Apps, um Akku zu sparen. Mach diese Schritte einmal, damit es Termux nicht beendet – dort wohnt der Bot.",
                "El celular hunde las apps para ahorrar pólvora (batería). Hacé estos pasos una sola vez para que no hunda a Termux, que es el puerto donde vive el barco.");
        d("1. Batería sin límites", "1. Unrestricted battery", "1. Unrestricted battery", "1. Akku ohne Einschränkungen",
                "1. Pólvora sin límites");
        d("Si aparece un cartel, tocá «Permitir». Si se abre una pantalla, elegí «Sin restricciones».",
                "If a message pops up, tap \"Allow\". If a screen opens, choose \"Unrestricted\".",
                "If a message pops up, tap \"Allow\". If a screen opens, choose \"Unrestricted\".",
                "Wenn eine Meldung kommt, tippe auf „Zulassen“. Wenn sich ein Bildschirm öffnet, wähle „Nicht eingeschränkt“.",
                "Si aparece un cartel, tocá «Permitir». Si se abre una pantalla, elegí «Sin restricciones». ¡Arrr!");
        d("Arreglar", "Fix", "Fix", "Beheben", "Remendar");
        d("Elegí «Sin restricciones» o «Permitir».", "Choose \"Unrestricted\" or \"Allow\".",
                "Choose \"Unrestricted\" or \"Allow\".", "Wähle „Nicht eingeschränkt“ oder „Zulassen“.",
                "Elegí «Sin restricciones» o «Permitir», marinero.");
        d("2. Inicio automático", "2. Autostart", "2. Autostart", "2. Autostart", "2. Zarpar solo");
        d("Abrir", "Open", "Open", "Öffnen", "Abrir");
        d("Samsung: que nunca se duerma", "Samsung: never put it to sleep", "Samsung: never put it to sleep",
                "Samsung: nie in den Ruhezustand", "Samsung: que el vigía nunca se duerma");
        d("Tocá «+» o «Agregar», elegí la boticaria y confirmá.", "Tap \"+\" or \"Add\", choose Termux and confirm.",
                "Tap \"+\" or \"Add\", choose Termux and confirm.", "Tippe auf „+“ oder „Hinzufügen“, wähle Termux und bestätige.",
                "Tocá «+» o «Agregar», elegí la boticaria y confirmá. ¡Arrr!");
        d("Agregá la boticaria a la lista.", "Add Termux to the list.", "Add Termux to the list.", "Füge Termux zur Liste hinzu.",
                "Sumá a Termux a la tripulación.");
        d("Candado en recientes", "Lock in recent apps", "Lock in recent apps", "In den letzten Apps sperren",
                "Candado en el cofre de recientes");
        d("Abrí las apps recientes (el botón ▢ o deslizando desde abajo), mantené apretado Termux y tocá el candado. Si tu celular no tiene candado, no pasa nada.",
                "Open recent apps (the ▢ button or swipe up from the bottom), press and hold Termux and tap the lock. If your phone has no lock, that's fine.",
                "Open recent apps (the ▢ button or swipe up from the bottom), press and hold Termux and tap the lock. If your mobile has no lock, that's fine.",
                "Öffne die letzten Apps (die ▢-Taste oder von unten wischen), halte Termux gedrückt und tippe auf das Schloss. Wenn dein Handy kein Schloss hat, ist das kein Problem.",
                "Abrí las apps recientes (el botón ▢ o deslizando desde abajo), mantené apretado Termux y tocá el candado del cofre. Si tu celular no tiene candado, no pasa nada.");
        d("Si igual se apaga", "If it still turns off", "If it still switches off", "Falls er trotzdem ausgeht",
                "Si igual se hunde");
        d("Si el celular cierra el bot igual, la boticaria lo vuelve a encender sola: lo revisa cada 15 minutos y también al prender el teléfono. Si lo apagás vos, queda apagado.",
                "If the phone closes the bot anyway, la boticaria turns it back on by itself: it checks every 15 minutes and when the phone starts. If you turn it off, it stays off.",
                "If the mobile closes the bot anyway, la boticaria switches it back on by itself: it checks every 15 minutes and when the phone starts. If you switch it off, it stays off.",
                "Wenn das Handy den Bot trotzdem beendet, schaltet la boticaria ihn von selbst wieder ein: Sie prüft alle 15 Minuten und beim Einschalten des Handys. Wenn du ihn ausschaltest, bleibt er aus.",
                "Si el celular hunde el barco igual, la boticaria lo saca a flote sola: lo revisa cada 15 minutos y también al prender el teléfono. Si lo anclás vos, queda anclado.");
        d("Un solo bot por WhatsApp", "Only one bot per WhatsApp", "Only one bot per WhatsApp", "Nur ein Bot pro WhatsApp",
                "Un solo barco por WhatsApp");
        d("Si tu WhatsApp ya tiene otro bot prendido (por ejemplo en una computadora), apagalo. Si no, cada comando se contesta dos veces.",
                "If your WhatsApp already has another bot running (for example on a computer), turn it off. Otherwise every command gets answered twice.",
                "If your WhatsApp already has another bot running (for example on a computer), switch it off. Otherwise every command gets answered twice.",
                "Wenn auf deinem WhatsApp schon ein anderer Bot läuft (zum Beispiel auf einem Computer), schalte ihn aus. Sonst wird jeder Befehl doppelt beantwortet.",
                "Si tu WhatsApp ya tiene otro barco navegando (por ejemplo en una computadora), hundilo. Si no, cada orden se contesta dos veces.");
        d("✓ Listo", "✓ Done", "✓ Done", "✓ Erledigt", "✓ ¡Arrr, listo!");
        d("✗ Falta", "✗ To do", "✗ To do", "✗ Fehlt", "✗ Falta");
        d("No encontré esa pantalla", "Couldn't find that screen", "Couldn't find that screen",
                "Diesen Bildschirm habe ich nicht gefunden", "No encontré esa isla en el mapa");
        d("Hacelo a mano: Ajustes → Aplicaciones → la boticaria → Batería → «Sin restricciones».",
                "Do it manually: Settings → Apps → Termux → Battery → \"Unrestricted\".",
                "Do it manually: Settings → Apps → Termux → Battery → \"Unrestricted\".",
                "Mach es von Hand: Einstellungen → Apps → Termux → Akku → „Nicht eingeschränkt“.",
                "Hacelo a mano, como los piratas de antes: Ajustes → Aplicaciones → Termux → Batería → «Sin restricciones».");

        // ---------- apagar, permisos y otros avisos ----------
        d("¿Apagar el bot?", "Turn off the bot?", "Switch off the bot?", "Bot ausschalten?", "¿Anclar el barco?");
        d("Deja de contestar los comandos hasta que lo enciendas de nuevo. No se pierde la vinculación.",
                "It stops answering commands until you turn it on again. The link isn't lost.",
                "It stops answering commands until you switch it on again. The link isn't lost.",
                "Er beantwortet keine Befehle mehr, bis du ihn wieder einschaltest. Die Verknüpfung bleibt.",
                "Deja de obedecer órdenes hasta que vuelva a zarpar. Las amarras no se pierden.");
        d("Apagando…", "Turning off…", "Switching off…", "Schalte aus…", "Echando el ancla…");
        d("Encendiendo…", "Turning on…", "Switching on…", "Schalte ein…", "Izando velas…");
        d("No se puede todavía", "Not possible yet", "Not possible yet", "Geht noch nicht", "¡Todavía no, grumete!");
        d("Sin ese permiso no puedo encenderlo desde acá", "Without that permission I can't turn it on from here",
                "Without that permission I can't switch it on from here", "Ohne diese Berechtigung kann ich ihn hier nicht einschalten",
                "Sin ese permiso del capitán no puedo zarpar desde acá");
        d("Probá de nuevo con «Instalar de nuevo».",
                "You can install and start it manually with \"Install\", by pasting it into Termux.",
                "You can install and start it manually with \"Install\", by pasting it into Termux.",
                "Du kannst ihn mit „Installieren“ von Hand installieren und starten, indem du es in Termux einfügst.",
                "Podés botarlo y hacerlo zarpar a mano con «Botar el barco», pegándolo en Termux.");
        d("No la encontré", "Couldn't find it", "Couldn't find it", "Nicht gefunden", "No la encontré en ningún mar");
        d("Esa app no está instalada en este teléfono.", "That app isn't installed on this phone.",
                "That app isn't installed on this mobile.", "Diese App ist auf diesem Handy nicht installiert.",
                "Esa app no está a bordo de este teléfono.");
        d("No se pudo copiar", "Couldn't copy", "Couldn't copy", "Kopieren fehlgeschlagen", "No se pudo guardar en el cofre");
        d("El teléfono no dejó copiar el texto.", "The phone didn't allow copying the text.",
                "The mobile didn't allow copying the text.", "Das Handy hat das Kopieren nicht erlaubt.",
                "El teléfono no dejó guardar el texto en el cofre.");
        d("Entendido", "Got it", "Got it", "Verstanden", "¡Entendido, capitán!");
        d("Sorpresa", "Surprise", "Surprise", "Überraschung", "¡Tesoro sorpresa!");
        d("Cerrar", "Close", "Close", "Schließen", "Cerrar el cofre");
        d("la boticaria {0} · hecha por ulises213", "la boticaria {0} · made by ulises213",
                "la boticaria {0} · made by ulises213", "la boticaria {0} · gemacht von ulises213",
                "la boticaria {0} · forjada por el capitán ulises213");

        // ---------- otras pantallas ----------
        d("El bot corre dentro de Termux, en este teléfono.", "The bot runs inside Termux, on this phone.",
                "The bot runs inside Termux, on this mobile.", "Der Bot läuft in Termux, auf diesem Handy.",
                "El barco navega dentro de Termux, en este teléfono.");
        d("Falta la app Termux en este teléfono. Instalala (desde F-Droid o GitHub) y volvé.",
                "The Termux app is missing on this phone. Install it (from F-Droid or GitHub) and come back.",
                "The Termux app is missing on this mobile. Install it (from F-Droid or GitHub) and come back.",
                "Die App Termux fehlt auf diesem Handy. Installiere sie (über F-Droid oder GitHub) und komm zurück.",
                "Falta la app Termux en este teléfono, marinero. Conseguila (en F-Droid o GitHub) y volvé a cubierta.");
        d("La actualización se cortó.", "The update was interrupted.", "The update was interrupted.",
                "Das Update wurde unterbrochen.", "La reparación se cortó a mitad de camino.");
        d("Elegí una imagen o un video", "Choose an image or a video", "Choose an image or a video",
                "Wähle ein Bild oder ein Video", "Elegí una imagen o un video del cofre");
        d("Elegí una imagen", "Choose an image", "Choose an image", "Wähle ein Bild", "Elegí una imagen del cofre");
        d("No encontré una app para elegir imágenes.", "Couldn't find an app to choose images.",
                "Couldn't find an app to choose images.", "Keine App zum Auswählen von Bildern gefunden.",
                "No encontré ningún grumete que elija imágenes.");
        // exportar e importar archivos .boticaria (panel → Ajustes)
        d("No encontré una app para guardar archivos.", "Couldn't find an app to save files.",
                "Couldn't find an app to save files.", "Keine App zum Speichern von Dateien gefunden.",
                "No encontré ningún cofre donde guardar archivos.");
        d("No encontré una app para elegir archivos.", "Couldn't find an app to choose files.",
                "Couldn't find an app to choose files.", "Keine App zum Auswählen von Dateien gefunden.",
                "No encontré ningún grumete que elija archivos.");
        d("No se pudo guardar el archivo.", "Couldn't save the file.", "Couldn't save the file.",
                "Die Datei konnte nicht gespeichert werden.", "El archivo no entró en el cofre.");
        d("No se pudo leer el archivo.", "Couldn't read the file.", "Couldn't read the file.",
                "Die Datei konnte nicht gelesen werden.", "Ese pergamino no se puede leer.");
        d("El archivo es demasiado pesado (máximo 32 MB).", "The file is too big (32 MB max).",
                "The file is too big (32 MB max).", "Die Datei ist zu groß (maximal 32 MB).",
                "Ese cofre pesa demasiado (máximo 32 MB).");
        d("Se abre «Aplicaciones protegidas» (o la limpieza al bloquear): la boticaria tiene que quedar protegida / en «no cerrar».",
                "This opens \"Protected apps\" (or cleanup on lock): Termux and la boticaria must be protected / set to \"don't close\".",
                "This opens \"Protected apps\" (or clean-up on lock): Termux and la boticaria must be protected / set to \"don't close\".",
                "Das öffnet „Geschützte Apps“ (oder die Bereinigung beim Sperren): Termux und la boticaria müssen geschützt sein / auf „nicht schließen“ stehen.",
                "Se abre «Aplicaciones protegidas» (o la limpieza al bloquear): la boticaria tiene que quedar protegida / en «no cerrar». ¡Que nadie las tire por la borda!");
        d("Se abre «Inicio de aplicaciones»: en la boticaria apagá «Administrar automáticamente» y dejá prendidos los 3 interruptores.",
                "This opens \"App launch\": for Termux and la boticaria, turn off \"Manage automatically\" and leave the 3 switches on.",
                "This opens \"App launch\": for Termux and la boticaria, switch off \"Manage automatically\" and leave the 3 switches on.",
                "Das öffnet „App-Start“: Bei Termux und la boticaria „Automatisch verwalten“ ausschalten und die 3 Schalter anlassen.",
                "Se abre «Inicio de aplicaciones»: en Termux y en la boticaria apagá «Administrar automáticamente» y dejá prendidos los 3 interruptores, marinero.");
        d("Se abre una lista: buscá la boticaria y activala.",
                "A list opens: find Termux and la boticaria and turn them on.",
                "A list opens: find Termux and la boticaria and switch them on.",
                "Eine Liste geht auf: Such Termux und la boticaria und aktiviere sie.",
                "Se abre una lista: buscá Termux y la boticaria y sumalas a la tripulación.");
        d("Dejá la boticaria protegida / en «no cerrar».",
                "Keep Termux and la boticaria protected / set to \"don't close\".",
                "Keep Termux and la boticaria protected / set to \"don't close\".",
                "Lass Termux und la boticaria geschützt / auf „nicht schließen“.",
                "Dejá la boticaria protegida / en «no cerrar». ¡Arrr!");
        d("En la boticaria: apagá «Administrar automáticamente» y prendé los 3 interruptores.",
                "For Termux and la boticaria: turn off \"Manage automatically\" and turn on the 3 switches.",
                "For Termux and la boticaria: switch off \"Manage automatically\" and switch on the 3 switches.",
                "Bei Termux und la boticaria: „Automatisch verwalten“ ausschalten und die 3 Schalter einschalten.",
                "En la boticaria: apagá «Administrar automáticamente» y prendé los 3 interruptores.");
        d("Buscá la boticaria y activala.", "Find Termux and la boticaria and turn them on.",
                "Find Termux and la boticaria and switch them on.", "Such Termux und la boticaria und aktiviere sie.",
                "Buscá Termux y la boticaria y sumalas a la tripulación.");

        // ---------- idioma y colores ----------
        d("Idioma", "Language", "Language", "Sprache", "Lengua de a bordo");
        d("Colores", "Colors", "Colours", "Farben", "Colores de la bandera");
        d("Temas de colores", "Color themes", "Colour themes", "Farbthemen", "Colores de la bandera");
        d("Fondo", "Background", "Background", "Hintergrund", "Mar");
        d("Detalles", "Details", "Details", "Details", "Velas");
        d("Letras", "Text", "Text", "Schrift", "Tinta");
        d("Brillo", "Brightness", "Brightness", "Helligkeit", "Brillo");
        d("Tono", "Hue", "Hue", "Farbton", "Tono");
        d("Saturación", "Saturation", "Saturation", "Sättigung", "Saturación");
        d("Así se ve", "Preview", "Preview", "So sieht es aus", "Así se ve el barco");
        d("Botón", "Button", "Button", "Knopf", "Cañón");
        d("Combinaciones hechas", "Ready-made combinations", "Ready-made combinations", "Fertige Kombinationen",
                "Banderas de fábrica");
        d("Tus combinaciones", "Your combinations", "Your combinations", "Deine Kombinationen", "Tus banderas");
        d("Tocá un cuadrito vacío para guardar ahí los colores que estás viendo. Dejalo apretado para cambiarlo o borrarlo.",
                "Tap an empty square to save the colors you're seeing. Press and hold it to change or delete it.",
                "Tap an empty square to save the colours you're seeing. Press and hold it to change or delete it.",
                "Tippe auf ein leeres Kästchen, um die aktuellen Farben dort zu speichern. Halte es gedrückt, um es zu ändern oder zu löschen.",
                "Tocá un cofre vacío para guardar ahí los colores que estás viendo. Dejalo apretado para cambiarlo o tirarlo por la borda.");
        d("Aplicar", "Apply", "Apply", "Übernehmen", "¡Izar bandera!");
        d("Las letras casi no se ven sobre el fondo.", "The text is hard to see on the background.",
                "The text is hard to see on the background.", "Die Schrift ist auf dem Hintergrund kaum zu sehen.",
                "¡Arrr! La tinta casi no se ve sobre el mar.");
        d("Guardado en el cuadrito {0}.", "Saved in square {0}.", "Saved in square {0}.", "In Kästchen {0} gespeichert.",
                "Guardado en el cofre {0}.");
        d("Cuadrito {0}", "Square {0}", "Square {0}", "Kästchen {0}", "Cofre {0}");
        d("Guardar acá lo que estoy viendo", "Save what I'm seeing here", "Save what I'm seeing here",
                "Das Aktuelle hier speichern", "Guardar acá lo que estoy viendo");
        d("Borrar", "Delete", "Delete", "Löschen", "Tirar por la borda");
        d("Original", "Original", "Original", "Original", "Original");
        d("Morado", "Purple", "Purple", "Lila", "Morado");
        d("Noche", "Night", "Night", "Nacht", "Noche sin luna");
        d("Océano", "Ocean", "Ocean", "Ozean", "Océano");
        d("Diseño", "Pattern", "Pattern", "Muster", "Dibujo");
        d("Diseño del fondo", "Background pattern", "Background pattern", "Hintergrundmuster", "Dibujo del mar");
        d("El color del diseño se elige en la pestaña «Diseño», arriba.",
                "Pick the pattern color in the \"Pattern\" tab above.",
                "Pick the pattern colour in the \"Pattern\" tab above.",
                "Die Farbe des Musters wählst du oben im Reiter „Muster“.",
                "El color del dibujo se elige en la pestaña «Dibujo», arriba.");
        d("Semilla", "Seed", "Seed", "Seed", "Número del mapa");
        d("Ninguno", "None", "None", "Keins", "Mar calmo");
        d("Corazones", "Hearts", "Hearts", "Herzen", "Corazones");
        d("Estrellas", "Stars", "Stars", "Sterne", "Estrellas del norte");
        d("Rayas", "Stripes", "Stripes", "Streifen", "Rayas de marinero");
        d("Gato", "Tabby cat", "Tabby cat", "Getigerte Katze", "Gato del barco");
        d("Calicó", "Calico cat", "Calico cat", "Glückskatze", "Gata calicó");
        d("Cuadrícula", "Grid", "Grid", "Raster", "Mapa del tesoro");
        d("Pantalla CRT", "CRT screen", "CRT screen", "Röhrenbildschirm", "Catalejo viejo");
        d("Píxeles", "Pixels", "Pixels", "Pixel", "Doblones");
        // temas de «Máx» (los nombres propios, como Dracula o Nord, quedan igual)
        d("Máx", "Max", "Max", "Max", "¡Todo el botín!");
        d("Menos", "Less", "Less", "Weniger", "Menos botín");
        d("{0} temas más", "{0} more themes", "{0} more themes", "{0} weitere Themen", "{0} banderas más");
        d("Oscuros", "Dark", "Dark", "Dunkel", "De noche cerrada");
        d("Claros", "Light", "Light", "Hell", "A pleno sol");
        d("Neón y retro", "Neon & retro", "Neon & retro", "Neon & Retro", "Fuegos fatuos y reliquias");
        d("Ámbar CRT", "CRT amber", "CRT amber", "Bernstein-CRT", "Ámbar del catalejo");
        d("Neón Miami", "Miami neon", "Miami neon", "Miami-Neon", "Neón del Caribe");
        d("Retro 70", "70s retro", "70s retro", "70er-Retro", "Retro 70");
        d("Acabado", "Finish", "Finish", "Oberfläche", "Acabado del casco");
        d("Normal", "Normal", "Normal", "Normal", "Común");
        d("Neón", "Neon", "Neon", "Neon", "Fuego fatuo");
        d("Metálico", "Metallic", "Metallic", "Metallisch", "Oro pirata");
        d("Madera", "Wood", "Wood", "Holz", "Madera de barco");
        d("Mate", "Matte", "Matt", "Matt", "Mate");
        d("Pelaje", "Fur", "Fur", "Fell", "Pelaje de loro");
        d("Imagen de arriba", "Top image", "Top image", "Bild oben", "Bandera del mástil");
        d("Cambiar imagen", "Change image", "Change image", "Bild ändern", "Cambiar bandera");
        d("Volver a la original", "Back to original", "Back to original", "Zurück zum Original", "Volver a la de siempre");
        d("No se pudo usar esa imagen.", "Couldn't use that image.", "Couldn't use that image.",
                "Dieses Bild konnte nicht verwendet werden.", "¡Arrr! Esa imagen no sirve de bandera.");
        d("Mové y agrandá la foto con los dedos", "Move and zoom the photo with your fingers",
                "Move and zoom the photo with your fingers", "Verschieb und vergrößere das Foto mit den Fingern",
                "Mové y agrandá la bandera con los dedos, marinero");
        d("Listo", "Done", "Done", "Fertig", "¡Arrr, listo!");
        d("Grosor del borde: {0}", "Border thickness: {0}", "Border thickness: {0}", "Rahmenstärke: {0}",
                "Grosor del marco: {0}");
        d("Imagen cambiada.", "Image changed.", "Image changed.", "Bild geändert.", "¡Bandera nueva izada!");
        d("Elegí el color de cada parte: tocá Fondo, Detalles o Letras y movelo con la rueda o las barritas.",
                "Choose the color for each part: tap Background, Details or Text and adjust it with the wheel or the sliders.",
                "Choose the colour for each part: tap Background, Details or Text and adjust it with the wheel or the sliders.",
                "Wähle die Farbe für jeden Teil: Tippe auf Hintergrund, Details oder Schrift und stell sie mit dem Rad oder den Reglern ein.",
                "Elegí el color de cada parte: tocá Mar, Velas o Tinta y movelo con el timón (la rueda) o las barritas.");
    }
}
