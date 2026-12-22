package loja_test

import (
	"testing"
	"time"

	"loja"
)

type relogioFixo struct {
	hora time.Time
}

func (r relogioFixo) Agora() time.Time { return r.hora }

func TestAberta(t *testing.T) {
	casos := []struct {
		hora     string
		esperado bool
	}{
		{"2026-03-09 10:00", true},
		{"2026-03-09 08:59", false},
		{"2026-03-09 09:00", true},
		{"2026-03-06 17:59", true},
		{"2026-03-06 18:00", false},
		{"2026-03-07 09:00", true},
		{"2026-03-07 12:59", true},
		{"2026-03-07 13:00", false},
		{"2026-03-08 10:00", false},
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
