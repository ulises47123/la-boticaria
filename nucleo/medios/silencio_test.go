package medios

import (
	"context"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

// ruidoLeve queda cerca de -55 dB, como el fondo de una grabación.
const ruidoLeve = "0.003*(random(0)*2-1)"

type caso struct {
	t    *testing.T
	ff   string
	dir  string
	h    *Herramientas
	foto []byte
}

func nuevoCaso(t *testing.T) *caso {
	t.Helper()
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("sin ffmpeg")
	}
	c := &caso{t: t, ff: ff, dir: t.TempDir()}
	c.h = &Herramientas{FFmpeg: ff, Temp: c.dir}
	c.foto = c.gen("foto.png", "-f", "lavfi", "-i", "testsrc2=s=1200x1600", "-frames:v", "1")
	return c
}

func (c *caso) gen(nombre string, args ...string) []byte {
	c.t.Helper()
	ruta := filepath.Join(c.dir, nombre)
	todo := append(append([]string{"-y", "-v", "error"}, args...), ruta)
	if out, err := exec.Command(c.ff, todo...).CombinedOutput(); err != nil {
		c.t.Fatalf("%s: %v %s", nombre, err, out)
	}
	d, err := os.ReadFile(ruta)
	if err != nil {
		c.t.Fatal(err)
	}
	return d
}

// sonido genera un audio con la expresión dada (en función de t), con el formato de la extensión.
func (c *caso) sonido(nombre, expr string, segundos int) []byte {
	c.t.Helper()
	return c.gen(nombre, "-f", "lavfi", "-i", "aevalsrc="+expr+":s=44100:d="+strconv.Itoa(segundos))
}

// pcm decodifica el audio de un mp4 a mono de 16 kHz.
func (c *caso) pcm(mp4 []byte) []float64 {
	c.t.Helper()
	ruta := filepath.Join(c.dir, "salida.mp4")
	os.WriteFile(ruta, mp4, 0o600)
	raw, err := exec.Command(c.ff, "-v", "error", "-i", ruta, "-map", "0:a:0", "-ac", "1", "-ar", "16000", "-f", "s16le", "-").Output()
	if err != nil {
		c.t.Fatal(err)
	}
	out := make([]float64, len(raw)/2)
	for i := range out {
		out[i] = float64(int16(binary.LittleEndian.Uint16(raw[2*i:]))) / 32768
	}
	return out
}

// primero es el segundo donde la señal pasa la amplitud dada.
func primero(p []float64, amplitud float64) float64 {
	for i, v := range p {
		if math.Abs(v) > amplitud {
			return float64(i) / 16000
		}
	}
	return -1
}

// duraciones devuelve lo que dura la imagen y lo que dura el audio del mp4.
func (c *caso) duraciones(mp4 []byte) (video, audio float64) {
	c.t.Helper()
	ruta := filepath.Join(c.dir, "dur.mp4")
	os.WriteFile(ruta, mp4, 0o600)
	for _, p := range []struct {
		mapa string
		en   *float64
	}{{"0:v:0", &video}, {"0:a:0", &audio}} {
		solo := filepath.Join(c.dir, "solo.mp4")
		if out, err := exec.Command(c.ff, "-y", "-v", "error", "-i", ruta, "-map", p.mapa, "-c", "copy", solo).CombinedOutput(); err != nil {
			c.t.Fatalf("%v %s", err, out)
		}
		info, err := c.h.sondear(context.Background(), solo)
		if err != nil {
			c.t.Fatal(err)
		}
		*p.en = info.segundos
	}
	return video, audio
}

func (c *caso) unir(audio []byte, tramo Tramo, dura float64) []byte {
	c.t.Helper()
	mp4, seg, err := c.h.VideoDeImagenYAudio(context.Background(), c.foto, audio, tramo)
	if err != nil {
		c.t.Fatal(err)
	}
	v, a := c.duraciones(mp4)
	if math.Abs(a-dura) > 0.15 || math.Abs(v-a) > 0.3 || math.Abs(float64(seg)-dura) > 0.8 {
		c.t.Errorf("dura %.2f: video %.2f, audio %.2f, informados %d", dura, v, a, seg)
	}
	return mp4
}

// El silencio del principio (con ruido leve) se saca y quedan unos 50 ms antes del primer sonido.
func TestUnirSacaElSilencioInicial(t *testing.T) {
	c := nuevoCaso(t)
	expr := "'if(lt(t,3)," + ruidoLeve + ",0.3*sin(2*PI*440*t))'"
	for _, nombre := range []string{"a.mp3", "a.ogg", "a.m4a", "a.wav"} {
		t.Run(nombre, func(t *testing.T) {
			c.t = t
			mp4 := c.unir(c.sonido(nombre, expr, 8), Tramo{}, 5.05)
			if en := primero(c.pcm(mp4), 0.05); math.Abs(en-0.05) > 0.15 {
				t.Errorf("el sonido empieza en %.3f s", en)
			}
		})
	}
}

func TestUnirSilencios(t *testing.T) {
	c := nuevoCaso(t)
	for nombre, k := range map[string]struct {
		expr string
		dura float64
	}{
		"sin silencio":    {"0.3*sin(2*PI*440*t)", 6},
		"silencio corto":  {"'if(lt(t,0.2),0,0.3*sin(2*PI*440*t))'", 6},
		"pausa del medio": {"'if(between(t,2,4),0,0.3*sin(2*PI*440*t))'", 6},
		"silencio final":  {"'if(lt(t,3),0.3*sin(2*PI*440*t),0)'", 6},
		"todo silencio":   {"'" + ruidoLeve + "'", 6},
		"clic suelto":     {"'if(between(t,0.5,0.505),0.5,if(lt(t,2),0,0.3*sin(2*PI*440*t)))'", 4.05},
		// sube de a poco desde el segundo 2: se escucha (-45 dB) cerca de 2,1
		"entrada suave": {"'if(lt(t,2),0,0.3*min(1,(t-2)/4)*sin(2*PI*440*t))'", 3.95},
		"sonido bajo":   {"'if(lt(t,2)," + ruidoLeve + ",0.012*sin(2*PI*440*t))'", 4.05},
	} {
		t.Run(nombre, func(t *testing.T) {
			c.t = t
			c.unir(c.sonido("s.wav", k.expr, 6), Tramo{}, k.dura)
		})
	}
}

// El tramo elegido manda sobre el silencio: se arranca exactamente ahí. El audio cambia de volumen en
// cada tramo para saber qué parte quedó.
func TestUnirTramoElegido(t *testing.T) {
	c := nuevoCaso(t)
	// silencio hasta 2 s, fuerte desde 70 s hasta 80 s, medio en el resto
	expr := "'if(lt(t,2),0,if(between(t,70,80),0.6,0.1)*sin(2*PI*440*t))'"
	for _, nombre := range []string{"t.mp3", "t.m4a", "t.ogg", "vbr.mp3"} {
		t.Run(nombre, func(t *testing.T) {
			c.t = t
			var audio []byte
			if nombre == "vbr.mp3" {
				audio = c.gen(nombre, "-f", "lavfi", "-i", "aevalsrc="+expr+":s=44100:d=90", "-q:a", "4")
			} else {
				audio = c.sonido(nombre, expr, 90)
			}
			// desde el principio: el silencio se queda
			p := c.pcm(c.unir(audio, Tramo{Fijo: true}, 90))
			if en := primero(p, 0.05); math.Abs(en-2) > 0.15 {
				t.Errorf("con 0:00 el sonido empieza en %.3f s", en)
			}
			// 1:05 en adelante: lo fuerte empieza a los 5 s
			p = c.pcm(c.unir(audio, Tramo{Desde: 65, Fijo: true}, 25))
			if en := primero(p, 0.3); math.Abs(en-5) > 0.15 {
				t.Errorf("desde 1:05: lo fuerte empieza en %.3f s", en)
			}
			// 1:00 a 1:15: lo fuerte va de 10 s al final
			p = c.pcm(c.unir(audio, Tramo{Desde: 60, Hasta: 75, Fijo: true}, 15))
			if en := primero(p, 0.3); math.Abs(en-10) > 0.15 {
				t.Errorf("1:00-1:15: lo fuerte empieza en %.3f s", en)
			}
			// final más allá de la duración: hasta donde hay
			c.unir(audio, Tramo{Desde: 85, Hasta: 200, Fijo: true}, 5)
		})
	}
}

func TestUnirTramoYTopes(t *testing.T) {
	c := nuevoCaso(t)
	largo := c.gen("l.mp3", "-f", "lavfi", "-i", "anullsrc=r=8000:cl=mono:d=660", "-b:a", "16k")
	ctx := context.Background()
	if _, _, err := c.h.VideoDeImagenYAudio(ctx, c.foto, largo, Tramo{}); err == nil {
		t.Error("11 minutos sin tramo tendría que fallar")
	}
	c.unir(largo, Tramo{Desde: 600, Fijo: true}, 60)
	if _, _, err := c.h.VideoDeImagenYAudio(ctx, c.foto, largo, Tramo{Desde: 700, Fijo: true}); err == nil {
		t.Error("un inicio después del final tendría que fallar")
	}
}

// El sticker con sonido sale del video de pocos fps sin achicarse.
func TestUnirStickerConSonido(t *testing.T) {
	c := nuevoCaso(t)
	mp4 := c.unir(c.sonido("n.ogg", "0.3*sin(2*PI*440*t)", 7), Tramo{}, 7)
	webp, ogg, err := c.h.StickerConSonido(context.Background(), mp4)
	if err != nil || len(ogg) == 0 || len(webp) > maxConSonido {
		t.Fatalf("sticker: %d bytes, %v", len(webp), err)
	}
	if anim, err := tieneAnimacion(webp); err != nil || !anim {
		t.Fatalf("animado=%v %v", anim, err)
	}
	if ancho, alto, err := DimensionesWebP(webp); err != nil || ancho != lado || alto != lado {
		t.Errorf("sticker de %dx%d (%v)", ancho, alto, err)
	}
}

// El AAC en m4a se copia sin recomprimir; el resto se recodifica. El video se puede adelantar.
func TestUnirCopiaElAACyPermiteAdelantar(t *testing.T) {
	c := nuevoCaso(t)
	for nombre, copiable := range map[string]bool{"a.m4a": true, "a.mp3": false, "a.aac": false, "a.ogg": false} {
		ruta := filepath.Join(c.dir, nombre)
		c.sonido(nombre, "0.3*sin(2*PI*440*t)", 25)
		info, err := c.h.sondear(context.Background(), ruta)
		if err != nil || info.aacCopiable != copiable {
			t.Errorf("%s: copiable=%v %v", nombre, info.aacCopiable, err)
		}
	}
	audio, _ := os.ReadFile(filepath.Join(c.dir, "a.m4a"))
	ruta := filepath.Join(c.dir, "largo.mp4")
	os.WriteFile(ruta, c.unir(audio, Tramo{}, 25), 0o600)
	for _, en := range []string{"5", "17", "24"} {
		px, err := exec.Command(c.ff, "-v", "error", "-ss", en, "-i", ruta, "-frames:v", "1",
			"-vf", "scale=8:8", "-f", "rawvideo", "-pix_fmt", "gray", "-").Output()
		if err != nil || len(px) != 64 {
			t.Errorf("cuadro en %s: %d bytes, %v", en, len(px), err)
		}
	}
}
