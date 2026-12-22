package main

import "fmt"

func entrada(estoque map[string]int, produto string, quantidade int) {
	estoque[produto] += quantidade
}

func consultar(estoque map[string]int, produto string) (int, bool) {
	quantidade, ok := estoque[produto]
	return quantidade, ok
}

func retirar(estoque map[string]int, produto string) {
	delete(estoque, produto)
}

func main() {
	estoque := make(map[string]int)
	entrada(estoque, "caneta", 10)
	entrada(estoque, "caderno", 5)
	entrada(estoque, "caneta", 3)
	retirar(estoque, "caderno")

	canetas, _ := consultar(estoque, "caneta")
	_, temCaderno := consultar(estoque, "caderno")
	fmt.Println("Canetas:", canetas)
	fmt.Println("Cadernos no estoque:", temCaderno)
}
