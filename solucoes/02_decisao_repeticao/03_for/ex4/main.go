package main

import "fmt"

func main() {
	const rendimento = 0.01
	var deposito, meta float64
	fmt.Print("Deposito: ")
	fmt.Scan(&deposito)
	fmt.Print("Meta: ")
	fmt.Scan(&meta)

	if deposito <= 0 {
		fmt.Println("Deposito invalido")
	} else {
		saldo := 0.0
		meses := 0
		for saldo < meta {
			saldo += saldo * rendimento
			saldo += deposito
			meses++
		}
		fmt.Println("Meses:", meses)
		fmt.Printf("Saldo: R$ %.2f\n", saldo)
	}
}
