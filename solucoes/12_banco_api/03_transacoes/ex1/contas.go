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

// mudar executa um UPDATE que precisa alcancar uma linha; se nao alcanca,
// devolve o erro dado.
func mudar(tx *sql.Tx, nenhuma error, comando string, valores ...any) error {
	r, err := tx.Exec(comando, valores...)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return nenhuma
	}
	return nil
}

// Transferir move o valor e o registra. Em caso de erro, nada muda.
func Transferir(db *sql.DB, de, para, valor int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("INSERT INTO registro (de, para, valor) VALUES (?, ?, ?)", de, para, valor); err != nil {
		return err
	}
	if err := mudar(tx, ErrSaldo, "UPDATE contas SET saldo = saldo - ? WHERE id = ? AND saldo >= ?", valor, de, valor); err != nil {
		return err
	}
	if err := mudar(tx, ErrConta, "UPDATE contas SET saldo = saldo + ? WHERE id = ?", valor, para); err != nil {
		return err
	}
	return tx.Commit()
}
