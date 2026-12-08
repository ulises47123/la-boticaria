package ayuda

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDescripcionEsUnaSolaLineaSinSangria(t *testing.T) {
	c := Predeterminada()
	c.Distribucion = "amplia"
	d := Datos{NombreBot: "B", Prefijo: ".", Comandos: []Comando{
		{Nombre: "imagen", Descripcion: "Busca una imagen y la manda al chat con todos los datos del pedido completo y más.", Categoria: "basicos"},
	}}
	m := Generar(c, d)
	ls := lineasDe(m.Texto)
	i := -1
	for k, l := range ls {
		if strings.HasPrefix(l, ".imagen") {
			i = k
		}
	}
	if i < 0 || i+1 >= len(ls) {
		t.Fatalf("no encontré el comando:\n%s", m.Texto)
	}
	desc := ls[i+1]
	if !strings.HasPrefix(desc, "_") || !strings.HasSuffix(desc, "_") {
		t.Errorf("la descripción debe ir en cursiva en su propia línea: %q", desc)
	}
	if strings.HasPrefix(desc, " ") {
		t.Errorf("la descripción no lleva sangría: %q", desc)
	}
	if utf8Len(desc) > 70+2 {
		t.Errorf("la descripción pasa de descripcion_max: %d", utf8Len(desc))
	}
}

func TestDescripcionRecortaEnLimiteDePalabra(t *testing.T) {
	texto := "uno dos tres cuatro cinco seis siete ocho nueve diez"
	got := recortarDescripcion(texto, 20)
	if got != "uno dos tres cuatro…" {
		t.Errorf("recorte = %q", got)
	}
	if utf8Len(got) > 20 {
		t.Errorf("el recorte pasa de 20: %d", utf8Len(got))
	}
	if recortarDescripcion("corta", 20) != "corta" {
		t.Error("una descripción corta no debe cambiar")
	}
	if got := recortarDescripcion("supercalifragilisticoexpialidoso", 10); utf8Len(got) > 10 || !strings.HasSuffix(got, "…") {
		t.Errorf("palabra larga sin corte válido: %q", got)
	}
}

func TestDescripcionesFormatos(t *testing.T) {
	cmd := []Comando{{Nombre: "x", Descripcion: "Hola _mundo_ *amigo*", Categoria: "basicos"}}
	casos := []struct {
		formato, est, quiero string
	}{
		{"cursiva", "normal", "_Hola mundo amigo_"},
		{"normal", "normal", "Hola _mundo_ *amigo*"},
		{"cita", "normal", "> Hola _mundo_ *amigo*"},
	}
	for _, k := range casos {
		c := Predeterminada()
		c.DescripcionesFormato = k.formato
		m := Generar(c, Datos{Prefijo: ".", Comandos: cmd})
		if !strings.Contains(m.Texto, k.quiero) {
			t.Errorf("formato %s: falta %q en:\n%s", k.formato, k.quiero, m.Texto)
		}
	}
	c := Predeterminada()
	c.Estilos.Descripciones = "doble_trazo"
	m := Generar(c, Datos{Prefijo: ".", Comandos: cmd})
	for _, l := range lineasDe(m.Texto) {
		if strings.HasPrefix(l, "_") {
			t.Errorf("con estilo Unicode no debe haber cursiva: %q", l)
		}
	}
}

func TestDescripcionMaxConfigurable(t *testing.T) {
	larga := strings.Repeat("palabra ", 40)
	for _, max := range []int{30, 70, 160} {
		c := Predeterminada()
		c.DescripcionMax = max
		m := Generar(c, Datos{Prefijo: ".", Comandos: []Comando{{Nombre: "x", Descripcion: larga, Categoria: "basicos"}}})
		for _, l := range lineasDe(m.Texto) {
			if strings.HasPrefix(l, "_") && utf8Len(l)-2 > max {
				t.Errorf("max %d: descripción de %d", max, utf8Len(l)-2)
			}
		}
	}
	c := Predeterminada()
	c.DescripcionMax = 10
	if err := Validar(c); err == nil {
		t.Error("descripcion_max 10 debe ser inválido")
	}
	c.DescripcionMax = 70
	c.DescripcionesFormato = "negrita"
	if err := Validar(c); err == nil {
		t.Error("descripciones_formato desconocido debe ser inválido")
	}
}

func TestAliasQueNoCabenSeOmiten(t *testing.T) {
	c := Predeterminada()
	c.Alias = "todos"
	m := Generar(c, Datos{Prefijo: ".", Comandos: []Comando{
		{Nombre: "saldo", Alias: []string{"balance", "bal", "coins", "monedas", "dinerooooo"}, Descripcion: "x", Categoria: "basicos"},
	}})
	for _, l := range lineasDe(m.Texto) {
		if strings.HasPrefix(l, ".saldo") && utf8Len(l) > anchoComando {
			t.Errorf("la línea del comando pasa de %d: %q", anchoComando, l)
		}
	}
	if !strings.Contains(m.Texto, ".balance") || strings.Contains(m.Texto, ".dinerooooo") {
		t.Errorf("deben quedar los alias que caben: %s", m.Texto)
	}
}

func TestLineaMasLargaNoCuentaDescripcionesNiURL(t *testing.T) {
	c := Predeterminada()
	c.Saludo = strings.Repeat("saludo largo para probar ", 4)
	m := Generar(c, Datos{Prefijo: ".", Comandos: []Comando{
		{Nombre: "x", Descripcion: strings.Repeat("descripcion ", 10), Categoria: "basicos"},
	}})
	if m.LineaMasLarga > anchoPantalla {
		t.Errorf("LineaMasLarga = %d, quiero <= %d", m.LineaMasLarga, anchoPantalla)
	}
	if m.LineaMasLarga == 0 {
		t.Error("LineaMasLarga no se calculó")
	}
}

func TestCirculadoSoloHastaDoceLetras(t *testing.T) {
	if got := Estilizar("Hola", "circulado"); got == "Hola" {
		t.Error("circulado con 4 letras debe estilizar")
	}
	largo := "Ayuda de La Boticaria"
	if got := Estilizar(largo, "circulado"); got != largo {
		t.Errorf("circulado con más de 12 letras debe quedar sin estilo: %q", got)
	}
	c := Predeterminada()
	c.Estilos.Titulo = "circulado"
	m := Generar(c, Datos{NombreBot: "La Boticaria", Prefijo: "."})
	if !strings.HasPrefix(m.Texto, "*Ayuda de La Boticaria*") {
		t.Errorf("el título largo con circulado debe ir sin estilo: %q", m.Texto)
	}
}

func TestScriptSeMigraNormal(t *testing.T) {
	dir := t.TempDir()
	json := `{"estilos": {"titulo": "script", "categorias": "script", "descripciones": "script", "informacion": "script", "pie": "script", "acentos": "dejar"}}`
	if err := os.WriteFile(filepath.Join(dir, "ayuda.json"), []byte(json), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := Abrir(dir)
	if err != nil {
		t.Fatalf("una configuración con script no debe dar error: %v", err)
	}
	if e := a.Config().Estilos; e.Titulo != "normal" || e.Pie != "normal" {
		t.Errorf("script debe caer a normal: %+v", e)
	}
	for _, e := range Estilos() {
		if e.ID == "script" {
			t.Error("script no debe estar en la lista de estilos")
		}
	}
	if len(Estilos()) != 6 {
		t.Errorf("hay %d estilos, quiero 6", len(Estilos()))
	}
	if err := Validar(Predeterminada()); err != nil {
		t.Fatal(err)
	}
}

func TestNuevosCamposPorDefecto(t *testing.T) {
	c := Predeterminada()
	if c.DescripcionMax != 70 || c.DescripcionesFormato != "cursiva" {
		t.Errorf("valores por defecto: %d %s", c.DescripcionMax, c.DescripcionesFormato)
	}
	// Un valor fuera de rango en Generar no falla: se usa el de fábrica o el límite.
	c.DescripcionMax = 5000
	c.DescripcionesFormato = "rara"
	m := Generar(c, Datos{Prefijo: ".", Comandos: []Comando{{Nombre: "x", Descripcion: "Hola", Categoria: "basicos"}}})
	if !strings.Contains(m.Texto, "_Hola_") {
		t.Errorf("normalización: %s", m.Texto)
	}
}
