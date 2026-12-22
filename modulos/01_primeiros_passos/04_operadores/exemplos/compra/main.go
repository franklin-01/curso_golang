package main

import "fmt"

func main() {
	preco := 12.5
	quantidade := 3

	total := preco * float64(quantidade)
	fmt.Println("Total:", total)

	// Divisao inteira e resto.
	minutos := 130
	fmt.Println("Horas:", minutos/60, "Minutos:", minutos%60)

	// Mudando uma variavel.
	pontos := 10
	pontos += 5
	pontos++
	fmt.Println("Pontos:", pontos)

	// Comparacoes.
	temCupom := false
	compraGrande := total > 30
	fmt.Println("Compra grande:", compraGrande)
	fmt.Println("Ganha desconto:", compraGrande || temCupom)
	fmt.Println("Sem cupom:", !temCupom)
}
