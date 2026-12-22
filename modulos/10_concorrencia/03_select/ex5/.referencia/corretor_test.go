package lote_test

import (
	"fmt"
	"testing"
	"time"

	"lote"
)

func TestCorretor(t *testing.T) {
	const ms = time.Millisecond
	e := make(chan int)
	s := lote.Agrupar(e, 3, 150*ms)
	go func() {
		for i := range 4 {
			e <- i
		}
		time.Sleep(100 * ms)
		e <- 4 // nao pode recomecar a contagem
		time.Sleep(400 * ms)
		e <- 5
		close(e)
	}()
	inicio := time.Now()
	var lotes [][]int
	var tempos []time.Duration
	for l := range s {
		lotes = append(lotes, l)
		tempos = append(tempos, time.Since(inicio))
	}
	if fmt.Sprint(lotes) != "[[0 1 2] [3 4] [5]]" {
		t.Fatalf("os lotes foram %v; o certo e [[0 1 2] [3 4] [5]]", lotes)
	}
	if tempos[0] > 100*ms {
		t.Errorf("o lote cheio saiu em %v; deveria sair na hora", tempos[0])
	}
	if tempos[1] < 130*ms || tempos[1] > 225*ms {
		t.Errorf("o lote incompleto saiu em %v; o certo e 150ms depois do primeiro item dele", tempos[1])
	}

	e2 := make(chan int, 10)
	for i := range 6 {
		e2 <- i
	}
	close(e2)
	lotes = nil
	for l := range lote.Agrupar(e2, 2, time.Hour) {
		lotes = append(lotes, l)
		_ = append(l, 99)
	}
	if fmt.Sprint(lotes) != "[[0 1] [2 3] [4 5]]" {
		t.Errorf("os lotes foram %v; cada um precisa da sua propria memoria", lotes)
	}
	e3 := make(chan int)
	go func() { time.Sleep(60 * ms); close(e3) }()
	for l := range lote.Agrupar(e3, 0, 10*ms) {
		t.Errorf("saiu o lote %v sem nenhum item", l)
	}
}
