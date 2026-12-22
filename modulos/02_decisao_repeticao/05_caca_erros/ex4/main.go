package main

import "fmt"

func main() {
	var valor, amigos int
	fmt.Print("Valor e amigos: ")
	fmt.Scan(&valor, &amigos)

	cada := valor / amigos
	resto := valor % amigos

	moedas := 0
	for falta := resto; falta != 0; falta-- {
		moedas++
	}

	fmt.Println("Cada um paga:", cada)
	fmt.Println("Falta dividir:", resto)
	fmt.Println("Moedas de 1:", moedas)
}
