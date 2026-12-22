package receitas

import (
	"context"
	"database/sql"
	"errors"

	"modernc.org/sqlite"
)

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
	res, err := b.db.ExecContext(ctx, "INSERT INTO receitas (nome, minutos) VALUES (?, ?)", r.Nome, r.Minutos)
	var e *sqlite.Error
	if errors.As(err, &e) && e.Code() == 2067 {
		return Receita{}, ErrRepetida
	}
	if err != nil {
		return Receita{}, err
	}
	r.ID, err = res.LastInsertId()
	return r, err
}

func (b *Banco) Ver(ctx context.Context, id int64) (Receita, error) {
	var r Receita
	err := b.db.QueryRowContext(ctx, "SELECT id, nome, minutos FROM receitas WHERE id = ?", id).Scan(&r.ID, &r.Nome, &r.Minutos)
	if errors.Is(err, sql.ErrNoRows) {
		return Receita{}, ErrNaoExiste
	}
	return r, err
}

func (b *Banco) Listar(ctx context.Context, maximo int) ([]Receita, error) {
	linhas, err := b.db.QueryContext(ctx, `SELECT id, nome, minutos FROM receitas
		WHERE ? = 0 OR minutos <= ? ORDER BY minutos, nome`, maximo, maximo)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []Receita
	for linhas.Next() {
		var r Receita
		if err := linhas.Scan(&r.ID, &r.Nome, &r.Minutos); err != nil {
			return nil, err
		}
		lista = append(lista, r)
	}
	return lista, linhas.Err()
}

func (b *Banco) Apagar(ctx context.Context, id int64) error {
	res, err := b.db.ExecContext(ctx, "DELETE FROM receitas WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNaoExiste
	}
	return nil
}
