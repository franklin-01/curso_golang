package main

import "fmt"

func somaAte(n int) int {
	soma := 0
	for i := 1; i <= n; i++ {
		soma = soma + i
	}
	return soma
}

func main() {
	fmt.Println("Soma ate 4:", somaAte(4))
}
