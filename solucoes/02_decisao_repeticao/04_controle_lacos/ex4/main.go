package main

import "fmt"

func main() {
	saldo := 0.0

menu:
	for {
		var opcao int
		fmt.Println("1 depositar  2 sacar  3 saldo  0 sair")
		fmt.Print("Opcao: ")
		fmt.Scan(&opcao)

		switch opcao {
		case 0:
			break menu
		case 1, 2:
			var valor float64
			fmt.Print("Valor: ")
			fmt.Scan(&valor)
			if valor <= 0 {
				fmt.Println("Valor invalido")
			} else if opcao == 1 {
				saldo += valor
				fmt.Println("Deposito feito")
			} else if valor > saldo {
				fmt.Println("Saldo insuficiente")
			} else {
				saldo -= valor
				fmt.Println("Saque feito")
			}
		case 3:
			fmt.Printf("Saldo: R$ %.2f\n", saldo)
		default:
			fmt.Println("Opcao invalida")
		}
	}
	fmt.Println("Ate logo")
}
