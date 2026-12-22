package contas

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"
)

func TestTransferir(t *testing.T) {
	db, err := Abrir(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("INSERT INTO contas (id, saldo) VALUES (1, 100), (2, 5)"); err != nil {
		t.Fatal(err)
	}
	estado := func(passo string, a, b, registros int) {
		t.Helper()
		var x, y, n int
		err := db.QueryRow("SELECT (SELECT saldo FROM contas WHERE id = 1), (SELECT saldo FROM contas WHERE id = 2), (SELECT COUNT(*) FROM registro)").Scan(&x, &y, &n)
		if err != nil || x != a || y != b || n != registros {
			t.Errorf("%s: saldos %d e %d, com %d registros (%v); o certo e %d, %d e %d", passo, x, y, n, err, a, b, registros)
		}
	}
	if err := Transferir(db, 1, 2, 30); err != nil {
		t.Errorf("Transferir 30 devolveu %v", err)
	}
	estado("depois de transferir 30", 70, 35, 1)
	if err := Transferir(db, 1, 2, 71); !errors.Is(err, ErrSaldo) {
		t.Errorf("Transferir mais do que o saldo devolveu %v", err)
	}
	estado("sem saldo", 70, 35, 1)
	if err := Transferir(db, 1, 9, 10); !errors.Is(err, ErrConta) {
		t.Errorf("Transferir para a conta 9 devolveu %v", err)
	}
	estado("destino errado", 70, 35, 1)
	if err := Transferir(db, 9, 1, 10); !errors.Is(err, ErrSaldo) {
		t.Errorf("Transferir da conta 9 devolveu %v", err)
	}
	estado("origem errada", 70, 35, 1)

	erros := make([]error, 50)
	var wg sync.WaitGroup
	for i := range erros {
		wg.Go(func() { erros[i] = Transferir(db, 1, 2, 1) })
	}
	wg.Wait()
	if err := errors.Join(erros...); err != nil {
		t.Errorf("com 50 ao mesmo tempo, houve erros: %v", err)
	}
	estado("depois de 50 juntas", 20, 85, 51)
}
