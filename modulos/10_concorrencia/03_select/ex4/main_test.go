package main

import (
	"runtime"
	"testing"
	"time"
)

func TestJuntar(t *testing.T) {
	a, b := make(chan int), make(chan int)
	s := Juntar(a, b, nil)
	go func() {
		a <- 1
		close(a)
		time.Sleep(20 * time.Millisecond)
		b <- 2
		b <- 0
		close(b)
	}()
	n, soma := 0, 0
	for v := range s {
		n++
		soma += v
	}
	if n != 3 || soma != 3 {
		t.Errorf("chegaram %d valores, com soma %d; o certo e 3 e 3 (um canal fechado nao manda zeros)", n, soma)
	}
}

func TestParar(t *testing.T) {
	antes := runtime.NumGoroutine()
	for _, mandar := range []bool{false, true} {
		a := make(chan int, 1)
		parar := make(chan struct{})
		if mandar {
			a <- 1 // ninguem recebe da saida
		}
		s := Juntar(a, make(chan int), parar)
		time.Sleep(20 * time.Millisecond)
		close(parar)
		time.Sleep(50 * time.Millisecond)
		if n := runtime.NumGoroutine(); n > antes {
			t.Fatalf("depois de fechar parar, a goroutine continua presa (com um valor a entregar: %v)", mandar)
		}
		if _, ok := <-s; ok {
			t.Errorf("a saida deveria estar fechada")
		}
	}
}
