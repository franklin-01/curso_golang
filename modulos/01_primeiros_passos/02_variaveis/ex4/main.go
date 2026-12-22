package main

import "fmt"

func main() {
	const diasAbertos = 5
	loja := "Papelaria Go"
	telefone := "5555-0101"
	clientes := 10

	diasAbertos = 6

	fmt.Println("Loja: ", loja)
	fmt.Println("Dias abertos:", diasAbertos)
	fmt.Println("Clientes:", clientes)

	clientes := 15
	fmt.Println("Clientes:", clientes)
}
