package main

import "fmt"

func main() {
	var nome string
	var faltas int
	var media float64
	fmt.Scan(&nome, &faltas, &media)

	fmt.Printf("Aluno: %s\n", nome)
	fmt.Printf("Faltas: %d\n", faltas)
	fmt.Printf("Media: %.1f\n", media)
	fmt.Printf("Presenca: %d%%\n", 100-5*faltas)
}
