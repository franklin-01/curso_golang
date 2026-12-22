package main

import "fmt"

func main() {
	var nome string
	var faltas int
	var media float64
	fmt.Scan(&nome, &faltas, &media)

	fmt.Printf("Aluno: %d\n", nome)
	fmt.Printf("Faltas: %s\n", faltas)
	fmt.Printf("Media: %.1f\n")
	fmt.Printf("Presenca: %d%%\n", float64(100-5*faltas))
}
