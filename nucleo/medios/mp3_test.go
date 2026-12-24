package medios

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMp3(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("sin ffmpeg")
	}
	generar := func(args ...string) []byte {
		salida := filepath.Join(t.TempDir(), "v.mp4")
		args = append([]string{"-v", "error", "-y"}, append(args, salida)...)
		if out, err := exec.Command(ff, args...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		datos, err := os.ReadFile(salida)
		if err != nil {
			t.Fatal(err)
		}
		return datos
	}
	h := &Herramientas{FFmpeg: ff, Temp: t.TempDir()}
	conSonido := generar("-f", "lavfi", "-i", "testsrc=d=3:s=128x128", "-f", "lavfi", "-i", "sine=d=3", "-shortest")
	mp3, seg, err := h.Mp3(context.Background(), conSonido)
	if err != nil || seg != 3 || !strings.HasPrefix(string(mp3), "ID3\x03") {
		t.Fatalf("seg=%d err=%v n=%d", seg, err, len(mp3))
	}
	ruta := filepath.Join(t.TempDir(), "a.mp3")
	if err := os.WriteFile(ruta, mp3, 0o600); err != nil {
		t.Fatal(err)
	}
	info, _ := exec.Command(ff, "-hide_banner", "-i", ruta).CombinedOutput()
	for _, s := range []string{"Audio: mp3", "44100 Hz", "stereo", "128 kb/s"} {
		if !strings.Contains(string(info), s) {
			t.Errorf("falta %q en %s", s, info)
		}
	}
	if strings.Contains(string(info), "Video:") {
		t.Error("quedó video")
	}
	mudo := generar("-f", "lavfi", "-i", "testsrc=d=1:s=128x128")
	if _, _, err := h.Mp3(context.Background(), mudo); err == nil {
		t.Error("un video mudo debía fallar")
	}
}
