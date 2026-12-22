package banco

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"iter"
	"time"

	"exemplo.com/financas/contas"
	"exemplo.com/financas/livro"
)

const incluir = "INSERT INTO lancamentos (conta_id, data, descricao, categoria, centavos) VALUES (?, ?, ?, ?, ?)"

func valores(conta int64, l livro.Lancamento) []any {
	return []any{conta, l.Data.Format(time.DateOnly), l.Descricao, l.Categoria, l.Centavos}
}

// Incluir grava um lancamento ja validado, e o devolve com o ID.
func (b *Banco) Incluir(ctx context.Context, conta int64, l livro.Lancamento) (livro.Lancamento, error) {
	r, err := b.db.ExecContext(ctx, incluir, valores(conta, l)...)
	if err != nil {
		return livro.Lancamento{}, err
	}
	l.ID, err = r.LastInsertId()
	return l, err
}

// Apagar remove um lancamento, se ele for da conta.
func (b *Banco) Apagar(ctx context.Context, conta, id int64) error {
	return b.mudar(ctx, livro.ErrNaoExiste, "DELETE FROM lancamentos WHERE id = ? AND conta_id = ?", id, conta)
}

// Lancamentos devolve os do mes, do mais novo para o mais antigo.
func (b *Banco) Lancamentos(ctx context.Context, conta int64, mes livro.Mes) ([]livro.Lancamento, error) {
	linhas, err := b.db.QueryContext(ctx, `SELECT id, data, descricao, categoria, centavos FROM lancamentos
		WHERE conta_id = ? AND data >= ? AND data < ? ORDER BY data DESC, id DESC`,
		conta, mes.Inicio().Format(time.DateOnly), mes.Somar(1).Inicio().Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []livro.Lancamento
	for linhas.Next() {
		var l livro.Lancamento
		var data string
		if err := linhas.Scan(&l.ID, &data, &l.Descricao, &l.Categoria, &l.Centavos); err != nil {
			return nil, err
		}
		if l.Data, err = time.Parse(time.DateOnly, data); err != nil {
			return nil, err
		}
		lista = append(lista, l)
	}
	return lista, linhas.Err()
}

// Importar grava todos os lancamentos, ou nenhum. Os que ja existem nao
// sao repetidos; mas, se o arquivo tem dois iguais, dois vao existir.
func (b *Banco) Importar(ctx context.Context, conta int64, lista iter.Seq2[livro.Lancamento, error]) (novos, repetidos int, err error) {
	err = b.comTx(ctx, func(tx *sql.Tx) error {
		contar, err := tx.PrepareContext(ctx, `SELECT COUNT(*) FROM lancamentos
			WHERE conta_id = ? AND data = ? AND descricao = ? AND categoria = ? AND centavos = ?`)
		if err != nil {
			return err
		}
		defer contar.Close()
		gravar, err := tx.PrepareContext(ctx, incluir)
		if err != nil {
			return err
		}
		defer gravar.Close()
		// Quantos de cada, dos que ja estavam no banco, ainda nao foram
		// encontrados no arquivo.
		existem := make(map[livro.Lancamento]int)
		for l, err := range lista {
			if err != nil {
				return err
			}
			n, visto := existem[l]
			if !visto {
				if err := contar.QueryRowContext(ctx, valores(conta, l)...).Scan(&n); err != nil {
					return err
				}
			}
			existem[l] = max(n-1, 0)
			if n > 0 {
				repetidos++
				continue
			}
			if _, err := gravar.ExecContext(ctx, valores(conta, l)...); err != nil {
				return err
			}
			novos++
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	return novos, repetidos, nil
}

// DefinirLimite troca o limite de uma categoria. Com 0, tira.
func (b *Banco) DefinirLimite(ctx context.Context, conta int64, categoria string, centavos int64) error {
	if centavos == 0 {
		return b.mudar(ctx, nil, "DELETE FROM limites WHERE conta_id = ? AND categoria = ?", conta, categoria)
	}
	_, err := b.db.ExecContext(ctx, `INSERT INTO limites (conta_id, categoria, centavos) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET centavos = excluded.centavos`, conta, categoria, centavos)
	return err
}

// Resumo do mes de uma conta, com os lancamentos.
func (b *Banco) Resumo(ctx context.Context, conta int64, mes livro.Mes) (livro.Resumo, []livro.Lancamento, error) {
	lista, err := b.Lancamentos(ctx, conta, mes)
	if err != nil {
		return livro.Resumo{}, nil, err
	}
	linhas, err := b.db.QueryContext(ctx, "SELECT categoria, centavos FROM limites WHERE conta_id = ?", conta)
	if err != nil {
		return livro.Resumo{}, nil, err
	}
	defer linhas.Close()
	limites := make(map[string]int64)
	for linhas.Next() {
		var categoria string
		var centavos int64
		if err := linhas.Scan(&categoria, &centavos); err != nil {
			return livro.Resumo{}, nil, err
		}
		limites[categoria] = centavos
	}
	return livro.Resumir(lista, limites), lista, linhas.Err()
}

// ErrToken indica um token desconhecido.
var ErrToken = errors.New("token invalido")

// CriarToken devolve um token novo da API. So o hash e guardado.
func (b *Banco) CriarToken(ctx context.Context, conta int64) (string, error) {
	token := "fin_" + rand.Text()
	_, err := b.db.ExecContext(ctx, "INSERT INTO tokens (hash, conta_id) VALUES (?, ?)", hashDe(token), conta)
	return token, err
}

// ApagarTokens remove todos os tokens da conta.
func (b *Banco) ApagarTokens(ctx context.Context, conta int64) error {
	return b.mudar(ctx, nil, "DELETE FROM tokens WHERE conta_id = ?", conta)
}

// ContaDoToken devolve a dona de um token.
func (b *Banco) ContaDoToken(ctx context.Context, token string) (contas.Conta, error) {
	var c contas.Conta
	err := b.db.QueryRowContext(ctx, "SELECT c.id, c.nome FROM tokens t JOIN contas c ON c.id = t.conta_id WHERE t.hash = ?", hashDe(token)).Scan(&c.ID, &c.Nome)
	if errors.Is(err, sql.ErrNoRows) {
		return contas.Conta{}, ErrToken
	}
	return c, err
}
