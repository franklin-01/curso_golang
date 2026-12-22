package main

import "fmt"

func soma(numeros []int) int {
	total := 0
	for _, n := range numeros {
		total += n
	}
	return total
}

func main() {
	numeros := []int{2, 4, 6, 8}
	fmt.Println("Itens:", len(numeros))
	fmt.Println("Soma:", soma(numeros))
	fmt.Println("Ultimo:", numeros[len(numeros)-1])
}
