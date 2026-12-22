package estoque_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"estoque"
)

var inicio = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func novo(t *testing.T) *estoque.Estoque {
	t.Helper()
	e, err := estoque.Abrir(filepath.Join(t.TempDir(), "teste.db"), func() time.Time { return inicio })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Fechar() })
	for _, codigo := range []string{"a", "b", "c"} {
		if err := e.Criar(codigo, "nome "+codigo); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func erro(t *testing.T, veio, certo error) {
	t.Helper()
	if !errors.Is(veio, certo) {
		t.Errorf("o erro foi %v; esperado %v", veio, certo)
	}
}

func saldo(t *testing.T, e *estoque.Estoque, codigo string, certo int) {
	t.Helper()
	if n, err := e.Saldo(codigo); n != certo || err != nil {
		t.Errorf("Saldo(%q) = %d, %v; esperado %d", codigo, n, err, certo)
	}
}

func TestEntrarESair(t *testing.T) {
	e := novo(t)
	saldo(t, e, "a", 0)
	erro(t, e.Entrar("a", 5), nil)
	erro(t, e.Sair("a", 2), nil)
	saldo(t, e, "a", 3)
}

func TestSairTudo(t *testing.T) {
	e := novo(t)
	e.Entrar("a", 5)
	erro(t, e.Sair("a", 5), nil)
	saldo(t, e, "a", 0)
}

func TestFalta(t *testing.T) {
	e := novo(t)
	erro(t, e.Sair("a", 1), estoque.ErrFalta)
	e.Entrar("a", 5)
	erro(t, e.Sair("a", 6), estoque.ErrFalta)
	saldo(t, e, "a", 5)
}

func TestRepetido(t *testing.T) { erro(t, novo(t).Criar("a", "x"), estoque.ErrRepetido) }

func TestNaoExiste(t *testing.T) {
	e := novo(t)
	erro(t, e.Entrar("z", 1), estoque.ErrNaoExiste)
	erro(t, e.Sair("z", 1), estoque.ErrNaoExiste)
	_, err := e.Saldo("z")
	erro(t, err, estoque.ErrNaoExiste)
	_, err = e.Historico("z")
	erro(t, err, estoque.ErrNaoExiste)
}

func TestQuantidade(t *testing.T) {
	e := novo(t)
	for _, n := range []int{0, -1} {
		erro(t, e.Entrar("a", n), estoque.ErrQuantidade)
		erro(t, e.Sair("a", n), estoque.ErrQuantidade)
	}
}

func TestHistorico(t *testing.T) {
	e := novo(t)
	e.Entrar("a", 5)
	e.Sair("a", 1)
	h, err := e.Historico("a")
	if err != nil || len(h) != 2 || h[0].Quantidade != -1 || h[1].Quantidade != 5 {
		t.Fatalf("Historico = %+v, %v; esperado -1 e 5", h, err)
	}
	if !h[0].Quando.Equal(inicio) {
		t.Errorf("a hora foi %v; esperado %v", h[0].Quando, inicio)
	}
}

func TestAcabando(t *testing.T) {
	e := novo(t)
	e.Entrar("a", 3)
	e.Entrar("b", 2)
	lista, err := e.Acabando(2)
	if s := fmt.Sprint(lista); s != "[{c nome c 0} {b nome b 2}]" || err != nil {
		t.Errorf("Acabando(2) = %s, %v", s, err)
	}
}
