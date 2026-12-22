package main

import (
	"fmt"
	"slices"
)

func inverter(s []int) []int {
	copia := slices.Clone(s)
	slices.Reverse(copia)
	return copia
}

func ordenar(s []int) []int {
	copia := slices.Clone(s)
	slices.Sort(copia)
	return copia
}

func main() {
	numeros := []int{3, 1, 2}
	fmt.Println("Invertida:", inverter(numeros))
	fmt.Println("Ordenada:", ordenar(numeros))
	fmt.Println("Original:", numeros)
}
