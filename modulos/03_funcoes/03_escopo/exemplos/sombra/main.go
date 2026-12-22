package main

import "fmt"

const limite = 3

func dobrar(n int) int {
	n = n * 2
	return n
}

func main() {
	n := 1
	fmt.Println(n)

	if n < limite {
		n := 10 // outra variavel, que so existe neste bloco
		fmt.Println(n)
	}
	fmt.Println(n)

	fmt.Println(dobrar(n)) // a funcao trabalha com uma copia
	fmt.Println(n)
}
