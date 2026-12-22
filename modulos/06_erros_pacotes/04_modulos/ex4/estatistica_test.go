package estatistica

import (
	"errors"
	"fmt"
	"testing"
)

func TestEstatistica(t *testing.T) {
	funcoes := map[string]func([]float64) (float64, error){"Media": Media, "Mediana": Mediana, "Moda": Moda}
	casos := []struct {
		nome    string
		valores []float64
		certo   float64
	}{
		{"Media", []float64{1, 2, 6}, 3},
		{"Mediana", []float64{9, 1, 5}, 5},
		{"Mediana", []float64{9, 1, 5, 7}, 6},
		{"Moda", []float64{3, 1, 3, 2}, 3},
		{"Moda", []float64{5, 5, 2, 2, 9}, 2},
	}
	for _, c := range casos {
		antes := fmt.Sprint(c.valores)
		r, err := funcoes[c.nome](c.valores)
		if err != nil || r != c.certo {
			t.Errorf("%s(%s) devolveu %v e %v; o certo e %v e nil", c.nome, antes, r, err, c.certo)
		}
		if fmt.Sprint(c.valores) != antes {
			t.Errorf("%s mudou a lista recebida", c.nome)
		}
	}
	for nome, f := range funcoes {
		if _, err := f(nil); !errors.Is(err, ErrVazio) {
			t.Errorf("%s de uma lista vazia devolveu %v; o certo e ErrVazio", nome, err)
		}
	}
}
