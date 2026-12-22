// Package resumo faz as contas sobre os lancamentos.
package resumo

import (
	"slices"
	"strings"

	"exemplo.com/financas/internal/lancamento"
)

// Total soma os valores de um tipo.
func Total(lista []lancamento.Lancamento, tipo lancamento.Tipo) int {
	total := 0
	for _, l := range lista {
		if l.Tipo == tipo {
			total += l.Valor
		}
	}
	return total
}

// Categoria e o gasto total de uma categoria.
type Categoria struct {
	Nome  string
	Total int
}

// PorCategoria soma as despesas, da maior categoria para a menor.
func PorCategoria(lista []lancamento.Lancamento) []Categoria {
	totais := make(map[string]int)
	for _, l := range lista {
		if l.Tipo == lancamento.Despesa {
			totais[l.Categoria] += l.Valor
		}
	}
	var categorias []Categoria
	for nome, total := range totais {
		categorias = append(categorias, Categoria{Nome: nome, Total: total})
	}
	slices.SortFunc(categorias, func(a, b Categoria) int {
		if a.Total != b.Total {
			return b.Total - a.Total
		}
		return strings.Compare(a.Nome, b.Nome)
	})
	return categorias
}
