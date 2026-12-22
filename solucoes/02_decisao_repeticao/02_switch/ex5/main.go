package main

import "fmt"

func main() {
	var nome1, nome2, jogada1, jogada2 string
	fmt.Print("Jogador 1: ")
	fmt.Scan(&nome1)
	fmt.Print("Jogada: ")
	fmt.Scan(&jogada1)
	fmt.Print("Jogador 2: ")
	fmt.Scan(&nome2)
	fmt.Print("Jogada: ")
	fmt.Scan(&jogada2)

	valida1 := jogada1 == "pedra" || jogada1 == "papel" || jogada1 == "tesoura"
	valida2 := jogada2 == "pedra" || jogada2 == "papel" || jogada2 == "tesoura"

	if !valida1 || !valida2 {
		fmt.Println("Jogada invalida")
	} else if jogada1 == jogada2 {
		fmt.Println("Empate")
	} else {
		vencedor := nome1
		switch jogada1 + "-" + jogada2 {
		case "tesoura-pedra", "papel-tesoura", "pedra-papel":
			vencedor = nome2
		}

		switch jogada1 + "-" + jogada2 {
		case "pedra-tesoura", "tesoura-pedra":
			fmt.Println("pedra quebra tesoura")
		case "tesoura-papel", "papel-tesoura":
			fmt.Println("tesoura corta papel")
		default:
			fmt.Println("papel embrulha pedra")
		}
		fmt.Println("Vencedor:", vencedor)
	}
}
