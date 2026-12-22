package main

import "fmt"

func main() {
	var n int
	fmt.Print("Numero: ")
	fmt.Scan(&n)

	pares, impares, quantidade := 0, 0, 0
	for i := 1; i <= n; i++ {
		if i%2 == 0 {
			pares += i
			quantidade++
		} else {
			impares += i
		}
	}

	fmt.Println("Soma dos pares:", pares)
	fmt.Println("Quantidade de pares:", quantidade)
	fmt.Println("Soma dos impares:", impares)
}
