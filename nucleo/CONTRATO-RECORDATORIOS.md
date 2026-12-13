# Contrato: recordatorios (1.3.3)

Pedido del usuario (12/12/2026): "agregá los recordatorios". Decidido por una junta de 3 subagentes
(facilidad, confiabilidad técnica en Android, privacidad/anti-abuso). Donde chocaban, se resolvió así (y por qué).

## Uso

- Crear: `.recordar <cuándo> <qué>` (alias `recordame`, `recordatorio`) o pidiéndoselo a la IA
  (`.soledad recordame el viernes a las 10 que tengo dentista`). Los dos caminos usan el MISMO lector de fechas.
- Ver: `.recordatorios` → lista numerada (día, fecha, hora y texto) de los del chat: quien pregunta ve los suyos;
  el dueño ve todos los del chat.
- Borrar: `.borrar <número>` (número de la lista de `.recordatorios`) → "Borrado: <texto>." Sin confirmación. Solo
  el creador o el dueño.
- Confirmación al crear, con día/fecha/hora para que se vea que se entendió:
  "Listo, te aviso el viernes 18/12 a las 10:00: dentista."
- Aviso: en el MISMO chat donde se pidió (nunca a otro número ni grupo). Texto sin emojis:
  "Recordatorio: comprar pan." En grupos menciona (mención real) solo a quien lo creó:
  "Recordatorio para @Ana: comprar pan." Si salió tarde: agrega " (atrasado, era para las 9:00)".
- Sin repetición en esta versión: si el texto pide "todos los días", "cada semana", "cada X": responder
  "Por ahora los recordatorios son de una sola vez." y NO crear nada.

## Lector de fechas (paquete nuevo o en `recordatorios/`)

Zona del celular (time.Local). Entender sí o sí (rioplatense, con y sin tildes):
- "en 20 minutos", "en 1 hora", "en 2 horas", "en media hora", "en un rato" (= 30 min).
- "hoy/mañana/pasado mañana a las H".
- "el viernes a las H" (el próximo viernes; si hoy es viernes y la hora no pasó, hoy), "el viernes que viene" (+7).
- "el 18 a las H" (este mes o el que viene si ya pasó), "18/12", "14/2", "el 14 de febrero" (+ año siguiente si pasó).
- Hora: "9", "9:30", "9.30", "9 y media", "9 y cuarto", "21hs", "9 de la noche/tarde" (pm), "9 de la mañana".
  "a las 1..7" sin marca → pm (como Soledad). Franjas sin hora: "a la mañana" 9:00, "al mediodía" 12:00,
  "a la tarde" 18:00, "a la noche" 21:00.
- "a las H" sin día: hoy si no pasó; si ya pasó, mañana (la confirmación muestra el día).
- Con día pero sin hora ni franja ("mañana comprar pan"), o sin nada de tiempo: NO adivinar. Responder:
  "¿Para cuándo? Ejemplo: .recordar mañana 9:00 comprar pan" (sin estado de conversación: más simple).
- Devuelve el instante y el texto restante (lo que hay que recordar, sin "que", "de que", "acordarme de").
  Si no queda texto: "¿Qué te recuerdo? Ejemplo: .recordar mañana 9:00 comprar pan".
- Tests de tabla con un `ahora` fijo para cada formato.

## Permisos y límites (privacidad)

- Crear: solo el dueño y los administradores del bot (en privado y en grupos). Los demás: "Los recordatorios
  solo los puede crear el dueño o un administrador." (La IA solo recibe la herramienta si la persona puede.)
- Límites: 10 pendientes por persona, 30 por chat, 300 en total; texto hasta 300 caracteres; entre 1 minuto y
  1 año a futuro (la junta propuso 30 días o 1 año: se eligió 1 año porque turnos médicos se sacan con meses; el
  abuso ya lo frenan los topes por persona/chat). Mensajes claros al pasar un límite.
- Contenido: sin menciones masivas (@todos/@everyone van como texto plano); la única mención real es la del
  creador en grupos. Links se permiten (solo crean dueño/admins, que son de confianza).

## Planificador (confiabilidad)

- La app ya mantiene el celular despierto (PARTIAL_WAKE_LOCK en MotorService), pide quedar fuera del ahorro de
  batería y tiene un vigilante (JobScheduler) que relanza el motor: alcanza con un timer de Go en el motor
  apuntando al próximo vencimiento (sin sondeo; se rearma al crear/borrar). Sin AlarmManager.
- Persistencia: `<datos>/recordatorios.json`, guardado atómico (tmp + fsync + rename, como el resto). Campos:
  id, chat (JID), creador (número), nombre del creador, texto, vence (UTC, RFC3339), creado, intentos.
  Al arrancar se carga y se rearma.
- Envío solo si WhatsApp está conectado; si no, se espera la reconexión (no cuenta como intento). Al reconectar,
  se mandan los vencidos de a uno con 2 s entre envíos.
- Atraso: hasta 12 h → se manda con "(atrasado, era para las H)". Más de 12 h → se descarta (log sin datos
  personales) y no se manda.
- Si el envío falla con conexión: reintentos a los 30 s, 2 min y 10 min; después se descarta (log).
- Zona horaria: se guarda el instante UTC; se interpreta la hora en la zona del celular al crear.

## Integración

- IA: herramienta nueva `recordatorio(cuando, texto)` (descripción de una línea: "Crea un recordatorio en este
  chat. cuando: la fecha y hora tal como la dijo la persona (ej. 'mañana a las 9'); texto: qué recordar.").
  El bot arma "<cuando> <texto>" y usa el mismo lector; si no entiende, contesta el ejemplo. Atajo sin IA: si la
  pregunta a Soledad empieza con "recordame"/"recordá"/"acordame" y el lector la entiende, se crea directo.
- API (X-Clave): `GET /recordatorios` (todos, con chat y texto), `DELETE /recordatorios/{id}`.
- Panel: tarjeta «Recordatorios» en la pestaña Más: lista (fecha y hora, chat abreviado, texto) con Borrar
  (confirmar). Vacío: "No hay recordatorios pendientes." Sin emojis.
- Ayuda: entradas `recordar`, `recordatorios`, `borrar` (categoría utilidades o la que corresponda, visibles para
  admins). La descripción de la IA suma "recordatorios" a lo que puede hacer.
- Respaldo completo: parte nueva `recordatorios` ("Recordatorios pendientes"), casilla DESMARCADA por defecto
  (en otro celular podrían salir avisos inesperados).
