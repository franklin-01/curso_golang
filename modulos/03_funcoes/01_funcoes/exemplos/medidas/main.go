package main

import "fmt"

func area(largura, altura float64) float64 {
	return largura * altura
}

func classificar(metros float64) string {
	if metros < 10 {
		return "pequeno"
	}
	if metros < 25 {
		return "medio"
	}
	return "grande"
}

func mostrar(nome string, metros float64) {
	fmt.Printf("%-10s%7.1f m2  %s\n", nome, metros, classificar(metros))
}

func main() {
	mostrar("Banheiro", area(1.5, 2.5))
	mostrar("Quarto", area(3, 4))
	mostrar("Sala", area(5, 6.2))
}
