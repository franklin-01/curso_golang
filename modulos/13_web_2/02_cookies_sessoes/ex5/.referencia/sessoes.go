// Package sessoes guarda no banco as sessoes dos usuarios.
package sessoes

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

const (
	semUso    = 30 * time.Minute
	total     = 24 * time.Hour
	intervalo = time.Minute // entre duas gravacoes de uso
)

// ErrSessao indica um codigo desconhecido ou uma sessao vencida.
var ErrSessao = errors.New("sessao invalida ou vencida")

// vale e a condicao das sessoes que nao venceram; os valores sao os de
// limites.
const vale = "usada > ? AND criada > ?"

// Sessoes em um arquivo SQLite. Crie com Abrir.
type Sessoes struct {
	db    *sql.DB
	agora func() time.Time
}

// Abrir abre o banco e cria a tabela, se for preciso.
func Abrir(arquivo string, agora func() time.Time) (*Sessoes, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(wal)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sessoes (
		hash    TEXT    PRIMARY KEY,
		usuario TEXT    NOT NULL,
		criada  INTEGER NOT NULL,
		usada   INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Sessoes{db: db, agora: agora}, nil
}

// Fechar fecha o banco.
func (s *Sessoes) Fechar() error { return s.db.Close() }

func hashDe(codigo string) string {
	soma := sha256.Sum256([]byte(codigo))
	return hex.EncodeToString(soma[:])
}

func (s *Sessoes) limites() (usada, criada int64) {
	agora := s.agora()
	return agora.Add(-semUso).Unix(), agora.Add(-total).Unix()
}

// Criar comeca uma sessao e devolve o codigo dela.
func (s *Sessoes) Criar(ctx context.Context, usuario string) (string, error) {
	codigo, agora := rand.Text(), s.agora().Unix()
	_, err := s.db.ExecContext(ctx, "INSERT INTO sessoes (hash, usuario, criada, usada) VALUES (?, ?, ?, ?)", hashDe(codigo), usuario, agora, agora)
	if err != nil {
		return "", err
	}
	return codigo, nil
}

// Usuario devolve o dono da sessao, e a mantem viva.
func (s *Sessoes) Usuario(ctx context.Context, codigo string) (string, error) {
	var usuario string
	var usada int64
	limiteUsada, limiteCriada := s.limites()
	err := s.db.QueryRowContext(ctx, "SELECT usuario, usada FROM sessoes WHERE hash = ? AND "+vale, hashDe(codigo), limiteUsada, limiteCriada).Scan(&usuario, &usada)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrSessao
	}
	if err != nil {
		return "", err
	}
	if agora := s.agora(); agora.Sub(time.Unix(usada, 0)) >= intervalo {
		if _, err := s.db.ExecContext(ctx, "UPDATE sessoes SET usada = ? WHERE hash = ?", agora.Unix(), hashDe(codigo)); err != nil {
			return "", err
		}
	}
	return usuario, nil
}

// Encerrar apaga a sessao, se ela existe.
func (s *Sessoes) Encerrar(ctx context.Context, codigo string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessoes WHERE hash = ?", hashDe(codigo))
	return err
}

func (s *Sessoes) apagar(ctx context.Context, comando string, valores ...any) (int, error) {
	r, err := s.db.ExecContext(ctx, comando, valores...)
	if err != nil {
		return 0, err
	}
	n, err := r.RowsAffected()
	return int(n), err
}

// EncerrarOutras deixa o usuario so com a sessao deste codigo.
func (s *Sessoes) EncerrarOutras(ctx context.Context, codigo string) (int, error) {
	usuario, err := s.Usuario(ctx, codigo)
	if err != nil {
		return 0, err
	}
	limiteUsada, limiteCriada := s.limites()
	return s.apagar(ctx, "DELETE FROM sessoes WHERE usuario = ? AND hash <> ? AND "+vale, usuario, hashDe(codigo), limiteUsada, limiteCriada)
}

// Limpar apaga as sessoes vencidas.
func (s *Sessoes) Limpar(ctx context.Context) (int, error) {
	limiteUsada, limiteCriada := s.limites()
	return s.apagar(ctx, "DELETE FROM sessoes WHERE NOT ("+vale+")", limiteUsada, limiteCriada)
}
