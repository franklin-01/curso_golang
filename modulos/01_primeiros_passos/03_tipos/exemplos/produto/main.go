package main

import "fmt"

func main() {
	nome := "Caderno"
	quantidade := 3
	preco := 12.75
	disponivel := true

	fmt.Println("Nome:", nome)
	fmt.Println("Quantidade:", quantidade)
	fmt.Println("Preco:", preco)
	fmt.Println("Disponivel:", disponivel)

	// %T mostra o tipo.
	fmt.Printf("%T\n", nome)
	fmt.Printf("%T\n", preco)

	// Textos.
	completo := nome + " azul"
	fmt.Println(completo, "tem", len(completo), "letras e espacos")

	// Conversoes.
	fmt.Println("Preco sem centavos:", int(preco))
	fmt.Println("Soma:", preco+float64(quantidade))
}
