package inverso

import "testing"

func TestInverter(t *testing.T) {
	if r := Inverter("bom"); r != "mob" {
		t.Errorf("Inverter(bom) = %q; esperado \"mob\"", r)
	}
}

func TestPalindromo(t *testing.T) {
	if !Palindromo("A base do teto desaba") {
		t.Error("a frase deveria ser um palindromo")
	}
	if Palindromo("gopher") {
		t.Error("gopher nao e um palindromo")
	}
}
