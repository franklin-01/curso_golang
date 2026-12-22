package main

import "fmt"

func main() {
	var dia int
	fmt.Print("Dia (1 a 7): ")
	fmt.Scan(&dia)

	switch dia {
	case 1:
		fmt.Println("Domingo")
	case 2:
		fmt.Println("Segunda")
		// Complete os outros casos e o default.
	}
}
