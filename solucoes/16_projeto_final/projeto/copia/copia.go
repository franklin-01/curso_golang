// Package copia faz copias de seguranca de um banco SQLite em uso.
package copia

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const formato = "2006-01-02_150405.db"

// Fazer cria uma copia completa e conferida, e devolve o seu caminho.
func Fazer(ctx context.Context, db *sql.DB, pasta string, agora time.Time) (string, error) {
	if err := os.MkdirAll(pasta, 0o700); err != nil {
		return "", err
	}
	final := filepath.Join(pasta, agora.UTC().Format(formato))
	parcial := final + ".parcial"
	os.Remove(parcial) // de uma tentativa interrompida
	defer os.Remove(parcial)
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", parcial); err != nil {
		return "", fmt.Errorf("copiar: %w", err)
	}
	if err := os.Chmod(parcial, 0o600); err != nil {
		return "", err
	}
	if err := Conferir(ctx, parcial); err != nil {
		return "", err
	}
	// Ao contrario do Rename, o Link nao troca um arquivo que ja existe.
	if err := os.Link(parcial, final); err != nil {
		return "", err
	}
	return final, nil
}

// Conferir procura defeitos em um banco, sem mudar nada.
func Conferir(ctx context.Context, arquivo string) error {
	if _, err := os.Stat(arquivo); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+arquivo+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	linhas, err := db.QueryContext(ctx, "PRAGMA integrity_check")
	if err != nil {
		return fmt.Errorf("conferir %s: %w", arquivo, err)
	}
	defer linhas.Close()
	var problemas []string
	for linhas.Next() {
		var s string
		if err := linhas.Scan(&s); err != nil {
			return err
		}
		if s != "ok" {
			problemas = append(problemas, s)
		}
	}
	if err := linhas.Err(); err != nil {
		return fmt.Errorf("conferir %s: %w", arquivo, err)
	}
	if len(problemas) > 0 {
		return fmt.Errorf("%s esta estragado: %s", arquivo, strings.Join(problemas, "; "))
	}
	return nil
}

// Limpar deixa as copias mais novas, e devolve as que apagou.
func Limpar(pasta string, manter int) ([]string, error) {
	if manter < 1 {
		return nil, errors.New("e preciso manter pelo menos uma copia")
	}
	entradas, err := os.ReadDir(pasta) // em ordem de nome
	if err != nil {
		return nil, err
	}
	var copias []string
	for _, e := range entradas {
		if _, err := time.Parse(formato, e.Name()); err == nil && e.Type().IsRegular() {
			copias = append(copias, filepath.Join(pasta, e.Name()))
		}
	}
	var apagadas []string
	for _, c := range copias[:max(0, len(copias)-manter)] {
		if err := os.Remove(c); err != nil {
			return apagadas, err
		}
		apagadas = append(apagadas, c)
	}
	return apagadas, nil
}
