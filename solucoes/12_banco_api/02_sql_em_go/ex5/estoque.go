// Package estoque controla produtos pela soma dos movimentos.
package estoque

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
)

var (
	ErrRepetido   = errors.New("codigo repetido")
	ErrNaoExiste  = errors.New("produto nao existe")
	ErrQuantidade = errors.New("a quantidade precisa ser maior que zero")
	ErrFalta      = errors.New("nao ha estoque suficiente")
)

const (
	codigoRepetido    = 1555 // SQLITE_CONSTRAINT_PRIMARYKEY
	codigoEstrangeira = 787  // SQLITE_CONSTRAINT_FOREIGNKEY
)

// Movimento de um produto. As saidas tem a quantidade negativa.
type Movimento struct {
	Quantidade int
	Quando     time.Time
}

// Item e um produto com o seu saldo.
type Item struct {
	Codigo string
	Nome   string
	Saldo  int
}

// Estoque guarda os produtos em um banco.
type Estoque struct {
	db    *sql.DB
	agora func() time.Time
}

// Abrir abre o banco e cria as tabelas, se for preciso.
func Abrir(arquivo string, agora func() time.Time) (*Estoque, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS produtos (
			codigo TEXT PRIMARY KEY NOT NULL,
			nome   TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS movimentos (
			id         INTEGER PRIMARY KEY,
			codigo     TEXT    NOT NULL REFERENCES produtos (codigo),
			quantidade INTEGER NOT NULL CHECK (quantidade <> 0),
			quando     TEXT    NOT NULL
		);
		CREATE INDEX IF NOT EXISTS movimentos_codigo ON movimentos (codigo);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Estoque{db: db, agora: agora}, nil
}

// Fechar fecha o banco.
func (e *Estoque) Fechar() error { return e.db.Close() }

func traduzir(err error) error {
	var erro *sqlite.Error
	if !errors.As(err, &erro) {
		return err
	}
	switch erro.Code() {
	case codigoRepetido:
		return ErrRepetido
	case codigoEstrangeira:
		return ErrNaoExiste
	}
	return err
}

// Criar cadastra um produto, com saldo zero.
func (e *Estoque) Criar(codigo, nome string) error {
	_, err := e.db.Exec("INSERT INTO produtos (codigo, nome) VALUES (?, ?)", codigo, nome)
	return traduzir(err)
}

func (e *Estoque) hora() string { return e.agora().UTC().Format(time.RFC3339) }

// Entrar soma n ao saldo.
func (e *Estoque) Entrar(codigo string, n int) error {
	if n <= 0 {
		return ErrQuantidade
	}
	_, err := e.db.Exec("INSERT INTO movimentos (codigo, quantidade, quando) VALUES (?, ?, ?)", codigo, n, e.hora())
	return traduzir(err)
}

// Sair tira n do saldo, se houver o bastante. Conferir e gravar e um
// comando so: nenhuma outra saida entra no meio.
func (e *Estoque) Sair(codigo string, n int) error {
	if n <= 0 {
		return ErrQuantidade
	}
	r, err := e.db.Exec(`INSERT INTO movimentos (codigo, quantidade, quando)
		SELECT ?, ?, ?
		WHERE (SELECT SUM(quantidade) FROM movimentos WHERE codigo = ?) >= ?`,
		codigo, -n, e.hora(), codigo, n)
	if err != nil {
		return traduzir(err)
	}
	gravados, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if gravados == 1 {
		return nil
	}
	if _, err := e.Saldo(codigo); err != nil {
		return err
	}
	return ErrFalta
}

// Saldo soma os movimentos do produto.
func (e *Estoque) Saldo(codigo string) (int, error) {
	var saldo int
	err := e.db.QueryRow(`SELECT COALESCE(SUM(m.quantidade), 0)
		FROM produtos p LEFT JOIN movimentos m ON m.codigo = p.codigo
		WHERE p.codigo = ? GROUP BY p.codigo`, codigo).Scan(&saldo)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNaoExiste
	}
	return saldo, err
}

// Historico devolve os movimentos, do mais novo para o mais antigo.
func (e *Estoque) Historico(codigo string) ([]Movimento, error) {
	if _, err := e.Saldo(codigo); err != nil {
		return nil, err
	}
	linhas, err := e.db.Query("SELECT quantidade, quando FROM movimentos WHERE codigo = ? ORDER BY id DESC", codigo)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []Movimento
	for linhas.Next() {
		var m Movimento
		var quando string
		if err := linhas.Scan(&m.Quantidade, &quando); err != nil {
			return nil, err
		}
		if m.Quando, err = time.Parse(time.RFC3339, quando); err != nil {
			return nil, fmt.Errorf("data no banco: %w", err)
		}
		lista = append(lista, m)
	}
	return lista, linhas.Err()
}

// Acabando devolve os produtos com saldo ate o limite.
func (e *Estoque) Acabando(limite int) ([]Item, error) {
	linhas, err := e.db.Query(`SELECT p.codigo, p.nome, COALESCE(SUM(m.quantidade), 0) AS saldo
		FROM produtos p LEFT JOIN movimentos m ON m.codigo = p.codigo
		GROUP BY p.codigo
		HAVING saldo <= ?
		ORDER BY saldo, p.codigo`, limite)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []Item
	for linhas.Next() {
		var i Item
		if err := linhas.Scan(&i.Codigo, &i.Nome, &i.Saldo); err != nil {
			return nil, err
		}
		lista = append(lista, i)
	}
	return lista, linhas.Err()
}
