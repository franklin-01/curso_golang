package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestMedidor(t *testing.T) {
	for range 30 {
		var comecou atomic.Int64
		m := NovoMedidor(func() { comecou.Add(1) })
		if m.Maior() != 0 || comecou.Load() != 0 {
			t.Fatalf("antes do primeiro Registrar, nada acontece")
		}
		var wg sync.WaitGroup
		for i := range 300 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				m.Registrar(int64((i * 7) % 300))
				if comecou.Load() != 1 {
					t.Errorf("aoComecar deve terminar antes de qualquer registro, e uma vez so")
				}
			}()
		}
		wg.Wait()
		if m.Quantos() != 300 || m.Soma() != 44850 || m.Maior() != 299 {
			t.Fatalf("Quantos, Soma e Maior = %d, %d e %d; o certo e 300, 44850 e 299", m.Quantos(), m.Soma(), m.Maior())
		}
	}
}
