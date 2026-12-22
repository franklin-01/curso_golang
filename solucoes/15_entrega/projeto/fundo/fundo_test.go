package fundo

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// Dentro de synctest.Test, o relogio e de mentira: uma hora passa na hora.

func TestCada(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := Novo(slog.New(slog.DiscardHandler))
		var vezes atomic.Int64
		juntas, maximo := 0, 0
		if !f.Cada("faxina", time.Hour, func(ctx context.Context) error {
			vezes.Add(1)
			juntas++
			maximo = max(maximo, juntas)
			time.Sleep(90 * time.Minute)
			juntas--
			return nil
		}) {
			t.Errorf("Cada devolveu false")
		}
		time.Sleep(59 * time.Minute)
		synctest.Wait()
		if vezes.Load() != 0 {
			t.Errorf("a tarefa comecou antes do primeiro intervalo")
		}
		time.Sleep(10 * time.Hour)
		synctest.Wait()
		if vezes.Load() < 3 || maximo != 1 {
			t.Errorf("em 11 horas, a tarefa foi executada %d vezes, com ate %d juntas", vezes.Load(), maximo)
		}
		if err := f.Parar(context.Background()); err != nil || juntas != 0 {
			t.Errorf("Parar devolveu %v, com %d em execucao", err, juntas)
		}
		antes := vezes.Load()
		time.Sleep(10 * time.Hour)
		synctest.Wait()
		if vezes.Load() != antes {
			t.Errorf("a tarefa continuou depois de Parar")
		}
	})
}

func TestErros(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b strings.Builder
		f := Novo(slog.New(slog.NewTextHandler(&b, nil)))
		vezes := 0
		f.Cada("ruim", time.Minute, func(context.Context) error {
			vezes++
			if vezes == 1 {
				panic("ai ai")
			}
			return errors.New("disco cheio")
		})
		f.Uma("espera", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() })
		time.Sleep(150 * time.Second)
		if err := f.Parar(context.Background()); err != nil {
			t.Errorf("Parar devolveu %v", err)
		}
		s := b.String()
		if vezes != 2 || strings.Count(s, "level=ERROR") != 2 || strings.Count(s, "tarefa=ruim") != 2 || !strings.Contains(s, "ai ai") || !strings.Contains(s, "disco cheio") {
			t.Errorf("a tarefa foi executada %d vezes (o certo e 2), e o registro ficou\n%s", vezes, s)
		}
	})
}

func TestParar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := Novo(slog.New(slog.DiscardHandler))
		soltar := make(chan bool)
		teimosa := func(context.Context) error { <-soltar; return nil }
		f.Uma("zebra", teimosa)
		f.Uma("anta", teimosa)
		f.Uma("anta", teimosa)
		f.Uma("rapida", func(context.Context) error { return nil })
		synctest.Wait()
		prazo, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		err := f.Parar(prazo)
		if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "anta, zebra") || strings.Contains(err.Error(), "rapida") {
			t.Errorf("com duas tarefas teimosas, Parar devolveu %v", err)
		}
		if f.Uma("x", teimosa) || f.Cada("x", time.Second, teimosa) {
			t.Errorf("depois de Parar, uma tarefa comecou")
		}
		close(soltar)
		if err := f.Parar(context.Background()); err != nil {
			t.Errorf("o segundo Parar devolveu %v", err)
		}
	})
}

func TestJuntos(t *testing.T) {
	f := Novo(slog.New(slog.DiscardHandler))
	var comecaram, terminaram atomic.Int64
	for range 50 {
		go func() {
			for f.Uma("x", func(context.Context) error { terminaram.Add(1); return nil }) {
				comecaram.Add(1)
			}
		}()
	}
	time.Sleep(20 * time.Millisecond)
	if err := f.Parar(t.Context()); err != nil {
		t.Fatal(err)
	}
	n := terminaram.Load()
	time.Sleep(20 * time.Millisecond)
	if terminaram.Load() != n || comecaram.Load() != n {
		t.Errorf("Parar voltou com %d tarefas terminadas, mas comecaram %d", n, comecaram.Load())
	}
}
