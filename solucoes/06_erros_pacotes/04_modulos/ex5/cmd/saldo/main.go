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
	receitas := resumo.Total(lista, lancamento.Receita)
	despesas := resumo.Total(lista, lancamento.Despesa)

	fmt.Println("Receitas:", receitas)
	fmt.Println("Despesas:", despesas)
	fmt.Println("Saldo:", receitas-despesas)
	for _, err := range erros {
		fmt.Println(err)
	}
}
