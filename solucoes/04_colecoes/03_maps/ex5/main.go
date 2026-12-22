package main

import (
	"fmt"
	"slices"
)

func passar(precos map[string]float64, carrinho map[string]int, produto string, quantidade int) {
	if _, ok := precos[produto]; !ok {
		fmt.Println("Produto desconhecido")
		return
	}
	if quantidade < 1 {
		fmt.Println("Quantidade invalida")
		return
	}
	carrinho[produto] += quantidade
}

func tirar(carrinho map[string]int, produto string) {
	if _, ok := carrinho[produto]; !ok {
		fmt.Println("Nao esta no carrinho")
		return
	}
	delete(carrinho, produto)
}

func ordenados(carrinho map[string]int) []string {
	var nomes []string
	for nome := range carrinho {
		nomes = append(nomes, nome)
	}
	slices.Sort(nomes)
	return nomes
}

func recibo(precos map[string]float64, carrinho map[string]int) {
	if len(carrinho) == 0 {
		fmt.Println("Carrinho vazio")
		return
	}
	total := 0.0
	for _, nome := range ordenados(carrinho) {
		quantidade := carrinho[nome]
		valor := precos[nome] * float64(quantidade)
		fmt.Printf("%-10s%3d%8.2f\n", nome, quantidade, valor)
		total += valor
	}
	fmt.Printf("Total: R$ %.2f\n", total)
}

func main() {
	precos := map[string]float64{"arroz": 25, "feijao": 9.5, "cafe": 15, "leite": 6}
	carrinho := make(map[string]int)

	for {
		var comando, produto string
		var quantidade int
		fmt.Print("Comando: ")
		fmt.Scan(&comando)

		switch comando {
		case "passar":
			fmt.Scan(&produto, &quantidade)
			passar(precos, carrinho, produto, quantidade)
		case "tirar":
			fmt.Scan(&produto)
			tirar(carrinho, produto)
		case "fechar":
			recibo(precos, carrinho)
			return
		default:
			fmt.Println("Comando invalido")
		}
	}
}
