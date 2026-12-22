package main

import "fmt"

type Animal interface {
	Nome() string
	Som() string
}

type Cachorro struct{ nome string }

func (c Cachorro) Nome() string { return c.nome }
func (c Cachorro) Som() string  { return "au au" }

type Papagaio struct {
	nome   string
	frases []string
	vez    int
}

func (p *Papagaio) Nome() string { return p.nome }

func (p *Papagaio) Som() string {
	frase := p.frases[p.vez%len(p.frases)]
	p.vez++
	return frase
}

func apresentar(a Animal) {
	fmt.Printf("%s diz: %s\n", a.Nome(), a.Som())
}

func main() {
	animais := []Animal{
		Cachorro{nome: "Rex"},
		&Papagaio{nome: "Loro", frases: []string{"oi!", "biscoito!"}},
	}
	for range 2 {
		for _, a := range animais {
			apresentar(a)
		}
	}
}
