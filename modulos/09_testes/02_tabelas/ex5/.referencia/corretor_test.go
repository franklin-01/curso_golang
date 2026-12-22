package romano_test

import (
	"errors"
	"testing"

	"romano"
)

func TestCorretor(t *testing.T) {
	for n, s := range map[int]string{1: "I", 4: "IV", 9: "IX", 14: "XIV", 40: "XL", 90: "XC", 400: "CD", 1994: "MCMXCIV", 3999: "MMMCMXCIX", 444: "CDXLIV", 888: "DCCCLXXXVIII"} {
		if r, err := romano.De(n); r != s || err != nil {
			t.Errorf("De(%d) = %q, %v; o certo e %q", n, r, err, s)
		}
		if r, err := romano.Para(s); r != n || err != nil {
			t.Errorf("Para(%q) = %d, %v; o certo e %d", s, r, err, n)
		}
	}
	for _, n := range []int{0, -1, 4000} {
		if _, err := romano.De(n); !errors.Is(err, romano.ErrLimite) {
			t.Errorf("De(%d) devolveu o erro %v; o certo e ErrLimite", n, err)
		}
	}
	for _, s := range []string{"", "IIII", "IC", "VX", "ABC", "iv", "VV", "IIV", "MMMM", "X ", "IXI", "CMC"} {
		if n, err := romano.Para(s); !errors.Is(err, romano.ErrInvalido) {
			t.Errorf("Para(%q) = %d, %v; o certo e ErrInvalido", s, n, err)
		}
	}
}
