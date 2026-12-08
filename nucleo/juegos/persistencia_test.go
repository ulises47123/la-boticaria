package juegos

import (
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPersistenciaYRecarga(t *testing.T) {
	carpeta := t.TempDir()
	m, err := Abrir(carpeta)
	if err != nil {
		t.Fatal(err)
	}
	correr(t, m, ctxEn(ana, inicio), "diario")
	correr(t, m, ctxEn(ana, inicio), "depositar", "200")

	// el archivo queda en el formato del JS: grupo -> persona -> mano/banco/esperas
	datos, err := os.ReadFile(filepath.Join(carpeta, "economia.json"))
	if err != nil {
		t.Fatal(err)
	}
	var crudo map[string]map[string]map[string]any
	if err := json.Unmarshal(datos, &crudo); err != nil {
		t.Fatalf("economia.json no es JSON válido: %v", err)
	}
	cuenta := crudo[grupo][ana]
	if cuenta["mano"] != 300.0 || cuenta["banco"] != 200.0 {
		t.Fatalf("cuenta en disco = %v", cuenta)
	}
	if _, ok := cuenta["esperas"].(map[string]any)["diario"]; !ok {
		t.Fatalf("falta la espera de diario en disco: %v", cuenta)
	}

	// no quedan temporales
	entradas, _ := os.ReadDir(carpeta)
	for _, e := range entradas {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("quedó un temporal: %s", e.Name())
		}
	}

	// recargar: mismo saldo y la espera sigue vigente
	m2, err := Abrir(carpeta)
	if err != nil {
		t.Fatal(err)
	}
	if got := m2.Saldo(ana); got != 500 {
		t.Fatalf("saldo tras recargar = %d, want 500", got)
	}
	r := correr(t, m2, ctxEn(ana, inicio.Add(time.Hour)), "diario")
	if !strings.Contains(r.Texto, "Ya la reclamaste. Volvé en *23 h 0 min*.") {
		t.Fatalf("la espera no persistió: %q", r.Texto)
	}
	if mano, banco := m2.SaldoEn(grupo, ana); mano != 300 || banco != 200 {
		t.Fatalf("SaldoEn = %d/%d", mano, banco)
	}
}

func TestImportarFormatoViejo(t *testing.T) {
	carpeta := t.TempDir()
	viejo := filepath.Join(t.TempDir(), "economia.json")
	// formato real de la boticaria (valores de ejemplo, sin datos de personas)
	contenido := `{"120363000000000001@g.us":{
		"4480070357029@lid":{"mano":67,"banco":0,"esperas":{}},
		"261001622638690@lid":{"mano":0,"banco":986,"esperas":{"trabajar":1795624278222,"robar":1795624868531}}},
		"120363000000000002@g.us":{"5491100000001@lid":{"mano":-5,"banco":10,"esperas":{}}}}`
	if err := os.WriteFile(viejo, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Abrir(carpeta)
	if err != nil {
		t.Fatal(err)
	}
	n, err := m.Importar(viejo)
	if err != nil {
		t.Fatalf("Importar: %v", err)
	}
	if n != 3 {
		t.Errorf("n = %d, want 3", n)
	}
	if got := m.SaldoEn2(grupo, "261001622638690@lid"); got != 986 {
		t.Errorf("banco importado: %v", got)
	}
	if mano, banco := m.SaldoEn("120363000000000002@g.us", "5491100000001@lid"); mano != 0 || banco != 10 {
		t.Errorf("saldo negativo debe quedar en 0: %d/%d", mano, banco)
	}
	if len(m.Avisos()) == 0 {
		t.Error("debería avisar del saldo negativo")
	}
	// el archivo importado queda en disco y se puede seguir usando
	m2, _ := Abrir(carpeta)
	if mano, _ := m2.SaldoEn(grupo, "4480070357029@lid"); mano != 67 {
		t.Errorf("tras recargar mano = %d, want 67", mano)
	}
	if _, err := m.Importar(filepath.Join(carpeta, "no-existe.json")); err == nil {
		t.Error("archivo inexistente debe dar error")
	}
}

func TestAjustesEditadosAMano(t *testing.T) {
	carpeta := t.TempDir()
	m, err := Abrir(carpeta)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Avisos()) != 0 {
		t.Fatalf("primera vez no debería avisar: %v", m.Avisos())
	}
	if _, err := os.Stat(filepath.Join(carpeta, "ajustes.json")); err != nil {
		t.Fatalf("no se creó ajustes.json: %v", err)
	}

	editado := `{
	  "diario": {"premio": 750, "esperaMinutos": 1440},
	  "trabajar": {"min": 300, "max": 220, "esperaMinutos": 30},
	  "crimen": {"acierto": 2},
	  "ruleta": {"ganaNumeroVeces": 1.5},
	  "ranking": {"porPagina": 4},
	  "robar": "no es un objeto"
	}`
	if err := os.WriteFile(filepath.Join(carpeta, "ajustes.json"), []byte(editado), 0o644); err != nil {
		t.Fatal(err)
	}
	m2, err := Abrir(carpeta)
	if err != nil {
		t.Fatal(err)
	}
	avisos := strings.Join(m2.Avisos(), "\n")
	for _, esperado := range []string{"crimen.acierto", "ruleta.ganaNumeroVeces", "trabajar.min", "robar"} {
		if !strings.Contains(avisos, esperado) {
			t.Errorf("falta aviso sobre %s en:\n%s", esperado, avisos)
		}
	}
	if m2.ajustes.DiarioPremio != 750 || m2.ajustes.PorPagina != 4 {
		t.Errorf("valores válidos no se aplicaron: %+v", m2.ajustes)
	}
	if m2.ajustes.CrimenAcierto != 0.55 || m2.ajustes.RuletaGanaNumero != 35 {
		t.Errorf("valores inválidos deberían quedar por defecto: %+v", m2.ajustes)
	}
	if m2.ajustes.TrabajarMin != 60 || m2.ajustes.TrabajarMax != 220 {
		t.Errorf("par min>max debería volver a los valores por defecto: %v %v", m2.ajustes.TrabajarMin, m2.ajustes.TrabajarMax)
	}
	correr(t, m2, ctxEn(ana, inicio), "diario")
	if got := m2.Saldo(ana); got != 750 {
		t.Errorf("diario con premio editado = %d, want 750", got)
	}
}

func TestAjustesJSONRotoUsaDefectos(t *testing.T) {
	carpeta := t.TempDir()
	if err := os.WriteFile(filepath.Join(carpeta, "ajustes.json"), []byte("{no json"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Abrir(carpeta)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Avisos()) == 0 || m.ajustes.DiarioPremio != 500 {
		t.Fatalf("ajustes rotos: avisos=%v premio=%v", m.Avisos(), m.ajustes.DiarioPremio)
	}
}

func TestEconomiaDanadaSeRespalda(t *testing.T) {
	carpeta := t.TempDir()
	ruta := filepath.Join(carpeta, "economia.json")
	if err := os.WriteFile(ruta, []byte(`{"roto":`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Abrir(carpeta)
	if err != nil {
		t.Fatalf("Abrir con economía dañada no debería fallar: %v", err)
	}
	if len(m.Avisos()) == 0 || !strings.Contains(m.Avisos()[0], "dañado") {
		t.Fatalf("avisos = %v", m.Avisos())
	}
	entradas, _ := os.ReadDir(carpeta)
	respaldo := false
	for _, e := range entradas {
		if strings.Contains(e.Name(), ".roto-") {
			respaldo = true
		}
	}
	if !respaldo {
		t.Error("no se guardó el respaldo .roto-")
	}
	correr(t, m, ctxEn(ana, inicio), "diario")
	if m.Saldo(ana) != 500 {
		t.Error("tras el respaldo se debe poder seguir jugando")
	}
}

func TestConcurrenciaNoPierdeMonedas(t *testing.T) {
	m, err := Abrir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m.cuenta(grupo, ana).Mano = 1000
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := Contexto{ChatID: grupo, UsuarioID: ana, EsGrupo: true, Ahora: inicio, Objetivo: beto}
			if _, err := m.Ejecutar(ctx, "pagar", []string{"10"}); err != nil {
				t.Errorf("pagar: %v", err)
			}
		}()
	}
	// en paralelo, otro hilo consulta el saldo y el ranking
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Saldo(ana)
			m.Ejecutar(Contexto{ChatID: grupo, UsuarioID: beto, EsGrupo: true, Ahora: inicio}, "top", nil)
		}()
	}
	wg.Wait()
	mano, _ := m.SaldoEn(grupo, ana)
	if mano != 0 || m.SaldoEn2(grupo, beto) != 1000 {
		t.Fatalf("ana=%d beto=%d; se esperaba 0 y 1000 (sin perder ni duplicar monedas)", mano, m.SaldoEn2(grupo, beto))
	}
	// y lo guardado en disco coincide
	m2, _ := Abrir(m.carpeta)
	if m2.Saldo(beto) != 1000 || m2.Saldo(ana) != 0 {
		t.Fatalf("disco: beto=%d ana=%d", m2.Saldo(beto), m2.Saldo(ana))
	}
}

// SaldoEn2 es el total (mano + banco) de la persona en el grupo, para los tests.
func (m *Motor) SaldoEn2(grupoID, id string) int64 {
	mano, banco := m.SaldoEn(grupoID, id)
	return mano + banco
}

func TestNuncaNegativos(t *testing.T) {
	m := abrirTemp(t)
	r := rand.New(rand.NewSource(7))
	m.PonerAzar(r.Float64)
	gente := []string{ana, beto, "5491100000003@s.whatsapp.net"}
	comandos := []string{"diario", "trabajar", "crimen", "caraocruz", "ruleta", "depositar", "retirar", "pagar", "robar", "top"}
	ahora := inicio
	for i := 0; i < 1000; i++ {
		ahora = ahora.Add(time.Duration(r.Intn(90)) * time.Minute)
		ctx := Contexto{ChatID: grupo, UsuarioID: gente[r.Intn(len(gente))], EsGrupo: true, Ahora: ahora}
		ctx.Objetivo = gente[r.Intn(len(gente))]
		id := comandos[r.Intn(len(comandos))]
		var args []string
		switch id {
		case "caraocruz":
			args = []string{[]string{"todo", "50", "300", "cara", "cruz"}[r.Intn(5)]}
		case "ruleta":
			args = []string{[]string{"rojo", "negro", "17", "0"}[r.Intn(4)], []string{"todo", "10", "250"}[r.Intn(3)]}
		case "depositar", "retirar", "pagar":
			args = []string{[]string{"todo", "40", "1k"}[r.Intn(3)]}
		}
		if _, err := m.Ejecutar(ctx, id, args); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		for g, usuarios := range m.cuentas {
			for u, c := range usuarios {
				if c.Mano < 0 || c.Banco < 0 {
					t.Fatalf("saldo negativo en %s/%s: %d/%d tras %s", g, u, c.Mano, c.Banco, id)
				}
			}
		}
	}
}
