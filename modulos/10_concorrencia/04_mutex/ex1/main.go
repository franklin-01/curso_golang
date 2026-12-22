package main

import (
	"fmt"
	"sync"
)

type Catraca struct {
	dentro   int
	passaram int
}

func (c *Catraca) Entrar() {
	c.dentro++
	c.passaram++
}

func (c *Catraca) Sair() {
	c.dentro--
	c.passaram++
}

func (c *Catraca) Dentro() int   { return c.dentro }
func (c *Catraca) Passaram() int { return c.passaram }

func main() {
	c := &Catraca{}
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Entrar()
			if i%2 == 0 {
				c.Sair()
			}
		}()
	}
	wg.Wait()
	fmt.Println("Dentro:", c.Dentro())
	fmt.Println("Passaram:", c.Passaram())
}
