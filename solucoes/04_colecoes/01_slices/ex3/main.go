package main

import "fmt"

func extremos(numeros []int) (menor, maior int, ok bool) {
	if len(numeros) == 0 {
		return 0, 0, false
	}
	menor, maior = numeros[0], numeros[0]
	for _, n := range numeros {
		if n < menor {
			menor = n
		}
		if n > maior {
			maior = n
		}
	}
	return menor, maior, true
}

func posicao(numeros []int, procurado int) int {
	for i, n := range numeros {
		if n == procurado {
			return i
		}
	}
	return -1
}

func main() {
	var quantidade int
	fmt.Print("Quantidade: ")
	fmt.Scan(&quantidade)

	var numeros []int
	for range quantidade {
		var n int
		fmt.Scan(&n)
		numeros = append(numeros, n)
	}

	menor, maior, ok := extremos(numeros)
	if !ok {
		fmt.Println("Lista vazia")
		return
	}

	var procurado int
	fmt.Print("Procurar: ")
	fmt.Scan(&procurado)
	fmt.Println("Menor:", menor)
	fmt.Println("Maior:", maior)
	fmt.Println("Posicao:", posicao(numeros, procurado))
}
