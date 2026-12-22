package main

import "fmt"

func main() {
	nome := "Carla"
	sobrenome := "Dias"
	altura := 1.68

	completo := nome + " " + sobrenome
	tamanho := len(completo)
	metros := int(altura)

	fmt.Println("Nome completo:", completo)
	fmt.Println("Tamanho:", tamanho)
	fmt.Println("Altura:", altura)
	fmt.Println("Metros inteiros:", metros)
}
