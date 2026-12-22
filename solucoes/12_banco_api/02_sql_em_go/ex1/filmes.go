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

// Incluir grava um filme e devolve o id.
func Incluir(db *sql.DB, f Filme) (int64, error) {
	r, err := db.Exec("INSERT INTO filmes (titulo, nota) VALUES (?, ?)", f.Titulo, f.Nota)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// Contar diz quantos filmes ha.
func Contar(db *sql.DB) (int, error) {
	var n int
	err := db.QueryRow("SELECT COUNT(*) FROM filmes").Scan(&n)
	return n, err
}

// Listar devolve os filmes com pelo menos a nota minima.
func Listar(db *sql.DB, minima int) ([]Filme, error) {
	linhas, err := db.Query("SELECT id, titulo, nota FROM filmes WHERE nota >= ? ORDER BY nota DESC, titulo", minima)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []Filme
	for linhas.Next() {
		var f Filme
		if err := linhas.Scan(&f.ID, &f.Titulo, &f.Nota); err != nil {
			return nil, err
		}
		lista = append(lista, f)
	}
	return lista, linhas.Err()
}
