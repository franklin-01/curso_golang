package inverso

import (
	"testing"
	"unicode/utf8"
)

func FuzzInverter(f *testing.F) {
	for _, s := range []string{"", "bom", "é", "maçã"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip()
		}
		r := Inverter(s)
		if !utf8.ValidString(r) {
			t.Errorf("Inverter(%q) = %q, que nao e um texto valido", s, r)
		}
		if volta := Inverter(r); volta != s {
			t.Errorf("ida e volta de %q deu %q", s, volta)
		}
	})
}

func FuzzPalindromo(f *testing.F) {
	for _, s := range []string{"", " ", "Aa", "é x"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip()
		}
		if !Palindromo(s + Inverter(s)) {
			t.Errorf("%q seguido do inverso deveria ser um palindromo", s)
		}
	})
}
