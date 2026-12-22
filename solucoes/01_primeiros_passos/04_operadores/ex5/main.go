package main

import "fmt"

func main() {
	const segundosPorMinuto = 60
	const segundosPorHora = 3600

	nome := "Ana"
	sobrenome := "Souza"
	distancia := 42
	total := 9384
	recorde := 7235

	// 1. separar o tempo em horas, minutos e segundos
	horas := total / segundosPorHora
	minutos := total % segundosPorHora / segundosPorMinuto
	segundos := total % segundosPorMinuto

	// 2. calcular o ritmo
	ritmo := float64(total) / segundosPorMinuto / float64(distancia)

	// 3. mostrar o resultado
	fmt.Println("=== MARATONA GO ===")
	fmt.Print("Corredor:\t")
	fmt.Println(nome + " " + sobrenome)
	fmt.Print("Tempo:\t")
	fmt.Println(horas, "h", minutos, "min", segundos, "s")
	fmt.Print("Minutos por km:\t")
	fmt.Println(ritmo)

	// 4. comparar
	fmt.Println("Quebrou o recorde:", total < recorde)
	fmt.Println("Terminou em menos de 3 horas:", total < 3*segundosPorHora)
}
