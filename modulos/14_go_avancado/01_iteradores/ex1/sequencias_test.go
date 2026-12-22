package sequencias

import (
	"fmt"
	"slices"
	"testing"
)

func TestContar(t *testing.T) {
	for _, c := range []struct {
		de, ate, passo int
		certo          string
	}{{1, 5, 1, "[1 2 3 4 5]"}, {0, 10, 4, "[0 4 8]"}, {3, 1, -1, "[3 2 1]"}, {5, 0, -3, "[5 2]"}, {2, 1, 1, "[]"}, {1, 2, -1, "[]"}, {1, 5, 0, "[]"}, {4, 4, 1, "[4]"}} {
		if s := fmt.Sprint(slices.Collect(Contar(c.de, c.ate, c.passo))); s != c.certo {
			t.Errorf("Contar(%d, %d, %d) deu %s; o certo e %s", c.de, c.ate, c.passo, s, c.certo)
		}
	}
	ultimo := 0
	for n := range Contar(1, 1_000_000_000_000, 1) {
		if ultimo = n; n == 3 {
			break
		}
	}
	if ultimo != 3 {
		t.Errorf("o for com break parou em %d; o certo e 3", ultimo)
	}
}

func TestDoFim(t *testing.T) {
	s := ""
	for i, v := range DoFim([]string{"a", "b", "c"}) {
		s += fmt.Sprint(i, v, " ")
		if i == 1 {
			break
		}
	}
	if s != "2c 1b " {
		t.Errorf("DoFim com break no indice 1 deu %q; o certo e %q", s, "2c 1b ")
	}
	for range DoFim([]int(nil)) {
		t.Errorf("DoFim de um slice vazio entregou um valor")
	}
}

func TestRepetir(t *testing.T) {
	var s []int
	for v := range Repetir(1, 2, 3) {
		if s = append(s, v); len(s) == 7 {
			break
		}
	}
	if fmt.Sprint(s) != "[1 2 3 1 2 3 1]" {
		t.Errorf("Repetir(1, 2, 3) deu %v", s)
	}
	for range Repetir[int]() {
		t.Fatalf("Repetir sem valores entregou um valor")
	}
}
