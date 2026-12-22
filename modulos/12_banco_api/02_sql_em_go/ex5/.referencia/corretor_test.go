package estoque_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"estoque"
)

func TestCorretor(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "e.db")
	agora := time.Date(2026, 3, 10, 22, 0, 0, 5, time.FixedZone("BRT", -3*3600))
	relogio := func() time.Time { agora = agora.Add(time.Hour); return agora }
	e, err := estoque.Abrir(arquivo, relogio)
	if err != nil {
		t.Fatal(err)
	}
	certo := func(nome string, err, esperado error) {
		t.Helper()
		if !errors.Is(err, esperado) || (esperado == nil && err != nil) {
			t.Errorf("%s devolveu %v; o certo e %v", nome, err, esperado)
		}
	}
	certo("Criar", e.Criar("c1", "cafe"), nil)
	certo("Criar", e.Criar("a1", "acucar"), nil)
	certo("Criar", e.Criar("b1", "bolo"), nil)
	certo("Criar repetido", e.Criar("c1", "outro"), estoque.ErrRepetido)
	certo("Entrar 10", e.Entrar("c1", 10), nil)
	certo("Sair 4", e.Sair("c1", 4), nil)
	certo("Sair 7 de 6", e.Sair("c1", 7), estoque.ErrFalta)
	certo("Sair de um produto sem movimentos", e.Sair("a1", 1), estoque.ErrFalta)
	certo("Entrar em zz", e.Entrar("zz", 1), estoque.ErrNaoExiste)
	certo("Sair de zz", e.Sair("zz", 1), estoque.ErrNaoExiste)
	certo("Entrar 0", e.Entrar("c1", 0), estoque.ErrQuantidade)
	certo("Entrar -1", e.Entrar("c1", -1), estoque.ErrQuantidade)
	certo("Sair -1", e.Sair("c1", -1), estoque.ErrQuantidade)
	e.Entrar("b1", 2)
	e.Fechar()
	if e, err = estoque.Abrir(arquivo, relogio); err != nil {
		t.Fatal(err)
	}
	defer e.Fechar()
	if n, err := e.Saldo("c1"); n != 6 || err != nil {
		t.Errorf("o saldo de c1 foi %d e %v; o certo e 6", n, err)
	}
	if n, err := e.Saldo("a1"); n != 0 || err != nil {
		t.Errorf("o saldo de a1 foi %d e %v; o certo e 0", n, err)
	}
	_, err = e.Saldo("zz")
	certo("Saldo de zz", err, estoque.ErrNaoExiste)
	_, err = e.Historico("zz")
	certo("Historico de zz", err, estoque.ErrNaoExiste)
	h, err := e.Historico("c1")
	if err != nil || len(h) != 2 || h[0].Quantidade != -4 || h[1].Quantidade != 10 {
		t.Fatalf("o historico foi %+v e %v; o certo e -4 e depois 10", h, err)
	}
	if !h[1].Quando.Equal(time.Date(2026, 3, 11, 2, 0, 0, 0, time.UTC)) || h[1].Quando.Location() != time.UTC {
		t.Errorf("a entrada foi em %v; o certo e 2026-03-11 02:00 UTC", h[1].Quando)
	}
	for limite, certo := range map[int]string{0: "[{a1 acucar 0}]", 2: "[{a1 acucar 0} {b1 bolo 2}]", 9: "[{a1 acucar 0} {b1 bolo 2} {c1 cafe 6}]", -1: "[]"} {
		if l, err := e.Acabando(limite); fmt.Sprint(l) != certo || err != nil {
			t.Errorf("Acabando(%d) devolveu %v e %v; o certo e %s", limite, l, err, certo)
		}
	}
}

func TestCorretorDisputa(t *testing.T) {
	e, err := estoque.Abrir(filepath.Join(t.TempDir(), "e.db"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Fechar()
	e.Criar("x", "x")
	e.Entrar("x", 10)
	erros := make([]error, 30)
	var wg sync.WaitGroup
	for i := range erros {
		wg.Go(func() { erros[i] = e.Sair("x", 1) })
	}
	wg.Wait()
	certas := 0
	for _, err := range erros {
		if err == nil {
			certas++
		} else if !errors.Is(err, estoque.ErrFalta) {
			t.Errorf("uma saida devolveu %v", err)
		}
	}
	if n, _ := e.Saldo("x"); certas != 10 || n != 0 {
		t.Errorf("de 30 saidas com saldo 10, %d deram certo, e o saldo ficou em %d", certas, n)
	}
}
