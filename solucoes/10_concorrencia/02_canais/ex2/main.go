package main

import "fmt"

func contar(de, ate int) <-chan int {
	saida := make(chan int)
	go func() {
		defer close(saida)
		for n := de; n <= ate; n++ {
			saida <- n
		}
	}()
	return saida
}

func filtrar(entrada <-chan int, f func(int) bool) <-chan int {
	saida := make(chan int)
	go func() {
		defer close(saida)
		for n := range entrada {
			if f(n) {
				saida <- n
			}
		}
	}()
	return saida
}

func somar(entrada <-chan int) int {
	soma := 0
	for n := range entrada {
		soma += n
	}
	return soma
}

func main() {
	multiplos := filtrar(contar(1, 10), func(n int) bool { return n%3 == 0 })
	fmt.Println(somar(multiplos))
}
