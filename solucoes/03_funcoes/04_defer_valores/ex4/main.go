package main

import "fmt"

func somarSe(limite int, condicao func(int) bool) int {
	soma := 0
	for i := 1; i <= limite; i++ {
		if condicao(i) {
			soma += i
		}
	}
	return soma
}

func ehPar(n int) bool {
	return n%2 == 0
}

func multiploDe(m int) func(int) bool {
	return func(n int) bool {
		return n%m == 0
	}
}

func main() {
	var limite int
	var filtro string
	fmt.Print("Limite: ")
	fmt.Scan(&limite)
	fmt.Print("Filtro: ")
	fmt.Scan(&filtro)

	var condicao func(int) bool
	switch filtro {
	case "par":
		condicao = ehPar
	case "impar":
		condicao = func(n int) bool { return !ehPar(n) }
	case "tres":
		condicao = multiploDe(3)
	case "todos":
		condicao = func(int) bool { return true }
	default:
		fmt.Println("Filtro invalido")
		return
	}
	fmt.Println("Soma:", somarSe(limite, condicao))
}
