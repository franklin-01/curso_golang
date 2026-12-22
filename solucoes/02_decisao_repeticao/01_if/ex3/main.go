package main

import "fmt"

func main() {
	var nota float64
	fmt.Print("Nota: ")
	fmt.Scan(&nota)

	if nota < 0 || nota > 10 {
		fmt.Println("Nota invalida")
	} else if nota >= 7 {
		fmt.Println("Aprovado")
	} else if nota >= 5 {
		fmt.Println("Recuperacao")
	} else {
		fmt.Println("Reprovado")
	}
}
