package main

import (
	"fmt"
	"math/rand"
)

func main() {
	const maximo = 100
	const limite = 7
	partidas, vitorias := 0, 0

	for {
		// preparar a partida
		var secreto int
		fmt.Print("Numero secreto (0 para sortear): ")
		fmt.Scan(&secreto)
		if secreto == 0 {
			secreto = rand.Intn(maximo) + 1
		}

		// palpites
		acertou := false
		tentativas := 0
		for tentativas < limite && !acertou {
			var palpite int
			fmt.Print("Palpite: ")
			fmt.Scan(&palpite)
			if palpite < 1 || palpite > maximo {
				fmt.Println("Palpite invalido")
				continue
			}
			tentativas++
			switch {
			case palpite == secreto:
				acertou = true
			case palpite < secreto:
				fmt.Println("O numero e maior")
			default:
				fmt.Println("O numero e menor")
			}
		}

		// resultado
		partidas++
		if acertou {
			vitorias++
			fmt.Printf("Acertou em %d tentativas\n", tentativas)
		} else {
			fmt.Printf("Voce perdeu! Era %d\n", secreto)
		}

		var resposta string
		fmt.Print("Jogar de novo (s/n): ")
		fmt.Scan(&resposta)
		if resposta != "s" {
			break
		}
	}

	fmt.Println("Partidas:", partidas)
	fmt.Println("Vitorias:", vitorias)
}
