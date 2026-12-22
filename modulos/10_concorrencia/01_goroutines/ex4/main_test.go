package main

import (
	"strings"
	"testing"
	"testing/iotest"
)

func TestContarPalavras(t *testing.T) {
	if n, err := contarPalavras(strings.NewReader(" a b\n\nc ")); n != 3 || err != nil {
		t.Errorf("contarPalavras devolveu %d e %v; o certo e 3 e nil", n, err)
	}
	if _, err := contarPalavras(iotest.ErrReader(iotest.ErrTimeout)); err == nil {
		t.Errorf("o erro de leitura foi ignorado")
	}
}
