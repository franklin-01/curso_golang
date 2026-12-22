package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Medidor struct {
	once      sync.Once
	aoComecar func()
	quantos   atomic.Int64
	soma      atomic.Int64
	maior     atomic.Int64
}

func NovoMedidor(aoComecar func()) *Medidor {
	return &Medidor{aoComecar: aoComecar}
}

func (m *Medidor) Registrar(valor int64) {
	m.once.Do(m.aoComecar)
	m.quantos.Add(1)
	m.soma.Add(valor)
	for {
		atual := m.maior.Load()
		if valor <= atual || m.maior.CompareAndSwap(atual, valor) {
			return
		}
	}
}

func (m *Medidor) Quantos() int64 { return m.quantos.Load() }
func (m *Medidor) Soma() int64    { return m.soma.Load() }
func (m *Medidor) Maior() int64   { return m.maior.Load() }

func main() {
	m := NovoMedidor(func() { fmt.Println("comecou") })
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Registrar(int64(i + 1))
		}()
	}
	wg.Wait()
	fmt.Println(m.Quantos(), m.Soma(), m.Maior())
}
