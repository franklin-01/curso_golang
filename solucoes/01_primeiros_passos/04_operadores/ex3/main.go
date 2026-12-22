package main

import "fmt"

func main() {
	const minima = 7
	nota1 := 7
	nota2 := 8

	media := float64(nota1+nota2) / 2
	aprovado := media >= minima

	fmt.Println("Media:", media)
	fmt.Println("Aprovado:", aprovado)
	fmt.Println("Media sem casas decimais:", int(media))
}
