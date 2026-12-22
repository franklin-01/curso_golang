package main

import "fmt"

type Conta struct {
	Dono  string
	saldo int
}

func (c *Conta) Depositar(valor int) bool {
	if valor <= 0 {
		return false
	}
	c.saldo += valor
	return true
}

func (c *Conta) Sacar(valor int) bool {
	if valor <= 0 || valor > c.saldo {
		return false
	}
	c.saldo -= valor
	return true
}

func (c Conta) String() string {
	return fmt.Sprintf("%s: R$ %d", c.Dono, c.saldo)
}

func main() {
	conta := Conta{Dono: "Ana"}
	conta.Depositar(100)
	fmt.Println(conta)
	fmt.Println("Sacou 30?", conta.Sacar(30))
	fmt.Println("Sacou 500?", conta.Sacar(500))
	fmt.Println(conta)
}
