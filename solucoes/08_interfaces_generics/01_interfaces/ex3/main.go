package main

import (
	"errors"
	"fmt"
)

var ErrRecusado = errors.New("pagamento recusado")

type Pagador interface {
	Nome() string
	Pagar(valor int) error
}

type Vale struct{ Saldo int }

func (v *Vale) Nome() string { return "vale" }

func (v *Vale) Pagar(valor int) error {
	if valor > v.Saldo {
		return ErrRecusado
	}
	v.Saldo -= valor
	return nil
}

type Cartao struct{ Limite, Fatura int }

func (c *Cartao) Nome() string { return "cartao" }

func (c *Cartao) Pagar(valor int) error {
	if c.Fatura+valor > c.Limite {
		return ErrRecusado
	}
	c.Fatura += valor
	return nil
}

func pagar(formas []Pagador, valor int) (string, error) {
	for _, f := range formas {
		if err := f.Pagar(valor); err == nil {
			return f.Nome(), nil
		}
	}
	return "", fmt.Errorf("nenhuma forma aceitou %d: %w", valor, ErrRecusado)
}

func main() {
	formas := []Pagador{&Vale{Saldo: 50}, &Cartao{Limite: 200}}
	for _, valor := range []int{40, 40, 500} {
		nome, err := pagar(formas, valor)
		if err != nil {
			fmt.Println("Erro:", err)
			continue
		}
		fmt.Printf("%d: %s\n", valor, nome)
	}
}
