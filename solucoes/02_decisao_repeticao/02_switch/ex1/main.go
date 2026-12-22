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
	case 3:
		fmt.Println("Terca")
	case 4:
		fmt.Println("Quarta")
	case 5:
		fmt.Println("Quinta")
	case 6:
		fmt.Println("Sexta")
	case 7:
		fmt.Println("Sabado")
	default:
		fmt.Println("Dia invalido")
	}
}
