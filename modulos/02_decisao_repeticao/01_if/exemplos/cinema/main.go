package main

import "fmt"

func main() {
	var idade int
	fmt.Print("Idade: ")
	fmt.Scan(&idade)

	preco := 40.0
	if idade < 12 {
		preco = 15.0
	} else if idade < 18 || idade >= 60 {
		preco = 20.0
	}
	fmt.Printf("Ingresso: R$ %.2f\n", preco)

	if idade >= 18 {
		fmt.Println("Todos os filmes liberados")
	} else {
		fmt.Println("Confira a classificacao do filme")
	}
}
