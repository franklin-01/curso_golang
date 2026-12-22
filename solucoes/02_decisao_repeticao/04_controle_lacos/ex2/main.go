package main

import "fmt"

func main() {
	var altura, largura int
	fmt.Print("Altura: ")
	fmt.Scan(&altura)
	fmt.Print("Largura: ")
	fmt.Scan(&largura)

	fmt.Println("Desenho")
	for linha := 1; linha <= altura; linha++ {
		for coluna := 1; coluna <= largura; coluna++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}
