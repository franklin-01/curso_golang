// Package importar le precos de um texto para um banco.
package importar

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Resultado de uma importacao.
type Resultado struct {
	Novos, Mudados, Iguais int
}

// ComTx executa f em uma transacao, que so vale se f nao devolver erro.
func ComTx(db *sql.DB, f func(tx *sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Criar cria a tabela, se for preciso.
func Criar(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS precos (
		codigo TEXT PRIMARY KEY NOT NULL,
		valor  INTEGER NOT NULL CHECK (valor > 0)
	)`)
	return err
}

func lerLinha(linha string) (string, int, error) {
	codigo, texto, ok := strings.Cut(linha, ";")
	if !ok {
		return "", 0, errors.New("falta o ;")
	}
	codigo, texto = strings.TrimSpace(codigo), strings.TrimSpace(texto)
	if codigo == "" {
		return "", 0, errors.New("codigo vazio")
	}
	valor, err := strconv.Atoi(texto)
	if err != nil || valor <= 0 {
		return "", 0, fmt.Errorf("valor invalido: %q", texto)
	}
	return codigo, valor, nil
}

// gravador tem os dois comandos, ja preparados.
type gravador struct {
	ler, gravar *sql.Stmt
	r           Resultado
}

func (g *gravador) incluir(codigo string, valor int) error {
	var atual int
	err := g.ler.QueryRow(codigo).Scan(&atual)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		g.r.Novos++
	case err != nil:
		return err
	case atual == valor:
		g.r.Iguais++
		return nil
	default:
		g.r.Mudados++
	}
	_, err = g.gravar.Exec(codigo, valor)
	return err
}

func importar(tx *sql.Tx, r io.Reader) (Resultado, error) {
	ler, err := tx.Prepare("SELECT valor FROM precos WHERE codigo = ?")
	if err != nil {
		return Resultado{}, err
	}
	defer ler.Close()
	gravar, err := tx.Prepare("INSERT INTO precos (codigo, valor) VALUES (?, ?) ON CONFLICT (codigo) DO UPDATE SET valor = excluded.valor")
	if err != nil {
		return Resultado{}, err
	}
	defer gravar.Close()

	g := gravador{ler: ler, gravar: gravar}
	vistos := make(map[string]bool)
	linhas := bufio.NewScanner(r)
	for n := 1; linhas.Scan(); n++ {
		linha := strings.TrimSpace(linhas.Text())
		if linha == "" {
			continue
		}
		codigo, valor, err := lerLinha(linha)
		if err == nil && vistos[codigo] {
			err = fmt.Errorf("codigo repetido: %q", codigo)
		}
		if err == nil {
			vistos[codigo] = true
			err = g.incluir(codigo, valor)
		}
		if err != nil {
			return Resultado{}, fmt.Errorf("linha %d: %w", n, err)
		}
	}
	return g.r, linhas.Err()
}

// Importar grava todas as linhas, ou nenhuma.
func Importar(db *sql.DB, r io.Reader) (Resultado, error) {
	var resultado Resultado
	err := ComTx(db, func(tx *sql.Tx) error {
		var err error
		resultado, err = importar(tx, r)
		return err
	})
	if err != nil {
		return Resultado{}, err
	}
	return resultado, nil
}
