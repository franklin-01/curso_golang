package main

import "testing"

func montar(cargas ...string) *Vagao {
	var trem *Vagao
	for i, c := range cargas {
		trem = engatar(trem, c, i+1)
	}
	return trem
}

func texto(trem *Vagao) string {
	s := ""
	for v, n := trem, 0; v != nil && n < 100; v, n = v.Proximo, n+1 {
		s += v.Carga
	}
	return s
}

func TestTrem(t *testing.T) {
	trem := montar("a", "b", "c")
	if r := texto(trem); r != "abc" {
		t.Fatalf("depois de engatar a, b e c, o trem ficou %q", r)
	}
	if contar(trem) != 3 || pesoTotal(trem) != 6 {
		t.Errorf("contar = %d e pesoTotal = %d; o certo e 3 e 6", contar(trem), pesoTotal(trem))
	}
	if contar(nil) != 0 || pesoTotal(nil) != 0 {
		t.Errorf("um trem vazio deve ter 0 vagoes e peso 0")
	}
	for carga, certo := range map[string]string{"a": "bca", "b": "aca", "c": "aba"} {
		novo, ok := soltar(montar("a", "b", "c", "a"), carga)
		if r := texto(novo); !ok || r != certo {
			t.Errorf("soltar(%q) do trem abca deixou %q; o certo e %q", carga, r, certo)
		}
	}
	if novo, ok := soltar(montar("a"), "a"); novo != nil || !ok {
		t.Errorf("soltar o unico vagao deve deixar o trem vazio (nil)")
	}
	if novo, ok := soltar(trem, "z"); ok || texto(novo) != "abc" {
		t.Errorf("soltar uma carga que nao existe nao deve mudar o trem")
	}
}
