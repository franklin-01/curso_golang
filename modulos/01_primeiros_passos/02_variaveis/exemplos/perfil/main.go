package main

import "fmt"

func main() {
	const curso = "Go"

	nome := "Ana"
	var idade int = 20
	var aulas int

	fmt.Println(nome, "tem", idade, "anos")
	fmt.Println("Curso:", curso)
	fmt.Println("Aulas feitas:", aulas)

	// O valor de uma variavel pode mudar.
	aulas = 3
	fmt.Println("Aulas feitas:", aulas)

	// Troca de valores.
	hoje, amanha := "ler", "praticar"
	hoje, amanha = amanha, hoje
	fmt.Println("Hoje:", hoje)
	fmt.Println("Amanha:", amanha)
}
