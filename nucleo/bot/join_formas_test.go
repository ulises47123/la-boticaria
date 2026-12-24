package bot

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

func adjunto(mimetype, nombre, pie string) *waE2E.Message {
	return &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
		Mimetype: ptrStr(mimetype), FileName: ptrStr(nombre), Caption: ptrStr(pie),
	}}
}

func envuelto(m *waE2E.Message) *waE2E.FutureProofMessage {
	return &waE2E.FutureProofMessage{Message: m}
}

func efimero(m *waE2E.Message) *waE2E.Message {
	return &waE2E.Message{EphemeralMessage: envuelto(m)}
}

func conPie(m *waE2E.Message) *waE2E.Message {
	return &waE2E.Message{DocumentWithCaptionMessage: envuelto(m)}
}

func hijo(m *waE2E.Message) *waE2E.Message {
	return &waE2E.Message{AssociatedChildMessage: envuelto(m)}
}

// formasDeLlegada son las maneras en que un archivo puede venir con .z, propio o citado.
func formasDeLlegada() map[string]*waE2E.Message {
	citar := func(m *waE2E.Message) *waE2E.Message { return conCita(".z", "A", m) }
	audio := adjunto("audio/mpeg", "a.mp3", "")
	return map[string]*waE2E.Message{
		"cita audio":                  citar(audioMsg(false)),
		"cita nota de voz":            citar(audioMsg(true)),
		"cita imagen":                 citar(imagen("")),
		"cita video":                  citar(video("")),
		"cita documento audio":        citar(audio),
		"cita documento con pie":      citar(conPie(adjunto("audio/mpeg", "a.mp3", "x"))),
		"cita efímero":                citar(efimero(audioMsg(false))),
		"cita efímero documento":      citar(efimero(conPie(audio))),
		"cita ver una vez":            citar(&waE2E.Message{ViewOnceMessage: envuelto(imagen(""))}),
		"cita ver una vez v2":         citar(&waE2E.Message{ViewOnceMessageV2: envuelto(imagen(""))}),
		"cita ver una vez audio":      citar(&waE2E.Message{ViewOnceMessageV2Extension: envuelto(audioMsg(true))}),
		"cita foto HD (hijo)":         citar(hijo(imagen(""))),
		"cita efímero con hijo":       citar(efimero(hijo(imagen("")))),
		"cita hijo video":             citar(hijo(video(""))),
		"respuesta efímera":           efimero(citar(audioMsg(false))),
		"imagen con pie":              imagen(".z"),
		"video con pie":               video(".z"),
		"imagen efímera con pie":      efimero(imagen(".z")),
		"imagen ver una vez con pie":  {ViewOnceMessageV2: envuelto(imagen(".z"))},
		"documento imagen con pie":    conPie(adjunto("image/png", "f.png", ".z")),
		"documento genérico con pie":  conPie(adjunto("application/octet-stream", "f.JPG", ".z")),
		"cita octet-stream mp3":       citar(adjunto("application/octet-stream", "a.mp3", "")),
		"cita application/ogg":        citar(adjunto("application/ogg", "a.ogg", "")),
		"cita sin tipo m4a":           citar(adjunto("", "a.M4A", "")),
		"cita octet-stream opus":      citar(adjunto("application/octet-stream", "a.opus", "")),
		"cita octet-stream jpg":       citar(adjunto("application/octet-stream", "f.jpg", "")),
		"cita sin tipo webp":          citar(adjunto("", "f.webp", "")),
		"cita octet-stream mp4":       citar(adjunto("application/octet-stream", "v.mp4", "")),
		"cita sin tipo mkv":           citar(adjunto("", "v.mkv", "")),
		"cita genérico con parámetro": citar(adjunto("application/octet-stream; charset=binary", "a.wav", "")),
	}
}

func TestJoinFormasDeLlegada(t *testing.T) {
	for nombre, m := range formasDeLlegada() {
		t.Run(nombre, func(t *testing.T) {
			g := &grabador{}
			b := botUnir(t, g, nil)
			pedir(b, "1", m)
			if guardadas(b) != 1 {
				t.Fatal("no guardó: ", g.lista())
			}
		})
	}
}

func TestAudioFormasDeLlegada(t *testing.T) {
	sinSonido := map[string]bool{}
	for _, nombre := range []string{
		"cita imagen", "cita ver una vez", "cita ver una vez v2", "cita foto HD (hijo)", "cita efímero con hijo",
		"imagen con pie", "imagen efímera con pie", "imagen ver una vez con pie", "documento imagen con pie",
		"documento genérico con pie", "cita octet-stream jpg", "cita sin tipo webp",
	} {
		sinSonido[nombre] = true
	}
	for nombre, m := range formasDeLlegada() {
		if _, hay := buscarSonido(events.UnwrapMessage(m), "1"); hay == sinSonido[nombre] {
			t.Errorf("%s: sonido = %v", nombre, hay)
		}
	}
}

func TestJoinElTipoRealMandaSobreLaExtension(t *testing.T) {
	for nombre, m := range map[string]*waE2E.Message{
		"pdf con nombre mp3":     adjunto("application/pdf", "a.mp3", ""),
		"texto con nombre jpg":   adjunto("text/plain", "f.jpg", ""),
		"genérico sin extensión": adjunto("application/octet-stream", "archivo", ""),
		"genérico heic":          adjunto("application/octet-stream", "f.heic", ""),
		"sticker":                sticker(),
		"álbum":                  {AlbumMessage: &waE2E.AlbumMessage{}},
		"texto":                  texto("hola"),
	} {
		t.Run(nombre, func(t *testing.T) {
			g := &grabador{}
			b := botUnir(t, g, nil)
			pedir(b, "1", conCita(".z", "A", m))
			if ev := strings.Join(g.lista(), "\n"); guardadas(b) != 0 || !strings.Contains(ev, textoJoinCitadoNo) {
				t.Fatal(ev)
			}
		})
	}
	if p, _ := piezaDe(adjunto("audio/mpeg", "a.jpg", "")); p != piezaAudio {
		t.Error("el tipo real no mandó:", p)
	}
}

func TestJoinNoCombinaDiceQueHayGuardado(t *testing.T) {
	g := &grabador{}
	b := botUnir(t, g, nil)
	pedir(b, "1", imagen(".z"))
	pedir(b, "2", conCita(".z", "A", audioMsg(false)))
	pedir(b, "3", video(".z"))
	if ev := strings.Join(g.lista(), "\n"); !strings.Contains(ev, "Tenés guardado: una imagen y un audio.") {
		t.Fatal(ev)
	}
}

func TestJoinUsoQuedaEnElRegistroSinDatos(t *testing.T) {
	var salida bytes.Buffer
	log.SetOutput(&salida)
	defer log.SetOutput(os.Stderr)
	b := botUnir(t, &grabador{}, nil)
	pedir(b, "1", conCita(".z", "IDSECRETO", conPie(adjunto("application/pdf", "secreto.pdf", "secreto"))))
	pedir(b, "2", texto(".z"))
	linea := salida.String()
	for _, quiero := range []string{
		"/z uso: motivo=sin_archivo propio=extendedTextMessage", "citado=documentWithCaptionMessage>documentMessage",
		`mimetype_citado="application/pdf"`, "propio=conversation", "citado=ninguno",
	} {
		if !strings.Contains(linea, quiero) {
			t.Errorf("falta %q en:\n%s", quiero, linea)
		}
	}
	for _, no := range []string{"secreto", "IDSECRETO", grupo.User, otro.User} {
		if strings.Contains(linea, no) {
			t.Errorf("el registro tiene %q:\n%s", no, linea)
		}
	}
}
