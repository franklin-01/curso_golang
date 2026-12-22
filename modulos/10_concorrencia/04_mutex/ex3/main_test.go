package main

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestBanco(t *testing.T) {
	b := NovoBanco()
	contas := []string{"a", "b", "c"}
	for _, c := range contas {
		if err := b.Depositar(c, 100); err != nil {
			t.Fatal(err)
		}
	}
	fim := make(chan struct{})
	go func() {
		defer close(fim)
		var wg sync.WaitGroup
		for i := range 300 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				b.Transferir(contas[i%3], contas[(i+1+i%2)%3], i%60+1)
				if total := b.Total(); total != 300 {
					t.Errorf("o total ficou em %d no meio de uma transferencia", total)
				}
				for _, c := range contas {
					if s := b.Saldo(c); s < 0 {
						t.Errorf("a conta %s ficou com %d", c, s)
					}
				}
			}()
		}
		wg.Wait()
	}()
	select {
	case <-fim:
	case <-time.After(10 * time.Second):
		t.Fatal("o banco travou: alguem espera por uma chave que nunca vem")
	}
}

func TestRegras(t *testing.T) {
	b := NovoBanco()
	b.Depositar("a", 10)
	if err := b.Transferir("a", "b", 11); !errors.Is(err, ErrSaldo) || b.Saldo("a") != 10 || b.Saldo("b") != 0 {
		t.Errorf("transferir mais do que ha devolveu %v", err)
	}
	if err := b.Transferir("a", "a", 10); err != nil || b.Saldo("a") != 10 {
		t.Errorf("transferir para si mesmo devolveu %v e deixou %d", err, b.Saldo("a"))
	}
	for _, v := range []int{0, -5} {
		if !errors.Is(b.Depositar("a", v), ErrValor) || !errors.Is(b.Transferir("a", "b", v), ErrValor) {
			t.Errorf("o valor %d deveria dar ErrValor", v)
		}
	}
	if err := b.Transferir("nada", "a", 1); !errors.Is(err, ErrSaldo) {
		t.Errorf("transferir de uma conta que nao existe devolveu %v", err)
	}
}
