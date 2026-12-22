package armazem

import (
	"database/sql"
	"errors"
	"fmt"
)

var errVersao = errors.New("o banco e de uma versao mais nova")

func comTx(db *sql.DB, f func(tx *sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func migrar(db *sql.DB, passos []string) error {
	var versao int
	if err := db.QueryRow("PRAGMA user_version").Scan(&versao); err != nil {
		return err
	}
	if versao > len(passos) {
		return errVersao
	}
	for ; versao < len(passos); versao++ {
		err := comTx(db, func(tx *sql.Tx) error {
			if _, err := tx.Exec(passos[versao]); err != nil {
				return err
			}
			_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", versao+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("migracao %d: %w", versao+1, err)
		}
	}
	return nil
}
