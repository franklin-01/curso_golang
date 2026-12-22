package copia

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

var hora = time.Date(2026, 3, 10, 22, 5, 9, 0, time.FixedZone("BRT", -3*3600))

func abrir(t *testing.T, arquivo string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_pragma=journal_mode(wal)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func fonte(t *testing.T) *sql.DB {
	t.Helper()
	db := abrir(t, filepath.Join(t.TempDir(), "loja.db"))
	if _, err := db.Exec("CREATE TABLE t (n INTEGER); INSERT INTO t VALUES (1), (2), (39)"); err != nil {
		t.Fatal(err)
	}
	return db
}

func nomes(t *testing.T, pasta string) string {
	t.Helper()
	lista, err := os.ReadDir(pasta)
	if err != nil {
		t.Fatal(err)
	}
	s := []string{}
	for _, e := range lista {
		s = append(s, e.Name())
	}
	return strings.Join(s, " ")
}

func TestFazer(t *testing.T) {
	db, pasta := fonte(t), filepath.Join(t.TempDir(), "a", "copias d'agua")
	arquivo, err := Fazer(t.Context(), db, pasta, hora)
	if err != nil {
		t.Fatal(err)
	}
	if arquivo != filepath.Join(pasta, "2026-03-11_010509.db") || nomes(t, pasta) != "2026-03-11_010509.db" {
		t.Errorf("Fazer devolveu %s, e a pasta tem %s", arquivo, nomes(t, pasta))
	}
	if info, err := os.Stat(arquivo); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("a permissao e %v; o certo e 600", info.Mode())
	}
	db.Exec("INSERT INTO t VALUES (1000)")
	soma := 0
	if err := abrir(t, arquivo).QueryRow("SELECT SUM(n) FROM t").Scan(&soma); soma != 42 || err != nil {
		t.Errorf("a soma na copia e %d, com o erro %v; o certo e 42", soma, err)
	}
	antes, _ := os.ReadFile(arquivo)
	if _, err := Fazer(t.Context(), db, pasta, hora); err == nil {
		t.Errorf("uma segunda copia, com o mesmo nome, nao deu erro")
	}
	depois, _ := os.ReadFile(arquivo)
	if string(antes) != string(depois) {
		t.Errorf("a segunda copia mudou a primeira")
	}
}

func TestFazerSemRestos(t *testing.T) {
	pasta := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Fazer(ctx, fonte(t), pasta, hora); err == nil || nomes(t, pasta) != "" {
		t.Errorf("com o contexto cancelado, o erro foi %v, e a pasta tem %q", err, nomes(t, pasta))
	}
}

func TestConferir(t *testing.T) {
	pasta := t.TempDir()
	arquivo, err := Fazer(t.Context(), fonte(t), pasta, hora)
	if err != nil {
		t.Fatal(err)
	}
	if err := Conferir(t.Context(), arquivo); err != nil {
		t.Errorf("Conferir de uma copia boa devolveu %v", err)
	}
	falta := filepath.Join(pasta, "falta.db")
	if err := Conferir(t.Context(), falta); err == nil {
		t.Errorf("Conferir de um arquivo que nao existe nao deu erro")
	}
	if _, err := os.Stat(falta); err == nil {
		t.Errorf("Conferir criou o arquivo que faltava")
	}
	b, _ := os.ReadFile(arquivo)
	for i := 4096 + 8; i < len(b); i++ {
		b[i] = 0xAB
	}
	ruim := filepath.Join(pasta, "ruim.db")
	os.WriteFile(ruim, b, 0o600)
	if err := Conferir(t.Context(), ruim); err == nil {
		t.Errorf("Conferir aceitou uma copia estragada")
	}
}

func TestLimpar(t *testing.T) {
	pasta := t.TempDir()
	for _, n := range []string{"2026-03-10_000000.db", "2025-12-31_235959.db", "2026-03-09_120000.db", "2026-03-09_120001.db", "loja.db", "2026-99-99_000000.db", "2024-01-01_000000.db.txt", "x2024-01-01_000000.db", "2024-01-01.db"} {
		os.WriteFile(filepath.Join(pasta, n), nil, 0o600)
	}
	os.Mkdir(filepath.Join(pasta, "2020-01-01_000000.db"), 0o700)
	apagadas, err := Limpar(pasta, 2)
	for i := range apagadas {
		apagadas[i] = filepath.Base(apagadas[i])
	}
	if s := fmt.Sprint(apagadas); s != "[2025-12-31_235959.db 2026-03-09_120000.db]" || err != nil {
		t.Errorf("Limpar apagou %s, com o erro %v", s, err)
	}
	if s := nomes(t, pasta); s != "2020-01-01_000000.db 2024-01-01.db 2024-01-01_000000.db.txt 2026-03-09_120001.db 2026-03-10_000000.db 2026-99-99_000000.db loja.db x2024-01-01_000000.db" {
		t.Errorf("na pasta ficou %s", s)
	}
	if apagadas, err := Limpar(pasta, 2); len(apagadas) != 0 || err != nil {
		t.Errorf("limpar de novo apagou %v, com o erro %v", apagadas, err)
	}
	if _, err := Limpar(pasta, 0); err == nil {
		t.Errorf("Limpar com manter 0 nao deu erro")
	}
	if _, err := Limpar(filepath.Join(pasta, "nada"), 1); err == nil {
		t.Errorf("Limpar de uma pasta que nao existe nao deu erro")
	}
}
