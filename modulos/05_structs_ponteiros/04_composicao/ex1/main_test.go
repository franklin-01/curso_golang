package main

import "testing"

func TestPessoa(t *testing.T) {
	p := Pessoa{Nome: "Rui", Endereco: Endereco{Cidade: "Recife", Estado: "PE"}}
	if p.Endereco.Estado != "PE" {
		t.Errorf("p.Endereco.Estado = %q", p.Endereco.Estado)
	}
}
