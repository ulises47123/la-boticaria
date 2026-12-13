package respaldo

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// recordatoriosDoble guarda los pendientes en memoria, como lo haría el paquete recordatorios.
type recordatoriosDoble struct {
	datos     []byte
	ponerErr  error
	recibidos int
}

func (r *recordatoriosDoble) ExportarJSON() ([]byte, error) { return r.datos, nil }

func (r *recordatoriosDoble) PonerJSON(datos []byte) error {
	r.recibidos++
	if r.ponerErr != nil {
		return r.ponerErr
	}
	r.datos = datos
	return nil
}

// pendientesDeEjemplo es un recordatorios.json con un pendiente.
const pendientesDeEjemplo = `{"version":1,"recordatorios":[{"id":"a1b2c3d4e5f60718","chat":"120363000000000001@g.us",` +
	`"creador":"5491100000002@s.whatsapp.net","nombre_creador":"Ana","texto":"comprar pan",` +
	`"vence":"2026-12-13T12:00:00Z","creado":"2026-12-12T13:00:00Z","intentos":0}]}`

func TestExportarRecordatoriosDesmarcadoPorDefecto(t *testing.T) {
	r := &recordatoriosDoble{datos: []byte(pendientesDeEjemplo)}
	e := nuevoEntorno(t)
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.3", Bot: e.bot, Recordatorios: r})

	ruta := exportar(t, e.svc, false, false)
	an, err := e.svc.Analizar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range an.Partes {
		if p.ID == ParteRecordatorios {
			t.Fatal("sin pedirlo no deben venir los recordatorios")
		}
	}
}

func TestRecordatoriosIdaYVuelta(t *testing.T) {
	r := &recordatoriosDoble{datos: []byte(pendientesDeEjemplo)}
	e := nuevoEntorno(t)
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.3", Bot: e.bot, Recordatorios: r})
	var buf bytes.Buffer
	if err := e.svc.Exportar(&buf, false, false, false, true); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var nombres []string
	for _, f := range zr.File {
		nombres = append(nombres, f.Name)
	}
	if !slices.Contains(nombres, archivoRecordatorios) {
		t.Fatalf("falta %s en el zip: %v", archivoRecordatorios, nombres)
	}
	ruta := filepath.Join(t.TempDir(), "respaldo.zip")
	if err := os.WriteFile(ruta, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	an, err := e.svc.Analizar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var detalle string
	for _, p := range an.Partes {
		if p.ID == ParteRecordatorios {
			detalle = p.Detalle
		}
	}
	if detalle != "1 pendiente" {
		t.Fatalf("detalle de la parte: %q", detalle)
	}

	destino := &recordatoriosDoble{}
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.3", Bot: e.bot, Recordatorios: destino})
	aplicadas, err := e.svc.Importar(ruta, []string{ParteRecordatorios})
	if err != nil {
		t.Fatalf("importar: %v", err)
	}
	if !slices.Contains(aplicadas, ParteRecordatorios) || destino.recibidos != 1 {
		t.Fatalf("aplicadas %v, recibidos %d", aplicadas, destino.recibidos)
	}
	if string(destino.datos) != pendientesDeEjemplo {
		t.Fatalf("los pendientes no volvieron igual: %s", destino.datos)
	}
}

func TestImportarRecordatoriosSinServicioDa409(t *testing.T) {
	r := &recordatoriosDoble{datos: []byte(pendientesDeEjemplo)}
	e := nuevoEntorno(t)
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.3", Bot: e.bot, Recordatorios: r})
	ruta := exportar(t, e.svc, false, false)
	// Mismo zip, pero el celular de destino no tiene recordatorios.
	e.svc = Nuevo(Opciones{Carpeta: e.dir, Version: "1.3.3", Bot: e.bot})
	if _, err := e.svc.Importar(ruta, []string{ParteRecordatorios}); err == nil {
		t.Fatal("sin el servicio, pedir la parte debe fallar con 409")
	}
}
