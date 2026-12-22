package main

import (
	"strings"
	"testing"
)

func TestExecutar(t *testing.T) {
	casos := []struct {
		nome    string
		args    []string
		entrada string
		saida   string
		erros   string
		codigo  int
	}{
		{"soma", nil, "1\n2.5\n", "3.5\n", "", 0},
		{"media", []string{"-media"}, "1\n\n2.5\n", "1.75\n", "", 0},
		{"soma de nada", nil, "", "0\n", "", 0},
		{"numero invalido", nil, "1\nx\n", "", "Erro: linha 2: numero invalido: \"x\"\n", 1},
		{"media de nada", []string{"-media"}, "", "", "Erro: nenhum numero\n", 1},
		{"opcao desconhecida", []string{"-xyz"}, "1\n", "", "flag provided but not defined", 2},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var saida, erros strings.Builder
			codigo := executar(c.args, strings.NewReader(c.entrada), &saida, &erros)
			if codigo != c.codigo {
				t.Errorf("codigo %d; esperado %d", codigo, c.codigo)
			}
			if saida.String() != c.saida {
				t.Errorf("saida %q; esperado %q", saida.String(), c.saida)
			}
			if !strings.HasPrefix(erros.String(), c.erros) {
				t.Errorf("erros %q; esperado %q", erros.String(), c.erros)
			}
		})
	}
}
