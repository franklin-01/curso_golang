package loja_test

import (
	"errors"
	"path/filepath"
	"testing"

	"loja"
)

func nova(t *testing.T) *loja.Loja {
	t.Helper()
	l, err := loja.Abrir(filepath.Join(t.TempDir(), "loja.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Fechar() })
	l.Produto("a", 100, 5)
	l.Produto("b", 30, 5)
	return l
}

func pedir(t *testing.T, l *loja.Loja, itens map[string]int) int {
	t.Helper()
	n, err := l.Pedir("Ana", itens)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func erro(t *testing.T, veio, certo error) {
	t.Helper()
	if !errors.Is(veio, certo) {
		t.Errorf("o erro foi %v; esperado %v", veio, certo)
	}
}

func estoque(t *testing.T, l *loja.Loja, codigo string, certo int) {
	t.Helper()
	if n, err := l.Estoque(codigo); n != certo || err != nil {
		t.Errorf("Estoque(%q) = %d, %v; esperado %d", codigo, n, err, certo)
	}
}

func TestPedir(t *testing.T) {
	l := nova(t)
	pedir(t, l, map[string]int{"a": 2, "b": 5})
	estoque(t, l, "a", 3)
	estoque(t, l, "b", 0)
}

func TestTotal(t *testing.T) {
	l := nova(t)
	n := pedir(t, l, map[string]int{"a": 2, "b": 1})
	l.Produto("a", 999, 5)
	p, err := l.Pedido(n)
	if err != nil || p.Total != 230 || len(p.Itens) != 2 || p.Cliente != "Ana" {
		t.Errorf("Pedido = %+v, %v; esperado o total 230", p, err)
	}
}

func TestFaltaDesfazTudo(t *testing.T) {
	l := nova(t)
	_, err := l.Pedir("Ana", map[string]int{"a": 1, "b": 6})
	var falta *loja.ErroFalta
	if !errors.As(err, &falta) || falta.Codigo != "b" || falta.Disponivel != 5 {
		t.Errorf("o erro foi %v; esperado a falta de b", err)
	}
	estoque(t, l, "a", 5)
}

func TestProdutoDesconhecido(t *testing.T) {
	l := nova(t)
	_, err := l.Pedir("Ana", map[string]int{"z": 1})
	erro(t, err, loja.ErrProduto)
	_, err = l.Estoque("z")
	erro(t, err, loja.ErrProduto)
}

func TestVazio(t *testing.T) {
	l := nova(t)
	for _, itens := range []map[string]int{nil, {"a": 0}, {"a": -1}} {
		_, err := l.Pedir("Ana", itens)
		erro(t, err, loja.ErrVazio)
	}
}

func TestCancelar(t *testing.T) {
	l := nova(t)
	n := pedir(t, l, map[string]int{"a": 2})
	erro(t, l.Cancelar(n), nil)
	estoque(t, l, "a", 5)
	if p, _ := l.Pedido(n); !p.Cancelado {
		t.Error("o pedido deveria estar cancelado")
	}
}

func TestCancelarDuasVezes(t *testing.T) {
	l := nova(t)
	n := pedir(t, l, map[string]int{"a": 2})
	l.Cancelar(n)
	erro(t, l.Cancelar(n), loja.ErrCancelado)
	estoque(t, l, "a", 5)
}

func TestPedidoDesconhecido(t *testing.T) {
	l := nova(t)
	_, err := l.Pedido(9)
	erro(t, err, loja.ErrPedido)
	erro(t, l.Cancelar(9), loja.ErrPedido)
}
