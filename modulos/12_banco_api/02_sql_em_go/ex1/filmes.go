// Package filmes guarda os filmes vistos em um banco SQLite.
package filmes

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type Filme struct {
	ID     int64
	Titulo string
	Nota   int
}

// Abrir abre o banco e cria a tabela, se for preciso.
func Abrir(arquivo string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS filmes (
		id     INTEGER PRIMARY KEY,
		titulo TEXT    NOT NULL,
		nota   INTEGER NOT NULL CHECK (nota BETWEEN 0 AND 10)
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Incluir(db *sql.DB, f Filme) (int64, error) {
	return 0, nil // complete
}

func Contar(db *sql.DB) (int, error) {
	return 0, nil // complete
}

func Listar(db *sql.DB, minima int) ([]Filme, error) {
	return nil, nil // complete
}
