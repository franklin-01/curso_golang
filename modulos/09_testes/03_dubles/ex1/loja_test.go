package loja_test

import (
	"testing"
	"time"

	"loja"
)

type relogioFixo struct {
	hora time.Time
}

func TestAberta(t *testing.T) {
	casos := []struct {
		hora     string
		esperado bool
	}{
		{"2026-03-09 10:00", true},
	}
	for _, c := range casos {
		t.Run(c.hora, func(t *testing.T) {
			hora, err := time.Parse("2006-01-02 15:04", c.hora)
			if err != nil {
				t.Fatal(err)
			}
			if r := loja.Aberta(relogioFixo{hora}); r != c.esperado {
				t.Errorf("Aberta as %s = %v; esperado %v", c.hora, r, c.esperado)
			}
		})
	}
}
