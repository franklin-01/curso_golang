package main

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestProcessar(t *testing.T) {
	for _, n := range []int{-1, 1, 3, 100} {
		var agora, maior atomic.Int64
		itens := make([]int, 12)
		for i := range itens {
			itens[i] = i
		}
		r := Processar(itens, n, func(v int) int {
			a := agora.Add(1)
			for m := maior.Load(); a > m && !maior.CompareAndSwap(m, a); m = maior.Load() {
			}
			time.Sleep(20 * time.Millisecond)
			agora.Add(-1)
			return v * v
		})
		certo := int64(min(max(n, 1), 12))
		if maior.Load() != certo {
			t.Errorf("com n = %d, houve ate %d chamadas ao mesmo tempo; o certo e %d", n, maior.Load(), certo)
		}
		if len(r) != 12 {
			t.Fatalf("com n = %d, vieram %d resultados; o certo e 12", n, len(r))
		}
		for i, v := range r {
			if v != i*i {
				t.Errorf("com n = %d, o resultado %d e %d; o certo e %d", n, i, v, i*i)
			}
		}
	}
	if r := Processar(nil, 3, func(int) int { return 1 }); len(r) != 0 {
		t.Errorf("sem itens, Processar devolveu %v", r)
	}
}
