package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestUmaBuscaPorChave(t *testing.T) {
	var buscas atomic.Int64
	c := NovoCache(func(n int) (int, error) {
		buscas.Add(1)
		time.Sleep(100 * time.Millisecond)
		return n * n, nil
	})
	inicio := time.Now()
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if v, err := c.Pegar(i % 10); v != (i%10)*(i%10) || err != nil {
				t.Errorf("Pegar(%d) devolveu %d e %v", i%10, v, err)
			}
		}()
	}
	wg.Wait()
	if buscas.Load() != 10 {
		t.Errorf("houve %d buscas para 10 chaves", buscas.Load())
	}
	if d := time.Since(inicio); d > 600*time.Millisecond {
		t.Errorf("levou %v: as buscas de chaves diferentes foram feitas em fila", d)
	}
}

func TestErroNaoFicaGuardado(t *testing.T) {
	falha := errors.New("sem rede")
	var buscas atomic.Int64
	c := NovoCache(func(s string) (int, error) {
		if buscas.Add(1) == 1 {
			time.Sleep(50 * time.Millisecond)
			return 7, falha
		}
		return len(s), nil
	})
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Pegar("abc"); !errors.Is(err, falha) {
				t.Errorf("quem esperava a busca que falhou recebeu o erro %v", err)
			}
		}()
	}
	wg.Wait()
	if v, err := c.Pegar("abc"); v != 3 || err != nil || buscas.Load() != 2 {
		t.Errorf("depois de um erro, Pegar devolveu %d e %v, com %d buscas; o certo e 3, nil e 2", v, err, buscas.Load())
	}
}
