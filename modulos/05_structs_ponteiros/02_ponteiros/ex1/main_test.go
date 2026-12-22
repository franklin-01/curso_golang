package main

import "testing"

func TestDobrar(t *testing.T) {
	x := 4
	dobrar(&x)
	if x != 8 {
		t.Errorf("depois de dobrar(&x), com x = 4, x vale %d; o certo e 8", x)
	}
}
