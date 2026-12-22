package main

import "fmt"

type Produto struct {
	Nome       string
	Preco      float64
	Quantidade int
}

func NovoProduto(nome string, preco float64, quantidade int) (Produto, bool) {
	if nome == "" || preco < 0 || quantidade < 0 {
		return Produto{}, false
	}
	return Produto{Nome: nome, Preco: preco, Quantidade: quantidade}, true
}

func valorTotal(p Produto) float64 {
	return p.Preco * float64(p.Quantidade)
}

func main() {
	if p, ok := NovoProduto("caderno", 12.5, 3); ok {
		fmt.Printf("%s: R$ %.2f\n", p.Nome, valorTotal(p))
	}
	if _, ok := NovoProduto("caderno", -1, 3); !ok {
		fmt.Println("Produto invalido")
	}
}
