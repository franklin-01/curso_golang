package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var passos = []string{
	`CREATE TABLE contas (id INTEGER PRIMARY KEY, dono TEXT NOT NULL, saldo INTEGER NOT NULL CHECK (saldo >= 0));
	 INSERT INTO contas (dono, saldo) VALUES ('Ana', 1000), ('Rui', 0);`,
	`CREATE TABLE transferencias (id INTEGER PRIMARY KEY, de INTEGER NOT NULL, para INTEGER NOT NULL, valor INTEGER NOT NULL)`,
}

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

func migrar(db *sql.DB) error {
	var versao int
	if err := db.QueryRow("PRAGMA user_version").Scan(&versao); err != nil {
		return err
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
			return fmt.Errorf("passo %d: %w", versao+1, err)
		}
		fmt.Println("migracao", versao+1, "feita")
	}
	return nil
}

func transferir(db *sql.DB, de, para, valor int) error {
	return comTx(db, func(tx *sql.Tx) error {
		r, err := tx.Exec("UPDATE contas SET saldo = saldo - ? WHERE id = ? AND saldo >= ?", valor, de, valor)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return errors.New("saldo insuficiente")
		}
		if _, err := tx.Exec("UPDATE contas SET saldo = saldo + ? WHERE id = ?", valor, para); err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO transferencias (de, para, valor) VALUES (?, ?, ?)", de, para, valor)
		return err
	})
}

func executar() error {
	pasta, err := os.MkdirTemp("", "banco")
	if err != nil {
		return err
	}
	defer os.RemoveAll(pasta)
	db, err := sql.Open("sqlite", "file:"+filepath.Join(pasta, "b.db")+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	defer db.Close()
	if err := migrar(db); err != nil {
		return err
	}
	for _, valor := range []int{300, 5000} {
		fmt.Println("transferir", valor, "->", transferir(db, 1, 2, valor))
	}
	var ana, rui int
	err = db.QueryRow("SELECT (SELECT saldo FROM contas WHERE id = 1), (SELECT saldo FROM contas WHERE id = 2)").Scan(&ana, &rui)
	fmt.Println("Ana:", ana, "Rui:", rui)
	return err
}

func main() {
	if err := executar(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
