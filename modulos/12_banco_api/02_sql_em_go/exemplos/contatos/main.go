package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"modernc.org/sqlite"
)

var errRepetido = errors.New("email repetido")

func abrir(arquivo string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS contatos (
		id    INTEGER PRIMARY KEY,
		nome  TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		obs   TEXT
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func incluir(db *sql.DB, nome, email string, obs *string) (int64, error) {
	r, err := db.Exec("INSERT INTO contatos (nome, email, obs) VALUES (?, ?, ?)", nome, email, obs)
	var e *sqlite.Error
	if errors.As(err, &e) && e.Code() == 2067 {
		return 0, errRepetido
	}
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

func listar(db *sql.DB, busca string) error {
	linhas, err := db.Query("SELECT id, nome, email, obs FROM contatos WHERE nome LIKE ? ORDER BY nome", busca+"%")
	if err != nil {
		return err
	}
	defer linhas.Close()
	for linhas.Next() {
		var id int64
		var nome, email string
		var obs *string // NULL vira nil
		if err := linhas.Scan(&id, &nome, &email, &obs); err != nil {
			return err
		}
		if obs == nil {
			fmt.Println(id, nome, email)
			continue
		}
		fmt.Println(id, nome, email, "-", *obs)
	}
	return linhas.Err()
}

func executar() error {
	db, err := abrir("contatos.db")
	if err != nil {
		return err
	}
	defer db.Close()
	obs := "trabalha com Go"
	for _, c := range []struct {
		nome, email string
		obs         *string
	}{{"Ana", "ana@x.com", &obs}, {"Rui", "rui@x.com", nil}, {"D'Avila", "d@x.com", nil}} {
		id, err := incluir(db, c.nome, c.email, c.obs)
		if errors.Is(err, errRepetido) {
			fmt.Println(c.email, "ja estava la")
			continue
		}
		if err != nil {
			return err
		}
		fmt.Println("incluido com o id", id)
	}
	return listar(db, "")
}

func main() {
	if err := executar(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
