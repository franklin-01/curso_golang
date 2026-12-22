package main

import "fmt"

func contarSe(limite int, condicao func(int) bool) int {
	total := 0
	for i := 1; i <= limite; i++ {
		if condicao(i) {
			total++
		}
	}
	return total
}

func par(n int) bool { return n%2 == 0 }

func novoContador() func() int {
	total := 0
	return func() int {
		total++
		return total
	}
}

func main() {
	defer fmt.Println("Fim do programa")

	fmt.Println("Pares ate 10:", contarSe(10, par))
	fmt.Println("Maiores que 7:", contarSe(10, func(n int) bool {
		return n > 7
	}))

	senha := novoContador()
	fmt.Println("Senha:", senha())
	fmt.Println("Senha:", senha())
}
