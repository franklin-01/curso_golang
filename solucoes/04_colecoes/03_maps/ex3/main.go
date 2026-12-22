package main

import (
	"fmt"
	"slices"
)

func contar(itens []string) map[string]int {
	contagem := make(map[string]int)
	for _, item := range itens {
		contagem[item]++
	}
	return contagem
}

func chavesOrdenadas(m map[string]int) []string {
	var chaves []string
	for chave := range m {
		chaves = append(chaves, chave)
	}
	slices.Sort(chaves)
	return chaves
}

func main() {
	var palavras []string
	for {
		var p string
		fmt.Print("Palavra: ")
		fmt.Scan(&p)
		if p == "fim" {
			break
		}
		palavras = append(palavras, p)
	}

	contagem := contar(palavras)
	for _, p := range chavesOrdenadas(contagem) {
		fmt.Printf("%s: %d\n", p, contagem[p])
	}
	fmt.Println("Diferentes:", len(contagem))
}
