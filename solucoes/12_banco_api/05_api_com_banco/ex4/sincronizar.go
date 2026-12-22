// Package sincronizar mantem uma copia local dos produtos de uma API.
package sincronizar

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

const respostaMaxima = 10 << 20

// Cliente le os produtos da API que esta em Base.
type Cliente struct {
	HTTP       *http.Client
	Base       string
	Tentativas int           // por pagina
	Pausa      time.Duration // antes da segunda tentativa; depois, dobra
}

// Resultado conta o que mudou na copia.
type Resultado struct {
	Novos, Mudados, Apagados int
}

type produto struct {
	ID    int64  `json:"id"`
	Nome  string `json:"nome"`
	Preco int    `json:"preco"`
}

type pagina struct {
	Itens   []produto `json:"itens"`
	Proximo int64     `json:"proximo"`
}

// Abrir abre o banco e cria a tabela, se for preciso.
func Abrir(arquivo string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS produtos (id INTEGER PRIMARY KEY, nome TEXT NOT NULL, preco INTEGER NOT NULL)")
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// errTemporario indica que vale a pena tentar de novo.
var errTemporario = errors.New("erro temporario")

func (c Cliente) buscarPagina(ctx context.Context, depois int64) (pagina, error) {
	url := c.Base + "/produtos"
	if depois > 0 {
		url += fmt.Sprintf("?depois=%d", depois)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return pagina{}, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return pagina{}, fmt.Errorf("%w: %w", errTemporario, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return pagina{}, fmt.Errorf("%w: a API respondeu %s", errTemporario, resp.Status)
	}
	if resp.StatusCode != http.StatusOK {
		return pagina{}, fmt.Errorf("a API respondeu %s", resp.Status)
	}
	var p pagina
	err = json.NewDecoder(io.LimitReader(resp.Body, respostaMaxima)).Decode(&p)
	return p, err
}

func (c Cliente) comTentativas(ctx context.Context, depois int64) (pagina, error) {
	pausa := c.Pausa
	for n := 1; ; n++ {
		p, err := c.buscarPagina(ctx, depois)
		if err == nil {
			return p, nil
		}
		if ctx.Err() != nil {
			return pagina{}, ctx.Err()
		}
		if !errors.Is(err, errTemporario) || n >= c.Tentativas {
			return pagina{}, fmt.Errorf("pagina depois de %d, tentativa %d: %w", depois, n, err)
		}
		select {
		case <-time.After(pausa):
		case <-ctx.Done():
			return pagina{}, ctx.Err()
		}
		pausa *= 2
	}
}

func (c Cliente) baixarTudo(ctx context.Context) ([]produto, error) {
	var todos []produto
	var depois int64
	for {
		p, err := c.comTentativas(ctx, depois)
		if err != nil {
			return nil, err
		}
		todos = append(todos, p.Itens...)
		if p.Proximo == 0 {
			return todos, nil
		}
		if p.Proximo <= depois {
			return nil, fmt.Errorf("a API repetiu a pagina depois de %d", depois)
		}
		depois = p.Proximo
	}
}

func atuais(ctx context.Context, tx *sql.Tx) (map[int64]produto, error) {
	linhas, err := tx.QueryContext(ctx, "SELECT id, nome, preco FROM produtos")
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	m := make(map[int64]produto)
	for linhas.Next() {
		var p produto
		if err := linhas.Scan(&p.ID, &p.Nome, &p.Preco); err != nil {
			return nil, err
		}
		m[p.ID] = p
	}
	return m, linhas.Err()
}

func gravar(ctx context.Context, tx *sql.Tx, novos []produto) (Resultado, error) {
	var r Resultado
	velhos, err := atuais(ctx, tx)
	if err != nil {
		return r, err
	}
	for _, p := range novos {
		velho, existe := velhos[p.ID]
		delete(velhos, p.ID)
		switch {
		case !existe:
			r.Novos++
		case velho == p:
			continue
		default:
			r.Mudados++
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO produtos (id, nome, preco) VALUES (?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET nome = excluded.nome, preco = excluded.preco`, p.ID, p.Nome, p.Preco)
		if err != nil {
			return r, err
		}
	}
	for id := range velhos { // sobraram os que nao vieram
		if _, err := tx.ExecContext(ctx, "DELETE FROM produtos WHERE id = ?", id); err != nil {
			return r, err
		}
		r.Apagados++
	}
	return r, nil
}

// Sincronizar deixa a tabela igual a API, ou nao muda nada.
func (c Cliente) Sincronizar(ctx context.Context, db *sql.DB) (Resultado, error) {
	produtos, err := c.baixarTudo(ctx)
	if err != nil {
		return Resultado{}, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Resultado{}, err
	}
	defer tx.Rollback()
	r, err := gravar(ctx, tx, produtos)
	if err != nil {
		return Resultado{}, err
	}
	if err := tx.Commit(); err != nil {
		return Resultado{}, err
	}
	return r, nil
}
