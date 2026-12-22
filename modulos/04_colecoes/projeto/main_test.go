package main

import (
	"strings"
	"testing"
)

func TestPalavras(t *testing.T) {
	for linha, certo := range map[string]string{
		"Olá, mundo! Go-lang 2": "olá|mundo|go|lang|2",
		"":                      "",
		" ... ":                 "",
		"fim":                   "fim",
	} {
		if r := strings.Join(palavras(linha), "|"); r != certo {
			t.Errorf("palavras(%q) devolveu %q; o certo e %q", linha, r, certo)
		}
	}
}

func TestMaisFrequentes(t *testing.T) {
	c := contar([]string{"b", "a", "b", "c", "d", "a", "b"})
	if c["b"] != 3 || len(c) != 4 {
		t.Errorf("contar devolveu %v", c)
	}
	if r := strings.Join(maisFrequentes(c, 3), " "); r != "b a c" {
		t.Errorf("maisFrequentes(3) devolveu %q; o certo e \"b a c\"", r)
	}
	if r := maisFrequentes(c, 10); len(r) != 4 {
		t.Errorf("maisFrequentes(10) com 4 palavras devolveu %v", r)
	}
}
