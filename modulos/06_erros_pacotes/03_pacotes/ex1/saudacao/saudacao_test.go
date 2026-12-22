package saudacao

import "testing"

func TestPara(t *testing.T) {
	if r := Para("Rui"); r != "Bom dia, Rui!" {
		t.Errorf("Para(\"Rui\") devolveu %q; o certo e \"Bom dia, Rui!\"", r)
	}
}
