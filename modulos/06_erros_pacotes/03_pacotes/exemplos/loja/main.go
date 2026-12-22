package main

import (
	"fmt"

	"loja/estoque"
	"loja/preco"
)

func main() {
	e := estoque.Novo()
	e.Entrar("caderno", 10)

	if err := e.Sair("caderno", 3); err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println("Restam:", e.Quantidade("caderno"))
	fmt.Printf("Total: %.2f\n", preco.ComDesconto(3*12.5, 10))

	if err := e.Sair("caderno", 100); err != nil {
		fmt.Println("Erro:", err)
	}
}
