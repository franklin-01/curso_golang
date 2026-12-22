package main

import "testing"

func TestNovaFila(t *testing.T) {
	x, y := novaFila("X"), novaFila("Y")
	x()
	x()
	if r := x(); r != "X003" {
		t.Errorf("a terceira senha de X foi %q; o certo e \"X003\"", r)
	}
	if r := y(); r != "Y001" {
		t.Errorf("a primeira senha de Y foi %q; o certo e \"Y001\"", r)
	}
}
