package main

import (
	"fmt"
	"slices"
)

// maiores devolve os n maiores valores, sem mudar a lista recebida.
func maiores(pontos []int, n int) []int {
	copia := slices.Clone(pontos)
	slices.Sort(copia)
	slices.Reverse(copia)
	if n > len(copia) {
		n = len(copia)
	}
	return copia[:n]
}

func main() {
	pontos := []int{40, 95, 60, 80}
	fmt.Println("Podio:", maiores(pontos, 3))
	fmt.Println("Original:", pontos)
	fmt.Println("Tem 80?", slices.Contains(pontos, 80))

	janela := pontos[1:3]
	janela[0] = 0
	fmt.Println("Depois de mudar a janela:", pontos)
}
