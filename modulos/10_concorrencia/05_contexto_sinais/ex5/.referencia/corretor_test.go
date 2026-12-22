package fila_test

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fila"
)

const ms = time.Millisecond

func TestCorretorFazTudo(t *testing.T) {
	var feitos, agora, maior atomic.Int64
	q := fila.Nova(3, 20, func(ctx context.Context, s string) {
		a := agora.Add(1)
		for m := maior.Load(); a > m && !maior.CompareAndSwap(m, a); m = maior.Load() {
		}
		time.Sleep(10 * ms)
		agora.Add(-1)
		feitos.Add(1)
	})
	bg := context.Background()
	for range 20 {
		if err := q.Enviar(bg, "x"); err != nil {
			t.Fatal(err)
		}
	}
	if err := q.Encerrar(bg); err != nil || feitos.Load() != 20 || maior.Load() != 3 {
		t.Errorf("Encerrar devolveu %v, com %d feitos e ate %d juntos; o certo e nil, 20 e 3", err, feitos.Load(), maior.Load())
	}
	if err := q.Enviar(bg, "x"); !errors.Is(err, fila.ErrFechada) {
		t.Errorf("Enviar depois de Encerrar devolveu %v", err)
	}
	if err := q.Encerrar(bg); err != nil {
		t.Errorf("o segundo Encerrar devolveu %v", err)
	}
}

func TestCorretorCheia(t *testing.T) {
	solta := make(chan struct{})
	q := fila.Nova(1, 1, func(context.Context, string) { <-solta })
	bg := context.Background()
	q.Enviar(bg, "a")
	time.Sleep(30 * ms)
	q.Enviar(bg, "b")
	ctx, cancel := context.WithTimeout(bg, 50*ms)
	defer cancel()
	if err := q.Enviar(ctx, "c"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("com a fila cheia e o prazo vencido, Enviar devolveu %v", err)
	}
	preso := make(chan error, 1)
	go func() { preso <- q.Enviar(bg, "d") }()
	time.Sleep(30 * ms)
	fim := make(chan error, 1)
	go func() { fim <- q.Encerrar(bg) }()
	select {
	case err := <-preso:
		if !errors.Is(err, fila.ErrFechada) {
			t.Errorf("quem esperava um lugar recebeu %v; o certo e ErrFechada", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("Encerrar deixou preso quem esperava um lugar")
	}
	close(solta)
	select {
	case <-fim:
	case <-time.After(2 * time.Second):
		t.Error("Encerrar travou")
	}
}

func TestCorretorPrazo(t *testing.T) {
	antes := runtime.NumGoroutine()
	var comecou, cancelado atomic.Int64
	q := fila.Nova(2, 10, func(ctx context.Context, s string) {
		comecou.Add(1)
		<-ctx.Done()
		time.Sleep(30 * ms)
		cancelado.Add(1)
	})
	for range 8 {
		q.Enviar(context.Background(), "x")
	}
	time.Sleep(30 * ms)
	ctx, cancel := context.WithTimeout(context.Background(), 50*ms)
	defer cancel()
	if err := q.Encerrar(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("com o prazo vencido, Encerrar devolveu %v", err)
	}
	if comecou.Load() != 2 || cancelado.Load() != 2 {
		t.Errorf("%d trabalhos comecaram e %d terminaram; o certo e 2 e 2 (os que esperavam sao descartados)", comecou.Load(), cancelado.Load())
	}
	time.Sleep(50 * ms)
	if n := runtime.NumGoroutine(); n > antes {
		t.Errorf("%d goroutine(s) ficaram presas", n-antes)
	}
}

func TestCorretorJuntos(t *testing.T) {
	for range 30 {
		var aceitos, feitos atomic.Int64
		q := fila.Nova(4, 2, func(context.Context, string) { feitos.Add(1) })
		var wg sync.WaitGroup
		for range 40 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if q.Enviar(context.Background(), "x") == nil {
					aceitos.Add(1)
				}
			}()
		}
		wg.Add(2)
		for range 2 {
			go func() { defer wg.Done(); q.Encerrar(context.Background()) }()
		}
		wg.Wait()
		if aceitos.Load() != feitos.Load() {
			t.Fatalf("%d trabalhos aceitos, mas %d feitos", aceitos.Load(), feitos.Load())
		}
	}
}
