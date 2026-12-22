package main

import "fmt"

func areaRetangulo(largura, altura float64) float64 {
	return largura * altura
}

func saudacao(nome string) string {
	return "Ola, " + nome + "!"
}

func linha() {
	fmt.Println("----------")
}

func main() {
	linha()
	fmt.Println(saudacao("Ana"))
	fmt.Println("Area:", areaRetangulo(2.5, 3))
	linha()
}
