package etiqueta

import (
	"slices"
	"testing"
)

func TestLimpar(t *testing.T) {
	casos := []struct {
		nome     string
		entrada  []string
		esperado []string
	}{
		{"nada a fazer", []string{"b", "a"}, []string{"b", "a"}},
		{"espacos", []string{"  go ", "\tvim"}, []string{"go", "vim"}},
		{"maiusculas", []string{"Go", "LINUX"}, []string{"go", "linux"}},
		{"vazias", []string{"", "a", "  "}, []string{"a"}},
		{"repetidas", []string{"a", "b", "a"}, []string{"a", "b"}},
		{"iguais depois de arrumar", []string{"Go", " go "}, []string{"go"}},
		{"lista vazia", nil, []string{}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if r := Limpar(c.entrada); !slices.Equal(r, c.esperado) {
				t.Errorf("Limpar(%q) = %q; esperado %q", c.entrada, r, c.esperado)
			}
		})
	}
}

func TestLimparSemEfeitos(t *testing.T) {
	entrada := []string{"", "A", "B"}
	Limpar(entrada)
	if !slices.Equal(entrada, []string{"", "A", "B"}) {
		t.Errorf("Limpar mudou a lista recebida para %q", entrada)
	}
	if r := Limpar([]string{" "}); r == nil {
		t.Error("Limpar devolveu nil; esperado um slice vazio")
	}
}
