package main

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrValor = errors.New("valor invalido")
	ErrSaldo = errors.New("saldo insuficiente")
)

type Banco struct {
	mu     sync.Mutex
	saldos map[string]int // protegido por mu
}

func NovoBanco() *Banco {
	return &Banco{saldos: make(map[string]int)}
}

func (b *Banco) Depositar(conta string, valor int) error {
	if valor < 1 {
		return ErrValor
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.saldos[conta] += valor
	return nil
}

func (b *Banco) Transferir(de, para string, valor int) error {
	if valor < 1 {
		return ErrValor
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.saldos[de] < valor {
		return ErrSaldo
	}
	b.saldos[de] -= valor
	b.saldos[para] += valor
	return nil
}

func (b *Banco) Saldo(conta string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.saldos[conta]
}

func (b *Banco) Total() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	total := 0
	for _, s := range b.saldos {
		total += s
	}
	return total
}

func main() {
	b := NovoBanco()
	b.Depositar("ana", 1000)
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.Transferir("ana", "rui", 10)
		}()
	}
	wg.Wait()
	fmt.Printf("ana: %d, rui: %d, total: %d\n", b.Saldo("ana"), b.Saldo("rui"), b.Total())
	if err := b.Transferir("ana", "rui", 10); err != nil {
		fmt.Println("Erro:", err)
	}
}
