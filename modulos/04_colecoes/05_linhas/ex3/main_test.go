package main

import (
	"fmt"
	"testing"
)

func TestSepararNumeros(t *testing.T) {
	n, i := separarNumeros("  3 x -8   1.5 ")
	if fmt.Sprint(n) != "[3 -8]" || fmt.Sprint(i) != "[x 1.5]" {
		t.Errorf("separarNumeros(\"  3 x -8   1.5 \") devolveu %v e %v; o certo e [3 -8] e [x 1.5]", n, i)
	}
	if n, i := separarNumeros(""); len(n)+len(i) != 0 {
		t.Errorf("uma linha vazia devolveu %v e %v", n, i)
	}
}
