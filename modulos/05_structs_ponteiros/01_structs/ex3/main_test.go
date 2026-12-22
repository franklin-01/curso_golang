package main

import (
	"fmt"
	"testing"
)

func TestEquipe(t *testing.T) {
	l := []Pessoa{{"C", 40}, {"B", 10}, {"A", 40}}
	if r := fmt.Sprint(porIdade(l)); r != "[{B 10} {A 40} {C 40}]" {
		t.Errorf("porIdade devolveu %s; o certo e [{B 10} {A 40} {C 40}]", r)
	}
	if l[0].Nome != "C" {
		t.Errorf("porIdade mudou a lista original")
	}
	if r := adultos(l); len(r) != 2 {
		t.Errorf("adultos devolveu %v", r)
	}
	if !aniversario(l, "B") || l[1].Idade != 11 {
		t.Errorf("depois do aniversario, B deveria ter 11 anos: %v", l)
	}
	if aniversario(l, "Z") {
		t.Errorf("aniversario de quem nao existe devolveu true")
	}
}
