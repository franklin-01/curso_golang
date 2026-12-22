package main

import (
	"fmt"
	"time"
)

// Porta conta os lugares com um canal: cada pessoa ocupa um no buffer.
type Porta struct {
	lugares chan struct{}
}

func NovaPorta(lugares int) *Porta {
	return &Porta{lugares: make(chan struct{}, lugares)}
}

func (p *Porta) Tentar() bool {
	select {
	case p.lugares <- struct{}{}:
		return true
	default:
		return false
	}
}

func (p *Porta) Esperar(prazo time.Duration) bool {
	select {
	case p.lugares <- struct{}{}:
		return true
	case <-time.After(prazo):
		return false
	}
}

func (p *Porta) Sair() {
	select {
	case <-p.lugares:
	default:
	}
}

func main() {
	p := NovaPorta(1)
	fmt.Println(p.Tentar(), p.Tentar())
	go func() {
		time.Sleep(100 * time.Millisecond)
		p.Sair()
	}()
	fmt.Println(p.Esperar(time.Second))
	fmt.Println(p.Esperar(50 * time.Millisecond))
}
