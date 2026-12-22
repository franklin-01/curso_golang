package main

import "fmt"

func main() {
	var consumo int
	var tipo string
	fmt.Print("Consumo: ")
	fmt.Scan(&consumo)
	fmt.Print("Tipo: ")
	fmt.Scan(&tipo)

	if tipo != "r" && tipo != "c" {
		fmt.Println("Tipo invalido")
	} else {
		preco := 0.90
		switch {
		case consumo <= 100:
			preco = 0.50
		case consumo <= 200:
			preco = 0.70
		}

		energia := float64(consumo) * preco
		taxa := 0.0
		if tipo == "c" {
			taxa = energia * 0.10
		}

		fmt.Printf("%-10s%8.2f\n", "Energia", energia)
		fmt.Printf("%-10s%8.2f\n", "Taxa", taxa)
		fmt.Printf("%-10s%8.2f\n", "Total", energia+taxa)
	}
}
