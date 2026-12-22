package main

import (
	"sync"
	"testing"
)

func TestCatraca(t *testing.T) {
	c := &Catraca{}
	var wg sync.WaitGroup
	for range 200 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Entrar()
			c.Dentro()
			c.Passaram()
			c.Sair()
		}()
	}
	wg.Wait()
	if c.Dentro() != 0 || c.Passaram() != 400 {
		t.Errorf("Dentro() = %d e Passaram() = %d; o certo e 0 e 400", c.Dentro(), c.Passaram())
	}
}
