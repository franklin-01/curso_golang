package main

import "fmt"

type Endereco struct {
	Cidade string
	Estado string
}

type Pessoa struct {
	Nome string
	// Acrescente o campo Endereco.
}

func main() {
	p := Pessoa{Nome: "Ana"}
	fmt.Println(p.Nome, "mora em")
}
