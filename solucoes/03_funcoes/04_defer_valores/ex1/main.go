package main

import "fmt"

func atender(idade int) {
	fmt.Println("Bem-vindo!")
	defer fmt.Println("Ate logo!")

	if idade < 0 {
		fmt.Println("Idade invalida")
		return
	}
	if idade < 18 {
		fmt.Println("So com um responsavel")
		return
	}
	fmt.Println("Pode entrar")
}

func main() {
	var idade int
	fmt.Print("Idade: ")
	fmt.Scan(&idade)
	atender(idade)
}
