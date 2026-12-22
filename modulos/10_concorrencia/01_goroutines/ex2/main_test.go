package main

import (
	"fmt"
	"testing"
	"time"
)

func TestMapear(t *testing.T) {
	inicio := time.Now()
	r := Mapear([]string{"a", "bb", "", "dddd"}, func(s string) int {
		time.Sleep(time.Duration(5-len(s)) * 40 * time.Millisecond)
		return len(s)
	})
	if fmt.Sprint(r) != "[1 2 0 4]" {
		t.Errorf("Mapear devolveu %v; o certo e [1 2 0 4]", r)
	}
	if d := time.Since(inicio); d > 400*time.Millisecond {
		t.Errorf("Mapear levou %v: as chamadas foram feitas em fila", d)
	}
	if r := Mapear([]int{}, func(int) int { return 1 }); len(r) != 0 {
		t.Errorf("Mapear de uma lista vazia devolveu %v", r)
	}
}
