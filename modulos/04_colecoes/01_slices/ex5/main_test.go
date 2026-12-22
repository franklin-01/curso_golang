package main

import "testing"

func TestVendas(t *testing.T) {
	for v, certo := range map[int]string{55: "*****", 9: "", 10: "*", 0: ""} {
		if r := barra(v); r != certo {
			t.Errorf("barra(%d) devolveu %q; o certo e %q", v, r, certo)
		}
	}
	if r := indiceDoMaior([]int{3, 9, 4}); r != 1 {
		t.Errorf("indiceDoMaior([3 9 4]) devolveu %d; o certo e 1", r)
	}
	if r := indiceDoMaior(nil); r != -1 {
		t.Errorf("indiceDoMaior de lista vazia devolveu %d; o certo e -1", r)
	}
	if r := total([]int{1, 2, 3}); r != 6 {
		t.Errorf("total([1 2 3]) devolveu %d; o certo e 6", r)
	}
}
