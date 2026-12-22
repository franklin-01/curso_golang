package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Conta struct {
	Dono  string
	Saldo int
}

type Banco struct {
	contas map[string]*Conta
}

func NovoBanco() *Banco {
	return &Banco{contas: make(map[string]*Conta)}
}

func (b *Banco) conta(dono string) (*Conta, error) {
	c, ok := b.contas[dono]
	if !ok {
		return nil, fmt.Errorf("conta nao encontrada: %s", dono)
	}
	return c, nil
}

func (b *Banco) Abrir(dono string) error {
	if _, ok := b.contas[dono]; ok {
		return fmt.Errorf("conta ja existe: %s", dono)
	}
	b.contas[dono] = &Conta{Dono: dono}
	return nil
}

func (b *Banco) Depositar(dono string, valor int) error {
	c, err := b.conta(dono)
	if err != nil {
		return err
	}
	if valor <= 0 {
		return fmt.Errorf("valor invalido: %d", valor)
	}
	c.Saldo += valor
	return nil
}

func (b *Banco) Sacar(dono string, valor int) error {
	c, err := b.conta(dono)
	if err != nil {
		return err
	}
	if valor <= 0 {
		return fmt.Errorf("valor invalido: %d", valor)
	}
	if valor > c.Saldo {
		return fmt.Errorf("saldo insuficiente: tem %d, precisa de %d", c.Saldo, valor)
	}
	c.Saldo -= valor
	return nil
}

func (b *Banco) Transferir(de, para string, valor int) error {
	// O destino e conferido antes, para o dinheiro nao sumir.
	if _, err := b.conta(para); err != nil {
		return fmt.Errorf("transferencia: %v", err)
	}
	if err := b.Sacar(de, valor); err != nil {
		return fmt.Errorf("transferencia: %v", err)
	}
	if err := b.Depositar(para, valor); err != nil {
		return fmt.Errorf("transferencia: %v", err)
	}
	return nil
}

func (b *Banco) Contas() []Conta {
	var lista []Conta
	for _, c := range b.contas {
		lista = append(lista, *c)
	}
	slices.SortFunc(lista, func(x, y Conta) int {
		return strings.Compare(x.Dono, y.Dono)
	})
	return lista
}

func executar(b *Banco, linha string) error {
	p := strings.Fields(linha)
	if len(p) == 2 && p[0] == "abrir" {
		return b.Abrir(p[1])
	}
	if len(p) < 3 {
		return errors.New("comando invalido")
	}
	ultimo := p[len(p)-1]
	valor, err := strconv.Atoi(ultimo)
	if err != nil {
		return fmt.Errorf("numero invalido: %q", ultimo)
	}
	switch {
	case p[0] == "depositar" && len(p) == 3:
		return b.Depositar(p[1], valor)
	case p[0] == "sacar" && len(p) == 3:
		return b.Sacar(p[1], valor)
	case p[0] == "transferir" && len(p) == 4:
		return b.Transferir(p[1], p[2], valor)
	}
	return errors.New("comando invalido")
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	banco := NovoBanco()
	for leitor.Scan() {
		if err := executar(banco, leitor.Text()); err != nil {
			fmt.Println("erro:", err)
			continue
		}
		fmt.Println("ok")
	}
	for _, c := range banco.Contas() {
		fmt.Printf("%s: %d\n", c.Dono, c.Saldo)
	}
}
