package main

import "fmt"

func media(notas []float64) float64 {
	if len(notas) == 0 {
		return 0
	}
	soma := 0.0
	for _, n := range notas {
		soma += n
	}
	return soma / float64(len(notas))
}

func main() {
	notas := []float64{7.5, 4, 9}
	notas = append(notas, 6.5)

	for i, n := range notas {
		fmt.Printf("Aluno %d: %.1f\n", i+1, n)
	}
	fmt.Println("Quantidade:", len(notas))
	fmt.Printf("Media: %.2f\n", media(notas))

	// Um ponto extra para todos.
	for i := range notas {
		notas[i]++
	}
	fmt.Println("Com o ponto extra:", notas)
}
