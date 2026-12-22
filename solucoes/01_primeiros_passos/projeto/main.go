package main

import "fmt"

func main() {
	const milhasPorKm = 0.621371
	const librasPorQuilo = 2.20462

	// entrada
	var km, celsius, quilos float64
	fmt.Print("Distancia (km): ")
	fmt.Scan(&km)
	fmt.Print("Temperatura (C): ")
	fmt.Scan(&celsius)
	fmt.Print("Peso (kg): ")
	fmt.Scan(&quilos)

	// processamento
	milhas := km * milhasPorKm
	fahrenheit := celsius*9/5 + 32
	libras := quilos * librasPorQuilo
	viagemLonga := km > 300
	agradavel := celsius >= 18 && celsius <= 28

	// saida
	fmt.Println()
	fmt.Println("CONVERSOR DE MEDIDAS")
	fmt.Printf("Distancia: %.2f km = %.2f mi\n", km, milhas)
	fmt.Printf("Temperatura: %.1f C = %.1f F\n", celsius, fahrenheit)
	fmt.Printf("Peso: %.2f kg = %.2f lb\n", quilos, libras)
	fmt.Printf("Viagem longa: %t\n", viagemLonga)
	fmt.Printf("Clima agradavel: %t\n", agradavel)
}
