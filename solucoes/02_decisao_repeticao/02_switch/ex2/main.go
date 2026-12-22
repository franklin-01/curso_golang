package main

import "fmt"

func main() {
	var mes int
	fmt.Print("Mes: ")
	fmt.Scan(&mes)

	switch mes {
	case 1, 3, 5, 7, 8, 10, 12:
		fmt.Println("Dias:", 31)
	case 4, 6, 9, 11:
		fmt.Println("Dias:", 30)
	case 2:
		fmt.Println("Dias:", 28)
	default:
		fmt.Println("Mes invalido")
	}
}
