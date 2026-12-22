package main

import "fmt"

func atender(idade int) {
	fmt.Println("Bem-vindo!")
	if idade < 0 {
		fmt.Println("Idade invalida")
		return
	}
	if idade < 18 {
		fmt.Println("So com um responsavel")
		return
	}
	fmt.Println("Pode entrar")
	fmt.Println("Ate logo!")
}

func main() {
	var idade int
	fmt.Print("Idade: ")
	fmt.Scan(&idade)
	atender(idade)
}
