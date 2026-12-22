package migrar

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"modernc.org/sqlite"
)

func TestMigrar(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	passos := []string{
		"CREATE TABLE a (x INTEGER); INSERT INTO a VALUES (1), (2);",
		"ALTER TABLE a ADD COLUMN y TEXT",
		"UPDATE a SET y = 'z'; CREATE TABLE b (x INTEGER); INSERT INTO nada VALUES (1);",
		"CREATE TABLE c (x INTEGER)",
	}
	versao := func(certo int) {
		t.Helper()
		if v, err := Versao(db); v != certo || err != nil {
			t.Errorf("Versao devolveu %d e %v; o certo e %d", v, err, certo)
		}
	}
	versao(0)
	if n, err := Migrar(db, passos[:1]); n != 1 || err != nil {
		t.Fatalf("Migrar com 1 passo devolveu %d e %v", n, err)
	}
	versao(1)
	if n, err := Migrar(db, passos[:1]); n != 0 || err != nil {
		t.Errorf("Migrar de novo devolveu %d e %v; o certo e 0 e nil", n, err)
	}
	n, err := Migrar(db, passos)
	var original *sqlite.Error
	if n != 1 || err == nil || !strings.HasPrefix(err.Error(), "migracao 3: ") || !errors.As(err, &original) {
		t.Errorf("com o passo 3 errado, Migrar devolveu %d e %v; o certo e 1 e \"migracao 3: ...\"", n, err)
	}
	versao(2)
	var y sql.NullString
	if err := db.QueryRow("SELECT y FROM a LIMIT 1").Scan(&y); err != nil || y.Valid {
		t.Errorf("o passo 3 deixou uma mudanca para tras: %v (%v)", y, err)
	}
	passos[2] = "CREATE TABLE b (x INTEGER)"
	if n, err := Migrar(db, passos); n != 2 || err != nil {
		t.Errorf("com o passo 3 corrigido, Migrar devolveu %d e %v; o certo e 2 e nil", n, err)
	}
	versao(4)
	if n, err := Migrar(db, passos[:3]); n != 0 || !errors.Is(err, ErrVersao) {
		t.Errorf("com menos passos, Migrar devolveu %d e %v; o certo e 0 e ErrVersao", n, err)
	}
	db.Close()
	if _, err := Migrar(db, passos); err == nil {
		t.Errorf("com o banco fechado, Migrar deveria devolver um erro")
	}
}
