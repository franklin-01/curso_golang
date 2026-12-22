package importar

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func abrir(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "i.db")+"?_pragma=busy_timeout(300)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := Criar(db); err != nil {
		t.Fatalf("Criar devolveu %v", err)
	}
	return db
}

func tabela(t *testing.T, db *sql.DB) string {
	t.Helper()
	var s sql.NullString
	if err := db.QueryRow("SELECT group_concat(codigo || '=' || valor, ' ') FROM (SELECT * FROM precos ORDER BY codigo)").Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s.String
}

func TestImportar(t *testing.T) {
	db := abrir(t)
	r, err := Importar(db, strings.NewReader("cafe;1590\n\n  pao ; 80 \nleite;620"))
	if err != nil || r != (Resultado{Novos: 3}) {
		t.Errorf("a primeira importacao devolveu %+v e %v; o certo e 3 novos", r, err)
	}
	r, err = Importar(db, strings.NewReader("cafe;1700\npao;80\nsuco;900\n"))
	if err != nil || r != (Resultado{Novos: 1, Mudados: 1, Iguais: 1}) {
		t.Errorf("a segunda importacao devolveu %+v e %v; o certo e 1 de cada", r, err)
	}
	certo := "cafe=1700 leite=620 pao=80 suco=900"
	if s := tabela(t, db); s != certo {
		t.Errorf("a tabela ficou %q; o certo e %q", s, certo)
	}
	for _, ruim := range []string{"abc", ";5", "x;abc", "x;0", "x;-1", "x;1.5", "novo;1"} {
		_, err := Importar(db, strings.NewReader("novo;1\n\ncafe;1\n"+ruim+"\n"))
		if err == nil || !strings.HasPrefix(err.Error(), "linha 4: ") {
			t.Errorf("com a linha %q, o erro foi %v; o certo e comecar com \"linha 4: \"", ruim, err)
		}
	}
	if s := tabela(t, db); s != certo {
		t.Errorf("depois dos erros, a tabela ficou %q; o certo e %q", s, certo)
	}
}

func TestRapido(t *testing.T) {
	db := abrir(t)
	var texto strings.Builder
	for i := range 3000 {
		fmt.Fprintf(&texto, "p%d;%d\n", i, i+1)
	}
	inicio := time.Now()
	r, err := Importar(db, strings.NewReader(texto.String()))
	if err != nil || r.Novos != 3000 {
		t.Errorf("Importar 3000 linhas devolveu %+v e %v", r, err)
	}
	if d := time.Since(inicio); d > 3*time.Second {
		t.Errorf("importar 3000 linhas levou %v; use uma transacao so", d)
	}
}

func TestComTx(t *testing.T) {
	db := abrir(t)
	gravar := func(tx *sql.Tx) { tx.Exec("INSERT INTO precos (codigo, valor) VALUES ('a', 1)") }
	quebrou := errors.New("quebrou")
	if err := ComTx(db, func(tx *sql.Tx) error { gravar(tx); return quebrou }); !errors.Is(err, quebrou) {
		t.Errorf("ComTx devolveu %v; o certo e o erro da funcao", err)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Errorf("ComTx escondeu o panic")
			}
		}()
		ComTx(db, func(tx *sql.Tx) error { gravar(tx); panic("ops") })
	}()
	if s := tabela(t, db); s != "" {
		t.Errorf("um erro e um panic deixaram %q na tabela", s)
	}
	if err := ComTx(db, func(tx *sql.Tx) error { gravar(tx); return nil }); err != nil {
		t.Errorf("ComTx devolveu %v; a transacao anterior ficou aberta?", err)
	}
	if s := tabela(t, db); s != "a=1" {
		t.Errorf("a tabela ficou %q; o certo e a=1", s)
	}
}
