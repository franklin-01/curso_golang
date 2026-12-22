package fatura_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fatura"
)

var atualizar = flag.Bool("atualizar", false, "grava os arquivos de referencia")

func TestEscrever(t *testing.T) {
	itens := []fatura.Item{{Nome: "caderno", Quantidade: 3, Preco: 1205}, {Nome: "cola", Quantidade: 2, Preco: 450}}
	casos := []struct {
		nome   string
		fatura fatura.Fatura
	}{
		{"simples", fatura.Fatura{Cliente: "Ana", Itens: itens}},
		{"desconto", fatura.Fatura{Cliente: "Rui", Itens: itens, Desconto: 10}},
		{"vazia", fatura.Fatura{Cliente: "Bia"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var s strings.Builder
			c.fatura.Escrever(&s)
			arquivo := filepath.Join("testdata", c.nome+".golden")
			if *atualizar {
				if err := os.WriteFile(arquivo, []byte(s.String()), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			esperado, err := os.ReadFile(arquivo)
			if err != nil {
				t.Fatal(err)
			}
			if s.String() != string(esperado) {
				t.Errorf("a saida mudou:\n%s\nesperado:\n%s", s.String(), esperado)
			}
		})
	}
}
