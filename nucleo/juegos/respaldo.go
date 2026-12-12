package juegos

// Lectura y reemplazo de la economía completa (economia.json) para el respaldo de la configuración.

import (
	"encoding/json"
	"fmt"
)

// EconomiaJSON devuelve las cuentas de todos los grupos en el formato de economia.json.
func (m *Motor) EconomiaJSON() ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return json.Marshal(m.cuentas)
}

// ValidarEconomiaJSON dice si el JSON tiene la forma de economia.json (grupo -> persona -> cuenta).
// No cambia nada.
func ValidarEconomiaJSON(datos []byte) error {
	var cuentas map[string]map[string]*Cuenta
	if err := json.Unmarshal(datos, &cuentas); err != nil {
		return fmt.Errorf("la economía no se entiende (%v)", err)
	}
	return nil
}

// PonerEconomiaJSON reemplaza todas las cuentas por las del JSON y lo guarda en economia.json. Un saldo
// negativo se pone en 0 (igual que en Importar) y queda anotado en Avisos. Si no se puede guardar, las
// cuentas quedan como estaban.
func (m *Motor) PonerEconomiaJSON(datos []byte) error {
	var viejo map[string]map[string]*Cuenta
	if err := json.Unmarshal(datos, &viejo); err != nil {
		return fmt.Errorf("la economía no se entiende (%v)", err)
	}
	nuevas := map[string]map[string]*Cuenta{}
	ajustadas := 0
	for grupo, usuarios := range viejo {
		for usuario, c := range usuarios {
			if c == nil {
				continue
			}
			if c.Mano < 0 || c.Banco < 0 {
				ajustadas++
				c.Mano = max(c.Mano, 0)
				c.Banco = max(c.Banco, 0)
			}
			if c.Esperas == nil {
				c.Esperas = map[string]int64{}
			}
			if nuevas[grupo] == nil {
				nuevas[grupo] = map[string]*Cuenta{}
			}
			nuevas[grupo][normalizarID(usuario)] = c
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	anterior := m.cuentas
	m.cuentas = nuevas
	if err := m.guardarEconomia(); err != nil {
		m.cuentas = anterior
		return err
	}
	if ajustadas > 0 {
		m.avisos = append(m.avisos, fmt.Sprintf("Importar: %d cuenta(s) con saldo negativo se pusieron en 0", ajustadas))
	}
	return nil
}
