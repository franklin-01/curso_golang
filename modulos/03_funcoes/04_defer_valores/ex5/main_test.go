package main

import "testing"

func TestRegras(t *testing.T) {
	if r := desconto(10)(200); r != 180 {
		t.Errorf("desconto(10)(200) devolveu %v; o certo e 180", r)
	}
	if r := taxa(15)(200); r != 215 {
		t.Errorf("taxa(15)(200) devolveu %v; o certo e 215", r)
	}
	if r := combinar(taxa(100), desconto(50))(100); r != 100 {
		t.Errorf("taxa de 100 e depois 50%% de desconto sobre 100: %v; o certo e 100", r)
	}
	if r := combinar(desconto(50), taxa(100))(100); r != 150 {
		t.Errorf("50%% de desconto e depois taxa de 100 sobre 100: %v; o certo e 150", r)
	}
}
