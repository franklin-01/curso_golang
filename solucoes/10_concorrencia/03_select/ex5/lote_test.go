package lote_test

import (
	"fmt"
	"testing"
	"time"

	"lote"
)

const ms = time.Millisecond

// receber espera um lote por no maximo 2 segundos.
func receber(t *testing.T, saida <-chan []int) (lote []int, ok bool) {
	t.Helper()
	select {
	case lote, ok = <-saida:
		return lote, ok
	case <-time.After(2 * time.Second):
		t.Fatal("nenhum lote chegou em 2 segundos")
		return nil, false
	}
}

func confere(t *testing.T, saida <-chan []int, esperado string) {
	t.Helper()
	if l, _ := receber(t, saida); fmt.Sprint(l) != esperado {
		t.Errorf("chegou o lote %v; esperado %s", l, esperado)
	}
}

func TestLoteCheio(t *testing.T) {
	e := make(chan int, 10)
	s := lote.Agrupar(e, 2, time.Hour)
	e <- 1
	e <- 2
	confere(t, s, "[1 2]")
	close(e)
}

func TestSobraNoFim(t *testing.T) {
	e := make(chan int, 10)
	e <- 1
	close(e)
	s := lote.Agrupar(e, 5, time.Hour)
	confere(t, s, "[1]")
	if l, ok := receber(t, s); ok {
		t.Errorf("chegou o lote %v depois do fim", l)
	}
}

func TestTempo(t *testing.T) {
	e := make(chan int, 10)
	s := lote.Agrupar(e, 5, 50*ms)
	e <- 1
	confere(t, s, "[1]")
	close(e)
}

func TestTempoContaDoPrimeiro(t *testing.T) {
	e := make(chan int)
	s := lote.Agrupar(e, 100, 200*ms)
	go func() {
		defer close(e)
		for i := range 10 {
			e <- i
			time.Sleep(50 * ms)
		}
	}()
	if l, _ := receber(t, s); len(l) < 2 || len(l) > 7 {
		t.Errorf("o primeiro lote tem %d itens; esperado cerca de 4", len(l))
	}
	for range s {
	}
}
