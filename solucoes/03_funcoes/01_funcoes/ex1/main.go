package main

import "fmt"

func dobro(n int) int {
	return n * 2
}

func main() {
	var n int
	fmt.Print("Numero: ")
	fmt.Scan(&n)
	fmt.Println("Dobro:", dobro(n))
}
