// Package chaves cuida das chaves de acesso de uma API.
package chaves

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	prefixo       = "curso_"
	tamanhoInicio = 10
)

var (
	ErrChave     = errors.New("chave invalida ou vencida")
	ErrPermissao = errors.New("a chave nao tem essa permissao")
	ErrNaoExiste = errors.New("chave nao existe")
	errDados     = errors.New("informe o dono, o nome, a validade e permissoes sem espacos")
)

// Info descreve uma chave, sem revelar o que a faz funcionar.
type Info struct {
	ID         int64
	Nome       string
	Inicio     string
	Permissoes []string
	Vence      time.Time
	Usada      time.Time // zero: nunca
}

// Chaves em um arquivo SQLite. Crie com Abrir.
type Chaves struct {
	db    *sql.DB
	agora func() time.Time
}

// Abrir abre o banco e cria a tabela, se for preciso.
func Abrir(arquivo string, agora func() time.Time) (*Chaves, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(wal)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS chaves (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		hash       TEXT    NOT NULL UNIQUE,
		dono       TEXT    NOT NULL,
		nome       TEXT    NOT NULL,
		inicio     TEXT    NOT NULL,
		permissoes TEXT    NOT NULL,
		vence      INTEGER NOT NULL,
		usada      INTEGER NOT NULL DEFAULT 0
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Chaves{db: db, agora: agora}, nil
}

// Fechar fecha o banco.
func (c *Chaves) Fechar() error { return c.db.Close() }

func hashDe(chave string) string {
	soma := sha256.Sum256([]byte(chave))
	return hex.EncodeToString(soma[:])
}

// Criar devolve uma chave nova, que nao pode ser vista outra vez.
func (c *Chaves) Criar(ctx context.Context, dono, nome string, permissoes []string, validade time.Duration) (string, error) {
	errada := func(p string) bool { return len(strings.Fields(p)) != 1 || strings.TrimSpace(p) != p }
	if dono == "" || nome == "" || validade <= 0 || slices.ContainsFunc(permissoes, errada) {
		return "", errDados
	}
	chave := prefixo + rand.Text()
	juntas := strings.Join(slices.Sorted(slices.Values(permissoes)), " ")
	_, err := c.db.ExecContext(ctx, "INSERT INTO chaves (hash, dono, nome, inicio, permissoes, vence) VALUES (?, ?, ?, ?, ?, ?)",
		hashDe(chave), dono, nome, chave[:tamanhoInicio], juntas, c.agora().Add(validade).Unix())
	if err != nil {
		return "", err
	}
	return chave, nil
}

// Conferir devolve o dono da chave, se ela tem a permissao.
func (c *Chaves) Conferir(ctx context.Context, chave, permissao string) (string, error) {
	var id int64
	var dono, permissoes string
	agora := c.agora().Unix()
	err := c.db.QueryRowContext(ctx, "SELECT id, dono, permissoes FROM chaves WHERE hash = ? AND vence > ?", hashDe(chave), agora).Scan(&id, &dono, &permissoes)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrChave
	}
	if err != nil {
		return "", err
	}
	if !slices.Contains(strings.Fields(permissoes), permissao) {
		return "", ErrPermissao
	}
	if _, err := c.db.ExecContext(ctx, "UPDATE chaves SET usada = ? WHERE id = ?", agora, id); err != nil {
		return "", err
	}
	return dono, nil
}

// Listar descreve as chaves de uma pessoa.
func (c *Chaves) Listar(ctx context.Context, dono string) ([]Info, error) {
	linhas, err := c.db.QueryContext(ctx, "SELECT id, nome, inicio, permissoes, vence, usada FROM chaves WHERE dono = ? ORDER BY id", dono)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []Info
	for linhas.Next() {
		var i Info
		var permissoes string
		var vence, usada int64
		if err := linhas.Scan(&i.ID, &i.Nome, &i.Inicio, &permissoes, &vence, &usada); err != nil {
			return nil, err
		}
		i.Permissoes = strings.Fields(permissoes)
		i.Vence = time.Unix(vence, 0).UTC()
		if usada > 0 {
			i.Usada = time.Unix(usada, 0).UTC()
		}
		lista = append(lista, i)
	}
	return lista, linhas.Err()
}

// Revogar apaga uma chave do dono.
func (c *Chaves) Revogar(ctx context.Context, dono string, id int64) error {
	r, err := c.db.ExecContext(ctx, "DELETE FROM chaves WHERE id = ? AND dono = ?", id, dono)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return ErrNaoExiste
}

type chaveContexto int

const contextoDono chaveContexto = 0

// Dono devolve o dono da chave usada no pedido, ou "".
func Dono(ctx context.Context) string {
	dono, _ := ctx.Value(contextoDono).(string)
	return dono
}

// Exigir so chama h quando o pedido tem uma chave com a permissao.
func (c *Chaves) Exigir(permissao string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tipo, chave, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(tipo, "Bearer") {
			chave = ""
		}
		dono, err := c.Conferir(r.Context(), chave, permissao)
		switch {
		case err == nil:
			h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextoDono, dono)))
		case errors.Is(err, ErrChave):
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, err.Error(), http.StatusUnauthorized)
		case errors.Is(err, ErrPermissao):
			http.Error(w, err.Error(), http.StatusForbidden)
		default:
			log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			http.Error(w, "erro interno", http.StatusInternalServerError)
		}
	})
}
