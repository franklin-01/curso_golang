package main

import "fmt"

func main() {
	copo1 := "suco"
	copo2 := "agua"

	fmt.Println("Antes")
	fmt.Println("Copo 1:", copo1)
	fmt.Println("Copo 2:", copo2)
	fmt.Println()

	// Cada copo recebe o valor do outro, ao mesmo tempo.
	copo1, copo2 = copo2, copo1

	fmt.Println("Depois")
	fmt.Println("Copo 1:", copo1)
	fmt.Println("Copo 2:", copo2)
}
