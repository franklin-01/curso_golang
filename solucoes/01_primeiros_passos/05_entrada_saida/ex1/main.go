package main

import "fmt"

func main() {
	var nome string
	fmt.Print("Seu nome: ")
	fmt.Scan(&nome)

	fmt.Printf("Bem-vindo(a), %s!\n", nome)
}
