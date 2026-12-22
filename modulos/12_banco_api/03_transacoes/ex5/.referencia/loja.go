// Package loja controla pedidos e estoque.
package loja

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"

	_ "modernc.org/sqlite"
)

var (
	ErrProduto   = errors.New("produto nao existe")
	ErrPedido    = errors.New("pedido nao existe")
	ErrCancelado = errors.New("o pedido ja estava cancelado")
	ErrVazio     = errors.New("o pedido precisa de itens com quantidade maior que zero")
)

// ErroFalta diz qual produto nao tem o bastante.
type ErroFalta struct {
	Codigo     string
	Pedido     int
	Disponivel int
}

func (e *ErroFalta) Error() string {
	return fmt.Sprintf("%s: pedidos %d, ha %d", e.Codigo, e.Pedido, e.Disponivel)
}

// Item de um pedido, com o preco do dia da compra.
type Item struct {
	Codigo     string
	Quantidade int
	Preco      int
}

// Pedido de um cliente.
type Pedido struct {
	Numero    int
	Cliente   string
	Itens     []Item
	Total     int
	Cancelado bool
}

// Loja e o banco de pedidos e produtos.
type Loja struct {
	db *sql.DB
}

const tabelas = `
	CREATE TABLE IF NOT EXISTS produtos (
		codigo  TEXT PRIMARY KEY NOT NULL,
		preco   INTEGER NOT NULL CHECK (preco >= 0),
		estoque INTEGER NOT NULL CHECK (estoque >= 0)
	);
	CREATE TABLE IF NOT EXISTS pedidos (
		id        INTEGER PRIMARY KEY,
		cliente   TEXT    NOT NULL,
		cancelado INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE IF NOT EXISTS itens (
		pedido_id  INTEGER NOT NULL REFERENCES pedidos (id),
		codigo     TEXT    NOT NULL REFERENCES produtos (codigo),
		quantidade INTEGER NOT NULL CHECK (quantidade > 0),
		preco      INTEGER NOT NULL,
		PRIMARY KEY (pedido_id, codigo)
	);`

// Abrir abre o banco e cria as tabelas, se for preciso.
func Abrir(arquivo string) (*Loja, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(tabelas); err != nil {
		db.Close()
		return nil, err
	}
	return &Loja{db: db}, nil
}

// Fechar fecha o banco.
func (l *Loja) Fechar() error { return l.db.Close() }

func (l *Loja) comTx(f func(tx *sql.Tx) error) error {
	tx, err := l.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Produto cria um produto, ou troca o preco e o estoque.
func (l *Loja) Produto(codigo string, preco, estoque int) error {
	_, err := l.db.Exec(`INSERT INTO produtos (codigo, preco, estoque) VALUES (?, ?, ?)
		ON CONFLICT (codigo) DO UPDATE SET preco = excluded.preco, estoque = excluded.estoque`, codigo, preco, estoque)
	return err
}

// Estoque diz quanto ha de um produto.
func (l *Loja) Estoque(codigo string) (int, error) {
	var n int
	err := l.db.QueryRow("SELECT estoque FROM produtos WHERE codigo = ?", codigo).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrProduto
	}
	return n, err
}

// vender tira um item do estoque e o grava no pedido.
func vender(tx *sql.Tx, numero int64, codigo string, quantidade int) error {
	var preco, disponivel int
	err := tx.QueryRow("SELECT preco, estoque FROM produtos WHERE codigo = ?", codigo).Scan(&preco, &disponivel)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%s: %w", codigo, ErrProduto)
	}
	if err != nil {
		return err
	}
	if disponivel < quantidade {
		return &ErroFalta{Codigo: codigo, Pedido: quantidade, Disponivel: disponivel}
	}
	if _, err := tx.Exec("UPDATE produtos SET estoque = estoque - ? WHERE codigo = ?", quantidade, codigo); err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO itens (pedido_id, codigo, quantidade, preco) VALUES (?, ?, ?, ?)", numero, codigo, quantidade, preco)
	return err
}

// Pedir grava o pedido inteiro, ou nada.
func (l *Loja) Pedir(cliente string, itens map[string]int) (int, error) {
	if len(itens) == 0 {
		return 0, ErrVazio
	}
	for _, quantidade := range itens {
		if quantidade < 1 {
			return 0, ErrVazio
		}
	}
	var numero int64
	err := l.comTx(func(tx *sql.Tx) error {
		r, err := tx.Exec("INSERT INTO pedidos (cliente) VALUES (?)", cliente)
		if err != nil {
			return err
		}
		if numero, err = r.LastInsertId(); err != nil {
			return err
		}
		for _, codigo := range slices.Sorted(maps.Keys(itens)) {
			if err := vender(tx, numero, codigo, itens[codigo]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return int(numero), nil
}

// Pedido le um pedido com os itens.
func (l *Loja) Pedido(numero int) (Pedido, error) {
	p := Pedido{Numero: numero}
	err := l.db.QueryRow("SELECT cliente, cancelado FROM pedidos WHERE id = ?", numero).Scan(&p.Cliente, &p.Cancelado)
	if errors.Is(err, sql.ErrNoRows) {
		return Pedido{}, ErrPedido
	}
	if err != nil {
		return Pedido{}, err
	}
	linhas, err := l.db.Query("SELECT i.codigo, i.quantidade, i.preco FROM itens i WHERE i.pedido_id = ? ORDER BY i.codigo", numero)
	if err != nil {
		return Pedido{}, err
	}
	defer linhas.Close()
	for linhas.Next() {
		var i Item
		if err := linhas.Scan(&i.Codigo, &i.Quantidade, &i.Preco); err != nil {
			return Pedido{}, err
		}
		p.Itens = append(p.Itens, i)
		p.Total += i.Quantidade * i.Preco
	}
	return p, linhas.Err()
}

// Cancelar devolve os itens ao estoque, uma vez so.
func (l *Loja) Cancelar(numero int) error {
	if _, err := l.Pedido(numero); err != nil {
		return err
	}
	return l.comTx(func(tx *sql.Tx) error {
		r, err := tx.Exec("UPDATE pedidos SET cancelado = 1 WHERE id = ? AND cancelado = 0", numero)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrCancelado
		}
		_, err = tx.Exec(`UPDATE produtos SET estoque = estoque + i.quantidade
			FROM itens i WHERE i.codigo = produtos.codigo AND i.pedido_id = ?`, numero)
		return err
	})
}
