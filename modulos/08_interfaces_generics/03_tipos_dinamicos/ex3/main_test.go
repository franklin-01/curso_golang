package main

import "testing"

type robo struct{ nivel int }

func (robo) Nome() string      { return "robo" }
func (robo) Regular(int) error { return nil }
func (r robo) Bateria() int    { return r.nivel }

func TestResumo(t *testing.T) {
	for _, c := range []struct {
		a     Aparelho
		certo string
	}{{NovaLampada("l"), "l"}, {NovoVentilador("v"), "v (regulavel)"}, {NovoCelular("c", 20), "c (bateria: 20%)"},
		{robo{80}, "robo (regulavel; bateria: 80%)"}, {robo{19}, "robo (regulavel; bateria: 19%, carregue!)"}} {
		if r := resumo(c.a); r != c.certo {
			t.Errorf("resumo devolveu %q; o certo e %q", r, c.certo)
		}
	}
	v := NovoVentilador("v")
	if v.Regular(1) != nil || v.Regular(3) != nil || v.Regular(0) == nil || v.Regular(4) == nil {
		t.Errorf("o ventilador aceita os niveis de 1 a 3")
	}
}
