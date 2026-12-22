package main

import (
	"errors"
	"testing"
)

func TestComprar(t *testing.T) {
	if err := comprar(map[string]int{"a": 1}, "a"); err != nil {
		t.Errorf("comprar um produto disponivel devolveu %v", err)
	}
	if err := comprar(map[string]int{}, "a"); !errors.Is(err, ErrEsgotado) {
		t.Errorf("comprar um produto esgotado deve devolver ErrEsgotado; devolveu %v", err)
	}
}
