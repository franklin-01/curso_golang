package catalogo

import (
	"context"
	"database/sql"
	"errors"

	"modernc.org/sqlite"
)

var (
	errNaoExiste = errors.New("categoria nao existe")
	errRepetida  = errors.New("categoria repetida")
	errComItens  = errors.New("a categoria ainda tem produtos")
)

const (
	codigoUnico       = 2067
	codigoEstrangeira = 787
)

type categoria struct {
	ID       int64  `json:"id"`
	Nome     string `json:"nome"`
	Produtos int    `json:"produtos"`
}

type produto struct {
	ID        int64  `json:"id"`
	Nome      string `json:"nome"`
	Preco     int    `json:"preco"`
	Categoria string `json:"categoria"`
}

type banco struct{ db *sql.DB }

func abrir(arquivo string) (banco, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return banco{}, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS categorias (id INTEGER PRIMARY KEY, nome TEXT NOT NULL UNIQUE);
		CREATE TABLE IF NOT EXISTS produtos (
			id           INTEGER PRIMARY KEY,
			nome         TEXT    NOT NULL,
			preco        INTEGER NOT NULL CHECK (preco >= 0),
			categoria_id INTEGER NOT NULL REFERENCES categorias (id)
		);
		CREATE INDEX IF NOT EXISTS produtos_categoria ON produtos (categoria_id);`)
	if err != nil {
		db.Close()
		return banco{}, err
	}
	return banco{db}, nil
}

// trocar devolve o erro novo, se err tem o codigo.
func trocar(err error, codigo int, novo error) error {
	var e *sqlite.Error
	if errors.As(err, &e) && e.Code() == codigo {
		return novo
	}
	return err
}

func (b banco) criarCategoria(ctx context.Context, nome string) (int64, error) {
	r, err := b.db.ExecContext(ctx, "INSERT INTO categorias (nome) VALUES (?)", nome)
	if err != nil {
		return 0, trocar(err, codigoUnico, errRepetida)
	}
	return r.LastInsertId()
}

func (b banco) apagarCategoria(ctx context.Context, id int64) error {
	r, err := b.db.ExecContext(ctx, "DELETE FROM categorias WHERE id = ?", id)
	if err != nil {
		return trocar(err, codigoEstrangeira, errComItens)
	}
	if n, err := r.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return errNaoExiste
}

func (b banco) categorias(ctx context.Context) ([]categoria, error) {
	linhas, err := b.db.QueryContext(ctx, `SELECT c.id, c.nome, COUNT(p.id)
		FROM categorias c LEFT JOIN produtos p ON p.categoria_id = c.id
		GROUP BY c.id ORDER BY c.nome`)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []categoria{}
	for linhas.Next() {
		var c categoria
		if err := linhas.Scan(&c.ID, &c.Nome, &c.Produtos); err != nil {
			return nil, err
		}
		lista = append(lista, c)
	}
	return lista, linhas.Err()
}

func (b banco) criarProduto(ctx context.Context, nome string, preco int, categoriaID int64) (int64, error) {
	r, err := b.db.ExecContext(ctx, "INSERT INTO produtos (nome, preco, categoria_id) VALUES (?, ?, ?)", nome, preco, categoriaID)
	if err != nil {
		return 0, trocar(err, codigoEstrangeira, errNaoExiste)
	}
	return r.LastInsertId()
}

// produtos lista os de uma categoria, ou todos, com 0.
func (b banco) produtos(ctx context.Context, categoriaID int64) ([]produto, error) {
	linhas, err := b.db.QueryContext(ctx, `SELECT p.id, p.nome, p.preco, c.nome
		FROM produtos p JOIN categorias c ON c.id = p.categoria_id
		WHERE ? = 0 OR p.categoria_id = ? ORDER BY p.nome`, categoriaID, categoriaID)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []produto{}
	for linhas.Next() {
		var p produto
		if err := linhas.Scan(&p.ID, &p.Nome, &p.Preco, &p.Categoria); err != nil {
			return nil, err
		}
		lista = append(lista, p)
	}
	return lista, linhas.Err()
}
