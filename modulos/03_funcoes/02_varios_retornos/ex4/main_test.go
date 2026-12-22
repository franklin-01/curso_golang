package main

import "testing"

func TestTempo(t *testing.T) {
	if h, m, s, ok := separar(9384); h != 2 || m != 36 || s != 24 || !ok {
		t.Errorf("separar(9384) devolveu %d %d %d %v; o certo e 2 36 24 true", h, m, s, ok)
	}
	if _, _, _, ok := separar(-1); ok {
		t.Errorf("separar(-1) devolveu ok true; o certo e false")
	}
	for total, certo := range map[int]string{0: "00:00:00", 59: "00:00:59", 9384: "02:36:24", 360000: "100:00:00", -5: "tempo invalido"} {
		if r := formatar(total); r != certo {
			t.Errorf("formatar(%d) devolveu %q; o certo e %q", total, r, certo)
		}
	}
}
