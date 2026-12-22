package main

import "testing"

func TestPet(t *testing.T) {
	p := Pet{Nome: "Mia", Idade: 2, Peso: 3.5}
	if p.Idade*2 != 4 || p.Peso*2 != 7 {
		t.Errorf("os campos de Pet nao guardaram os valores: %+v", p)
	}
}
