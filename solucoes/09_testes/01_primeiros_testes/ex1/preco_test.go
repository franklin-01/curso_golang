package preco

import "testing"

func TestDescontoComum(t *testing.T) {
	if r := ComDesconto(200, 10); r != 180 {
		t.Errorf("ComDesconto(200, 10) = %d; esperado 180", r)
	}
}

func TestSemDesconto(t *testing.T) {
	if r := ComDesconto(200, 0); r != 200 {
		t.Errorf("ComDesconto(200, 0) = %d; esperado 200", r)
	}
}

func TestDescontoMaximo(t *testing.T) {
	if r := ComDesconto(200, 80); r != 100 {
		t.Errorf("ComDesconto(200, 80) = %d; esperado 100", r)
	}
}
