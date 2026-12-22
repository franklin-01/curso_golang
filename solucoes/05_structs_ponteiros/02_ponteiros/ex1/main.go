package main

import "fmt"

func dobrar(n *int) {
	*n = *n * 2
}

func main() {
	numero := 21
	fmt.Println("Antes:", numero)
	dobrar(&numero)
	fmt.Println("Depois:", numero)
}
