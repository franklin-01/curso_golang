package main

import "fmt"

func main() {
	var inicio int
	fmt.Print("Inicio: ")
	fmt.Scan(&inicio)

	for i := inicio; i >= 1; i-- {
		fmt.Printf("%d...\n", i)
	}
	fmt.Println("Fogo!")
}
