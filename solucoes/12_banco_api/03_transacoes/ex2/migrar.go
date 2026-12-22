// Package migrar atualiza as tabelas de um banco SQLite, passo a passo.
package migrar

import (
	"database/sql"
	"errors"
	"fmt"
)

// ErrVersao indica um banco usado por um programa mais novo.
var ErrVersao = errors.New("o banco e de uma versao mais nova")

// Versao diz quantos passos o banco ja recebeu.
func Versao(db *sql.DB) (int, error) {
	var v int
	err := db.QueryRow("PRAGMA user_version").Scan(&v)
	return v, err
}

func executar(db *sql.DB, comandos string, versao int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(comandos); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", versao)); err != nil {
		return err
	}
	return tx.Commit()
}

// Migrar executa os passos que faltam e diz quantos foram.
func Migrar(db *sql.DB, passos []string) (int, error) {
	inicio, err := Versao(db)
	if err != nil {
		return 0, err
	}
	if inicio > len(passos) {
		return 0, ErrVersao
	}
	for i, passo := range passos[inicio:] {
		numero := inicio + i + 1
		if err := executar(db, passo, numero); err != nil {
			return i, fmt.Errorf("migracao %d: %w", numero, err)
		}
	}
	return len(passos) - inicio, nil
}
