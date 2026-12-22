package romano_test

import (
	"errors"
	"testing"

	"romano"
)

func TestDe(t *testing.T) {
	casos := []struct {
		nome     string
		n        int
		esperado string
	}{
		{"um", 1, "I"}, {"tres", 3, "III"}, {"quatro", 4, "IV"}, {"nove", 9, "IX"},
		{"quarenta", 40, "XL"}, {"noventa", 90, "XC"}, {"quatrocentos", 400, "CD"},
		{"quinhentos", 500, "D"}, {"misto", 1994, "MCMXCIV"}, {"maior", 3999, "MMMCMXCIX"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if r, err := romano.De(c.n); r != c.esperado || err != nil {
				t.Errorf("De(%d) = %q, %v; esperado %q", c.n, r, err, c.esperado)
			}
		})
	}
}

func TestDeForaDoLimite(t *testing.T) {
	for _, n := range []int{-1, 0, 4000} {
		if _, err := romano.De(n); !errors.Is(err, romano.ErrLimite) {
			t.Errorf("De(%d) devolveu %v; esperado ErrLimite", n, err)
		}
	}
}

func TestParaInvalido(t *testing.T) {
	for nome, s := range map[string]string{"vazio": "", "repetido": "IIII", "subtracao proibida": "IC",
		"ordem": "VX", "letras": "ABC", "minusculas": "iv", "sobra": "XQ"} {
		t.Run(nome, func(t *testing.T) {
			if n, err := romano.Para(s); !errors.Is(err, romano.ErrInvalido) {
				t.Errorf("Para(%q) = %d, %v; esperado ErrInvalido", s, n, err)
			}
		})
	}
}

func TestIdaEVolta(t *testing.T) {
	for n := 1; n <= 3999; n++ {
		s, err := romano.De(n)
		if err != nil {
			t.Fatalf("De(%d): %v", n, err)
		}
		if r, err := romano.Para(s); r != n || err != nil {
			t.Fatalf("Para(%q) = %d, %v; esperado %d", s, r, err, n)
		}
	}
}
