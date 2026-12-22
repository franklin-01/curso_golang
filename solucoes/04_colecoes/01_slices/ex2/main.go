package main

import "fmt"

func pares(limite int) []int {
	var lista []int
	for n := 2; n <= limite; n += 2 {
		lista = append(lista, n)
	}
	return lista
}

func dobrar(numeros []int) {
	for i := range numeros {
		numeros[i] *= 2
	}
}

func main() {
	var limite int
	fmt.Print("Limite: ")
	fmt.Scan(&limite)

	lista := pares(limite)
	fmt.Println("Pares:", lista)
	dobrar(lista)
	fmt.Println("Dobrados:", lista)
}
