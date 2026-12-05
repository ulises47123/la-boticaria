// Idiomas y colores del panel de la boticaria.
//
// Idioma: la app dice cuál con window.Botica.idioma() ("es", "en_US", "en_GB", "de" o "pirata").
//   t('texto en español', ...valores) devuelve el texto en el idioma elegido; {0}, {1}… se cambian
//   por los valores. La clave es el mismo texto en español: si falta la traducción, queda en español.
//   td(x): lo mismo pero para textos que vienen del bot o de fábrica (catálogo, categorías): solo
//   traduce si es exactamente uno conocido; lo que escribió la persona queda como está.
//   tx(x): como td, y además entiende los mensajes del bot que tienen partes variables (PATRONES).
//   {autor} y {objetivo} NO son marcadores del panel: los cambia el bot, quedan igual en todos los idiomas.
//
// Colores: window.Botica.tema() devuelve '{"fondo":"#…","detalle":"#…","letras":"#…","acabados":{…}}'
//   o "" (sin tema: queda todo como siempre, con el modo oscuro automático). Las variables CSS se
//   calculan con las mismas fórmulas que la app en Java, para que combinen.
'use strict'

;(function () {
  // ---------- diccionario: español -> [inglés EE. UU., alemán, pirata] ----------
  const D = {
    // general
    "Panel de la boticaria": ["Boticaria control panel", "Boticaria-Steuerung", "Timón de la boticaria"],
    "Panel de control": ["Control panel", "Steuerung", "Timón del barco"],
    "Abriendo el panel…": ["Opening the panel…", "Steuerung wird geöffnet…", "Izando las velas del panel…"],
    "Volver": ["Back", "Zurück", "Virar atrás"],
    "Cerrar el panel": ["Close the panel", "Steuerung schließen", "Abandonar el timón"],
    "Cancelar": ["Cancel", "Abbrechen", "Mejor no, grumete"],
    "Sí": ["Yes", "Ja", "¡Arrr, sí!"],
    "Entendido": ["Got it", "Verstanden", "¡Entendido, capitán!"],
    "Listo": ["Done", "Fertig", "¡Hecho!"],
    "Activar": ["Turn on", "Einschalten", "Izar"],
    "Quitar": ["Remove", "Entfernen", "Tirar por la borda"],
    "Agregar": ["Add", "Hinzufügen", "Subir a bordo"],
    "Guardar": ["Save", "Speichern", "Guardar en el cofre"],
    "Guardado": ["Saved", "Gespeichert", "¡Guardado en el cofre!"],
    "Borrar": ["Delete", "Löschen", "Hundir"],
    "Cerrar": ["Close", "Schließen", "Cerrar la escotilla"],
    "Cambiar": ["Change", "Ändern", "Cambiar el rumbo"],
    "Nombre": ["Name", "Name", "Nombre"],
    "Opcional": ["Optional", "Optional", "Si se te antoja"],
    "Buscando…": ["Searching…", "Suche…", "Mirando con el catalejo…"],
    "Cargando…": ["Loading…", "Wird geladen…", "Cargando la bodega…"],
    "Subiendo…": ["Uploading…", "Wird hochgeladen…", "Subiendo al barco…"],
    "Algo salió mal": ["Something went wrong", "Etwas ist schiefgelaufen", "¡Por mil demonios!"],
    "Algo salió mal. Probá de nuevo.": ["Something went wrong. Please try again.", "Etwas ist schiefgelaufen. Versuch es nochmal.", "¡Por mil demonios, algo falló! Probá de nuevo, marinero."],
    "No se pudo mostrar esta parte del panel. Volvé atrás y probá de nuevo.": ["This part of the panel couldn't be shown. Go back and try again.", "Dieser Teil der Steuerung konnte nicht angezeigt werden. Geh zurück und versuch es nochmal.", "Esta parte del mapa se la llevó el viento. Virá atrás y probá de nuevo."],
    "El bot está apagado o no contesta. Encendelo desde la pantalla principal.": ["The bot is off or not answering. Turn it on from the main screen.", "Der Bot ist aus oder antwortet nicht. Schalte ihn auf dem Startbildschirm ein.", "El barco está anclado o no contesta. Izá las velas desde la pantalla principal."],
    "El bot tardó demasiado en contestar. Probá de nuevo.": ["The bot took too long to answer. Please try again.", "Der Bot hat zu lange gebraucht. Versuch es nochmal.", "El barco tardó una eternidad en contestar. Probá de nuevo, grumete."],
    "No se pudo hablar con la app.": ["Couldn't talk to the app.", "Keine Verbindung zur App.", "No hubo forma de mandar señales a la app."],
    "Usá el botón atrás del teléfono para volver.": ["Use your phone's back button to go back.", "Nutze die Zurück-Taste deines Handys.", "Usá el botón atrás del teléfono para volver a puerto."],
    "Probar de nuevo": ["Try again", "Nochmal versuchen", "Intentarlo otra vez"],
    "Volver a la app": ["Back to the app", "Zurück zur App", "Volver a la app"],
    "No pude abrir el panel": ["Couldn't open the panel", "Die Steuerung ließ sich nicht öffnen", "No pude abrir el timón"],
    "El bot no contesta.": ["The bot isn't answering.", "Der Bot antwortet nicht.", "El barco no responde, ni un grito."],
    "Falta la app": ["The app is missing", "Die App fehlt", "Falta la app, camarada"],
    "Este panel se abre desde la app la boticaria.": ["This panel opens from the Boticaria app.", "Diese Steuerung wird aus der Boticaria-App geöffnet.", "Este timón se abre desde la app la boticaria."],
    "Cuenta sin número visible": ["Account without a visible number", "Konto ohne sichtbare Nummer", "Cuenta sin número a la vista"],
    "Alguien cambió algo": ["Someone changed something", "Jemand hat etwas geändert", "¡Alguien movió el timón!"],
    "Mientras mirabas, se cambió algo desde WhatsApp. Ya cargué lo nuevo: revisá y probá de nuevo.": ["While you were looking, something was changed from WhatsApp. The new version is loaded: check it and try again.", "Während du geschaut hast, wurde etwas über WhatsApp geändert. Das Neue ist geladen: prüf es und versuch es nochmal.", "Mientras mirabas el horizonte, alguien cambió algo desde WhatsApp. Ya subí lo nuevo a bordo: revisá y probá de nuevo."],
    "Hay que corregir algo": ["Something needs fixing", "Etwas muss korrigiert werden", "Hay que remendar algo"],
    "¿Salir sin guardar?": ["Leave without saving?", "Ohne Speichern verlassen?", "¿Abandonar el barco sin guardar?"],
    "Hiciste cambios que todavía no guardaste.": ["You made changes you haven't saved yet.", "Du hast Änderungen, die noch nicht gespeichert sind.", "Hay cambios que todavía no metiste en el cofre."],
    "Salir sin guardar": ["Leave without saving", "Ohne Speichern verlassen", "Saltar sin guardar"],
    "Imagen": ["Image", "Bild", "Imagen"],
    "Video": ["Video", "Video", "Video"],
    "VIDEO": ["VIDEO", "VIDEO", "VIDEO"],
    "Texto": ["Text", "Text", "Texto"],
    "Color": ["Color", "Farbe", "Color"],

    // imágenes y archivos
    "No se pudo leer el archivo.": ["Couldn't read the file.", "Die Datei konnte nicht gelesen werden.", "No se pudo leer ese pergamino."],
    "Ese video no se pudo abrir.": ["That video couldn't be opened.", "Das Video ließ sich nicht öffnen.", "Ese video no hubo forma de abrirlo."],
    "Esa imagen no se pudo abrir.": ["That image couldn't be opened.", "Das Bild ließ sich nicht öffnen.", "Esa imagen está más cerrada que un cofre oxidado."],
    "Ese video no sirve": ["That video won't work", "Das Video geht nicht", "Ese video no navega"],
    "Usá un video MP4 o WEBM.": ["Use an MP4 or WEBM video.", "Nimm ein MP4- oder WEBM-Video.", "Traé un video MP4 o WEBM, marinero."],
    "Ese video es muy pesado": ["That video is too big", "Das Video ist zu groß", "Ese video pesa más que un ancla"],
    "Elegí uno de menos de 5 MB. Para un efecto alcanza con unos segundos: se usan los primeros 6.": ["Pick one under 5 MB. A few seconds are enough for an effect: the first 6 are used.", "Nimm eins unter 5 MB. Für einen Effekt reichen ein paar Sekunden: es werden die ersten 6 benutzt.", "Elegí uno de menos de 5 MB. Para un efecto alcanzan unos segundos: se usan los primeros 6."],
    "Ese GIF es muy pesado": ["That GIF is too big", "Das GIF ist zu groß", "Ese GIF hunde el barco"],
    "Elegí uno de menos de 4 MB.": ["Pick one under 4 MB.", "Nimm eins unter 4 MB.", "Elegí uno de menos de 4 MB, grumete."],
    "No se pudo abrir esa imagen.": ["Couldn't open that image.", "Das Bild ließ sich nicht öffnen.", "No se pudo abrir esa imagen, ¡arrr!"],
    "No se pudo abrir esa foto.": ["Couldn't open that photo.", "Das Foto ließ sich nicht öffnen.", "No se pudo abrir ese retrato."],
    "Video guardado": ["Video saved", "Video gespeichert", "¡Video guardado en el cofre!"],
    "Imagen guardada": ["Image saved", "Bild gespeichert", "¡Imagen guardada en el cofre!"],
    "Elegí una imagen": ["Choose an image", "Wähl ein Bild", "Elegí una imagen del tesoro"],
    "Todavía no hay imágenes. Subí una del teléfono (también GIF o video).": ["No images yet. Upload one from your phone (GIFs and videos work too).", "Noch keine Bilder. Lade eins vom Handy hoch (auch GIF oder Video).", "El cofre de imágenes está vacío. Subí una del teléfono (también GIF o video)."],
    "Subir del teléfono": ["Upload from phone", "Vom Handy hochladen", "Subir del teléfono a bordo"],
    "Agregar otra imagen": ["Add another image", "Weiteres Bild hinzufügen", "Sumar otra imagen al botín"],
    "Elegir imagen o GIF": ["Choose image or GIF", "Bild oder GIF wählen", "Elegir imagen o GIF"],
    "Cambiar imagen": ["Change image", "Bild ändern", "Cambiar la imagen"],

    // personas
    "Ej: 388 412-3456 con código de país": ["E.g. 388 412-3456 with country code", "Z. B. 388 412-3456 mit Ländervorwahl", "Ej: 388 412-3456 con código de país"],
    "Elegí a una persona": ["Choose a person", "Wähl eine Person", "Elegí a un tripulante"],
    "Número de WhatsApp": ["WhatsApp number", "WhatsApp-Nummer", "Número de WhatsApp"],
    "Con el código de país. Ejemplo: +54 9 388 412-3456": ["Include the country code. Example: +54 9 388 412-3456", "Mit Ländervorwahl. Beispiel: +54 9 388 412-3456", "Con el código de país. Ejemplo: +54 9 388 412-3456"],
    "Agregar este número": ["Add this number", "Diese Nummer hinzufügen", "Subir este número a bordo"],
    "Ese número no se entiende. Escribilo completo, con el código de país.": ["That number doesn't make sense. Write it in full, with the country code.", "Die Nummer ist unverständlich. Schreib sie vollständig mit Ländervorwahl.", "Ese número parece escrito por un loro. Ponelo completo, con el código de país."],
    "O tocá a alguien que ya usó el bot": ["Or tap someone who has already used the bot", "Oder tipp auf jemanden, der den Bot schon benutzt hat", "O tocá a alguien que ya navegó en el barco"],
    "Nadie todavía.": ["Nobody yet.", "Noch niemand.", "Ni un alma a bordo todavía."],
    "¿Quitar a esta persona?": ["Remove this person?", "Diese Person entfernen?", "¿Tirar a este tripulante por la borda?"],
    "Agregar persona": ["Add person", "Person hinzufügen", "Sumar tripulante"],
    "Esa persona ya está en la lista.": ["That person is already on the list.", "Die Person steht schon auf der Liste.", "Ese marinero ya está en la lista."],
    "Grupo sin nombre": ["Unnamed group", "Gruppe ohne Namen", "Tripulación sin nombre"],
    "Todos": ["Everyone", "Alle", "Todos"],
    "Solo estos": ["Only these", "Nur diese", "Solo estos"],
    "Menos estos": ["All but these", "Alle außer diesen", "Menos estos"],
    "Todavía no conozco grupos. Usá el bot en un grupo o abrí la sección Grupos.": ["I don't know any groups yet. Use the bot in a group or open the Groups section.", "Ich kenne noch keine Gruppen. Nutz den Bot in einer Gruppe oder öffne den Bereich Gruppen.", "Todavía no conozco ninguna tripulación. Usá el barco en un grupo o abrí la sección Grupos."],
    "«Solo estos»: funciona únicamente en los grupos que marques. «Menos estos»: en todos menos los que marques.": ["“Only these”: works only in the groups you tick. “All but these”: in every group except the ones you tick.", "„Nur diese“: funktioniert nur in den Gruppen, die du ankreuzt. „Alle außer diesen“: überall außer in den angekreuzten.", "«Solo estos»: funciona únicamente en los grupos que marques. «Menos estos»: en todos menos los que marques. ¡Así de simple, camarada!"],
    "«Solo estos»: lo pueden usar únicamente las personas que agregues. «Menos estos»: todos menos las que agregues.": ["“Only these”: only the people you add can use it. “All but these”: everyone except the people you add.", "„Nur diese“: nur die Personen, die du hinzufügst, dürfen es benutzen. „Alle außer diesen“: alle außer ihnen.", "«Solo estos»: lo usan únicamente los marineros que agregues. «Menos estos»: todos menos esos."],

    // inicio
    "Conectado": ["Connected", "Verbunden", "Navegando"],
    "Conectando…": ["Connecting…", "Verbinde…", "Soltando amarras…"],
    "Reconectando…": ["Reconnecting…", "Verbinde neu…", "Volviendo a soltar amarras…"],
    "Falta vincular WhatsApp": ["WhatsApp isn't linked yet", "WhatsApp ist noch nicht verknüpft", "Falta atar el barco a WhatsApp"],
    "WhatsApp cerró la sesión": ["WhatsApp logged out", "WhatsApp hat die Sitzung beendet", "WhatsApp nos cortó las amarras"],
    "Pidiendo el código…": ["Requesting the code…", "Code wird angefordert…", "Pidiendo el código secreto…"],
    "Esperando el código": ["Waiting for the code", "Warte auf den Code", "Esperando el código secreto"],
    "Hay un problema": ["There's a problem", "Es gibt ein Problem", "¡Hay una vía de agua!"],
    "Apagado": ["Off", "Aus", "Arriado"],
    "El bot está apagado": ["The bot is off", "Der Bot ist aus", "El barco está anclado"],
    "Encendelo desde la pantalla principal de la app.": ["Turn it on from the app's main screen.", "Schalte ihn auf dem Startbildschirm der App ein.", "Izá las velas desde la pantalla principal de la app."],
    "Podés cambiar todo igual: se usa cuando enciendas el bot desde la pantalla principal.": ["You can still change everything: it'll be used when you turn the bot on from the main screen.", "Du kannst trotzdem alles ändern: es gilt, sobald du den Bot auf dem Startbildschirm einschaltest.", "Podés cambiar todo igual: se usa cuando zarpes con el barco desde la pantalla principal."],
    "Contestando": ["Answering", "Antwortet", "Contestando a toda vela"],
    "Pausado: solo le contesta al dueño": ["Paused: only answers the owner", "Pausiert: antwortet nur dem Besitzer", "Al pairo: solo le contesta al capitán"],
    "Pausado": ["Paused", "Pausiert", "Al pairo"],
    "Bot activo": ["Bot on", "Bot aktiv", "Barco a toda vela"],
    "Contesta los comandos en WhatsApp.": ["Answers commands on WhatsApp.", "Antwortet auf Befehle in WhatsApp.", "Contesta las órdenes en WhatsApp."],
    "En pausa. Sigue conectado, pero solo te contesta a vos.": ["Paused. Still connected, but only answers you.", "Pausiert. Noch verbunden, antwortet aber nur dir.", "Al pairo. Sigue en el agua, pero solo te contesta a vos, capitán."],
    "¿Pausar el bot?": ["Pause the bot?", "Bot pausieren?", "¿Poner el barco al pairo?"],
    "Deja de contestar a todos menos a vos (el dueño). Lo podés volver a activar acá o escribiendo /bot encender.": ["It stops answering everyone except you (the owner). You can turn it back on here or by typing /bot encender.", "Er antwortet dann nur noch dir (dem Besitzer). Du kannst ihn hier oder mit /bot encender wieder einschalten.", "Deja de contestar a todos menos a vos (el capitán). Lo volvés a izar acá o escribiendo /bot encender."],
    "Pausar": ["Pause", "Pausieren", "Arriar velas"],
    "Bot en pausa": ["Bot paused", "Bot pausiert", "Barco al pairo"],
    "Comandos": ["Commands", "Befehle", "Órdenes"],
    "Prender, apagar y crear comandos": ["Turn commands on and off, and create new ones", "Befehle ein- und ausschalten und neue erstellen", "Izar, arriar y crear órdenes"],
    "Efectos": ["Effects", "Effekte", "Efectos"],
    "Ponerle cosas encima a las fotos": ["Put things on top of photos", "Dinge auf Fotos legen", "Ponerle chucherías encima a los retratos"],
    "Respuestas": ["Replies", "Antworten", "Respuestas"],
    "Contestar solo a ciertas palabras": ["Reply to certain words automatically", "Automatisch auf bestimmte Wörter antworten", "Contestar solito a ciertas palabras"],
    "Interacciones": ["Interactions", "Interaktionen", "Interacciones"],
    "Abrazar, saludar… con un GIF": ["Hug, wave… with a GIF", "Umarmen, winken… mit einem GIF", "Abrazar, saludar… con un GIF"],
    "Personas": ["People", "Personen", "Tripulación"],
    "Dueños, administradores y bloqueos": ["Owners, admins and blocks", "Besitzer, Admins und Sperren", "Capitanes, oficiales y prisioneros"],
    "Grupos": ["Groups", "Gruppen", "Grupos"],
    "Dónde contesta el bot": ["Where the bot answers", "Wo der Bot antwortet", "Dónde echa el ancla el barco"],
    "Módulos": ["Modules", "Module", "Partes del barco"],
    "Partes del bot y si andan bien": ["Parts of the bot and whether they work", "Teile des Bots und ob sie funktionieren", "Velas, cañones y si andan bien"],
    "Buscador": ["Search", "Suche", "Catalejo"],
    "Imágenes y GIF del /bf": ["Images and GIFs for /bf", "Bilder und GIFs für /bf", "Imágenes y GIF del /bf"],
    "Actividad": ["Activity", "Aktivität", "Bitácora"],
    "Qué pasó y quién lo usó": ["What happened and who used it", "Was passiert ist und wer es benutzt hat", "Qué pasó en cubierta y quién fue"],
    "Ajustes": ["Settings", "Einstellungen", "Aparejos"],
    "Horario, galería y más": ["Hours, gallery and more", "Zeiten, Galerie und mehr", "Horario, tesoros y más"],

    // comandos
    "Del sistema": ["Built-in", "System", "De la bodega del barco"],
    "Buscar un comando…": ["Search for a command…", "Befehl suchen…", "Buscar una orden con el catalejo…"],
    "Buscar un comando": ["Search for a command", "Befehl suchen", "Buscar una orden"],
    "Módulo apagado": ["Module off", "Modul aus", "Parte arriada"],
    "/{0} prendido": ["/{0} turned on", "/{0} eingeschaltet", "¡/{0} izado!"],
    "/{0} apagado": ["/{0} turned off", "/{0} ausgeschaltet", "/{0} arriado"],
    "Activar /{0}": ["Turn on /{0}", "/{0} einschalten", "Izar /{0}"],
    "Activar {0}": ["Turn on {0}", "{0} einschalten", "Izar {0}"],
    "Tus comandos": ["Your commands", "Deine Befehle", "Tus órdenes"],
    "Ningún comando tuyo coincide.": ["None of your commands match.", "Keiner deiner Befehle passt.", "Ninguna orden tuya coincide, marinero."],
    "Todavía no creaste comandos. Tocá «Crear comando».": ["You haven't created any commands yet. Tap “Create command”.", "Du hast noch keine Befehle erstellt. Tipp auf „Befehl erstellen“.", "Todavía no creaste órdenes. Tocá «Crear orden» y ¡al abordaje!"],
    "Los que trae el bot": ["Built into the bot", "Im Bot enthalten", "Las que trae el barco de fábrica"],
    "Ningún comando del bot coincide.": ["None of the bot's commands match.", "Kein Befehl des Bots passt.", "Ninguna orden del barco coincide."],
    "Siempre": ["Always", "Immer", "Siempre"],
    "Crear comando": ["Create command", "Befehl erstellen", "Crear orden"],
    "¿Qué tipo de comando?": ["What kind of command?", "Welche Art von Befehl?", "¿Qué clase de orden, camarada?"],
    "Respuesta": ["Reply", "Antwort", "Respuesta"],
    "Contesta con un mensaje, una imagen o un GIF.": ["Replies with a message, an image or a GIF.", "Antwortet mit einer Nachricht, einem Bild oder einem GIF.", "Contesta con un mensaje, una imagen o un GIF."],
    "Efecto de foto": ["Photo effect", "Foto-Effekt", "Efecto de retrato"],
    "Le pone un efecto a una foto de perfil o a la imagen que manden.": ["Adds an effect to a profile picture or to the image someone sends.", "Legt einen Effekt auf ein Profilbild oder auf das geschickte Bild.", "Le pone un efecto a una foto de perfil o a la imagen que manden."],
    "Interacción": ["Interaction", "Interaktion", "Interacción"],
    "Abrazar, saludar, golpear… a alguien con un GIF.": ["Hug, wave at, punch… someone with a GIF.", "Jemanden mit einem GIF umarmen, grüßen, hauen…", "Abrazar, saludar, darle un garrotazo… a alguien con un GIF."],
    "{autor} … a {objetivo}": ["{autor} … {objetivo}", "{autor} … {objetivo}", "{autor} … a {objetivo}"],
    "/{0} (del bot)": ["/{0} (built-in)", "/{0} (vom Bot)", "/{0} (del barco)"],
    "Ese comando ya no existe": ["That command no longer exists", "Diesen Befehl gibt es nicht mehr", "Esa orden se la tragó el mar"],
    "Ese comando no existe": ["That command doesn't exist", "Diesen Befehl gibt es nicht", "Esa orden no existe"],
    "Puede que lo hayan borrado. Volvé atrás.": ["It may have been deleted. Go back.", "Vielleicht wurde er gelöscht. Geh zurück.", "Capaz que lo hundieron. Virá atrás."],
    "Puede que lo hayan borrado.": ["It may have been deleted.", "Vielleicht wurde es gelöscht.", "Capaz que lo hundieron."],
    "nombre": ["name", "name", "nombre"],
    "ej: marco": ["e.g. frame", "z. B. rahmen", "ej: marco"],
    "ej: Diversión": ["e.g. Fun", "z. B. Spaß", "ej: Jolgorio"],
    "Activo": ["On", "Aktiv", "Izado"],
    "Activa": ["On", "Aktiv", "Izada"],
    "Si está apagado, el bot no lo contesta.": ["When it's off, the bot ignores it.", "Wenn er aus ist, antwortet der Bot nicht darauf.", "Si está arriado, el barco no lo contesta."],
    "Nombre del comando": ["Command name", "Befehlsname", "Nombre de la orden"],
    "Letras, números o guiones, sin espacios. Así se escribe:": ["Letters, numbers or hyphens, no spaces. This is how you type it:", "Buchstaben, Zahlen oder Bindestriche, ohne Leerzeichen. So schreibt man ihn:", "Letras, números o guiones, sin espacios. Así se grita:"],
    "Para qué sirve": ["What it's for", "Wofür er ist", "Para qué sirve"],
    "Se muestra en /ayuda": ["Shown in /ayuda", "Wird in /ayuda angezeigt", "Se ve en /ayuda"],
    "Categoría": ["Category", "Kategorie", "Categoría"],
    "Sirve para ordenar la lista de comandos y /ayuda.": ["Used to sort the command list and /ayuda.", "Damit werden die Befehlsliste und /ayuda sortiert.", "Sirve para ordenar la lista de órdenes y /ayuda."],
    "Qué hace": ["What it does", "Was er macht", "Qué hace"],
    "Efecto": ["Effect", "Effekt", "Efecto"],
    "Si escribís varios mensajes, el bot elige uno al azar cada vez. Podés poner {autor} y lo cambia por el nombre de quien lo usó.": ["If you write several messages, the bot picks one at random each time. You can use {autor} and it's replaced with the name of whoever used it.", "Wenn du mehrere Nachrichten schreibst, wählt der Bot jedes Mal eine zufällig. Mit {autor} setzt er den Namen der Person ein, die ihn benutzt hat.", "Si escribís varios mensajes, el barco tira los dados y elige uno. Poné {autor} y lo cambia por el nombre de quien lo usó."],
    "Mensajes": ["Messages", "Nachrichten", "Mensajes"],
    "Lo que contesta el bot": ["What the bot replies", "Was der Bot antwortet", "Lo que grita el barco"],
    "Agregar otro mensaje": ["Add another message", "Weitere Nachricht hinzufügen", "Sumar otro mensaje"],
    "Imagen o GIF (opcional)": ["Image or GIF (optional)", "Bild oder GIF (optional)", "Imagen o GIF (si querés)"],
    "Foto fija": ["Fixed photo", "Festes Foto", "Retrato fijo"],
    "Elegí la foto": ["Choose the photo", "Wähl das Foto", "Elegí el retrato"],
    "Efecto que usa": ["Effect it uses", "Verwendeter Effekt", "Efecto que usa"],
    "Los efectos se arman en la sección Efectos.": ["Effects are built in the Effects section.", "Effekte werden im Bereich Effekte gebaut.", "Los efectos se arman en la sección Efectos."],
    "Todavía no hay efectos. Creá uno en la sección Efectos.": ["No effects yet. Create one in the Effects section.", "Noch keine Effekte. Erstell einen im Bereich Effekte.", "Todavía no hay efectos. Fabricá uno en la sección Efectos."],
    "Abrir el editor de este efecto": ["Open this effect's editor", "Editor für diesen Effekt öffnen", "Abrir el taller de este efecto"],
    "Qué foto usa": ["Which photo it uses", "Welches Foto er nimmt", "Qué retrato usa"],
    "La imagen que manden; si no, la foto de perfil": ["The image they send; otherwise the profile picture", "Das geschickte Bild, sonst das Profilbild", "La imagen que manden; si no, la foto de perfil"],
    "La foto de perfil (de quien mencionen)": ["The profile picture (of whoever is mentioned)", "Das Profilbild (der erwähnten Person)", "La foto de perfil (del que nombren)"],
    "Solo la imagen que manden": ["Only the image they send", "Nur das geschickte Bild", "Solo la imagen que manden"],
    "Siempre la misma foto": ["Always the same photo", "Immer dasselbe Foto", "Siempre el mismo retrato"],
    "Con la foto de perfil: la de la persona mencionada, la de quien respondan, o la del que lo usa.": ["With the profile picture: the mentioned person's, the one being replied to, or the user's own.", "Beim Profilbild: das der erwähnten Person, das der Person, der geantwortet wird, oder das eigene.", "Con la foto de perfil: la del marinero nombrado, la de quien respondan, o la del que lo usa."],
    "Lo manda como": ["Sends it as", "Schickt es als", "Lo manda como"],
    "Foto": ["Photo", "Foto", "Retrato"],
    "Sticker": ["Sticker", "Sticker", "Sticker"],
    "Texto debajo de la foto (opcional)": ["Caption under the photo (optional)", "Text unter dem Foto (optional)", "Texto debajo del retrato (si querés)"],
    "Ninguna": ["None", "Keine", "Ninguna"],
    "Se usa así: /{0} @alguien. En las frases, {autor} es quien lo usa y {objetivo} es la persona mencionada.": ["Use it like this: /{0} @someone. In the phrases, {autor} is whoever uses it and {objetivo} is the mentioned person.", "So geht's: /{0} @jemand. In den Sätzen ist {autor} die Person, die ihn benutzt, und {objetivo} die erwähnte Person.", "Se usa así: /{0} @alguien. En las frases, {autor} es quien lo usa y {objetivo} es el marinero nombrado."],
    "Frases": ["Phrases", "Sätze", "Frases"],
    "{autor} abrazó a {objetivo}": ["{autor} hugged {objetivo}", "{autor} hat {objetivo} umarmt", "{autor} abrazó a {objetivo}"],
    "Agregar otra frase": ["Add another phrase", "Weiteren Satz hinzufügen", "Sumar otra frase"],
    "Elige una al azar.": ["Picks one at random.", "Wählt einen zufällig.", "Elige una tirando los dados."],
    "Frases si no menciona a nadie (opcional)": ["Phrases when nobody is mentioned (optional)", "Sätze, wenn niemand erwähnt wird (optional)", "Frases si no nombra a nadie (si querés)"],
    "{autor} se abrazó solo": ["{autor} hugged themselves", "{autor} hat sich selbst umarmt", "{autor} se abrazó solo"],
    "Agregar frase": ["Add phrase", "Satz hinzufügen", "Sumar frase"],
    "Si no hay ninguna, el bot le pide que mencione a alguien.": ["If there are none, the bot asks them to mention someone.", "Wenn es keine gibt, bittet der Bot, jemanden zu erwähnen.", "Si no hay ninguna, el barco le pide que nombre a alguien."],
    "Qué GIF busca en internet": ["Which GIF it looks for online", "Welches GIF er im Internet sucht", "Qué GIF busca en los siete mares de internet"],
    "ej: anime hug gif": ["e.g. anime hug gif", "z. B. anime hug gif", "ej: anime hug gif"],
    "Mejor en inglés: hay muchos más GIF.": ["Better in English: there are many more GIFs.", "Besser auf Englisch: da gibt es viel mehr GIFs.", "Mejor en inglés: hay mucho más botín de GIF."],
    "GIF de reserva": ["Backup GIF", "Ersatz-GIF", "GIF de repuesto"],
    "Si hay una elegida, primero busca acá (es más rápido); si falla, busca en internet; y si tampoco, manda solo la frase.": ["If one is chosen, it looks here first (it's faster); if that fails, it searches online; and if that fails too, it just sends the phrase.", "Wenn eine gewählt ist, sucht er zuerst hier (schneller); klappt das nicht, im Internet; und sonst schickt er nur den Satz.", "Si hay una elegida, primero busca acá (es más rápido); si falla, sale a buscar por internet; y si tampoco, manda solo la frase."],
    "Otras formas de escribirlo": ["Other ways to type it", "Andere Schreibweisen", "Otras formas de gritarlo"],
    "Alias": ["Aliases", "Aliasse", "Alias"],
    "otro nombre": ["another name", "anderer Name", "otro nombre"],
    "Agregar alias": ["Add alias", "Alias hinzufügen", "Sumar alias"],
    "Otros nombres para el mismo comando, sin la barra.": ["Other names for the same command, without the slash.", "Andere Namen für denselben Befehl, ohne Schrägstrich.", "Otros nombres para la misma orden, sin la barra."],
    "Palabras clave": ["Keywords", "Schlüsselwörter", "Palabras mágicas"],
    "una palabra o frase": ["a word or phrase", "ein Wort oder Satz", "una palabra o frase"],
    "Agregar palabra": ["Add word", "Wort hinzufügen", "Sumar palabra"],
    "Si alguien escribe una de estas palabras (sin la barra), el comando se activa solo. Dejalo vacío si no querés.": ["If someone types one of these words (without the slash), the command runs by itself. Leave it empty if you don't want that.", "Wenn jemand eines dieser Wörter schreibt (ohne Schrägstrich), startet der Befehl von selbst. Lass es leer, wenn du das nicht willst.", "Si alguien escribe una de estas palabras (sin la barra), la orden se dispara sola como un cañón. Dejalo vacío si no querés."],
    "Quién lo puede usar": ["Who can use it", "Wer ihn benutzen darf", "Quién puede usarlo"],
    "Permiso": ["Permission", "Berechtigung", "Rango"],
    "En qué grupos": ["In which groups", "In welchen Gruppen", "En qué grupos"],
    "Qué personas": ["Which people", "Welche Personen", "Qué marineros"],
    "Falta un nombre que sirva": ["A valid name is missing", "Es fehlt ein gültiger Name", "Falta un nombre que sirva, grumete"],
    "Usá letras, números o guiones, sin espacios. Hasta 24.": ["Use letters, numbers or hyphens, no spaces. Up to 24.", "Nimm Buchstaben, Zahlen oder Bindestriche, ohne Leerzeichen. Höchstens 24.", "Usá letras, números o guiones, sin espacios. Hasta 24."],
    "Ese nombre ya existe": ["That name already exists", "Den Namen gibt es schon", "Ese nombre ya tiene dueño"],
    "/{0} ya lo usa {1}. Elegí otro.": ["/{0} is already used by {1}. Pick another one.", "/{0} wird schon von {1} benutzt. Nimm einen anderen.", "/{0} ya lo usa {1}. Elegí otro, marinero."],
    "Un alias ya existe": ["An alias already exists", "Ein Alias existiert schon", "Un alias ya tiene dueño"],
    "Ese alias ya existe": ["That alias already exists", "Den Alias gibt es schon", "Ese alias ya tiene dueño"],
    "/{0} ya lo usa {1}.": ["/{0} is already used by {1}.", "/{0} wird schon von {1} benutzt.", "/{0} ya lo usa {1}."],
    "Falta qué contestar": ["Missing what to reply", "Es fehlt die Antwort", "Falta qué contestar"],
    "Falta qué contesta": ["Missing what to reply", "Es fehlt die Antwort", "Falta qué contesta"],
    "Escribí un mensaje o elegí una imagen.": ["Write a message or choose an image.", "Schreib eine Nachricht oder wähl ein Bild.", "Escribí un mensaje o elegí una imagen del cofre."],
    "Falta el efecto": ["The effect is missing", "Der Effekt fehlt", "Falta el efecto"],
    "Primero creá un efecto en la sección Efectos.": ["First create an effect in the Effects section.", "Erstell zuerst einen Effekt im Bereich Effekte.", "Primero fabricá un efecto en la sección Efectos."],
    "Falta una frase": ["A phrase is missing", "Es fehlt ein Satz", "Falta una frase"],
    "Escribí al menos una, por ejemplo: {autor} abrazó a {objetivo}": ["Write at least one, for example: {autor} hugged {objetivo}", "Schreib mindestens einen, zum Beispiel: {autor} hat {objetivo} umarmt", "Escribí al menos una, por ejemplo: {autor} abrazó a {objetivo}"],
    "Comando /{0} guardado": ["Command /{0} saved", "Befehl /{0} gespeichert", "¡Orden /{0} guardada en el cofre!"],
    "Borrar comando": ["Delete command", "Befehl löschen", "Hundir la orden"],
    "¿Borrar /{0}?": ["Delete /{0}?", "/{0} löschen?", "¿Hundir /{0}?"],
    "No se puede deshacer.": ["This can't be undone.", "Das kann nicht rückgängig gemacht werden.", "Lo que se hunde no vuelve a flotar."],
    "Comando borrado": ["Command deleted", "Befehl gelöscht", "Orden hundida"],
    "Se usa: /{0} {1}": ["Usage: /{0} {1}", "So geht's: /{0} {1}", "Se usa: /{0} {1}"],
    "Es parte del módulo «{0}», que ahora está apagado.": ["It's part of the “{0}” module, which is off right now.", "Gehört zum Modul „{0}“, das gerade aus ist.", "Es parte de «{0}», que ahora está arriado."],
    "Es parte del módulo «{0}».": ["It's part of the “{0}” module.", "Gehört zum Modul „{0}“.", "Es parte de «{0}»."],
    "Este comando no se puede apagar: sin él no habría forma de manejar el bot desde WhatsApp.": ["This command can't be turned off: without it there'd be no way to control the bot from WhatsApp.", "Dieser Befehl lässt sich nicht ausschalten: ohne ihn könnte man den Bot nicht über WhatsApp steuern.", "Esta orden no se puede arriar: sin ella no habría forma de llevar el timón desde WhatsApp."],
    "Otros nombres": ["Other names", "Andere Namen", "Otros nombres"],
    "Sumale nombres propios. Los de arriba siguen andando igual.": ["Add your own names. The ones above keep working.", "Füg eigene Namen hinzu. Die oben funktionieren weiter.", "Sumale nombres propios. Los de arriba siguen navegando igual."],
    "Solo el dueño y los administradores. Qué puede hacer cada administrador se elige en Personas.": ["Only the owner and admins. What each admin can do is set in People.", "Nur der Besitzer und die Admins. Was jeder Admin darf, legst du unter Personen fest.", "Solo el capitán y los oficiales. Qué puede hacer cada oficial se elige en Tripulación."],

    // respuestas automáticas
    "Respuestas automáticas": ["Auto replies", "Automatische Antworten", "Respuestas automáticas"],
    "El bot contesta solo cuando alguien escribe ciertas palabras, o cuando escribe una persona en especial. No hace falta la barra.": ["The bot replies on its own when someone types certain words, or when a specific person writes. No slash needed.", "Der Bot antwortet von selbst, wenn jemand bestimmte Wörter schreibt oder eine bestimmte Person schreibt. Kein Schrägstrich nötig.", "El barco contesta solito cuando alguien escribe ciertas palabras, o cuando escribe un marinero en especial. No hace falta la barra."],
    "El módulo «Respuestas automáticas» está apagado. Prendelo en Módulos para que funcionen.": ["The “Auto replies” module is off. Turn it on in Modules so they work.", "Das Modul „Automatische Antworten“ ist aus. Schalte es unter Module ein, damit sie funktionieren.", "«Respuestas automáticas» está arriado. Izalo en Partes del barco para que funcionen."],
    "Todavía no hay respuestas. Tocá «Crear respuesta».": ["No replies yet. Tap “Create reply”.", "Noch keine Antworten. Tipp auf „Antwort erstellen“.", "Todavía no hay respuestas. Tocá «Crear respuesta» y ¡a toda vela!"],
    "Cuando escribe {0}": ["When {0} writes", "Wenn {0} schreibt", "Cuando escribe {0}"],
    "Cuando alguien escribe {0}": ["When someone types {0}", "Wenn jemand {0} schreibt", "Cuando alguien escribe {0}"],
    "Cuando el mensaje es justo {0}": ["When the message is exactly {0}", "Wenn die Nachricht genau {0} ist", "Cuando el mensaje es justito {0}"],
    "Cuando empieza con {0}": ["When it starts with {0}", "Wenn sie mit {0} anfängt", "Cuando arranca con {0}"],
    "«{0}»": ["“{0}”", "„{0}“", "«{0}»"],
    "(y variaciones)": ["(and variations)", "(und Varianten)", "(y parientes)"],
    "Crear respuesta": ["Create reply", "Antwort erstellen", "Crear respuesta"],
    "Esa respuesta ya no existe": ["That reply no longer exists", "Diese Antwort gibt es nicht mehr", "Esa respuesta se fue a pique"],
    "ej: Saludo de la mañana": ["e.g. Morning greeting", "z. B. Morgengruß", "ej: Saludo del alba"],
    "Solo para reconocerla en esta lista.": ["Just to recognize it in this list.", "Nur, um sie in dieser Liste zu erkennen.", "Solo para reconocerla en esta lista."],
    "Cuando cualquiera de estas personas escriba, el bot contesta.": ["Whenever any of these people writes, the bot replies.", "Wenn eine dieser Personen schreibt, antwortet der Bot.", "Cuando cualquiera de estos marineros escriba, el barco contesta."],
    "Si el mensaje tiene alguna de estas palabras.": ["If the message contains any of these words.", "Wenn die Nachricht eines dieser Wörter enthält.", "Si el mensaje trae alguna de estas palabras."],
    "Si el mensaje es exactamente una de estas.": ["If the message is exactly one of these.", "Wenn die Nachricht genau eines davon ist.", "Si el mensaje es justito una de estas."],
    "Si el mensaje empieza con alguna de estas.": ["If the message starts with one of these.", "Wenn die Nachricht mit einem davon anfängt.", "Si el mensaje arranca con alguna de estas."],
    "Palabras": ["Words", "Wörter", "Palabras"],
    "ej: buen día": ["e.g. good morning", "z. B. guten Morgen", "ej: ahoy"],
    "No importan las mayúsculas.": ["Upper or lower case doesn't matter.", "Groß- und Kleinschreibung ist egal.", "Da igual si gritás en mayúsculas."],
    "También variaciones": ["Variations too", "Auch Varianten", "También parientes"],
    "Cada palabra vale conjugada o en plural: «caminar» también responde a caminando, caminamos, caminaré, camine… Para palabras que significan lo mismo (trabajar y laburar), agregá las dos arriba.": ["Each word also counts in other forms or plural (this works for Spanish words): “caminar” also matches caminando, caminamos, caminaré… For words that mean the same thing, add both above.", "Jedes Wort zählt auch gebeugt oder im Plural (das klappt für spanische Wörter): „caminar“ passt auch auf caminando, caminamos, caminaré… Für Wörter mit gleicher Bedeutung trag beide oben ein.", "Cada palabra vale conjugada o en plural: «navegar» también responde a navegando, navegamos, navegaré, navegue… Para palabras que significan lo mismo (trabajar y laburar), agregá las dos arriba."],
    "Cuándo contesta": ["When it replies", "Wann er antwortet", "Cuándo contesta"],
    "Tiene": ["Contains", "Enthält", "Trae"],
    "Es justo": ["Is exactly", "Ist genau", "Es justo"],
    "Empieza": ["Starts with", "Beginnt", "Arranca"],
    "Persona": ["Person", "Person", "Marinero"],
    "Dónde": ["Where", "Wo", "Dónde"],
    "En grupos y privados": ["In groups and private chats", "In Gruppen und privaten Chats", "En grupos y en camarotes privados"],
    "Solo en grupos": ["Only in groups", "Nur in Gruppen", "Solo en grupos"],
    "Solo en privados": ["Only in private chats", "Nur in privaten Chats", "Solo en camarotes privados"],
    "Qué contesta": ["What it replies", "Was er antwortet", "Qué contesta"],
    "Si escribís varios mensajes, elige uno al azar. {autor} se cambia por el nombre de quien escribió.": ["If you write several messages, it picks one at random. {autor} is replaced with the name of whoever wrote.", "Wenn du mehrere Nachrichten schreibst, wählt er eine zufällig. {autor} wird durch den Namen der schreibenden Person ersetzt.", "Si escribís varios mensajes, elige uno al azar. {autor} se cambia por el nombre de quien escribió."],
    "Imágenes o GIF (opcional)": ["Images or GIFs (optional)", "Bilder oder GIFs (optional)", "Imágenes o GIF (si querés)"],
    "Si ponés varias, el bot elige una al azar cada vez.": ["If you add several, the bot picks one at random each time.", "Wenn du mehrere nimmst, wählt der Bot jedes Mal eins zufällig.", "Si ponés varias, el barco elige una al azar cada vez."],
    "Responder citando": ["Reply by quoting", "Mit Zitat antworten", "Responder citando"],
    "Contesta «respondiendo» al mensaje.": ["Replies as a quote of the message.", "Antwortet als Zitat auf die Nachricht.", "Contesta «respondiendo» al mensaje."],
    "Sin espera": ["No wait", "Keine Pause", "Sin esperar ni un nudo"],
    "Para que no moleste": ["So it doesn't get annoying", "Damit es nicht nervt", "Para que no sea un loro pesado"],
    "Espera entre respuestas": ["Wait between replies", "Pause zwischen Antworten", "Espera entre respuestas"],
    "Después de contestar en un chat, espera este tiempo antes de volver a contestar ahí.": ["After replying in a chat, it waits this long before replying there again.", "Nach einer Antwort in einem Chat wartet er so lange, bevor er dort wieder antwortet.", "Después de contestar en un chat, espera este rato antes de volver a abrir la boca ahí."],
    "Probabilidad": ["Chance", "Wahrscheinlichkeit", "Probabilidad"],
    "Con 100 % contesta siempre; con 50 %, una de cada dos veces más o menos.": ["At 100% it always replies; at 50%, about every other time.", "Bei 100 % antwortet er immer; bei 50 % ungefähr jedes zweite Mal.", "Con 100 % contesta siempre; con 50 %, una de cada dos veces, como tirar una moneda."],
    "Falta cuándo contesta": ["Missing when it replies", "Es fehlt, wann er antwortet", "Falta cuándo contesta"],
    "Elegí al menos una persona.": ["Choose at least one person.", "Wähl mindestens eine Person.", "Elegí al menos un marinero."],
    "Escribí al menos una palabra.": ["Write at least one word.", "Schreib mindestens ein Wort.", "Escribí al menos una palabra."],
    "Respuesta guardada": ["Reply saved", "Antwort gespeichert", "¡Respuesta guardada en el cofre!"],
    "Borrar respuesta": ["Delete reply", "Antwort löschen", "Hundir respuesta"],
    "¿Borrar «{0}»?": ["Delete “{0}”?", "„{0}“ löschen?", "¿Hundir «{0}»?"],
    "Respuesta borrada": ["Reply deleted", "Antwort gelöscht", "Respuesta hundida"],
    "Editar respuesta": ["Edit reply", "Antwort bearbeiten", "Remendar respuesta"],
    "Nueva respuesta": ["New reply", "Neue Antwort", "Nueva respuesta"],
    "Editar comando": ["Edit command", "Befehl bearbeiten", "Remendar orden"],
    "Nuevo comando": ["New command", "Neuer Befehl", "Nueva orden"],
    "Presentación del bot": ["Bot introduction", "Vorstellung des Bots", "Presentación del barco"],
    "Cómo se llama el bot y qué manda arriba de la lista de /ayuda.": ["What the bot is called and what it sends above the /ayuda list.", "Wie der Bot heißt und was er über der /ayuda-Liste schickt.", "Cómo se llama el barco y qué manda arriba de la lista de /ayuda."],
    "Nombre del bot": ["Bot name", "Name des Bots", "Nombre del barco"],
    "La IA contesta a /{0} y también a /mica.": ["The AI answers to /{0} and also to /mica.", "Die KI antwortet auf /{0} und auch auf /mica.", "La IA contesta a /{0} y también a /mica."],
    "La IA contesta a /mica.": ["The AI answers to /mica.", "Die KI antwortet auf /mica.", "La IA contesta a /mica."],
    "Saludo de /ayuda (opcional)": ["/ayuda greeting (optional)", "Begrüßung bei /ayuda (optional)", "Saludo de /ayuda (opcional)"],
    "Hola, soy {bot}. Esto es lo que sé hacer:": ["Hi, I'm {bot}. This is what I can do:", "Hallo, ich bin {bot}. Das kann ich:", "¡Ahoy! Soy {bot}. Esto es lo que sé hacer:"],
    "Podés poner {bot} (el nombre) y {autor} (quien lo pidió).": ["You can use {bot} (the name) and {autor} (who asked).", "Du kannst {bot} (den Namen) und {autor} (wer gefragt hat) einsetzen.", "Podés poner {bot} (el nombre) y {autor} (quien lo pidió)."],
    "Guardar presentación": ["Save introduction", "Vorstellung speichern", "Guardar presentación"],
    "El bot necesita un nombre.": ["The bot needs a name.", "Der Bot braucht einen Namen.", "El barco necesita un nombre."],
    "Presentación guardada": ["Introduction saved", "Vorstellung gespeichert", "Presentación guardada"],
    "Imagen o GIF de /ayuda (opcional)": ["/ayuda image or GIF (optional)", "Bild oder GIF bei /ayuda (optional)", "Imagen o GIF de /ayuda (opcional)"],
    "Imagen quitada": ["Image removed", "Bild entfernt", "Imagen quitada"],
    "Nueva interacción": ["New interaction", "Neue Interaktion", "Nueva interacción"],
    "el bot": ["the bot", "der Bot", "el bot"],

    // interacciones
    "Cómo funcionan": ["How they work", "So funktionieren sie", "Cómo funcionan"],
    "Alguien escribe por ejemplo /abrazar @Juan y el bot manda un GIF con una frase como «Julián abrazó a @Juan».": ["Someone types, for example, /abrazar @Juan and the bot sends a GIF with a phrase like “Julián hugged @Juan”.", "Jemand schreibt zum Beispiel /abrazar @Juan und der Bot schickt ein GIF mit einem Satz wie „Julián hat @Juan umarmt“.", "Un marinero escribe por ejemplo /abrazar @Juan y el barco manda un GIF con una frase como «Julián abrazó a @Juan»."],
    "En las frases, {autor} es quien usa el comando y {objetivo} la persona mencionada. Tocá una para cambiar su nombre, sus frases o qué GIF busca.": ["In the phrases, {autor} is whoever uses the command and {objetivo} is the mentioned person. Tap one to change its name, its phrases or which GIF it looks for.", "In den Sätzen ist {autor} die Person, die den Befehl benutzt, und {objetivo} die erwähnte Person. Tipp auf eine, um Namen, Sätze oder das gesuchte GIF zu ändern.", "En las frases, {autor} es quien usa la orden y {objetivo} el marinero nombrado. Tocá una para cambiarle el nombre, las frases o qué GIF busca."],
    "El módulo «Interacciones con GIF» está apagado. Prendelo en Módulos para que funcionen.": ["The “GIF interactions” module is off. Turn it on in Modules so they work.", "Das Modul „GIF-Interaktionen“ ist aus. Schalte es unter Module ein, damit sie funktionieren.", "«Interacciones con GIF» está arriado. Izalo en Partes del barco para que funcionen."],
    "No hay interacciones. Tocá «Crear interacción».": ["No interactions. Tap “Create interaction”.", "Keine Interaktionen. Tipp auf „Interaktion erstellen“.", "No hay interacciones. Tocá «Crear interacción», camarada."],
    "Crear interacción": ["Create interaction", "Interaktion erstellen", "Crear interacción"],

    // personas
    "Dueño": ["Owner", "Besitzer", "Capitán"],
    "El dueño puede todo: pausar el bot, nombrar administradores y usar los comandos aunque estén bloqueados.": ["The owner can do everything: pause the bot, appoint admins and use commands even when they're blocked.", "Der Besitzer darf alles: den Bot pausieren, Admins ernennen und Befehle auch dann benutzen, wenn sie gesperrt sind.", "El capitán manda en todo: pone el barco al pairo, nombra oficiales y usa las órdenes aunque estén bloqueadas."],
    "La cuenta del bot": ["The bot's account", "Das Konto des Bots", "La cuenta del barco"],
    "La cuenta de WhatsApp vinculada. Siempre es dueña.": ["The linked WhatsApp account. It's always an owner.", "Das verknüpfte WhatsApp-Konto. Es ist immer Besitzer.", "La cuenta de WhatsApp amarrada. Siempre es capitana."],
    "Otros dueños": ["Other owners", "Weitere Besitzer", "Otros capitanes"],
    "Dueños guardados": ["Owners saved", "Besitzer gespeichert", "Capitanes guardados"],
    "Agregar dueño": ["Add owner", "Besitzer hinzufügen", "Sumar capitán"],
    "Agregar un dueño": ["Add an owner", "Einen Besitzer hinzufügen", "Sumar un capitán"],
    "No hay administradores.": ["No admins.", "Keine Admins.", "No hay oficiales a bordo."],
    "Quitar administrador": ["Remove admin", "Admin entfernen", "Degradar oficial"],
    "¿Quitar a {0}?": ["Remove {0}?", "{0} entfernen?", "¿Bajar a {0} del barco?"],
    "Deja de ser administrador.": ["They'll no longer be an admin.", "Die Person ist dann kein Admin mehr.", "Deja de ser oficial."],
    "Administrador quitado": ["Admin removed", "Admin entfernt", "Oficial degradado"],
    "Agregar administrador": ["Add admin", "Admin hinzufügen", "Nombrar oficial"],
    "Nuevo administrador": ["New admin", "Neuer Admin", "Nuevo oficial"],
    "Los administradores usan /bot desde WhatsApp para lo que les permitas.": ["Admins use /bot in WhatsApp for whatever you allow them.", "Admins benutzen /bot in WhatsApp für das, was du ihnen erlaubst.", "Los oficiales usan /bot desde WhatsApp para lo que les permitas."],
    "Ya es administrador.": ["Already an admin.", "Ist schon Admin.", "Ya es oficial."],
    "Administrador agregado": ["Admin added", "Admin hinzugefügt", "¡Oficial nombrado!"],
    "Administradores": ["Admins", "Admins", "Oficiales"],
    "Marcá qué puede hacer cada uno. Desde WhatsApp escriben /bot para ver las opciones.": ["Tick what each one can do. In WhatsApp they type /bot to see the options.", "Kreuz an, was jeder darf. In WhatsApp schreiben sie /bot, um die Optionen zu sehen.", "Marcá qué puede hacer cada uno. Desde WhatsApp escriben /bot para ver las opciones."],
    "Lista blanca": ["Allow list", "Erlaubt-Liste", "Lista de invitados"],
    "Si la activás, el bot solo le contesta a estas personas (y a los dueños).": ["If you turn it on, the bot only answers these people (and the owners).", "Wenn du sie einschaltest, antwortet der Bot nur diesen Personen (und den Besitzern).", "Si la izás, el barco solo le contesta a estos marineros (y a los capitanes)."],
    "Solo contestar a la lista blanca": ["Only answer the allow list", "Nur der Erlaubt-Liste antworten", "Solo contestar a los invitados"],
    "La lista está vacía": ["The list is empty", "Die Liste ist leer", "La lista está más vacía que un cofre saqueado"],
    "Si la activás así, el bot solo te contesta a vos. ¿Activarla igual?": ["If you turn it on like this, the bot only answers you. Turn it on anyway?", "Wenn du sie so einschaltest, antwortet der Bot nur dir. Trotzdem einschalten?", "Si la izás así, el barco solo te contesta a vos. ¿Izarla igual?"],
    "Lista blanca activada": ["Allow list on", "Erlaubt-Liste an", "Lista de invitados izada"],
    "Lista blanca apagada": ["Allow list off", "Erlaubt-Liste aus", "Lista de invitados arriada"],
    "Lista blanca guardada": ["Allow list saved", "Erlaubt-Liste gespeichert", "Lista de invitados guardada"],
    "Bloqueados": ["Blocked", "Gesperrt", "Prisioneros"],
    "El bot no les contesta nada a estas personas.": ["The bot doesn't answer these people at all.", "Der Bot antwortet diesen Personen gar nicht.", "El barco no les dirige la palabra a estos bribones."],
    "Bloqueos guardados": ["Blocks saved", "Sperren gespeichert", "Prisioneros guardados en la bodega"],
    "Bloquear a alguien": ["Block someone", "Jemanden sperren", "Encerrar a alguien en la bodega"],
    "Personas que usaron el bot": ["People who used the bot", "Personen, die den Bot benutzt haben", "Marineros que subieron al barco"],
    "Tocá a alguien para hacerlo administrador o bloquearlo.": ["Tap someone to make them an admin or block them.", "Tipp auf jemanden, um ihn zum Admin zu machen oder zu sperren.", "Tocá a alguien para nombrarlo oficial o mandarlo a la bodega."],
    "Todavía nadie usó el bot.": ["Nobody has used the bot yet.", "Noch niemand hat den Bot benutzt.", "Todavía nadie subió al barco."],
    "Admin": ["Admin", "Admin", "Oficial"],
    "Bloqueado": ["Blocked", "Gesperrt", "Prisionero"],
    "usó el bot {0} vez": ["used the bot {0} time", "hat den Bot {0}-mal benutzt", "subió al barco {0} vez"],
    "usó el bot {0} veces": ["used the bot {0} times", "hat den Bot {0}-mal benutzt", "subió al barco {0} veces"],
    "Ya es admin": ["Already an admin", "Schon Admin", "Ya es oficial"],
    "Hacer admin": ["Make admin", "Zum Admin machen", "Nombrar oficial"],
    "Desbloquear": ["Unblock", "Entsperren", "Liberar"],
    "Bloquear": ["Block", "Sperren", "Encerrar"],
    "¿Bloquear a {0}?": ["Block {0}?", "{0} sperren?", "¿Encerrar a {0} en la bodega?"],
    "El bot no le va a contestar nada.": ["The bot won't answer them at all.", "Der Bot wird gar nicht mehr antworten.", "El barco no le va a decir ni ahoy."],
    "Ahora es administrador": ["Now an admin", "Jetzt Admin", "¡Ahora es oficial!"],
    "Desbloqueado": ["Unblocked", "Entsperrt", "¡Liberado!"],

    // grupos
    "Grupo": ["Group", "Gruppe", "Grupo"],
    "Dónde contesta": ["Where it answers", "Wo er antwortet", "Dónde contesta"],
    "Contestar en grupos": ["Answer in groups", "In Gruppen antworten", "Contestar en grupos"],
    "Contestar en privados": ["Answer in private chats", "In privaten Chats antworten", "Contestar en camarotes privados"],
    "Chats de a dos con el bot.": ["One-on-one chats with the bot.", "Chats zu zweit mit dem Bot.", "Charlas de a dos con el barco."],
    "Solo grupos permitidos": ["Only allowed groups", "Nur erlaubte Gruppen", "Solo grupos con permiso de abordaje"],
    "Contesta únicamente en los grupos que marques como «Permitido».": ["Answers only in the groups you mark as “Allowed”.", "Antwortet nur in Gruppen, die du als „Erlaubt“ markierst.", "Contesta únicamente en los grupos que marques como «Con permiso»."],
    "Buscando tus grupos…": ["Looking for your groups…", "Suche deine Gruppen…", "Buscando tus grupos con el catalejo…"],
    "Tus grupos": ["Your groups", "Deine Gruppen", "Tus grupos"],
    "No pude traer la lista de grupos de WhatsApp (el bot tiene que estar conectado). Muestro los que ya conozco.": ["Couldn't get the group list from WhatsApp (the bot has to be connected). Showing the ones I already know.", "Die Gruppenliste von WhatsApp kam nicht an (der Bot muss verbunden sein). Ich zeige die, die ich schon kenne.", "No pude traer la lista de grupos de WhatsApp (el barco tiene que estar navegando). Muestro los que ya conozco."],
    "Todavía no conozco ningún grupo.": ["I don't know any groups yet.", "Ich kenne noch keine Gruppe.", "Todavía no conozco ninguna tripulación."],
    "Permitido": ["Allowed", "Erlaubt", "Con permiso"],
    "No permitido": ["Not allowed", "Nicht erlaubt", "Sin permiso"],
    "Solo admins": ["Admins only", "Nur Admins", "Solo oficiales"],
    "{0} bloqueados": ["{0} blocked", "{0} gesperrt", "{0} bloqueados"],
    "{0} personas": ["{0} people", "{0} Personen", "{0} marineros"],
    "Prendido en el grupo": ["On in the group", "In der Gruppe an", "Izado en el grupo"],
    "Apagado en el grupo": ["Off in the group", "In der Gruppe aus", "Arriado en el grupo"],
    "Activar en {0}": ["Turn on in {0}", "In {0} einschalten", "Izar en {0}"],
    "Activar en el grupo": ["Turn on in the group", "In der Gruppe einschalten", "Izar en el grupo"],
    "Bot prendido en este grupo": ["Bot on in this group", "Bot in dieser Gruppe an", "Barco izado en este grupo"],
    "Si lo apagás, solo contesta /bot a los administradores.": ["If you turn it off, it only answers /bot for admins.", "Wenn du ihn ausschaltest, beantwortet er nur /bot von Admins.", "Si lo arriás, solo contesta /bot a los oficiales."],
    "No contesta nada en este grupo, ni siquiera a los administradores.": ["It doesn't answer anything in this group, not even admins.", "Er antwortet in dieser Gruppe gar nicht, nicht mal Admins.", "No contesta nada en este grupo, ni siquiera a los oficiales."],
    "Está activado «Solo grupos permitidos»: marcalo para que conteste acá.": ["“Only allowed groups” is on: tick this so it answers here.", "„Nur erlaubte Gruppen“ ist an: kreuz das an, damit er hier antwortet.", "Está izado «Solo grupos con permiso de abordaje»: marcalo para que conteste acá."],
    "Solo importa si activás «Solo grupos permitidos».": ["Only matters if you turn on “Only allowed groups”.", "Zählt nur, wenn du „Nur erlaubte Gruppen“ einschaltest.", "Solo importa si izás «Solo grupos con permiso de abordaje»."],
    "Solo administradores": ["Admins only", "Nur Admins", "Solo oficiales"],
    "En este grupo, solo los dueños y administradores pueden usar el bot.": ["In this group, only owners and admins can use the bot.", "In dieser Gruppe dürfen nur Besitzer und Admins den Bot benutzen.", "En este grupo, solo los capitanes y oficiales pueden usar el barco."],
    "Comandos bloqueados en este grupo": ["Commands blocked in this group", "In dieser Gruppe gesperrte Befehle", "Órdenes prohibidas en este grupo"],
    "Marcá los que no querés que se usen acá.": ["Tick the ones you don't want used here.", "Kreuz an, was hier nicht benutzt werden soll.", "Marcá las que no querés que se usen acá."],
    "¿Bloquear este grupo?": ["Block this group?", "Diese Gruppe sperren?", "¿Prohibirle el abordaje a este grupo?"],
    "El bot no va a contestar nada acá.": ["The bot won't answer anything here.", "Der Bot wird hier gar nicht antworten.", "El barco no va a decir ni pío acá."],
    "Grupo guardado": ["Group saved", "Gruppe gespeichert", "¡Grupo guardado en el cofre!"],

    // módulos
    "Cada parte del bot se puede apagar sola, sin afectar a las demás. El punto rojo avisa si tuvo errores en la última hora.": ["Each part of the bot can be turned off on its own without affecting the others. A red dot means it had errors in the last hour.", "Jeder Teil des Bots lässt sich einzeln ausschalten, ohne die anderen zu stören. Der rote Punkt zeigt Fehler in der letzten Stunde.", "Cada parte del barco se puede arriar sola, sin tocar las demás. El punto rojo avisa si tuvo averías en la última hora."],
    "{0} error": ["{0} error", "{0} Fehler", "{0} avería"],
    "{0} errores": ["{0} errors", "{0} Fehler", "{0} averías"],
    "Último error: {0}": ["Last error: {0}", "Letzter Fehler: {0}", "Última avería: {0}"],
    "{0}: prendido": ["{0}: on", "{0}: an", "{0}: ¡izado!"],
    "{0}: apagado": ["{0}: off", "{0}: aus", "{0}: arriado"],

    // buscador
    "Cómo busca": ["How it searches", "Wie er sucht", "Cómo busca"],
    "El /bf junta muchos resultados y elige uno al azar, sin repetir los que ya mandó hace poco.": ["/bf gathers lots of results and picks one at random, without repeating ones it sent recently.", "/bf sammelt viele Ergebnisse und wählt eins zufällig, ohne kürzlich geschickte zu wiederholen.", "El /bf junta un montón de botín y elige uno al azar, sin repetir lo que mandó hace poco."],
    "Resultados que junta": ["Results it gathers", "Gesammelte Ergebnisse", "Botín que junta"],
    "{0} imágenes": ["{0} images", "{0} Bilder", "{0} imágenes"],
    "Más resultados: más variedad, pero tarda un poquito más.": ["More results: more variety, but it takes a little longer.", "Mehr Ergebnisse: mehr Abwechslung, dauert aber etwas länger.", "Más botín: más variedad, pero tarda un poquito más."],
    "Memoria para no repetir": ["Memory to avoid repeats", "Gedächtnis gegen Wiederholungen", "Memoria de loro para no repetir"],
    "Sin memoria": ["No memory", "Kein Gedächtnis", "Sin memoria"],
    "Cuántas imágenes ya mandadas recuerda para no repetirlas.": ["How many already-sent images it remembers so it doesn't repeat them.", "Wie viele geschickte Bilder er sich merkt, um sie nicht zu wiederholen.", "Cuántas imágenes ya mandadas recuerda para no repetirlas."],
    "Filtro de contenido": ["Content filter", "Inhaltsfilter", "Filtro de contenido"],
    "Estricto saca todo lo de adultos (y a veces imágenes médicas). Sin filtro no saca nada.": ["Strict removes all adult content (and sometimes medical images). No filter removes nothing.", "Streng entfernt alles für Erwachsene (und manchmal medizinische Bilder). Ohne Filter wird nichts entfernt.", "Estricto tira por la borda todo lo de adultos (y a veces imágenes médicas). Sin filtro no tira nada."],
    "Tipo de imagen si no se aclara": ["Image type if not specified", "Bildtyp, wenn nichts angegeben ist", "Tipo de imagen si no se aclara"],
    "También se puede elegir al buscar: {0}.": ["You can also choose when searching: {0}.", "Kann man auch beim Suchen wählen: {0}.", "También se puede elegir al buscar: {0}."],
    "ej: gato naranja": ["e.g. orange cat", "z. B. orange Katze", "ej: loro verde"],
    "Qué buscar": ["What to search for", "Was gesucht wird", "Qué buscar"],
    "Buscar": ["Search", "Suchen", "¡Otear!"],
    "Para probar el buscador, el bot tiene que estar conectado.": ["To try the search, the bot has to be connected.", "Zum Testen der Suche muss der Bot verbunden sein.", "Para probar el catalejo, el barco tiene que estar navegando."],
    "{0} resultados{1}. El bot elige uno al azar entre estos.": ["{0} results{1}. The bot picks one of these at random.", "{0} Ergebnisse{1}. Der Bot wählt zufällig eins davon.", "{0} hallazgos{1}. El barco elige uno al azar entre estos."],
    "No encontró nada.": ["Nothing found.", "Nichts gefunden.", "Ni una moneda: no encontró nada."],
    "Probar una búsqueda": ["Try a search", "Suche testen", "Probar el catalejo"],
    "Mirá qué encuentra antes de usarlo en WhatsApp.": ["See what it finds before using it in WhatsApp.", "Schau, was er findet, bevor du ihn in WhatsApp benutzt.", "Mirá qué encuentra antes de usarlo en WhatsApp."],

    // actividad
    "Todo": ["All", "Alles", "Todo"],
    "Errores": ["Errors", "Fehler", "Averías"],
    "Administración": ["Admin", "Verwaltung", "Mando"],
    "Cambios": ["Changes", "Änderungen", "Cambios"],
    "Conexión": ["Connection", "Verbindung", "Amarras"],
    "Buscar (nombre, comando, grupo…)": ["Search (name, command, group…)", "Suchen (Name, Befehl, Gruppe…)", "Buscar (nombre, orden, grupo…)"],
    "Buscar en la actividad": ["Search the activity", "In der Aktivität suchen", "Buscar en la bitácora"],
    "Cargar más": ["Load more", "Mehr laden", "Cargar más"],
    "Borrar todo el registro": ["Delete the whole log", "Ganzes Protokoll löschen", "Tirar la bitácora al mar"],
    "¿Borrar todo el registro?": ["Delete the whole log?", "Ganzes Protokoll löschen?", "¿Tirar toda la bitácora al mar?"],
    "Se borra la lista de actividad. La configuración no se toca.": ["The activity list is deleted. Settings aren't touched.", "Die Aktivitätsliste wird gelöscht. Die Einstellungen bleiben.", "Se borra la bitácora. Los aparejos no se tocan."],
    "Registro borrado": ["Log deleted", "Protokoll gelöscht", "Bitácora al agua"],
    "No hay nada para mostrar.": ["Nothing to show.", "Nichts anzuzeigen.", "Mar en calma: nada para mostrar."],
    "privado": ["private", "privat", "camarote"],

    // ajustes
    "Dom": ["Sun", "So", "Dom"],
    "Lun": ["Mon", "Mo", "Lun"],
    "Mar": ["Tue", "Di", "Mar"],
    "Mié": ["Wed", "Mi", "Mié"],
    "Jue": ["Thu", "Do", "Jue"],
    "Vie": ["Fri", "Fr", "Vie"],
    "Sáb": ["Sat", "Sa", "Sáb"],
    "Desde": ["From", "Von", "Desde"],
    "Hasta": ["Until", "Bis", "Hasta"],
    "Horario guardado": ["Hours saved", "Zeiten gespeichert", "Horario guardado en el cofre"],
    "Tiene que quedar al menos un día.": ["At least one day has to stay selected.", "Mindestens ein Tag muss bleiben.", "Tiene que quedar al menos un día de navegación."],
    "Días guardados": ["Days saved", "Tage gespeichert", "Días guardados"],
    "Días": ["Days", "Tage", "Días"],
    "Si «Hasta» es más temprano que «Desde» (ej: 20:00 a 02:00), sigue andando pasada la medianoche. Fuera de horario solo te contesta a vos.": ["If “Until” is earlier than “From” (e.g. 20:00 to 02:00), it keeps going past midnight. Outside these hours it only answers you.", "Wenn „Bis“ früher ist als „Von“ (z. B. 20:00 bis 02:00), läuft er über Mitternacht weiter. Außerhalb der Zeiten antwortet er nur dir.", "Si «Hasta» es más temprano que «Desde» (ej: 20:00 a 02:00), sigue navegando pasada la medianoche. Fuera de horario solo te contesta a vos."],
    "Horario": ["Active hours", "Zeiten", "Horario de navegación"],
    "El bot contesta solo en estas horas.": ["The bot only answers during these hours.", "Der Bot antwortet nur zu diesen Zeiten.", "El barco solo contesta en estas horas."],
    "Usar horario": ["Use active hours", "Zeiten benutzen", "Usar horario"],
    "Horario activado": ["Active hours on", "Zeiten an", "Horario izado"],
    "Horario apagado": ["Active hours off", "Zeiten aus", "Horario arriado"],
    "Permisos": ["Permissions", "Berechtigungen", "Permisos"],
    "Avisar cuando no hay permiso": ["Warn when there's no permission", "Hinweis ohne Berechtigung", "Avisar cuando falta rango"],
    "Si alguien usa un comando que no puede usar, el bot le avisa. Si lo apagás, lo ignora sin decir nada.": ["If someone uses a command they aren't allowed to, the bot tells them. If you turn this off, it just ignores them.", "Wenn jemand einen Befehl benutzt, den er nicht darf, sagt der Bot Bescheid. Wenn du das ausschaltest, ignoriert er es stillschweigend.", "Si alguien usa una orden que no le corresponde, el barco le avisa. Si lo arriás, lo ignora sin decir ni ahoy."],
    "Registro de actividad": ["Activity log", "Aktivitätsprotokoll", "Bitácora"],
    "Guardar como máximo": ["Keep at most", "Höchstens speichern", "Guardar como máximo"],
    "{0} registros": ["{0} entries", "{0} Einträge", "{0} anotaciones"],
    "Cuando se llena, se borran los más viejos.": ["When it fills up, the oldest ones are deleted.", "Wenn es voll ist, werden die ältesten gelöscht.", "Cuando se llena, las páginas más viejas van al agua."],
    "No hay imágenes.": ["No images.", "Keine Bilder.", "No hay imágenes en el cofre."],
    "viene con el bot": ["comes with the bot", "gehört zum Bot", "viene con el barco"],
    "¿Borrar esta imagen?": ["Delete this image?", "Dieses Bild löschen?", "¿Hundir esta imagen?"],
    "Imagen borrada": ["Image deleted", "Bild gelöscht", "Imagen hundida"],
    "No se pudo borrar": ["Couldn't delete", "Löschen hat nicht geklappt", "No se pudo hundir"],
    "Galería de imágenes": ["Image gallery", "Bildergalerie", "Cofre de imágenes"],
    "Las imágenes y GIF que usan los comandos, los efectos y las respuestas.": ["The images and GIFs used by commands, effects and replies.", "Die Bilder und GIFs, die Befehle, Effekte und Antworten benutzen.", "El tesoro de imágenes y GIF que usan las órdenes, los efectos y las respuestas."],
    "Reset": ["Reset", "Zurücksetzen", "Hundir y empezar de cero"],
    "¿Volver a la configuración de fábrica?": ["Go back to factory settings?", "Auf Werkseinstellungen zurücksetzen?", "¿Volver el barco a como salió del astillero?"],
    "Se borran tus comandos propios, efectos, respuestas automáticas, administradores, bloqueos, ajustes de grupos y del buscador. WhatsApp sigue vinculado, y las imágenes de la galería, el historial y las monedas de los juegos no se tocan.": ["Your own commands, effects, auto replies, admins, blocks, group and search settings are deleted. WhatsApp stays linked, and gallery images, history and game coins aren't touched.", "Deine eigenen Befehle, Effekte, automatischen Antworten, Admins, Sperren sowie Gruppen- und Sucheinstellungen werden gelöscht. WhatsApp bleibt verknüpft; Galeriebilder, Verlauf und Spielmünzen bleiben.", "Se van al fondo del mar tus órdenes propias, efectos, respuestas automáticas, oficiales, prisioneros, ajustes de grupos y del catalejo. WhatsApp sigue amarrado, y las imágenes del cofre, la bitácora y las monedas de los juegos no se tocan."],
    "Listo: el bot quedó como de fábrica": ["Done: the bot is back to factory settings", "Fertig: der Bot ist wie neu", "¡Listo! El barco quedó como recién salido del astillero"],
    "No se pudo hacer el reset": ["Couldn't reset", "Zurücksetzen hat nicht geklappt", "No se pudo hundir y empezar de cero"],
    "Deja el bot con la configuración de fábrica, como recién instalado.": ["Puts the bot back to factory settings, as if freshly installed.", "Setzt den Bot auf Werkseinstellungen zurück, wie frisch installiert.", "Deja el barco como salió del astillero, recién botado."],

    // efectos (lista)
    "Un efecto es una «receta» para las fotos: imágenes encima, textos, colores y filtros. Después se usa en un comando (como /gey).": ["An effect is a “recipe” for photos: images on top, text, colors and filters. It's then used in a command (like /gey).", "Ein Effekt ist ein „Rezept“ für Fotos: Bilder darüber, Texte, Farben und Filter. Danach benutzt man ihn in einem Befehl (wie /gey).", "Un efecto es una «receta» para los retratos: imágenes encima, textos, colores y filtros. Después se usa en una orden (como /gey)."],
    "El módulo «Efectos de fotos» está apagado. Prendelo en Módulos para que los comandos de efectos funcionen.": ["The “Photo effects” module is off. Turn it on in Modules so effect commands work.", "Das Modul „Foto-Effekte“ ist aus. Schalte es unter Module ein, damit Effekt-Befehle funktionieren.", "«Efectos de fotos» está arriado. Izalo en Partes del barco para que las órdenes de efectos funcionen."],
    "Todavía no hay efectos. Tocá «Crear efecto».": ["No effects yet. Tap “Create effect”.", "Noch keine Effekte. Tipp auf „Effekt erstellen“.", "Todavía no hay efectos. Tocá «Crear efecto», grumete."],
    "Lo usa {0}": ["Used by {0}", "Benutzt von {0}", "Lo usa {0}"],
    "Ningún comando lo usa": ["No command uses it", "Kein Befehl benutzt ihn", "Ninguna orden lo usa"],
    "Crear efecto": ["Create effect", "Effekt erstellen", "Crear efecto"],
    "Nuevo efecto": ["New effect", "Neuer Effekt", "Nuevo efecto"],
    "Por ejemplo: Marco dorado": ["For example: Golden frame", "Zum Beispiel: Goldrahmen", "Por ejemplo: Marco de doblones"],
    "Efecto creado": ["Effect created", "Effekt erstellt", "¡Efecto botado!"],

    // editor de efectos
    "Ese efecto ya no existe": ["That effect no longer exists", "Diesen Effekt gibt es nicht mehr", "Ese efecto se fue a pique"],
    "(en uso)": ["(in use)", "(in Benutzung)", "(en servicio)"],
    "¿Cambiar de versión?": ["Switch version?", "Version wechseln?", "¿Cambiar de versión?"],
    "Los cambios que no guardaste se pierden.": ["Unsaved changes will be lost.", "Nicht gespeicherte Änderungen gehen verloren.", "Lo que no guardaste en el cofre se lo lleva el mar."],
    "Hay cambios sin guardar": ["There are unsaved changes", "Es gibt ungespeicherte Änderungen", "Hay cambios sin guardar en el cofre"],
    "Primero guardá, o se usa la versión como estaba guardada.": ["Save first, or the version will be used as it was saved.", "Speichere zuerst, sonst wird die Version so benutzt, wie sie gespeichert war.", "Primero guardá, o se usa la versión como estaba en el cofre."],
    "Usar igual": ["Use anyway", "Trotzdem benutzen", "Usar igual"],
    "Ahora los comandos usan esta versión": ["Commands now use this version", "Befehle benutzen jetzt diese Version", "Ahora las órdenes usan esta versión"],
    "Usar esta versión": ["Use this version", "Diese Version benutzen", "Usar esta versión"],
    "Nombre de la versión": ["Version name", "Versionsname", "Nombre de la versión"],
    "Nombre cambiado": ["Name changed", "Name geändert", "Nombre cambiado"],
    "Renombrar": ["Rename", "Umbenennen", "Rebautizar"],
    "¿Borrar la versión «{0}»?": ["Delete version “{0}”?", "Version „{0}“ löschen?", "¿Hundir la versión «{0}»?"],
    "Versión borrada": ["Version deleted", "Version gelöscht", "Versión hundida"],
    "Borrar versión": ["Delete version", "Version löschen", "Hundir versión"],
    "Versión": ["Version", "Version", "Versión"],
    "Versión {0}": ["Version {0}", "Version {0}", "Versión {0}"],
    "Versión nueva": ["New version", "Neue Version", "Versión nueva"],
    "Podés guardar distintas versiones y elegir cuál usan los comandos.": ["You can save different versions and choose which one commands use.", "Du kannst verschiedene Versionen speichern und wählen, welche die Befehle benutzen.", "Podés guardar distintas versiones y elegir cuál usan las órdenes."],
    "Vista previa del efecto": ["Effect preview", "Vorschau des Effekts", "Vista previa del efecto"],
    "Arrastrá para mover · dos dedos: tamaño y giro": ["Drag to move · two fingers: size and rotation", "Ziehen zum Verschieben · zwei Finger: Größe und Drehung", "Arrastrá para mover · dos dedos: tamaño y giro"],
    "Cambiar foto de prueba": ["Change test photo", "Testfoto ändern", "Cambiar retrato de prueba"],
    "Foto de prueba": ["Test photo", "Testfoto", "Retrato de prueba"],
    "Es solo para ver cómo queda. El bot usa la foto de cada persona.": ["It's just to see how it looks. The bot uses each person's photo.", "Nur zum Anschauen. Der Bot benutzt das Foto der jeweiligen Person.", "Es solo para ver cómo queda. El barco usa el retrato de cada marinero."],
    "La de ejemplo": ["The sample one", "Das Beispielfoto", "La de ejemplo"],
    "Elegir del teléfono": ["Pick from phone", "Vom Handy wählen", "Elegir del teléfono"],
    "Vista previa real": ["Real preview", "Echte Vorschau", "Vista previa de verdad"],
    "Así lo manda el bot": ["This is how the bot sends it", "So schickt es der Bot", "Así lo dispara el barco"],
    "No se puede ahora": ["Not possible right now", "Gerade nicht möglich", "Ahora no se puede, marinero"],
    "Para la vista previa real el bot tiene que estar conectado. La de arriba igual muestra cómo va a quedar.": ["For the real preview the bot has to be connected. The one above already shows how it'll look.", "Für die echte Vorschau muss der Bot verbunden sein. Die obere zeigt trotzdem, wie es aussehen wird.", "Para la vista previa de verdad el barco tiene que estar navegando. La de arriba igual muestra cómo va a quedar."],
    "Todavía no hay nada encima de la foto. Agregá una imagen, un texto o un color.": ["Nothing on top of the photo yet. Add an image, text or a color.", "Noch nichts auf dem Foto. Füg ein Bild, einen Text oder eine Farbe hinzu.", "Todavía no hay nada encima del retrato. Agregá una imagen, un texto o un color."],
    "Poner más arriba": ["Move up", "Nach oben", "Subir al mástil"],
    "Poner más abajo": ["Move down", "Nach unten", "Bajar a la bodega"],
    "Quitar capa": ["Remove layer", "Ebene entfernen", "Tirar capa por la borda"],
    "¿Quitar esta capa?": ["Remove this layer?", "Diese Ebene entfernen?", "¿Tirar esta capa por la borda?"],
    "Llegaste al máximo de {0} capas.": ["You've reached the maximum of {0} layers.", "Du hast das Maximum von {0} Ebenen erreicht.", "Llegaste al máximo de {0} capas: el barco no carga más."],
    "Elegí la imagen para poner encima": ["Choose the image to put on top", "Wähl das Bild, das darüber soll", "Elegí la imagen para poner encima"],
    "Qué dice": ["What it says", "Was dasteht", "Qué dice"],
    "Después lo podés mover y cambiar de color.": ["You can move it and change its color afterwards.", "Danach kannst du ihn verschieben und die Farbe ändern.", "Después lo podés mover y cambiar de color."],
    "Capa elegida: {0}": ["Selected layer: {0}", "Gewählte Ebene: {0}", "Capa elegida: {0}"],
    "Opacidad": ["Opacity", "Deckkraft", "Opacidad"],
    "Posición: izquierda ↔ derecha": ["Position: left ↔ right", "Position: links ↔ rechts", "Posición: babor ↔ estribor"],
    "Posición: arriba ↕ abajo": ["Position: up ↕ down", "Position: oben ↕ unten", "Posición: mástil ↕ bodega"],
    "Girar": ["Rotate", "Drehen", "Girar el timón"],
    "Ancho": ["Width", "Breite", "Ancho"],
    "Alto": ["Height", "Höhe", "Alto"],
    "Tamaño": ["Size", "Größe", "Tamaño"],
    "Que cubra toda la foto": ["Cover the whole photo", "Ganzes Foto bedecken", "Que cubra todo el retrato"],
    "Estirar": ["Stretch", "Strecken", "Estirar"],
    "Elegir ancho y alto por separado (se puede deformar).": ["Set width and height separately (it may get distorted).", "Breite und Höhe getrennt wählen (kann sich verzerren).", "Elegir ancho y alto por separado (se puede deformar como vela con viento)."],
    "Espejo": ["Mirror", "Spiegeln", "Espejo"],
    "Darla vuelta de izquierda a derecha.": ["Flip it left to right.", "Von links nach rechts umdrehen.", "Darla vuelta de babor a estribor."],
    "Color de la letra": ["Text color", "Schriftfarbe", "Color de la letra"],
    "Color del borde": ["Outline color", "Randfarbe", "Color del borde"],
    "Tu texto": ["Your text", "Dein Text", "Tu texto"],
    "Podés usar varios renglones.": ["You can use several lines.", "Du kannst mehrere Zeilen benutzen.", "Podés usar varios renglones."],
    "Tamaño de letra": ["Text size", "Schriftgröße", "Tamaño de letra"],
    "Borde": ["Outline", "Rand", "Borde"],
    "Una línea alrededor de las letras para que se lean mejor.": ["A line around the letters so they're easier to read.", "Eine Linie um die Buchstaben, damit man sie besser lesen kann.", "Una línea alrededor de las letras para que se lean mejor desde lejos."],
    "Pinta toda la foto con un color. Con poca opacidad le da un tono.": ["Paints the whole photo with a color. With low opacity it gives it a tint.", "Färbt das ganze Foto ein. Mit wenig Deckkraft gibt es einen Farbton.", "Pinta todo el retrato con un color. Con poca opacidad le da un tono."],
    "Brillo": ["Brightness", "Helligkeit", "Brillo"],
    "Contraste": ["Contrast", "Kontrast", "Contraste"],
    "Colores (saturación)": ["Colors (saturation)", "Farben (Sättigung)", "Colores (saturación)"],
    "Tono": ["Hue", "Farbton", "Tono"],
    "Desenfoque": ["Blur", "Unschärfe", "Niebla"],
    "Blanco y negro": ["Black and white", "Schwarzweiß", "Blanco y negro"],
    "Sepia (foto vieja)": ["Sepia (old photo)", "Sepia (altes Foto)", "Sepia (mapa viejo)"],
    "Sepia": ["Sepia", "Sepia", "Sepia"],
    "Invertir colores": ["Invert colors", "Farben umkehren", "Dar vuelta los colores"],
    "Quitar filtros": ["Remove filters", "Filter entfernen", "Quitar filtros"],
    "Ese efecto ya no existe.": ["That effect no longer exists.", "Diesen Effekt gibt es nicht mehr.", "Ese efecto se fue a pique."],
    "Demasiadas versiones": ["Too many versions", "Zu viele Versionen", "Demasiadas versiones a bordo"],
    "Un efecto puede tener hasta 20 versiones. Borrá alguna vieja.": ["An effect can have up to 20 versions. Delete an old one.", "Ein Effekt kann bis zu 20 Versionen haben. Lösch eine alte.", "Un efecto puede tener hasta 20 versiones. Hundí alguna vieja."],
    "Guardada como versión nueva. Ahora los comandos usan esta.": ["Saved as a new version. Commands now use this one.", "Als neue Version gespeichert. Befehle benutzen jetzt diese.", "Guardada como versión nueva. Ahora las órdenes usan esta."],
    "Efecto guardado": ["Effect saved", "Effekt gespeichert", "¡Efecto guardado en el cofre!"],
    "Guardar como versión nueva": ["Save as new version", "Als neue Version speichern", "Guardar como versión nueva"],
    "Primero hay que guardar": ["You need to save first", "Zuerst speichern", "Primero hay que guardar en el cofre"],
    "Guardo el efecto y después creamos el comando.": ["I'll save the effect and then we'll create the command.", "Ich speichere den Effekt, dann erstellen wir den Befehl.", "Guardo el efecto y después fabricamos la orden."],
    "Le pone el efecto «{0}» a una foto.": ["Applies the “{0}” effect to a photo.", "Legt den Effekt „{0}“ auf ein Foto.", "Le pone el efecto «{0}» a un retrato."],
    "Crear un comando con este efecto": ["Create a command with this effect", "Befehl mit diesem Effekt erstellen", "Crear una orden con este efecto"],
    "Nombre del efecto": ["Effect name", "Name des Effekts", "Nombre del efecto"],
    "Cambiar el nombre del efecto": ["Rename the effect", "Effekt umbenennen", "Rebautizar el efecto"],
    "Este efecto se está usando": ["This effect is in use", "Dieser Effekt wird benutzt", "Este efecto está en servicio"],
    "Primero cambiá de efecto o borrá estos comandos:": ["First switch to another effect or delete these commands:", "Wechsle zuerst den Effekt oder lösch diese Befehle:", "Primero cambiá de efecto o hundí estas órdenes:"],
    "¿Borrar el efecto «{0}»?": ["Delete the “{0}” effect?", "Effekt „{0}“ löschen?", "¿Hundir el efecto «{0}»?"],
    "Se borran todas sus versiones. No se puede deshacer.": ["All its versions are deleted. This can't be undone.", "Alle Versionen werden gelöscht. Das kann nicht rückgängig gemacht werden.", "Se hunden todas sus versiones. No hay vuelta atrás."],
    "Efecto borrado": ["Effect deleted", "Effekt gelöscht", "Efecto hundido"],
    "Borrar efecto": ["Delete effect", "Effekt löschen", "Hundir efecto"],
    "Capas": ["Layers", "Ebenen", "Capas"],
    "Lo que va encima de la foto. Las de más arriba en la lista quedan encima. Tocá una para cambiarla.": ["What goes on top of the photo. Layers higher in the list sit on top. Tap one to change it.", "Was auf dem Foto liegt. Weiter oben in der Liste liegt oben. Tipp auf eine, um sie zu ändern.", "Lo que va encima del retrato. Las de más arriba en la lista quedan encima. Tocá una para cambiarla."],
    "Filtros de la foto": ["Photo filters", "Fotofilter", "Filtros del retrato"],
    "Cambian la foto de abajo, no las capas.": ["They change the photo underneath, not the layers.", "Sie ändern das Foto darunter, nicht die Ebenen.", "Cambian el retrato de abajo, no las capas."],

    // avanzado: consola de Termux (consola.js)
    "Avanzado": ["Advanced", "Erweitert", "Sala de máquinas"],
    "Consola de Termux": ["Termux console", "Termux-Konsole", "La consola de la bodega"],
    "Terminal completa": ["Full terminal", "Volles Terminal", "Terminal entera"],
    "Abrir la terminal completa": ["Open the full terminal", "Volles Terminal öffnen", "Abrir la terminal entera"],
    "No se pudo abrir la terminal.": ["Couldn't open the terminal.", "Das Terminal ließ sich nicht öffnen.", "La terminal no quiso abrir, ¡arrr!"],
    "Esto es la consola de Termux: los comandos corren de verdad. Cuidado con rm.": ["This is the Termux console: commands really run. Careful with rm.", "Das ist die Termux-Konsole: Befehle laufen wirklich. Vorsicht mit rm.", "Esta es la consola de Termux: los comandos corren de verdad. Ojo con rm, que hunde el barco."],
    "Mensajes de la consola": ["Console messages", "Konsolennachrichten", "Mensajes de la consola"],
    "Atajos": ["Shortcuts", "Abkürzungen", "Atajos del mapa"],
    "Registro del bot": ["Bot log", "Bot-Protokoll", "Bitácora del barco"],
    "Escribí un comando…": ["Type a command…", "Befehl eingeben…", "Escribí una orden…"],
    "Comando": ["Command", "Befehl", "Orden"],
    "Comando anterior": ["Previous command", "Vorheriger Befehl", "Orden anterior"],
    "Comando siguiente": ["Next command", "Nächster Befehl", "Orden siguiente"],
    "Correr": ["Run", "Ausführen", "¡Zarpar!"],
    "Corriendo…": ["Running…", "Läuft…", "Navegando…"],
    "Cancelando…": ["Cancelling…", "Wird abgebrochen…", "Arriando velas…"],
    "Cancelado.": ["Cancelled.", "Abgebrochen.", "Cancelado, grumete."],
    "No contestó: lo doy por cancelado.": ["No answer: treating it as cancelled.", "Keine Antwort: gilt als abgebrochen.", "No contestó: lo doy por hundido."],
    "(sin salida)": ["(no output)", "(keine Ausgabe)", "(ni un grito)"],
    "La salida era muy larga: se muestran los primeros 200 KB.": ["The output was very long: showing the first 200 KB.", "Die Ausgabe war sehr lang: die ersten 200 KB werden angezeigt.", "La salida era más larga que la cola de un kraken: se ven los primeros 200 KB."],
    "Se cortó: tardó más de {0} s.": ["Stopped: it took more than {0} s.", "Abgebrochen: hat länger als {0} s gedauert.", "Se cortó: tardó más de {0} s."],
    "Código de salida": ["Exit code", "Exit-Code", "Código de salida"],
    "Copiar": ["Copy", "Kopieren", "Copiar"],
    "Copiar la salida": ["Copy the output", "Ausgabe kopieren", "Copiar la salida"],
    "Copiado": ["Copied", "Kopiert", "¡Copiado!"],
    "No se pudo copiar": ["Couldn't copy", "Kopieren fehlgeschlagen", "No se pudo copiar"],
    "Escribí un comando y tocá Correr. Por ejemplo: ls": ["Type a command and tap Run. For example: ls", "Gib einen Befehl ein und tippe auf Ausführen. Zum Beispiel: ls", "Escribí una orden y tocá ¡Zarpar! Por ejemplo: ls"],
    "Escribí un comando.": ["Type a command.", "Gib einen Befehl ein.", "Escribí una orden, marinero."],
    "Consola: {0}": ["Console: {0}", "Konsole: {0}", "Consola de la bodega: {0}"], // historial (lo anota el guardián)
    "El comando es demasiado largo.": ["The command is too long.", "Der Befehl ist zu lang.", "La orden es más larga que un sermón."],
    // ---- catálogo del bot (termux/bot/config.js) y datos de fábrica ----
    "Stickers de fotos": ["Photo stickers", "Foto-Sticker", "Stickers de retratos"],
    "Convierte fotos en stickers (/s).": ["Turns photos into stickers (/s).", "Macht aus Fotos Sticker (/s).", "Convierte retratos en stickers (/s)."],
    "Stickers de videos": ["Video stickers", "Video-Sticker", "Stickers de videos"],
    "Convierte videos y GIF en stickers con movimiento (/s).": ["Turns videos and GIFs into moving stickers (/s).", "Macht aus Videos und GIFs bewegte Sticker (/s).", "Convierte videos y GIF en stickers que se mueven como olas (/s)."],
    "Stickers con sonido": ["Stickers with sound", "Sticker mit Ton", "Stickers con sonido"],
    "Stickers animados con el audio del video (/sa).": ["Animated stickers with the video's audio (/sa).", "Animierte Sticker mit dem Ton des Videos (/sa).", "Stickers animados con el audio del video (/sa)."],
    "Stickers de texto": ["Text stickers", "Text-Sticker", "Stickers de texto"],
    "Stickers con lo que escribas (/s hola).": ["Stickers with whatever you type (/s hola).", "Sticker mit deinem Text (/s hola).", "Stickers con lo que escribas (/s ahoy)."],
    "Música y videos": ["Music and videos", "Musik und Videos", "Música y videos"],
    "Bajar de YouTube, Instagram, TikTok y otras páginas.": ["Download from YouTube, Instagram, TikTok and other sites.", "Von YouTube, Instagram, TikTok und anderen Seiten herunterladen.", "Saquear de YouTube, Instagram, TikTok y otros puertos."],
    "Buscador BF": ["BF search", "BF-Suche", "Catalejo BF"],
    "Buscar imágenes y GIF en internet (/bf y /gif).": ["Search for images and GIFs online (/bf and /gif).", "Bilder und GIFs im Internet suchen (/bf und /gif).", "Buscar imágenes y GIF en los siete mares (/bf y /gif)."],
    "Fotos de perfil": ["Profile pictures", "Profilbilder", "Retratos de perfil"],
    "Ver la foto de perfil de alguien (/foto).": ["See someone's profile picture (/foto).", "Das Profilbild von jemandem ansehen (/foto).", "Ver el retrato de perfil de alguien (/foto)."],
    "Juegos y economía": ["Games and economy", "Spiele und Wirtschaft", "Juegos y doblones"],
    "Monedas, ruleta, robar, ranking... (solo en grupos).": ["Coins, roulette, stealing, rankings... (groups only).", "Münzen, Roulette, Klauen, Rangliste... (nur in Gruppen).", "Monedas, ruleta, saqueos, ranking... (solo en grupos)."],
    "Interacciones con GIF": ["GIF interactions", "GIF-Interaktionen", "Interacciones con GIF"],
    "Abrazar, saludar, golpear... a alguien con un GIF.": ["Hug, wave at, punch... someone with a GIF.", "Jemanden mit einem GIF umarmen, grüßen, hauen...", "Abrazar, saludar, darle un garrotazo... a alguien con un GIF."],
    "Efectos de fotos": ["Photo effects", "Foto-Effekte", "Efectos de retratos"],
    "Comandos que le ponen un efecto a una foto (como /gey).": ["Commands that add an effect to a photo (like /gey).", "Befehle, die ein Foto mit einem Effekt versehen (wie /gey).", "Órdenes que le ponen un efecto a un retrato (como /gey)."],
    "Comandos propios": ["Your own commands", "Eigene Befehle", "Órdenes propias"],
    "Los comandos de respuesta que creaste vos.": ["The reply commands you created.", "Die Antwort-Befehle, die du erstellt hast.", "Las órdenes de respuesta que fabricaste vos."],
    "Contestar solo cuando alguien escribe ciertas palabras.": ["Reply automatically when someone types certain words.", "Automatisch antworten, wenn jemand bestimmte Wörter schreibt.", "Contestar solito cuando alguien escribe ciertas palabras."],
    "Mostrar todos los comandos.": ["Show all commands.", "Alle Befehle anzeigen.", "Mostrar todas las órdenes."],
    "Administrar el bot desde WhatsApp (dueño y administradores).": ["Manage the bot from WhatsApp (owner and admins).", "Den Bot über WhatsApp verwalten (Besitzer und Admins).", "Llevar el timón desde WhatsApp (capitán y oficiales)."],
    "Hacer un sticker con la foto, el video o el texto.": ["Make a sticker from the photo, video or text.", "Einen Sticker aus Foto, Video oder Text machen.", "Hacer un sticker con el retrato, el video o el texto."],
    "Sticker animado de hasta 12 s con el audio del video.": ["Animated sticker of up to 12 s with the video's audio.", "Animierter Sticker bis 12 s mit dem Ton des Videos.", "Sticker animado de hasta 12 s con el audio del video."],
    "Buscar una canción y recibirla como audio.": ["Search for a song and get it as audio.", "Ein Lied suchen und als Audio bekommen.", "Buscar una saloma y recibirla como audio."],
    "Bajar solo el audio de un video de YouTube.": ["Download just the audio of a YouTube video.", "Nur den Ton eines YouTube-Videos herunterladen.", "Saquear solo el audio de un video de YouTube."],
    "Bajar un video de YouTube.": ["Download a YouTube video.", "Ein YouTube-Video herunterladen.", "Saquear un video de YouTube."],
    "Bajar el video de Instagram, TikTok u otra página.": ["Download a video from Instagram, TikTok or another site.", "Ein Video von Instagram, TikTok oder einer anderen Seite herunterladen.", "Saquear el video de Instagram, TikTok u otro puerto."],
    "Buscar una imagen. «/bf otra» manda otra de la última búsqueda.": ["Search for an image. “/bf otra” sends another one from the last search.", "Ein Bild suchen. „/bf otra“ schickt ein weiteres aus der letzten Suche.", "Buscar una imagen. «/bf otra» manda otra de la última búsqueda."],
    "Buscar un GIF.": ["Search for a GIF.", "Ein GIF suchen.", "Buscar un GIF."],
    "Ver la foto de perfil de alguien.": ["See someone's profile picture.", "Das Profilbild von jemandem ansehen.", "Ver el retrato de perfil de alguien."],
    "Los comandos de monedas y juegos (ver /ayuda).": ["The coin and game commands (see /ayuda).", "Die Münz- und Spielbefehle (siehe /ayuda).", "Las órdenes de doblones y juegos (ver /ayuda)."],
    "<foto, video o texto>": ["<photo, video or text>", "<Foto, Video oder Text>", "<retrato, video o texto>"],
    "<video con sonido>": ["<video with sound>", "<Video mit Ton>", "<video con sonido>"],
    "[canción]": ["[song]", "[Lied]", "[saloma]"],
    "[nombre o enlace]": ["[name or link]", "[Name oder Link]", "[nombre o enlace]"],
    "[enlace]": ["[link]", "[Link]", "[enlace]"],
    "[foto|gif|dibujo|png] [búsqueda]": ["[foto|gif|dibujo|png] [search]", "[foto|gif|dibujo|png] [Suche]", "[foto|gif|dibujo|png] [búsqueda]"],
    "[búsqueda]": ["[search]", "[Suche]", "[búsqueda]"],
    "<@mención>": ["<@mention>", "<@Erwähnung>", "<@mención>"],
    "Pausar y encender el bot": ["Pause and turn on the bot", "Bot pausieren und einschalten", "Poner al pairo y zarpar con el barco"],
    "Prender y apagar módulos": ["Turn modules on and off", "Module ein- und ausschalten", "Izar y arriar partes del barco"],
    "Prender y apagar comandos": ["Turn commands on and off", "Befehle ein- und ausschalten", "Izar y arriar órdenes"],
    "Manejar el bot en los grupos": ["Manage the bot in groups", "Den Bot in Gruppen steuern", "Llevar el timón en los grupos"],
    "Bloquear y desbloquear personas": ["Block and unblock people", "Personen sperren und entsperren", "Encerrar y liberar marineros"],
    "Solo el dueño": ["Owner only", "Nur der Besitzer", "Solo el capitán"],
    "Fotos": ["Photos", "Fotos", "Retratos"],
    "GIF": ["GIF", "GIF", "GIF"],
    "Dibujos": ["Drawings", "Zeichnungen", "Dibujos"],
    "Sin fondo (PNG)": ["No background (PNG)", "Ohne Hintergrund (PNG)", "Sin fondo (PNG)"],
    "Para pintar": ["Coloring pages", "Zum Ausmalen", "Para pintar"],
    "Sin filtro": ["No filter", "Kein Filter", "Sin filtro"],
    "Moderado": ["Moderate", "Mittel", "Moderado"],
    "Estricto": ["Strict", "Streng", "Estricto"],
    "Otros": ["Other", "Sonstiges", "Otros"],
    "Diversión": ["Fun", "Spaß", "Jolgorio"],
    "Arcoíris": ["Rainbow", "Regenbogen", "Arcoíris"],
    "Original": ["Original", "Original", "Original"],
    "Igual que /foto, pero con la bandera arcoíris encima.": ["Like /foto, but with the rainbow flag on top.", "Wie /foto, aber mit der Regenbogenflagge darüber.", "Igual que /foto, pero con la bandera arcoíris izada encima."],
    "Eliminar a alguien en una batalla ficticia.": ["Defeat someone in a pretend battle.", "Jemanden in einem Spielkampf besiegen.", "Mandar a alguien al fondo del mar en una batalla de mentira."],
    "Darle un abrazo a alguien.": ["Give someone a hug.", "Jemanden umarmen.", "Darle un abrazo de oso marino a alguien."],
    "Darle un beso a alguien.": ["Give someone a kiss.", "Jemandem einen Kuss geben.", "Darle un beso a alguien."],
    "Golpear a alguien (de mentira).": ["Punch someone (just pretend).", "Jemanden hauen (nur zum Spaß).", "Darle un garrotazo a alguien (de mentira)."],
    "Saludar a alguien.": ["Wave at someone.", "Jemanden grüßen.", "Saludar a alguien con el sombrero."],
    "Acariciarle la cabeza a alguien.": ["Pat someone on the head.", "Jemandem den Kopf streicheln.", "Acariciarle la cabeza a alguien."],
    "Salir corriendo de alguien.": ["Run away from someone.", "Vor jemandem weglaufen.", "Huir de alguien a toda vela."],
    "Felicitar a alguien.": ["Congratulate someone.", "Jemandem gratulieren.", "Felicitar a alguien con un cañonazo."],

    // ---- mensajes del guardián y del simulador ----
    "Escribí el número completo con el código de país, solo números. Ejemplo: 5493881234567": ["Write the full number with the country code, digits only. Example: 5493881234567", "Schreib die ganze Nummer mit Ländervorwahl, nur Ziffern. Beispiel: 5493881234567", "Escribí el número completo con el código de país, solo números. Ejemplo: 5493881234567"],
    "Ya está vinculado. Para cambiar de número, primero cerrá la sesión.": ["It's already linked. To change the number, log out first.", "Ist schon verknüpft. Um die Nummer zu ändern, melde dich zuerst ab.", "Ya está amarrado. Para cambiar de número, primero soltá las amarras."],
    "Falta la configuración.": ["The settings are missing.", "Die Einstellungen fehlen.", "Falta la carta de navegación."],
    "Alguien cambió algo desde WhatsApp mientras editabas. Ya cargué lo último: revisalo y guardá de nuevo.": ["Someone changed something from WhatsApp while you were editing. The latest version is loaded: check it and save again.", "Jemand hat während deiner Bearbeitung etwas über WhatsApp geändert. Das Neueste ist geladen: prüf es und speichere nochmal.", "Alguien movió el timón desde WhatsApp mientras editabas. Ya cargué lo último: revisalo y guardá de nuevo."],
    "Esa imagen ya no está.": ["That image is gone.", "Das Bild ist nicht mehr da.", "Esa imagen se la llevó la marea."],
    "No llegó la imagen.": ["The image didn't arrive.", "Das Bild ist nicht angekommen.", "La imagen no llegó a puerto."],
    "El archivo es muy pesado (máximo 5 MB).": ["The file is too big (max 5 MB).", "Die Datei ist zu groß (höchstens 5 MB).", "El archivo pesa como un ancla (máximo 5 MB)."],
    "Eso no es algo que el bot entienda (PNG, JPG, GIF, WEBP o un video MP4/WEBM).": ["That's not something the bot understands (PNG, JPG, GIF, WEBP or an MP4/WEBM video).", "Das versteht der Bot nicht (PNG, JPG, GIF, WEBP oder ein MP4/WEBM-Video).", "Eso el barco no lo entiende (PNG, JPG, GIF, WEBP o un video MP4/WEBM)."],
    "Las imágenes que vienen con el bot no se pueden borrar.": ["Images that come with the bot can't be deleted.", "Bilder, die zum Bot gehören, können nicht gelöscht werden.", "Las imágenes que vienen con el barco no se pueden hundir."],
    "No se puede borrar: la usa {0}. Sacala de ahí primero.": ["Can't delete it: {0} uses it. Remove it from there first.", "Kann nicht gelöscht werden: {0} benutzt es. Nimm es dort zuerst raus.", "No se puede hundir: la usa {0}. Sacala de ahí primero."],
    "El bot tiene que estar conectado a WhatsApp para esto.": ["The bot has to be connected to WhatsApp for this.", "Dafür muss der Bot mit WhatsApp verbunden sein.", "Para esto el barco tiene que estar navegando en WhatsApp."],
    "Pedido demasiado grande.": ["Request too large.", "Anfrage zu groß.", "Pedido demasiado grande para la bodega."],
    "El pedido no se entiende.": ["The request doesn't make sense.", "Die Anfrage ist unverständlich.", "El pedido no se entiende, parece escrito por un loro."],
    "Solo se acepta desde este teléfono.": ["Only accepted from this phone.", "Nur von diesem Handy aus erlaubt.", "Solo se acepta desde este teléfono."],
    "Pedido no permitido.": ["Request not allowed.", "Anfrage nicht erlaubt.", "Pedido no permitido a bordo."],
    "Clave incorrecta.": ["Wrong key.", "Falscher Schlüssel.", "Contraseña pirata incorrecta."],
    "Eso no existe.": ["That doesn't exist.", "Das gibt es nicht.", "Eso no existe ni en los mapas."],
    "No existe.": ["Doesn't exist.", "Gibt es nicht.", "No existe."],
    "El guardián tuvo un problema. Mirá Termux para ver el detalle.": ["The guardian had a problem. Check Termux for details.", "Der Wächter hatte ein Problem. Schau in Termux nach den Details.", "El vigía tuvo un problema. Mirá Termux para ver el detalle."],
    "El bot se cierra apenas arranca. Apagalo y encendelo; si sigue, hay que revisar la instalación.": ["The bot closes as soon as it starts. Turn it off and on; if it keeps happening, the installation needs checking.", "Der Bot schließt sich direkt nach dem Start. Schalte ihn aus und wieder ein; wenn das bleibt, muss die Installation geprüft werden.", "El barco se hunde apenas zarpa. Arrialo e izalo de nuevo; si sigue, hay que revisar el casco (la instalación)."],
    "Se cambió algo desde WhatsApp mientras editabas. Ya cargué lo nuevo.": ["Something was changed from WhatsApp while you were editing. The new version is loaded.", "Während du bearbeitet hast, wurde über WhatsApp etwas geändert. Das Neue ist geladen.", "Alguien movió algo desde WhatsApp mientras editabas. Ya subí lo nuevo a bordo."],
    "Hay cosas para corregir:": ["Some things need fixing:", "Einiges muss korrigiert werden:", "Hay que remendar estas cosas:"],
    "La imagen es demasiado pesada.": ["The image is too big.", "Das Bild ist zu groß.", "La imagen pesa más que un cañón."],
    "Eso no es una imagen.": ["That's not an image.", "Das ist kein Bild.", "Eso no es una imagen, es un pescado."],
    "Esa imagen la usa un comando, un efecto o una respuesta. Primero sacala de ahí.": ["That image is used by a command, an effect or a reply. Remove it from there first.", "Das Bild wird von einem Befehl, Effekt oder einer Antwort benutzt. Nimm es dort zuerst raus.", "Esa imagen la usa una orden, un efecto o una respuesta. Primero sacala de ahí."],
    "El bot no está conectado.": ["The bot isn't connected.", "Der Bot ist nicht verbunden.", "El barco no está navegando."],
    // problemas que revisa el bot antes de guardar (termux/bot/config.js)
    "La configuración llegó vacía o dañada.": ["The settings arrived empty or damaged.", "Die Einstellungen kamen leer oder beschädigt an.", "La carta de navegación llegó vacía o mojada."],
    "El alias «{0}» de /{1} no sirve: usá letras, números o guiones, sin espacios.": ["The alias “{0}” for /{1} isn't valid: use letters, numbers or hyphens, no spaces.", "Der Alias „{0}“ von /{1} geht nicht: nimm Buchstaben, Zahlen oder Bindestriche, ohne Leerzeichen.", "El alias «{0}» de /{1} no sirve: usá letras, números o guiones, sin espacios."],
    "El alias /{0} ya lo usa {1}.": ["The alias /{0} is already used by {1}.", "Der Alias /{0} wird schon von {1} benutzt.", "El alias /{0} ya lo usa {1}."],
    "El nombre «{0}» no sirve para un comando: usá letras, números o guiones, sin espacios (hasta 24).": ["The name “{0}” isn't valid for a command: use letters, numbers or hyphens, no spaces (up to 24).", "Der Name „{0}“ geht nicht für einen Befehl: nimm Buchstaben, Zahlen oder Bindestriche, ohne Leerzeichen (höchstens 24).", "El nombre «{0}» no sirve para una orden: usá letras, números o guiones, sin espacios (hasta 24)."],
    "El nombre /{0} ya lo usa {1}.": ["The name /{0} is already used by {1}.", "Der Name /{0} wird schon von {1} benutzt.", "El nombre /{0} ya lo usa {1}."],
    "El alias «{0}» de /{1} no sirve.": ["The alias “{0}” for /{1} isn't valid.", "Der Alias „{0}“ von /{1} geht nicht.", "El alias «{0}» de /{1} no sirve."],
    "El alias /{0} de /{1} ya lo usa {2}.": ["The alias /{0} for /{1} is already used by {2}.", "Der Alias /{0} von /{1} wird schon von {2} benutzt.", "El alias /{0} de /{1} ya lo usa {2}."],
    "/{0} no tiene ni mensaje ni imagen para responder.": ["/{0} has neither a message nor an image to reply with.", "/{0} hat weder Nachricht noch Bild zum Antworten.", "/{0} no tiene ni mensaje ni imagen para responder."],
    "/{0} es un efecto pero no tiene plantilla elegida.": ["/{0} is an effect but has no template chosen.", "/{0} ist ein Effekt, aber ohne gewählte Vorlage.", "/{0} es un efecto pero no tiene receta elegida."],
    "/{0} usa una plantilla que ya no existe.": ["/{0} uses a template that no longer exists.", "/{0} benutzt eine Vorlage, die es nicht mehr gibt.", "/{0} usa una receta que se fue a pique."],
    "/{0} usa una foto fija pero no tiene foto elegida.": ["/{0} uses a fixed photo but none is chosen.", "/{0} benutzt ein festes Foto, aber keins ist gewählt.", "/{0} usa un retrato fijo pero no tiene retrato elegido."],
    "/{0} necesita al menos una frase (por ejemplo: {autor} abrazó a {objetivo}).": ["/{0} needs at least one phrase (for example: {autor} hugged {objetivo}).", "/{0} braucht mindestens einen Satz (zum Beispiel: {autor} hat {objetivo} umarmt).", "/{0} necesita al menos una frase (por ejemplo: {autor} abrazó a {objetivo})."],
    "«{0}»: elegí al menos una persona.": ["“{0}”: choose at least one person.", "„{0}“: wähl mindestens eine Person.", "«{0}»: elegí al menos un marinero."],
    "«{0}»: escribí al menos una palabra que la active.": ["“{0}”: write at least one word that triggers it.", "„{0}“: schreib mindestens ein Wort, das sie auslöst.", "«{0}»: escribí al menos una palabra que la dispare."],
    "«{0}»: falta qué responder (un mensaje o una imagen).": ["“{0}”: missing what to reply (a message or an image).", "„{0}“: es fehlt die Antwort (eine Nachricht oder ein Bild).", "«{0}»: falta qué responder (un mensaje o una imagen)."],
    "El número «{0}» no se entiende. Escribilo completo, con el código de país.": ["The number “{0}” doesn't make sense. Write it in full, with the country code.", "Die Nummer „{0}“ ist unverständlich. Schreib sie vollständig mit Ländervorwahl.", "El número «{0}» no se entiende. Escribilo completo, con el código de país."],
    "El número del administrador «{0}» no se entiende.": ["The admin number “{0}” doesn't make sense.", "Die Admin-Nummer „{0}“ ist unverständlich.", "El número del oficial «{0}» no se entiende."],
    "El horario tiene que estar escrito así: 08:00.": ["Times have to be written like this: 08:00.", "Die Zeit muss so geschrieben werden: 08:00.", "El horario tiene que estar escrito así: 08:00."],
    "Elegí al menos un día del horario.": ["Choose at least one day for the hours.", "Wähl mindestens einen Tag für die Zeiten.", "Elegí al menos un día de navegación."],
    "un comando del bot": ["a built-in command", "einem Befehl des Bots", "una orden del barco"],
    "el comando /{0}": ["the command /{0}", "dem Befehl /{0}", "la orden /{0}"],
    "una respuesta automática": ["an auto reply", "eine automatische Antwort", "una respuesta automática"],
    // bitácora (textos fijos que anota el guardián)
    "Conectado a WhatsApp.": ["Connected to WhatsApp.", "Mit WhatsApp verbunden.", "Navegando en WhatsApp."],
    "Reconectando con WhatsApp.": ["Reconnecting to WhatsApp.", "Verbinde neu mit WhatsApp.", "Volviendo a soltar amarras con WhatsApp."],
    "WhatsApp sin vincular.": ["WhatsApp not linked.", "WhatsApp nicht verknüpft.", "WhatsApp sin amarrar."],
    "WhatsApp cerró la sesión.": ["WhatsApp logged out.", "WhatsApp hat die Sitzung beendet.", "WhatsApp nos cortó las amarras."],
    "El bot tiene un problema.": ["The bot has a problem.", "Der Bot hat ein Problem.", "El barco tiene una vía de agua."],
    "Se volvió a la configuración de fábrica desde la boticaria.": ["Factory settings restored from the Boticaria app.", "Werkseinstellungen über die Boticaria-App wiederhergestellt.", "El barco volvió a como salió del astillero desde la boticaria."],
    "Se borró el historial desde la boticaria.": ["History deleted from the Boticaria app.", "Verlauf über die Boticaria-App gelöscht.", "La bitácora se tiró al mar desde la boticaria."],
    "Cambio desde WhatsApp.": ["Change from WhatsApp.", "Änderung über WhatsApp.", "Cambio desde WhatsApp."],
    "Cambios desde la boticaria: {0}.": ["Changes from the Boticaria app: {0}.", "Änderungen über die Boticaria-App: {0}.", "Cambios desde la boticaria: {0}."],
    "Cambios desde el panel: {0}": ["Changes from the panel: {0}", "Änderungen über die Steuerung: {0}", "Cambios desde el timón: {0}"],
    "ajustes generales": ["general settings", "allgemeine Einstellungen", "aparejos generales"],
    "personas": ["people", "Personen", "tripulación"],
    "grupos": ["groups", "Gruppen", "grupos"],
    "módulos": ["modules", "Module", "partes del barco"],
    "comandos": ["commands", "Befehle", "órdenes"],
    "comandos del bot": ["built-in commands", "Befehle des Bots", "órdenes del barco"],
    "comandos propios": ["own commands", "eigene Befehle", "órdenes propias"],
    "efectos": ["effects", "Effekte", "efectos"],
    "respuestas automáticas": ["auto replies", "automatische Antworten", "respuestas automáticas"],
    "buscador": ["search", "Suche", "catalejo"],
    "historial": ["history", "Verlauf", "bitácora"],

    // ---- etiquetas de los GIF de reserva (en inglés se muestra solo la palabra original) ----
    "abrazo": ["hug", "Umarmung", "abrazo de oso marino"], "beso": ["kiss", "Kuss", "beso"], "besito": ["peck", "Küsschen", "besito"],
    "cachetada": ["slap", "Ohrfeige", "cachetada"], "piña": ["punch", "Faustschlag", "garrotazo"], "patada": ["kick", "Tritt", "patada"],
    "caricia": ["pat", "Streicheln", "caricia"], "saludo": ["wave", "Winken", "saludo con sombrero"], "correr": ["run", "Rennen", "huir a toda vela"],
    "aplauso": ["clap", "Klatschen", "aplauso"], "disparo": ["shoot", "Schuss", "cañonazo"], "llorar": ["cry", "Weinen", "llorar"],
    "bailar": ["dance", "Tanzen", "bailar en cubierta"], "feliz": ["happy", "glücklich", "feliz"], "reír": ["laugh", "Lachen", "reír a carcajadas"],
    "morder": ["bite", "Beißen", "morder"], "acurrucar": ["cuddle", "Kuscheln", "acurrucar"], "chocar los cinco": ["high five", "Abklatschen", "chocar los cinco"],
    "de la mano": ["hold hands", "Händchenhalten", "de la mano"], "pinchar": ["poke", "Anstupsen", "pinchar"], "sonrojarse": ["blush", "Erröten", "sonrojarse"],
    "sonreír": ["smile", "Lächeln", "sonreír"], "dormir": ["sleep", "Schlafen", "dormir en la hamaca"], "enojado": ["angry", "wütend", "furioso como tormenta"],
    "coscorrón": ["bonk", "Kopfnuss", "coscorrón"], "cosquillas": ["tickle", "Kitzeln", "cosquillas"], "dar de comer": ["feed", "Füttern", "dar de comer"],
    "pulgar arriba": ["thumbs up", "Daumen hoch", "pulgar arriba"], "revolear": ["yeet", "Wegschleudern", "tirar por la borda"], "guiñar": ["wink", "Zwinkern", "guiñar el ojo sano"],
    "mirar fijo": ["stare", "Anstarren", "mirar fijo"], "pensar": ["think", "Nachdenken", "pensar"], "no sé": ["shrug", "Schulterzucken", "no sé"],
    "mano en la cara": ["facepalm", "Facepalm", "garfio en la cara"], "saludo militar": ["salute", "Salutieren", "saludo al capitán"], "aburrido": ["bored", "gelangweilt", "aburrido"],
    "confundido": ["confused", "verwirrt", "confundido"], "decir que sí": ["nod", "Nicken", "decir que sí"], "decir que no": ["nope", "Kopfschütteln", "decir que no"],
    "puchero": ["pout", "Schmollen", "puchero"], "canchero": ["smug", "selbstgefällig", "canchero"], "bostezo": ["yawn", "Gähnen", "bostezo"],
    "llevar en brazos": ["carry", "Tragen", "llevar en brazos"], "dar la mano": ["handshake", "Händeschütteln", "dar la mano"], "tirar un beso": ["blow a kiss", "Kusshand", "tirar un beso"],
    "sorprendido": ["shocked", "schockiert", "sorprendido"], "tonto": ["baka", "Dummkopf", "tonto"], "girar": ["spin", "Drehen", "girar"],
    "dar vuelta la mesa": ["table flip", "Tisch umwerfen", "dar vuelta la mesa"], "espiar": ["lurk", "Lauern", "espiar con catalejo"], "comer": ["nom", "Essen", "comer"],
    "tomar": ["sip", "Schlürfen", "tomar un trago de ron"], "risita": ["teehee", "Kichern", "risita"], "mover la cola": ["wag", "Schwanzwedeln", "mover la cola"],
    "sacar la lengua": ["bleh", "Zunge rausstrecken", "sacar la lengua"], "regazo": ["lap pillow", "Schoßkissen", "regazo"], "contra la pared": ["kabedon", "Kabedon", "contra la pared"],
    "miau": ["nya", "Miau", "miau"], "sacudir": ["shake", "Schütteln", "sacudir"],

    // estilo neón: etiquetas de estado, inicio y editor de comandos
    "APAGADO": ["OFF", "AUS", "EN PUERTO"],
    "ACTIVO": ["ACTIVE", "AKTIV", "A TODA VELA"],
    "PAUSADO": ["PAUSED", "PAUSIERT", "ANCLADO"],
    "FALTA VINCULAR": ["NOT LINKED", "NICHT VERKNÜPFT", "SIN AMARRAR"],
    "PROBLEMA": ["PROBLEM", "PROBLEM", "¡TORMENTA!"],
    "CONECTANDO": ["CONNECTING", "VERBINDET", "ZARPANDO"],
    "1. ¿Qué nombre tendrá?": ["1. What will it be called?", "1. Wie soll er heißen?", "1. ¿Cómo se llamará este grito?"],
    "2. ¿Qué pasa cuando alguien lo usa?": ["2. What happens when someone uses it?", "2. Was passiert, wenn ihn jemand benutzt?", "2. ¿Qué pasa cuando un marinero lo grita?"],
    "3. Permisos y grupos": ["3. Permissions and groups", "3. Berechtigungen und Gruppen", "3. Rangos y tripulaciones"],
    "4. Otras formas de escribirlo": ["4. Other ways to type it", "4. Andere Schreibweisen", "4. Otras formas de gritarlo"],
    "Vista previa": ["Preview", "Vorschau", "Catalejo"],
    "Así se ve en el chat": ["This is how it looks in the chat", "So sieht es im Chat aus", "Así se ve en cubierta"],
    "vos": ["you", "du", "vos"],
    "alguien": ["someone", "jemand", "un marinero"],
    "(manda la imagen elegida)": ["(sends the chosen image)", "(schickt das gewählte Bild)", "(manda el retrato elegido)"],
    "(manda la foto con el efecto, como sticker)": ["(sends the photo with the effect, as a sticker)", "(schickt das Foto mit dem Effekt als Sticker)", "(manda el retrato con el hechizo, como sticker)"],
    "(manda la foto con el efecto)": ["(sends the photo with the effect)", "(schickt das Foto mit dem Effekt)", "(manda el retrato con el hechizo)"],
    "Manejar el bot": ["Run the bot", "Bot steuern", "Al timón"],
    "Contenido": ["Content", "Inhalte", "Bodega"],
    "Sistema": ["System", "System", "Sala de máquinas"],

    // conversiones, grupo y Mica
    "Conversiones": ["Conversions", "Umwandlungen", "Alquimia"],
    "Pasar un sticker a imagen (/imagen) y un video a mensaje circular (/circular).": ["Turn a sticker into an image (/imagen) and a video into a round video message (/circular).", "Einen Sticker in ein Bild (/imagen) und ein Video in eine runde Videonachricht (/circular) umwandeln.", "Pasar un sticker a retrato (/imagen) y un video a catalejo redondo (/circular)."],
    "Administrar grupos": ["Group admin", "Gruppen verwalten", "Mandar en la cubierta"],
    "Sacar gente del grupo (/kill) y aceptar solicitudes (/admitir). Solo los admins del grupo.": ["Remove people from the group (/kill) and accept join requests (/admitir). Group admins only.", "Leute aus der Gruppe entfernen (/kill) und Beitrittsanfragen annehmen (/admitir). Nur Gruppenadmins.", "Tirar marineros por la borda (/kill) y dejar subir a bordo (/admitir). Solo oficiales del grupo."],
    "Mica (IA)": ["Mica (AI)", "Mica (KI)", "Mica, la loro sabia (IA)"],
    "Asistente con inteligencia artificial (/mica), con preguntas por día para cada persona.": ["AI assistant (/mica), with a daily number of questions per person.", "KI-Assistentin (/mica), mit einer Anzahl Fragen pro Tag und Person.", "La loro sabia con IA (/mica), con preguntas por día para cada marinero."],
    "Pasar un sticker a imagen.": ["Turn a sticker into an image.", "Einen Sticker in ein Bild umwandeln.", "Pasar un sticker a retrato."],
    "<respondiendo a un sticker>": ["<replying to a sticker>", "<als Antwort auf einen Sticker>", "<respondiendo a un sticker>"],
    "Convertir un video en mensaje circular.": ["Turn a video into a round video message.", "Ein Video in eine runde Videonachricht umwandeln.", "Convertir un video en catalejo redondo."],
    "<video o enlace>": ["<video or link>", "<Video oder Link>", "<video o mapa>"],
    "Sacar a alguien del grupo (solo admins del grupo).": ["Remove someone from the group (group admins only).", "Jemanden aus der Gruppe entfernen (nur Gruppenadmins).", "Tirar a alguien por la borda (solo oficiales del grupo)."],
    "Aceptar las solicitudes para entrar al grupo, o agregar un número.": ["Accept requests to join the group, or add a number.", "Beitrittsanfragen annehmen oder eine Nummer hinzufügen.", "Dejar subir a bordo a los que esperan, o sumar un número."],
    "[número]": ["[number]", "[Nummer]", "[número]"],
    "Preguntarle algo a Mica, la asistente con IA.": ["Ask Mica, the AI assistant, something.", "Mica, der KI-Assistentin, etwas fragen.", "Preguntarle algo a Mica, la loro sabia."],
    "[enojada|loca] <pregunta>": ["[enojada|loca] <question>", "[enojada|loca] <Frage>", "[enojada|loca] <pregunta>"],
    "Normal": ["Normal", "Normal", "Normal"],
    "Enojada": ["Grumpy", "Grantig", "Furiosa como tormenta"],
    "Loca": ["Crazy", "Verrückt", "Loca de remate"],
    "Revisando…": ["Checking…", "Wird geprüft…", "Mirando con el catalejo…"],
    "Guardar clave": ["Save key", "Schlüssel speichern", "Guardar la llave"],
    "Borrar clave": ["Delete key", "Schlüssel löschen", "Tirar la llave al mar"],
    "Clave guardada": ["Key saved", "Schlüssel gespeichert", "¡Llave guardada en el cofre!"],
    "Falta la clave": ["Key missing", "Schlüssel fehlt", "Falta la llave"],
    "Clave borrada": ["Key deleted", "Schlüssel gelöscht", "Llave tirada al mar"],
    "No se pudo guardar la clave": ["Couldn't save the key", "Der Schlüssel konnte nicht gespeichert werden", "No se pudo guardar la llave"],
    "Pegá la clave primero.": ["Paste the key first.", "Füge zuerst den Schlüssel ein.", "Primero pegá la llave, marinero."],
    "¿Borrar la clave de Mica?": ["Delete Mica's key?", "Micas Schlüssel löschen?", "¿Tirar la llave de Mica al mar?"],
    "Mica deja de contestar hasta que pegues otra.": ["Mica stops answering until you paste another one.", "Mica antwortet nicht mehr, bis du einen neuen einfügst.", "Mica se calla hasta que pegues otra llave."],
    "Mica contesta con la inteligencia artificial de Groq. Necesita una clave gratis de console.groq.com. La clave queda solo en este teléfono: no se vuelve a mostrar y no va en las copias de seguridad. El dueño no tiene límite de preguntas.": ["Mica answers using Groq's artificial intelligence. It needs a free key from console.groq.com. The key stays only on this phone: it's never shown again and isn't included in backups. The owner has no question limit.", "Mica antwortet mit der künstlichen Intelligenz von Groq. Dafür braucht es einen kostenlosen Schlüssel von console.groq.com. Der Schlüssel bleibt nur auf diesem Handy: Er wird nicht mehr angezeigt und ist nicht in Sicherungen enthalten. Der Besitzer hat kein Fragenlimit.", "Mica contesta con la IA de Groq. Necesita una llave gratis de console.groq.com. La llave queda solo en este barco: no se vuelve a mostrar y no va en los cofres de respaldo. El capitán pregunta sin límite."],
    "Clave de Groq": ["Groq key", "Groq-Schlüssel", "Llave de Groq"],
    "Pegar una clave nueva": ["Paste a new key", "Neuen Schlüssel einfügen", "Pegar una llave nueva"],
    "Preguntas por día para cada persona": ["Questions per day for each person", "Fragen pro Tag und Person", "Preguntas por día para cada marinero"],
    "{0} por día": ["{0} per day", "{0} pro Tag", "{0} por día"],
    "Tono si no se elige uno": ["Tone if none is chosen", "Ton, wenn keiner gewählt wird", "Humor si no se elige uno"],
    "Igual se puede pedir otro escribiendo, por ejemplo: /mica enojada hola": ["You can still ask for another by typing, for example: /mica enojada hola", "Man kann trotzdem einen anderen wählen, zum Beispiel: /mica enojada hola", "Igual se puede pedir otro escribiendo, por ejemplo: /mica enojada hola"],
    "Esa clave no parece de Groq: tiene que ser una sola palabra larga, sin espacios (empieza con gsk_).": ["That doesn't look like a Groq key: it must be one long word with no spaces (it starts with gsk_).", "Das sieht nicht nach einem Groq-Schlüssel aus: Es muss ein einziges langes Wort ohne Leerzeichen sein (beginnt mit gsk_).", "Esa llave no es de Groq: tiene que ser una sola palabra larga, sin espacios (empieza con gsk_)."],

    // copia de seguridad y primeros pasos
    "Copia de seguridad": ["Backup", "Sicherung", "Cofre de respaldo"],
    "Guarda en un archivo tus comandos propios, efectos, respuestas automáticas, personas, grupos, ajustes y las imágenes de la galería. Sirve para cambiar de teléfono o para volver atrás. No guarda la sesión de WhatsApp, el historial ni las monedas.": ["Saves your own commands, effects, auto-replies, people, groups, settings and gallery images to a file. Useful to switch phones or to go back. It doesn't save the WhatsApp session, the history or the coins.", "Speichert deine eigenen Befehle, Effekte, automatischen Antworten, Personen, Gruppen, Einstellungen und die Bilder der Galerie in einer Datei. Praktisch zum Handywechsel oder um zurückzugehen. Die WhatsApp-Sitzung, der Verlauf und die Münzen werden nicht gespeichert.", "Guarda en un cofre tus comandos, efectos, respuestas, tripulación, grupos, ajustes y los tesoros de la galería. Sirve para cambiar de barco o volver a puerto. No guarda la sesión de WhatsApp, la bitácora ni los doblones."],
    "Guardar copia": ["Save backup", "Sicherung speichern", "Enterrar el cofre"],
    "Restaurar copia": ["Restore backup", "Sicherung wiederherstellen", "Desenterrar un cofre"],
    "Copia guardada": ["Backup saved", "Sicherung gespeichert", "¡Cofre enterrado!"],
    "No se pudo guardar la copia": ["Couldn't save the backup", "Die Sicherung konnte nicht gespeichert werden", "No se pudo enterrar el cofre"],
    "¿Restaurar una copia?": ["Restore a backup?", "Eine Sicherung wiederherstellen?", "¿Desenterrar un cofre?"],
    "Se reemplaza toda la configuración actual por la del archivo. Las imágenes de la copia se suman a la galería. WhatsApp sigue vinculado.": ["All current settings are replaced with the ones in the file. The images in the backup are added to the gallery. WhatsApp stays linked.", "Alle aktuellen Einstellungen werden durch die aus der Datei ersetzt. Die Bilder der Sicherung kommen zur Galerie dazu. WhatsApp bleibt verbunden.", "Todo lo de a bordo se cambia por lo del cofre. Los tesoros del cofre se suman a la galería. WhatsApp sigue amarrado."],
    "Elegir archivo": ["Choose file", "Datei wählen", "Elegir el cofre"],
    "Copia restaurada": ["Backup restored", "Sicherung wiederhergestellt", "¡Cofre desenterrado!"],
    "{0} imágenes de la copia no se pudieron recuperar.": ["{0} images from the backup couldn't be recovered.", "{0} Bilder aus der Sicherung konnten nicht wiederhergestellt werden.", "{0} tesoros del cofre se perdieron en el mar."],
    "No se pudo restaurar la copia": ["Couldn't restore the backup", "Die Sicherung konnte nicht wiederhergestellt werden", "No se pudo desenterrar el cofre"],
    "Esta versión de la app no puede hacer copias.": ["This version of the app can't make backups.", "Diese Version der App kann keine Sicherungen machen.", "Este barco no tiene cofres. Actualizá la app."],
    "Ese archivo no es una copia de seguridad de la boticaria.": ["That file isn't a boticaria backup.", "Diese Datei ist keine Sicherung der Boticaria.", "Ese cofre no es de la boticaria, marinero."],
    "Esa copia es de una versión más nueva de la boticaria. Actualizá la app y probá de nuevo.": ["That backup is from a newer version of the boticaria. Update the app and try again.", "Diese Sicherung stammt von einer neueren Version der Boticaria. Aktualisiere die App und versuch es noch einmal.", "Ese cofre viene de un barco más nuevo. Actualizá la app y probá de nuevo."],
    "La copia no tiene configuración.": ["The backup has no settings.", "Die Sicherung enthält keine Einstellungen.", "El cofre está vacío."],
    "El archivo es demasiado grande para ser una copia de la boticaria.": ["The file is too big to be a boticaria backup.", "Die Datei ist zu groß für eine Sicherung der Boticaria.", "Ese cofre es demasiado pesado para este barco."],
    "Funcionando": ["Working", "Läuft", "Navegando"],
    "Primeros pasos": ["First steps", "Erste Schritte", "Primeros pasos en cubierta"],
    "Conectar WhatsApp": ["Connect WhatsApp", "WhatsApp verbinden", "Amarrar WhatsApp"],
    "Se hace desde la pantalla principal de la app.": ["It's done from the app's main screen.", "Das geht über den Hauptbildschirm der App.", "Se hace desde la cubierta principal de la app."],
    "Probar un comando": ["Try a command", "Einen Befehl ausprobieren", "Probar un cañonazo"],
    "Escribí /ayuda o mandá una foto con /s en cualquier chat.": ["Type /ayuda or send a photo with /s in any chat.", "Schreib /ayuda oder schick ein Foto mit /s in einem beliebigen Chat.", "Escribí /ayuda o mandá una foto con /s en cualquier chat."],
    "Elegir administradores": ["Choose admins", "Admins auswählen", "Elegir oficiales"],
    "Personas que te ayudan a manejar el bot.": ["People who help you run the bot.", "Personen, die dir helfen, den Bot zu verwalten.", "Marineros que te ayudan a llevar el timón."],
    "Crear tu propio comando": ["Create your own command", "Deinen eigenen Befehl erstellen", "Forjar tu propio comando"],
    "En Comandos, tocá «Crear comando».": ["In Commands, tap “Create command”.", "Tippe unter Befehle auf „Befehl erstellen“.", "En Comandos, tocá «Crear comando»."],
    "¡Listo! Ya sabés lo básico.": ["Done! You know the basics.", "Fertig! Du kennst jetzt die Grundlagen.", "¡Arrr! Ya sabés navegar."],
    "Ocultar": ["Hide", "Ausblenden", "Esconder en la bodega"],
    "Hecho": ["Done", "Erledigt", "Hecho"],
    "Falta": ["To do", "Offen", "Falta"],
  }

  // Inglés británico: se parte del de EE. UU. y se pasa por britanico(). Acá, lo que cambia más que la ortografía.
  const MARCAR = [ // en EE. UU. se «chequea» una casilla; en el Reino Unido se «tickea»
    '«Solo estos»: funciona únicamente en los grupos que marques. «Menos estos»: en todos menos los que marques.',
    'Marcá qué puede hacer cada uno. Desde WhatsApp escriben /bot para ver las opciones.',
    'Está activado «Solo grupos permitidos»: marcalo para que conteste acá.',
    'Marcá los que no querés que se usen acá.',
  ]
  const GB = {
    "Entendido": "Right, got it",
    "Para pintar": "Colouring-in pages",
    "Horario": "Opening hours",
    "Horario guardado": "Opening hours saved",
    "Usar horario": "Use opening hours",
    "Horario activado": "Opening hours on",
    "Horario apagado": "Opening hours off",
    "Elegí al menos un día del horario.": "Choose at least one day for the opening hours.",
    "El horario tiene que estar escrito así: 08:00.": "Times have to be written like this: 08:00.",
    "Borrar todo el registro": "Clear the whole log",
    "¿Borrar todo el registro?": "Clear the whole log?",
    "Registro borrado": "Log cleared",
    "Juegos y economía": "Games and economy",
    "Música y videos": "Music and videos",
  }
  function britanico(s) {
    return s
      .replace(/\b([Cc])olor/g, '$1olour')
      .replace(/\b([Ff])avorite/g, '$1avourite')
      .replace(/\b([Gg])ray\b/g, '$1rey')
      .replace(/\b([Cc])enter\b/g, '$1entre')
      .replace(/\b([Oo]rgani|[Rr]ecogni|[Cc]ustomi)z/g, '$1s')
      .replace(/\b([Bb])ehavior/g, '$1ehaviour')
      .replace(/\b([Cc])anceled/g, '$1ancelled')
      .replace(/\bphone\b/g, 'mobile').replace(/\bPhone\b/g, 'Mobile').replace(/\bphone's\b/g, "mobile's")
      .replace(/\b([Tt])urn(ed|s|ing)? ((?:it |them |this |the bot |commands |modules )?(?:back )?(?:on|off))\b/g, (m, t, f, resto) => (t === 'T' ? 'S' : 's') + 'witch' + (f === 'ed' ? 'ed' : f === 's' ? 'es' : f || '') + ' ' + resto)
  }

  // Mensajes del bot con partes variables (se buscan por forma, no por texto exacto).
  const PATRONES = [
    'El alias «{0}» de /{1} no sirve: usá letras, números o guiones, sin espacios.',
    'El alias /{0} de /{1} ya lo usa {2}.',
    'El alias /{0} ya lo usa {1}.',
    'El nombre «{0}» no sirve para un comando: usá letras, números o guiones, sin espacios (hasta 24).',
    'El nombre /{0} ya lo usa {1}.',
    'El alias «{0}» de /{1} no sirve.',
    '/{0} no tiene ni mensaje ni imagen para responder.',
    '/{0} es un efecto pero no tiene plantilla elegida.',
    '/{0} usa una plantilla que ya no existe.',
    '/{0} usa una foto fija pero no tiene foto elegida.',
    '/{0} necesita al menos una frase (por ejemplo: {autor} abrazó a {objetivo}).',
    '«{0}»: elegí al menos una persona.',
    '«{0}»: escribí al menos una palabra que la active.',
    '«{0}»: falta qué responder (un mensaje o una imagen).',
    'El número del administrador «{0}» no se entiende.',
    'El número «{0}» no se entiende. Escribilo completo, con el código de país.',
    'No se puede borrar: la usa {0}. Sacala de ahí primero.',
    'el comando /{0}',
    'Cambios desde la boticaria: {0}.',
    'Cambios desde el panel: {0}',
    'Consola: {0}',
  ]

  const IDIOMAS = {
    es: { lang: 'es', formato: 'es-AR', col: -1 },
    en_US: { lang: 'en-US', formato: 'en-US', col: 0 },
    en_GB: { lang: 'en-GB', formato: 'en-GB', col: 0 },
    de: { lang: 'de', formato: 'de-DE', col: 1 },
    pirata: { lang: 'es', formato: 'es-AR', col: 2 },
  }

  let idioma = 'es'
  let tabla = null // español -> texto en el idioma elegido (null: español)
  let patrones = null

  function armarTabla(cual) {
    const info = IDIOMAS[cual]
    if (!info || info.col < 0) return null
    const r = Object.create(null)
    for (const [es, trad] of Object.entries(D)) {
      let x = trad[info.col]
      if (!x) continue
      if (cual === 'en_GB') x = GB[es] || britanico(MARCAR.includes(es) ? x.replace(/\b([Cc])heck/g, (m, c) => (c === 'C' ? 'T' : 't') + 'ick') : x)
      r[es] = x
    }
    return r
  }

  function rellenar(s, valores) {
    return s.replace(/\{(\d+)\}/g, (m, i) => (valores[i] !== undefined && valores[i] !== null ? String(valores[i]) : m))
  }

  /** Texto del panel en el idioma elegido. */
  function t(texto, ...valores) {
    const x = tabla && texto in tabla ? tabla[texto] : texto
    return valores.length ? rellenar(String(x), valores) : x
  }

  /** Texto que viene del bot o de fábrica: se traduce solo si es uno conocido. */
  function td(x) {
    if (!tabla || typeof x !== 'string' || !x) return x
    return x in tabla ? tabla[x] : x
  }

  const escapar = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

  /** Como td, y además entiende mensajes del bot con partes variables. */
  function tx(x, profundidad) {
    if (!tabla || typeof x !== 'string' || !x) return x
    if (x in tabla) return tabla[x]
    if ((profundidad || 0) > 2) return x
    if (!patrones) {
      patrones = PATRONES.filter((p) => p in tabla).map((p) => {
        const orden = []
        const traducir = [] // lo que va después de «/» o entre «» es un nombre: no se traduce
        const re = escapar(p).replace(/(.?)\\\{(\d+)\\\}/g, (m, antes, i) => {
          orden.push(Number(i))
          traducir.push(antes !== '/' && antes !== '«')
          return antes + '(.+?)'
        })
        return { re: new RegExp('^' + re + '$'), orden, traducir, p }
      })
    }
    for (const { re, orden, traducir, p } of patrones) {
      const m = x.match(re)
      if (!m) continue
      const valores = []
      orden.forEach((i, k) => {
        const parte = m[k + 1]
        if (!traducir[k]) {
          valores[i] = parte
          return
        }
        let tr = tx(parte, (profundidad || 0) + 1)
        if (tr === parte && parte.includes(', ')) tr = parte.split(', ').map((y) => tx(y, (profundidad || 0) + 1)).join(', ')
        valores[i] = tr
      })
      return rellenar(tabla[p], valores)
    }
    return x
  }

  // ---------- colores ----------

  const ACABADOS = ['normal', 'neon', 'metal', 'madera', 'mate', 'pelaje']
  const PROPIEDADES = ['--fondo', '--texto', '--verde', '--tarjeta', '--borde', '--suave', '--resalte', '--verde-oscuro', '--gris', '--rojo', '--ambar',
    '--sombra', '--verde-tenue', '--verde-foco', '--sobre-verde', '--fondo-neon', '--verde-claro', '--verde-brillo', '--letras-brillo', '--letras-claro',
    '--letras-oscuro', '--fondo-imagen', 'color-scheme']

  function aRgb(c) {
    const m = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(String(c || '').trim())
    if (!m) return null
    let h = m[1]
    if (h.length === 3) h = h.split('').map((x) => x + x).join('')
    return [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16))
  }
  const aHex = (c) => '#' + c.map((x) => Math.max(0, Math.min(255, Math.round(x))).toString(16).padStart(2, '0')).join('').toUpperCase()
  /** Mezcla lineal en RGB: a·(1−p) + b·p (igual que en la app). */
  const mezclar = (a, b, p) => a.map((x, i) => x * (1 - p) + b[i] * p)
  const rgba = (c, a) => 'rgba(' + c.map(Math.round).join(', ') + ', ' + a + ')'
  function luminancia(c) {
    const l = c.map((x) => {
      const v = x / 255
      return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4)
    })
    return 0.2126 * l[0] + 0.7152 * l[1] + 0.0722 * l[2]
  }
  /** Le saca color hacia un gris de la misma claridad (para el acabado «mate»). */
  function desaturar(c, cuanto) {
    const g = c[0] * 0.299 + c[1] * 0.587 + c[2] * 0.114
    return mezclar(c, [g, g, g], cuanto)
  }
  /** Versión intensa del color (resplandor del acabado «neón»). */
  function intenso(c, oscuro) {
    const [r, g, b] = c.map((x) => x / 255)
    const max = Math.max(r, g, b)
    const min = Math.min(r, g, b)
    let h = 0
    if (max !== min) {
      const d = max - min
      h = max === r ? (g - b) / d + (g < b ? 6 : 0) : max === g ? (b - r) / d + 2 : (r - g) / d + 4
      h /= 6
    }
    const s = max === min ? 0 : 0.9
    const l = oscuro ? 0.6 : 0.5
    const q = l < 0.5 ? l * (1 + s) : l + s - l * s
    const p = 2 * l - q
    const canal = (t0) => {
      let x = t0
      if (x < 0) x += 1
      if (x > 1) x -= 1
      if (x < 1 / 6) return p + (q - p) * 6 * x
      if (x < 1 / 2) return q
      if (x < 2 / 3) return p + (q - p) * (2 / 3 - x) * 6
      return p
    }
    return [canal(h + 1 / 3), canal(h), canal(h - 1 / 3)].map((x) => x * 255)
  }

  function leerTema() {
    let crudo = ''
    try {
      crudo = window.Botica && typeof window.Botica.tema === 'function' ? window.Botica.tema() : ''
    } catch (e) {
      crudo = ''
    }
    if (!crudo) return null
    let x = crudo
    if (typeof crudo === 'string') {
      try {
        x = JSON.parse(crudo)
      } catch (e) {
        return null
      }
    }
    if (!x || typeof x !== 'object') return null
    const fondo = aRgb(x.fondo)
    const detalle = aRgb(x.detalle)
    const letras = aRgb(x.letras)
    if (!fondo || !detalle || !letras) return null
    const a = x.acabados && typeof x.acabados === 'object' ? x.acabados : {}
    const acabado = (k) => (ACABADOS.includes(a[k]) ? a[k] : 'normal')
    return { fondo, detalle, letras, acabados: { fondo: acabado('fondo'), detalle: acabado('detalle'), letras: acabado('letras') } }
  }

  function leerFondoImagen() {
    try {
      const x = window.Botica && typeof window.Botica.fondoImagen === 'function' ? window.Botica.fondoImagen() : ''
      return typeof x === 'string' && /^(data:image\/|https?:|blob:|file:)/.test(x) ? x : ''
    } catch (e) {
      return ''
    }
  }

  function aplicarTema() {
    const raiz = document.documentElement
    const estilo = raiz.style
    for (const p of PROPIEDADES) estilo.removeProperty(p)
    raiz.className = raiz.className.split(/\s+/).filter((c) => c && !/^(con-tema|tema-claro|tema-oscuro|con-fondo-imagen|acabado-)/.test(c)).join(' ')
    const meta = document.querySelector('meta[name="color-scheme"]')
    const tema = leerTema()
    const imagen = leerFondoImagen()
    if (imagen) {
      raiz.classList.add('con-fondo-imagen')
      estilo.setProperty('--fondo-imagen', 'url("' + imagen.replace(/"/g, '%22') + '")')
    }
    if (!tema) {
      if (meta) meta.setAttribute('content', 'light dark')
      return
    }
    const { acabados } = tema
    // «mate»: el color un poco apagado (antes de calcular lo demás, así todo combina)
    const fondo = acabados.fondo === 'mate' && !imagen ? desaturar(tema.fondo, 0.4) : tema.fondo
    const detalle = acabados.detalle === 'mate' ? desaturar(tema.detalle, 0.4) : tema.detalle
    const letras = acabados.letras === 'mate' ? desaturar(tema.letras, 0.2) : tema.letras
    const oscuro = luminancia(fondo) < 0.4
    const v = {
      '--fondo': aHex(fondo),
      '--texto': aHex(letras),
      '--verde': aHex(detalle),
      '--tarjeta': aHex(mezclar(fondo, letras, 0.06)),
      '--borde': aHex(mezclar(fondo, letras, 0.18)),
      '--suave': aHex(mezclar(letras, fondo, 0.35)),
      '--resalte': aHex(mezclar(fondo, detalle, 0.15)),
      '--verde-oscuro': aHex(mezclar(detalle, [0, 0, 0], 0.45)),
      '--gris': aHex(mezclar(letras, fondo, 0.5)),
      '--rojo': oscuro ? '#E5675F' : '#B3261E',
      '--ambar': oscuro ? '#E0A040' : '#A86400',
      '--sombra': oscuro || acabados.fondo === 'mate' ? 'none' : '0 1px 2px ' + rgba(letras, 0.06),
      '--verde-tenue': rgba(detalle, 0.15),
      '--verde-foco': rgba(detalle, 0.25),
      // blanco si se lee bien sobre el detalle; con colores pastel, casi negro (igual que Tema.sobre en la app)
      '--sobre-verde': ((b, n) => (b >= 3.5 || b >= n ? '#FFFFFF' : '#111111'))(1.05 / (luminancia(detalle) + 0.05), (luminancia(detalle) + 0.05) / (luminancia([17, 17, 17]) + 0.05)),
      // para los acabados
      '--fondo-neon': aHex(intenso(fondo, oscuro)),
      '--verde-claro': aHex(mezclar(detalle, [255, 255, 255], 0.45)),
      '--verde-brillo': rgba(intenso(detalle, true), 0.75),
      '--letras-brillo': rgba(intenso(letras, oscuro), 0.55),
      '--letras-claro': aHex(mezclar(letras, oscuro ? [255, 255, 255] : fondo, oscuro ? 0.45 : 0.62)),
      '--letras-oscuro': aHex(mezclar(letras, oscuro ? fondo : [0, 0, 0], 0.4)),
      'color-scheme': oscuro ? 'dark' : 'light',
    }
    for (const [k, x] of Object.entries(v)) estilo.setProperty(k, x)
    raiz.classList.add('con-tema', oscuro ? 'tema-oscuro' : 'tema-claro')
    if (acabados.fondo !== 'normal' && !imagen) raiz.classList.add('acabado-fondo-' + acabados.fondo)
    if (acabados.detalle !== 'normal') raiz.classList.add('acabado-detalle-' + acabados.detalle)
    if (acabados.letras !== 'normal') raiz.classList.add('acabado-letras-' + acabados.letras)
    if (meta) meta.setAttribute('content', oscuro ? 'dark' : 'light')
  }

  // ---------- aplicar ----------

  function leerIdioma() {
    try {
      const x = window.Botica && typeof window.Botica.idioma === 'function' ? String(window.Botica.idioma() || '') : ''
      return IDIOMAS[x] ? x : 'es'
    } catch (e) {
      return 'es'
    }
  }

  /** Lee idioma y colores de la app y los aplica. Se puede llamar más de una vez. */
  function aplicar() {
    const nuevo = leerIdioma()
    if (nuevo !== idioma || (nuevo !== 'es' && !tabla)) {
      idioma = nuevo
      tabla = armarTabla(nuevo)
      patrones = null
    }
    document.documentElement.lang = IDIOMAS[idioma].lang
    document.title = t('Panel de la boticaria')
    const atras = document.getElementById('atras')
    if (atras && atras.getAttribute('aria-label') === 'Volver') atras.setAttribute('aria-label', t('Volver'))
    try {
      aplicarTema()
    } catch (e) {
      console.error(e)
    }
  }

  /** Para las pruebas: qué claves no tienen traducción en cada idioma. */
  function faltan(claves) {
    const r = {}
    for (const cual of ['en_US', 'de', 'pirata']) {
      const col = IDIOMAS[cual].col
      r[cual] = claves.filter((k) => !D[k] || !D[k][col])
    }
    return r
  }

  window.t = t
  window.td = td
  window.tx = tx
  window.Idiomas = {
    aplicar,
    idioma: () => idioma,
    formato: () => IDIOMAS[idioma].formato,
    _faltan: faltan,
    /** Suma traducciones de otro archivo (ej. compartir.js) sin pisar las de acá. */
    sumar(dic, pat) {
      for (const [k, v] of Object.entries(dic || {})) if (!(k in D)) D[k] = v
      for (const p of pat || []) if (!PATRONES.includes(p)) PATRONES.push(p)
      if (idioma !== 'es') tabla = armarTabla(idioma)
      patrones = null
    },
  }
  // en la app el puente ya existe al cargar: se aplica enseguida (sin parpadeo de colores)
  if (window.Botica) aplicar()
})()
