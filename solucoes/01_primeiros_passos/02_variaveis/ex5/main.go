package main

import "fmt"

func main() {
	const campeonato = "CAMPEONATO GO"
	timeA, timeB := "Gatos", "Cachorros"
	var golsA, golsB int

	// titulo
	fmt.Println("===", campeonato, "===")
	fmt.Println()

	// inicio do jogo
	fmt.Println("Inicio")
	fmt.Println(timeA, golsA, "x", golsB, timeB)
	fmt.Println()

	// primeiro tempo
	golsA = 1
	fmt.Println("Primeiro tempo")
	fmt.Println(timeA, golsA, "x", golsB, timeB)
	fmt.Println()

	// segundo tempo
	golsB = 2
	fmt.Println("Segundo tempo")
	fmt.Println(timeA, golsA, "x", golsB, timeB)
	fmt.Println()

	// troca de campo
	timeA, timeB = timeB, timeA
	golsA, golsB = golsB, golsA
	fmt.Println("Troca de campo!")
	fmt.Println(timeA, golsA, "x", golsB, timeB)
}
