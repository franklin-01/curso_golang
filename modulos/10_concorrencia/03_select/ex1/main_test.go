package main

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestComPrazo(t *testing.T) {
	antes := runtime.NumGoroutine()
	inicio := time.Now()
	for range 5 {
		r, err := comPrazo(func() string { time.Sleep(300 * time.Millisecond); return "x" }, 10*time.Millisecond)
		if r != "" || !errors.Is(err, ErrPrazo) {
			t.Fatalf("comPrazo devolveu %q e %v; o certo e \"\" e ErrPrazo", r, err)
		}
	}
	if d := time.Since(inicio); d > 250*time.Millisecond {
		t.Errorf("comPrazo esperou a funcao terminar (%v)", d)
	}
	time.Sleep(600 * time.Millisecond)
	if n := runtime.NumGoroutine(); n > antes {
		t.Errorf("%d goroutine(s) ficaram presas depois do prazo", n-antes)
	}
}
