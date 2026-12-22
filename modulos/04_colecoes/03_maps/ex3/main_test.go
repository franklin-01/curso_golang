package main

import (
	"fmt"
	"testing"
)

func TestContar(t *testing.T) {
	m := contar([]string{"b", "a", "b", "c", "b"})
	if m["b"] != 3 || m["a"] != 1 || len(m) != 3 {
		t.Errorf("contar([b a b c b]) devolveu %v", m)
	}
	if r := fmt.Sprint(chavesOrdenadas(m)); r != "[a b c]" {
		t.Errorf("chavesOrdenadas devolveu %s; o certo e [a b c]", r)
	}
}
