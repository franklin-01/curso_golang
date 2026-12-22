package main

import (
	"errors"
	"testing"
)

func TestValidar(t *testing.T) {
	if err := (Cadastro{Nome: "A", Email: "a@b", Idade: 18}).Validar(); err != nil {
		t.Errorf("um cadastro valido devolveu %v", err)
	}
	err := Cadastro{Nome: "A", Email: "ab", Idade: 17}.Validar()
	if err == nil || err.Error() != "email: invalido\nidade: menor de 18" {
		t.Fatalf("o erro foi %q", err)
	}
	var ec *ErroCampo
	if !errors.As(err, &ec) || ec.Campo != "email" || ec.Motivo != "invalido" {
		t.Errorf("errors.As deveria achar o campo email; achou %+v", ec)
	}
}
