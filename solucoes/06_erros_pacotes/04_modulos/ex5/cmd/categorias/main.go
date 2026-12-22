package main

import (
	"bufio"
	"fmt"
	"os"

	"exemplo.com/financas/internal/lancamento"
	"exemplo.com/financas/internal/resumo"
)

func main() {
	lista, erros := lancamento.LerTodos(bufio.NewScanner(os.Stdin))
	total := resumo.Total(lista, lancamento.Despesa)
	for _, c := range resumo.PorCategoria(lista) {
		porcentagem := float64(c.Total) / float64(total) * 100
		fmt.Printf("%-14s%9d  %.0f%%\n", c.Nome, c.Total, porcentagem)
	}
	for _, err := range erros {
		fmt.Println(err)
	}
}
