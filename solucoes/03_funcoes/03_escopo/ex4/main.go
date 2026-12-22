package main

import "fmt"

func pontuar(pontos, recorde, ganhos int) (int, int) {
	pontos += ganhos
	if pontos > recorde {
		recorde = pontos
	}
	return pontos, recorde
}

func main() {
	pontos, recorde := 0, 0

jogo:
	for {
		var opcao int
		fmt.Print("Opcao: ")
		fmt.Scan(&opcao)
		switch opcao {
		case 0:
			break jogo
		case 1:
			var ganhos int
			fmt.Print("Ganhos: ")
			fmt.Scan(&ganhos)
			pontos, recorde = pontuar(pontos, recorde, ganhos)
		case 2:
			pontos = 0
		}
		fmt.Println("Pontos:", pontos, "Recorde:", recorde)
	}
}
