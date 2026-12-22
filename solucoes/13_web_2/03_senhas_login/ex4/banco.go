package documentos

import (
	"context"
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

const (
	papelDono   = "dono"
	papelEditor = "editor"
	papelLeitor = "leitor"
)

var errNaoExiste = errors.New("documento nao existe")

// documento, visto por uma pessoa: o papel e o dela.
type documento struct {
	ID    int64  `json:"id"`
	Dono  string `json:"dono"`
	Texto string `json:"texto"`
	Papel string `json:"papel"`
}

type banco struct{ db *sql.DB }

func abrir(arquivo string) (banco, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return banco{}, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS documentos (
			id    INTEGER PRIMARY KEY AUTOINCREMENT,
			dono  TEXT NOT NULL,
			texto TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS pessoas (
			documento_id INTEGER NOT NULL REFERENCES documentos (id) ON DELETE CASCADE,
			nome         TEXT NOT NULL,
			papel        TEXT NOT NULL CHECK (papel IN ('leitor', 'editor')),
			PRIMARY KEY (documento_id, nome)
		);`)
	if err != nil {
		db.Close()
		return banco{}, err
	}
	return banco{db}, nil
}

// ver lista os documentos que a pessoa pode ver; com id 0, todos eles.
func (b banco) ver(ctx context.Context, quem string, id int64) ([]documento, error) {
	linhas, err := b.db.QueryContext(ctx, `
		SELECT d.id, d.dono, d.texto, CASE WHEN d.dono = ? THEN 'dono' ELSE p.papel END
		FROM documentos d LEFT JOIN pessoas p ON p.documento_id = d.id AND p.nome = ?
		WHERE (d.dono = ? OR p.nome IS NOT NULL) AND (? = 0 OR d.id = ?)
		ORDER BY d.id`, quem, quem, quem, id, id)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []documento{}
	for linhas.Next() {
		var d documento
		if err := linhas.Scan(&d.ID, &d.Dono, &d.Texto, &d.Papel); err != nil {
			return nil, err
		}
		lista = append(lista, d)
	}
	return lista, linhas.Err()
}

func (b banco) criar(ctx context.Context, dono, texto string) (documento, error) {
	r, err := b.db.ExecContext(ctx, "INSERT INTO documentos (dono, texto) VALUES (?, ?)", dono, texto)
	if err != nil {
		return documento{}, err
	}
	id, err := r.LastInsertId()
	return documento{ID: id, Dono: dono, Texto: texto, Papel: papelDono}, err
}

func (b banco) compartilhar(ctx context.Context, id int64, nome, papel string) error {
	return b.executar(ctx, `INSERT INTO pessoas (documento_id, nome, papel) VALUES (?, ?, ?)
		ON CONFLICT (documento_id, nome) DO UPDATE SET papel = excluded.papel`, id, nome, papel)
}

// executar devolve errNaoExiste quando nenhuma linha muda.
func (b banco) executar(ctx context.Context, comando string, valores ...any) error {
	r, err := b.db.ExecContext(ctx, comando, valores...)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return errNaoExiste
}
