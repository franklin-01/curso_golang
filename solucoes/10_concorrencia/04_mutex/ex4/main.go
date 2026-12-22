package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// entrada e uma busca pronta ou em andamento. O canal pronto e fechado
// quando valor e err podem ser lidos.
type entrada[V any] struct {
	pronto chan struct{}
	valor  V
	err    error
}

type Cache[K comparable, V any] struct {
	buscar   func(K) (V, error)
	mu       sync.Mutex
	entradas map[K]*entrada[V] // protegido por mu
}

func NovoCache[K comparable, V any](buscar func(K) (V, error)) *Cache[K, V] {
	return &Cache[K, V]{buscar: buscar, entradas: make(map[K]*entrada[V])}
}

func (c *Cache[K, V]) Pegar(chave K) (V, error) {
	c.mu.Lock()
	if e, ok := c.entradas[chave]; ok {
		c.mu.Unlock()
		<-e.pronto
		return e.valor, e.err
	}
	e := &entrada[V]{pronto: make(chan struct{})}
	c.entradas[chave] = e
	c.mu.Unlock()

	e.valor, e.err = c.buscar(chave) // sem a chave na mao
	if e.err != nil {
		c.mu.Lock()
		delete(c.entradas, chave)
		c.mu.Unlock()
	}
	close(e.pronto)
	return e.valor, e.err
}

func main() {
	var buscas atomic.Int64
	c := NovoCache(func(texto string) (int, error) {
		buscas.Add(1)
		time.Sleep(100 * time.Millisecond)
		return len(texto), nil
	})
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				c.Pegar("go")
			} else {
				c.Pegar("linux")
			}
		}()
	}
	wg.Wait()
	fmt.Println("buscas:", buscas.Load())
	a, _ := c.Pegar("go")
	b, _ := c.Pegar("linux")
	fmt.Println(a, b)
}
