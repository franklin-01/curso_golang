// Package banco guarda contas, sessoes e lancamentos em SQLite.
package banco

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"

	"exemplo.com/financas/contas"
)

const (
	validade    = 7 * 24 * time.Hour // de uma sessao sem uso
	intervalo   = time.Minute        // entre duas gravacoes de uso
	codigoUnico = 2067
)

// ErrSessao indica uma sessao desconhecida ou vencida.
var ErrSessao = errors.New("sessao invalida ou vencida")

// Cada passo e executado uma vez so. Nunca mude um passo antigo.
var passos = []string{`
	CREATE TABLE contas (
		id   INTEGER PRIMARY KEY,
		nome TEXT    NOT NULL UNIQUE,
		hash TEXT    NOT NULL
	);
	CREATE TABLE sessoes (
		hash     TEXT    PRIMARY KEY,
		conta_id INTEGER NOT NULL REFERENCES contas (id),
		usada    INTEGER NOT NULL
	);
	CREATE TABLE lancamentos (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		conta_id  INTEGER NOT NULL REFERENCES contas (id),
		data      TEXT    NOT NULL, -- AAAA-MM-DD
		descricao TEXT    NOT NULL,
		categoria TEXT    NOT NULL,
		centavos  INTEGER NOT NULL CHECK (centavos <> 0)
	);
	CREATE INDEX lancamentos_por_data ON lancamentos (conta_id, data, descricao);
	CREATE TABLE limites (
		conta_id  INTEGER NOT NULL REFERENCES contas (id),
		categoria TEXT    NOT NULL,
		centavos  INTEGER NOT NULL CHECK (centavos > 0),
		PRIMARY KEY (conta_id, categoria)
	);`, `
	CREATE TABLE tokens (
		hash     TEXT    PRIMARY KEY,
		conta_id INTEGER NOT NULL REFERENCES contas (id)
	);`,
}

// Banco com tudo o que o programa guarda. Crie com Abrir.
type Banco struct {
	db    *sql.DB
	agora func() time.Time
}

// Abrir abre o arquivo e o atualiza.
func Abrir(arquivo string, agora func() time.Time) (*Banco, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(wal)")
	if err != nil {
		return nil, err
	}
	b := &Banco{db: db, agora: agora}
	if err := b.migrar(); err != nil {
		db.Close()
		return nil, fmt.Errorf("abrir %s: %w", arquivo, err)
	}
	return b, nil
}

// Fechar fecha o arquivo.
func (b *Banco) Fechar() error { return b.db.Close() }

func (b *Banco) comTx(ctx context.Context, f func(tx *sql.Tx) error) error {
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (b *Banco) migrar() error {
	var versao int
	if err := b.db.QueryRow("PRAGMA user_version").Scan(&versao); err != nil {
		return err
	}
	for ; versao < len(passos); versao++ {
		err := b.comTx(context.Background(), func(tx *sql.Tx) error {
			if _, err := tx.Exec(passos[versao]); err != nil {
				return err
			}
			_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", versao+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("migracao %d: %w", versao+1, err)
		}
	}
	return nil
}

// mudar devolve naoExiste quando o comando nao alcanca nenhuma linha.
func (b *Banco) mudar(ctx context.Context, naoExiste error, comando string, valores ...any) error {
	r, err := b.db.ExecContext(ctx, comando, valores...)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return naoExiste
}

// CriarConta grava uma conta nova.
func (b *Banco) CriarConta(ctx context.Context, nome, hash string) (contas.Conta, error) {
	r, err := b.db.ExecContext(ctx, "INSERT INTO contas (nome, hash) VALUES (?, ?)", nome, hash)
	var e *sqlite.Error
	if errors.As(err, &e) && e.Code() == codigoUnico {
		return contas.Conta{}, contas.ErrExiste
	}
	if err != nil {
		return contas.Conta{}, err
	}
	id, err := r.LastInsertId()
	return contas.Conta{ID: id, Nome: nome}, err
}

// Conta busca pelo nome, e devolve tambem o hash da senha.
func (b *Banco) Conta(ctx context.Context, nome string) (c contas.Conta, hash string, err error) {
	err = b.db.QueryRowContext(ctx, "SELECT id, nome, hash FROM contas WHERE nome = ?", nome).Scan(&c.ID, &c.Nome, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		err = contas.ErrNaoExiste
	}
	return c, hash, err
}

// TrocarSenha grava o novo hash e encerra as sessoes da conta, menos uma.
func (b *Banco) TrocarSenha(ctx context.Context, conta int64, hash, menos string) error {
	return b.comTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE contas SET hash = ? WHERE id = ?", hash, conta); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM sessoes WHERE conta_id = ? AND hash <> ?", conta, hashDe(menos))
		return err
	})
}

func hashDe(codigo string) string {
	soma := sha256.Sum256([]byte(codigo))
	return hex.EncodeToString(soma[:])
}

// CriarSessao devolve o codigo de uma sessao nova, e aproveita para
// apagar as vencidas.
func (b *Banco) CriarSessao(ctx context.Context, conta int64) (string, error) {
	codigo, agora := rand.Text(), b.agora()
	err := b.comTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM sessoes WHERE usada <= ?", agora.Add(-validade).Unix()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO sessoes (hash, conta_id, usada) VALUES (?, ?, ?)", hashDe(codigo), conta, agora.Unix())
		return err
	})
	if err != nil {
		return "", err
	}
	return codigo, nil
}

// Sessao devolve a conta de uma sessao, e a mantem viva.
func (b *Banco) Sessao(ctx context.Context, codigo string) (contas.Conta, error) {
	var c contas.Conta
	var usada int64
	agora := b.agora()
	err := b.db.QueryRowContext(ctx, `SELECT c.id, c.nome, s.usada
		FROM sessoes s JOIN contas c ON c.id = s.conta_id
		WHERE s.hash = ? AND s.usada > ?`, hashDe(codigo), agora.Add(-validade).Unix()).Scan(&c.ID, &c.Nome, &usada)
	if errors.Is(err, sql.ErrNoRows) {
		return contas.Conta{}, ErrSessao
	}
	if err != nil {
		return contas.Conta{}, err
	}
	if agora.Sub(time.Unix(usada, 0)) >= intervalo {
		_, err = b.db.ExecContext(ctx, "UPDATE sessoes SET usada = ? WHERE hash = ?", agora.Unix(), hashDe(codigo))
	}
	return c, err
}

// EncerrarSessao apaga a sessao, se ela existe.
func (b *Banco) EncerrarSessao(ctx context.Context, codigo string) error {
	return b.mudar(ctx, nil, "DELETE FROM sessoes WHERE hash = ?", hashDe(codigo))
}
