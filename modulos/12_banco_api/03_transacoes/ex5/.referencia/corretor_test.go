package loja_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"loja"
)

func abrir(t *testing.T) *loja.Loja {
	t.Helper()
	l, err := loja.Abrir(filepath.Join(t.TempDir(), "l.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Fechar() })
	if err := errors.Join(l.Produto("cafe", 1500, 10), l.Produto("pao", 100, 3)); err != nil {
		t.Fatal(err)
	}
	return l
}

func estoque(t *testing.T, l *loja.Loja, passo string, cafe, pao int) {
	t.Helper()
	a, err1 := l.Estoque("cafe")
	b, err2 := l.Estoque("pao")
	if a != cafe || b != pao || err1 != nil || err2 != nil {
		t.Errorf("%s: o estoque ficou em %d e %d (%v, %v); o certo e %d e %d", passo, a, b, err1, err2, cafe, pao)
	}
}

func TestCorretor(t *testing.T) {
	l := abrir(t)
	n, err := l.Pedir("Ana", map[string]int{"pao": 2, "cafe": 1})
	if n != 1 || err != nil {
		t.Fatalf("Pedir devolveu %d e %v", n, err)
	}
	estoque(t, l, "depois do pedido", 9, 1)
	l.Produto("cafe", 9999, 9)
	if p, err := l.Pedido(1); fmt.Sprint(p) != "{1 Ana [{cafe 1 1500} {pao 2 100}] 1700 false}" || err != nil {
		t.Errorf("Pedido(1) devolveu %v e %v", p, err)
	}
	_, err = l.Pedir("Rui", map[string]int{"cafe": 2, "pao": 5})
	var falta *loja.ErroFalta
	if !errors.As(err, &falta) || *falta != (loja.ErroFalta{Codigo: "pao", Pedido: 5, Disponivel: 1}) || falta.Error() != "pao: pedidos 5, ha 1" {
		t.Errorf("com falta de pao, o erro foi %v", err)
	}
	estoque(t, l, "depois de um pedido que falhou", 9, 1)
	if _, err = l.Pedir("Rui", map[string]int{"cafe": 90, "pao": 90}); !errors.As(err, &falta) || falta.Codigo != "cafe" {
		t.Errorf("com duas faltas, o erro foi %v; o certo e o cafe", err)
	}
	for _, c := range []struct {
		itens map[string]int
		certo error
	}{{map[string]int{"cafe": 1, "xx": 1}, loja.ErrProduto}, {nil, loja.ErrVazio}, {map[string]int{"cafe": 1, "pao": 0}, loja.ErrVazio}, {map[string]int{"cafe": -1}, loja.ErrVazio}} {
		if _, err := l.Pedir("x", c.itens); !errors.Is(err, c.certo) {
			t.Errorf("Pedir(%v) devolveu %v; o certo e %v", c.itens, err, c.certo)
		}
	}
	estoque(t, l, "depois dos erros", 9, 1)
	if _, err := l.Pedido(2); !errors.Is(err, loja.ErrPedido) {
		t.Errorf("os pedidos que falharam nao podem ficar gravados: %v", err)
	}
	if err := l.Cancelar(1); err != nil {
		t.Errorf("Cancelar devolveu %v", err)
	}
	estoque(t, l, "depois de cancelar", 10, 3)
	if err := l.Cancelar(1); !errors.Is(err, loja.ErrCancelado) {
		t.Errorf("Cancelar de novo devolveu %v", err)
	}
	estoque(t, l, "depois de cancelar de novo", 10, 3)
	if err := l.Cancelar(50); !errors.Is(err, loja.ErrPedido) {
		t.Errorf("Cancelar(50) devolveu %v", err)
	}
	if p, _ := l.Pedido(1); !p.Cancelado || p.Total != 1700 {
		t.Errorf("o pedido cancelado ficou %+v", p)
	}
	if _, err := l.Estoque("xx"); !errors.Is(err, loja.ErrProduto) {
		t.Errorf("Estoque(xx) devolveu %v", err)
	}
}

func TestCorretorDisputa(t *testing.T) {
	l := abrir(t)
	erros := make([]error, 30)
	var wg sync.WaitGroup
	for i := range erros {
		wg.Go(func() { _, erros[i] = l.Pedir("x", map[string]int{"cafe": 1}) })
	}
	wg.Wait()
	certos := 0
	for _, err := range erros {
		var falta *loja.ErroFalta
		if err == nil {
			certos++
		} else if !errors.As(err, &falta) {
			t.Errorf("um pedido devolveu %v", err)
		}
	}
	if certos != 10 {
		t.Errorf("com 10 no estoque, %d pedidos deram certo", certos)
	}
	estoque(t, l, "depois da disputa", 0, 3)
}
