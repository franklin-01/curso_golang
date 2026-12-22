package main

import "fmt"

// Este programa tem um erro de logica. Voce consegue achar?
func main() {
	soma := 0
	quantidade := 0
	for nota := 6; nota <= 7; nota++ {
		soma += nota
		quantidade++
		fmt.Println("DEBUG nota:", nota, "soma:", soma)
	}
	media := soma / quantidade
	fmt.Println("Media:", media)
}
