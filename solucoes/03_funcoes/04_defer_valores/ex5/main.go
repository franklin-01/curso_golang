package main

import "fmt"

func desconto(percentual float64) func(float64) float64 {
	return func(preco float64) float64 {
		return preco - preco*percentual/100
	}
}

func taxa(valor float64) func(float64) float64 {
	return func(preco float64) float64 {
		return preco + valor
	}
}

func combinar(f, g func(float64) float64) func(float64) float64 {
	return func(preco float64) float64 {
		return g(f(preco))
	}
}

func main() {
	defer fmt.Println("Obrigado!")

	var preco float64
	fmt.Print("Preco: ")
	fmt.Scan(&preco)
	if preco <= 0 {
		fmt.Println("Preco invalido")
		return
	}

	regra := func(p float64) float64 { return p }
	for {
		var nome string
		fmt.Print("Regra: ")
		fmt.Scan(&nome)
		if nome == "fim" {
			break
		}
		var numero float64
		fmt.Scan(&numero)

		switch nome {
		case "desconto":
			regra = combinar(regra, desconto(numero))
		case "taxa":
			regra = combinar(regra, taxa(numero))
		default:
			fmt.Println("Regra ignorada")
		}
	}
	fmt.Printf("Preco final: %.2f\n", regra(preco))
}
