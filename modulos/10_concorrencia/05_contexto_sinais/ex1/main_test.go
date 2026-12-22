package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRepetir(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	chamadas := 0
	n, err := repetir(ctx, 5*time.Millisecond, func() {
		if chamadas++; chamadas == 4 {
			cancel()
		}
	})
	if n != 4 || chamadas != 4 || !errors.Is(err, context.Canceled) {
		t.Errorf("repetir devolveu %d e %v, com %d chamadas; o certo e 4 e context.Canceled", n, err, chamadas)
	}
	for range 20 {
		if n, _ := repetir(ctx, time.Nanosecond, func() {}); n != 0 {
			t.Fatalf("com o contexto ja cancelado, f foi chamada %d vez(es)", n)
		}
	}
	inicio := time.Now()
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	repetir(ctx, 3*time.Second, func() {})
	if time.Since(inicio) > time.Second {
		t.Errorf("repetir so percebeu o cancelamento no fim do intervalo")
	}
}
