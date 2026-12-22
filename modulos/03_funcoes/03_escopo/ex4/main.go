package main

import "fmt"

var pontos int
var recorde int

func pontuar(ganhos int) {
	pontos += ganhos
	if pontos > recorde {
		recorde = pontos
	}
}

func reiniciar() {
	pontos = 0
	recorde = 0
}

func main() {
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
			pontuar(ganhos)
		case 2:
			reiniciar()
		}
		fmt.Println("Pontos:", pontos, "Recorde:", recorde)
	}
}
