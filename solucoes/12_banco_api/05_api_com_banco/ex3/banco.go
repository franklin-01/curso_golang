package notas

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

var errNaoExiste = errors.New("nota nao existe")

// erroVersao indica que alguem mudou a nota antes.
type erroVersao struct{ atual Nota }

func (e *erroVersao) Error() string { return "a nota mudou" }

// Nota com a versao, que aumenta a cada mudanca.
type Nota struct {
	ID     int64  `json:"id"`
	Texto  string `json:"texto"`
	Versao int    `json:"versao"`
}

type banco struct{ db *sql.DB }

func abrir(arquivo string) (banco, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(wal)")
	if err != nil {
		return banco{}, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS notas (
		id     INTEGER PRIMARY KEY AUTOINCREMENT,
		texto  TEXT    NOT NULL,
		versao INTEGER NOT NULL DEFAULT 1
	)`)
	if err != nil {
		db.Close()
		return banco{}, err
	}
	return banco{db}, nil
}

func (b banco) criar(ctx context.Context, texto string) (Nota, error) {
	r, err := b.db.ExecContext(ctx, "INSERT INTO notas (texto) VALUES (?)", texto)
	if err != nil {
		return Nota{}, err
	}
	id, err := r.LastInsertId()
	return Nota{ID: id, Texto: texto, Versao: 1}, err
}

func (b banco) ver(ctx context.Context, id int64) (Nota, error) {
	var n Nota
	err := b.db.QueryRowContext(ctx, "SELECT id, texto, versao FROM notas WHERE id = ?", id).Scan(&n.ID, &n.Texto, &n.Versao)
	if errors.Is(err, sql.ErrNoRows) {
		return Nota{}, errNaoExiste
	}
	return n, err
}

// listar devolve ate limite notas com id maior que depois.
func (b banco) listar(ctx context.Context, depois int64, limite int) ([]Nota, error) {
	linhas, err := b.db.QueryContext(ctx, "SELECT id, texto, versao FROM notas WHERE id > ? ORDER BY id LIMIT ?", depois, limite)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []Nota{}
	for linhas.Next() {
		var n Nota
		if err := linhas.Scan(&n.ID, &n.Texto, &n.Versao); err != nil {
			return nil, err
		}
		lista = append(lista, n)
	}
	return lista, linhas.Err()
}

// executar faz uma mudanca que so vale para a versao certa. O id e a
// versao sao os ultimos valores.
func (b banco) executar(ctx context.Context, id int64, comando string, valores ...any) error {
	r, err := b.db.ExecContext(ctx, comando, valores...)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n > 0 {
		return err
	}
	atual, err := b.ver(ctx, id)
	if err != nil {
		return err
	}
	return &erroVersao{atual}
}

func (b banco) mudar(ctx context.Context, n Nota) (Nota, error) {
	err := b.executar(ctx, n.ID, "UPDATE notas SET texto = ?, versao = versao + 1 WHERE id = ? AND versao = ?", n.Texto, n.ID, n.Versao)
	if err != nil {
		return Nota{}, fmt.Errorf("mudar: %w", err)
	}
	n.Versao++
	return n, nil
}

func (b banco) apagar(ctx context.Context, id int64, versao int) error {
	return b.executar(ctx, id, "DELETE FROM notas WHERE id = ? AND versao = ?", id, versao)
}
