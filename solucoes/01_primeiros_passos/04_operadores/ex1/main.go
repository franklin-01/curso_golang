package main

import "fmt"

func main() {
	largura := 5
	comprimento := 8

	area := largura * comprimento
	perimetro := 2 * (largura + comprimento)

	fmt.Println("Area:", area)
	fmt.Println("Perimetro:", perimetro)
}
