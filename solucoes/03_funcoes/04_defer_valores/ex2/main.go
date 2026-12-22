package main

import "fmt"

func dobro(n int) int {
	return n * 2
}

func duasVezes(n int, f func(int) int) int {
	return f(f(n))
}

func main() {
	fmt.Println("Dobro duas vezes:", duasVezes(5, dobro))
	fmt.Println("Mais 3 duas vezes:", duasVezes(5, func(n int) int {
		return n + 3
	}))
}
