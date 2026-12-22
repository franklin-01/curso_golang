package main

import "fmt"

func main() {
	produto := "livro"
	assunto := "Go"
	pesoCaixa := 2
	pesoProduto := 3.5
	var fragil bool = false

	pesoTotal := float64(pesoCaixa) + pesoProduto
	var pesoInteiro int = int(pesoTotal)

	fmt.Println("Encomenda:", produto+" de "+assunto)
	fmt.Println("Peso total:", pesoTotal)
	fmt.Println("Peso sem casas decimais:", pesoInteiro)
	fmt.Println("Fragil:", fragil)
}
