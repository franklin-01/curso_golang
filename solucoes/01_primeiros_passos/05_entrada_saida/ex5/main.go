package main

import "fmt"

func main() {
	// 1. entrada
	var nome string
	var saldo, saque int
	fmt.Print("Nome: ")
	fmt.Scan(&nome)
	fmt.Print("Saldo: ")
	fmt.Scan(&saldo)
	fmt.Print("Saque: ")
	fmt.Scan(&saque)

	// 2. separar as notas, da maior para a menor
	resto := saque
	notas100 := resto / 100
	resto %= 100
	notas50 := resto / 50
	resto %= 50
	notas20 := resto / 20
	resto %= 20
	notas10 := resto / 10
	resto %= 10

	total := notas100 + notas50 + notas20 + notas10

	// 3. o que nao foi entregue continua no saldo
	saldo = saldo - saque + resto

	// 4. saida
	fmt.Println("Cliente:", nome)
	fmt.Printf("%-15s%4d\n", "Notas de 100:", notas100)
	fmt.Printf("%-15s%4d\n", "Notas de 50:", notas50)
	fmt.Printf("%-15s%4d\n", "Notas de 20:", notas20)
	fmt.Printf("%-15s%4d\n", "Notas de 10:", notas10)
	fmt.Println("Total de notas:", total)
	fmt.Println("Nao entregue:", resto)
	fmt.Println("Saldo final:", saldo)
	fmt.Println("Saldo abaixo de 100:", saldo < 100)
}
