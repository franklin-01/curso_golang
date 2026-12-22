package main

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

func fonte(texto string, err error, d time.Duration) func() (string, error) {
	return func() (string, error) { time.Sleep(d); return texto, err }
}

func TestMaisRapido(t *testing.T) {
	a, b := errors.New("a"), errors.New("b")
	ms := time.Millisecond
	antes := runtime.NumGoroutine()

	r, err := maisRapido([]func() (string, error){fonte("", a, 0), fonte("lenta", nil, 300*ms), fonte("ok", nil, 50*ms)}, time.Second)
	if r != "ok" || err != nil {
		t.Errorf("maisRapido devolveu %q e %v; o certo e \"ok\" e nil", r, err)
	}
	inicio := time.Now()
	r, err = maisRapido([]func() (string, error){fonte("x", a, 0), fonte("", b, 20*ms)}, 5*time.Second)
	if r != "" || !errors.Is(err, ErrTodas) || !errors.Is(err, a) || !errors.Is(err, b) {
		t.Errorf("com todas falhando, veio %q e %v", r, err)
	}
	if time.Since(inicio) > 2*time.Second {
		t.Errorf("com todas falhando, nao e preciso esperar o prazo")
	}
	inicio = time.Now()
	_, err = maisRapido([]func() (string, error){fonte("", a, 60*ms), fonte("", a, 120*ms), fonte("x", nil, 600*ms)}, 150*ms)
	if !errors.Is(err, ErrPrazo) {
		t.Errorf("com o prazo vencido, o erro foi %v (o prazo e um so, para tudo)", err)
	}
	if d := time.Since(inicio); d > 500*ms {
		t.Errorf("o prazo de 150ms levou %v", d)
	}
	if _, err = maisRapido(nil, time.Second); !errors.Is(err, ErrTodas) {
		t.Errorf("sem fontes, o erro foi %v", err)
	}
	time.Sleep(700 * ms)
	if n := runtime.NumGoroutine(); n > antes {
		t.Errorf("%d goroutine(s) ficaram presas", n-antes)
	}
}
