package ayuda

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func mismoJSON(t *testing.T, a, b Configuracion) bool {
	t.Helper()
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}

func TestPredeterminadaEsValida(t *testing.T) {
	if err := Validar(Predeterminada()); err != nil {
		t.Fatalf("la configuración de fábrica no es válida: %v", err)
	}
	d := Predeterminada()
	if !d.Activo || d.Titulo != "Ayuda de {bot}" || d.Estilos.Titulo != "sans_negrita" ||
		d.Estilos.Categorias != "normal" || d.Estilos.Descripciones != "normal" ||
		d.Alias != "uno" || d.Distribucion != "amplia" || d.LimiteCaracteres != 1000 ||
		!d.Enlace.Activo || d.Enlace.Texto != "Guía y descargas:" ||
		d.Mostrar.Nombre || !d.Mostrar.Version || !d.Mostrar.TiempoEncendido ||
		d.Mostrar.Estado || d.Mostrar.EncendidoDesde || d.Mostrar.CantidadComandos {
		t.Errorf("valores por defecto inesperados: %+v", d)
	}
}

func TestAbrirCreaArchivoConDefectos(t *testing.T) {
	dir := t.TempDir()
	a, err := Abrir(dir)
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ayuda.json")); err != nil {
		t.Fatalf("no se creó ayuda.json: %v", err)
	}
	if !mismoJSON(t, a.Config(), Predeterminada()) {
		t.Errorf("la configuración inicial no son los valores por defecto")
	}
	b, err := Abrir(dir)
	if err != nil || !mismoJSON(t, b.Config(), Predeterminada()) {
		t.Errorf("reabrir: err=%v", err)
	}
}

func TestArchivoRotoDaDefectosYNoPisa(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "ayuda.json")
	roto := `{ "titulo": "Hola", `
	if err := os.WriteFile(ruta, []byte(roto), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := Abrir(dir)
	if err == nil {
		t.Fatal("con JSON roto, Abrir debe devolver error")
	}
	if !mismoJSON(t, a.Config(), Predeterminada()) {
		t.Errorf("con JSON roto debe usar los valores por defecto")
	}
	if err := a.Guardar(Predeterminada()); err == nil {
		t.Error("Guardar no debe escribir mientras el archivo esté roto")
	}
	if datos, _ := os.ReadFile(ruta); string(datos) != roto {
		t.Error("el archivo roto fue modificado")
	}
	if err := os.WriteFile(ruta, []byte(`{"titulo": "Arreglado"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.Recargar(); err != nil {
		t.Fatalf("Recargar con el archivo corregido: %v", err)
	}
	if a.Config().Titulo != "Arreglado" {
		t.Errorf("Recargar no tomó el título corregido: %q", a.Config().Titulo)
	}
}

func TestValorInvalidoEnArchivoDaDefectos(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ayuda.json"), []byte(`{"limite_caracteres": 10}`), 0o644)
	a, err := Abrir(dir)
	if !errors.Is(err, ErrConfiguracion) {
		t.Fatalf("limite_caracteres 10 debe dar ErrConfiguracion, dio %v", err)
	}
	if a.Config().LimiteCaracteres != 1000 {
		t.Errorf("con valor inválido debe quedar el de fábrica, quedó %d", a.Config().LimiteCaracteres)
	}
}

func TestCamposFaltantesYExtrasSeRespetan(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ayuda.json"), []byte(`{"titulo": "Mi ayuda", "otra_cosa": 1, "enlace": {"activo": false}}`), 0o644)
	a, err := Abrir(dir)
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	c := a.Config()
	if c.Titulo != "Mi ayuda" || c.Enlace.Activo || c.Enlace.URL == "" || !c.Mostrar.Version {
		t.Errorf("merge de campos incorrecto: %+v", c)
	}
}

func TestGuardarInvalidoNoCambiaNada(t *testing.T) {
	dir := t.TempDir()
	a, _ := Abrir(dir)
	malo := a.Config()
	malo.Distribucion = "en_columnas"
	err := a.Guardar(malo)
	if !errors.Is(err, ErrConfiguracion) {
		t.Fatalf("error = %v, quiero ErrConfiguracion", err)
	}
	if !strings.Contains(err.Error(), "distribucion") {
		t.Errorf("el error no nombra el campo: %v", err)
	}
	if a.Config().Distribucion != "amplia" {
		t.Error("la memoria cambió pese al error")
	}
}

func TestGuardarYReabrir(t *testing.T) {
	dir := t.TempDir()
	a, _ := Abrir(dir)
	c := a.Config()
	c.Titulo = "Hola {bot} {comandos}"
	c.Distribucion = "compacta"
	c.Banner = Banner{Tipo: "gif", Archivo: "abc123"}
	c.CategoriasOrden = []string{"juegos"}
	if err := a.Guardar(c); err != nil {
		t.Fatalf("Guardar: %v", err)
	}
	b, err := Abrir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !mismoJSON(t, b.Config(), c) {
		t.Errorf("al reabrir cambió la configuración:\n%+v\n%+v", b.Config(), c)
	}
}

func TestValidarCasosInvalidos(t *testing.T) {
	casos := map[string]func(c *Configuracion){
		"banner tipo raro":          func(c *Configuracion) { c.Banner.Tipo = "video" },
		"banner sin archivo":        func(c *Configuracion) { c.Banner = Banner{Tipo: "imagen"} },
		"banner archivo con barras": func(c *Configuracion) { c.Banner = Banner{Tipo: "imagen", Archivo: "../x"} },
		"titulo vacio":              func(c *Configuracion) { c.Titulo = "  " },
		"titulo largo":              func(c *Configuracion) { c.Titulo = strings.Repeat("a", 201) },
		"comodin desconocido":       func(c *Configuracion) { c.Titulo = "Hola {xyz}" },
		"comodin en pie":            func(c *Configuracion) { c.Pie = "{nombre}" },
		"estilo desconocido":        func(c *Configuracion) { c.Estilos.Titulo = "gotico" },
		"acentos raros":             func(c *Configuracion) { c.Estilos.Acentos = "quitar" },
		"formato raro":              func(c *Configuracion) { c.ComandosFormato = "negrita" },
		"alias raro":                func(c *Configuracion) { c.Alias = "algunos" },
		"categoria desconocida":     func(c *Configuracion) { c.CategoriasOrden = []string{"magia"} },
		"categoria repetida":        func(c *Configuracion) { c.CategoriasOcultas = []string{"juegos", "juegos"} },
		"url sin https":             func(c *Configuracion) { c.Enlace.URL = "ftp://x.y" },
		"url con espacios":          func(c *Configuracion) { c.Enlace.URL = "https://x y" },
		"texto de enlace largo":     func(c *Configuracion) { c.Enlace.Texto = strings.Repeat("x", 101) },
		"limite bajo":               func(c *Configuracion) { c.LimiteCaracteres = 299 },
		"limite alto":               func(c *Configuracion) { c.LimiteCaracteres = 4001 },
	}
	for nombre, mut := range casos {
		c := Predeterminada()
		mut(&c)
		if err := Validar(c); !errors.Is(err, ErrConfiguracion) {
			t.Errorf("%s: Validar no rechazó la configuración (err=%v)", nombre, err)
		}
	}
	c := Predeterminada()
	c.Enlace.Activo = false
	c.Enlace.URL = "no es url"
	if err := Validar(c); err != nil {
		t.Errorf("con el enlace apagado, la URL no se valida: %v", err)
	}
}

func TestNormalizarArreglaLoInvalido(t *testing.T) {
	c := Predeterminada()
	c.Distribucion = "x"
	c.Estilos.Titulo = "nope"
	c.LimiteCaracteres = 50
	c.Enlace.URL = "mal"
	c.CategoriasOrden = []string{"magia", "juegos", "juegos"}
	n := normalizar(c)
	if n.Distribucion != "amplia" || n.Estilos.Titulo != "sans_negrita" || n.LimiteCaracteres != 300 {
		t.Errorf("normalizar no corrigió: %+v", n)
	}
	if n.Enlace.Activo || !reflect.DeepEqual(n.CategoriasOrden, []string{"juegos"}) {
		t.Errorf("enlace o categorías no normalizados: %+v", n)
	}
}
