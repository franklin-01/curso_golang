package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

const ms = time.Millisecond

func TestTentar(t *testing.T) {
	falha := errors.New("fora do ar")
	n := 0
	inicio := time.Now()
	err := tentar(context.Background(), 4, time.Second, 20*ms, func(ctx context.Context) error {
		n++
		if _, ok := ctx.Deadline(); !ok {
			t.Errorf("o contexto da tentativa nao tem prazo")
		}
		return falha
	})
	d := time.Since(inicio)
	if n != 4 || !errors.Is(err, falha) || err.Error() != "desisti depois de 4 tentativas: fora do ar" {
		t.Errorf("foram %d tentativas, e o erro foi %v", n, err)
	}
	if d < 135*ms || d > 270*ms {
		t.Errorf("com pausas de 20, 40 e 80 ms, levou %v", d)
	}
}

func TestCancelado(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*ms, cancel)
	n := 0
	inicio := time.Now()
	err := tentar(ctx, 5, time.Second, 5*time.Second, func(context.Context) error { n++; return errors.New("x") })
	if n != 1 || !errors.Is(err, context.Canceled) {
		t.Errorf("com o cancelamento na pausa, foram %d tentativas e o erro foi %v", n, err)
	}
	if time.Since(inicio) > 2*time.Second {
		t.Errorf("o cancelamento nao interrompeu a pausa")
	}
	ctx, cancel = context.WithCancel(context.Background())
	err = tentar(ctx, 5, time.Second, 5*time.Second, func(c context.Context) error { cancel(); <-c.Done(); return errors.New("y") })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("com o cancelamento durante a tentativa, o erro foi %v", err)
	}
}
