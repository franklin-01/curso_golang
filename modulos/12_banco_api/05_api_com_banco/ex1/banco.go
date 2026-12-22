package receitas

import (
	"context"
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

var errFalta = errors.New("ainda nao foi escrito")

type Banco struct{ db *sql.DB }

func Abrir(arquivo string) (*Banco, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS receitas (
		id      INTEGER PRIMARY KEY,
		nome    TEXT    NOT NULL UNIQUE,
		minutos INTEGER NOT NULL CHECK (minutos > 0)
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Banco{db}, nil
}

func (b *Banco) Fechar() error { return b.db.Close() }

func (b *Banco) Criar(ctx context.Context, r Receita) (Receita, error) {
	return Receita{}, errFalta // complete
}

func (b *Banco) Ver(ctx context.Context, id int64) (Receita, error) {
	return Receita{}, errFalta // complete
}

func (b *Banco) Listar(ctx context.Context, maximo int) ([]Receita, error) {
	return nil, errFalta // complete
}

func (b *Banco) Apagar(ctx context.Context, id int64) error {
	return errFalta // complete
}
