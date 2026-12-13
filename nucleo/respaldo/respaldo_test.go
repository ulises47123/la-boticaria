package respaldo

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/propios"
	"laboticaria/nucleo/wa"
)

// entorno es una instalación completa en una carpeta temporal, con sus módulos reales.
type entorno struct {
	dir     string
	bot     *bot.Bot
	ia      *ia.Motor
	ayuda   *ayuda.Almacen
	juegos  *juegos.Motor
	propios *propios.Almacen
	svc     *Servicio
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	dir := t.TempDir()
	cli, err := wa.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cli.Cerrar)
	b := bot.Nuevo(bot.Opciones{
		Enviador:   cli,
		Config:     bot.Config{Responder: bot.ResponderTodos, Reacciones: bot.ReaccionesPorDefecto()},
		RutaConfig: filepath.Join(dir, "config.json"),
		Reloj:      time.Now,
	})
	motorIA, err := ia.Nuevo(filepath.Join(dir, "ia.json"))
	if err != nil {
		t.Fatal(err)
	}
	ay, err := ayuda.Abrir(filepath.Join(dir, "ayuda"))
	if err != nil {
		t.Fatal(err)
	}
	jg, err := juegos.Abrir(filepath.Join(dir, "juegos"))
	if err != nil {
		t.Fatal(err)
	}
	pr, err := propios.Abrir(filepath.Join(dir, "propios"), nil)
	if err != nil {
		t.Fatal(err)
	}
	e := &entorno{dir: dir, bot: b, ia: motorIA, ayuda: ay, juegos: jg, propios: pr}
	e.svc = Nuevo(Opciones{Carpeta: dir, Version: "1.3.0", Bot: b, IA: motorIA, Ayuda: ay, Juegos: jg, Propios: pr})
	return e
}

// configurarOrigen le pone datos a todos los módulos, para que el respaldo tenga algo que copiar.
func configurarOrigen(t *testing.T, e *entorno) {
	t.Helper()
	if err := e.bot.ReemplazarConfig(bot.Config{
		Responder: bot.ResponderLista, Permitidos: []string{"5491111111111@s.whatsapp.net"},
		Prefijos: []string{"!"}, PaqueteNombre: "Mi paquete", PaqueteAutor: "Yo",
		Administradores: []string{"5492222222222"}, Pausado: true, Reacciones: bot.ReaccionesPorDefecto(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.ia.ReemplazarConfig(ia.Config{
		Activo: true, Nombre: "Pepe", PromptActivo: "normal",
		Prompts:         []ia.Prompt{{ID: "normal", Nombre: "Normal", Texto: "Sos {bot}"}, {ID: "seria", Nombre: "Seria", Texto: "Sos seria"}},
		Claves:          []ia.Clave{{ID: "k1", Proveedor: "groq", Etiqueta: "Mi clave", Clave: "gsk_clave_de_prueba_1234", Modelo: "modelo-x", Activa: true}},
		MemoriaMensajes: 7, MemoriaMinutos: 30, LimiteDiario: 3, MaxTokens: 300, Temperatura: 0.5,
	}, false); err != nil {
		t.Fatal(err)
	}
	cfg := e.ayuda.Config()
	cfg.Titulo = "Ayuda de prueba"
	if err := e.ayuda.Guardar(cfg); err != nil {
		t.Fatal(err)
	}
	if err := e.juegos.PonerAjustesJSON([]byte(`{"diario":{"premio":777}}`)); err != nil {
		t.Fatal(err)
	}
	if err := e.juegos.PonerEconomiaJSON([]byte(`{"123@g.us":{"111":{"mano":50,"banco":300,"esperas":{}}}}`)); err != nil {
		t.Fatal(err)
	}
	img, err := e.propios.Agregar(context.Background(), propios.TipoImagen, "foto.png", bytes.NewReader(pngPrueba(t)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.propios.Guardar(propios.Comando{Nombre: "Hola", Tipo: propios.TipoRespuesta, Disparos: []string{"hola"},
		Textos: []string{"Hola {nombre}!"}, Imagenes: []string{img.ID}, Activo: true}); err != nil {
		t.Fatal(err)
	}
}

// estado devuelve, módulo por módulo, cómo está la configuración (para comparar antes y después).
func estado(t *testing.T, e *entorno) map[string]string {
	t.Helper()
	aj, err := e.juegos.AjustesJSON()
	if err != nil {
		t.Fatal(err)
	}
	ec, err := e.juegos.EconomiaJSON()
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"bot":      jsonDe(t, e.bot.ConfigCompleta()),
		"ia":       jsonDe(t, e.ia.ConfigCompleta()),
		"ayuda":    jsonDe(t, e.ayuda.Config()),
		"juegos":   string(aj),
		"economia": string(ec),
		"propios":  jsonDe(t, e.propios.Comandos()) + jsonDe(t, e.propios.Archivos("")),
	}
}

func jsonDe(t *testing.T, v any) string {
	t.Helper()
	d, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(d)
}

func pngPrueba(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	img.Set(2, 2, color.RGBA{0, 128, 255, 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// exportar escribe el respaldo de s en un archivo temporal y devuelve su ruta.
func exportar(t *testing.T, s *Servicio, claves, economia bool) string {
	t.Helper()
	var buf bytes.Buffer
	if err := s.Exportar(&buf, claves, economia, false, false); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "respaldo.zip")
	if err := os.WriteFile(ruta, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

type entrada struct{ nombre, contenido string }

// zipManual arma un zip a mano (para probar los rechazos) y devuelve su ruta.
func zipManual(t *testing.T, entradas ...entrada) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entradas {
		w, err := zw.Create(e.nombre)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.contenido)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "manual.zip")
	if err := os.WriteFile(ruta, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func manifiesto(formato int, partes ...string) entrada {
	d, _ := json.Marshal(map[string]any{"formato": formato, "app": "1.3.0", "creado": "2026-12-12T15:04:05-03:00",
		"partes": partes, "ia_con_claves": false})
	return entrada{"manifiesto.json", string(d)}
}

// esEstado comprueba que err sea un *Error con ese código HTTP.
func esEstado(t *testing.T, err error, estado int) *Error {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error = %v; quería un *Error con estado %d", err, estado)
	}
	if e.Estado != estado {
		t.Fatalf("estado = %d (%s); quería %d", e.Estado, e.Texto, estado)
	}
	return e
}

// fallaJuegos es el motor de juegos real, pero con PonerAjustesJSON fallando: sirve para probar el deshacer.
type fallaJuegos struct{ Juegos }

func (f fallaJuegos) PonerAjustesJSON([]byte) error { return errors.New("fallo de prueba") }

func TestIdaYVueltaCompleta(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, true, true)

	an, err := origen.svc.Analizar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range an.Partes {
		ids = append(ids, p.ID)
	}
	if want := []string{"bot", "ia", "ayuda", "juegos", "economia", "propios"}; !slices.Equal(ids, want) {
		t.Fatalf("partes = %v; quería %v", ids, want)
	}
	if an.Formato != 2 || an.App != "1.3.0" || !an.IAConClaves {
		t.Errorf("análisis = %+v", an)
	}

	destino := nuevoEntorno(t)
	aplicadas, err := destino.svc.Importar(ruta, []string{"propios", "economia", "juegos", "ayuda", "ia", "bot"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(aplicadas, ids) {
		t.Errorf("aplicadas = %v; quería %v (orden fijo)", aplicadas, ids)
	}
	quiero, tengo := estado(t, origen), estado(t, destino)
	for parte, v := range quiero {
		if tengo[parte] != v {
			t.Errorf("la parte %s no quedó igual:\nquería %s\ntengo  %s", parte, v, tengo[parte])
		}
	}
	// los archivos de la biblioteca tienen que estar en el destino
	for _, f := range destino.propios.Archivos("") {
		if _, ok := destino.propios.Ruta(f.ID); !ok {
			t.Errorf("falta el archivo %s en el destino", f.ID)
		}
	}
}

func TestSinClavesConservaLasDelDestino(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, false, false)

	an, err := origen.svc.Analizar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if an.IAConClaves || !strings.Contains(an.Partes[1].Detalle, "sin claves") {
		t.Errorf("análisis de la IA = %+v", an.Partes[1])
	}

	destino := nuevoEntorno(t)
	if _, err := destino.svc.Importar(ruta, []string{"ia"}); err != nil {
		t.Fatal(err)
	}
	cfg := destino.ia.ConfigCompleta()
	if cfg.Nombre != "Pepe" {
		t.Errorf("el nombre no se reemplazó: %q", cfg.Nombre)
	}
	if len(cfg.Claves) != 0 {
		t.Errorf("el destino no tenía claves y quedaron %d", len(cfg.Claves))
	}

	// ahora el destino tiene su propia clave: tiene que sobrevivir a una importación sin claves
	if _, err := destino.ia.AgregarClave("openrouter", "Mía", "sk-or-clave-propia-9999", "", ""); err != nil {
		t.Fatal(err)
	}
	clave := destino.ia.ConfigCompleta().Claves[0]
	if _, err := destino.svc.Importar(ruta, []string{"ia"}); err != nil {
		t.Fatal(err)
	}
	cfg = destino.ia.ConfigCompleta()
	if len(cfg.Claves) != 1 || cfg.Claves[0].ID != clave.ID || cfg.Claves[0].Clave != clave.Clave {
		t.Errorf("las claves del destino no se conservaron: %+v", cfg.Claves)
	}
}

func TestConClavesSeReemplazan(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, true, false)

	destino := nuevoEntorno(t)
	if _, err := destino.ia.AgregarClave("openrouter", "Mía", "sk-or-clave-propia-9999", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := destino.svc.Importar(ruta, []string{"ia"}); err != nil {
		t.Fatal(err)
	}
	cfg := destino.ia.ConfigCompleta()
	if len(cfg.Claves) != 1 || cfg.Claves[0].ID != "k1" || cfg.Claves[0].Clave != "gsk_clave_de_prueba_1234" {
		t.Errorf("las claves no se reemplazaron por las del respaldo: %+v", cfg.Claves)
	}
}

func TestEconomiaSoloConEconomia1(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)

	sinEconomia := exportar(t, origen.svc, false, false)
	an, err := origen.svc.Analizar(sinEconomia)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range an.Partes {
		if p.ID == ParteEconomia {
			t.Errorf("sin economia=1 no debería venir la economía")
		}
	}
	destino := nuevoEntorno(t)
	if _, err := destino.svc.Importar(sinEconomia, []string{"economia"}); err == nil {
		t.Errorf("pedir la economía de un respaldo sin ella tendría que dar error")
	} else {
		esEstado(t, err, 400)
	}

	conEconomia := exportar(t, origen.svc, false, true)
	an, err = origen.svc.Analizar(conEconomia)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(an.Partes, func(p ParteAnalisis) bool { return p.ID == ParteEconomia }) {
		t.Errorf("con economia=1 tendría que venir la economía: %+v", an.Partes)
	}
}

func TestZipConSesionDbRechazaTodo(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := zipManual(t, manifiesto(2, "bot"), entrada{"bot/config.json", `{"responder":"todos"}`}, entrada{"sesion.db", "datos de WhatsApp"})

	destino := nuevoEntorno(t)
	antes := estado(t, destino)
	_, err := destino.svc.Analizar(ruta)
	esEstado(t, err, 400)
	_, err = destino.svc.Importar(ruta, []string{"bot"})
	esEstado(t, err, 400)
	if !slices.Equal(mapaValores(antes), mapaValores(estado(t, destino))) {
		t.Errorf("el destino cambió con un zip rechazado")
	}
}

func mapaValores(m map[string]string) []string {
	var out []string
	for _, k := range []string{"bot", "ia", "ayuda", "juegos", "economia", "propios"} {
		out = append(out, m[k])
	}
	return out
}

func TestRutaConDosPuntosRechaza(t *testing.T) {
	ruta := zipManual(t, manifiesto(2, "bot"), entrada{"bot/config.json", `{}`}, entrada{"../fuera.json", "x"})
	_, err := nuevoEntorno(t).svc.Analizar(ruta)
	esEstado(t, err, 400)
}

func TestFormatoTresRechaza(t *testing.T) {
	ruta := zipManual(t, manifiesto(3, "bot"), entrada{"bot/config.json", `{}`})
	_, err := nuevoEntorno(t).svc.Analizar(ruta)
	e := esEstado(t, err, 400)
	if !strings.Contains(e.Texto, "versión más nueva") {
		t.Errorf("texto = %q", e.Texto)
	}
}

func TestZipViejoDeComandosPropios(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	viejo := filepath.Join(t.TempDir(), "viejo.zip")
	f, err := os.Create(viejo)
	if err != nil {
		t.Fatal(err)
	}
	if err := origen.propios.Exportar(f); err != nil {
		t.Fatal(err)
	}
	f.Close()

	destino := nuevoEntorno(t)
	an, err := destino.svc.Analizar(viejo)
	if err != nil {
		t.Fatal(err)
	}
	if an.Formato != 1 || len(an.Partes) != 1 || an.Partes[0].ID != PartePropios {
		t.Fatalf("análisis del zip viejo = %+v", an)
	}
	aplicadas, err := destino.svc.Importar(viejo, []string{"propios"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(aplicadas, []string{"propios"}) {
		t.Errorf("aplicadas = %v", aplicadas)
	}
	if n := len(destino.propios.Comandos()); n != len(origen.propios.Comandos()) {
		t.Errorf("comandos = %d; quería %d", n, len(origen.propios.Comandos()))
	}
}

func TestParteAusenteDa400(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, false, false)
	destino := nuevoEntorno(t)
	_, err := destino.svc.Importar(ruta, []string{"bot"})
	if err != nil {
		t.Fatal(err)
	}
	zipSoloBot := zipManual(t, manifiesto(2, "bot"), entrada{"bot/config.json", `{}`})
	_, err = destino.svc.Importar(zipSoloBot, []string{"ia"})
	esEstado(t, err, 400)
}

func TestFallaIntermediaDeshaceLoAplicado(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, true, true)

	destino := nuevoEntorno(t)
	if err := destino.bot.ReemplazarConfig(bot.Config{Responder: bot.ResponderTodos, Prefijos: []string{"."},
		Reacciones: bot.ReaccionesPorDefecto()}); err != nil {
		t.Fatal(err)
	}
	if err := destino.ayuda.Guardar(ayuda.Predeterminada()); err != nil {
		t.Fatal(err)
	}
	// el servicio del destino, con juegos que fallan al aplicar: bot, ia y ayuda ya estarán aplicados
	svc := Nuevo(Opciones{Carpeta: destino.dir, Version: "1.3.0", Bot: destino.bot, IA: destino.ia,
		Ayuda: destino.ayuda, Juegos: fallaJuegos{destino.juegos}, Propios: destino.propios})
	antes := estado(t, destino)

	aplicadas, err := svc.Importar(ruta, []string{"bot", "ia", "ayuda", "juegos", "propios"})
	e := esEstado(t, err, 500)
	if aplicadas != nil {
		t.Errorf("aplicadas = %v; quería nil", aplicadas)
	}
	if !strings.Contains(e.Texto, "Se dejó todo como estaba") {
		t.Errorf("texto = %q", e.Texto)
	}
	despues := estado(t, destino)
	for parte := range antes {
		if antes[parte] != despues[parte] {
			t.Errorf("la parte %s no volvió a su estado:\nantes   %s\ndespués %s", parte, antes[parte], despues[parte])
		}
	}
}

func TestAnalizarNoCambiaNada(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, true, true)

	destino := nuevoEntorno(t)
	antes := estado(t, destino)
	nombresAntes := nombresDir(t, destino.dir)
	an, err := destino.svc.Analizar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	despues := estado(t, destino)
	for parte := range antes {
		if antes[parte] != despues[parte] {
			t.Errorf("Analizar cambió la parte %s", parte)
		}
	}
	if !slices.Equal(nombresAntes, nombresDir(t, destino.dir)) {
		t.Errorf("Analizar dejó archivos: antes %v, después %v", nombresAntes, nombresDir(t, destino.dir))
	}
	for _, p := range an.Partes {
		if p.ID == ParteBot && !strings.Contains(p.Detalle, "administrador") {
			t.Errorf("detalle del bot = %q", p.Detalle)
		}
		// 3 comandos de ejemplo (los crea propios al abrirse) + el de la prueba
		if p.ID == PartePropios && p.Detalle != "4 comandos, 1 archivo" {
			t.Errorf("detalle de propios = %q", p.Detalle)
		}
	}
}

func nombresDir(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}

func TestModuloAusenteDa409(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, false, true)

	destino := nuevoEntorno(t)
	svc := Nuevo(Opciones{Carpeta: destino.dir, Version: "1.3.0", Bot: destino.bot, IA: destino.ia,
		Ayuda: destino.ayuda, Propios: destino.propios})
	_, err := svc.Importar(ruta, []string{"juegos"})
	esEstado(t, err, 409)
	_, err = svc.Importar(ruta, []string{"economia"})
	esEstado(t, err, 409)
}

func TestAyudaConErrorDa409(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, false, false)

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "ayuda"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ayuda", "ayuda.json"), []byte("{ roto"), 0o644); err != nil {
		t.Fatal(err)
	}
	ay, _ := ayuda.Abrir(filepath.Join(dir, "ayuda"))
	svc := Nuevo(Opciones{Carpeta: dir, Ayuda: ay})
	_, err := svc.Importar(ruta, []string{"ayuda"})
	esEstado(t, err, 409)
}

func TestUnaImportacionALaVez(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, false, false)

	destino := nuevoEntorno(t)
	destino.svc.importando.Lock()
	_, err := destino.svc.Importar(ruta, []string{"bot"})
	destino.svc.importando.Unlock()
	esEstado(t, err, 409)
}

func TestPedirPartesInvalidasDa400(t *testing.T) {
	origen := nuevoEntorno(t)
	configurarOrigen(t, origen)
	ruta := exportar(t, origen.svc, false, false)
	destino := nuevoEntorno(t)
	if _, err := destino.svc.Importar(ruta, nil); err != nil {
		esEstado(t, err, 400)
	} else {
		t.Error("sin partes tendría que dar 400")
	}
	_, err := destino.svc.Importar(ruta, []string{"sesion"})
	esEstado(t, err, 400)
}
