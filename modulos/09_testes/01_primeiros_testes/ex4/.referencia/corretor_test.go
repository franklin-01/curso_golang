package pagina_test

import (
	"fmt"
	"testing"

	"pagina"
)

func TestCorretor(t *testing.T) {
	for _, c := range []struct {
		n, tamanho int
		certo      string
	}{{5, 2, "[[1 2] [3 4] [5]]"}, {4, 2, "[[1 2] [3 4]]"}, {0, 3, "[]"}, {2, 0, "[[1] [2]]"}, {2, -5, "[[1] [2]]"}, {1, 9, "[[1]]"}} {
		var lista []int
		for i := range c.n {
			lista = append(lista, i+1)
		}
		if r := fmt.Sprint(pagina.Dividir(lista, c.tamanho)); r != c.certo {
			t.Errorf("com %d itens e tamanho %d, veio %s; o certo e %s", c.n, c.tamanho, r, c.certo)
		}
	}
}
