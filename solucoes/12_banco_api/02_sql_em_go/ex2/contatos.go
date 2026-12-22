// Package contatos guarda contatos em um banco SQLite.
package contatos

import (
	"database/sql"
	"errors"

	"modernc.org/sqlite"
)

var (
	ErrNaoExiste = errors.New("contato nao existe")
	ErrRepetido  = errors.New("email ja cadastrado")
)

const codigoUnico = 2067 // SQLITE_CONSTRAINT_UNIQUE

// Contato tem um email que nao se repete.
type Contato struct {
	ID    int64
	Nome  string
	Email string
}

// Caderno e o banco dos contatos.
type Caderno struct {
	db *sql.DB
}

// Abrir abre o caderno, que e criado se nao existir.
func Abrir(arquivo string) (*Caderno, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS contatos (
		id    INTEGER PRIMARY KEY,
		nome  TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE COLLATE NOCASE
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Caderno{db: db}, nil
}

// Fechar fecha o banco.
func (c *Caderno) Fechar() error { return c.db.Close() }

func traduzir(err error) error {
	var e *sqlite.Error
	if errors.As(err, &e) && e.Code() == codigoUnico {
		return ErrRepetido
	}
	return err
}

// Incluir grava um contato novo.
func (c *Caderno) Incluir(nome, email string) (Contato, error) {
	r, err := c.db.Exec("INSERT INTO contatos (nome, email) VALUES (?, ?)", nome, email)
	if err != nil {
		return Contato{}, traduzir(err)
	}
	id, err := r.LastInsertId()
	return Contato{ID: id, Nome: nome, Email: email}, err
}

// Buscar acha um contato pelo id.
func (c *Caderno) Buscar(id int64) (Contato, error) {
	var ct Contato
	err := c.db.QueryRow("SELECT id, nome, email FROM contatos WHERE id = ?", id).Scan(&ct.ID, &ct.Nome, &ct.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return Contato{}, ErrNaoExiste
	}
	return ct, err
}

// executar faz uma mudanca que precisa alcancar uma linha.
func (c *Caderno) executar(comando string, valores ...any) error {
	r, err := c.db.Exec(comando, valores...)
	if err != nil {
		return traduzir(err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNaoExiste
	}
	return nil
}

// Mudar troca o nome e o email do contato com o mesmo id.
func (c *Caderno) Mudar(ct Contato) error {
	return c.executar("UPDATE contatos SET nome = ?, email = ? WHERE id = ?", ct.Nome, ct.Email, ct.ID)
}

// Apagar remove um contato.
func (c *Caderno) Apagar(id int64) error {
	return c.executar("DELETE FROM contatos WHERE id = ?", id)
}
