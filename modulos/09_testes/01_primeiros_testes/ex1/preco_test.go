package preco

import "testing"

func TestDescontoComum(t *testing.T) {
	r := ComDesconto(200, 10)
	t.Log("o resultado foi", r)
}
