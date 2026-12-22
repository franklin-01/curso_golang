package main

import "testing"

func TestDobro(t *testing.T) {
	if n := dobro(4); n != 8 {
		t.Errorf("dobro(4) = %d; esperado 8", n)
	}
}
