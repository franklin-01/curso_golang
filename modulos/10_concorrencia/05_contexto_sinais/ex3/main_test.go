package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

const ms = time.Millisecond

func TestSemErros(t *testing.T) {
	var agora, maior, feitas atomic.Int64
	var tarefas []func(context.Context) error
	for range 9 {
		tarefas = append(tarefas, func(ctx context.Context) error {
			a := agora.Add(1)
			for m := maior.Load(); a > m && !maior.CompareAndSwap(m, a); m = maior.Load() {
			}
			time.Sleep(20 * ms)
			agora.Add(-1)
			feitas.Add(1)
			return ctx.Err()
		})
	}
	if err := todos(context.Background(), 3, tarefas...); err != nil || feitas.Load() != 9 || maior.Load() != 3 {
		t.Errorf("o erro foi %v, com %d tarefas feitas e ate %d juntas; o certo e nil, 9 e 3", err, feitas.Load(), maior.Load())
	}
}

func TestPrimeiroErro(t *testing.T) {
	falha := errors.New("falha")
	var comecou, terminou atomic.Int64
	espera := func(ctx context.Context) error {
		comecou.Add(1)
		<-ctx.Done()
		time.Sleep(30 * ms)
		terminou.Add(1)
		return ctx.Err()
	}
	erra := func(context.Context) error { time.Sleep(20 * ms); return falha }
	err := todos(context.Background(), 2, espera, erra, espera, espera, espera)
	if !errors.Is(err, falha) {
		t.Errorf("o erro foi %v; o certo e o primeiro, %v", err, falha)
	}
	if comecou.Load() != 1 || terminou.Load() != 1 {
		t.Errorf("%d tarefa(s) comecaram e %d terminaram; o certo e 1 e 1, alem da que falhou", comecou.Load(), terminou.Load())
	}
}

func TestCtxCancelado(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*ms)
	defer cancel()
	espera := func(ctx context.Context) error { <-ctx.Done(); return nil }
	if err := todos(ctx, 1, espera, espera); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("com o prazo vencido, o erro foi %v", err)
	}
}
