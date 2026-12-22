package main

import "fmt"

type Endereco struct {
	Cidade string
	Estado string
}

type Pessoa struct {
	Nome     string
	Endereco Endereco
}

func main() {
	p := Pessoa{Nome: "Ana", Endereco: Endereco{Cidade: "Natal", Estado: "RN"}}
	fmt.Printf("%s mora em %s - %s\n", p.Nome, p.Endereco.Cidade, p.Endereco.Estado)
}
