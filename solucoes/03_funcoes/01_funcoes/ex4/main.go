package main

import "fmt"

func ehPrimo(n int) bool {
	if n < 2 {
		return false
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func contarPrimos(limite int) int {
	total := 0
	for n := 2; n <= limite; n++ {
		if ehPrimo(n) {
			total++
		}
	}
	return total
}

func main() {
	for {
		var n int
		fmt.Print("Numero: ")
		fmt.Scan(&n)
		if n == 0 {
			break
		}
		resposta := "nao e primo"
		if ehPrimo(n) {
			resposta = "e primo"
		}
		fmt.Printf("%d %s; ha %d primos ate ele\n", n, resposta, contarPrimos(n))
	}
}
