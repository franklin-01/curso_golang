package main

import (
	"fmt"
	"slices"
)

func main() {
	votos := []string{"pizza", "sushi", "pizza", "feijoada", "sushi", "pizza"}

	contagem := make(map[string]int)
	for _, v := range votos {
		contagem[v]++
	}

	var opcoes []string
	for opcao := range contagem {
		opcoes = append(opcoes, opcao)
	}
	slices.Sort(opcoes)

	for _, opcao := range opcoes {
		fmt.Printf("%-10s%d\n", opcao, contagem[opcao])
	}

	if _, ok := contagem["lasanha"]; !ok {
		fmt.Println("Ninguem votou em lasanha")
	}
}
