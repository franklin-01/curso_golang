package compacta_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"compacta"
)

func casos() map[string]struct{ normal, curto string } {
	return map[string]struct{ normal, curto string }{
		"vazio":           {"", ""},
		"uma letra":       {"a", "a"},
		"sem repeticao":   {"abc", "abc"},
		"repeticao":       {"aaaab", "4ab"},
		"no fim":          {"abb", "a2b"},
		"acentos":         {"ééé", "3é"},
		"mais de 9":       {strings.Repeat("x", 12), "12x"},
		"limite completo": {strings.Repeat("x", 1000000), "1000000x"},
	}
}

func TestCompactar(t *testing.T) {
	for nome, c := range casos() {
		t.Run(nome, func(t *testing.T) {
			if r, err := compacta.Compactar(c.normal); r != c.curto || err != nil {
				t.Errorf("veio %.50q, %v; esperado %q", r, err, c.curto)
			}
		})
	}
}

func TestDescompactar(t *testing.T) {
	for nome, c := range casos() {
		t.Run(nome, func(t *testing.T) {
			if r, err := compacta.Descompactar(c.curto); r != c.normal || err != nil {
				t.Errorf("Descompactar(%q) = %.50q, %v; esperado %.50q", c.curto, r, err, c.normal)
			}
		})
	}
}

func TestErros(t *testing.T) {
	for _, s := range []string{"a1", "\xff"} {
		if _, err := compacta.Compactar(s); !errors.Is(err, compacta.ErrEntrada) {
			t.Errorf("Compactar(%q) devolveu %v; esperado ErrEntrada", s, err)
		}
	}
	for _, s := range []string{"a3", "0a", "1a", "03a", "1000001a", "9999999999999a", "\xff"} {
		if _, err := compacta.Descompactar(s); !errors.Is(err, compacta.ErrFormato) {
			t.Errorf("Descompactar(%q) devolveu %v; esperado ErrFormato", s, err)
		}
	}
}

func ExampleCompactar() {
	fmt.Println(compacta.Compactar("aaaab"))
	// Output: 4ab <nil>
}

func FuzzIdaEVolta(f *testing.F) {
	f.Add("aaaab")
	f.Add("é  é")
	f.Fuzz(func(t *testing.T, s string) {
		c, err := compacta.Compactar(s)
		if err != nil {
			t.Skip()
		}
		if r, err := compacta.Descompactar(c); r != s || err != nil {
			t.Errorf("%q virou %q, que voltou como %q, %v", s, c, r, err)
		}
	})
}

func FuzzDescompactar(f *testing.F) {
	f.Add("4ab")
	f.Add("99999999999999999999a")
	f.Fuzz(func(t *testing.T, s string) { compacta.Descompactar(s) })
}

func BenchmarkCompactar(b *testing.B) {
	s := strings.Repeat("aaaab", 1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		compacta.Compactar(s)
	}
}

func BenchmarkDescompactar(b *testing.B) {
	s := strings.Repeat("4ab", 1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		compacta.Descompactar(s)
	}
}
