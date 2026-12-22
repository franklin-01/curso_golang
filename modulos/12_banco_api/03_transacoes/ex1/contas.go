// Package contas transfere valores entre contas.
package contas

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

var (
	ErrSaldo = errors.New("saldo insuficiente")
	ErrConta = errors.New("a conta de destino nao existe")
)

func Abrir(arquivo string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(10000)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS contas (id INTEGER PRIMARY KEY, saldo INTEGER NOT NULL);
		CREATE TABLE IF NOT EXISTS registro (id INTEGER PRIMARY KEY, de INTEGER, para INTEGER, valor INTEGER);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Transferir(db *sql.DB, de, para, valor int) error {
	if _, err := db.Exec("INSERT INTO registro (de, para, valor) VALUES (?, ?, ?)", de, para, valor); err != nil {
		return err
	}
	if _, err := db.Exec("UPDATE contas SET saldo = saldo - ? WHERE id = ? AND saldo >= ?", valor, de, valor); err != nil {
		return err
	}
	_, err := db.Exec("UPDATE contas SET saldo = saldo + ? WHERE id = ?", valor, para)
	return err
}
