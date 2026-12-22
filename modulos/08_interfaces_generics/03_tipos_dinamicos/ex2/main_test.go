package main

import (
	"fmt"
	"testing"
)

func TestSomar(t *testing.T) {
	soma, resto := somar([]any{1, "x", 0.5, "-2", []int{9}, int8(3)})
	if soma != -0.5 || fmt.Sprint(resto) != "[x [9] 3]" {
		t.Errorf("somar devolveu %v e %v; o certo e -0.5 e [x [9] 3]", soma, resto)
	}
}
