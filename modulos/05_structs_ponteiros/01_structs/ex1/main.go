package main

import "fmt"

type Pet struct {
	Nome string
	// Acrescente os outros campos.
}

func main() {
	p := Pet{Nome: "Rex"}
	// Mude a idade e mostre os outros campos.
	fmt.Println("Nome:", p.Nome)
}
