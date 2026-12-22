package main

import "fmt"

func maior(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func maiorDeTres(a, b, c int) int {
	return maior(maior(a, b), c)
}

func main() {
	var a, b, c int
	fmt.Print("Numeros: ")
	fmt.Scan(&a, &b, &c)
	fmt.Println("Maior:", maiorDeTres(a, b, c))
}
