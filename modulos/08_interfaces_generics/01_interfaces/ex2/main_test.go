package main

import (
	"fmt"
	"testing"
)

type eco struct{}

func (eco) Avisar(m string) string { return "eco " + m }

func TestAvisar(t *testing.T) {
	r := avisarTodos([]Avisador{SMS{Numero: "1"}, eco{}, Email{Endereco: "e"}}, "Não é não, José")
	certo := "[SMS para 1: Não é não, eco Não é não, José Email para e: Não é não, José]"
	if fmt.Sprint(r) != certo {
		t.Errorf("avisarTodos devolveu:\n%v\no certo e:\n%s", r, certo)
	}
	if r := (SMS{Numero: "2"}).Avisar("oi"); r != "SMS para 2: oi" {
		t.Errorf("um SMS curto virou %q", r)
	}
}
