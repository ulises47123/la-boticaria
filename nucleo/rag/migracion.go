package rag

import (
	"database/sql"
	"fmt"
)

// migrar deja rag.db con el esquema actual. Una base de la versión con bases (fuentes con base_id y columna
// tipo = formato) se reconstruye sin perder nada: cada fuente conserva su id, así su texto sigue en
// textos/<id>.txt, y todas quedan como personales. Es idempotente.
func migrar(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var viejo int
	if err := tx.QueryRow("SELECT COUNT(*) FROM pragma_table_info('fuentes') WHERE name='base_id'").Scan(&viejo); err != nil {
		return err
	}
	if viejo > 0 {
		pasos := []string{
			`CREATE TABLE fuentes_nueva(
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				nombre TEXT NOT NULL,
				formato TEXT NOT NULL,
				alcance TEXT NOT NULL,
				creado INTEGER NOT NULL,
				bytes INTEGER NOT NULL)`,
			`INSERT INTO fuentes_nueva(id, nombre, formato, alcance, creado, bytes)
				SELECT id, nombre, tipo, 'personal', creado, bytes FROM fuentes`,
			`DROP TABLE fuentes`,
			`ALTER TABLE fuentes_nueva RENAME TO fuentes`,
		}
		for _, q := range pasos {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(esquema); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", versionEsquema)); err != nil {
		return err
	}
	return tx.Commit()
}
