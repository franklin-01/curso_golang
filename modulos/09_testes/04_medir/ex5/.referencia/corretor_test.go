package compacta_test

import (
	"errors"
	"strings"
	"testing"

	"compacta"
)

func TestCorretor(t *testing.T) {
	for s, certo := range map[string]string{"": "", "a": "a", "aab": "2ab", "aaaab": "4ab", "abb": "a2b", "ééé": "3é", "aAa": "aAa", strings.Repeat("x", 12): "12x", "  \n": "2 \n"} {
		if r, err := compacta.Compactar(s); r != certo || err != nil {
			t.Errorf("Compactar(%q) = %q, %v; o certo e %q", s, r, err, certo)
		}
		if r, err := compacta.Descompactar(certo); r != s || err != nil {
			t.Errorf("Descompactar(%q) = %q, %v; o certo e %q", certo, r, err, s)
		}
	}
	for _, s := range []string{"a1", "0", "\xff"} {
		if _, err := compacta.Compactar(s); !errors.Is(err, compacta.ErrEntrada) {
			t.Errorf("Compactar(%q) devolveu o erro %v; o certo e ErrEntrada", s, err)
		}
	}
	for _, s := range []string{"a3", "3", "0a", "1a", "03a", "1000001a", "99999999999999999999999a", "2\xff"} {
		if _, err := compacta.Descompactar(s); !errors.Is(err, compacta.ErrFormato) {
			t.Errorf("Descompactar(%q) devolveu o erro %v; o certo e ErrFormato", s, err)
		}
	}
	if r, err := compacta.Descompactar("1000000a"); len(r) != 1000000 || err != nil {
		t.Errorf("Descompactar(1000000a) devolveu %d bytes e %v", len(r), err)
	}
	longo := strings.Repeat("z", 1500000)
	c, err := compacta.Compactar(longo)
	if err != nil || len(c) > 100 {
		t.Fatalf("Compactar de 1500000 letras devolveu %d bytes e %v", len(c), err)
	}
	if r, err := compacta.Descompactar(c); r != longo || err != nil {
		t.Errorf("a ida e volta de 1500000 letras falhou: %v", err)
	}
}
