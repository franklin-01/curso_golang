package main

import "fmt"

type Contador struct {
	total  int
	limite int
}

func NovoContador(limite int) *Contador {
	return &Contador{limite: limite}
}

func (c *Contador) Entrar() bool {
	if c.total >= c.limite {
		return false
	}
	c.total++
	return true
}

func (c *Contador) Sair() bool {
	if c.total == 0 {
		return false
	}
	c.total--
	return true
}

func (c *Contador) Total() int {
	return c.total
}

func main() {
	loja := NovoContador(2)
	for range 3 {
		fmt.Println("Entrou:", loja.Entrar())
	}
	fmt.Println("Saiu:", loja.Sair())
	fmt.Println("Dentro:", loja.Total())
}
