package main

import "fmt"

func main() {
	// 1. entrada
	var destino string
	var distancia, consumo, preco float64

	fmt.Print("Destino: ")
	fmt.Scan(&destino)
	fmt.Print("Distancia em km: ")
	fmt.Scan(&distancia)
	fmt.Print("Km por litro do carro: ")
	fmt.Scan(&consumo)
	fmt.Print("Preco do litro: ")
	fmt.Scan(&preco)

	// 2. processamento
	litros := distancia / consumo
	custo := litros * preco

	// 3. saida
	fmt.Println()
	fmt.Printf("Viagem para %s\n", destino)
	fmt.Printf("%-10s %8.2f\n", "Litros", litros)
	fmt.Printf("%-10s %8.2f\n", "Custo R$", custo)
	fmt.Printf("Viagem longa: %t\n", distancia > 300)
}
