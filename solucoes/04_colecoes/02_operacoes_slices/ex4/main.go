package main

import (
	"fmt"
	"slices"
)

func mediana(valores []float64) (float64, bool) {
	if len(valores) == 0 {
		return 0, false
	}
	copia := slices.Clone(valores)
	slices.Sort(copia)
	meio := len(copia) / 2
	if len(copia)%2 == 1 {
		return copia[meio], true
	}
	return (copia[meio-1] + copia[meio]) / 2, true
}

func podio(valores []float64, n int) []float64 {
	copia := slices.Clone(valores)
	slices.Sort(copia)
	slices.Reverse(copia)
	if n > len(copia) {
		n = len(copia)
	}
	return copia[:n]
}

func main() {
	var quantidade int
	fmt.Print("Quantidade: ")
	fmt.Scan(&quantidade)

	var tempos []float64
	for range quantidade {
		var t float64
		fmt.Scan(&t)
		tempos = append(tempos, t)
	}

	m, ok := mediana(tempos)
	if !ok {
		fmt.Println("Sem dados")
		return
	}
	fmt.Printf("Mediana: %.2f\n", m)
	fmt.Println("Podio:", podio(tempos, 3))
	fmt.Println("Na ordem lida:", tempos)
}
