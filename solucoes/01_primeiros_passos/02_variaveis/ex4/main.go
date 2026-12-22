package main

import "fmt"

func main() {
	const diasAbertos = 6
	loja := "Papelaria Go"
	clientes := 10

	fmt.Print("Loja:\t")
	fmt.Println(loja)
	fmt.Println("Dias abertos:", diasAbertos)
	fmt.Println("Clientes:", clientes)

	clientes = 15
	fmt.Println("Clientes:", clientes)
}
