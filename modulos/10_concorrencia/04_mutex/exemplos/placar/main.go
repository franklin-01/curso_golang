package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Placar struct {
	mu     sync.RWMutex
	pontos map[string]int // protegido por mu
}

func NovoPlacar() *Placar {
	return &Placar{pontos: make(map[string]int)}
}

func (p *Placar) Marcar(time string, pontos int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pontos[time] += pontos
}

func (p *Placar) Pontos(time string) int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.pontos[time]
}

func main() {
	placar := NovoPlacar()
	var jogadas atomic.Int64
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%4 == 0 {
				placar.Marcar("azul", 3)
			} else {
				placar.Marcar("verde", 1)
			}
			jogadas.Add(1)
		}()
	}
	wg.Wait()
	fmt.Println("azul:", placar.Pontos("azul"), "verde:", placar.Pontos("verde"))
	fmt.Println("jogadas:", jogadas.Load())
}
