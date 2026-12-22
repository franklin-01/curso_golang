package main

import "testing"

func TestExtremos(t *testing.T) {
	if a, b, ok := extremos([]int{-4, -9, -1}); a != -9 || b != -1 || !ok {
		t.Errorf("extremos([-4 -9 -1]) devolveu %d %d %v; o certo e -9 -1 true", a, b, ok)
	}
	if _, _, ok := extremos(nil); ok {
		t.Errorf("com a lista vazia, ok deve ser false")
	}
}

func TestPosicao(t *testing.T) {
	s := []int{7, 3, 9, 3}
	for procurado, certo := range map[int]int{7: 0, 3: 1, 9: 2, 5: -1} {
		if r := posicao(s, procurado); r != certo {
			t.Errorf("posicao(%v, %d) devolveu %d; o certo e %d", s, procurado, r, certo)
		}
	}
}
