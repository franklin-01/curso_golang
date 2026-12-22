package main

import (
	"fmt"
	"testing"
	"time"
)

func TestEtapas(t *testing.T) {
	var r []int
	for n := range filtrar(contar(-1, 4), func(n int) bool { return n != 2 }) {
		r = append(r, n)
	}
	if fmt.Sprint(r) != "[-1 0 1 3 4]" {
		t.Errorf("sairam %v; o certo e [-1 0 1 3 4]", r)
	}
	if s := somar(contar(5, 4)); s != 0 {
		t.Errorf("a soma de nada deu %d", s)
	}
}

func TestUmDeCadaVez(t *testing.T) {
	entrada := make(chan int)
	saida := filtrar(entrada, func(int) bool { return true })
	go func() { entrada <- 7 }()
	select {
	case n := <-saida:
		if n != 7 {
			t.Errorf("saiu %d; o certo e 7", n)
		}
	case <-time.After(time.Second):
		t.Errorf("filtrar deve entregar cada numero assim que ele chega, sem esperar o fim da entrada")
	}
	close(entrada)
}
