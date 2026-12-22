package fila_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"fila"
)

const espera = 50 * time.Millisecond

func enviar(t *testing.T, q *fila.Fila, quantos int) {
	t.Helper()
	for range quantos {
		if err := q.Enviar(context.Background(), "x"); err != nil {
			t.Fatalf("Enviar: %v", err)
		}
	}
}

func comPrazo(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), espera)
	t.Cleanup(cancel)
	return ctx
}

func TestFazTudoAntesDeEncerrar(t *testing.T) {
	var feitos atomic.Int64
	q := fila.Nova(2, 10, func(context.Context, string) {
		time.Sleep(10 * time.Millisecond)
		feitos.Add(1)
	})
	enviar(t, q, 10)
	if err := q.Encerrar(context.Background()); err != nil {
		t.Errorf("Encerrar devolveu %v", err)
	}
	if feitos.Load() != 10 {
		t.Errorf("foram feitos %d trabalhos; esperado 10", feitos.Load())
	}
}

func TestTrabalhamJuntos(t *testing.T) {
	q := fila.Nova(10, 10, func(context.Context, string) { time.Sleep(espera) })
	inicio := time.Now()
	enviar(t, q, 10)
	q.Encerrar(context.Background())
	if d := time.Since(inicio); d > 5*espera {
		t.Errorf("levou %v; em fila, seriam %v", d, 10*espera)
	}
}

func TestEnviarDepoisDeEncerrar(t *testing.T) {
	q := fila.Nova(1, 1, func(context.Context, string) {})
	q.Encerrar(context.Background())
	if err := q.Enviar(context.Background(), "x"); !errors.Is(err, fila.ErrFechada) {
		t.Errorf("Enviar devolveu %v; esperado ErrFechada", err)
	}
	if err := q.Encerrar(context.Background()); err != nil {
		t.Errorf("o segundo Encerrar devolveu %v", err)
	}
}

func TestFilaCheia(t *testing.T) {
	solta := make(chan struct{})
	q := fila.Nova(1, 0, func(context.Context, string) { <-solta })
	enviar(t, q, 1)
	if err := q.Enviar(comPrazo(t), "x"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Enviar devolveu %v; esperado o prazo vencido", err)
	}
	close(solta)
	q.Encerrar(context.Background())
}

func TestPrazoCancelaOsTrabalhos(t *testing.T) {
	var cancelados atomic.Int64
	q := fila.Nova(1, 5, func(ctx context.Context, _ string) {
		<-ctx.Done()
		cancelados.Add(1)
	})
	enviar(t, q, 3)
	time.Sleep(espera)
	if err := q.Encerrar(comPrazo(t)); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Encerrar devolveu %v; esperado o prazo vencido", err)
	}
	if cancelados.Load() != 1 {
		t.Errorf("%d trabalhos foram cancelados; esperado so o que estava em andamento", cancelados.Load())
	}
}
