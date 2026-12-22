package main

import (
	"strings"
	"testing"
)

func TestCorretor(t *testing.T) {
	for _, c := range []struct {
		args                  []string
		entrada, saida, erros string
		codigo                int
	}{
		{nil, "1\n\n2.5\n", "3.5\n", "", 0},
		{[]string{"-media"}, "1\n2.5\n", "1.75\n", "", 0},
		{nil, "", "0\n", "", 0},
		{nil, "1\n\nx\n", "", "Erro: linha 3: numero invalido: \"x\"\n", 1},
		{[]string{"-media"}, "", "", "Erro: nenhum numero\n", 1},
		{[]string{"-xyz"}, "1", "", "flag provided but not defined: -xyz", 2},
	} {
		var saida, erros strings.Builder
		codigo := executar(c.args, strings.NewReader(c.entrada), &saida, &erros)
		if codigo != c.codigo || saida.String() != c.saida || !strings.HasPrefix(erros.String(), c.erros) || c.erros == "" && erros.Len() > 0 {
			t.Errorf("com os argumentos %q e a entrada %q: codigo %d, saida %q, erros %q", c.args, c.entrada, codigo, saida.String(), erros.String())
		}
	}
}
